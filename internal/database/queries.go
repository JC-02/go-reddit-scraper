package database

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/JC-02/go-reddit-scraper/internal/models"
	"github.com/lib/pq"
)

// SaveIdea inserts a new idea into the database
func (db *DB) SaveIdea(idea *models.Idea) error {
	query := `
		INSERT INTO ideas (logline, source_subreddits, embedding_vector)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	err := db.conn.QueryRow(
		query,
		idea.Logline,
		pq.Array(idea.SourceSubreddits),
		idea.EmbeddingVector,
	).Scan(&idea.ID, &idea.CreatedAt)

	if err != nil {
		return fmt.Errorf("failed to save idea: %w", err)
	}

	return nil
}

// GetTodaysIdeas retrieves the 10 most recent ideas
func (db *DB) GetTodaysIdeas(limit int) ([]models.Idea, error) {
	query := `
		SELECT id, logline, source_subreddits, created_at, embedding_vector
		FROM ideas
		ORDER BY created_at DESC
		LIMIT $1
	`

	rows, err := db.conn.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query ideas: %w", err)
	}
	defer rows.Close()

	var ideas []models.Idea

	for rows.Next() {
		var idea models.Idea
		var subreddits pq.StringArray

		err := rows.Scan(
			&idea.ID,
			&idea.Logline,
			&subreddits,
			&idea.CreatedAt,
			&idea.EmbeddingVector,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan idea: %w", err)
		}

		idea.SourceSubreddits = subreddits
		ideas = append(ideas, idea)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ideas: %w", err)
	}

	return ideas, nil
}

// GetRecentEmbeddings retrieves embedding vectors from recent ideas
// Used for uniqueness comparison
func (db *DB) GetRecentEmbeddings(limit int) ([][]float64, error) {
	query := `
		SELECT embedding_vector
		FROM ideas
		WHERE embedding_vector IS NOT NULL
		ORDER BY created_at DESC
		LIMIT $1
	`

	rows, err := db.conn.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query embeddings: %w", err)
	}
	defer rows.Close()

	var embeddings [][]float64

	for rows.Next() {
		var embeddingJSON string
		if err := rows.Scan(&embeddingJSON); err != nil {
			return nil, fmt.Errorf("failed to scan embedding: %w", err)
		}

		var embedding []float64
		if err := json.Unmarshal([]byte(embeddingJSON), &embedding); err != nil {
			return nil, fmt.Errorf("failed to unmarshal embedding: %w", err)
		}

		embeddings = append(embeddings, embedding)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating embeddings: %w", err)
	}

	return embeddings, nil
}

// CountIdeasToday returns the number of ideas generated today
func (db *DB) CountIdeasToday() (int, error) {
	query := `
		SELECT COUNT(*)
		FROM ideas
		WHERE created_at::date = CURRENT_DATE
	`

	var count int
	err := db.conn.QueryRow(query).Scan(&count)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, nil
		}
		return 0, fmt.Errorf("failed to count ideas: %w", err)
	}

	return count, nil
}
