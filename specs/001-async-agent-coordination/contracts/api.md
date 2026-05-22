# API Contract: Async AI Agent Coordination

**Date**: 2026-05-22
**Base URL**: `http://{host}:{port}/api`
**Content-Type**: `application/json` (except SSE endpoints)

---

## Launchers

### `GET /launchers`
List all AI launchers defined in the global config file.

**Response** `200 OK`
```json
{
  "launchers": [
    {
      "id": "kimi",
      "name": "Kimi",
      "default": true
    },
    {
      "id": "claude",
      "name": "Claude Code",
      "default": false
    }
  ]
}
```

> **Note**: This endpoint does not expose binary paths or internal templates for security. It only returns launcher IDs and display names.

---

## Agents

### `GET /agents`
List all configured agents.

**Response** `200 OK`
```json
{
  "agents": [
    {
      "id": 1,
      "name": "CodeReviewer",
      "folder": "/home/user/project",
      "prompt": "Review this codebase for bugs",
      "launcher": "kimi",
      "created_at": "2026-05-22T10:00:00Z",
      "updated_at": "2026-05-22T10:00:00Z"
    }
  ]
}
```

---

### `POST /agents`
Create a new agent.

**Request Body**
```json
{
  "name": "CodeReviewer",
  "folder": "/home/user/project",
  "prompt": "Review this codebase for bugs",
  "launcher": "kimi"
}
```

> `launcher` is optional and defaults to `"kimi"`.

**Response** `201 Created`
```json
{
  "id": 1,
  "name": "CodeReviewer",
  "folder": "/home/user/project",
  "prompt": "Review this codebase for bugs",
  "launcher": "kimi",
  "created_at": "2026-05-22T10:00:00Z",
  "updated_at": "2026-05-22T10:00:00Z"
}
```

**Errors**
- `400 Bad Request` — missing field, invalid name, or undefined launcher
- `409 Conflict` — agent name already exists

---

### `GET /agents/{name}`
Retrieve a single agent by name.

**Response** `200 OK`
```json
{
  "id": 1,
  "name": "CodeReviewer",
  "folder": "/home/user/project",
  "prompt": "Review this codebase for bugs",
  "launcher": "kimi",
  "created_at": "2026-05-22T10:00:00Z",
  "updated_at": "2026-05-22T10:00:00Z"
}
```

**Errors**
- `404 Not Found` — agent does not exist

---

### `PUT /agents/{name}`
Update an agent's configuration.

**Request Body** (all fields optional)
```json
{
  "folder": "/home/user/new-project",
  "prompt": "Review for security issues",
  "launcher": "claude"
}
```

**Response** `200 OK`
```json
{
  "id": 1,
  "name": "CodeReviewer",
  "folder": "/home/user/new-project",
  "prompt": "Review for security issues",
  "launcher": "claude",
  "created_at": "2026-05-22T10:00:00Z",
  "updated_at": "2026-05-22T10:05:00Z"
}
```

**Errors**
- `400 Bad Request` — invalid field value or undefined launcher
- `404 Not Found` — agent does not exist
- `409 Conflict` — cannot update while agent is running (optional guard)

---

### `DELETE /agents/{name}`
Delete an agent.

**Response** `204 No Content`

**Errors**
- `404 Not Found` — agent does not exist
- `409 Conflict` — agent has an active run session

---

### `POST /agents/{name}/start`
Start a new run session for the agent.

**Response** `201 Created`
```json
{
  "session_id": 42,
  "status": "running",
  "started_at": "2026-05-22T10:10:00Z"
}
```

**Errors**
- `404 Not Found` — agent does not exist
- `409 Conflict` — agent already has an active run session
- `400 Bad Request` — folder does not exist or is inaccessible
- `400 Bad Request` — launcher binary is not found in $PATH
- `500 Internal Server Error` — launcher failed to start

---

### `POST /agents/{name}/stop`
Stop the active run session for the agent.

**Response** `200 OK`
```json
{
  "session_id": 42,
  "status": "terminated",
  "ended_at": "2026-05-22T10:15:00Z"
}
```

**Errors**
- `404 Not Found` — agent does not exist
- `409 Conflict` — no active run session to stop

---

## Sessions

### `GET /sessions/{id}`
Get run session details.

**Response** `200 OK`
```json
{
  "id": 42,
  "agent_id": 1,
  "agent_name": "CodeReviewer",
  "status": "running",
  "pid": 12345,
  "started_at": "2026-05-22T10:10:00Z",
  "ended_at": null,
  "final_status": null
}
```

**Errors**
- `404 Not Found` — session does not exist

---

### `GET /sessions/{id}/chunks`
Get all output chunks for a session (for historical replay).

**Response** `200 OK`
```json
{
  "chunks": [
    {
      "sequence": 0,
      "content": "Analyzing codebase...",
      "created_at": "2026-05-22T10:10:01Z"
    },
    {
      "sequence": 1,
      "content": "Found 3 potential issues.",
      "created_at": "2026-05-22T10:10:05Z"
    }
  ]
}
```

**Query Parameters**
- `?after={sequence}` — return chunks with sequence > {sequence} (for pagination/resume)

---

### `GET /sessions/{id}/stream`
Real-time output stream via **Server-Sent Events**.

**Headers**
```
Content-Type: text/event-stream
Cache-Control: no-cache
Connection: keep-alive
```

**Event Format**
```
event: chunk
data: {"sequence":2,"content":"Issue #1: null pointer...","created_at":"2026-05-22T10:10:06Z"}

```

**Lifecycle Events**
```
event: status
data: {"status":"running"}

event: status
data: {"status":"completed"}
```

**Error Events**
```
event: error
data: {"message":"Session not found"}
```

---

## Interactions

### `POST /sessions/{id}/interactions`
Send an interaction to a running session.

**Request Body**
```json
{
  "type": "comment",
  "content": "Focus on memory leaks"
}
```

**Response** `201 Created`
```json
{
  "id": 7,
  "run_session_id": 42,
  "type": "comment",
  "content": "Focus on memory leaks",
  "created_at": "2026-05-22T10:12:00Z"
}
```

**Errors**
- `400 Bad Request` — invalid type or missing content for comment
- `404 Not Found` — session does not exist
- `409 Conflict` — session is not running

---

### `GET /sessions/{id}/interactions`
List interactions for a session.

**Response** `200 OK`
```json
{
  "interactions": [
    {
      "id": 7,
      "type": "comment",
      "content": "Focus on memory leaks",
      "created_at": "2026-05-22T10:12:00Z"
    }
  ]
}
```

---

## Error Response Schema

All errors follow this envelope:

```json
{
  "error": "human_readable_code",
  "message": "Detailed description of what went wrong"
}
```

**Common HTTP Status Codes**

| Status | Meaning |
|--------|---------|
| 400 | Invalid request body, parameters, or undefined launcher |
| 404 | Resource not found |
| 409 | Conflict with current state (e.g., already running) |
| 500 | Unexpected server error |
| 502 | AI launcher process failed to start or binary not found |
