// Package schema defines vendor-neutral AAF v1 data contracts shared across
// runtime, CLI, Studio, and external ADE adapters. Zero platform or vendor imports.
package schema

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const ProtocolVersion = "1.0"

// State represents an avatar session state.
// The 4 immutable backbone states are idle, working, asking, error.
// "done" is an optional built-in transition state; any other string is treated as a custom state.
type State string

const (
	StateIdle    State = "idle"
	StateWorking State = "working"
	StateAsking  State = "asking"
	StateDone    State = "done"
	StateError   State = "error"
)

// BackboneStates lists the 4 immutable core states every .aafpack must support.
var BackboneStates = []State{StateIdle, StateWorking, StateAsking, StateError}

// IsBackbone reports whether s is one of the 4 immutable core states.
func (s State) IsBackbone() bool {
	switch s {
	case StateIdle, StateWorking, StateAsking, StateError:
		return true
	}
	return false
}

// Normalize canonicalizes state casing and whitespace.
func NormalizeState(raw string) State {
	return State(strings.ToLower(strings.TrimSpace(raw)))
}

// JumpType identifies one of the 4 vendor-neutral host navigation strategies.
type JumpType string

const (
	JumpHTTPCallback JumpType = "http_callback"
	JumpURI          JumpType = "uri"
	JumpWindowFocus  JumpType = "window_focus"
	JumpNone         JumpType = "none"
)

// PaletteJump describes an optional keyboard-palette quick-switch flow (e.g. Ctrl+K)
// layered on top of JumpWindowFocus when a host lacks native URI/HTTP switching.
type PaletteJump struct {
	Shortcut        string `json:"shortcut" doc:"Keyboard shortcut chord, e.g. Ctrl+K"`
	Query           string `json:"query" doc:"Search text typed into the host switcher"`
	TruncatePrefix  int    `json:"truncatePrefix,omitempty" doc:"Optional window-title prefix truncation guard length"`
}

// JumpAction tells the runtime how to navigate back to the originating ADE/session
// without hardcoding any vendor logic inside the runtime core.
type JumpAction struct {
	Type        JumpType       `json:"type" doc:"Navigation strategy: http_callback | uri | window_focus | none"`
	URL         string         `json:"url,omitempty" doc:"Loopback URL for http_callback"`
	Body        map[string]any `json:"body,omitempty" doc:"Optional JSON body posted for http_callback"`
	URI         string         `json:"uri,omitempty" doc:"Deep-link URI for uri strategy (non-file scheme)"`
	HostPID         int            `json:"hostPid,omitempty" doc:"Target host process PID for window_focus"`
	HostExe         string         `json:"hostExe,omitempty" doc:"Target executable basename (e.g. antigravity.exe, codex.exe)"`
	WindowTitle     string         `json:"windowTitle,omitempty" doc:"Expected conversation/window title hint"`
	TargetURLSuffix string         `json:"targetUrlSuffix,omitempty" doc:"Optional accessibility hyperlink URL suffix (e.g. /c/<sessionId>) for direct zero-keystroke invocation"`
	Palette         *PaletteJump   `json:"palette,omitempty" doc:"Optional quick-switcher shortcut flow"`
}

// ValidationIssue mirrors FastAPI's structured 422 validation error item.
type ValidationIssue struct {
	Loc  []string `json:"loc"`
	Msg  string   `json:"msg"`
	Type string   `json:"type"`
}

// APIError is the standard JSON error envelope returned by core/api.
type APIError struct {
	Code   int               `json:"code"`
	Error  string            `json:"error"`
	Detail []ValidationIssue `json:"detail,omitempty"`
}

