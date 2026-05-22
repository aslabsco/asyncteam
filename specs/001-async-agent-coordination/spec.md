# Feature Specification: Async AI Agent Coordination

**Feature Branch**: `001-async-agent-coordination`

**Created**: 2026-05-22

**Status**: Draft

**Input**: User description: "Build a team coordination tool for asynchronous AI agents. Manage agents via CRUD. Start an agent only after specifying folder and prompt. Stream AI output. Interact to approve, reject, or add comments."

---

## Clarifications

### Session 2026-05-22

- Q: Is the "prompt" an AI instruction or a shell command? → A: The prompt is an AI instruction; the system wraps it in a known launcher command.
- Q: How should approve/reject/comment signals reach the running AI process? → A: Via stdin — the system pipes formatted interaction messages into the AI process's standard input.
- Q: Can the operator forcibly stop a running agent? → A: Yes — the operator can send a stop signal that terminates the AI process.
- Q: Should the system keep a history of past run sessions? → A: Yes — retain all run sessions forever with full output and interaction logs.
- Q: When the coordinator restarts after a crash, how should it handle orphaned AI processes? → A: Terminate orphaned processes on restart and mark their run sessions as failed.
- Q: Which AI coding tool should the launcher primarily target? → A: Kimi.
- Q: Should agent configurations be definable in a git-tracked YAML/JSON config file? → A: No — SQLite DB only; all configuration happens via the web UI or API.
- Q: Should the binary expose CLI subcommands in addition to the web UI? → A: No — the CLI only starts the server; all interaction is via web UI or curl.
- Q: Where should the SQLite database file be stored by default? → A: In the project directory (`./asyncteam.db`).
- Q: Should the stdin message format for interactions be hardcoded for Kimi, or user-configurable? → A: Configurable globally via a config file.
- Q: Should each agent be able to select its own AI launcher, or is launcher selection global? → A: Per-agent — each agent has its own launcher field.

---

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Configure and Manage Agents (Priority: P1)

An operator needs to set up AI agents before they can be launched. The operator creates agent records, assigns each a working folder and a starting prompt, and can later review or update these configurations.

**Why this priority**: Without configured agents, no other feature can function. This is the foundational layer that all subsequent stories depend on.

**Independent Test**: Can be fully tested by creating an agent, retrieving it, updating its folder and prompt, and deleting it. A working configuration store alone delivers value for planning and tracking agent inventory.

**Acceptance Scenarios**:

1. **Given** no agents exist, **When** the operator creates an agent named "CodeReviewer" with folder "/projects/repo" and prompt "Review this codebase for bugs", **Then** the agent is persisted and retrievable with those exact values.
2. **Given** an agent exists, **When** the operator updates its prompt, **Then** the changes are saved and reflected on subsequent retrieval.
3. **Given** an agent exists, **When** the operator deletes it, **Then** the agent is removed and no longer appears in listings.
4. **Given** multiple agents exist, **When** the operator lists all agents, **Then** every agent is displayed with its name, folder, and prompt.

---

### User Story 2 - Start Agent and Stream Output (Priority: P2)

Once an agent is configured, the operator launches it. The system initializes the agent in its designated folder with its prompt, begins execution, and streams the AI's output back to the operator in real time.

**Why this priority**: This is the core value proposition — turning static configuration into live, observable AI work. It directly follows configuration and is the primary reason operators use the tool.

**Independent Test**: Can be fully tested by starting a pre-configured agent and observing a continuous stream of output. The stream itself is independently verifiable even without interaction features.

**Acceptance Scenarios**:

1. **Given** a fully configured agent, **When** the operator starts it, **Then** the system initializes execution in the agent's designated folder using the agent's prompt.
2. **Given** a running agent, **When** the AI process produces output, **Then** the operator sees that output appear in real time without refreshing.
3. **Given** a running agent, **When** the AI process terminates, **Then** the operator is notified that the session has ended and the final status is recorded.
4. **Given** an agent with an invalid or missing folder, **When** the operator attempts to start it, **Then** the start is rejected with a clear explanation.

---

### User Story 3 - Interact with Running Agents (Priority: P3)

While an agent is running, the operator can intervene. The operator reviews streamed output and sends feedback — approving progress, rejecting a direction, or adding contextual comments — to guide the agent's continued work.

**Why this priority**: Human-in-the-loop control elevates the tool from passive monitoring to active coordination. It reduces error propagation and aligns agent behavior with operator intent.

**Independent Test**: Can be fully tested by starting an agent, observing output, and sending each interaction type (approve, reject, comment). The interactions are recorded and acknowledged independently of other stories.

**Acceptance Scenarios**:

1. **Given** an agent is streaming output, **When** the operator sends an approval, **Then** the agent receives the approval signal and the system records the interaction with timestamp.
2. **Given** an agent is streaming output, **When** the operator sends a rejection, **Then** the agent receives the rejection signal and the system records the interaction with timestamp.
3. **Given** an agent is streaming output, **When** the operator submits an additional comment, **Then** the comment is delivered to the agent and recorded in the interaction history.
4. **Given** an agent is not running, **When** the operator attempts to send any interaction, **Then** the action is rejected with a clear message that no active session exists.

