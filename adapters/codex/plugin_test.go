package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

func TestPluginBundleIsDiscoverableAndPreservesLifecycle(t *testing.T) {
	dir := t.TempDir()
	bin := `C:\Program Files\AAF's Companion\aaf.exe`
	written, err := WritePluginBundle(dir, bin)
	if err != nil || len(written) != 5 {
		t.Fatalf("export: files=%v err=%v", written, err)
	}
	readJSON := func(path string, dst any) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, dst); err != nil {
			t.Fatal(err)
		}
	}
	var market struct {
		Name    string
		Plugins []struct {
			Name   string
			Source struct{ Path string }
		}
	}
	readJSON(filepath.Join(".agents", "plugins", "marketplace.json"), &market)
	if market.Name != "agent-avatar-framework" || len(market.Plugins) != 1 || market.Plugins[0].Name != "aaf-codex" {
		t.Fatalf("unexpected marketplace: %+v", market)
	}
	pluginDir := filepath.FromSlash(market.Plugins[0].Source.Path)
	var manifest struct{ Name, Hooks string }
	readJSON(filepath.Join(pluginDir, ".codex-plugin", "plugin.json"), &manifest)
	if manifest.Name != "aaf-codex" || manifest.Hooks != "./hooks/hooks.json" {
		t.Fatalf("unexpected manifest: %+v", manifest)
	}
	var hooks struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Type, Command, CommandWindows string
				Timeout                       int
			}
		}
	}
	readJSON(filepath.Join(pluginDir, filepath.FromSlash(manifest.Hooks)), &hooks)
	expected := map[string]schema.State{
		"SessionStart":      schema.StateIdle,
		"UserPromptSubmit":  schema.StateWorking,
		"PreToolUse":        schema.StateWorking,
		"PostToolUse":       schema.StateWorking,
		"PermissionRequest": schema.StateAsking,
		"Stop":              schema.StateDone,
	}
	if len(hooks.Hooks) != len(expected) {
		t.Fatalf("unexpected hook coverage: %+v", hooks.Hooks)
	}
	for event, want := range expected {
		groups := hooks.Hooks[event]
		if len(groups) != 1 || len(groups[0].Hooks) != 1 {
			t.Fatalf("duplicate or missing hook: %s", event)
		}
		h := groups[0].Hooks[0]
		if h.Type != "command" || h.Timeout != 5 || h.Command != "aaf hook codex "+event ||
			!strings.Contains(h.CommandWindows, "$env:PLUGIN_ROOT/scripts/hook.ps1") || !strings.HasSuffix(h.CommandWindows, " "+event) {
			t.Fatalf("invalid portable command for %s: %+v", event, h)
		}
		ev, ok := ParseHookWithCodexHome(event, []byte(`{"session_id":"plugin-test","tool_name":"Bash"}`), t.TempDir())
		if !ok || ev.State != want {
			t.Fatalf("%s: got %+v, want %s", event, ev, want)
		}
	}
	var settings struct{ AafBinary string }
	readJSON(filepath.Join(pluginDir, "settings.json"), &settings)
	if settings.AafBinary != bin {
		t.Fatalf("binary path was not preserved: %q", settings.AafBinary)
	}
	if _, err := os.Stat(filepath.Join(dir, "hooks.json")); !os.IsNotExist(err) {
		t.Fatal("plugin export must not create legacy top-level hooks.json")
	}
	if _, err := WritePluginBundle(dir, bin); err != nil {
		t.Fatalf("repeated export: %v", err)
	}
}

func TestRepositoryMarketplacePointsToEmbeddedPlugin(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", ".agents", "plugins", "marketplace.json"))
	if err != nil {
		t.Fatal(err)
	}
	var market struct {
		Plugins []struct{ Source struct{ Path string } }
	}
	if err := json.Unmarshal(raw, &market); err != nil {
		t.Fatal(err)
	}
	if len(market.Plugins) != 1 || market.Plugins[0].Source.Path != "./adapters/codex/plugin" {
		t.Fatalf("repository plugin is not discoverable: %s", raw)
	}
	if _, err := os.Stat(filepath.Join("plugin", ".codex-plugin", "plugin.json")); err != nil {
		t.Fatal(err)
	}
}
