package ai

import (
	"fmt"
)

// OllamaClient handles communication with the local Ollama instance
type OllamaClient struct {
	baseURL string
	// TODO: Add HTTP client
}

// NewOllamaClient creates a new Ollama client
func NewOllamaClient(baseURL string) *OllamaClient {
	return &OllamaClient{
		baseURL: baseURL,
	}
}

// GenerateSummary creates a daily briefing from scraped Reddit content
// Uses Llama 3 8B Instruct model
func (c *OllamaClient) GenerateSummary(content string) (string, error) {
	// TODO: Implement API call to Ollama
	// Endpoint: POST /api/generate
	// Model: llama3
	// TODO: Craft prompt for summarization

	fmt.Println("Generating summary with Llama 3")
	return "", fmt.Errorf("not yet implemented")
}

// GenerateIdeaCandidates generates story loglines from the daily briefing
// Should request 30 candidates to allow for uniqueness filtering
func (c *OllamaClient) GenerateIdeaCandidates(briefing string, count int) ([]string, error) {
	// TODO: Implement API call to Ollama
	// TODO: Craft detailed prompt for story idea generation
	// TODO: Parse response and extract individual loglines

	fmt.Printf("Generating %d story idea candidates\n", count)
	return nil, fmt.Errorf("not yet implemented")
}

// HealthCheck verifies the Ollama service is running and responsive
func (c *OllamaClient) HealthCheck() error {
	// TODO: Implement health check
	// Endpoint: GET /api/tags (lists available models)

	fmt.Println("Checking Ollama health")
	return fmt.Errorf("not yet implemented")
}
