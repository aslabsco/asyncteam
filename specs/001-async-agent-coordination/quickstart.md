# Quickstart: Async AI Agent Coordination

**Date**: 2026-05-22

---

## Prerequisites

- Go 1.23 or later
- Linux or macOS
- The AI launcher binaries you want to use (at minimum `kimi` in your `$PATH`)
- `gcc` (required for the SQLite CGO driver)

## Setup

```bash
# 1. Clone / navigate to the repository
cd asyncteam

# 2. The repo ships with a default config.yaml for Kimi.
#    Edit it to add other launchers (Claude, Gemini, Codex) if desired:
vim config.yaml

# 3. Install dependencies
go mod tidy

# 4. Build the binary
go build -o asyncteam ./cmd/asyncteam

# 5. Run the server
./asyncteam -db ./asyncteam.db -addr localhost:8080
```

The server will:
- Read and strictly validate `config.yaml`
- Create `asyncteam.db` (SQLite) if it does not exist
- Run pending schema migrations
- Scan for orphaned AI processes and clean them up (FR-019)
- Start the HTTP server on the configured address

## Configuring AI Launchers

The `config.yaml` file defines which AI tools the system can use. Example:

```yaml
launchers:
  kimi:
    binary: kimi
    args: ["--prompt", "{{.Prompt}}", "--folder", "{{.Folder}}"]
    interaction_template: "{{.Type}}: {{.Content}}\n"
  claude:
    binary: claude-code
    args: ["--dir", "{{.Folder}}"]
    interaction_template: '{"action":"{{.Type}}","message":"{{.Content}}"}\n'
```

- `binary`: Command name (resolved via `$PATH`) or absolute path
- `args`: Command-line arguments with Go template substitution (`{{.Prompt}}`, `{{.Folder}}`)
- `interaction_template`: Go template for formatting approve/reject/comment messages sent to stdin

## Usage

### 1. Open the Web UI

Navigate to `http://localhost:8080` in your browser.

### 2. List Available Launchers

```bash
curl http://localhost:8080/api/launchers
```

### 3. Create an Agent

Via the web UI or API:

```bash
curl -X POST http://localhost:8080/api/agents \
  -H "Content-Type: application/json" \
  -d '{"name":"CodeReviewer","folder":"/home/user/project","prompt":"Review this codebase for bugs and style issues","launcher":"kimi"}'
```

> `launcher` is optional and defaults to `"kimi"`.

### 4. Start the Agent

```bash
curl -X POST http://localhost:8080/api/agents/CodeReviewer/start
```

### 5. Stream Output

In the web UI, click "Connect" on the agent card. Output streams via Server-Sent Events automatically.

Or via `curl`:

```bash
curl -N http://localhost:8080/api/sessions/{sessionId}/stream
```

### 6. Send an Interaction

```bash
# Approve
curl -X POST http://localhost:8080/api/sessions/{sessionId}/interactions \
  -H "Content-Type: application/json" \
  -d '{"type":"approve"}'

# Comment
curl -X POST http://localhost:8080/api/sessions/{sessionId}/interactions \
  -H "Content-Type: application/json" \
  -d '{"type":"comment","content":"Focus on memory leaks"}'
```

### 7. Stop the Agent

```bash
curl -X POST http://localhost:8080/api/agents/CodeReviewer/stop
```

---

## Running Tests

```bash
# All tests
go test ./...

# With race detector
go test -race ./...

# Integration tests only
go test ./tests/integration/...
```

## Configuration

| Flag | Default | Description |
|------|---------|-------------|
| `-db` | `./asyncteam.db` | SQLite database file path |
| `-addr` | `:8080` | HTTP server bind address |
| `-config` | `./config.yaml` | Global launcher config file path |
