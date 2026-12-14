// Package codex adapts OpenAI Codex CLI — supporting BOTH modern ~/.codex/hooks.json
// lifecycle hooks (stdin JSON) AND legacy ~/.codex/config.toml notify commands (CLI arg JSON),
// plus MCP server configuration generation.
package codex

import (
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
	HostExe     = "Codex.exe"
)

// ParseHook parses a modern Codex ~/.codex/hooks.json stdin JSON payload
// (SessionStart, UserPromptSubmit, PreToolUse, PostToolUse, PermissionRequest, Stop, SessionEnd).
func ParseHook(cliEventName string, stdinRaw []byte) (schema.Event, bool) {
	payload := common.ParseJSONMap(stdinRaw)
	// Codex uses thread-id / thread_id or session_id; normalize hyphenated keys transparently.
	if _, ok := payload["thread_id"]; !ok {
		if tid := common.FirstString(payload, "thread-id"); tid != "" {
			payload["thread_id"] = tid
		}
	}
	return common.NormalizeLifecycleHook(common.HookMappingOptions{
		AdapterID:   AdapterID,
		SourceLabel: SourceLabel,
		HostExe:     HostExe,
	}, cliEventName, payload)
}

// ParseNotify parses Codex's legacy ~/.codex/config.toml `notify = [...]` final CLI JSON argument
// (typically {"type": "agent-turn-complete", "thread-id": "...", "cwd": "...", "last-assistant-message": "..."}).
func ParseNotify(jsonArg string) (schema.Event, bool) {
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
	// If title fell back to generic and input-messages exists, use first prompt snippet as readable title.
	if ev.Title == "Codex 会话" {
		if msgs, ok := payload["input-messages"].([]any); ok && len(msgs) > 0 {
			if first, ok := msgs[0].(string); ok && strings.TrimSpace(first) != "" {
				ev.Title = common.TruncateRunes(first, 32)
				if ev.JumpAction != nil {
					ev.JumpAction.WindowTitle = ev.Title
				}
			}
		}
	}
	return ev, true
}

// WriteConfigBundle writes ready-to-use Codex hooks.json and config.toml snippet files.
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
