package common

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/api"
	"github.com/WittyRyuji/AgentAvatarFramework/core/eventflow"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestDiscoverClientEmitAndFailOpen(t *testing.T) {
	flow := eventflow.New(eventflow.Options{DoneDebounce: -1, DoneSettle: -1})
	defer flow.Close()
	r := api.NewServer(api.ServerConfig{Version: "0.2.0", Token: "tok-123", Flow: flow})
	ts := httptest.NewServer(r.Handler())
	defer ts.Close()

	discPath := filepath.Join(t.TempDir(), "runtime.json")
	addr := strings.TrimPrefix(ts.URL, "http://")
	if err := schema.WriteDiscovery(discPath, schema.RuntimeDiscovery{Addr: addr, Token: "tok-123", PID: 1}); err != nil {
		t.Fatalf("WriteDiscovery: %v", err)
	}

	cli, _, err := DiscoverClient(discPath, time.Second)
	if err != nil {
		t.Fatalf("DiscoverClient: %v", err)
	}
	res, err := cli.Emit(context.Background(), schema.Event{
		AdapterID:   "codex",
		SourceLabel: "Codex",
		SessionID:   "t1",
		State:       schema.StateWorking,
		Title:       "Refactor",
	})
	if err != nil {
		t.Fatalf("Emit: %v", err)
	}
	if res.State != schema.StateWorking || res.ActiveCount != 1 {
		t.Fatalf("unexpected FlowEvent: %+v", res)
	}

	// Fail-open when runtime.json does not exist must return nil immediately.
	if err := EmitFailOpen(filepath.Join(t.TempDir(), "missing.json"), schema.Event{AdapterID: "x", SessionID: "1", State: schema.StateIdle}); err != nil {
		t.Fatalf("expected fail-open nil error, got %v", err)
	}
}

func TestMCPStdioServerLifecycleAndTools(t *testing.T) {
	flow := eventflow.New(eventflow.Options{DoneDebounce: -1, DoneSettle: -1})
	defer flow.Close()

	srv := &MCPServer{
		AdapterID:   "workbuddy",
		SourceLabel: "WorkBuddy",
		HostExe:     "WorkBuddy.exe",
		EmitFn: func(_ context.Context, ev schema.Event) (schema.FlowEvent, error) {
			return flow.Ingest(ev), nil
		},
		SessionsFn: func(_ context.Context) (schema.FlowEvent, error) {
			return flow.Current(), nil
		},
		MarkReadFn: func(_ context.Context, key string) (schema.FlowEvent, error) {
			return flow.MarkRead(key), nil
		},
	}

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"aaf_set_state","arguments":{"state":"asking","session_id":"wb-1","title":"PPT Deck","question":"导出 PDF 吗？","options":["是","否"]}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"aaf_list_sessions","arguments":{}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.ServeStdio(context.Background(), strings.NewReader(input), &out); err != nil {
		t.Fatalf("ServeStdio: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 JSON-RPC responses (notification ignored), got %d:\n%s", len(lines), out.String())
	}

	var callResp map[string]any
	if err := json.Unmarshal([]byte(lines[2]), &callResp); err != nil {
		t.Fatalf("decode callResp: %v", err)
	}
	cur := flow.Current()
	if cur.State != schema.StateAsking || len(cur.Unread) != 1 || cur.Unread[0].SourceLabel != "WorkBuddy" {
		t.Fatalf("expected WorkBuddy asking state in eventflow, got %+v", cur)
	}
}

func TestProjectNameFromCWD(t *testing.T) {
	tests := []struct {
		name string
		cwd  string
		want string
	}{
		{name: "windows path", cwd: `D:\Development\WittyWorkGo`, want: "WittyWorkGo"},
		{name: "windows trailing backslash", cwd: `D:\Development\WittyWorkGo\`, want: "WittyWorkGo"},
		{name: "posix path", cwd: "/home/runner/work/AgentAvatarFramework", want: "AgentAvatarFramework"},
		{name: "posix trailing slash", cwd: "/Users/ryuji/dev/aaf/", want: "aaf"},
		{name: "unc path", cwd: `\\fileserver\team\MyProject`, want: "MyProject"},
		{name: "windows drive root", cwd: `D:\`, want: ""},
		{name: "windows bare drive", cwd: `C:`, want: ""},
		{name: "posix root", cwd: "/", want: ""},
		{name: "dot", cwd: ".", want: ""},
		{name: "empty", cwd: "   ", want: ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ProjectNameFromCWD(tc.cwd); got != tc.want {
				t.Fatalf("ProjectNameFromCWD(%q) = %q, want %q", tc.cwd, got, tc.want)
			}
		})
	}
}