// Validate checks JumpAction safety invariants (loopback-only callbacks, no file:// URI execution).
func (j *JumpAction) Validate(prefix []string) []ValidationIssue {
	if j == nil || j.Type == "" || j.Type == JumpNone {
		return nil
	}
	var issues []ValidationIssue
	switch j.Type {
	case JumpHTTPCallback:
		if !IsLoopbackHTTPURL(j.URL) {
			issues = append(issues, ValidationIssue{
				Loc:  append(prefix, "url"),
				Msg:  "http_callback url must be an http://127.0.0.1:<port> or http://localhost:<port> loopback URL",
				Type: "value_error",
			})
		}
	case JumpURI:
		u, err := url.Parse(strings.TrimSpace(j.URI))
		scheme := strings.ToLower(u.Scheme)
		if err != nil || scheme == "" || scheme == "file" || scheme == "javascript" || scheme == "vbscript" {
			issues = append(issues, ValidationIssue{
				Loc:  append(prefix, "uri"),
				Msg:  "uri must have a valid non-file custom protocol scheme",
				Type: "value_error",
			})
		}
	case JumpWindowFocus:
		if j.HostPID <= 0 && strings.TrimSpace(j.HostExe) == "" && strings.TrimSpace(j.WindowTitle) == "" {
			issues = append(issues, ValidationIssue{
				Loc:  append(prefix, "hostExe"),
				Msg:  "window_focus requires at least one of hostPid, hostExe, or windowTitle",
				Type: "value_error",
			})
		}
	default:
		issues = append(issues, ValidationIssue{
			Loc:  append(prefix, "type"),
			Msg:  fmt.Sprintf("unsupported jumpAction type %q", j.Type),
			Type: "enum_error",
		})
	}
	return issues
}

// IsLoopbackHTTPURL verifies rawURL targets localhost or 127.0.0.1 over HTTP.
func IsLoopbackHTTPURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || strings.ToLower(u.Scheme) != "http" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return (host == "127.0.0.1" || host == "localhost") && u.Port() != ""
}

// Event is the canonical payload sent to POST /v1/events by any ADE adapter or external script.
type Event struct {
	SchemaVersion   string      `json:"schemaVersion,omitempty" doc:"Protocol schema version (defaults to 1.0)"`
	AdapterID       string      `json:"adapterId" doc:"Source adapter identifier, e.g. antigravity, wittywork, codex, claude"`
	SourceLabel     string      `json:"sourceLabel,omitempty" doc:"Short display badge label, e.g. AG, Witty, Codex"`
	SessionID       string      `json:"sessionId" doc:"Unique session/conversation ID within the adapter"`
	ParentSessionID string      `json:"parentSessionId,omitempty" doc:"Optional parent session ID for subagents"`
	Title           string      `json:"title,omitempty" doc:"Human-readable conversation title"`
	State           State       `json:"state" doc:"idle | working | asking | done | error | custom state"`
	FallbackState   State       `json:"fallbackState,omitempty" doc:"Backbone fallback state when custom state is unsupported by active pack"`
	Reason          string      `json:"reason,omitempty" doc:"Machine-readable transition reason"`
	Detail          string      `json:"detail,omitempty" doc:"Short detail caption shown in speech bubble"`
	Question        string      `json:"question,omitempty" doc:"Prompt text for asking state"`
	Options         []string    `json:"options,omitempty" doc:"Optional selectable choices for asking state"`
	JumpAction      *JumpAction `json:"jumpAction,omitempty" doc:"Declarative host jump instruction"`
	TTLSec          int         `json:"ttlSec,omitempty" doc:"Idle timeout watchdog in seconds (default 1800)"`
	Timestamp       int64       `json:"timestamp,omitempty" doc:"Unix epoch milliseconds"`
}

// SessionKey uniquely namespaces a session across all ADE adapters.
func (e Event) SessionKey() string {
	return MakeSessionKey(e.AdapterID, e.SessionID)
}

// MakeSessionKey builds the canonical composite key "<adapterId>:<sessionId>".
func MakeSessionKey(adapterID, sessionID string) string {
	a := strings.ToLower(strings.TrimSpace(adapterID))
	if a == "" {
		a = "default"
	}
	s := strings.TrimSpace(sessionID)
	if s == "" {
		s = "_default"
	}
	return a + ":" + s
}

