# Data Model: Async AI Agent Coordination

**Date**: 2026-05-22
**Source**: [spec.md](spec.md) entities + [research.md](research.md) decisions

---

## Entity Overview

```
┌─────────────┐       ┌─────────────────┐       ┌─────────────┐
│    Agent    │ 1───* │   RunSession    │ 1───* │ OutputChunk │
├─────────────┤       ├─────────────────┤       ├─────────────┤
│ id (PK)     │       │ id (PK)         │       │ id (PK)     │
│ name (UQ)   │       │ agent_id (FK)   │       │ session_id  │
│ folder      │       │ status          │       │ sequence    │
│ prompt      │       │ pid             │       │ content     │
│ launcher    │       │ started_at      │       │ created_at  │
│ created_at  │       │ ended_at        │       └─────────────┘
│ updated_at  │       │ final_status    │
└─────────────┘       └─────────────────┘
                                │
                                │ 1───*
                                ▼
                        ┌─────────────┐
                        │ Interaction │
                        ├─────────────┤
                        │ id (PK)     │
                        │ session_id  │
                        │ type        │
                        │ content     │
                        │ created_at  │
                        └─────────────┘
```

---

## Agent

Represents a configurable AI worker.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| `id` | INTEGER | PK, auto-increment | Internal surrogate key |
| `name` | TEXT | NOT NULL, UNIQUE | Human-readable identifier (e.g., "CodeReviewer") |
| `folder` | TEXT | NOT NULL | Absolute path to working directory |
| `prompt` | TEXT | NOT NULL | AI instruction given to the launcher |
| `launcher` | TEXT | NOT NULL, default 'kimi' | Launcher ID referencing the global config (e.g., 'kimi', 'claude') |
| `created_at` | DATETIME | NOT NULL, default CURRENT_TIMESTAMP | Record creation time |
| `updated_at` | DATETIME | NOT NULL, default CURRENT_TIMESTAMP | Last modification time |

### Validation Rules

- `name`: 1–100 characters; alphanumeric, hyphens, underscores allowed; unique across all agents.
- `folder`: must be an absolute path; the system validates existence at start time, not at creation time (folder may be created later).
- `prompt`: non-empty; max 10,000 characters.
- `launcher`: must reference a launcher ID defined in the global config file; validated at creation and update time.

### Relationships

- One Agent → Many RunSessions (historical executions)
- Deletion constraint: an Agent cannot be deleted if it has any RunSession with `status = 'running'` (enforced by application logic, not DB cascade).

---

## RunSession

Represents a single execution lifecycle of an Agent.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| `id` | INTEGER | PK, auto-increment | Internal surrogate key |
| `agent_id` | INTEGER | NOT NULL, FK → Agent(id) | Parent agent |
| `status` | TEXT | NOT NULL, check constraint | `running`, `completed`, `failed`, `terminated` |
| `pid` | INTEGER | nullable | OS process ID of the AI subprocess |
| `started_at` | DATETIME | NOT NULL, default CURRENT_TIMESTAMP | Execution start time |
| `ended_at` | DATETIME | nullable | Execution end time (NULL until finished) |
| `final_status` | TEXT | nullable | Mirrors `status` at end; nullable for in-flight sessions |

### State Transitions

```
         start()
           │
           ▼
      ┌─────────┐
      │ running │◄────────────────────┐
      └────┬────┘                     │
           │                          │
    ┌──────┼──────┬─────────┐         │
    ▼      ▼      ▼         ▼         │
completed failed terminated  orphan   │
 (exit 0) (exit !0) (stop)  (crash)   │
                                       │
         restart coordinator ──────────┘ (orphan cleanup → failed)
```

### Validation Rules

- Only one RunSession per `agent_id` may have `status = 'running'` at any time (application-level lock).
- `ended_at` must be ≥ `started_at`.
- `pid` is required when `status = 'running'`; should be NULL otherwise.

### Relationships

- RunSession belongs to one Agent
- RunSession has many OutputChunks (ordered by `sequence`)
- RunSession has many Interactions (ordered by `created_at`)

---

## OutputChunk

A single fragment of text emitted by the AI process's stdout.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| `id` | INTEGER | PK, auto-increment | Internal surrogate key |
| `run_session_id` | INTEGER | NOT NULL, FK → RunSession(id) | Parent session |
| `sequence` | INTEGER | NOT NULL | Monotonic per-session ordering (0, 1, 2, ...) |
| `content` | TEXT | NOT NULL | Chunk of stdout text (may be a full line or partial) |
| `created_at` | DATETIME | NOT NULL, default CURRENT_TIMESTAMP | Insertion time |

### Validation Rules

- `sequence` must be unique per `run_session_id` (composite unique: `(run_session_id, sequence)`).
- `sequence` values must be gap-free under normal operation (guaranteed by the single stdout pump goroutine per session).

### Relationships

- OutputChunk belongs to one RunSession

---

## Interaction

An operator intervention during a RunSession.

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| `id` | INTEGER | PK, auto-increment | Internal surrogate key |
| `run_session_id` | INTEGER | NOT NULL, FK → RunSession(id) | Parent session |
| `type` | TEXT | NOT NULL, check constraint | `approve`, `reject`, `comment` |
| `content` | TEXT | nullable | Required for `comment`; NULL for `approve`/`reject` |
| `created_at` | DATETIME | NOT NULL, default CURRENT_TIMESTAMP | Interaction time |

### Validation Rules

- `content` must be non-empty when `type = 'comment'`.
- `content` must be NULL when `type` is `approve` or `reject`.
- Interactions can only be inserted when the parent RunSession has `status = 'running'` (enforced by application logic).

### Relationships

- Interaction belongs to one RunSession

---

## Indexes

```sql
-- Agent lookups
CREATE UNIQUE INDEX idx_agent_name ON Agent(name);

-- Session queries by agent + status (active session check)
CREATE INDEX idx_session_agent_status ON RunSession(agent_id, status);

-- Ordered chunk retrieval for SSE and history
CREATE UNIQUE INDEX idx_chunk_session_seq ON OutputChunk(run_session_id, sequence);

-- Interaction history per session
CREATE INDEX idx_interaction_session ON Interaction(run_session_id, created_at);

-- Orphan detection (find running sessions on startup)
CREATE INDEX idx_session_status ON RunSession(status);
```

---

## SQLite PRAGMAs (Application-Level)

```sql
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;
PRAGMA synchronous = NORMAL;
```
