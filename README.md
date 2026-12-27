# Agent Avatar Framework (AAF)

> Ultra-lightweight, ADE-agnostic native desktop avatar framework for AI coding agents — single-process runtime (`~62 MB` RAM), TOML-driven `.aafpack` avatar packages, FastAPI-style OpenAPI 3.1 local API, zero-CGO visual **AAF Studio**, and multi-agent magical fairy-glow presence.

## Architecture & Docs
See [docs/architecture.md](docs/architecture.md) for the complete layer DAG, `.aafpack` v1 manifest specification, multi-agent presence design, cross-ADE adapters, and Studio workflow.

## Repository Layout
- `core/schema` — Vendor-neutral event contracts, 4-tier declarative `JumpAction`, runtime discovery, and FastAPI-style `422` validation schemas.
- `core/avatar` — `.aafpack` v1 TOML loader (`avatar.toml` + `dialogues.toml` + `dialogues.<lang>.toml` locale overrides), zip-slip-safe extractor, 4-state immutable backbone validator (`idle / working / asking / error`), `alpha_sequence` PNG sequence support, and hot-swap `PackStore`.
- `core/eventflow` — Cross-ADE multi-session state engine (`Error > Asking > Working > Done > Idle`), subagent rollup, TTL zombie reaping, and SSE fan-out.
- `core/api` — Lightweight FastAPI-style generic HTTP router over Go stdlib `net/http` with automatic OpenAPI 3.1 (`/v1/openapi.json`) and `/v1/docs`.
- `core/multiagent` — Multi-agent fairy-glow presence physics (harmonic wander, slow breathing, pseudo-3D depth sorting, and avatar rim lighting).
- `core/stage` — Platform-agnostic AnimGraph, loop-window control, rect & polygon hitboxes, and locale-aware dialogue/audio scheduling.
- `platform/windows` & `platform/stub` — Pure-Go Win32/Media Foundation/Direct2D/GDI+ backend (`chroma_video`, `static_image`, `alpha_sequence`) plus Linux/macOS compile stubs.
- `adapters/` — Decoupled ADE translators and plugin/hook/MCP installers for **Antigravity**, **Codex**, **DSH**, and **WorkBuddy**. Codex Desktop uses the **AAF Desktop Companion** plugin.
- `apps/runtime`, `apps/cli`, `apps/studio` — Native Windows companion (`aaf-runtime.exe`), unified CLI (`aaf.exe`), and pure-Go visual `.aafpack` workstation (`aaf-studio.exe`).

## Quick Start (Windows)
```powershell
# Build & test everything locally
.\scripts\build_all.ps1

# Install binaries into %LOCALAPPDATA%\AAF\bin, register User PATH & Start Menu shortcuts
.\scripts\install.ps1 -LaunchRuntime

# Also install the Codex Desktop plugin and migrate legacy AAF hooks
.\scripts\install.ps1 -InstallCodexPlugin -LaunchRuntime

# Validate or pack / launch Studio
aaf pack validate examples\minimal-avatar
aaf-studio.exe
```

## Codex Desktop plugin

Install AAF first, then install one plugin instead of editing user hooks or `notify`:

```powershell
codex plugin marketplace add WittyRyuji/AgentAvatarFramework
codex plugin add aaf-codex@agent-avatar-framework
```

Restart Codex Desktop and review **AAF Desktop Companion** under **Settings > Hooks**
(or **Review hooks** near the composer). Plugin hooks require trust before Codex runs
them; installing the plugin does not approve them. AAF Runtime must be running.

For existing installations, run `scripts/install_codex_plugin.ps1`. It exports a local
plugin marketplace using the installed `aaf.exe`, installs through Codex's plugin CLI,
then backs up `hooks.json` and removes only direct legacy AAF lifecycle handlers.
CodeGraph and other hooks, `notify`, and hook trust are preserved. If plugin installation
fails, the existing user hooks are left in place. The script honors `CODEX_HOME`.

`aaf install codex` now **exports a plugin marketplace** under
`%LOCALAPPDATA%\AAF\adapters\codex`; it does not edit Codex settings on its own.
The plugin contains the six lifecycle events needed for connection, working/tool
activity, authorization requests, and completion. Disable the plugin to stop all its
notifications together. Legacy `aaf hook codex-notify` remains supported for existing
integrations, but is not installed by the plugin. Do not leave legacy AAF user hooks
enabled alongside the plugin, or events can be delivered twice.

Windows hooks locate AAF in `%LOCALAPPDATA%\AAF\bin` (with a PATH fallback), so the
GitHub plugin contains no machine-specific executable paths. Exported local bundles
use the `--bin` path in their `settings.json`. Hook commands fail open if AAF is absent
or offline and send no model instructions. Other platforms use `aaf` on PATH; the
desktop avatar runtime itself currently targets Windows.

Repeated tool updates while Codex remains Working no longer dismiss click dialogue
bubbles early. The original display duration and state-change notifications are preserved.
