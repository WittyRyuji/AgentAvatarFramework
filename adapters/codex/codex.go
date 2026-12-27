// Package codex adapts OpenAI Codex CLI — supporting BOTH modern ~/.codex/hooks.json
// lifecycle hooks (stdin JSON) AND legacy ~/.codex/config.toml notify commands (CLI arg JSON),
// plus MCP server configuration generation.
package codex

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/WittyRyuji/AgentAvatarFramework/adapters/common"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

const (
	AdapterID   = "codex"
	SourceLabel = "Codex"
	HostExe     = "ChatGPT.exe"
)

// ParseHook parses a modern Codex ~/.codex/hooks.json stdin JSON payload
// (SessionStart, UserPromptSubmit, PreToolUse, PostToolUse, PermissionRequest, Stop, SessionEnd).
func ParseHook(cliEventName string, stdinRaw []byte) (schema.Event, bool) {
	return ParseHookWithCodexHome(cliEventName, stdinRaw, defaultCodexHome())
}

// ParseHookWithCodexHome allows deterministic testing of Codex session_index.jsonl title resolution.
func ParseHookWithCodexHome(cliEventName string, stdinRaw []byte, codexHome string) (schema.Event, bool) {
	payload := common.ParseJSONMap(stdinRaw)
	// Codex uses thread-id / thread_id or session_id; normalize hyphenated keys transparently.
	if _, ok := payload["thread_id"]; !ok {
		if tid := common.FirstString(payload, "thread-id"); tid != "" {
			payload["thread_id"] = tid
		}
	}
	ev, ok := common.NormalizeLifecycleHook(common.HookMappingOptions{
		AdapterID:   AdapterID,
		SourceLabel: SourceLabel,
		HostExe:     HostExe,
	}, cliEventName, payload)
	if !ok {
		return schema.Event{}, false
	}
	enrichCodexEvent(&ev, payload, codexHome)
	return ev, true
}

// ParseNotify parses Codex's legacy ~/.codex/config.toml `notify = [...]` final CLI JSON argument
// (typically {"type": "agent-turn-complete", "thread-id": "...", "cwd": "...", "last-assistant-message": "..."}).
func ParseNotify(jsonArg string) (schema.Event, bool) {
	return ParseNotifyWithCodexHome(jsonArg, defaultCodexHome())
}

// ParseNotifyWithCodexHome allows deterministic testing of legacy notify parsing with custom codexHome.
func ParseNotifyWithCodexHome(jsonArg, codexHome string) (schema.Event, bool) {
	payload := common.ParseJSONMap([]byte(jsonArg))
	if len(payload) == 0 {
		return schema.Event{}, false
	}
	if _, ok := payload["thread_id"]; !ok {
		if tid := common.FirstString(payload, "thread-id"); tid != "" {
			payload["thread_id"] = tid
		}
	}
	evType := common.FirstString(payload, "type", "event")
	if evType == "" {
		evType = "agent-turn-complete"
	}
	ev, ok := common.NormalizeLifecycleHook(common.HookMappingOptions{
		AdapterID:   AdapterID,
		SourceLabel: SourceLabel,
		HostExe:     HostExe,
	}, evType, payload)
	if !ok {
		return schema.Event{}, false
	}
	enrichCodexEvent(&ev, payload, codexHome)
	// If title still fell back to generic and input-messages exists, use first prompt snippet as readable title.
	if ev.Title == "Codex 会话" {
		if msgs, ok := payload["input-messages"].([]any); ok && len(msgs) > 0 {
			if first, ok := msgs[0].(string); ok && strings.TrimSpace(first) != "" {
				ev.Title = common.TruncateRunes(first, 32)
				if ev.JumpAction != nil && ev.JumpAction.Type == schema.JumpWindowFocus {
					ev.JumpAction.WindowTitle = ev.Title
				}
			}
		}
	}
	return ev, true
}

func defaultCodexHome() string {
	if env := strings.TrimSpace(os.Getenv("CODEX_HOME")); env != "" {
		return env
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".codex")
}

func enrichCodexEvent(ev *schema.Event, payload map[string]any, codexHome string) {
	if ev == nil || ev.SessionID == "" || ev.SessionID == "_default" {
		return
	}
	// Official OpenAI Codex Desktop deep link (registered as `codex://` protocol in AppxManifest.xml)
	// focuses the app and switches directly to the exact thread UUID.
	ev.JumpAction = &schema.JumpAction{
		Type: schema.JumpURI,
		URI:  "codex://threads/" + ev.SessionID,
	}
	// Resolve authoritative thread_name from ~/.codex/session_index.jsonl unless hook payload
	// already provided an explicit title.
	explicitTitle := common.FirstString(payload, "title", "conversation_title", "session_title")
	if explicitTitle == "" {
		if threadTitle := LookupThreadTitle(codexHome, ev.SessionID); threadTitle != "" {
			ev.Title = common.TruncateRunes(threadTitle, 36)
		}
	}
}

