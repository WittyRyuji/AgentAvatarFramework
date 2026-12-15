package common

import (
	"encoding/json"
	"path"
	"strings"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// ParseJSONMap parses arbitrary JSON hook payloads safely without failing on empty input or UTF-8 BOM.
func ParseJSONMap(raw []byte) map[string]any {
	trimmed := strings.TrimSpace(strings.TrimPrefix(string(raw), "\uFEFF"))
	if trimmed == "" {
		return map[string]any{}
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(trimmed), &m); err != nil || m == nil {
		return map[string]any{}
	}
	return m
}

// FirstString returns the first non-empty string value found across keys in m (including nested maps via dot path).
func FirstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v := lookupPath(m, k); v != "" {
			return v
		}
	}
	return ""
}

func lookupPath(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	parts := strings.Split(key, ".")
	var cur any = m
	for _, p := range parts {
		mp, ok := cur.(map[string]any)
		if !ok {
			return ""
		}
		cur = mp[p]
	}
	switch v := cur.(type) {
	case string:
		return strings.TrimSpace(v)
	}
	return ""
}

// TruncateRunes trims s to at most maxRunes runes, appending "…" if truncated.
func TruncateRunes(s string, maxRunes int) string {
	s = strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(s, "\r", " "), "\n", " "))
	if maxRunes <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) <= maxRunes {
		return s
	}
	if maxRunes <= 1 {
		return string(r[:maxRunes])
	}
	return strings.TrimSpace(string(r[:maxRunes-1])) + "…"
}

