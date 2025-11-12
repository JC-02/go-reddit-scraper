package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// OllamaClient handles communication with the local Ollama instance
type OllamaClient struct {
	baseURL    string
	httpClient *http.Client
	model      string
}

// NewOllamaClient creates a new Ollama client
func NewOllamaClient(baseURL, model string) *OllamaClient {
	return &OllamaClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute, // LLM generation can take time
		},
		model: model,
	}
}

// generateRequest represents the request payload for Ollama's generate endpoint
type generateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// generateResponse represents the response from Ollama's generate endpoint
type generateResponse struct {
	Model     string `json:"model"`
	CreatedAt string `json:"created_at"`
	Response  string `json:"response"`
	Done      bool   `json:"done"`
}

// tagsResponse represents the response from Ollama's tags endpoint
type tagsResponse struct {
	Models []struct {
		Name string `json:"name"`
	} `json:"models"`
}

// GenerateSummary creates a daily briefing from scraped Reddit content
// Uses Llama 3 8B Instruct model
func (c *OllamaClient) GenerateSummary(content string) (string, error) {
	prompt := fmt.Sprintf(`You are a creative writing assistant. Given the following Reddit posts and comments, create a concise daily briefing that identifies the key themes, topics, and interesting narratives present in the content.

Focus on:
- Major themes and recurring topics
- Unique or interesting story angles
- Emotional tones and human experiences
- Creative opportunities for storytelling

Content:
%s

Provide a structured summary in 2-3 paragraphs that highlights the most compelling narrative elements.`, content)

	reqBody := generateRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/generate",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return "", fmt.Errorf("failed to call Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}

	var genResp generateResponse
	if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return strings.TrimSpace(genResp.Response), nil
}

// GenerateIdeaCandidates generates story loglines from the daily briefing
// Should request 30 candidates to allow for uniqueness filtering
func (c *OllamaClient) GenerateIdeaCandidates(briefing string, count int) ([]string, error) {
	prompt := fmt.Sprintf(`You are a creative fiction writer. Based on the following daily briefing of Reddit content, generate exactly %d unique story loglines.

Daily Briefing:
%s

Requirements:
- Each logline should be 1-2 sentences
- Make them creative, compelling, and narratively diverse
- Draw inspiration from the themes and topics in the briefing
- Vary the genres, tones, and perspectives
- Number each logline from 1 to %d

Format each as:
1. [logline]
2. [logline]
...and so on.

Generate the loglines now:`, count, briefing, count)

	reqBody := generateRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/generate",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to call Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama returned status %d", resp.StatusCode)
	}

	var genResp generateResponse
	if err := json.NewDecoder(resp.Body).Decode(&genResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Parse the numbered loglines
	loglines := parseNumberedLoglines(genResp.Response)

	if len(loglines) == 0 {
		return nil, fmt.Errorf("failed to parse any loglines from response")
	}

	return loglines, nil
}

// parseNumberedLoglines extracts loglines from numbered list format
func parseNumberedLoglines(text string) []string {
	var loglines []string
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Match patterns like "1. " or "1) "
		if len(line) > 3 && (line[1] == '.' || line[1] == ')') {
			if line[0] >= '0' && line[0] <= '9' {
				logline := strings.TrimSpace(line[3:])
				if logline != "" {
					loglines = append(loglines, logline)
				}
			}
		} else if len(line) > 4 && (line[2] == '.' || line[2] == ')') {
			// Handle double-digit numbers like "10. "
			if line[0] >= '0' && line[0] <= '9' && line[1] >= '0' && line[1] <= '9' {
				logline := strings.TrimSpace(line[4:])
				if logline != "" {
					loglines = append(loglines, logline)
				}
			}
		}
	}

	return loglines
}

// HealthCheck verifies the Ollama service is running and responsive
func (c *OllamaClient) HealthCheck() error {
	resp, err := c.httpClient.Get(c.baseURL + "/api/tags")
	if err != nil {
		return fmt.Errorf("failed to connect to Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ollama health check failed with status %d", resp.StatusCode)
	}

	var tags tagsResponse
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return fmt.Errorf("failed to decode tags response: %w", err)
	}

	// Check if our model is available
	modelFound := false
	for _, m := range tags.Models {
		if strings.Contains(m.Name, c.model) {
			modelFound = true
			break
		}
	}

	if !modelFound {
		return fmt.Errorf("model %s not found in Ollama. Available models: %v", c.model, tags.Models)
	}

	return nil
}
