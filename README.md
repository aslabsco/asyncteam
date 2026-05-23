# AsyncTeam

```
    ___           _      _____                 _
   / _ \__ _ _ __| |_   /__   \___  __ _ _   _| |
  / /_)/ _` | '__| __|    / /\/ _ \/ _` | | | | |
 / ___/ (_| | |  | |_    / / |  __/ (_| | |_| | |
 \/    \__,_|_|   \__|   \/   \___|\__, |\__,_|_|
                                      |_|
```

[![Go Version](https://img.shields.io/badge/go-1.26+-00ADD8?logo=go)](https://go.dev)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Release](https://img.shields.io/github/v/release/asyncteam/asyncteam?logo=github)](https://github.com/asyncteam/asyncteam/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/asyncteam/asyncteam)](https://goreportcard.com/report/github.com/asyncteam/asyncteam)
[![GitHub Stars](https://img.shields.io/github/stars/asyncteam/asyncteam?style=social)](https://github.com/asyncteam/asyncteam)

> **A single-node coordination server for asynchronous AI agents.**
>
> Configure agents, launch them with your favorite AI coding tool (Kimi, Claude, Gemini, Codex), stream their output in real time via Server-Sent Events, and steer them with human-in-the-loop feedback — all from a lightweight Go binary with zero external infrastructure.

---

<!-- TOC -->
- [What is AsyncTeam?](#what-is-asyncteam)
- [Features](#features)
- [Installation](#installation)
- [Quick Start](#quick-start)
- [Web UI](#web-ui)
- [Configuration](#configuration)
- [API Overview](#api-overview)
- [Architecture](#architecture)
- [Project Structure](#project-structure)
- [Development](#development)
- [Tech Stack](#tech-stack)
- [Troubleshooting](#troubleshooting)
- [Roadmap](#roadmap)
- [Specification](#specification)
- [Contributing](#contributing)
- [Security](#security)
- [Acknowledgments](#acknowledgments)
- [License](#license)
<!-- /TOC -->

---

## What is AsyncTeam?

AsyncTeam turns a folder + a prompt into a live, observable AI worker. You define agents through a web UI or REST API, pick which AI launcher each agent uses, and start them on demand. The agent runs as a local OS subprocess in its designated folder, and you watch its output stream in real time.

When the AI needs guidance, you jump in — approve its direction, reject it, or drop a contextual comment. Every message is formatted using your launcher's own interaction template and piped straight into the process's stdin. Every byte of output and every interaction is persisted in SQLite forever, so you can review full session histories long after the process exits.

**No containers. No message queues. No cloud dependencies.** Just a single binary, a SQLite file, and your AI tools.

---

## Features

| | Feature |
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

## Installation

### Prerequisites

- **Go 1.26+**
- Linux or macOS
- `gcc` (for the SQLite CGO driver)
- At least one AI launcher binary in your `$PATH` (e.g., `kimi`)

### Option 1: `go install` (Quickest)

```bash
go install github.com/asyncteam/asyncteam/cmd/asyncteam@latest
```

The `asyncteam` binary will be placed in your `$GOPATH/bin` (or `$HOME/go/bin`).

### Option 2: Build from Source

```bash
# Clone
git clone https://github.com/asyncteam/asyncteam.git
cd asyncteam

# Build
make build
# or manually:
go build -o asyncteam ./cmd/asyncteam
```

---

## Quick Start

### 1. Start the Server

```bash
# If installed via go install
asyncteam -addr localhost:8080

# If built from source
./asyncteam -addr localhost:8080
```

The server will:
1. Validate `config.yaml`
2. Create `asyncteam.db` and run migrations
3. Clean up any orphaned AI processes from a previous crash
4. Start the HTTP server on `:8080`

### 2. Create Your First Agent

**Via the Web UI:**
Open [http://localhost:8080](http://localhost:8080) and click **"New Agent"**.

**Via the API:**

```bash
curl -X POST http://localhost:8080/api/agents \
  -H "Content-Type: application/json" \
  -d '{
    "name": "CodeReviewer",
    "folder": "/home/user/project",
    "prompt": "Review this codebase for bugs",
    "launcher": "kimi"
  }'
```

### 3. Start a Session

```bash
curl -X POST http://localhost:8080/api/agents/CodeReviewer/start
# → {"session_id":1,"status":"running","started_at":"..."}
```

### 4. Stream Output

```bash
# In a new terminal
curl -N http://localhost:8080/api/sessions/1/stream
```

### 5. Send Feedback

```bash
curl -X POST http://localhost:8080/api/sessions/1/interactions \
  -H "Content-Type: application/json" \
  -d '{"type":"comment","content":"Focus on memory leaks"}'
```

### 6. Stop the Agent

```bash
curl -X POST http://localhost:8080/api/agents/CodeReviewer/stop
```

---

## Web UI

AsyncTeam includes a built-in single-page application that provides a visual dashboard for your agents. Once the server is running, navigate to [http://localhost:8080](http://localhost:8080) to:

- **Monitor Agents** — See the real-time status (idle, running, crashed) of all your configured agents.
- **Start/Stop Sessions** — Launch new AI sessions or terminate active ones with a single click.
- **Live Streaming** — Watch the AI output stream into your browser as it happens via Server-Sent Events.
- **Human-in-the-Loop** — Use the interactive console to send approvals, rejections, or detailed comments to the running agent.
- **Session History** — Review historical output and interaction logs for past sessions.

> **Tip:** The web UI is served directly from the Go binary via `//go:embed` — no Node.js, no build step, no extra dependencies.

---

## Configuration

AsyncTeam is driven by a top-level `config.yaml` that defines which AI tools you can use. Each launcher specifies its binary, invocation arguments, and how interactions should be formatted when piped to stdin.

```yaml
launchers:
  kimi:
    binary: kimi
    args: ["--print", "--prompt", "{{.Prompt}}"]
    interaction_template: "{{.Type}}: {{.Content}}\n"

  claude:
    binary: claude-code
    args: []
    interaction_template: '{"action":"{{.Type}}","message":"{{.Content}}"}\n'

  gemini:
    binary: gemini
    args: ["--prompt", "{{.Prompt}}"]
    interaction_template: "{{.Type}}: {{.Content}}\n"

  codex:
    binary: codex
    args: []
    interaction_template: '{"type":"{{.Type}}","content":"{{.Content}}"}\n'
```

| Field | Description |
|-------|-------------|
| `binary` | Command name (resolved via `$PATH`) or absolute path |
| `args` | CLI arguments with Go template substitution (`{{.Prompt}}`, `{{.Folder}}`) |
| `interaction_template` | Go template for formatting messages sent to the process stdin |

The system validates this file strictly on startup and refuses to run if it is missing or invalid.

### CLI Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-db` | `./asyncteam.db` | SQLite database file path |
| `-addr` | `:8080` | HTTP server bind address |
| `-config` | `./config.yaml` | Global launcher config file path |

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
├── go.mod
└── LICENSE
```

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

---

## Tech Stack

| Layer | Technology | Rationale |
|-------|-----------|-----------|
| **Language** | Go 1.26+ | Static binaries, excellent concurrency, great stdlib |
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

## Roadmap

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

## Contributing

Contributions are welcome! Please feel free to submit an issue or open a pull request.

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Ensure tests pass: `go test ./...`
5. Commit your changes (`git commit -m 'feat: add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

For major changes, please open an issue first to discuss what you would like to change.

---

## Security

If you discover a security vulnerability, please report it responsibly.

- **Do not** open a public issue.
- Instead, open a [GitHub Security Advisory](https://github.com/asyncteam/asyncteam/security/advisories/new) or contact the maintainers directly.

We will respond as quickly as possible and coordinate a fix and disclosure.

---

## Acknowledgments

- Built with the [Specify](https://specify.dev) / Spec Kit framework for structured, spec-driven development.
- Inspired by the need for lightweight, local-first AI agent orchestration.
- Thanks to the authors of [gorilla/mux](https://github.com/gorilla/mux), [mattn/go-sqlite3](https://github.com/mattn/go-sqlite3), and [stretchr/testify](https://github.com/stretchr/testify).

---

## License

Distributed under the MIT License. See [`LICENSE`](LICENSE) for more information.
