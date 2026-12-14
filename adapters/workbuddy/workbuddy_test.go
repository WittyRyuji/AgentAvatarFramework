package workbuddy

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestWorkBuddyHookAndBundle(t *testing.T) {
	ev, ok := ParseHook("UserPromptSubmit", []byte(`{
		"session_id": "wb-99",
		"title": "Q4 汇报 PPT",
		"prompt": "帮我汇总上周数据"
	}`))
	if !ok || ev.AdapterID != "workbuddy" || ev.SourceLabel != "WorkBuddy" || ev.State != schema.StateWorking || ev.Title != "Q4 汇报 PPT" {
		t.Fatalf("unexpected WorkBuddy event: %+v (ok=%v)", ev, ok)
	}
	if ev.JumpAction == nil || ev.JumpAction.HostExe != "WorkBuddy-app.exe" {
		t.Fatalf("expected HostExe='WorkBuddy-app.exe', got %+v", ev.JumpAction)
	}

	evAsk, ok := ParseHook("PreToolUse", []byte(`{
		"session_id": "wb-99",
		"title": "Q4 汇报 PPT",
		"tool_name": "ask_user",
		"tool_input": {"question": "是否发送到企业微信群？"}
	}`))
	if !ok || evAsk.State != schema.StateAsking || evAsk.Question != "是否发送到企业微信群？" {
		t.Fatalf("unexpected WorkBuddy asking event: %+v", evAsk)
	}

	dir := t.TempDir()
	files, err := WritePluginBundle(dir, `C:\AAF\aaf.exe`)
	if err != nil || len(files) != 4 {
		t.Fatalf("WritePluginBundle failed: err=%v files=%v", err, files)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "hooks", "hooks.json"))
	if err != nil {
		t.Fatalf("read hooks/hooks.json: %v", err)
	}
	var parsed struct {
		Hooks map[string]any `json:"hooks"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed.Hooks) != 7 {
		t.Fatalf("expected WorkBuddy object-format hooks.json with 7 events, err=%v len=%d", err, len(parsed.Hooks))
	}
}
