# Tasks: Async AI Agent Coordination

**Input**: Design documents from `/specs/001-async-agent-coordination/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure

- [X] T001 Initialize Go module and create directory structure per plan.md
- [X] T002 [P] Add SQLite driver dependency (`github.com/mattn/go-sqlite3`) and verify CGO build
- [X] T003 [P] Add YAML parser dependency (`gopkg.in/yaml.v3`) for config file support
- [X] T004 [P] Create Makefile with `build`, `test`, `run` targets at repository root
- [X] T005 [P] Create default `config.yaml` with Kimi launcher settings in repository root
- [X] T006 Configure `.gitignore` for Go binaries, SQLite files, OS artifacts, and IDE files

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T007 Implement global config loader and validator in `internal/config/loader.go`
- [X] T008 [P] Define config structs (GlobalConfig, LauncherConfig) in `internal/config/model.go`
- [X] T009 Create SQLite schema and migration runner in `internal/db/migrate.go` (include Agent.launcher)
- [X] T010 [P] Implement Agent entity model with launcher field in `internal/agent/model.go`
- [X] T011 [P] Implement Agent SQLite store (CRUD) in `internal/agent/store.go`
- [X] T012 Create HTTP server bootstrap and router in `internal/server/router.go`
- [X] T013 Add centralized error response helper and request logging middleware in `internal/server/middleware.go`

**Checkpoint**: Foundation ready — user story implementation can now begin in parallel

---

## Phase 3: User Story 1 — Configure and Manage Agents (Priority: P1) 🎯 MVP

**Goal**: Developers can create, read, update, delete, and list agent configurations with folder, prompt, and launcher selection.

**Independent Test**: Start the server and use `curl` or the web UI to create an agent with launcher "kimi", list agents, update its launcher to "claude", and delete it.

### Implementation for User Story 1

- [X] T014 [US1] Implement Config service (expose available launchers) in `internal/config/service.go`
- [X] T015 [US1] Implement Agent service layer with launcher validation in `internal/agent/service.go`
- [X] T016 [P] [US1] Implement Launcher REST handler (`GET /api/launchers`) in `internal/server/launcher_handler.go`
- [X] T017 [P] [US1] Implement Agent REST handlers (GET/POST/PUT/DELETE /api/agents) in `internal/server/agent_handler.go`
- [X] T018 [P] [US1] Create embedded static file server setup in `internal/web/static/` with `//go:embed`
- [X] T019 [US1] Build HTML UI for agent CRUD with launcher dropdown in `internal/web/static/index.html`
- [X] T020 [US1] Wire agent and launcher routes into `internal/server/router.go`
- [X] T021 [US1] Add integration test for agent CRUD lifecycle with launcher validation in `tests/integration/agent_test.go`

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 — Start Agent and Stream Output (Priority: P2)

**Goal**: Developers can start a configured agent using its selected launcher, stream its stdout in real time via SSE, and stop it on demand.

**Independent Test**: Create a Kimi agent, start it, connect to the SSE stream, observe output chunks, then stop it. Verify the run session status transitions correctly.

### Implementation for User Story 2

- [X] T022 [P] [US2] Implement RunSession and OutputChunk models in `internal/session/model.go`
- [X] T023 [P] [US2] Implement RunSession and OutputChunk SQLite stores in `internal/session/store.go`
- [X] T024 [US2] Build process manager wrapper in `internal/session/process.go` (start with per-launcher args template, stop, stdout pump, stdin write)
- [X] T025 [US2] Implement Session service (start, stop, orphan cleanup) in `internal/session/service.go`
- [X] T026 [US2] Build SSE stream hub and broadcaster in `internal/stream/hub.go` and `internal/stream/sse.go`
- [X] T027 [US2] Implement Session REST handlers (/api/agents/{name}/start, /api/agents/{name}/stop, /api/sessions/{id}/stream) in `internal/server/session_handler.go`
- [X] T028 [US2] Add streaming UI component (SSE EventSource client) in `internal/web/static/index.html`
- [X] T029 [US2] Implement startup orphan detection and cleanup in `cmd/asyncteam/main.go`

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 — Interact with Running Agents (Priority: P3)

**Goal**: Developers can send approval, rejection, and comment signals to a running agent via stdin, formatted using the launcher's interaction template.

**Independent Test**: Start an agent, connect to its stream, send each interaction type (approve, reject, comment) via the UI or API, and verify they are recorded and written to the process's stdin using the correct launcher template.

### Implementation for User Story 3

- [X] T030 [US3] Implement Interaction model and SQLite store in `internal/session/interaction_store.go`
- [X] T031 [US3] Add interaction formatting (per-launcher template) and stdin delivery to `internal/session/process.go`
- [X] T032 [US3] Implement Interaction REST handler (/api/sessions/{id}/interactions) in `internal/server/interaction_handler.go`
- [X] T033 [US3] Build interaction UI controls (approve, reject, comment input) in `internal/web/static/index.html`
- [X] T034 [US3] Wire interaction routes into `internal/server/router.go`
- [X] T035 [US3] Add integration test for interaction lifecycle in `tests/integration/interaction_test.go`

**Checkpoint**: All user stories should now be independently functional

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [X] T036 [P] Add structured logging with `log/slog` across all internal packages
- [X] T037 [P] Validate quickstart.md instructions by running through the setup steps end-to-end
- [X] T038 Add SQLite WAL mode and foreign key enforcement in `internal/db/migrate.go`
- [X] T039 [P] Add unit tests for config loader/validator in `tests/unit/config_test.go`
- [X] T040 [P] Add unit tests for process manager in `tests/unit/process_test.go`
- [X] T041 [P] Add unit tests for SSE hub in `tests/unit/stream_test.go`
- [X] T042 Perform code review pass: error handling consistency, resource cleanup (defers), and nil checks
- [X] T043 Final integration test: full workflow from agent creation through streaming to interaction in `tests/integration/e2e_test.go`

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion — BLOCKS all user stories
- **User Stories (Phase 3–5)**: All depend on Foundational phase completion
  - User stories can proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Phase 6)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) — no dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) — depends on Agent model/store from US1 but those are in Foundational
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) — depends on Session service/process manager from US2

### Within Each User Story

- Models before services
- Services before handlers/endpoints
- Core implementation before UI integration
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational is done, US1, US2, and US3 models can be started in parallel
- Models within a story marked [P] can run in parallel
- UI work and handler work can proceed in parallel for the same story

---

## Parallel Example: User Story 2

```bash
# Launch all models for User Story 2 together:
Task: "Implement RunSession and OutputChunk models in internal/session/model.go"
Task: "Implement RunSession and OutputChunk SQLite stores in internal/session/store.go"

# Then launch service + handlers together:
Task: "Build process manager wrapper in internal/session/process.go"
Task: "Implement Session service in internal/session/service.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL — blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test agent CRUD independently via UI and API
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1 (agents CRUD + launcher config)
   - Developer B: User Story 2 (sessions + streaming) — can start models in parallel with US1
   - Developer C: User Story 3 (interactions) — waits for US2 process manager
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
