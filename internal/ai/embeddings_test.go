package ai

import (
	"math"
	"testing"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name        string
		a           []float64
		b           []float64
		expected    float64
		expectError bool
	}{
		{
			name:        "identical vectors",
			a:           []float64{1.0, 2.0, 3.0},
			b:           []float64{1.0, 2.0, 3.0},
			expected:    1.0,
			expectError: false,
		},
		{
			name:        "orthogonal vectors",
			a:           []float64{1.0, 0.0},
			b:           []float64{0.0, 1.0},
			expected:    0.0,
			expectError: false,
		},
		{
			name:        "opposite vectors",
			a:           []float64{1.0, 2.0, 3.0},
			b:           []float64{-1.0, -2.0, -3.0},
			expected:    -1.0,
			expectError: false,
		},
		{
			name:        "similar vectors",
			a:           []float64{1.0, 2.0, 3.0},
			b:           []float64{1.1, 2.1, 2.9},
			expected:    0.9989, // Approximately
			expectError: false,
		},
		{
			name:        "different lengths",
			a:           []float64{1.0, 2.0},
			b:           []float64{1.0, 2.0, 3.0},
			expected:    0.0,
			expectError: true,
		},
		{
			name:        "zero vector",
			a:           []float64{0.0, 0.0, 0.0},
			b:           []float64{1.0, 2.0, 3.0},
			expected:    0.0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CosineSimilarity(tt.a, tt.b)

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

			// Allow small floating point differences
			if math.Abs(result-tt.expected) > 0.001 {
				t.Errorf("expected %.4f, got %.4f", tt.expected, result)
			}
		})
	}
}

func TestIsUnique(t *testing.T) {
	tests := []struct {
		name               string
		candidate          []float64
		existing           [][]float64
		threshold          float64
		expectedUnique     bool
		expectedSimilarity float64
	}{
		{
			name:               "no existing embeddings",
			candidate:          []float64{1.0, 2.0, 3.0},
			existing:           [][]float64{},
			threshold:          0.95,
			expectedUnique:     true,
			expectedSimilarity: 0.0,
		},
		{
			name:      "unique candidate",
			candidate: []float64{1.0, 0.0, 0.0},
			existing: [][]float64{
				{0.0, 1.0, 0.0},
				{0.0, 0.0, 1.0},
			},
			threshold:          0.95,
			expectedUnique:     true,
			expectedSimilarity: 0.0,
		},
		{
			name:      "duplicate candidate (identical)",
			candidate: []float64{1.0, 2.0, 3.0},
			existing: [][]float64{
				{1.0, 2.0, 3.0},
			},
			threshold:          0.95,
			expectedUnique:     false,
			expectedSimilarity: 1.0,
		},
		{
			name:      "nearly duplicate candidate",
			candidate: []float64{1.0, 2.0, 3.0},
			existing: [][]float64{
				{1.01, 2.01, 2.99},
			},
			threshold:          0.95,
			expectedUnique:     false,
			expectedSimilarity: 0.9989, // Will be close to 1.0
		},
		{
			name:      "multiple existing, one duplicate",
			candidate: []float64{1.0, 2.0, 3.0},
			existing: [][]float64{
				{0.0, 1.0, 0.0},
				{1.0, 2.0, 3.0}, // Duplicate
				{0.0, 0.0, 1.0},
			},
			threshold:          0.95,
			expectedUnique:     false,
			expectedSimilarity: 1.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isUnique, similarity, err := IsUnique(tt.candidate, tt.existing, tt.threshold)

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if isUnique != tt.expectedUnique {
				t.Errorf("expected unique=%v, got unique=%v", tt.expectedUnique, isUnique)
			}

			// Allow small floating point differences
			if math.Abs(similarity-tt.expectedSimilarity) > 0.01 {
				t.Errorf("expected similarity %.4f, got %.4f", tt.expectedSimilarity, similarity)
			}
		})
	}
}

func BenchmarkCosineSimilarity(b *testing.B) {
	vec1 := make([]float64, 768) // nomic-embed-text dimension
	vec2 := make([]float64, 768)

	for i := range vec1 {
		vec1[i] = float64(i) * 0.01
		vec2[i] = float64(i) * 0.011
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		CosineSimilarity(vec1, vec2)
	}
}

func BenchmarkIsUnique(b *testing.B) {
	candidate := make([]float64, 768)
	existing := make([][]float64, 100)

	for i := range candidate {
		candidate[i] = float64(i) * 0.01
	}

	for i := range existing {
		vec := make([]float64, 768)
		for j := range vec {
			vec[j] = float64(j) * 0.01 * float64(i+1)
		}
		existing[i] = vec
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		IsUnique(candidate, existing, 0.95)
	}
}
