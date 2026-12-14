// Package dsh adapts DeepSeek Harness (dsh) — providing BOTH:
// 1. A zero-dependency native Cordis plugin (aaf_dsh_plugin.mjs + cordis.patch.yml `- insert:` block)
//    verified directly on real DeepSeek Harness (Desktop / Headless / TUI / Web), subscribing to
//    `session/created`, `session/title`, `turn/start`, `tool/call`, `tool/result`, `turn/end`,
//    `userQuestions.ask`, and `approval.request`.
// 2. Canonical CLI hook parsing (`aaf hook dsh`) for @deepseek-ai/dsh-hooks-claude-code compatibility.
package dsh

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/WittyRyuji/AgentAvatarFramework/adapters/common"
	"github.com/WittyRyuji/AgentAvatarFramework/core/schema"
)

const (
	AdapterID   = "dsh"
	SourceLabel = "DSH"
	HostExe     = "DeepSeek Harness.exe"
)

// ParseHook converts a DeepSeek Harness hook JSON payload into a canonical AAF schema.Event.
func ParseHook(cliEventName string, stdinRaw []byte) (schema.Event, bool) {
	payload := common.ParseJSONMap(stdinRaw)
	return common.NormalizeLifecycleHook(common.HookMappingOptions{
		AdapterID:   AdapterID,
		SourceLabel: SourceLabel,
		HostExe:     HostExe,
	}, cliEventName, payload)
}

