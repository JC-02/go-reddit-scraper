package ai

import (
	"fmt"
	"math"
)

// EmbeddingClient handles generating and comparing embeddings
type EmbeddingClient struct {
	baseURL string
	// TODO: Add HTTP client
}

// NewEmbeddingClient creates a new embedding client
func NewEmbeddingClient(baseURL string) *EmbeddingClient {
	return &EmbeddingClient{
		baseURL: baseURL,
	}
}

// GenerateEmbedding converts text into a vector using nomic-embed-text model
func (c *EmbeddingClient) GenerateEmbedding(text string) ([]float64, error) {
	// TODO: Implement API call to Ollama
	// Endpoint: POST /api/embeddings
	// Model: nomic-embed-text
	// TODO: Return the embedding vector

	fmt.Println("Generating embedding for text")
	return nil, fmt.Errorf("not yet implemented")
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