---

### Edge Cases

- What happens when an agent is started with a folder path that does not exist or is inaccessible?
- What happens when an agent is started while another instance of the same agent is already running?
- How does the system handle AI process crashes or unexpected terminations?
- How does the system detect and recover orphaned AI processes after a coordinator restart?
- What happens if the operator attempts to delete an agent that has active or historical run sessions?
- How does the system handle very large or continuous output streams without degrading the operator's view?
- What happens if an interaction (approve/reject/comment) is sent while the AI process is terminating?

---

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The system MUST allow operators to create agents with a unique name, a designated working folder, a starting prompt, and a launcher selection (defaulting to "kimi"). The system MUST reject creation if the selected launcher is not defined in the global config file.
- **FR-002**: The system MUST allow operators to retrieve the configuration of any existing agent.
- **FR-003**: The system MUST allow operators to update an agent's name, folder, prompt, or launcher. The system MUST reject updates that reference an undefined launcher.
- **FR-004**: The system MUST allow operators to delete agents that have no active run sessions.
- **FR-005**: The system MUST list all configured agents with their core attributes.
- **FR-006**: The system MUST prevent starting an agent unless both a folder and a prompt have been specified.
- **FR-007**: The system MUST initialize the selected AI launcher process for the agent in its designated folder using the agent's configured prompt.
- **FR-008**: The system MUST stream AI process output to the operator in real time as it is produced.
- **FR-009**: The system MUST notify the operator when an AI process terminates and record the final status.
- **FR-010**: The system MUST allow operators to send an approval signal to a running agent.
- **FR-011**: The system MUST allow operators to send a rejection signal to a running agent.
- **FR-012**: The system MUST allow operators to send additional comments to a running agent.
- **FR-012a**: The system MUST read the interaction message format template for the agent's selected launcher from the global config file, apply it to each interaction, and write the resulting message to the running AI process's standard input.
- **FR-013**: The system MUST record every interaction (approve, reject, comment) with a timestamp and associate it with the active run session.
- **FR-014**: The system MUST reject interactions sent to agents that are not currently running.
- **FR-015**: The system MUST prevent multiple concurrent runs of the same agent.
- **FR-016**: The system MUST allow the operator to stop a running agent on demand.
- **FR-017**: The system MUST record the stop action in the run session history with the operator as the terminator.
- **FR-018**: The system MUST persist all run sessions, output streams, and interactions indefinitely for historical review.
- **FR-019**: The system MUST, on startup, detect any AI processes that were orphaned by a previous crash, terminate them, and update their run session status to failed.
- **FR-020**: The system MUST read and validate a global config file on startup; if the file is missing or malformed, the system MUST exit with a clear error message.

### Key Entities

- **Agent**: Represents a configurable AI worker. Attributes: unique name, designated folder path, starting prompt (AI instruction), launcher selection (e.g., kimi, claude, gemini, codex), creation time, last updated time.
- **Run Session**: Represents a single execution lifecycle of an Agent. Attributes: associated agent, start time, end time, final status (running, completed, failed, terminated).
- **Output Stream**: Represents the continuous flow of text produced by an AI process during a Run Session. Attributes: associated run session, sequence-ordered chunks, timestamp per chunk.
- **Interaction**: Represents an operator's intervention during a Run Session. Attributes: associated run session, interaction type (approve, reject, comment), message content (for comments), timestamp.

---

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An operator can configure a new agent in under 60 seconds.
- **SC-002**: Output from a running agent appears on the operator's screen within 1 second of being produced by the AI process.
- **SC-003**: 100% of interactions (approve, reject, comment) sent to a running agent are recorded with accurate timestamps.
- **SC-004**: Operators can manage at least 50 distinct agent configurations without performance degradation.
- **SC-005**: The system prevents all attempts to start an agent with missing folder or prompt configuration.
- **SC-006**: No more than 1 in 1000 streamed output chunks are lost or delivered out of order under normal load.
- **SC-007**: Historical run session listings remain responsive regardless of total accumulated sessions.

---

## Assumptions

- The primary user is a technical operator who manages AI agents directly.
- Each agent maps to exactly one AI process at a time; concurrent runs of the same agent are not supported in this version.
- The agent's "prompt" is an AI instruction (natural language task description), not a shell command. The system wraps this prompt in the agent's selected launcher command when starting the agent. Supported launchers are defined in the global config file.
- Implementation will use Go for the service layer and SQLite for persistence; these choices satisfy the lightweight, single-node deployment model implied by the feature description.
- Real-time streaming is implemented over a persistent connection (e.g., WebSocket or Server-Sent Events); the exact transport is a planning decision.
- Authentication and multi-user access are out of scope for this initial version; a single operator assumes full control.
- The system runs on a single machine; distributed or clustered deployment is out of scope.
- The SQLite database file is stored in the project directory (`./asyncteam.db`) by default, making it visible and easy to reset for developers.
- A global config file (`config.yaml`) defines available AI launchers, their binary paths, invocation arguments, and interaction message format templates. The system validates this file strictly on startup and refuses to run if it is missing or invalid. The repository ships with a default `config.yaml` containing Kimi launcher settings.