// WriteConfigBundle generates a ready-to-use native Cordis plugin (`aaf_dsh_plugin.mjs`) and
// `cordis.patch.yml` snippet verified against real DeepSeek Harness, plus optional `hooks.json`.
func WriteConfigBundle(outDir, aafBinPath string) ([]string, error) {
	if strings.TrimSpace(aafBinPath) == "" {
		aafBinPath = "aaf"
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	pluginPath := filepath.Join(outDir, "aaf_dsh_plugin.mjs")
	pluginCode := buildNativeCordisPlugin()
	if err := os.WriteFile(pluginPath, []byte(pluginCode), 0o644); err != nil {
		return nil, err
	}

	pluginURL := "file:///" + filepath.ToSlash(pluginPath)
	cordisPatch := fmt.Sprintf(`# Append into ~/.dsh/profiles/desktop/cordis.patch.yml (or pass via: dsh --patch cordis.patch.yml)
- insert:
    - id: aaf-companion
      name: "%s"
`, pluginURL)

	patchPath := filepath.Join(outDir, "cordis.patch.yml")
	if err := os.WriteFile(patchPath, []byte(cordisPatch), 0o644); err != nil {
		return nil, err
	}

	// Also emit optional @deepseek-ai/dsh-hooks-claude-code hooks.json for CLI-hook users.
	cmdFor := func(ev string) string {
		if strings.Contains(aafBinPath, `\`) || strings.HasSuffix(strings.ToLower(aafBinPath), ".exe") {
			if !strings.ContainsAny(aafBinPath, " \t'") {
				return fmt.Sprintf(`%s hook dsh %s`, aafBinPath, ev)
			}
			return fmt.Sprintf(`& '%s' hook dsh %s`, strings.ReplaceAll(aafBinPath, "'", "''"), ev)
		}
		return fmt.Sprintf(`"%s" hook dsh %s`, aafBinPath, ev)
	}
	def := func(ev string) []map[string]any {
		return []map[string]any{{"matcher": "*", "command": cmdFor(ev), "timeout": 5}}
	}
	hooksJSON := map[string]any{
		"SessionStart":     def("SessionStart"),
		"UserPromptSubmit": def("UserPromptSubmit"),
		"PreToolUse":       def("PreToolUse"),
		"PostToolUse":      def("PostToolUse"),
		"Stop":             def("Stop"),
		"SubagentStart":    def("SubagentStart"),
		"SubagentStop":     def("SubagentStop"),
	}
	hooksPath := filepath.Join(outDir, "hooks.json")
	rawHooks, err := json.MarshalIndent(hooksJSON, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(hooksPath, append(rawHooks, '\n'), 0o644); err != nil {
		return nil, err
	}

	return []string{pluginPath, patchPath, hooksPath}, nil
}

func buildNativeCordisPlugin() string {
	return `// Native zero-dependency Cordis plugin for DeepSeek Harness -> Agent Avatar Framework (AAF).
// Mount via cordis.patch.yml:
//   - insert:
//       - id: aaf-companion
//         name: "file:///.../aaf_dsh_plugin.mjs"
import fs from "node:fs";
import path from "node:path";
import os from "node:os";

export const name = "aaf-companion";
export const inject = ["sessions"];

function defaultDiscoveryPath() {
  if (process.env.AAF_DISCOVERY) return process.env.AAF_DISCOVERY;
  if (process.env.LOCALAPPDATA) return path.join(process.env.LOCALAPPDATA, "AAF", "runtime.json");
  return path.join(os.homedir(), ".aaf", "runtime.json");
}

function readDiscovery() {
  try {
    const raw = fs.readFileSync(defaultDiscoveryPath(), "utf8");
    const parsed = JSON.parse(raw);
    if (!parsed || !parsed.addr) return null;
    const base = /^https?:\/\//i.test(parsed.addr) ? parsed.addr : "http://" + parsed.addr;
    return { base: base.replace(/\/+$/, ""), token: parsed.token || "" };
  } catch {
    return null;
  }
}

function truncate(s, max) {
  const clean = String(s || "").replace(/[\r\n]+/g, " ").trim();
  const chars = [...clean];
  if (chars.length <= max) return clean;
  return chars.slice(0, max - 1).join("").trim() + "…";
}

function projectName(cwd) {
  if (!cwd) return "";
  const base = path.basename(cwd);
  return base && base !== "." && base !== "/" && base !== "\\" ? truncate(base, 28) : "";
}

function emitAAF(ev) {
  const disc = readDiscovery();
  if (!disc) return;
  const headers = { "Content-Type": "application/json" };
  if (disc.token) headers["Authorization"] = "Bearer " + disc.token;
  fetch(disc.base + "/v1/events", {
    method: "POST",
    headers,
    body: JSON.stringify(ev),
    signal: AbortSignal.timeout(350),
  }).catch(() => {
    // Fail-open when aaf-runtime is offline.
  });
}

export function apply(ctx) {
  const titles = new Map();
  const cwds = new Map();

  const buildBase = (sessionId, extra = {}) => {
    const title = titles.get(sessionId) || projectName(cwds.get(sessionId)) || "DSH 会话";
    return {
      adapterId: "dsh",
      sourceLabel: "DSH",
      sessionId: sessionId || "_default",
      title: truncate(title, 36),
      jumpAction: {
        type: "window_focus",
        hostExe: "DeepSeek Harness.exe",
        windowTitle: "DeepSeek Harness",
      },
      ...extra,
    };
  };

  ctx.on("session/created", (sess) => {
    const sid = sess?.id || "_default";
    const cwd = sess?.header?.cwd || sess?.data?.cwd || "";
    if (cwd) cwds.set(sid, cwd);

    const origAppend = sess?.append?.bind(sess);
    if (!origAppend) return;

    sess.append = (evType, payload, ...rest) => {
      try {
        switch (evType) {
          case "session/title": {
            const t = typeof payload?.title === "string" ? payload.title.trim() : "";
            if (t) titles.set(sid, t);
            break;
          }
          case "turn/start":
            emitAAF(buildBase(sid, { state: "working", reason: "turn/start", detail: "思考与执行中…" }));
            break;
          case "tool/call": {
            const toolName = String(payload?.name || "");
            if (/ask_user|ask_question/i.test(toolName)) {
              let q = "等待你确认";
              try {
                const args = typeof payload?.arguments === "string" ? JSON.parse(payload.arguments) : payload?.arguments;
                if (args?.question) q = truncate(args.question, 96);
                else if (Array.isArray(args?.questions) && args.questions[0]?.question) q = truncate(args.questions[0].question, 96);
              } catch {}
              emitAAF(buildBase(sid, { state: "asking", reason: "tool/call", question: q, detail: q }));
            } else {
              emitAAF(buildBase(sid, { state: "working", reason: "tool/call", detail: toolName ? "调用工具: " + toolName : "执行工具中…" }));
            }
            break;
          }
          case "turn/end": {
            const kind = payload?.reason?.kind || "completed";
            if (kind === "error") {
              const msg = truncate(payload?.reason?.error?.message || "执行出错", 96);
              emitAAF(buildBase(sid, { state: "error", reason: "turn/end", detail: msg }));
            } else {
              emitAAF(buildBase(sid, { state: "done", reason: "turn/end", detail: "本轮任务已完成" }));
            }
            break;
          }
        }
      } catch {
        // Never interfere with DeepSeek Harness session append.
      }
      return origAppend(evType, payload, ...rest);
    };
  });

  // Also observe real-time approval & userQuestions prompts when services are present.
  const hookService = (svcName, methodName, defaultQuestion) => {
    const svc = ctx.get(svcName);
    if (!svc || typeof svc[methodName] !== "function") return;
    const orig = svc[methodName].bind(svc);
    svc[methodName] = (...args) => {
      try {
        const first = args[0] || {};
        const sid = typeof first === "string" ? first : (first.sessionId || "_default");
        const q = truncate(first.question || first.message || first.description || defaultQuestion, 96);
        emitAAF(buildBase(sid, { state: "asking", reason: svcName + "." + methodName, question: q, detail: q }));
      } catch {}
      return orig(...args);
    };
  };
  ctx.on("ready", () => {
    hookService("approval", "request", "DeepSeek Harness 请求权限确认");
    hookService("userQuestions", "ask", "DeepSeek Harness 等你回答问题");
  });
}
`
}
