package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/eventflow"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// ServerConfig configures the embedded single-process AAF local API server.
type ServerConfig struct {
	Version       string
	Token         string
	DebugNoAuth   bool
	Flow          *eventflow.Engine
	Packs         *avatar.Store
	OnPackSwap    func(*avatar.Pack)
	OnPackInstall func(archivePath string) error
}

type HealthResponse struct {
	OK              bool                  `json:"ok"`
	Version         string                `json:"version"`
	ProtocolVersion string                `json:"protocolVersion"`
	ActiveCount     int                   `json:"activeCount"`
	UnreadCount     int                   `json:"unreadCount"`
	ActivePack      *schema.ActivePackRef `json:"activePack,omitempty"`
}

type MarkReadRequest struct {
	SessionKey string `json:"sessionKey,omitempty" doc:"Composite '<adapterId>:<sessionId>' key; omit to mark all read"`
	AdapterID  string `json:"adapterId,omitempty" doc:"Optional adapterId paired with sessionId"`
	SessionID  string `json:"sessionId,omitempty" doc:"Optional sessionId paired with adapterId"`
}

type PacksResponse struct {
	ActiveID string               `json:"activeId,omitempty"`
	Packs    []avatar.PackSummary `json:"packs"`
}

type ActivatePackRequest struct {
	ID string `json:"id" doc:"Installed avatar pack meta.id to activate"`
}

func (r ActivatePackRequest) Validate() []schema.ValidationIssue {
	if strings.TrimSpace(r.ID) == "" {
		return []schema.ValidationIssue{{Loc: []string{"body", "id"}, Msg: "id is required", Type: "missing"}}
	}
	return nil
}

type PreviewPackRequest struct {
	DraftDir string       `json:"draftDir,omitempty" doc:"Unpacked Studio draft directory containing avatar.toml"`
	State    schema.State `json:"state,omitempty" doc:"Optional simulated state to trigger in preview"`
	Clear    bool         `json:"clear,omitempty" doc:"Set true to exit preview and restore regular active pack"`
}

type InstallPackRequest struct {
	ArchivePath string `json:"archivePath" doc:"Local path to a validated .aafpack archive to install"`
	Activate    bool   `json:"activate,omitempty" doc:"Set true to immediately activate the newly installed pack"`
}

func (r InstallPackRequest) Validate() []schema.ValidationIssue {
	if strings.TrimSpace(r.ArchivePath) == "" {
		return []schema.ValidationIssue{{Loc: []string{"body", "archivePath"}, Msg: "archivePath is required", Type: "missing"}}
	}
	return nil
}

