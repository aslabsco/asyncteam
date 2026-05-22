# AsyncTeam

[![Go Version](https://img.shields.io/badge/go-1.23+-00ADD8?logo=go)](https://go.dev)
[![Tests](https://img.shields.io/badge/tests-passing-brightgreen)](https://github.com/asyncteam/asyncteam/actions)
[![SQLite](https://img.shields.io/badge/sqlite-3-003B57?logo=sqlite)](https://sqlite.org)

> **A single-node coordination server for asynchronous AI agents.**
>
> Configure agents, launch them with your favorite AI coding tool (Kimi, Claude, Gemini, Codex), stream their output in real time via Server-Sent Events, and steer them with human-in-the-loop feedback — all from a lightweight Go binary with zero external infrastructure.

---

## What is AsyncTeam?

AsyncTeam turns a folder + a prompt into a live, observable AI worker. You define agents through a web UI or REST API, pick which AI launcher each agent uses, and start them on demand. The agent runs as a local OS subprocess in its designated folder, and you watch its output stream in real time.

When the AI needs guidance, you jump in — approve its direction, reject it, or drop a contextual comment. Every message is formatted using your launcher's own interaction template and piped straight into the process's stdin. Every byte of output and every interaction is persisted in SQLite forever, so you can review full session histories long after the process exits.

No containers. No message queues. No cloud dependencies. Just a single binary, a SQLite file, and your AI tools.

---

## Features

|  | Feature |
|--|---------|
| 🎯 | **Agent CRUD** — Create, read, update, and delete agent configurations (name, folder, prompt, launcher) |
| 🚀 | **Multi-Launcher** — Plug in Kimi, Claude Code, Gemini, Codex, or any CLI tool via `config.yaml` |
| 📡 | **Real-Time Streaming** — Watch AI stdout live in the browser via Server-Sent Events |
| 🎮 | **Human-in-the-Loop** — Send approve / reject / comment signals to running agents through stdin |
| 🛡️ | **Orphan Recovery** — Automatically detects and cleans up crashed AI processes on server restart |
| 📦 | **Indefinite History** — All sessions, output chunks, and interactions retained in SQLite with WAL mode |
| ⚡ | **Sub-Second Latency** — Output appears in the browser within 1 second of being produced |
| 🖥️ | **Built-In Web UI** — Single-page app served from the binary itself — no separate frontend build |

---

## Quick Start

### Prerequisites

- Go 1.23+
- Linux or macOS
- `gcc` (for the SQLite CGO driver)
- At least one AI launcher binary in your `$PATH` (e.g., `kimi`)

### Run It

```bash
# Clone
git clone https://github.com/asyncteam/asyncteam.git
cd asyncteam

# Build
go build -o asyncteam ./cmd/asyncteam

# Run (ships with a default config.yaml for Kimi)
./asyncteam -addr localhost:8080
```

The server will:
1. Validate `config.yaml`
2. Create `asyncteam.db` and run migrations
3. Clean up any orphaned AI processes from a previous crash
4. Start the HTTP server

### Your First Agent

```bash
# 1. Create an agent
curl -X POST http://localhost:8080/api/agents \
  -H "Content-Type: application/json" \
  -d '{"name":"CodeReviewer","folder":"/home/user/project","prompt":"Review this codebase for bugs","launcher":"kimi"}'

# 2. Start it
curl -X POST http://localhost:8080/api/agents/CodeReviewer/start
# → {"session_id":1,"status":"running","started_at":"..."}

# 3. Stream output (in another terminal)
curl -N http://localhost:8080/api/sessions/1/stream

# 4. Send a comment
curl -X POST http://localhost:8080/api/sessions/1/interactions \
  -H "Content-Type: application/json" \
  -d '{"type":"comment","content":"Focus on memory leaks"}'

# 5. Stop the agent
curl -X POST http://localhost:8080/api/agents/CodeReviewer/stop
```

Or open `http://localhost:8080` in your browser and use the built-in UI.

---

## Web UI

AsyncTeam includes a built-in single-page application that provides a visual dashboard for your agents. Once the server is running, navigate to `http://localhost:8080` to:

- **Monitor Agents**: See the real-time status (idle, running, crashed) of all your configured agents.
- **Start/Stop Sessions**: Launch new AI sessions or terminate active ones with a single click.
- **Live Streaming**: Watch the AI output stream into your browser as it happens via Server-Sent Events.
- **Human-in-the-Loop**: Use the interactive console to send approvals, rejections, or detailed comments to the running agent.
- **Session History**: Review historical output and interaction logs for past sessions.

---

## Architecture

```
┌─────────────┐     ┌──────────────┐     ┌─────────────┐
│   Browser   │◄────┤   SSE Hub    │◄────┤   Process   │
│  (Web UI)   │     │  (in-memory) │     │  (os/exec)  │
└──────┬──────┘     └──────────────┘     └──────┬──────┘
       │                                          │
       │ REST API                                 │ stdout/stdin
       ▼                                          ▼
┌──────────────┐                          ┌─────────────┐
│   HTTP Router│                          │ AI Launcher │
│ (gorilla/mux)│                          │  (kimi,...) │
└──────┬───────┘                          └─────────────┘
       │
       ▼
┌─────────────────────────────────────────────────────────┐
│  Service Layer                                          │
│  ├─ Agent Service   (CRUD + launcher validation)        │
│  ├─ Session Service (start / stop / orphan cleanup)     │
│  └─ Config Service  (expose launcher metadata)          │
└─────────────────────────────────────────────────────────┘
       │
       ▼
┌─────────────────────────────────────────────────────────┐
│  Data Layer (SQLite, WAL mode)                          │
│  ├─ agent            (configurations)                   │
│  ├─ run_session      (execution lifecycles)             │
│  ├─ output_chunk     (stdout fragments)                 │
│  └─ interaction      (approve / reject / comment)       │
└─────────────────────────────────────────────────────────┘
```

---

## Project Structure

```
asyncteam/
├── cmd/asyncteam/           # Entry point: config validation + server bootstrap
├── internal/
│   ├── agent/               # Agent model, store (SQLite CRUD), service
│   ├── config/              # GlobalConfig, YAML loader, launcher service
│   ├── db/                  # Schema migrations + SQLite PRAGMAs
│   ├── server/              # HTTP router, handlers, middleware, embedded UI
│   ├── session/             # RunSession, OutputChunk, Interaction + process manager
│   └── stream/              # SSE hub and broadcaster
├── tests/
│   ├── integration/         # Agent CRUD, interaction lifecycle, end-to-end
│   └── unit/                # Config, process manager, SSE hub
├── config.yaml              # Launcher definitions (shipped with defaults)
├── Makefile                 # build, test, run
└── go.mod
```

---

## API Overview

| Method | Path | Description |
|--------|------|-------------|
| `GET` | `/api/health` | Health check |
| `GET` | `/api/launchers` | List available AI launchers |
| `GET` | `/api/agents` | List all agents |
| `POST` | `/api/agents` | Create an agent |
| `GET` | `/api/agents/{name}` | Get an agent |
| `PUT` | `/api/agents/{name}` | Update an agent |
| `DELETE` | `/api/agents/{name}` | Delete an agent (if not running) |
| `POST` | `/api/agents/{name}/start` | Start a run session |
| `POST` | `/api/agents/{name}/stop` | Stop the active session |
| `GET` | `/api/sessions/{id}` | Get session details |
| `GET` | `/api/sessions/{id}/chunks` | Get output chunks (history) |
| `GET` | `/api/sessions/{id}/stream` | **SSE** real-time output stream |
| `POST` | `/api/sessions/{id}/interactions` | Send approve / reject / comment |
| `GET` | `/api/sessions/{id}/interactions` | List interactions for a session |

Full API contract: [`specs/001-async-agent-coordination/contracts/api.md`](specs/001-async-agent-coordination/contracts/api.md)

---

## Configuration

AsyncTeam is driven by a top-level `config.yaml` that defines which AI tools you can use. Each launcher specifies its binary, invocation arguments, and how interactions should be formatted when piped to stdin.

```yaml
launchers:
  kimi:
    binary: kimi
    args: ["--prompt", "{{.Prompt}}"]
    interaction_template: "{{.Type}}: {{.Content}}\n"

  claude:
    binary: claude-code
    args: []
    interaction_template: '{"action":"{{.Type}}","message":"{{.Content}}"}\n'
```

| Field | Description |
|-------|-------------|
| `binary` | Command name (resolved via `$PATH`) or absolute path |
| `args` | CLI arguments with Go template substitution (`{{.Prompt}}`, `{{.Folder}}`) |
| `interaction_template` | Go template for formatting messages sent to the process stdin |

The system validates this file strictly on startup and refuses to run if it is missing or invalid.

---

## Development

```bash
# Build
make build

# Run tests
make test              # all tests with race detector
go test ./...          # standard run
go test -v ./tests/integration/...   # integration only

# Run locally
make run
# or
./asyncteam -db ./asyncteam.db -addr :8080 -config ./config.yaml
```

### CLI Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-db` | `./asyncteam.db` | SQLite database file path |
| `-addr` | `:8080` | HTTP server bind address |
| `-config` | `./config.yaml` | Global launcher config file path |

---

## Tech Stack

| Layer | Technology | Rationale |
|-------|-----------|-----------|
| **Language** | Go 1.23+ | Static binaries, excellent concurrency, great stdlib |
| **HTTP Router** | gorilla/mux | Clean path variables, middleware support |
| **Database** | SQLite (mattn/go-sqlite3) | Zero-config, file-based, WAL mode for concurrent readers/writers |
| **Streaming** | Server-Sent Events (SSE) | Native browser support, simpler than WebSockets for one-way streams |
| **Process Mgmt** | os/exec | Standard library, full control over stdin/stdout/stderr |
| **Config** | YAML (gopkg.in/yaml.v3) | Human-readable, comment-friendly, git-friendly |
| **Testing** | testify + go test | Table-driven tests, rich assertions, race detection |
| **Logging** | log/slog | Structured JSON logs out of the box |

---

## Troubleshooting

### SQLite / CGO Errors
AsyncTeam uses `go-sqlite3`, which requires CGO.
- **Error**: `Binary was compiled without CGO support` or `gcc: not found`.
- **Solution**: Ensure `gcc` is installed and build with `CGO_ENABLED=1` (this is the default on most systems with `gcc`).

### "Binary not found" for Launchers
If you receive an error when starting an agent saying the launcher binary cannot be found:
- **Solution**: Ensure the `binary` path defined in your `config.yaml` is either an absolute path or is available in your system's `$PATH`.

### Port Already in Use
If the server fails to start with `address already in use`:
- **Solution**: Use the `-addr` flag to bind to a different port:
  ```bash
  ./asyncteam -addr :8081
  ```

---

## Roadmap & Out of Scope

**This version covers:**
- Single-node local deployment
- One active run session per agent
- Basic embedded web UI
- Human-in-the-loop interactions via stdin
- Indefinite SQLite retention

**Not in scope (v1):**
- Multi-user authentication / authorization
- Distributed / clustered deployment
- Container orchestration (Docker / Kubernetes)
- Plugin architecture for custom launchers (extensible via config instead)
- WebSocket bidirectional streaming

---

## Specification

Detailed design documents live in [`specs/001-async-agent-coordination/`](specs/001-async-agent-coordination/):

- [`spec.md`](specs/001-async-agent-coordination/spec.md) — Feature specification
- [`plan.md`](specs/001-async-agent-coordination/plan.md) — Implementation plan
- [`data-model.md`](specs/001-async-agent-coordination/data-model.md) — Entities and relationships
- [`contracts/api.md`](specs/001-async-agent-coordination/contracts/api.md) — Full API contract
- [`research.md`](specs/001-async-agent-coordination/research.md) — Technical decisions
- [`quickstart.md`](specs/001-async-agent-coordination/quickstart.md) — Extended quickstart

---

## License

MIT
