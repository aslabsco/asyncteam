package session

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// InteractionStore provides SQLite CRUD for interactions.
type InteractionStore struct {
	db *sql.DB
}

// NewInteractionStore creates a new interaction store.
func NewInteractionStore(db *sql.DB) *InteractionStore {
	return &InteractionStore{db: db}
}

// Create inserts a new interaction.
func (s *InteractionStore) Create(ctx context.Context, sessionID int64, interactionType, content string) (*Interaction, error) {
	now := time.Now().UTC()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO interaction (run_session_id, type, content, created_at) VALUES (?, ?, ?, ?)`,
		sessionID, interactionType, content, now,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create interaction: %w", err)
	}
	id, _ := res.LastInsertId()
	return &Interaction{
		ID:           id,
		RunSessionID: sessionID,
		Type:         interactionType,
		Content:      strPtr(content),
		CreatedAt:    now,
	}, nil
}

// ListBySession returns all interactions for a session.
func (s *InteractionStore) ListBySession(ctx context.Context, sessionID int64) ([]Interaction, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, run_session_id, type, content, created_at FROM interaction
		 WHERE run_session_id = ? ORDER BY created_at`, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list interactions: %w", err)
	}
	defer rows.Close()

	var interactions []Interaction
	for rows.Next() {
		var i Interaction
		var content sql.NullString
		if err := rows.Scan(&i.ID, &i.RunSessionID, &i.Type, &content, &i.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan interaction: %w", err)
		}
		if content.Valid {
			i.Content = &content.String
		}
		interactions = append(interactions, i)
	}
	return interactions, rows.Err()
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
