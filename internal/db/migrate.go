package db

import (
	"database/sql"
	"fmt"
)

// Migrate creates the database schema and configures SQLite PRAGMAs.
func Migrate(db *sql.DB) error {
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA foreign_keys = ON;",
		"PRAGMA synchronous = NORMAL;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			return fmt.Errorf("failed to execute pragma %q: %w", p, err)
		}
	}

	schema := `
CREATE TABLE IF NOT EXISTS agent (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE,
	folder TEXT NOT NULL,
	prompt TEXT NOT NULL,
	launcher TEXT NOT NULL DEFAULT 'kimi',
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS run_session (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	agent_id INTEGER NOT NULL REFERENCES agent(id),
	status TEXT NOT NULL CHECK(status IN ('running', 'completed', 'failed', 'terminated')),
	pid INTEGER,
	started_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	ended_at DATETIME,
	final_status TEXT
);

CREATE TABLE IF NOT EXISTS output_chunk (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	run_session_id INTEGER NOT NULL REFERENCES run_session(id),
	sequence INTEGER NOT NULL,
	content TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
	UNIQUE(run_session_id, sequence)
);

CREATE TABLE IF NOT EXISTS interaction (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	run_session_id INTEGER NOT NULL REFERENCES run_session(id),
	type TEXT NOT NULL CHECK(type IN ('approve', 'reject', 'comment')),
	content TEXT,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_agent_name ON agent(name);
CREATE INDEX IF NOT EXISTS idx_session_agent_status ON run_session(agent_id, status);
CREATE UNIQUE INDEX IF NOT EXISTS idx_chunk_session_seq ON output_chunk(run_session_id, sequence);
CREATE INDEX IF NOT EXISTS idx_interaction_session ON interaction(run_session_id, created_at);
CREATE INDEX IF NOT EXISTS idx_session_status ON run_session(status);
`
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("failed to create schema: %w", err)
	}
	return nil
}
