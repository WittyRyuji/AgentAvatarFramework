package main

import (
	"bytes"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/api"
	"github.com/WittyRyuji/AgentAvatarFramework/core/avatar"
	"github.com/WittyRyuji/AgentAvatarFramework/core/eventflow"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestCLIEndToEndAllFourADEsAndPackValidation(t *testing.T) {
	tmp := t.TempDir()
	store := avatar.NewStore(filepath.Join(tmp, "cache"))
	if _, err := store.RegisterDir(filepath.Join("..", "..", "examples", "minimal-avatar")); err != nil {
		t.Fatalf("RegisterDir: %v", err)
	}

	flow := eventflow.New(eventflow.Options{DoneDebounce: -1, DoneSettle: -1})
	defer flow.Close()
	r := api.NewServer(api.ServerConfig{Version: "0.2.0", Token: "cli-tok", Flow: flow, Packs: store})
	ts := httptest.NewServer(r.Handler())
	defer ts.Close()

	discPath := filepath.Join(tmp, "runtime.json")
	if err := schema.WriteDiscovery(discPath, schema.RuntimeDiscovery{
		Addr:  strings.TrimPrefix(ts.URL, "http://"),
		Token: "cli-tok",
		PID:   os.Getpid(),
	}); err != nil {
		t.Fatalf("WriteDiscovery: %v", err)
	}
	t.Setenv("AAF_DISCOVERY", discPath)

	// 1. Simulate all 4 ADE hooks flowing into the single AAF runtime!
	var out, errBuf bytes.Buffer

	// AG: Working
	if code := run([]string{"hook", "antigravity", "PreInvocation"}, strings.NewReader(`{"conversation_id":"ag-1","title":"AAF Phase 3"}`), &out, &errBuf); code != 0 {
		t.Fatalf("ag hook failed: %d", code)
	}
	// Codex legacy notify: Done
	if code := run([]string{"hook", "codex-notify", `{"type":"agent-turn-complete","thread-id":"cx-1","cwd":"D:\\Repo\\CodexProj","last-assistant-message":"Done"}`}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("codex-notify hook failed: %d", code)
	}
	// WorkBuddy: Asking
	if code := run([]string{"hook", "workbuddy", "PreToolUse"}, strings.NewReader(`{"session_id":"wb-1","title":"周报汇总","tool_name":"ask_user","tool_input":{"question":"发给全员吗？"}}`), &out, &errBuf); code != 0 {
		t.Fatalf("workbuddy hook failed: %d", code)
	}
	// DSH: Working + SubagentStart
	if code := run([]string{"hook", "dsh", "SubagentStart"}, strings.NewReader(`{"session_id":"dsh-1","subagent_id":"dsh-sub-1","cwd":"D:\\Repo\\DSHCore","role":"Tester"}`), &out, &errBuf); code != 0 {
		t.Fatalf("dsh hook failed: %d", code)
	}

	// 2. Verify `aaf status` aggregates all 4 ADEs cleanly (Asking > Working > Done).
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"status"}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("aaf status failed: %d stderr=%s", code, errBuf.String())
	}
	statusTxt := out.String()
	for _, must := range []string{"state=asking", "[AG]", "[Codex]", "[WorkBuddy]", "[DSH]"} {
		if !strings.Contains(statusTxt, must) {
			t.Fatalf("expected %q in aaf status output:\n%s", must, statusTxt)
		}
	}

	// 3. Verify `aaf pack validate` on examples/minimal-avatar.
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"pack", "validate", filepath.Join("..", "..", "examples", "minimal-avatar")}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("aaf pack validate failed: %d stderr=%s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), "VALID PACK") {
		t.Fatalf("unexpected pack validate output: %s", out.String())
	}

	// 4. Verify `aaf install all` generates clean config bundles for all 4 ADEs!
	installDir := filepath.Join(tmp, "exported_adapters")
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"install", "all", "--out", installDir, "--bin", `C:\AAF\aaf.exe`}, strings.NewReader(""), &out, &errBuf); code != 0 {
		t.Fatalf("aaf install all failed: %d stderr=%s", code, errBuf.String())
	}
	for _, rel := range []string{
		filepath.Join("antigravity", "hooks.json"),
		filepath.Join("antigravity", "mcp.json"),
		filepath.Join("codex", ".agents", "plugins", "marketplace.json"),
		filepath.Join("codex", "aaf-codex", ".codex-plugin", "plugin.json"),
		filepath.Join("codex", "aaf-codex", "hooks", "hooks.json"),
		filepath.Join("codex", "aaf-codex", "scripts", "hook.ps1"),
		filepath.Join("workbuddy", "aaf-companion", "hooks", "hooks.json"),
		filepath.Join("workbuddy", "aaf-companion", "settings_hooks_snippet.json"),
		filepath.Join("workbuddy", "aaf-companion", "workbuddy_mcp.json"),
		filepath.Join("dsh", "aaf_dsh_plugin.mjs"),
		filepath.Join("dsh", "hooks.json"),
		filepath.Join("dsh", "cordis.patch.yml"),
	} {
		if _, err := os.Stat(filepath.Join(installDir, rel)); err != nil {
			t.Fatalf("expected generated adapter file %s: %v", rel, err)
		}
	}
}
