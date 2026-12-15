package api

import (
	"bufio"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/eventflow"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func setupTestAPI(t *testing.T) (*httptest.Server, *eventflow.Engine, string) {
	t.Helper()
	flow := eventflow.New(eventflow.Options{DoneDebounce: -1, DoneSettle: -1})
	t.Cleanup(flow.Close)

	packRoot := t.TempDir()
	packDir := filepath.Join(packRoot, "demo", "1.0.0")
	_ = os.MkdirAll(filepath.Join(packDir, "assets", "images"), 0o755)
	_ = os.WriteFile(filepath.Join(packDir, "assets", "images", "p.png"), []byte("png"), 0o644)
	_ = os.WriteFile(filepath.Join(packDir, "avatar.toml"), []byte(`
[meta]
id = "demo.sprite"
name = "Demo"
version = "1.0.0"
[states.idle]
fallback_image = "assets/images/p.png"
[states.working]
fallback_image = "assets/images/p.png"
[states.asking]
fallback_image = "assets/images/p.png"
[states.error]
fallback_image = "assets/images/p.png"
`), 0o644)

	store := avatar.NewStore(packRoot)
	token := "secret-token-123"
	router := NewServer(ServerConfig{
		Version: "0.1.0",
		Token:   token,
		Flow:    flow,
		Packs:   store,
	})
	srv := httptest.NewServer(router.Handler())
	t.Cleanup(srv.Close)
	return srv, flow, token
}

func TestAPIAuthValidationOpenAPIAndSSE(t *testing.T) {
	srv, _, token := setupTestAPI(t)

	// 1. OpenAPI 3.1 schema must reflect /v1/events, /v1/sessions, /v1/packs.
	resp, err := http.Get(srv.URL + "/v1/openapi.json")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/openapi.json failed: %v", err)
	}
	var spec map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&spec)
	_ = resp.Body.Close()
	if spec["openapi"] != "3.1.0" {
		t.Fatalf("expected OpenAPI 3.1.0, got %v", spec["openapi"])
	}
	paths := spec["paths"].(map[string]any)
	for _, wantPath := range []string{"/v1/health", "/v1/events", "/v1/sessions", "/v1/packs", "/v1/stream"} {
		if _, ok := paths[wantPath]; !ok {
			t.Fatalf("OpenAPI missing path %s", wantPath)
		}
	}

	// 2. Interactive /v1/docs must return HTML.
	docsResp, err := http.Get(srv.URL + "/v1/docs")
	if err != nil || docsResp.StatusCode != http.StatusOK || !strings.Contains(docsResp.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("GET /v1/docs unexpected response: %v", err)
	}
	_ = docsResp.Body.Close()

	// 3. POST /v1/events without Bearer token -> 401 Unauthorized.
	unauth, _ := http.Post(srv.URL+"/v1/events", "application/json", bytes.NewBufferString(`{"adapterId":"codex","sessionId":"1","state":"working"}`))
	if unauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", unauth.StatusCode)
	}
	_ = unauth.Body.Close()

	// 4. POST /v1/events with invalid payload -> FastAPI-style 422 Unprocessable Entity.
	reqBad, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/events", bytes.NewBufferString(`{"adapterId":"","sessionId":"","state":""}`))
	reqBad.Header.Set("Authorization", "Bearer "+token)
	badResp, _ := http.DefaultClient.Do(reqBad)
	if badResp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 validation error, got %d", badResp.StatusCode)
	}
	var apiErr schema.APIError
	_ = json.NewDecoder(badResp.Body).Decode(&apiErr)
	_ = badResp.Body.Close()
	if len(apiErr.Detail) < 2 {
		t.Fatalf("expected structured FastAPI-style validation issues, got %+v", apiErr)
	}

	// 5. Connect SSE /v1/stream, then POST a valid WittyWorkGo Asking event and confirm live delivery.
	sseResp, err := http.Get(srv.URL + "/v1/stream")
	if err != nil {
		t.Fatalf("GET /v1/stream: %v", err)
	}
	defer sseResp.Body.Close()
	sc := bufio.NewScanner(sseResp.Body)
	// Drain initial startup event.
	for sc.Scan() {
		if strings.HasPrefix(sc.Text(), "data: ") {
			break
		}
	}

	evBody, _ := json.Marshal(schema.Event{
		AdapterID:   "wittywork",
		SourceLabel: "Witty",
		SessionID:   "s99",
		Title:       "Review PR",
		State:       schema.StateAsking,
		Question:    "Approve merge?",
		JumpAction:  &schema.JumpAction{Type: schema.JumpHTTPCallback, URL: "http://127.0.0.1:49100/focus"},
	})
	reqOK, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/events", bytes.NewReader(evBody))
	reqOK.Header.Set("Authorization", "Bearer "+token)
	okResp, err := http.DefaultClient.Do(reqOK)
	if err != nil || okResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /v1/events failed: %v %v", err, okResp)
	}
	_ = okResp.Body.Close()

	var streamed schema.FlowEvent
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "data: ") {
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &streamed); err != nil {
				t.Fatalf("decode SSE event: %v", err)
			}
			break
		}
	}
	if streamed.State != schema.StateAsking || streamed.Question != "Approve merge?" || len(streamed.Unread) != 1 {
		t.Fatalf("unexpected SSE event: %+v", streamed)
	}
}

