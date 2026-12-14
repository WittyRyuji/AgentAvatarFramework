package dsh

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestDSHLifecycleSubagentAndCordisBundle(t *testing.T) {
	ev, ok := ParseHook("SubagentStart", []byte(`{
		"session_id": "dsh-main-1",
		"subagent_id": "dsh-sub-7",
		"cwd": "D:\\Development\\AgentAvatarFramework",
		"role": "Codebase Researcher"
	}`))
	if !ok || ev.AdapterID != "dsh" || ev.SourceLabel != "DSH" || ev.ParentSessionID != "dsh-main-1" || ev.SessionID != "dsh-sub-7" || ev.State != schema.StateWorking {
		t.Fatalf("unexpected DSH SubagentStart event: %+v (ok=%v)", ev, ok)
	}
	if ev.JumpAction == nil || ev.JumpAction.HostExe != "DeepSeek Harness.exe" {
		t.Fatalf("expected HostExe='DeepSeek Harness.exe', got %+v", ev.JumpAction)
	}

	evStop, ok := ParseHook("Stop", []byte(`{"session_id": "dsh-main-1", "title": "Cordis Refactor"}`))
	if !ok || evStop.State != schema.StateDone {
		t.Fatalf("unexpected DSH Stop event: %+v", evStop)
	}

	dir := t.TempDir()
	files, err := WriteConfigBundle(dir, `C:\AAF\aaf.exe`)
	if err != nil || len(files) != 3 {
		t.Fatalf("WriteConfigBundle failed: err=%v files=%v", err, files)
	}
	patchRaw, err := os.ReadFile(filepath.Join(dir, "cordis.patch.yml"))
	if err != nil || !strings.Contains(string(patchRaw), "aaf_dsh_plugin.mjs") {
		t.Fatalf("expected cordis.patch.yml referencing aaf_dsh_plugin.mjs, got: %s", string(patchRaw))
	}
	raw, err := os.ReadFile(filepath.Join(dir, "hooks.json"))
	if err != nil {
		t.Fatalf("read hooks.json: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil || len(parsed) != 7 {
		t.Fatalf("expected 7 valid DSH hook keys, err=%v len=%d", err, len(parsed))
	}
}