// ProjectNameFromCWD derives a readable fallback session title from a working directory path,
// handling both Windows ("D:\Repo\App") and POSIX ("/home/user/app") paths identically on every OS.
func ProjectNameFromCWD(cwd string) string {
	c := strings.TrimSpace(cwd)
	if c == "" {
		return ""
	}
	normalized := strings.ReplaceAll(c, `\`, `/`)
	base := path.Base(path.Clean(normalized))
	if base == "" || base == "." || base == "/" || strings.HasSuffix(base, ":") {
		return ""
	}
	return TruncateRunes(base, 28)
}

// AskToolNames recognizes standard interactive user-question / approval tool names across ADEs.
func IsAskToolName(toolName string) bool {
	low := strings.ToLower(strings.TrimSpace(toolName))
	switch low {
	case "ask_question", "ask_user", "ask_user_question", "askuserquestion", "request_user_input", "notify_user", "confirm":
		return true
	}
	return strings.Contains(low, "ask_question") || strings.Contains(low, "ask_user")
}

// ExtractAskQuestion pulls a human-readable prompt & options from common ask-tool payloads.
func ExtractAskQuestion(m map[string]any) (question string, options []string) {
	question = FirstString(m,
		"question",
		"message",
		"prompt",
		"tool_input.question",
		"tool_input.message",
		"tool_input.prompt",
		"input.question",
		"args.question",
	)
	// Handle array-shaped questions (e.g. ask_question { questions: [{ question, options }] }).
	for _, containerKey := range []string{"tool_input", "input", "args"} {
		if sub, ok := m[containerKey].(map[string]any); ok {
			if qs, ok := sub["questions"].([]any); ok && len(qs) > 0 {
				if first, ok := qs[0].(map[string]any); ok {
					if question == "" {
						question = FirstString(first, "question", "text", "prompt")
					}
					if opts, ok := first["options"].([]any); ok {
						for _, o := range opts {
							if s, ok := o.(string); ok && strings.TrimSpace(s) != "" {
								options = append(options, TruncateRunes(s, 40))
							} else if om, ok := o.(map[string]any); ok {
								if lbl := FirstString(om, "label", "text", "value"); lbl != "" {
									options = append(options, TruncateRunes(lbl, 40))
								}
							}
						}
					}
				}
			}
		}
	}
	return TruncateRunes(question, 96), options
}

// HookMappingOptions parameterizes canonical Claude/Codex/AG/WorkBuddy/DSH lifecycle hook normalization.
type HookMappingOptions struct {
	AdapterID   string
	SourceLabel string
	HostExe     string
	PaletteKey  string // optional shortcut e.g. "Ctrl+K" for Antigravity
}

// NormalizeLifecycleHook converts standard ADE lifecycle hook events into a canonical schema.Event.
// Returns (event, true) when an event should be emitted, or (zero, false) for ignorable no-ops.
func NormalizeLifecycleHook(opts HookMappingOptions, cliEventName string, payload map[string]any) (schema.Event, bool) {
	evName := strings.TrimSpace(cliEventName)
	if evName == "" {
		evName = FirstString(payload, "hook_event_name", "hookEventName", "event", "hook_event", "type")
	}
	low := strings.ToLower(strings.TrimSpace(evName))
	if low == "" {
		return schema.Event{}, false
	}

	sessionID := FirstString(payload, "conversation_id", "conversationId", "session_id", "sessionId", "thread_id", "chat_id", "task_id")
	if sessionID == "" {
		sessionID = "_default"
	}
	parentID := FirstString(payload, "parent_session_id", "parent_conversation_id", "parentConversationId")
	subagentID := FirstString(payload, "subagent_id", "agent_id")
	if subagentID != "" && parentID == "" && sessionID != "_default" && subagentID != sessionID {
		parentID = sessionID
		sessionID = subagentID
	} else if (low == "subagentstart" || low == "subagentstop" || low == "subagent_start" || low == "subagent_stop") && parentID == "" {
		parentID = "_parent"
	}

	cwd := FirstString(payload, "cwd", "workspace", "project_dir", "working_directory")
	title := FirstString(payload, "title", "conversation_title", "session_title")
	if title == "" {
		title = ProjectNameFromCWD(cwd)
	}
	if title == "" {
		title = opts.SourceLabel + " 会话"
	}

	toolName := FirstString(payload, "tool_name", "toolName", "tool")
	ev := schema.Event{
		AdapterID:       opts.AdapterID,
		SourceLabel:     opts.SourceLabel,
		SessionID:       sessionID,
		ParentSessionID: parentID,
		Title:           TruncateRunes(title, 36),
		Reason:          evName,
	}

	if opts.HostExe != "" {
		ja := &schema.JumpAction{
			Type:        schema.JumpWindowFocus,
			HostExe:     opts.HostExe,
			WindowTitle: ev.Title,
		}
		if opts.PaletteKey != "" && ev.Title != "" {
			ja.Palette = &schema.PaletteJump{
				Shortcut: opts.PaletteKey,
				Query:    ev.Title,
			}
		}
		ev.JumpAction = ja
	}

	switch low {
	case "sessionstart", "session_start":
		ev.State = schema.StateIdle
		ev.Detail = "会话已连接"
		return ev, true

	case "sessionend", "session_end":
		// Do not emit idle on SessionEnd: in CLI/ephemeral runs SessionEnd fires ~200ms after Stop,
		// which would cancel DoneDebounce and erase the user's unread "done" badge.
		return schema.Event{}, false

	case "preinvocation", "pre_invocation", "userpromptsubmit", "user_prompt_submit":
		ev.State = schema.StateWorking
		if prompt := FirstString(payload, "prompt", "user_prompt", "message"); prompt != "" {
			ev.Detail = TruncateRunes(prompt, 48)
		} else {
			ev.Detail = "思考与执行中…"
		}
		return ev, true

	case "subagentstart", "subagent_start":
		ev.State = schema.StateWorking
		ev.Detail = FirstString(payload, "role", "agent_type", "description")
		if ev.Detail == "" {
			ev.Detail = "子代理运行中"
		}
		return ev, true

	case "subagentstop", "subagent_stop":
		ev.State = schema.StateIdle
		ev.Detail = "子代理已完成"
		return ev, true

	case "permissionrequest", "permission_request":
		ev.State = schema.StateAsking
		q, optsList := ExtractAskQuestion(payload)
		if q == "" && toolName != "" {
			q = "请求授权执行工具: " + toolName
		}
		if q == "" {
			q = "需要你的权限确认"
		}
		ev.Question = q
		ev.Options = optsList
		ev.Detail = q
		return ev, true

	case "notification":
		msg := FirstString(payload, "message", "detail", "title")
		notifType := strings.ToLower(FirstString(payload, "notification_type", "level"))
		if strings.Contains(notifType, "permission") || strings.Contains(notifType, "elicitation") || strings.Contains(notifType, "idle_prompt") {
			ev.State = schema.StateAsking
			if msg == "" {
				msg = "等待你确认"
			}
			ev.Question = TruncateRunes(msg, 96)
			ev.Detail = ev.Question
			return ev, true
		}
		if strings.Contains(notifType, "error") {
			ev.State = schema.StateError
			ev.Detail = TruncateRunes(msg, 96)
			return ev, true
		}
		return schema.Event{}, false

	case "pretooluse", "pre_tool_use":
		if IsAskToolName(toolName) {
			ev.State = schema.StateAsking
			q, optsList := ExtractAskQuestion(payload)
			if q == "" {
				q = "等你拍板一下"
			}
			ev.Question = q
			ev.Options = optsList
			ev.Detail = q
			return ev, true
		}
		ev.State = schema.StateWorking
		if toolName != "" {
			ev.Detail = "调用工具: " + toolName
		} else {
			ev.Detail = "执行工具中…"
		}
		return ev, true

	case "posttoolusefailure", "post_tool_use_failure", "tool_error", "error":
		ev.State = schema.StateError
		errMsg := FirstString(payload, "error", "error_message", "message")
		if errMsg == "" && toolName != "" {
			errMsg = toolName + " 执行失败"
		}
		ev.Detail = TruncateRunes(errMsg, 96)
		return ev, true

	case "posttooluse", "post_tool_use":
		if errMsg := FirstString(payload, "error", "tool_error"); errMsg != "" {
			ev.State = schema.StateError
			ev.Detail = TruncateRunes(errMsg, 96)
			return ev, true
		}
		ev.State = schema.StateWorking
		if toolName != "" {
			ev.Detail = "完成工具: " + toolName
		}
		return ev, true

	case "stop", "agent-turn-complete", "turn_complete", "done":
		ev.State = schema.StateDone
		msg := FirstString(payload, "last-assistant-message", "last_assistant_message", "summary", "message")
		if msg != "" {
			ev.Detail = TruncateRunes(msg, 64)
		} else {
			ev.Detail = "本轮任务已完成"
		}
		return ev, true
	}

	return schema.Event{}, false
}
