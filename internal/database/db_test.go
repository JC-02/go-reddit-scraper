package database

import (
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/JC-02/go-reddit-scraper/internal/models"
)

// TestDatabaseIntegration runs integration tests against a real PostgreSQL instance
// These tests require DATABASE_URL to be set (can use docker-compose postgres)
func TestDatabaseIntegration(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		t.Skip("Skipping integration test: DATABASE_URL not set")
	}

	db, err := NewDB(dbURL)
	if err != nil {
		t.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test schema initialization
	t.Run("InitSchema", func(t *testing.T) {
		err := db.InitSchema()
		if err != nil {
			t.Errorf("failed to initialize schema: %v", err)
		}

		// Running it again should not error (idempotent)
		err = db.InitSchema()
		if err != nil {
			t.Errorf("schema initialization not idempotent: %v", err)
		}
	})

	// Test health check
	t.Run("HealthCheck", func(t *testing.T) {
		err := db.HealthCheck()
		if err != nil {
			t.Errorf("health check failed: %v", err)
		}
	})

	// Test saving and retrieving ideas
	t.Run("SaveAndRetrieveIdea", func(t *testing.T) {
		// Create a test idea
		embedding := []float64{0.1, 0.2, 0.3, 0.4, 0.5}
		embeddingJSON, _ := json.Marshal(embedding)

		idea := &models.Idea{
			Logline:          "A test story about integration testing in Go",
			SourceSubreddits: []string{"golang", "testing"},
			EmbeddingVector:  string(embeddingJSON),
		}

		// Save the idea
		err := db.SaveIdea(idea)
		if err != nil {
			t.Fatalf("failed to save idea: %v", err)
		}

		// Verify ID and timestamp were populated
		if idea.ID == "" {
			t.Error("expected ID to be populated")
		}
		if idea.CreatedAt.IsZero() {
			t.Error("expected CreatedAt to be populated")
		}

		// Retrieve today's ideas
		ideas, err := db.GetTodaysIdeas(10)
		if err != nil {
			t.Fatalf("failed to get today's ideas: %v", err)
		}

		// Find our idea
		found := false
		for _, retrieved := range ideas {
			if retrieved.ID == idea.ID {
				found = true

				if retrieved.Logline != idea.Logline {
					t.Errorf("logline mismatch: expected '%s', got '%s'", idea.Logline, retrieved.Logline)
				}

				if len(retrieved.SourceSubreddits) != 2 {
					t.Errorf("expected 2 subreddits, got %d", len(retrieved.SourceSubreddits))
				}

				if retrieved.EmbeddingVector != idea.EmbeddingVector {
					t.Error("embedding vector mismatch")
				}

				break
			}
		}

		if !found {
			t.Error("saved idea not found in retrieved ideas")
		}
	})

	// Test getting recent embeddings
	t.Run("GetRecentEmbeddings", func(t *testing.T) {
		// Save multiple ideas with embeddings
		for i := 0; i < 5; i++ {
			embedding := []float64{float64(i), float64(i) * 0.5}
			embeddingJSON, _ := json.Marshal(embedding)

			idea := &models.Idea{
				Logline:          "Test idea " + string(rune(i+'A')),
				SourceSubreddits: []string{"test"},
				EmbeddingVector:  string(embeddingJSON),
			}

			if err := db.SaveIdea(idea); err != nil {
				t.Fatalf("failed to save test idea: %v", err)
			}

			// Small delay to ensure different timestamps
			time.Sleep(10 * time.Millisecond)
		}

		// Retrieve embeddings
		embeddings, err := db.GetRecentEmbeddings(10)
		if err != nil {
			t.Fatalf("failed to get recent embeddings: %v", err)
		}

		if len(embeddings) == 0 {
			t.Error("expected at least one embedding")
		}

		// Verify embeddings are valid vectors
		for i, emb := range embeddings {
			if len(emb) == 0 {
				t.Errorf("embedding %d is empty", i)
			}
		}
	})

	// Test counting ideas today
	t.Run("CountIdeasToday", func(t *testing.T) {
		countBefore, err := db.CountIdeasToday()
		if err != nil {
			t.Fatalf("failed to count ideas: %v", err)
		}

		// Add a new idea
		idea := &models.Idea{
			Logline:          "Test count idea",
			SourceSubreddits: []string{"test"},
			EmbeddingVector:  "[]",
		}

		if err := db.SaveIdea(idea); err != nil {
			t.Fatalf("failed to save idea: %v", err)
		}

		countAfter, err := db.CountIdeasToday()
		if err != nil {
			t.Fatalf("failed to count ideas after insert: %v", err)
		}

		if countAfter != countBefore+1 {
			t.Errorf("expected count to increase by 1, got before=%d after=%d", countBefore, countAfter)
		}
	})
}

// TestNewDBErrors tests error handling for database connection
func TestNewDBErrors(t *testing.T) {
	t.Run("invalid connection string", func(t *testing.T) {
		_, err := NewDB("invalid-connection-string")
		if err == nil {
			t.Error("expected error for invalid connection string")
		}
	})

	t.Run("unreachable database", func(t *testing.T) {
		_, err := NewDB("postgresql://user:pass@invalid-host:5432/db")
		if err == nil {
			t.Error("expected error for unreachable database")
		}
	})
}
