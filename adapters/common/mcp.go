package common

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

// MCPServer implements a minimal, pure-Go JSON-RPC 2.0 MCP stdio server so ANY MCP-compatible
// ADE (Antigravity, Codex, WorkBuddy, DSH, Claude, Cursor) can drive AAF directly.
type MCPServer struct {
	AdapterID     string
	SourceLabel   string
	HostExe       string
	DiscoveryPath string
	Version       string
	EmitFn        func(context.Context, schema.Event) (schema.FlowEvent, error)
	SessionsFn    func(context.Context) (schema.FlowEvent, error)
	MarkReadFn    func(context.Context, string) (schema.FlowEvent, error)
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ServeStdio reads newline-delimited JSON-RPC 2.0 messages from r and writes responses to w.
func (s *MCPServer) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	if s.AdapterID == "" {
		s.AdapterID = "mcp"
	}
	if s.SourceLabel == "" {
		s.SourceLabel = strings.ToUpper(s.AdapterID)
	}
	if s.Version == "" {
		s.Version = "0.2.0"
	}

	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	enc := json.NewEncoder(w)

	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				Error:   &rpcError{Code: -32700, Message: "parse error"},
			})
			continue
		}
		// Notifications carry no id and expect no reply.
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}
		resp := s.handleRequest(ctx, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return sc.Err()
}

func (s *MCPServer) handleRequest(ctx context.Context, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "aaf-mcp-" + s.AdapterID,
					"version": s.Version,
				},
			},
		}

	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}

	case "tools/list":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"tools": []map[string]any{
					{
						"name":        "aaf_set_state",
						"description": "Update the desktop Agent Avatar Framework (AAF) status for this session (idle, working, asking, done, error, or custom state).",
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"state":          map[string]any{"type": "string", "description": "State name: idle | working | asking | done | error | custom"},
								"fallback_state": map[string]any{"type": "string", "description": "Optional backbone fallback for custom states: idle | working | asking | error"},
								"session_id":     map[string]any{"type": "string", "description": "Session identifier (defaults to '_default')"},
								"title":          map[string]any{"type": "string", "description": "Short human-readable session title"},
								"detail":         map[string]any{"type": "string", "description": "Short status detail"},
								"question":       map[string]any{"type": "string", "description": "Question to display when state=asking"},
								"options":        map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
							},
							"required": []string{"state"},
						},
					},
					{
						"name":        "aaf_list_sessions",
						"description": "List all active and unread AI agent sessions currently tracked by the local AAF runtime across all ADEs.",
						"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
					},
					{
						"name":        "aaf_mark_read",
						"description": "Mark one session key ('<adapterId>:<sessionId>') or all sessions as read in AAF.",
						"inputSchema": map[string]any{
							"type": "object",
							"properties": map[string]any{
								"session_key": map[string]any{"type": "string", "description": "Optional session key; omit to mark all read"},
							},
						},
					},
				},
			},
		}

	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params"}}
		}
		text, isErr := s.callTool(ctx, params.Name, params.Arguments)
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"content": []map[string]any{{"type": "text", "text": text}},
				"isError": isErr,
			},
		}
	}

	return rpcResponse{
		JSONRPC: "2.0",
		ID:      req.ID,
		Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
	}
}

func (s *MCPServer) callTool(ctx context.Context, name string, args map[string]any) (string, bool) {
	switch name {
	case "aaf_set_state":
		st := schema.NormalizeState(FirstString(args, "state"))
		if st == "" {
			return "missing required argument: state", true
		}
		sid := FirstString(args, "session_id", "sessionId")
		if sid == "" {
			sid = "_default"
		}
		title := FirstString(args, "title")
		if title == "" {
			title = s.SourceLabel + " 会话"
		}
		var opts []string
		if rawOpts, ok := args["options"].([]any); ok {
			for _, o := range rawOpts {
				if str, ok := o.(string); ok && strings.TrimSpace(str) != "" {
					opts = append(opts, str)
				}
			}
		}
		ev := schema.Event{
			AdapterID:     s.AdapterID,
			SourceLabel:   s.SourceLabel,
			SessionID:     sid,
			Title:         title,
			State:         st,
			FallbackState: schema.NormalizeState(FirstString(args, "fallback_state", "fallbackState")),
			Detail:        FirstString(args, "detail"),
			Question:      FirstString(args, "question"),
			Options:       opts,
			Reason:        "mcp_tool",
		}
		if s.HostExe != "" {
			ev.JumpAction = &schema.JumpAction{
				Type:        schema.JumpWindowFocus,
				HostExe:     s.HostExe,
				WindowTitle: title,
			}
		}
		var (
			res schema.FlowEvent
			err error
		)
		if s.EmitFn != nil {
			res, err = s.EmitFn(ctx, ev)
		} else {
			cli, _, derr := DiscoverClient(s.DiscoveryPath, 600*time.Millisecond)
			if derr != nil {
				return fmt.Sprintf("AAF runtime offline (fail-open): %v", derr), false
			}
			res, err = cli.Emit(ctx, ev)
		}
		if err != nil {
			return fmt.Sprintf("emit failed: %v", err), true
		}
		b, _ := json.Marshal(res)
		return string(b), false

	case "aaf_list_sessions":
		var (
			res schema.FlowEvent
			err error
		)
		if s.SessionsFn != nil {
			res, err = s.SessionsFn(ctx)
		} else {
			cli, _, derr := DiscoverClient(s.DiscoveryPath, 600*time.Millisecond)
			if derr != nil {
				return fmt.Sprintf("AAF runtime offline: %v", derr), false
			}
			res, err = cli.Sessions(ctx)
		}
		if err != nil {
			return fmt.Sprintf("sessions query failed: %v", err), true
		}
		b, _ := json.Marshal(res)
		return string(b), false

	case "aaf_mark_read":
		key := FirstString(args, "session_key", "sessionKey")
		var (
			res schema.FlowEvent
			err error
		)
		if s.MarkReadFn != nil {
			res, err = s.MarkReadFn(ctx, key)
		} else {
			cli, _, derr := DiscoverClient(s.DiscoveryPath, 600*time.Millisecond)
			if derr != nil {
				return fmt.Sprintf("AAF runtime offline: %v", derr), false
			}
			res, err = cli.MarkRead(ctx, key)
		}
		if err != nil {
			return fmt.Sprintf("mark_read failed: %v", err), true
		}
		b, _ := json.Marshal(res)
		return string(b), false

	default:
		return "unknown tool: " + name, true
	}
}