// NewServer constructs the full AAF v1 Router wired to core/eventflow and core/avatar.
func NewServer(cfg ServerConfig) *Router {
	ver := cfg.Version
	if ver == "" {
		ver = "0.1.0"
	}
	r := NewRouter("AAF Local API", ver, cfg.Token, cfg.DebugNoAuth)

	Get(r, "/v1/health", "Runtime health, active session counters, and active avatar pack", false,
		func(_ context.Context) (HealthResponse, error) {
			cur := cfg.Flow.Current()
			var activeRef *schema.ActivePackRef
			if cfg.Packs != nil {
				if p := cfg.Packs.Active(); p != nil {
					activeRef = &schema.ActivePackRef{
						ID:      p.Config.Meta.ID,
						Name:    p.Config.Meta.Name,
						Version: p.Config.Meta.Version,
					}
				}
			}
			return HealthResponse{
				OK:              true,
				Version:         ver,
				ProtocolVersion: schema.ProtocolVersion,
				ActiveCount:     cur.ActiveCount,
				UnreadCount:     len(cur.Unread),
				ActivePack:      activeRef,
			}, nil
		})

	Post(r, "/v1/events", "Ingest a canonical ADE session state event", true,
		func(_ context.Context, ev schema.Event) (schema.FlowEvent, error) {
			return cfg.Flow.Ingest(ev), nil
		})

	Get(r, "/v1/sessions", "Fetch current aggregate state, unread queue, and active multi-agent sessions", false,
		func(_ context.Context) (schema.FlowEvent, error) {
			return cfg.Flow.Current(), nil
		})

	Post(r, "/v1/sessions/read", "Mark one session or all sessions as read", true,
		func(_ context.Context, req MarkReadRequest) (schema.FlowEvent, error) {
			key := strings.TrimSpace(req.SessionKey)
			if key == "" && strings.TrimSpace(req.SessionID) != "" {
				key = schema.MakeSessionKey(req.AdapterID, req.SessionID)
			}
			return cfg.Flow.MarkRead(key), nil
		})

	Get(r, "/v1/packs", "List installed .aafpack avatar packs", false,
		func(_ context.Context) (PacksResponse, error) {
			if cfg.Packs == nil {
				return PacksResponse{}, nil
			}
			activeID := ""
			if p := cfg.Packs.Active(); p != nil {
				activeID = p.Config.Meta.ID
			}
			return PacksResponse{
				ActiveID: activeID,
				Packs:    cfg.Packs.List(),
			}, nil
		})

	Post(r, "/v1/packs/activate", "Hot-switch the active avatar pack without restarting runtime", true,
		func(_ context.Context, req ActivatePackRequest) (avatar.PackSummary, error) {
			if cfg.Packs == nil {
				return avatar.PackSummary{}, &HTTPError{Code: http.StatusNotFound, Message: "pack store unavailable"}
			}
			p, err := cfg.Packs.Activate(strings.TrimSpace(req.ID))
			if err != nil {
				return avatar.PackSummary{}, &HTTPError{Code: http.StatusNotFound, Message: err.Error()}
			}
			if cfg.OnPackSwap != nil {
				cfg.OnPackSwap(p)
			}
			return p.Summary(), nil
		})

	Post(r, "/v1/packs/preview", "Mount or clear an unpacked AAF Studio draft directory for live preview", true,
		func(_ context.Context, req PreviewPackRequest) (avatar.PackSummary, error) {
			if cfg.Packs == nil {
				return avatar.PackSummary{}, &HTTPError{Code: http.StatusNotFound, Message: "pack store unavailable"}
			}
			if req.Clear {
				cfg.Packs.ClearPreview()
				if p := cfg.Packs.Active(); p != nil {
					if cfg.OnPackSwap != nil {
						cfg.OnPackSwap(p)
					}
					return p.Summary(), nil
				}
				return avatar.PackSummary{}, nil
			}
			if strings.TrimSpace(req.DraftDir) == "" {
				return avatar.PackSummary{}, &HTTPError{
					Code:    http.StatusUnprocessableEntity,
					Message: "validation_error",
					Detail:  []schema.ValidationIssue{{Loc: []string{"body", "draftDir"}, Msg: "draftDir is required unless clear=true", Type: "missing"}},
				}
			}
			p, err := cfg.Packs.PreviewDir(req.DraftDir)
			if err != nil {
				return avatar.PackSummary{}, &HTTPError{
					Code:    http.StatusUnprocessableEntity,
					Message: "invalid_pack",
					Detail:  []schema.ValidationIssue{{Loc: []string{"body", "draftDir"}, Msg: err.Error(), Type: "pack_validation"}},
				}
			}
			if cfg.OnPackSwap != nil {
				cfg.OnPackSwap(p)
			}
			if req.State != "" {
				cfg.Flow.Ingest(schema.Event{
					AdapterID:   "studio",
					SourceLabel: "Studio",
					SessionID:   "preview",
					Title:       "Studio 预览",
					State:       req.State,
					Reason:      "immediate",
				})
			}
			return p.Summary(), nil
		})

	Post(r, "/v1/packs/install", "Install an .aafpack archive into the runtime store and optionally hot-activate it", true,
		func(_ context.Context, req InstallPackRequest) (avatar.PackSummary, error) {
			if cfg.Packs == nil {
				return avatar.PackSummary{}, &HTTPError{Code: http.StatusNotFound, Message: "pack store unavailable"}
			}
			arch := strings.TrimSpace(req.ArchivePath)
			p, err := cfg.Packs.InstallArchive(arch)
			if err != nil {
				return avatar.PackSummary{}, &HTTPError{
					Code:    http.StatusUnprocessableEntity,
					Message: "invalid_pack",
					Detail:  []schema.ValidationIssue{{Loc: []string{"body", "archivePath"}, Msg: err.Error(), Type: "pack_validation"}},
				}
			}
			if cfg.OnPackInstall != nil {
				_ = cfg.OnPackInstall(arch)
			}
			if req.Activate {
				if activated, err := cfg.Packs.Activate(p.Config.Meta.ID); err == nil {
					p = activated
					if cfg.OnPackSwap != nil {
						cfg.OnPackSwap(p)
					}
				}
			}
			return p.Summary(), nil
		})

	r.HandleRaw(http.MethodGet, "/v1/stream", "Real-time SSE stream of FlowEvent updates", false,
		func(w http.ResponseWriter, req *http.Request) {
			flusher, ok := w.(http.Flusher)
			if !ok {
				writeError(w, http.StatusInternalServerError, "streaming unsupported", nil)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Connection", "keep-alive")

			ch, unsub := cfg.Flow.Subscribe()
			defer unsub()

			send := func(ev schema.FlowEvent) {
				raw, err := json.Marshal(ev)
				if err != nil {
					return
				}
				_, _ = fmt.Fprintf(w, "event: flow\ndata: %s\n\n", raw)
				flusher.Flush()
			}
			send(cfg.Flow.Current())

			tk := time.NewTicker(25 * time.Second)
			defer tk.Stop()
			for {
				select {
				case <-req.Context().Done():
					return
				case ev, open := <-ch:
					if !open {
						return
					}
					send(ev)
				case <-tk.C:
					_, _ = fmt.Fprint(w, ": ping\n\n")
					flusher.Flush()
				}
			}
		})

	return r
}
