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
	Packs               *avatar.Store
	OnPackSwap          func(*avatar.Pack)
	OnBeforePackInstall func(archivePath string)
	OnPackInstall       func(archivePath string) error
	OnGetConfig         func() RuntimeConfigResponse
	OnUpdateConfig      func(UpdateConfigRequest) (RuntimeConfigResponse, error)
	OnTriggerBehavior   func(behavior string) error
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

// RuntimeConfigResponse reports user-tunable desktop runtime settings and effective peek offsets.
type RuntimeConfigResponse struct {
	Width                    int                   `json:"width"`
	Height                   int                   `json:"height"`
	AudioVolume              int                   `json:"audioVolume"`
	StrollEnabled            bool                  `json:"strollEnabled"`
	Pinned                   bool                  `json:"pinned"`
	IdleFrequency            string                `json:"idleFrequency"`
	SelfName                 string                `json:"selfName"`
	UserName                 string                `json:"userName"`
	PowerSaverFPS            bool                  `json:"powerSaverFps"`
	Behavior                 string                `json:"behavior,omitempty"`
	ActivePack               *schema.ActivePackRef `json:"activePack,omitempty"`
	PeekSideOffsetPx         int                   `json:"peekSideOffsetPx"`
	PeekWindowTopOffsetPx    int                   `json:"peekWindowTopOffsetPx"`
	PeekTaskbarOffsetPx      int                   `json:"peekTaskbarOffsetPx"`
	PackAnchors              avatar.AnchorsConfig  `json:"packAnchors"`
	EffectiveSideOffsetPx    int                   `json:"effectiveSideOffsetPx"`
	EffectiveWindowTopOffPx  int                   `json:"effectiveWindowTopOffsetPx"`
	EffectiveTaskbarOffsetPx int                   `json:"effectiveTaskbarOffsetPx"`
}

// UpdateConfigRequest updates one or more runtime preferences live without restarting aaf-runtime.
type UpdateConfigRequest struct {
	AudioVolume           *int    `json:"audioVolume,omitempty" doc:"Voice volume 0..100"`
	StrollEnabled         *bool   `json:"strollEnabled,omitempty" doc:"Enable autonomous stroll & edge peeks"`
	Pinned                *bool   `json:"pinned,omitempty" doc:"Keep avatar window always on top"`
	IdleFrequency         *string `json:"idleFrequency,omitempty" doc:"quiet | relaxed | normal | lively"`
	SelfName              *string `json:"selfName,omitempty" doc:"Override avatar self-reference name (%Self%)"`
	UserName              *string `json:"userName,omitempty" doc:"Override user display name (%User%)"`
	PowerSaverFPS         *bool   `json:"powerSaverFps,omitempty" doc:"Cap idle render FPS for lower GPU/CPU power"`
	PeekSideOffsetPx      *int    `json:"peekSideOffsetPx,omitempty" doc:"Mirrored horizontal pixel offset for side peeks (+px tucks deeper into edge: right +px / left -px; -px pulls inward), range [-200, 200]"`
	PeekWindowTopOffsetPx *int    `json:"peekWindowTopOffsetPx,omitempty" doc:"Vertical pixel offset for window-top peek (+px down, -px up), range [-200, 200]"`
	PeekTaskbarOffsetPx   *int    `json:"peekTaskbarOffsetPx,omitempty" doc:"Vertical pixel offset for taskbar peek (+px down, -px up), range [-200, 200]"`
}

func (r UpdateConfigRequest) Validate() []schema.ValidationIssue {
	var issues []schema.ValidationIssue
	check := func(name string, p *int, lo, hi int) {
		if p != nil && (*p < lo || *p > hi) {
			issues = append(issues, schema.ValidationIssue{
				Loc:  []string{"body", name},
				Msg:  fmt.Sprintf("must be between %d and %d", lo, hi),
				Type: "value_error",
			})
		}
	}
	check("audioVolume", r.AudioVolume, 0, 100)
	check("peekSideOffsetPx", r.PeekSideOffsetPx, -200, 200)
	check("peekWindowTopOffsetPx", r.PeekWindowTopOffsetPx, -200, 200)
	check("peekTaskbarOffsetPx", r.PeekTaskbarOffsetPx, -200, 200)
	if r.IdleFrequency != nil {
		switch strings.ToLower(strings.TrimSpace(*r.IdleFrequency)) {
		case "quiet", "relaxed", "normal", "lively":
		default:
			issues = append(issues, schema.ValidationIssue{
				Loc:  []string{"body", "idleFrequency"},
				Msg:  "must be one of quiet, relaxed, normal, lively",
				Type: "value_error",
			})
		}
	}
	return issues
}

