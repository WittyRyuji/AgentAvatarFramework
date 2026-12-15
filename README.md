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
- `adapters/` — Decoupled ADE translators and CLI/hook/MCP installers for **Antigravity**, **Codex**, **DSH**, and **WorkBuddy**.
- `apps/runtime`, `apps/cli`, `apps/studio` — Native Windows companion (`aaf-runtime.exe`), unified CLI (`aaf.exe`), and pure-Go visual `.aafpack` workstation (`aaf-studio.exe`).

## Quick Start (Windows)
```powershell
# Build & test everything locally
.\scripts\build_all.ps1

# Install binaries into %LOCALAPPDATA%\AAF\bin, register User PATH & Start Menu shortcuts
.\scripts\install.ps1 -LaunchRuntime

# Validate or pack / launch Studio
aaf pack validate examples\minimal-avatar
aaf-studio.exe
```