// Validate checks Event required fields and safety constraints.
func (e Event) Validate() []ValidationIssue {
	var issues []ValidationIssue
	if strings.TrimSpace(e.AdapterID) == "" {
		issues = append(issues, ValidationIssue{Loc: []string{"body", "adapterId"}, Msg: "adapterId is required", Type: "missing"})
	}
	if strings.TrimSpace(e.SessionID) == "" {
		issues = append(issues, ValidationIssue{Loc: []string{"body", "sessionId"}, Msg: "sessionId is required", Type: "missing"})
	}
	st := NormalizeState(string(e.State))
	if st == "" {
		issues = append(issues, ValidationIssue{Loc: []string{"body", "state"}, Msg: "state is required", Type: "missing"})
	}
	if e.FallbackState != "" && !NormalizeState(string(e.FallbackState)).IsBackbone() {
		issues = append(issues, ValidationIssue{
			Loc:  []string{"body", "fallbackState"},
			Msg:  "fallbackState must be one of the 4 backbone states: idle, working, asking, error",
			Type: "enum_error",
		})
	}
	if e.TTLSec < 0 {
		issues = append(issues, ValidationIssue{Loc: []string{"body", "ttlSec"}, Msg: "ttlSec must be >= 0", Type: "value_error"})
	}
	if e.JumpAction != nil {
		issues = append(issues, e.JumpAction.Validate([]string{"body", "jumpAction"})...)
	}
	return issues
}

// SessionSnapshot captures one tracked session (top-level or subagent) exposed to UI, SSE, and multiagent presence.
type SessionSnapshot struct {
	Key             string      `json:"key"`
	AdapterID       string      `json:"adapterId"`
	SourceLabel     string      `json:"sourceLabel"`
	SessionID       string      `json:"sessionId"`
	ParentSessionID string      `json:"parentSessionId,omitempty"`
	IsSubagent      bool        `json:"isSubagent"`
	Title           string      `json:"title"`
	State           State       `json:"state"`
	FallbackState   State       `json:"fallbackState,omitempty"`
	Unread          bool        `json:"unread"`
	UnreadState     State       `json:"unreadState,omitempty"`
	Detail          string      `json:"detail,omitempty"`
	Question        string      `json:"question,omitempty"`
	Options         []string    `json:"options,omitempty"`
	JumpAction      *JumpAction `json:"jumpAction,omitempty"`
	UpdatedAt       int64       `json:"updatedAt"`
}

// FlowEvent is the aggregate snapshot broadcast over SSE and returned by POST /v1/events & GET /v1/sessions.
type FlowEvent struct {
	Seq            uint64            `json:"seq"`
	State          State             `json:"state"`
	FallbackState  State             `json:"fallbackState,omitempty"`
	Reason         string            `json:"reason,omitempty"`
	Detail         string            `json:"detail,omitempty"`
	Question       string            `json:"question,omitempty"`
	Options        []string          `json:"options,omitempty"`
	TriggerKey     string            `json:"triggerKey,omitempty"`
	ActiveCount    int               `json:"activeCount"`
	Unread         []SessionSnapshot `json:"unread,omitempty"`
	ActiveSessions []SessionSnapshot `json:"activeSessions,omitempty"`
	Timestamp      int64             `json:"timestamp"`
}

// ActivePackRef identifies the currently loaded avatar pack in runtime.json and /v1/health.
type ActivePackRef struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
}

// RuntimeDiscovery is atomically written to %LOCALAPPDATA%\AAF\runtime.json by apps/runtime
// so CLI adapters, WittyWorkGo, and Studio can locate the single-instance broker with zero config.
type RuntimeDiscovery struct {
	ProtocolVersion string         `json:"protocolVersion"`
	Addr            string         `json:"addr"`
	Token           string         `json:"token"`
	PID             int            `json:"pid"`
	ActivePack      *ActivePackRef `json:"activePack,omitempty"`
}

// DefaultDiscoveryPath resolves the standard OS-appropriate runtime.json discovery path.
func DefaultDiscoveryPath() string {
	if base := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); base != "" {
		return filepath.Join(base, "AAF", "runtime.json")
	}
	if dir, err := os.UserConfigDir(); err == nil && dir != "" {
		return filepath.Join(dir, "AAF", "runtime.json")
	}
	return filepath.Join(".", ".aaf", "runtime.json")
}

// WriteDiscovery atomically persists runtime.json with owner-only permissions (0600).
func WriteDiscovery(path string, d RuntimeDiscovery) error {
	if d.ProtocolVersion == "" {
		d.ProtocolVersion = ProtocolVersion
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ReadDiscovery loads runtime.json from path.
func ReadDiscovery(path string) (RuntimeDiscovery, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return RuntimeDiscovery{}, err
	}
	var d RuntimeDiscovery
	if err := json.Unmarshal(raw, &d); err != nil {
		return RuntimeDiscovery{}, err
	}
	return d, nil
}
