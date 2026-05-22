# Research: Async AI Agent Coordination

**Date**: 2026-05-22
**Feature**: Async AI Agent Coordination

---

## R1: Go Process Management for AI Subprocesses

**Question**: How should we spawn, monitor, and terminate external AI processes in Go?

**Decision**: Use `os/exec.Cmd` with explicit `Stdout` pipe capture, `Stdin` pipe for interaction injection, and `Process.Signal` for termination. Store the PID in the RunSession record for orphan detection on startup.

**Rationale**:
- `os/exec` is the Go standard for subprocess management; no external dependencies needed.
- Capturing `Stdout` via `io.Pipe()` or `cmd.StdoutPipe()` gives us a reader we can pump line-by-line into the SSE hub.
- `cmd.StdinPipe()` lets us write formatted interaction messages directly into the AI process's stdin.
- `cmd.Process.Signal(syscall.SIGTERM)` provides graceful termination; fallback to `SIGKILL` after a timeout.

**Alternatives considered**:
- `github.com/creack/pty` (PTY allocation): Rejected. Adds complexity and platform-specific behavior; not needed if the AI process reads stdin directly.
- Docker container spawning: Rejected. User specified lightweight single-node; Docker is overkill for v1.

---

## R2: Real-Time Output Streaming Transport

**Question**: What mechanism should deliver AI process output to the operator's browser in real time?

**Decision**: Server-Sent Events (SSE) over HTTP.

**Rationale**:
- SSE is unidirectional (server → client), which perfectly matches our streaming model (AI stdout → operator).
- Simpler than WebSocket: no upgrade handshake, auto-reconnect built into the EventSource API, works over standard HTTP.
- Go's `net/http` supports SSE natively via `Flush`-able `ResponseWriter`.
- Each active run session gets a dedicated SSE endpoint; the client subscribes once and receives chunks as they are emitted.

**Alternatives considered**:
- WebSocket (`github.com/gorilla/websocket`): Rejected. Overkill for one-way streaming; adds connection state complexity and a larger JS API surface.
- Long polling: Rejected. Higher latency and more HTTP overhead than SSE.

---

## R3: SQLite Schema for High-Volume Append-Only Data

**Question**: How should we store indefinitely retained output chunks and interactions in SQLite without performance degradation?

**Decision**: Use SQLite with WAL mode, integer primary keys, and indexed foreign keys. No additional caching layer.

**Rationale**:
- WAL mode allows readers to not block writers; critical since SSE subscribers read while the process writer appends chunks.
- Output chunks are small text rows (`TEXT` content, `INTEGER` sequence, `INTEGER` run_session_id FK). Even millions of rows are manageable for a local SQLite file.
- Index on `(run_session_id, sequence)` guarantees ordered retrieval for historical replay.
- SQLite `AUTOINCREMENT` is unnecessary; ordinary `INTEGER PRIMARY KEY` rowid is sufficient and faster.

**Alternatives considered**:
- Append-only log files per session: Rejected. Complicates querying and retention; SQLite gives us structured queries and ACID for free.
- Embedded key-value store (BoltDB/bbolt): Rejected. No built-in indexing for time-ordered range scans.

---

## R4: Orphaned Process Detection on Startup

**Question**: How do we detect and clean up AI processes left running after a coordinator crash?

**Decision**: On startup, query SQLite for run sessions with `status = 'running'`. For each, check if the stored PID still exists and belongs to the expected process name. If found, send SIGKILL and update status to `failed`. If not found, update status to `failed` (process exited while coordinator was down).

**Rationale**:
- Storing PID at session start gives us a concrete handle for detection.
- `os.FindProcess(pid)` + `proc.Signal(syscall.Signal(0))` (or `/proc/<pid>/exe` symlink check on Linux) verifies process existence without killing it.
- This satisfies FR-019 and handles the edge case of unexpected coordinator restarts.

**Alternatives considered**:
- PID files on disk: Rejected. SQLite already stores state; duplicating it to files adds inconsistency risk.
- Process groups / session IDs: Rejected. More complex; PID check is sufficient for a single-node tool.

---

## R5: Multi-Launcher Configuration Schema

**Question**: How should we define multiple AI launchers (Kimi, Claude, Gemini, Codex) in a global config file?

**Decision**: YAML config with a `launchers` map. Each launcher entry specifies `binary` (absolute or $PATH-relative), `args` (template for command-line invocation), and `interaction_template` (Go template string for stdin messages).

**Rationale**:
- YAML is human-readable and git-friendly — ideal for developer-editable config.
- A map structure (`launchers.<name>`) allows O(1) lookup by launcher ID and easy iteration for UI dropdowns.
- Per-launcher `args` template lets us define how the prompt and folder are passed (e.g., `{{.Binary}} --prompt "{{.Prompt}}" --cwd {{.Folder}}`).
- Per-launcher `interaction_template` lets each AI tool define its own stdin protocol (e.g., Kimi might use plain text, Claude might expect JSON).
- Strict validation on startup ensures no runtime surprises.

**Example config**:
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

**Alternatives considered**:
- JSON config: Rejected. YAML supports comments and multiline strings better for templates.
- Hardcoded launcher structs in Go: Rejected. Requires recompilation to add new launchers; violates "developers can choose" requirement.
- Plugin architecture with dynamic loading: Rejected. Overkill for v1; config-driven approach achieves extensibility without CGO or reflection complexity.

---

## R6: Launcher Validation Strategy

**Question**: When should the system validate that an agent's selected launcher exists?

**Decision**: Validate at three layers: (1) config file parse time (all launchers must have non-empty binary and template), (2) agent creation/update time (launcher ID must exist in config), (3) agent start time (binary must be executable in $PATH).

**Rationale**:
- Layer 1 catches malformed config at startup (FR-020).
- Layer 2 catches user input errors immediately (FR-001, FR-003).
- Layer 3 catches environment issues (missing installations) with a clear error message.
- This defense-in-depth approach prevents cascading failures.

**Alternatives considered**:
- Validate only at start time: Rejected. Defers failure too late; poor UX.
- Validate only at config parse + agent creation: Rejected. Might miss $PATH changes between creation and start.
