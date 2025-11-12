package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Save current env and restore after test
	originalEnv := os.Environ()
	defer func() {
		os.Clearenv()
		for _, env := range originalEnv {
			// Re-set each variable
			for i := 0; i < len(env); i++ {
				if env[i] == '=' {
					os.Setenv(env[:i], env[i+1:])
					break
				}
			}
		}
	}()

	tests := []struct {
		name        string
		envVars     map[string]string
		expectError bool
		validate    func(*testing.T, *Config)
	}{
		{
			name: "valid configuration",
			envVars: map[string]string{
				"DATABASE_URL":          "postgresql://user:pass@localhost:5432/test",
				"OLLAMA_BASE_URL":       "http://localhost:11434",
				"GENERATION_MODEL":      "llama3",
				"EMBEDDING_MODEL":       "nomic-embed-text",
				"REDDIT_USER_AGENT":     "test-agent/1.0",
				"SUBREDDITS":            "test1,test2,test3",
				"POSTS_PER_SUBREDDIT":   "25",
				"MAX_COMMENTS_PER_POST": "15",
				"IDEA_CANDIDATES":       "30",
				"TARGET_UNIQUE_IDEAS":   "10",
				"UNIQUENESS_THRESHOLD":  "0.95",
			},
			expectError: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.DatabaseURL != "postgresql://user:pass@localhost:5432/test" {
					t.Errorf("unexpected DatabaseURL: %s", cfg.DatabaseURL)
				}
				if len(cfg.Subreddits) != 3 {
					t.Errorf("expected 3 subreddits, got %d", len(cfg.Subreddits))
				}
				if cfg.Subreddits[0] != "test1" {
					t.Errorf("expected first subreddit 'test1', got '%s'", cfg.Subreddits[0])
				}
				if cfg.PostsPerSubreddit != 25 {
					t.Errorf("expected PostsPerSubreddit 25, got %d", cfg.PostsPerSubreddit)
				}
				if cfg.UniquenessThreshold != 0.95 {
					t.Errorf("expected UniquenessThreshold 0.95, got %.2f", cfg.UniquenessThreshold)
				}
			},
		},
		{
			name: "missing database URL",
			envVars: map[string]string{
				"SUBREDDITS": "test1",
			},
			expectError: true,
			validate:    nil,
		},
		{
			name: "empty subreddits uses defaults",
			envVars: map[string]string{
				"DATABASE_URL": "postgresql://localhost/test",
				"SUBREDDITS":   "",
			},
			expectError: false,
			validate: func(t *testing.T, cfg *Config) {
				// When SUBREDDITS="" is set explicitly but empty, it should use defaults
				if len(cfg.Subreddits) == 0 {
					t.Error("expected default subreddits when SUBREDDITS is empty")
				}
			},
		},
		{
			name: "invalid posts per subreddit",
			envVars: map[string]string{
				"DATABASE_URL":        "postgresql://localhost/test",
				"SUBREDDITS":          "test1",
				"POSTS_PER_SUBREDDIT": "not-a-number",
			},
			expectError: true,
			validate:    nil,
		},
		{
			name: "invalid threshold",
			envVars: map[string]string{
				"DATABASE_URL":         "postgresql://localhost/test",
				"SUBREDDITS":           "test1",
				"UNIQUENESS_THRESHOLD": "invalid",
			},
			expectError: true,
			validate:    nil,
		},
		{
			name: "defaults are applied",
			envVars: map[string]string{
				"DATABASE_URL": "postgresql://localhost/test",
			},
			expectError: false,
			validate: func(t *testing.T, cfg *Config) {
				if cfg.OllamaBaseURL != "http://localhost:11434" {
					t.Errorf("expected default OllamaBaseURL, got %s", cfg.OllamaBaseURL)
				}
				if cfg.GenerationModel != "llama3" {
					t.Errorf("expected default GenerationModel, got %s", cfg.GenerationModel)
				}
				if len(cfg.Subreddits) == 0 {
					t.Error("expected default subreddits")
				}
				if cfg.PostsPerSubreddit != 20 {
					t.Errorf("expected default PostsPerSubreddit 20, got %d", cfg.PostsPerSubreddit)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Clear environment
			os.Clearenv()

			// Set test environment variables
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			cfg, err := Load()

			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if tt.validate != nil {
				tt.validate(t, cfg)
			}
		})
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		expected     string
	}{
		{
			name:         "environment variable exists",
			key:          "TEST_VAR",
			defaultValue: "default",
			envValue:     "custom",
			expected:     "custom",
		},
		{
			name:         "environment variable missing",
			key:          "MISSING_VAR",
			defaultValue: "default",
			envValue:     "",
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.key, tt.envValue)
				defer os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)

			if result != tt.expected {
				t.Errorf("expected '%s', got '%s'", tt.expected, result)
			}
		})
	}
}
