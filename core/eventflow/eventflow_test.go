package eventflow

import (
	"testing"
	"time"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestPriorityArbitrationAndOrthogonalUnreadAcrossADEs(t *testing.T) {
	eng := New(Options{DoneDebounce: -1, DoneSettle: -1})
	defer eng.Close()

	// 1. Codex finishes a session -> Done + unread ✓.
	ev1 := eng.Ingest(schema.Event{AdapterID: "codex", SourceLabel: "Codex", SessionID: "c1", Title: "Refactor SQL", State: schema.StateDone})
	if ev1.State != schema.StateDone || len(ev1.Unread) != 1 {
		t.Fatalf("expected Done with 1 unread, got %+v", ev1)
	}

	// 2. Antigravity starts Working -> aggregate Working, but Codex unread ✓ MUST remain intact!
	ev2 := eng.Ingest(schema.Event{AdapterID: "antigravity", SourceLabel: "AG", SessionID: "a1", Title: "Gemini Iris", State: schema.StateWorking})
	if ev2.State != schema.StateWorking || len(ev2.Unread) != 1 || ev2.Unread[0].Key != "codex:c1" {
		t.Fatalf("expected Working while preserving codex unread, got %+v", ev2)
	}

	// 3. WittyWorkGo sends Asking (permission request) -> Asking overrides Working!
	ev3 := eng.Ingest(schema.Event{
		AdapterID: "wittywork", SourceLabel: "Witty", SessionID: "w1", Title: "ACP Core",
		State: schema.StateAsking, Question: "Allow go test?", Options: []string{"Allow", "Deny"},
	})
	if ev3.State != schema.StateAsking || ev3.Question != "Allow go test?" || len(ev3.Unread) != 2 {
		t.Fatalf("expected Asking > Working with 2 unread, got %+v", ev3)
	}

	// 4. Claude Code hits Error -> Error overrides Asking > Working > Done!
	ev4 := eng.Ingest(schema.Event{AdapterID: "claude", SourceLabel: "Claude", SessionID: "cl1", Title: "Fix Lint", State: schema.StateError, Detail: "exit 1"})
	if ev4.State != schema.StateError || len(ev4.Unread) != 3 || ev4.Unread[0].UnreadState != schema.StateError {
		t.Fatalf("expected Error highest priority with 3 unread sorted Error>Ask>Done, got %+v", ev4)
	}

	// 5. Mark Claude read -> drops cleanly to Witty Asking; mark Witty read -> drops to AG Working!
	ev5 := eng.MarkRead("claude:cl1")
	if ev5.State != schema.StateAsking {
		t.Fatalf("expected fallback to Asking after reading Error, got %q", ev5.State)
	}
	ev6 := eng.MarkRead("wittywork:w1")
	if ev6.State != schema.StateWorking || len(ev6.Unread) != 1 {
		t.Fatalf("expected fallback to Working with Codex Done still unread, got %+v", ev6)
	}
}

func TestSubagentRollupAndTTLZombieReaping(t *testing.T) {
	eng := New(Options{DoneDebounce: -1, DoneSettle: -1, DefaultTTL: 5 * time.Second})
	defer eng.Close()

	baseNow := time.Now()
	eng.nowFn = func() time.Time { return baseNow }

	// Parent + child subagent both Working.
	eng.Ingest(schema.Event{AdapterID: "antigravity", SessionID: "parent-1", Title: "Main", State: schema.StateWorking})
	evSub := eng.Ingest(schema.Event{AdapterID: "antigravity", SessionID: "sub-1", ParentSessionID: "parent-1", Title: "Browser", State: schema.StateWorking})
	if evSub.ActiveCount != 2 {
		t.Fatalf("expected 2 active sessions (parent + subagent), got %d", evSub.ActiveCount)
	}

	// Subagent finishes: must NOT create standalone unread badge or finish parent!
	evSubDone := eng.Ingest(schema.Event{AdapterID: "antigravity", SessionID: "sub-1", ParentSessionID: "parent-1", State: schema.StateDone})
	if evSubDone.State != schema.StateWorking || len(evSubDone.Unread) != 0 || evSubDone.ActiveCount != 1 {
		t.Fatalf("subagent completion polluted parent state: %+v", evSubDone)
	}

	// Advance clock past TTL -> zombie parent reaped cleanly back to Idle!
	eng.nowFn = func() time.Time { return baseNow.Add(10 * time.Second) }
	reaped := eng.ReapExpired()
	if reaped != 1 || eng.Current().State != schema.StateIdle {
		t.Fatalf("expected 1 zombie session reaped to Idle, got reaped=%d state=%q", reaped, eng.Current().State)
	}
}
