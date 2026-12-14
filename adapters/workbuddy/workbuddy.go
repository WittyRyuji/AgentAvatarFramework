// Package workbuddy adapts Tencent WorkBuddy 5.13+ (native command hooks in plugin hooks.json
// or ~/.workbuddy/settings.local.json + standard MCP stdio connector) to AAF's canonical schema.
package workbuddy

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
	AdapterID   = "workbuddy"
	SourceLabel = "WorkBuddy"
	HostExe     = "WorkBuddy-app.exe"
)

// ParseHook converts a WorkBuddy lifecycle hook stdin JSON payload into a canonical AAF schema.Event.
func ParseHook(cliEventName string, stdinRaw []byte) (schema.Event, bool) {
	payload := common.ParseJSONMap(stdinRaw)
	ev, ok := common.NormalizeLifecycleHook(common.HookMappingOptions{
		AdapterID:   AdapterID,
		SourceLabel: SourceLabel,
		HostExe:     HostExe,
	}, cliEventName, payload)
	if !ok {
		return schema.Event{}, false
	}
	// WorkBuddy creates timestamped workspace folders like "2026-12-14-20-23-43".
	// Prefer user prompt snippet when available so the inbox shows a readable title.
	if isTimestampFolder(ev.Title) {
		if prompt := common.FirstString(payload, "prompt"); prompt != "" {
			ev.Title = common.TruncateRunes(prompt, 32)
		}
	}
	if strings.EqualFold(common.FirstString(payload, "stop_reason"), "error") {
		ev.State = schema.StateError
	}
	return ev, true
}

func isTimestampFolder(s string) bool {
	if len(s) != 19 {
		return false
	}
	for i, r := range s {
		if i == 4 || i == 7 || i == 10 || i == 13 || i == 16 {
			if r != '-' {
				return false
			}
		} else if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func formatCommand(aafBinPath, ev string) string {
	// WorkBuddy 5.13+ on Windows spawns command hooks inside bundled PortableGit bash.exe,
	// so paths must use forward slashes (backslashes are stripped by bash).
	unixPath := filepath.ToSlash(strings.TrimSpace(aafBinPath))
	return fmt.Sprintf(`"%s" hook workbuddy %s`, unixPath, ev)
}

// WritePluginBundle outputs a WorkBuddy/CodeBuddy-compliant plugin bundle
// (.codebuddy-plugin/plugin.json, hooks/hooks.json) matching WorkBuddy 5.13.1's verified
// hook schema, plus settings_hooks_snippet.json and workbuddy_mcp.json.
func WritePluginBundle(outDir, aafBinPath string) ([]string, error) {
	if strings.TrimSpace(aafBinPath) == "" {
		aafBinPath = "aaf"
	}
	pluginMetaDir := filepath.Join(outDir, ".codebuddy-plugin")
	hooksDir := filepath.Join(outDir, "hooks")
	if err := os.MkdirAll(pluginMetaDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return nil, err
	}

	pluginMeta := map[string]any{
		"name":        "aaf-companion",
		"version":     "0.2.0",
		"description": "Agent Avatar Framework (AAF) desktop companion adapter for Tencent WorkBuddy",
		"license":     "MIT",
	}

	hookEvent := func(ev string) []map[string]any {
		return []map[string]any{
			{
				"matcher": "*",
				"hooks": []map[string]any{
					{
						"type":    "command",
						"command": formatCommand(aafBinPath, ev),
						"timeout": 5,
					},
				},
			},
		}
	}

	eventsMap := map[string]any{
		"SessionStart":     hookEvent("SessionStart"),
		"UserPromptSubmit": hookEvent("UserPromptSubmit"),
		"PreToolUse":       hookEvent("PreToolUse"),
		"PostToolUse":      hookEvent("PostToolUse"),
		"Notification":     hookEvent("Notification"),
		"Stop":             hookEvent("Stop"),
		"SubagentStop":     hookEvent("SubagentStop"),
	}

	pluginHooks := map[string]any{
		"description": "Agent Avatar Framework (AAF) lifecycle hooks for WorkBuddy",
		"hooks":       eventsMap,
	}

	settingsSnippet := map[string]any{
		"hooks": eventsMap,
	}

	mcpConnector := map[string]any{
		"mcpServers": map[string]any{
			"aaf": map[string]any{
				"command": aafBinPath,
				"args":    []string{"mcp", "--adapter", "workbuddy", "--label", "WorkBuddy"},
			},
		},
	}

	var written []string
	writeJSON := func(path string, v any) error {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		if err := enc.Encode(v); err != nil {
			return err
		}
		if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
			return err
		}
		written = append(written, path)
		return nil
	}

	if err := writeJSON(filepath.Join(pluginMetaDir, "plugin.json"), pluginMeta); err != nil {
		return written, err
	}
	if err := writeJSON(filepath.Join(hooksDir, "hooks.json"), pluginHooks); err != nil {
		return written, err
	}
	if err := writeJSON(filepath.Join(outDir, "settings_hooks_snippet.json"), settingsSnippet); err != nil {
		return written, err
	}
	if err := writeJSON(filepath.Join(outDir, "workbuddy_mcp.json"), mcpConnector); err != nil {
		return written, err
	}
	return written, nil
}
