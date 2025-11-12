package ai

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"
)

// EmbeddingClient handles generating and comparing embeddings
type EmbeddingClient struct {
	baseURL    string
	httpClient *http.Client
	model      string
}

// NewEmbeddingClient creates a new embedding client
func NewEmbeddingClient(baseURL, model string) *EmbeddingClient {
	return &EmbeddingClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 2 * time.Minute,
		},
		model: model,
	}
}

// embeddingRequest represents the request payload for Ollama's embeddings endpoint
type embeddingRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

// embeddingResponse represents the response from Ollama's embeddings endpoint
type embeddingResponse struct {
	Embedding []float64 `json:"embedding"`
}

// GenerateEmbedding converts text into a vector using nomic-embed-text model
func (c *EmbeddingClient) GenerateEmbedding(text string) ([]float64, error) {
	reqBody := embeddingRequest{
		Model:  c.model,
		Prompt: text,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/embeddings",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to call Ollama embeddings: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama embeddings returned status %d", resp.StatusCode)
	}

	var embResp embeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&embResp); err != nil {
		return nil, fmt.Errorf("failed to decode embedding response: %w", err)
	}

	if len(embResp.Embedding) == 0 {
		return nil, fmt.Errorf("received empty embedding vector")
	}

	return embResp.Embedding, nil
}

// CosineSimilarity calculates the cosine similarity between two vectors
// Returns a value between -1 and 1, where 1 means identical
func CosineSimilarity(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, fmt.Errorf("vectors must be of equal length: got %d and %d", len(a), len(b))
	}

	var dotProduct, normA, normB float64

	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}

	normA = math.Sqrt(normA)
	normB = math.Sqrt(normB)

	if normA == 0 || normB == 0 {
		return 0, fmt.Errorf("cannot compute similarity: zero vector")
	}

	return dotProduct / (normA * normB), nil
}

// IsUnique checks if a candidate embedding is sufficiently unique
// compared to a set of existing embeddings using the 0.95 threshold
func IsUnique(candidate []float64, existing [][]float64, threshold float64) (bool, float64, error) {
	if len(existing) == 0 {
		return true, 0, nil
	}

	var maxSimilarity float64

	for _, existingVec := range existing {
		similarity, err := CosineSimilarity(candidate, existingVec)
		if err != nil {
			return false, 0, err
		}

		if similarity > maxSimilarity {
			maxSimilarity = similarity
		}

		// Early exit if we find a duplicate
		if similarity >= threshold {
			return false, similarity, nil
		}
	}

	return true, maxSimilarity, nil
}