// TriggerBehaviorRequest asks the desktop runtime to enter an idle posture (e.g. for live alignment calibration).
type TriggerBehaviorRequest struct {
	Behavior string `json:"behavior" doc:"home | stroll | peek_side | peek_left | peek_right | peek_bottom | peek_window_top"`
}

func (r TriggerBehaviorRequest) Validate() []schema.ValidationIssue {
	switch strings.ToLower(strings.TrimSpace(r.Behavior)) {
	case "home", "stroll", "peek_side", "peek_left", "peek_right", "peek_bottom", "peek_window_top":
		return nil
	default:
		return []schema.ValidationIssue{{
			Loc:  []string{"body", "behavior"},
			Msg:  "must be one of home, stroll, peek_side, peek_left, peek_right, peek_bottom, peek_window_top",
			Type: "value_error",
		}}
	}
}

type TriggerBehaviorResponse struct {
	OK       bool   `json:"ok"`
	Behavior string `json:"behavior"`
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
			if cfg.OnBeforePackInstall != nil {
				cfg.OnBeforePackInstall(arch)
			}
			p, err := cfg.Packs.InstallArchive(arch)
			if err != nil {
				if cur := cfg.Packs.Active(); cur != nil && cfg.OnPackSwap != nil {
					cfg.OnPackSwap(cur)
				}
				return avatar.PackSummary{}, &HTTPError{
					Code:    http.StatusUnprocessableEntity,
					Message: "invalid_pack",
					Detail:  []schema.ValidationIssue{{Loc: []string{"body", "archivePath"}, Msg: err.Error(), Type: "pack_validation"}},
				}
			}
			if cfg.OnPackInstall != nil {
				_ = cfg.OnPackInstall(arch)
			}
			cur := cfg.Packs.Active()
			if req.Activate || (cur != nil && cur.Config.Meta.ID == p.Config.Meta.ID) {
				if activated, err := cfg.Packs.Activate(p.Config.Meta.ID); err == nil {
					p = activated
					if cfg.OnPackSwap != nil {
						cfg.OnPackSwap(p)
					}
				}
			}
			return p.Summary(), nil
		})

	Get(r, "/v1/config", "Read desktop runtime preferences and peek pixel fine-tuning offsets", false,
		func(_ context.Context) (RuntimeConfigResponse, error) {
			if cfg.OnGetConfig == nil {
				return RuntimeConfigResponse{}, &HTTPError{Code: http.StatusNotImplemented, Message: "runtime config unavailable"}
			}
			return cfg.OnGetConfig(), nil
		})

	Post(r, "/v1/config", "Update desktop runtime peek pixel offsets live and persist to config.toml", true,
		func(_ context.Context, req UpdateConfigRequest) (RuntimeConfigResponse, error) {
			if cfg.OnUpdateConfig == nil {
				return RuntimeConfigResponse{}, &HTTPError{Code: http.StatusNotImplemented, Message: "runtime config unavailable"}
			}
			return cfg.OnUpdateConfig(req)
		})

	Post(r, "/v1/behavior", "Trigger a desktop posture (home / peek_left / peek_right / peek_window_top / peek_bottom / stroll)", true,
		func(_ context.Context, req TriggerBehaviorRequest) (TriggerBehaviorResponse, error) {
			if cfg.OnTriggerBehavior == nil {
				return TriggerBehaviorResponse{}, &HTTPError{Code: http.StatusNotImplemented, Message: "behavior control unavailable"}
			}
			beh := strings.ToLower(strings.TrimSpace(req.Behavior))
			if err := cfg.OnTriggerBehavior(beh); err != nil {
				return TriggerBehaviorResponse{}, &HTTPError{Code: http.StatusBadRequest, Message: err.Error()}
			}
			return TriggerBehaviorResponse{OK: true, Behavior: beh}, nil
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