func TestConfigAndBehaviorEndpoints(t *testing.T) {
	flow := eventflow.New(eventflow.Options{})
	defer flow.Close()

	stateCfg := RuntimeConfigResponse{
		Width:  240,
		Height: 430,
	}
	lastBeh := ""
	r := NewServer(ServerConfig{
		Version:     "test",
		Token:       "tok",
		DebugNoAuth: false,
		Flow:        flow,
		OnGetConfig: func() RuntimeConfigResponse { return stateCfg },
		OnUpdateConfig: func(req UpdateConfigRequest) (RuntimeConfigResponse, error) {
			if req.PeekSideOffsetPx != nil {
				stateCfg.PeekSideOffsetPx = *req.PeekSideOffsetPx
				stateCfg.EffectiveSideOffsetPx = *req.PeekSideOffsetPx
			}
			if req.PeekWindowTopOffsetPx != nil {
				stateCfg.PeekWindowTopOffsetPx = *req.PeekWindowTopOffsetPx
				stateCfg.EffectiveWindowTopOffPx = *req.PeekWindowTopOffsetPx
			}
			if req.PeekTaskbarOffsetPx != nil {
				stateCfg.PeekTaskbarOffsetPx = *req.PeekTaskbarOffsetPx
				stateCfg.EffectiveTaskbarOffsetPx = *req.PeekTaskbarOffsetPx
			}
			return stateCfg, nil
		},
		OnTriggerBehavior: func(beh string) error {
			lastBeh = beh
			return nil
		},
	})
	srv := httptest.NewServer(r.Handler())
	defer srv.Close()

	// Valid partial update.
	req, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/config", strings.NewReader(`{"peekSideOffsetPx":10,"peekWindowTopOffsetPx":6,"peekTaskbarOffsetPx":-4}`))
	req.Header.Set("Authorization", "Bearer tok")
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /v1/config failed: %v %v", err, resp)
	}
	var got RuntimeConfigResponse
	_ = json.NewDecoder(resp.Body).Decode(&got)
	_ = resp.Body.Close()
	if got.PeekSideOffsetPx != 10 || got.PeekWindowTopOffsetPx != 6 || got.PeekTaskbarOffsetPx != -4 {
		t.Fatalf("unexpected config response: %+v", got)
	}

	// Out-of-bounds value returns 422.
	reqBad, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/config", strings.NewReader(`{"peekSideOffsetPx":999}`))
	reqBad.Header.Set("Authorization", "Bearer tok")
	badResp, err := http.DefaultClient.Do(reqBad)
	if err != nil || badResp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for out-of-range offset, got %v %v", err, badResp)
	}
	_ = badResp.Body.Close()

	// Trigger behavior.
	reqBeh, _ := http.NewRequest(http.MethodPost, srv.URL+"/v1/behavior", strings.NewReader(`{"behavior":"peek_left"}`))
	reqBeh.Header.Set("Authorization", "Bearer tok")
	behResp, err := http.DefaultClient.Do(reqBeh)
	if err != nil || behResp.StatusCode != http.StatusOK || lastBeh != "peek_left" {
		t.Fatalf("POST /v1/behavior failed: err=%v resp=%v lastBeh=%q", err, behResp, lastBeh)
	}
	_ = behResp.Body.Close()
}
