//go:build windows

package codex

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsPluginHookForwardsUnicodeAndFailsOpen(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "plugin with spaces and ' quote")
	if _, err := WritePluginBundle(dir, ""); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "aaf-codex")
	fake := filepath.Join(dir, "fake aaf.ps1")
	log := filepath.Join(dir, "received.json")
	stub := `$payload = ($input | Out-String).Trim()
@{arguments=@($args);payload=$payload} | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath $env:AAF_TEST_LOG -Encoding UTF8
exit 7
`
	if err := os.WriteFile(fake, []byte(stub), 0o644); err != nil {
		t.Fatal(err)
	}
	settings, _ := json.Marshal(map[string]string{"aafBinary": fake})
	if err := os.WriteFile(filepath.Join(root, "settings.json"), settings, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AAF_TEST_LOG", log)
	t.Setenv("PLUGIN_ROOT", root)
	payload := `{"session_id":"unicode-test","prompt":"龙娘正在工作"}`
	cmd := exec.Command("powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", `& "$env:PLUGIN_ROOT/scripts/hook.ps1" UserPromptSubmit`)
	cmd.Stdin = strings.NewReader(payload)
	if out, err := cmd.CombinedOutput(); err != nil || len(out) != 0 {
		t.Fatalf("hook must be silent and fail open: %v %s", err, out)
	}
	raw, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Arguments []string
		Payload   string
	}
	if err := json.Unmarshal([]byte(strings.TrimPrefix(string(raw), "\ufeff")), &got); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got.Arguments, " ") != "hook codex UserPromptSubmit" || got.Payload != payload {
		t.Fatalf("payload or arguments changed: %+v", got)
	}
	// A damaged settings file must not block the user's next Codex turn either.
	if err := os.WriteFile(filepath.Join(root, "settings.json"), []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-File", filepath.Join(root, "scripts", "hook.ps1"), "Stop")
	cmd.Stdin = strings.NewReader(payload)
	if out, err := cmd.CombinedOutput(); err != nil || len(out) != 0 {
		t.Fatalf("broken settings must fail open: %v %s", err, out)
	}
}

func TestPluginInstallerMigratesOnlyAAFAndPreservesOnFailure(t *testing.T) {
	for _, failure := range []string{"", "export", "marketplace", "install"} {
		t.Run("failure="+failure, func(t *testing.T) {
			dir := t.TempDir()
			fakeAAF := filepath.Join(dir, "aaf.ps1")
			fakeCodex := filepath.Join(dir, "codex.ps1")
			if err := os.WriteFile(fakeAAF, []byte(`if ($env:AAF_TEST_FAIL -eq 'export') { exit 9 }; exit 0`), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(fakeCodex, []byte(`if (($args[1] -eq 'marketplace' -and $env:AAF_TEST_FAIL -eq 'marketplace') -or ($args[1] -eq 'add' -and $env:AAF_TEST_FAIL -eq 'install')) { exit 9 }; exit 0`), 0o644); err != nil {
				t.Fatal(err)
			}
			hooks := `{"description":"keep metadata","hooks":{"UserPromptSubmit":[{"matcher":"*","hooks":[{"type":"command","command":"codegraph prompt-hook","commandWindows":"codegraph.cmd prompt-hook","timeout":60},{"type":"command","command":"C:\\AAF\\aaf.exe hook codex UserPromptSubmit"}]}],"Stop":[{"hooks":[{"type":"command","command":"& 'C:\\Program Files\\AAF\\aaf.exe' hook codex Stop"}]}],"PreToolUse":[{"hooks":[{"type":"command","command":"echo aaf.exe hook codex PreToolUse"}]}]}}`
			hooksPath := filepath.Join(dir, "hooks.json")
			configPath := filepath.Join(dir, "config.toml")
			config := "notify = ['existing-notify']\n[agents]\nenabled = false\n[features]\nmulti_agent = false\n"
			if err := os.WriteFile(hooksPath, []byte(hooks), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(configPath, []byte(config), 0o644); err != nil {
				t.Fatal(err)
			}
			t.Setenv("AAF_TEST_FAIL", failure)
			script, _ := filepath.Abs(filepath.Join("..", "..", "scripts", "install_codex_plugin.ps1"))
			cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-File", script, "-AafBinary", fakeAAF, "-CodexCommand", fakeCodex, "-CodexHome", dir, "-OutputDir", filepath.Join(dir, "export"))
			out, runErr := cmd.CombinedOutput()
			if (runErr != nil) != (failure != "") {
				t.Fatalf("failure=%s err=%v output=%s", failure, runErr, out)
			}
			raw, err := os.ReadFile(hooksPath)
			if err != nil {
				t.Fatal(err)
			}
			if failure != "" {
				if string(raw) != hooks {
					t.Fatalf("failed installation changed existing hooks: %s", raw)
				}
			} else {
				var got struct {
					Description string
					Hooks       map[string][]struct {
						Matcher string
						Hooks   []struct {
							Command, CommandWindows string
							Timeout                 int
						}
					}
				}
				if err := json.Unmarshal(raw, &got); err != nil {
					t.Fatal(err)
				}
				group := got.Hooks["UserPromptSubmit"][0]
				if got.Description != "keep metadata" || group.Matcher != "*" || len(group.Hooks) != 1 || group.Hooks[0].Command != "codegraph prompt-hook" || group.Hooks[0].CommandWindows != "codegraph.cmd prompt-hook" || group.Hooks[0].Timeout != 60 || len(got.Hooks["Stop"]) != 0 || len(got.Hooks["PreToolUse"]) != 1 {
					t.Fatalf("migration lost unrelated data or left duplicate hooks: %s", raw)
				}
				backups, _ := filepath.Glob(hooksPath + ".before-aaf-plugin-*.bak")
				if len(backups) != 1 {
					t.Fatalf("missing backup: %v", backups)
				}
				backup, _ := os.ReadFile(backups[0])
				if string(backup) != hooks {
					t.Fatal("backup differs from original")
				}
				// A second installation is idempotent and does not create another backup.
				cmd = exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-File", script, "-AafBinary", fakeAAF, "-CodexCommand", fakeCodex, "-CodexHome", dir, "-OutputDir", filepath.Join(dir, "export"))
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("repeat install: %v %s", err, out)
				}
				backups, _ = filepath.Glob(hooksPath + ".before-aaf-plugin-*.bak")
				if len(backups) != 1 {
					t.Fatal("repeat install rewrote user hooks")
				}
			}
			if raw, _ := os.ReadFile(configPath); string(raw) != config {
				t.Fatal("installer modified notify, agent settings, or config.toml")
			}
		})
	}
}
