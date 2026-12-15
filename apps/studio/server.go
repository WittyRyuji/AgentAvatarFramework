package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/adapters/common"
	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

//go:embed web
var studioWebFS embed.FS

// StudioServer wires the embedded visual Studio frontend and its loopback JSON API.
type StudioServer struct {
	Workspace     *Workspace
	DiscoveryPath string
	HTTPClient    *http.Client
}

func NewStudioServer(ws *Workspace, discoveryPath string) *StudioServer {
	return &StudioServer{
		Workspace:     ws,
		DiscoveryPath: discoveryPath,
		HTTPClient:    &http.Client{Timeout: 4 * time.Second},
	}
}

func (s *StudioServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/studio/api/runtime/status", s.handleRuntimeStatus)
	mux.HandleFunc("/studio/api/runtime/config", s.handleRuntimeConfig)
	mux.HandleFunc("/studio/api/runtime/behavior", s.handleRuntimeBehavior)
	mux.HandleFunc("/studio/api/projects", s.handleProjectsRoot)
	mux.HandleFunc("/studio/api/projects/new", s.handleProjectNew)
	mux.HandleFunc("/studio/api/projects/import", s.handleProjectImport)
	mux.HandleFunc("/studio/api/projects/", s.handleProjectSubroute)
	mux.HandleFunc("/studio/api/exports/", s.handleDownloadExport)

	sub, err := fs.Sub(studioWebFS, "web")
	if err == nil {
		static := http.FileServer(http.FS(sub))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
			w.Header().Set("Pragma", "no-cache")
			static.ServeHTTP(w, r)
		})
	}
	return mux
}

func (s *StudioServer) discoverRuntime() (*common.Client, schema.RuntimeDiscovery, bool) {
	cli, disc, err := common.DiscoverClient(s.DiscoveryPath, 1500*time.Millisecond)
	if err != nil {
		return nil, schema.RuntimeDiscovery{}, false
	}
	return cli, disc, true
}

func (s *StudioServer) postRuntimeJSON(path string, payload any) (int, []byte, error) {
	cli, _, ok := s.discoverRuntime()
	if !ok {
		return 0, nil, fmt.Errorf("未检测到运行中的 aaf-runtime（请先启动 aaf-runtime.exe）")
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return 0, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	url := strings.TrimRight(cli.BaseURL, "/") + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if cli.Token != "" {
		req.Header.Set("Authorization", "Bearer "+cli.Token)
	}
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return resp.StatusCode, raw, nil
}

func (s *StudioServer) handleRuntimeStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeStudioError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	cli, disc, ok := s.discoverRuntime()
	if !ok {
		writeStudioJSON(w, http.StatusOK, map[string]any{"online": false})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 1500*time.Millisecond)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(cli.BaseURL, "/")+"/v1/health", nil)
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		writeStudioJSON(w, http.StatusOK, map[string]any{"online": false, "addr": disc.Addr})
		return
	}
	defer func() { _ = resp.Body.Close() }()
	var health map[string]any
	_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&health)
	writeStudioJSON(w, http.StatusOK, map[string]any{
		"online": resp.StatusCode == http.StatusOK,
		"addr":   disc.Addr,
		"pid":    disc.PID,
		"health": health,
	})
}

