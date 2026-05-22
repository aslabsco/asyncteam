package session

import "time"

// RunSession represents a single execution lifecycle of an Agent.
type RunSession struct {
	ID          int64      `json:"id"`
	AgentID     int64      `json:"agent_id"`
	AgentName   string     `json:"agent_name,omitempty"`
	Status      string     `json:"status"`
	PID         int        `json:"pid,omitempty"`
	StartedAt   time.Time  `json:"started_at"`
	EndedAt     *time.Time `json:"ended_at,omitempty"`
	FinalStatus *string    `json:"final_status,omitempty"`
}

// OutputChunk is a fragment of text from the AI process stdout.
type OutputChunk struct {
	ID           int64     `json:"id"`
	RunSessionID int64     `json:"run_session_id"`
	Sequence     int       `json:"sequence"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
}

// Interaction represents an operator intervention.
type Interaction struct {
	ID           int64     `json:"id"`
	RunSessionID int64     `json:"run_session_id"`
	Type         string    `json:"type"`
	Content      *string   `json:"content,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}
