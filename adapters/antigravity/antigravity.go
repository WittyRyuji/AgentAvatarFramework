// Package antigravity adapts Google Antigravity IDE lifecycle hooks, local LS conversation title
// resolution, MCP stdio tools, and plugin bundle generation to AAF's canonical schema.
package antigravity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/adapters/common"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

const (
	AdapterID   = "antigravity"
	SourceLabel = "AG"
	HostExe     = "Antigravity.exe"
)

// ParseHook parses an Antigravity hook stdin JSON payload and optional CLI event name
// into a canonical AAF schema.Event, enriching the conversation title via Antigravity's
// loopback Language Server when ANTIGRAVITY_LS_ADDRESS and ANTIGRAVITY_CSRF_TOKEN are set.
func ParseHook(cliEventName string, stdinRaw []byte) (schema.Event, bool) {
	return ParseHookWithEnv(cliEventName, stdinRaw, os.Getenv("ANTIGRAVITY_LS_ADDRESS"), os.Getenv("ANTIGRAVITY_CSRF_TOKEN"))
}

// ParseHookWithEnv allows deterministic testing of Antigravity LS title enrichment.
func ParseHookWithEnv(cliEventName string, stdinRaw []byte, lsAddr, csrfToken string) (schema.Event, bool) {
	payload := common.ParseJSONMap(stdinRaw)
	ev, ok := common.NormalizeLifecycleHook(common.HookMappingOptions{
		AdapterID:   AdapterID,
		SourceLabel: SourceLabel,
		HostExe:     HostExe,
		PaletteKey:  "Ctrl+K",
	}, cliEventName, payload)
	if !ok {
		return schema.Event{}, false
	}

	// Attach Antigravity's accessibility hyperlink suffix so Windows UIA can invoke the exact
	// conversation by UUID (~35ms, zero keystrokes/clipboard) before falling back to Ctrl+K.
	if ev.JumpAction != nil && ev.SessionID != "" && ev.SessionID != "_default" {
		ev.JumpAction.TargetURLSuffix = "/c/" + ev.SessionID
	}

	// Enrich conversation title from Antigravity's loopback LS whenever the hook payload did not
	// already provide an explicit non-generic conversation title (so CWD workspace fallbacks never
	// block authoritative LS titles).
	explicitTitle := common.FirstString(payload, "title", "conversation_title", "session_title")
	if ev.SessionID != "" && ev.SessionID != "_default" && (isGenericTitle(explicitTitle) || isGenericTitle(ev.Title)) {
		if resolved := LookupConversationTitle(lsAddr, csrfToken, ev.SessionID); resolved != "" {
			ev.Title = resolved
			if ev.JumpAction != nil {
				ev.JumpAction.WindowTitle = resolved
				if ev.JumpAction.Palette != nil {
					ev.JumpAction.Palette.Query = resolved
				}
			}
		}
	}
	return ev, true
}

func isGenericTitle(t string) bool {
	s := strings.TrimSpace(t)
	return s == "" || s == "AG 会话" || s == "新对话" || s == "当前对话"
}

// LookupConversationTitle queries Antigravity's loopback ConversationService/GetConversation RPC
// with a strict loopback guard and 220ms fail-open timeout.
func LookupConversationTitle(lsAddr, csrfToken, convID string) string {
	addr := strings.TrimSpace(lsAddr)
	token := strings.TrimSpace(csrfToken)
	id := strings.TrimSpace(convID)
	if addr == "" || token == "" || id == "" || id == "_default" {
		return ""
	}
	low := strings.ToLower(addr)
	if !strings.HasPrefix(low, "localhost:") && !strings.HasPrefix(low, "127.0.0.1:") {
		return ""
	}

	body, _ := json.Marshal(map[string]string{"conversationId": id})
	req, err := http.NewRequest(http.MethodPost, "http://"+addr+"/product.v1.ConversationService/GetConversation", bytes.NewReader(body))
	if err != nil {
		return ""
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("x-antigravity-csrf-token", token)

	client := &http.Client{Timeout: 220 * time.Millisecond}
	resp, err := client.Do(req)
	if err != nil || resp == nil {
		return ""
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var parsed struct {
		Annotations struct {
			Title string `json:"title"`
		} `json:"annotations"`
		State struct {
			Summary string `json:"summary"`
		} `json:"state"`
	}
	if json.NewDecoder(resp.Body).Decode(&parsed) != nil {
		return ""
	}
	title := strings.TrimSpace(parsed.Annotations.Title)
	if title == "" {
		title = strings.TrimSpace(parsed.State.Summary)
	}
	return common.TruncateRunes(title, 32)
}

// WritePluginBundle writes a ready-to-load Antigravity plugin directory (plugin.json, hooks.json, mcp.json)
// pointing directly to aafBinPath (e.g. "aaf.exe").
func WritePluginBundle(outDir, aafBinPath string) ([]string, error) {
	if strings.TrimSpace(aafBinPath) == "" {
		aafBinPath = "aaf"
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	cmd := func(ev string) string {
		return fmt.Sprintf(`"%s" hook antigravity %s`, aafBinPath, ev)
	}

	hooksObj := map[string]any{
		"aaf-antigravity-state": map[string]any{
			"SessionStart":  []map[string]any{{"type": "command", "command": cmd("SessionStart"), "timeout": 5}},
			"PreInvocation": []map[string]any{{"type": "command", "command": cmd("PreInvocation"), "timeout": 5}},
			"PreToolUse": []map[string]any{
				{
					"matcher": "ask_question",
					"hooks":   []map[string]any{{"type": "command", "command": cmd("PreToolUse"), "timeout": 5}},
				},
			},
			"PostToolUse": []map[string]any{
				{
					"matcher": "*",
					"hooks":   []map[string]any{{"type": "command", "command": cmd("PostToolUse"), "timeout": 5}},
				},
			},
			"Stop": []map[string]any{{"type": "command", "command": cmd("Stop"), "timeout": 5}},
		},
	}
	mcpObj := map[string]any{
		"mcpServers": map[string]any{
			"aaf": map[string]any{
				"command": aafBinPath,
				"args":    []string{"mcp", "--adapter", "antigravity", "--label", "AG"},
			},
		},
	}
	pluginObj := map[string]any{
		"name":        "aaf-antigravity",
		"version":     "0.2.0",
		"description": "Agent Avatar Framework (AAF) adapter plugin for Antigravity",
		"hooks":       "hooks.json",
		"mcpServers":  "mcp.json",
	}

	var written []string
	for name, val := range map[string]any{
		"plugin.json": pluginObj,
		"hooks.json":  hooksObj,
		"mcp.json":    mcpObj,
	} {
		raw, err := json.MarshalIndent(val, "", "  ")
		if err != nil {
			return written, err
		}
		p := filepath.Join(outDir, name)
		if err := os.WriteFile(p, append(raw, '\n'), 0o644); err != nil {
			return written, err
		}
		written = append(written, p)
	}
	return written, nil
}