// LookupThreadTitle reads the latest thread_name for sessionID from <codexHome>/session_index.jsonl.
func LookupThreadTitle(codexHome, sessionID string) string {
	dir := strings.TrimSpace(codexHome)
	id := strings.TrimSpace(sessionID)
	if dir == "" || id == "" || id == "_default" {
		return ""
	}
	f, err := os.Open(filepath.Join(dir, "session_index.jsonl"))
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()

	// Tail-read up to 512KB so large historical indexes stay sub-millisecond.
	const maxTailBytes int64 = 512 * 1024
	if st, err := f.Stat(); err == nil && st.Size() > maxTailBytes {
		_, _ = f.Seek(st.Size()-maxTailBytes, 0)
	}

	var latest string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 16*1024), 256*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if !bytes.Contains(line, []byte(id)) {
			continue
		}
		var rec struct {
			ID         string `json:"id"`
			ThreadName string `json:"thread_name"`
		}
		if json.Unmarshal(line, &rec) == nil && rec.ID == id && strings.TrimSpace(rec.ThreadName) != "" {
			latest = strings.TrimSpace(rec.ThreadName)
		}
	}
	return latest
}

// WriteConfigBundle writes legacy Codex hooks.json and config.toml snippets.
// Deprecated: use WritePluginBundle for new Codex Desktop installations.
func WriteConfigBundle(outDir, aafBinPath string) ([]string, error) {
	if strings.TrimSpace(aafBinPath) == "" {
		aafBinPath = "aaf"
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	// Format command safely for Windows PowerShell (Codex's default Windows hook shell)
	// as well as POSIX sh: forward-slash unquoted when space-free, or `& '...'` on Windows.
	formatCmd := func(ev string) string {
		if strings.Contains(aafBinPath, `\`) || strings.HasSuffix(strings.ToLower(aafBinPath), ".exe") {
			if !strings.ContainsAny(aafBinPath, " \t'") {
				return fmt.Sprintf(`%s hook codex %s`, aafBinPath, ev)
			}
			escaped := strings.ReplaceAll(aafBinPath, "'", "''")
			return fmt.Sprintf(`& '%s' hook codex %s`, escaped, ev)
		}
		return fmt.Sprintf(`"%s" hook codex %s`, aafBinPath, ev)
	}

	hookEntry := func(ev string) []map[string]any {
		return []map[string]any{
			{
				"hooks": []map[string]any{
					{
						"type":    "command",
						"command": formatCmd(ev),
					},
				},
			},
		}
	}

	hooksJSON := map[string]any{
		"hooks": map[string]any{
			"SessionStart":      hookEntry("SessionStart"),
			"UserPromptSubmit":  hookEntry("UserPromptSubmit"),
			"PreToolUse":        hookEntry("PreToolUse"),
			"PostToolUse":       hookEntry("PostToolUse"),
			"PermissionRequest": hookEntry("PermissionRequest"),
			"Stop":              hookEntry("Stop"),
		},
	}

	escapedBin := strings.ReplaceAll(aafBinPath, `\`, `\\`)
	tomlSnippet := fmt.Sprintf(`# Optional: add MCP server block to ~/.codex/config.toml (does NOT touch Codex's built-in notify key).
# Copy hooks.json to ~/.codex/hooks.json and approve it in Codex /hooks to enable lifecycle hooks.

[mcp_servers.aaf]
command = "%s"
args = ["mcp", "--adapter", "codex", "--label", "Codex"]
`, escapedBin)

	hooksPath := filepath.Join(outDir, "hooks.json")
	var hooksBuf bytes.Buffer
	enc := json.NewEncoder(&hooksBuf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(hooksJSON); err != nil {
		return nil, err
	}
	if err := os.WriteFile(hooksPath, hooksBuf.Bytes(), 0o644); err != nil {
		return nil, err
	}

	tomlPath := filepath.Join(outDir, "codex_config_snippet.toml")
	if err := os.WriteFile(tomlPath, []byte(tomlSnippet), 0o644); err != nil {
		return nil, err
	}
	return []string{hooksPath, tomlPath}, nil
}
