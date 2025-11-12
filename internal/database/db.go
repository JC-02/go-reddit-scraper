package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// DB wraps the database connection
type DB struct {
	conn *sql.DB
}

// NewDB creates a new database connection
func NewDB(connectionString string) (*DB, error) {
	conn, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test the connection
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{conn: conn}, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	if db.conn != nil {
		return db.conn.Close()
	}
	return nil
}

// InitSchema creates the necessary database tables if they don't exist
func (db *DB) InitSchema() error {
	query := `
		CREATE TABLE IF NOT EXISTS ideas (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			logline TEXT NOT NULL,
			source_subreddits TEXT[],
			created_at TIMESTAMPTZ DEFAULT NOW(),
			embedding_vector TEXT
		);

		CREATE INDEX IF NOT EXISTS idx_ideas_created_at ON ideas(created_at DESC);
	`

	_, err := db.conn.Exec(query)
	if err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}

	return nil
}

// HealthCheck verifies the database connection is alive
func (db *DB) HealthCheck() error {
	return db.conn.Ping()
}
