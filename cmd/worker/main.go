package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/JC-02/go-reddit-scraper/internal/ai"
	"github.com/JC-02/go-reddit-scraper/internal/config"
	"github.com/JC-02/go-reddit-scraper/internal/database"
	"github.com/JC-02/go-reddit-scraper/internal/models"
	"github.com/JC-02/go-reddit-scraper/internal/scraper"
)

func main() {
	log.Println("=== Go Reddit Scraper - Worker Service ===")
	log.Println("Phase 1: Local Foundation & Core Logic")
	log.Println()

	if err := run(); err != nil {
		log.Fatalf("Fatal error: %v", err)
	}

	log.Println("\n=== Worker completed successfully ===")
}

func run() error {
	// Load configuration
	log.Println("[1/7] Loading configuration...")
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}
	log.Printf("✓ Config loaded. Target subreddits: %v\n", cfg.Subreddits)

	// Initialize database connection
	log.Println("\n[2/7] Connecting to database...")
	db, err := database.NewDB(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	// Initialize schema
	if err := db.InitSchema(); err != nil {
		return fmt.Errorf("failed to initialize schema: %w", err)
	}
	log.Println("✓ Database connected and schema initialized")

	// Initialize Ollama clients
	log.Println("\n[3/7] Initializing Ollama clients...")
	ollamaClient := ai.NewOllamaClient(cfg.OllamaBaseURL, cfg.GenerationModel)
	embeddingClient := ai.NewEmbeddingClient(cfg.OllamaBaseURL, cfg.EmbeddingModel)

	// Health check
	if err := ollamaClient.HealthCheck(); err != nil {
		return fmt.Errorf("ollama health check failed: %w", err)
	}
	log.Printf("✓ Ollama connected (generation: %s, embeddings: %s)\n", cfg.GenerationModel, cfg.EmbeddingModel)

	// Initialize Reddit scraper
	log.Println("\n[4/7] Scraping Reddit...")
	redditScraper := scraper.NewRedditScraper(cfg.RedditUserAgent)
	defer redditScraper.Close()

	posts, err := redditScraper.ScrapeMultipleSubreddits(cfg.Subreddits, cfg.PostsPerSubreddit)
	if err != nil {
		return fmt.Errorf("failed to scrape subreddits: %w", err)
	}
	log.Printf("✓ Scraped %d posts from %d subreddits\n", len(posts), len(cfg.Subreddits))

	// Prepare content for summarization
	log.Println("\n[5/7] Generating daily briefing...")
	contentBuilder := strings.Builder{}
	for i, post := range posts {
		if i >= 50 { // Limit to first 50 posts to avoid token limits
			break
		}
		contentBuilder.WriteString(fmt.Sprintf("Title: %s\n", post.Title))
		if post.Selftext != "" {
			contentBuilder.WriteString(fmt.Sprintf("Content: %s\n", post.Selftext))
		}
		contentBuilder.WriteString(fmt.Sprintf("From r/%s, Score: %d\n\n", post.Subreddit, post.Score))
	}

	briefing, err := ollamaClient.GenerateSummary(contentBuilder.String())
	if err != nil {
		return fmt.Errorf("failed to generate briefing: %w", err)
	}
	log.Printf("✓ Daily briefing generated (%d chars)\n", len(briefing))

	// Generate idea candidates
	log.Println("\n[6/7] Generating and filtering unique ideas...")
	candidates, err := ollamaClient.GenerateIdeaCandidates(briefing, cfg.IdeaCandidates)
	if err != nil {
		return fmt.Errorf("failed to generate candidates: %w", err)
	}
	log.Printf("✓ Generated %d candidate ideas\n", len(candidates))

	// Get existing embeddings for uniqueness comparison
	existingEmbeddings, err := db.GetRecentEmbeddings(100)
	if err != nil {
		return fmt.Errorf("failed to get existing embeddings: %w", err)
	}
	log.Printf("  Comparing against %d existing ideas\n", len(existingEmbeddings))

	// Filter for uniqueness and save
	uniqueIdeas := 0
	for _, candidate := range candidates {
		if uniqueIdeas >= cfg.TargetUniqueIdeas {
			break
		}

		// Generate embedding for this candidate
		embedding, err := embeddingClient.GenerateEmbedding(candidate)
		if err != nil {
			log.Printf("  ⚠ Failed to generate embedding for candidate: %v\n", err)
			continue
		}

		// Check uniqueness
		isUnique, similarity, err := ai.IsUnique(embedding, existingEmbeddings, cfg.UniquenessThreshold)
		if err != nil {
			log.Printf("  ⚠ Failed to check uniqueness: %v\n", err)
			continue
		}

		if !isUnique {
			log.Printf("  ✗ Rejected (similarity: %.3f): %s\n", similarity, truncate(candidate, 60))
			continue
		}

		// Save to database
		embeddingJSON, _ := json.Marshal(embedding)
		idea := &models.Idea{
			Logline:          candidate,
			SourceSubreddits: cfg.Subreddits,
			EmbeddingVector:  string(embeddingJSON),
		}

		if err := db.SaveIdea(idea); err != nil {
			log.Printf("  ⚠ Failed to save idea: %v\n", err)
			continue
		}

		uniqueIdeas++
		existingEmbeddings = append(existingEmbeddings, embedding) // Add to comparison set
		log.Printf("  ✓ Saved idea #%d (similarity: %.3f): %s\n", uniqueIdeas, similarity, truncate(candidate, 60))
	}

	// Final summary
	log.Println("\n[7/7] Pipeline complete!")
	log.Printf("✓ Successfully generated and saved %d unique ideas\n", uniqueIdeas)

	if uniqueIdeas < cfg.TargetUniqueIdeas {
		log.Printf("⚠ Warning: Only generated %d/%d target ideas\n", uniqueIdeas, cfg.TargetUniqueIdeas)
	}

	return nil
}

// truncate shortens a string to maxLen characters
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
