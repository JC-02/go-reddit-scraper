package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	// Database
	DatabaseURL string

	// Ollama
	OllamaBaseURL     string
	GenerationModel   string
	EmbeddingModel    string

	// Reddit
	RedditUserAgent      string
	Subreddits           []string
	PostsPerSubreddit    int
	MaxCommentsPerPost   int

	// AI Pipeline
	IdeaCandidates      int
	TargetUniqueIdeas   int
	UniquenessThreshold float64

	// Worker (Phase 3)
	WorkerAuthToken string
	WorkerPort      string
}

// Load reads configuration from environment variables
// It first attempts to load a .env file, then reads from the environment
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error if file doesn't exist)
	_ = godotenv.Load()

	cfg := &Config{
		DatabaseURL:       getEnv("DATABASE_URL", ""),
		OllamaBaseURL:     getEnv("OLLAMA_BASE_URL", "http://localhost:11434"),
		GenerationModel:   getEnv("GENERATION_MODEL", "llama3"),
		EmbeddingModel:    getEnv("EMBEDDING_MODEL", "nomic-embed-text"),
		RedditUserAgent:   getEnv("REDDIT_USER_AGENT", "go-reddit-scraper/1.0"),
		WorkerAuthToken:   getEnv("WORKER_AUTH_TOKEN", ""),
		WorkerPort:        getEnv("WORKER_PORT", "8080"),
	}

	// Parse subreddits (comma-separated)
	subredditsStr := getEnv("SUBREDDITS", "WritingPrompts,nosleep,shortstories")
	if subredditsStr == "" {
		cfg.Subreddits = []string{}
	} else {
		cfg.Subreddits = strings.Split(subredditsStr, ",")
		for i := range cfg.Subreddits {
			cfg.Subreddits[i] = strings.TrimSpace(cfg.Subreddits[i])
		}
		// Filter out empty strings
		filteredSubreddits := make([]string, 0, len(cfg.Subreddits))
		for _, sub := range cfg.Subreddits {
			if sub != "" {
				filteredSubreddits = append(filteredSubreddits, sub)
			}
		}
		cfg.Subreddits = filteredSubreddits
	}

	// Parse integer values
	var err error
	cfg.PostsPerSubreddit, err = strconv.Atoi(getEnv("POSTS_PER_SUBREDDIT", "20"))
	if err != nil {
		return nil, fmt.Errorf("invalid POSTS_PER_SUBREDDIT: %w", err)
	}

	cfg.MaxCommentsPerPost, err = strconv.Atoi(getEnv("MAX_COMMENTS_PER_POST", "10"))
	if err != nil {
		return nil, fmt.Errorf("invalid MAX_COMMENTS_PER_POST: %w", err)
	}

	cfg.IdeaCandidates, err = strconv.Atoi(getEnv("IDEA_CANDIDATES", "30"))
	if err != nil {
		return nil, fmt.Errorf("invalid IDEA_CANDIDATES: %w", err)
	}

	cfg.TargetUniqueIdeas, err = strconv.Atoi(getEnv("TARGET_UNIQUE_IDEAS", "10"))
	if err != nil {
		return nil, fmt.Errorf("invalid TARGET_UNIQUE_IDEAS: %w", err)
	}

	// Parse float value
	thresholdStr := getEnv("UNIQUENESS_THRESHOLD", "0.95")
	cfg.UniquenessThreshold, err = strconv.ParseFloat(thresholdStr, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid UNIQUENESS_THRESHOLD: %w", err)
	}

	// Validate required fields
	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	if len(cfg.Subreddits) == 0 {
		return nil, fmt.Errorf("at least one subreddit must be specified")
	}

	return cfg, nil
}

// getEnv retrieves an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
