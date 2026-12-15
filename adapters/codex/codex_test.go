package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestCodexHooksAndLegacyNotify(t *testing.T) {
	// 1. Modern hooks.json PermissionRequest -> asking
	ev, ok := ParseHook("PermissionRequest", []byte(`{
		"session_id": "cx-1",
		"cwd": "D:\\Development\\WittyWorkGo",
		"tool_name": "Bash",
		"message": "Run go test ./..."
	}`))
	if !ok || ev.State != schema.StateAsking || ev.SourceLabel != "Codex" || ev.Title != "WittyWorkGo" {
		t.Fatalf("unexpected PermissionRequest event: %+v (ok=%v)", ev, ok)
	}
	if ev.JumpAction == nil || ev.JumpAction.Type != schema.JumpURI || ev.JumpAction.URI != "codex://threads/cx-1" {
		t.Fatalf("expected codex://threads/cx-1 JumpURI, got %+v", ev.JumpAction)
	}

	// 1b. Thread title resolution from ~/.codex/session_index.jsonl overrides CWD fallback.
	fakeCodexHome := t.TempDir()
	indexContent := `{"id":"cx-real-99","thread_name":"旧标题","updated_at":"2026-12-15T10:00:00Z"}` + "\n" +
		`{"id":"cx-real-99","thread_name":"测试 GPT","updated_at":"2026-12-15T14:58:23Z"}` + "\n"
	if err := os.WriteFile(filepath.Join(fakeCodexHome, "session_index.jsonl"), []byte(indexContent), 0o644); err != nil {
		t.Fatalf("write session_index.jsonl: %v", err)
	}
	evIdx, ok := ParseHookWithCodexHome("Stop", []byte(`{
		"session_id": "cx-real-99",
		"cwd": "D:\\Development\\AgentAvatarFramework"
	}`), fakeCodexHome)
	if !ok || evIdx.Title != "测试 GPT" {
		t.Fatalf("expected thread_name '测试 GPT' from session_index.jsonl, got %+v (ok=%v)", evIdx, ok)
	}
	if evIdx.JumpAction == nil || evIdx.JumpAction.Type != schema.JumpURI || evIdx.JumpAction.URI != "codex://threads/cx-real-99" {
		t.Fatalf("expected codex://threads/cx-real-99 JumpURI, got %+v", evIdx.JumpAction)
	}

	// 2. Regression: SessionEnd fires ~230ms after Stop in real Codex 0.177.1 and must NOT clobber DoneDebounce.
	if _, ok := ParseHook("SessionEnd", []byte(`{"session_id":"cx-1","hook_event_name":"SessionEnd","reason":"other"}`)); ok {
		t.Fatalf("expected SessionEnd to be ignored so unread done persists")
	}

	// 3. Legacy config.toml notify -> agent-turn-complete -> done
	ev2, ok := ParseNotify(`{
		"type": "agent-turn-complete",
		"thread-id": "thr-42",
		"input-messages": ["Fix SQL migration bug"],
		"last-assistant-message": "All 12 migration tests pass."
	}`)
	if !ok || ev2.State != schema.StateDone || ev2.SessionID != "thr-42" || ev2.Title != "Fix SQL migration bug" {
		t.Fatalf("unexpected legacy notify event: %+v (ok=%v)", ev2, ok)
	}

	// 4. Regression: PowerShell-safe command formatting (no bare quoted .exe paths; space paths use `& '...'`).
	dir := t.TempDir()
	written, err := WriteConfigBundle(dir, `C:\Program Files\AAF\aaf.exe`)
	if err != nil || len(written) != 2 {
		t.Fatalf("WriteConfigBundle failed: err=%v files=%v", err, written)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "hooks.json"))
	if err != nil {
		t.Fatalf("read hooks.json: %v", err)
	}
	if !strings.Contains(string(raw), `& 'C:\\Program Files\\AAF\\aaf.exe' hook codex Stop`) {
		t.Fatalf("expected unescaped PowerShell call operator for space-containing Windows path, got:\n%s", string(raw))
	}
	if strings.Contains(string(raw), `"SessionEnd"`) {
		t.Fatalf("hooks.json must not register SessionEnd")
	}
}
