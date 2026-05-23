package session

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Store provides SQLite CRUD for run sessions and output chunks.
type Store struct {
	db *sql.DB
}

// NewStore creates a new session store.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// CreateSession inserts a new run session and returns it with ID.
func (s *Store) CreateSession(ctx context.Context, agentID int64, pid int) (*RunSession, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO run_session (agent_id, status, pid, started_at) VALUES (?, 'running', ?, ?)`,
		agentID, pid, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}
	id, _ := res.LastInsertId()
	return &RunSession{
		ID:        id,
		AgentID:   agentID,
		Status:    "running",
		PID:       pid,
		StartedAt: now,
	}, nil
}

// GetSession retrieves a run session by ID.
func (s *Store) GetSession(ctx context.Context, id int64) (*RunSession, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT rs.id, rs.agent_id, a.name, rs.status, rs.pid, rs.started_at, rs.ended_at, rs.final_status
		 FROM run_session rs JOIN agent a ON rs.agent_id = a.id WHERE rs.id = ?`, id)
	var rs RunSession
	var endedAt, finalStatus sql.NullString
	if err := row.Scan(&rs.ID, &rs.AgentID, &rs.AgentName, &rs.Status, &rs.PID, &rs.StartedAt, &endedAt, &finalStatus); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("session %d not found", id)
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}
	if endedAt.Valid {
		t, _ := time.Parse(time.RFC3339, endedAt.String)
		rs.EndedAt = &t
	}
	if finalStatus.Valid {
		rs.FinalStatus = &finalStatus.String
	}
	return &rs, nil
}

// GetActiveSessionForAgent returns the running session for an agent, if any.
func (s *Store) GetActiveSessionForAgent(ctx context.Context, agentID int64) (*RunSession, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, agent_id, status, pid, started_at, ended_at, final_status
		 FROM run_session WHERE agent_id = ? AND status = 'running'`, agentID)
	var rs RunSession
	var endedAt, finalStatus sql.NullString
	if err := row.Scan(&rs.ID, &rs.AgentID, &rs.Status, &rs.PID, &rs.StartedAt, &endedAt, &finalStatus); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get active session: %w", err)
	}
	if endedAt.Valid {
		t, _ := time.Parse(time.RFC3339, endedAt.String)
		rs.EndedAt = &t
	}
	if finalStatus.Valid {
		rs.FinalStatus = &finalStatus.String
	}
	return &rs, nil
}

// FinishSession updates a session status to completed/failed/terminated.
func (s *Store) FinishSession(ctx context.Context, id int64, status string) error {
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx,
		`UPDATE run_session SET status = ?, ended_at = ?, final_status = ? WHERE id = ?`,
		status, now, status, id,
	)
	if err != nil {
		return fmt.Errorf("failed to finish session: %w", err)
	}
	return nil
}

// ListRunningSessions returns all sessions with status='running'.
func (s *Store) ListRunningSessions(ctx context.Context) ([]RunSession, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, agent_id, status, pid, started_at, ended_at, final_status
		 FROM run_session WHERE status = 'running'`)
	if err != nil {
		return nil, fmt.Errorf("failed to list running sessions: %w", err)
	}
	defer rows.Close()

	var sessions []RunSession
	for rows.Next() {
		var rs RunSession
		var endedAt, finalStatus sql.NullString
		if err := rows.Scan(&rs.ID, &rs.AgentID, &rs.Status, &rs.PID, &rs.StartedAt, &endedAt, &finalStatus); err != nil {
			return nil, fmt.Errorf("failed to scan session: %w", err)
		}
		if endedAt.Valid {
			t, _ := time.Parse(time.RFC3339, endedAt.String)
			rs.EndedAt = &t
		}
		if finalStatus.Valid {
			rs.FinalStatus = &finalStatus.String
		}
		sessions = append(sessions, rs)
	}
	return sessions, rows.Err()
}

// InsertOutputChunk appends a chunk to a session.
func (s *Store) InsertOutputChunk(ctx context.Context, sessionID int64, seq int, content string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO output_chunk (run_session_id, sequence, content) VALUES (?, ?, ?)`,
		sessionID, seq, content,
	)
	if err != nil {
		return fmt.Errorf("failed to insert chunk: %w", err)
	}
	return nil
}

// InsertOutputChunks appends multiple chunks to a session in a single transaction.
func (s *Store) InsertOutputChunks(ctx context.Context, chunks []OutputChunk) error {
	if len(chunks) == 0 {
		return nil
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `INSERT INTO output_chunk (run_session_id, sequence, content) VALUES (?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, c := range chunks {
		if _, err := stmt.ExecContext(ctx, c.RunSessionID, c.Sequence, c.Content); err != nil {
			return fmt.Errorf("failed to execute statement: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

// GetChunks returns output chunks for a session, optionally after a sequence.
func (s *Store) GetChunks(ctx context.Context, sessionID int64, after int) ([]OutputChunk, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, run_session_id, sequence, content, created_at FROM output_chunk
		 WHERE run_session_id = ? AND sequence > ? ORDER BY sequence`,
		sessionID, after,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunks: %w", err)
	}
	defer rows.Close()

	var chunks []OutputChunk
	for rows.Next() {
		var c OutputChunk
		if err := rows.Scan(&c.ID, &c.RunSessionID, &c.Sequence, &c.Content, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan chunk: %w", err)
		}
		chunks = append(chunks, c)
	}
	return chunks, rows.Err()
}