func (s *StudioServer) handleRuntimeConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		cli, _, ok := s.discoverRuntime()
		if !ok {
			writeStudioError(w, http.StatusBadGateway, "未检测到运行中的 aaf-runtime")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(cli.BaseURL, "/")+"/v1/config", nil)
		if err != nil {
			writeStudioError(w, http.StatusInternalServerError, err.Error())
			return
		}
		resp, err := s.HTTPClient.Do(req)
		if err != nil {
			writeStudioError(w, http.StatusBadGateway, err.Error())
			return
		}
		defer func() { _ = resp.Body.Close() }()
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(resp.StatusCode)
		_, _ = w.Write(raw)

	case http.MethodPost:
		var payload map[string]any
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&payload); err != nil {
			writeStudioError(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		code, raw, err := s.postRuntimeJSON("/v1/config", payload)
		if err != nil {
			writeStudioError(w, http.StatusBadGateway, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write(raw)

	default:
		writeStudioError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (s *StudioServer) handleRuntimeBehavior(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeStudioError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var payload map[string]any
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&payload); err != nil {
		writeStudioError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	code, raw, err := s.postRuntimeJSON("/v1/behavior", payload)
	if err != nil {
		writeStudioError(w, http.StatusBadGateway, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_, _ = w.Write(raw)
}

func (s *StudioServer) handleProjectsRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeStudioError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	projects, installed, err := s.Workspace.ListProjects()
	if err != nil {
		writeStudioError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeStudioJSON(w, http.StatusOK, map[string]any{
		"projects":  projects,
		"installed": installed,
	})
}

func (s *StudioServer) handleProjectNew(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeStudioError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Author string `json:"author"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeStudioError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	detail, err := s.Workspace.CreateProject(req.ID, req.Name, req.Author)
	if err != nil {
		writeStudioError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeStudioJSON(w, http.StatusCreated, detail)
}

func (s *StudioServer) handleProjectImport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeStudioError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(256 << 20); err != nil {
			writeStudioError(w, http.StatusBadRequest, "parse upload: "+err.Error())
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeStudioError(w, http.StatusBadRequest, "missing file field")
			return
		}
		defer func() { _ = file.Close() }()
		tmpFile, err := os.CreateTemp("", "aaf-upload-*.aafpack")
		if err != nil {
			writeStudioError(w, http.StatusInternalServerError, err.Error())
			return
		}
		tmpPath := tmpFile.Name()
		defer func() { _ = os.Remove(tmpPath) }()
		if _, err := io.Copy(tmpFile, file); err != nil {
			_ = tmpFile.Close()
			writeStudioError(w, http.StatusInternalServerError, err.Error())
			return
		}
		_ = tmpFile.Close()
		newID := strings.TrimSpace(r.FormValue("id"))
		if newID == "" && hdr != nil {
			newID = strings.TrimSuffix(hdr.Filename, filepath.Ext(hdr.Filename))
		}
		detail, err := s.Workspace.ImportFromPath(tmpPath, newID)
		if err != nil {
			writeStudioError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeStudioJSON(w, http.StatusCreated, detail)
		return
	}

	var req struct {
		SourcePath string `json:"sourcePath"`
		ID         string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeStudioError(w, http.StatusBadRequest, "invalid json: "+err.Error())
		return
	}
	detail, err := s.Workspace.ImportFromPath(req.SourcePath, req.ID)
	if err != nil {
		writeStudioError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeStudioJSON(w, http.StatusCreated, detail)
}

func (s *StudioServer) handleProjectSubroute(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/studio/api/projects/")
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	if id == "" {
		writeStudioError(w, http.StatusNotFound, "missing project id")
		return
	}
	sub := ""
	if len(parts) == 2 {
		sub = parts[1]
	}

	switch {
	case sub == "" && r.Method == http.MethodGet:
		detail, err := s.Workspace.LoadProject(id)
		if err != nil {
			writeStudioError(w, http.StatusNotFound, err.Error())
			return
		}
		writeStudioJSON(w, http.StatusOK, detail)

	case sub == "" && r.Method == http.MethodDelete:
		if err := s.Workspace.DeleteProject(id); err != nil {
			writeStudioError(w, http.StatusNotFound, err.Error())
			return
		}
		writeStudioJSON(w, http.StatusOK, map[string]any{"ok": true, "deleted": id})

	case sub == "config" && r.Method == http.MethodPut:
		var req struct {
			Config          avatar.AvatarConfig               `json:"config"`
			Dialogues       avatar.DialoguesConfig            `json:"dialogues"`
			LocaleDialogues map[string]avatar.DialoguesConfig `json:"localeDialogues"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 8<<20)).Decode(&req); err != nil {
			writeStudioError(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		detail, err := s.Workspace.SaveProject(id, req.Config, req.Dialogues, req.LocaleDialogues)
		if err != nil {
			writeStudioError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeStudioJSON(w, http.StatusOK, detail)

	case sub == "assets" && r.Method == http.MethodPost:
		if err := r.ParseMultipartForm(128 << 20); err != nil {
			writeStudioError(w, http.StatusBadRequest, "parse upload: "+err.Error())
			return
		}
		file, hdr, err := r.FormFile("file")
		if err != nil {
			writeStudioError(w, http.StatusBadRequest, "missing file")
			return
		}
		defer func() { _ = file.Close() }()
		item, err := s.Workspace.SaveAsset(id, hdr.Filename, file)
		if err != nil {
			writeStudioError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeStudioJSON(w, http.StatusCreated, item)

	case sub == "assets/sequence" && r.Method == http.MethodPost:
		if err := r.ParseMultipartForm(256 << 20); err != nil {
			writeStudioError(w, http.StatusBadRequest, "parse sequence upload: "+err.Error())
			return
		}
		files := r.MultipartForm.File["frames"]
		if len(files) == 0 {
			files = r.MultipartForm.File["file"]
		}
		item, err := s.Workspace.SaveSequence(id, r.FormValue("name"), files)
		if err != nil {
			writeStudioError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeStudioJSON(w, http.StatusCreated, item)

	case sub == "assets/delete" && r.Method == http.MethodPost:
		var req struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
			writeStudioError(w, http.StatusBadRequest, "invalid json: "+err.Error())
			return
		}
		if err := s.Workspace.DeleteAsset(id, req.Path); err != nil {
			writeStudioError(w, http.StatusBadRequest, err.Error())
			return
		}
		detail, err := s.Workspace.LoadProject(id)
		if err != nil {
			writeStudioError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeStudioJSON(w, http.StatusOK, detail)

	case strings.HasPrefix(sub, "files/") && r.Method == http.MethodGet:
		rel := strings.TrimPrefix(sub, "files/")
		full, err := s.Workspace.ResolveFile(id, rel)
		if err != nil {
			writeStudioError(w, http.StatusNotFound, err.Error())
			return
		}
		http.ServeFile(w, r, full)

	case sub == "preview" && r.Method == http.MethodPost:
		var req struct {
			State string `json:"state"`
			Clear bool   `json:"clear"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
		dir, err := s.Workspace.projectDir(id)
		if err != nil {
			writeStudioError(w, http.StatusBadRequest, err.Error())
			return
		}
		payload := map[string]any{
			"draftDir": dir,
			"state":    req.State,
			"clear":    req.Clear,
		}
		code, raw, err := s.postRuntimeJSON("/v1/packs/preview", payload)
		if err != nil {
			writeStudioError(w, http.StatusBadGateway, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write(raw)

	case sub == "simulate" && r.Method == http.MethodPost:
		var req struct {
			State      string `json:"state"`
			Title      string `json:"title"`
			MultiAgent bool   `json:"multiAgent"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
		if req.MultiAgent {
			demos := []schema.Event{
				{AdapterID: "studio", SourceLabel: "AG", SessionID: "sim-1", Title: "代码架构重构", State: schema.StateWorking, Reason: "immediate"},
				{AdapterID: "studio", SourceLabel: "Codex", SessionID: "sim-2", Title: "单元测试生成", State: schema.StateDone, Reason: "immediate"},
				{AdapterID: "studio", SourceLabel: "DSH", SessionID: "sim-3", Title: "数据库迁移确认", State: schema.StateAsking, Question: "是否允许执行迁移脚本？", Reason: "immediate"},
			}
			for _, ev := range demos {
				if _, _, err := s.postRuntimeJSON("/v1/events", ev); err != nil {
					writeStudioError(w, http.StatusBadGateway, err.Error())
					return
				}
			}
			writeStudioJSON(w, http.StatusOK, map[string]any{"ok": true, "sent": len(demos)})
			return
		}
		st := schema.NormalizeState(req.State)
		if st == "" {
			st = schema.StateIdle
		}
		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = "Studio 状态模拟"
		}
		ev := schema.Event{
			AdapterID:   "studio",
			SourceLabel: "Studio",
			SessionID:   "preview",
			Title:       title,
			State:       st,
			Reason:      "immediate",
		}
		code, raw, err := s.postRuntimeJSON("/v1/events", ev)
		if err != nil {
			writeStudioError(w, http.StatusBadGateway, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_, _ = w.Write(raw)

	case sub == "export" && r.Method == http.MethodPost:
		var req struct {
			Install  bool `json:"install"`
			Activate bool `json:"activate"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req)
		pack, outPath, sz, err := s.Workspace.ExportPack(id)
		if err != nil {
			writeStudioError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		resp := map[string]any{
			"ok":          true,
			"id":          pack.Config.Meta.ID,
			"name":        pack.Config.Meta.Name,
			"version":     pack.Config.Meta.Version,
			"archivePath": outPath,
			"sizeBytes":   sz,
			"downloadUrl": "/studio/api/exports/" + filepath.Base(outPath),
		}
		if req.Install {
			code, raw, rtErr := s.postRuntimeJSON("/v1/packs/install", map[string]any{
				"archivePath": outPath,
				"activate":    req.Activate,
			})
			if rtErr != nil {
				resp["installError"] = rtErr.Error()
			} else if code >= 300 {
				resp["installError"] = fmt.Sprintf("runtime HTTP %d: %s", code, string(raw))
			} else {
				resp["installed"] = true
				resp["activated"] = req.Activate
			}
		}
		writeStudioJSON(w, http.StatusOK, resp)

	default:
		writeStudioError(w, http.StatusNotFound, "unknown project endpoint")
	}
}

func (s *StudioServer) handleDownloadExport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeStudioError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	name := filepath.Base(strings.TrimPrefix(r.URL.Path, "/studio/api/exports/"))
	if name == "" || name == "." || !strings.HasSuffix(strings.ToLower(name), ".aafpack") {
		writeStudioError(w, http.StatusNotFound, "not found")
		return
	}
	full := filepath.Join(s.Workspace.exportsDir(), name)
	if _, err := os.Stat(full); err != nil {
		writeStudioError(w, http.StatusNotFound, "export file not found")
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
	http.ServeFile(w, r, full)
}

func writeStudioJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeStudioError(w http.ResponseWriter, code int, msg string) {
	writeStudioJSON(w, code, map[string]any{"error": msg})
}
