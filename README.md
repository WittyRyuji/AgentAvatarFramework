# Agent Avatar Framework (AAF)

> Ultra-lightweight, ADE-agnostic native desktop avatar framework for AI coding agents — single-process runtime (`< 80 MB` RAM), TOML-driven `.aafpack` avatar packages, lightweight FastAPI-style OpenAPI 3.1 local API, and multi-agent magical fairy-glow presence.

## Architecture
See [docs/architecture.md](docs/architecture.md) for the complete architecture, `.aafpack` v1 schema, multi-agent presence design, and ADE compatibility matrix.

## Phase 1 Core Packages
- `core/schema` — Vendor-neutral event contracts, 4-tier declarative `JumpAction`, runtime discovery, and FastAPI-style `422` error schemas.
- `core/avatar` — `.aafpack` v1 TOML loader (`avatar.toml` + optional `dialogues.toml`), zip-slip-safe extractor, 4-state immutable backbone validator (`idle / working / asking / error`), and hot-swap `PackStore`.
- `core/eventflow` — Cross-ADE multi-session state engine (`Error > Asking > Working > Done > Idle`), subagent rollup, TTL zombie reaping, and SSE fan-out.
- `core/api` — Lightweight FastAPI-style generic HTTP router over Go stdlib `net/http` with automatic OpenAPI 3.1 (`/v1/openapi.json`) and `/v1/docs`.
- `core/multiagent` — Pure-math multi-agent fairy-glow presence physics (non-repeating multi-harmonic vertical wander, slow breathing, pseudo-3D depth sorting, and subtle avatar rim-light vectors).
