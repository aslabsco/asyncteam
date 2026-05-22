# Implementation Plan: Async AI Agent Coordination

**Branch**: `001-async-agent-coordination` | **Date**: 2026-05-22 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `specs/001-async-agent-coordination/spec.md`

## Summary

Build a single-node Go service that lets developers configure AI agents (folder + prompt + launcher), start them as OS subprocesses using pluggable AI tools (Kimi default, with Claude/Gemini/Codex support), stream their stdout via Server-Sent Events, and send human-in-the-loop feedback (approve, reject, comment) back through stdin. All state is persisted in SQLite with indefinite retention. A global YAML config file defines available launchers, their binary paths, and interaction message format templates.

## Technical Context

**Language/Version**: Go 1.23+

**Primary Dependencies**:
- `net/http` (standard library HTTP server)
- `database/sql` + `github.com/mattn/go-sqlite3` (SQLite driver)
- `os/exec` (process spawning and management)
- `gopkg.in/yaml.v3` (global config file parsing)
- `github.com/gorilla/mux` or `net/http` stdlib routing (lightweight REST API)

**Storage**: SQLite (file-based, WAL mode enabled)

**Testing**: `go test`, `github.com/stretchr/testify`

**Target Platform**: Linux amd64 / macOS (single-node local deployment)

**Project Type**: CLI + local HTTP server with embedded web UI

**Performance Goals**:
- Stream latency: <1s from process stdout to browser (SC-002)
- Agent CRUD: <100ms per operation
- Startup: service ready in <2s (after config validation)

**Constraints**:
- Single-machine deployment; no clustering
- SQLite file must handle indefinite append-only growth (output chunks + interactions)
- Process management must be robust against crashes and orphan cleanup
- Strict config file validation: refuse to start if `config.yaml` is missing or invalid

**Scale/Scope**:
- Up to 50 concurrently configured agents
- Only 1 active run session per agent at a time
- Indefinite historical session retention
- Multi-launcher: Kimi (default), Claude, Gemini, Codex (extensible via config)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

The project constitution (`.specify/memory/constitution.md`) is currently a template with no ratified principles. No gates to evaluate.

**Status**: Pass (no active principles to violate)

## Project Structure

### Documentation (this feature)

```text
specs/001-async-agent-coordination/
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output
└── tasks.md             # Phase 2 output (from /speckit-tasks)
```

### Source Code (repository root)

```text
config.yaml              # Global launcher definitions (shipped with Kimi defaults)

cmd/
└── asyncteam/
    └── main.go              # Entry point: config validation + HTTP server bootstrap

internal/
├── config/
│   ├── model.go             # LauncherConfig, GlobalConfig structs
│   └── loader.go            # YAML parsing + strict validation
├── agent/
│   ├── model.go             # Agent entity + validation
│   ├── store.go             # SQLite CRUD for agents
│   └── service.go           # Agent business logic + launcher validation
├── session/
│   ├── model.go             # RunSession + OutputChunk + Interaction entities
│   ├── store.go             # SQLite CRUD for sessions/chunks/interactions
│   ├── service.go           # Session lifecycle + orchestration
│   └── process.go           # os/exec wrapper: start, stop, stdin write, stdout pump
├── stream/
│   ├── sse.go               # Server-Sent Events broadcaster
│   └── hub.go               # Per-session subscriber management
├── server/
│   ├── router.go            # HTTP route registration
│   ├── agent_handler.go     # REST handlers for Agent CRUD
│   ├── session_handler.go   # REST handlers for sessions + SSE endpoint
│   └── interaction_handler.go # REST handlers for approve/reject/comment
├── db/
│   └── migrate.go           # Schema creation + WAL mode setup
└── web/
    └── static/              # Embedded HTML/JS UI (simple single-page app)

tests/
├── integration/
│   └── agent_lifecycle_test.go
└── unit/
    ├── agent_service_test.go
    ├── session_service_test.go
    └── process_test.go
```

**Structure Decision**: Single Go module with Clean Architecture-ish layers (`internal/{domain}/`). `cmd/asyncteam` is the only `main` package. The web UI is minimal static files served from `internal/web/static/` and embedded with `//go:embed`. A top-level `config.yaml` ships with the repo and defines all supported AI launchers.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No complexity violations identified. The architecture is intentionally minimal:
- Single binary, single SQLite file
- No external message queue (streaming via in-memory SSE hub)
- No frontend framework (plain HTML/JS)
- No authentication layer (single-operator local tool)
- Multi-launcher support is config-driven, not plugin-architecture (avoids dynamic loading complexity)
