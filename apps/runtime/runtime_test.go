package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/api"
	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/eventflow"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
	"github.com/WittyRyuji/AgentAvatarFramework/core/stage"
	"github.com/WittyRyuji/AgentAvatarFramework/platform/stub"
)

func TestSingleProcessEndToEndFlowAPIStageAndWisps(t *testing.T) {
	tmp := t.TempDir()
	store := avatar.NewStore(filepath.Join(tmp, "cache"))
	minDir := filepath.Join("..", "..", "examples", "minimal-avatar")
	pack, err := store.RegisterDir(minDir)
	if err != nil {
		t.Fatalf("load minimal-avatar: %v", err)
	}

	flow := eventflow.New(eventflow.Options{DoneDebounce: -1, DoneSettle: -1})
	defer flow.Close()

	st := stage.New(stage.StageOptions{
		Pack:       pack,
		Config:     stage.DefaultRuntimeConfig(),
		ConfigPath: filepath.Join(tmp, "config.toml"),
		Media:      stub.MediaPlayer{},
		Audio:      stub.AudioPlayer{},
		Navigator:  stub.HostNavigator{},
	})

	ch, unsub := flow.Subscribe()
	defer unsub()
	go func() {
		for ev := range ch {
			st.ApplyFlowEvent(ev)
		}
	}()

	router := api.NewServer(api.ServerConfig{
		Version: "0.2.0",
		Token:   "e2e-token",
		Flow:    flow,
		Packs:   store,
		OnPackSwap: func(p *avatar.Pack) {
			st.ApplyPack(p)
		},
	})
	ts := httptest.NewServer(router.Handler())
	defer ts.Close()

	postEvent := func(ev schema.Event) {
		b, _ := json.Marshal(ev)
		req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/events", bytes.NewReader(b))
		req.Header.Set("Authorization", "Bearer e2e-token")
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST /v1/events: %v", err)
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("POST /v1/events status=%d", resp.StatusCode)
		}
	}

	// Simulate 3 concurrent ADEs pushing events into the single-process runtime.
	postEvent(schema.Event{AdapterID: "antigravity", SourceLabel: "AG", SessionID: "s1", State: schema.StateWorking, Title: "AAF Phase 2"})
	postEvent(schema.Event{AdapterID: "wittywork", SourceLabel: "Witty", SessionID: "s2", State: schema.StateDone, Title: "PR Cleanup"})
	postEvent(schema.Event{AdapterID: "codex", SourceLabel: "Codex", SessionID: "s3", State: schema.StateAsking, Title: "DB Schema", Question: "Allow migration?"})

	time.Sleep(60 * time.Millisecond)

	// Priority: Asking > Working > Done
	if got := st.DisplayState(); got != schema.StateAsking {
		t.Fatalf("expected stage displayState=asking, got %q", got)
	}
	if unread := st.UnreadSessions(); len(unread) != 2 {
		t.Fatalf("expected 2 unread sessions (asking + done), got %d", len(unread))
	}
	scene := st.StepMultiAgent(1.5)
	if len(scene.BackWisps)+len(scene.FrontWisps) != 3 {
		t.Fatalf("expected 3 active fairy wisps across 3 ADEs, got %d", len(scene.BackWisps)+len(scene.FrontWisps))
	}

	// Verify OpenAPI 3.1 endpoint works out of the box.
	resp, err := http.Get(ts.URL + "/v1/openapi.json")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /v1/openapi.json failed: err=%v status=%v", err, resp)
	}
	_ = resp.Body.Close()
}

func TestOfficialIrisPackArchiveValidatesIfBuilt(t *testing.T) {
	packPath := filepath.Join("..", "..", "dist", "iris-official-1.0.0.aafpack")
	if _, err := os.Stat(packPath); os.IsNotExist(err) {
		t.Skip("iris-official-1.0.0.aafpack not built locally; skipping archive validation")
	}
	store := avatar.NewStore(filepath.Join(t.TempDir(), "cache"))
	p, err := store.InstallArchive(packPath)
	if err != nil {
		t.Fatalf("InstallArchive(%s) failed: %v", packPath, err)
	}
	if p.Config.Meta.ID != "iris-official" {
		t.Fatalf("expected meta.id=iris-official, got %q", p.Config.Meta.ID)
	}
	if len(p.Config.Hitboxes) != 6 {
		t.Fatalf("expected 6 hitboxes, got %d", len(p.Config.Hitboxes))
	}
	if len(p.Dialogues.States["done"]) != 7 || len(p.Dialogues.States["asking"]) != 4 || len(p.Dialogues.States["error"]) != 4 {
		t.Fatalf("unexpected state dialogue counts: done=%d asking=%d error=%d",
			len(p.Dialogues.States["done"]), len(p.Dialogues.States["asking"]), len(p.Dialogues.States["error"]))
	}
}
