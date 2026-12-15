package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/api"
	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/eventflow"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestStudioFullWorkflowWithLiveRuntimeAPI(t *testing.T) {
	tmp := t.TempDir()

	// 1. Spin up a real in-process AAF Runtime API server + discovery file.
	cacheDir := filepath.Join(tmp, "cache")
	packsDir := filepath.Join(tmp, "packs")
	store := avatar.NewStore(cacheDir)
	flow := eventflow.New(eventflow.Options{})
	defer flow.Close()

	var swappedIDs []string
	const token = "studio-test-token"
	rtRouter := api.NewServer(api.ServerConfig{
		Version: "0.4.0-test",
		Token:   token,
		Flow:    flow,
		Packs:   store,
		OnPackSwap: func(p *avatar.Pack) {
			if p != nil {
				swappedIDs = append(swappedIDs, p.Config.Meta.ID)
			}
		},
		OnPackInstall: func(archivePath string) error {
			_ = os.MkdirAll(packsDir, 0o755)
			raw, err := os.ReadFile(archivePath)
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(packsDir, filepath.Base(archivePath)), raw, 0o644)
		},
	})
	rtSrv := httptest.NewServer(rtRouter.Handler())
	defer rtSrv.Close()

	discPath := filepath.Join(tmp, "runtime.json")
	disc := schema.RuntimeDiscovery{
		Addr:            strings.TrimPrefix(rtSrv.URL, "http://"),
		Token:           token,
		PID:             os.Getpid(),
		ProtocolVersion: schema.ProtocolVersion,
	}
	discBytes, _ := json.Marshal(disc)
	if err := os.WriteFile(discPath, discBytes, 0o600); err != nil {
		t.Fatalf("write runtime.json: %v", err)
	}

	// 2. Spin up AAF Studio server pointed at temp workspace + test runtime.json.
	ws := &Workspace{
		RootDir:  filepath.Join(tmp, "studio"),
		PacksDir: packsDir,
		CacheDir: cacheDir,
	}
	studioSrv := httptest.NewServer(NewStudioServer(ws, discPath).Handler())
	defer studioSrv.Close()

	// 3. Verify embedded web assets serve cleanly.
	for _, p := range []string{"/", "/style.css", "/app.js"} {
		resp, err := http.Get(studioSrv.URL + p)
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s failed: err=%v status=%v", p, err, resp)
		}
		_ = resp.Body.Close()
	}

	// 4. Verify runtime health bridge sees our test runtime online.
	resp, err := http.Get(studioSrv.URL + "/studio/api/runtime/status")
	if err != nil {
		t.Fatalf("runtime status: %v", err)
	}
	var rtStat map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&rtStat)
	_ = resp.Body.Close()
	if rtStat["online"] != true {
		t.Fatalf("expected runtime online=true, got %+v", rtStat)
	}

	// 5. Create brand-new draft project via Studio API.
	createBody := `{"id":"luna-demo","name":"Luna","author":"WittyRyuji"}`
	resp, err = http.Post(studioSrv.URL+"/studio/api/projects/new", "application/json", strings.NewReader(createBody))
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create project failed: err=%v status=%v", err, resp)
	}
	var detail ProjectDetail
	_ = json.NewDecoder(resp.Body).Decode(&detail)
	_ = resp.Body.Close()
	if detail.ID != "luna-demo" || !detail.Validation.Valid || detail.Validation.BackboneReady != 4 {
		t.Fatalf("unexpected new project detail: %+v", detail.Validation)
	}

	// 6. Upload a custom PNG asset via multipart drag-and-drop endpoint.
	var pngBuf bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 16, 16))
	img.SetNRGBA(8, 8, color.NRGBA{140, 120, 250, 255})
	_ = png.Encode(&pngBuf, img)

	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	part, _ := mw.CreateFormFile("file", "custom_idle.png")
	_, _ = part.Write(pngBuf.Bytes())
	_ = mw.Close()

	resp, err = http.Post(studioSrv.URL+"/studio/api/projects/luna-demo/assets", mw.FormDataContentType(), &mp)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("upload asset failed: err=%v status=%v", err, resp)
	}
	var uploaded AssetItem
	_ = json.NewDecoder(resp.Body).Decode(&uploaded)
	_ = resp.Body.Close()
	if uploaded.Path != "assets/anchors/custom_idle.png" || uploaded.Kind != "image" {
		t.Fatalf("unexpected uploaded asset: %+v", uploaded)
	}

	// 7. Update config (use uploaded PNG + calibrated anchors + custom hitbox) and save via PUT.
	detail.Config.States["idle"] = avatar.StateSlot{FallbackImage: uploaded.Path}
	detail.Config.Anchors.WindowTopLedge = 0.412
	detail.Config.Hitboxes = []avatar.HitboxConfig{
		{ID: "headpat", Shape: "rect", UV: []float64{0.25, 0.15, 0.75, 0.35}},
	}
	putPayload, _ := json.Marshal(map[string]any{
		"config":    detail.Config,
		"dialogues": detail.Dialogues,
	})
	putReq, _ := http.NewRequest(http.MethodPut, studioSrv.URL+"/studio/api/projects/luna-demo/config", bytes.NewReader(putPayload))
	putReq.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(putReq)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("save config failed: err=%v status=%v", err, resp)
	}
	_ = resp.Body.Close()

	// 8. Push live draft preview to runtime & verify OnPackSwap + state simulation.
	resp, err = http.Post(studioSrv.URL+"/studio/api/projects/luna-demo/preview", "application/json", strings.NewReader(`{"state":"working"}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("preview push failed: err=%v status=%v", err, resp)
	}
	_ = resp.Body.Close()
	if len(swappedIDs) == 0 || swappedIDs[len(swappedIDs)-1] != "luna-demo" {
		t.Fatalf("expected runtime OnPackSwap with luna-demo, got %v", swappedIDs)
	}
	if cur := flow.Current(); cur.State != schema.StateWorking {
		t.Fatalf("expected runtime flow state=working after preview push, got %s", cur.State)
	}

	// 9. Export + Install + Hot-Activate .aafpack on live runtime!
	resp, err = http.Post(studioSrv.URL+"/studio/api/projects/luna-demo/export", "application/json", strings.NewReader(`{"install":true,"activate":true}`))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("export+install failed: err=%v status=%v", err, resp)
	}
	var expRes map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&expRes)
	_ = resp.Body.Close()
	if expRes["installed"] != true || expRes["activated"] != true {
		t.Fatalf("expected installed=true & activated=true, got %+v", expRes)
	}
	archivePath, _ := expRes["archivePath"].(string)
	if _, err := os.Stat(archivePath); err != nil {
		t.Fatalf("exported archive missing at %s: %v", archivePath, err)
	}

	// Verify download URL works cleanly.
	dlURL, _ := expRes["downloadUrl"].(string)
	resp, err = http.Get(studioSrv.URL + dlURL)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("download export failed: err=%v status=%v", err, resp)
	}
	dlBytes, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if len(dlBytes) < 100 {
		t.Fatalf("unexpectedly small downloaded .aafpack: %d bytes", len(dlBytes))
	}

	// 10. Import the built .aafpack archive back into a cloned draft and verify anchors + hitbox round-trip!
	impBody, _ := json.Marshal(map[string]any{"sourcePath": archivePath, "id": "luna-clone"})
	resp, err = http.Post(studioSrv.URL+"/studio/api/projects/import", "application/json", bytes.NewReader(impBody))
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("import .aafpack failed: err=%v status=%v", err, resp)
	}
	var cloned ProjectDetail
	_ = json.NewDecoder(resp.Body).Decode(&cloned)
	_ = resp.Body.Close()
	if cloned.ID != "luna-clone" || cloned.Config.Anchors.WindowTopLedge != 0.412 || len(cloned.Config.Hitboxes) != 1 {
		t.Fatalf("import round-trip mismatch: id=%s ledge=%.3f hitboxes=%d", cloned.ID, cloned.Config.Anchors.WindowTopLedge, len(cloned.Config.Hitboxes))
	}
}

func TestStudioDeleteAssetAndProjectGuards(t *testing.T) {
	tmp := t.TempDir()
	ws := &Workspace{RootDir: filepath.Join(tmp, "studio")}
	srv := httptest.NewServer(NewStudioServer(ws, filepath.Join(tmp, "missing-rt.json")).Handler())
	defer srv.Close()

	// Verify no-store cache headers on embedded HTML/JS.
	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	_ = resp.Body.Close()
	if cc := resp.Header.Get("Cache-Control"); !strings.Contains(cc, "no-store") {
		t.Fatalf("expected no-store Cache-Control header, got %q", cc)
	}

	// Create draft and confirm starter asset cannot escape assets/ on delete.
	resp, err = http.Post(srv.URL+"/studio/api/projects/new", "application/json", strings.NewReader(`{"id":"guard-test","name":"Guard"}`))
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create draft: err=%v status=%v", err, resp)
	}
	_ = resp.Body.Close()

	for _, bad := range []string{"../avatar.toml", "avatar.toml", "assets/../../x"} {
		body, _ := json.Marshal(map[string]string{"path": bad})
		r, err := http.Post(srv.URL+"/studio/api/projects/guard-test/assets/delete", "application/json", bytes.NewReader(body))
		if err != nil {
			t.Fatalf("delete guard req: %v", err)
		}
		_ = r.Body.Close()
		if r.StatusCode < 400 {
			t.Fatalf("expected 4xx rejecting dangerous delete path %q, got %d", bad, r.StatusCode)
		}
	}

	// Valid delete inside assets/ returns updated ProjectDetail.
	okBody, _ := json.Marshal(map[string]string{"path": "assets/anchors/idle.png"})
	resp, err = http.Post(srv.URL+"/studio/api/projects/guard-test/assets/delete", "application/json", bytes.NewReader(okBody))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 deleting starter asset, err=%v status=%v", err, resp)
	}
	var updated ProjectDetail
	_ = json.NewDecoder(resp.Body).Decode(&updated)
	_ = resp.Body.Close()
	if updated.Validation.Valid {
		t.Fatalf("expected validation to fail once idle.png is deleted")
	}

	// Delete project via HTTP DELETE.
	delReq, _ := http.NewRequest(http.MethodDelete, srv.URL+"/studio/api/projects/guard-test", nil)
	resp, err = http.DefaultClient.Do(delReq)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("DELETE project failed: err=%v status=%v", err, resp)
	}
	_ = resp.Body.Close()

	resp, err = http.Get(srv.URL + "/studio/api/projects/guard-test")
	if err != nil || resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 after project delete, got %v", resp)
	}
	_ = resp.Body.Close()
}

func TestStudioSequenceAndLocaleDialogues(t *testing.T) {
	tmp := t.TempDir()
	ws := &Workspace{RootDir: filepath.Join(tmp, "studio")}
	srv := httptest.NewServer(NewStudioServer(ws, filepath.Join(tmp, "missing-rt.json")).Handler())
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/studio/api/projects/new", "application/json", strings.NewReader(`{"id":"seq-demo","name":"Seq"}`))
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("create draft: err=%v status=%v", err, resp)
	}
	var det ProjectDetail
	_ = json.NewDecoder(resp.Body).Decode(&det)
	_ = resp.Body.Close()

	// Upload a 2-frame PNG sequence via /assets/sequence.
	var pngBuf bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	img.SetNRGBA(2, 2, color.NRGBA{100, 180, 250, 220})
	_ = png.Encode(&pngBuf, img)

	var mp bytes.Buffer
	mw := multipart.NewWriter(&mp)
	_ = mw.WriteField("name", "idle_frames")
	for _, fn := range []string{"0001.png", "0002.png"} {
		fw, _ := mw.CreateFormFile("frames", fn)
		_, _ = fw.Write(pngBuf.Bytes())
	}
	_ = mw.Close()

	resp, err = http.Post(srv.URL+"/studio/api/projects/seq-demo/assets/sequence", mw.FormDataContentType(), &mp)
	if err != nil || resp.StatusCode != http.StatusCreated {
		t.Fatalf("sequence upload failed: err=%v status=%v", err, resp)
	}
	var seqItem AssetItem
	_ = json.NewDecoder(resp.Body).Decode(&seqItem)
	_ = resp.Body.Close()
	if seqItem.Kind != "sequence" || len(seqItem.Frames) != 2 {
		t.Fatalf("unexpected sequence item: %+v", seqItem)
	}

	// Switch renderer to alpha_sequence, bind sequence to idle, add polygon hitbox & en locale dialogue.
	det.Config.Renderer.Type = "alpha_sequence"
	det.Config.States["idle"] = avatar.StateSlot{Loop: &avatar.ClipRef{Src: seqItem.Path, Speed: 1.0}}
	det.Config.Hitboxes = []avatar.HitboxConfig{{
		ID: "tail_poly", Shape: "polygon", Points: [][]float64{{0.3, 0.5}, {0.7, 0.5}, {0.5, 0.8}},
	}}
	det.LocaleDialogues = map[string]avatar.DialoguesConfig{
		"en": {
			Lang: "en",
			States: map[string][]avatar.DialogueEntry{
				"done": {{Text: "Done!"}},
			},
		},
	}
	putBody, _ := json.Marshal(map[string]any{
		"config":          det.Config,
		"dialogues":       det.Dialogues,
		"localeDialogues": det.LocaleDialogues,
	})
	putReq, _ := http.NewRequest(http.MethodPut, srv.URL+"/studio/api/projects/seq-demo/config", bytes.NewReader(putBody))
	putReq.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(putReq)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("save seq/locale config: err=%v status=%v", err, resp)
	}
	var saved ProjectDetail
	_ = json.NewDecoder(resp.Body).Decode(&saved)
	_ = resp.Body.Close()
	if !saved.Validation.Valid || saved.LocaleDialogues["en"].States["done"][0].Text != "Done!" {
		t.Fatalf("expected valid sequence pack + en locale saved, got valid=%v locales=%+v", saved.Validation.Valid, saved.LocaleDialogues)
	}
}
