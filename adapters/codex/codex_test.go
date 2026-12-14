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
