package agent

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Store provides SQLite CRUD operations for agents.
type Store struct {
	db *sql.DB
}

// NewStore creates a new agent store.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// Create inserts a new agent and returns it with its ID.
func (s *Store) Create(ctx context.Context, a *Agent) error {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO agent (name, folder, prompt, launcher, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
		a.Name, a.Folder, a.Prompt, a.Launcher, now, now,
	)
	if err != nil {
		return fmt.Errorf("failed to insert agent: %w", err)
	}
	a.ID, _ = res.LastInsertId()
	a.CreatedAt = now
	a.UpdatedAt = now
	return nil
}

// GetByName retrieves an agent by its unique name.
func (s *Store) GetByName(ctx context.Context, name string) (*Agent, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, name, folder, prompt, launcher, created_at, updated_at FROM agent WHERE name = ?`, name)
	var a Agent
	if err := row.Scan(&a.ID, &a.Name, &a.Folder, &a.Prompt, &a.Launcher, &a.CreatedAt, &a.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("agent %q not found", name)
		}
		return nil, fmt.Errorf("failed to get agent: %w", err)
	}
	return &a, nil
}

// List returns all agents.
func (s *Store) List(ctx context.Context) ([]Agent, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, folder, prompt, launcher, created_at, updated_at FROM agent ORDER BY created_at`)
	if err != nil {
		return nil, fmt.Errorf("failed to list agents: %w", err)
	}
	defer rows.Close()

	var agents []Agent
	for rows.Next() {
		var a Agent
		if err := rows.Scan(&a.ID, &a.Name, &a.Folder, &a.Prompt, &a.Launcher, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan agent: %w", err)
		}
		agents = append(agents, a)
	}
	return agents, rows.Err()
}

// Update modifies an existing agent by name.
func (s *Store) Update(ctx context.Context, name string, updates *Agent) error {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`UPDATE agent SET folder = ?, prompt = ?, launcher = ?, updated_at = ? WHERE name = ?`,
		updates.Folder, updates.Prompt, updates.Launcher, now, name,
	)
	if err != nil {
		return fmt.Errorf("failed to update agent: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("agent %q not found", name)
	}
	return nil
}

// Delete removes an agent by name.
func (s *Store) Delete(ctx context.Context, name string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM agent WHERE name = ?`, name)
	if err != nil {
		return fmt.Errorf("failed to delete agent: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("agent %q not found", name)
	}
	return nil
}

// HasActiveSession returns true if the agent has any run_session with status='running'.
func (s *Store) HasActiveSession(ctx context.Context, agentID int64) (bool, error) {
	var count int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM run_session WHERE agent_id = ? AND status = 'running'`, agentID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check active sessions: %w", err)
	}
	return count > 0, nil
}
