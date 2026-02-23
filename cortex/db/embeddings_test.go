package db

import (
	"math"
	"testing"
)

func TestEncodeDecodeVector(t *testing.T) {
	original := []float32{1.0, -2.5, 0.0, 3.14159}
	encoded := encodeVector(original)
	decoded, err := decodeVector(encoded)

	if err != nil {
		t.Fatalf("decode error: %v", err)
	}

	if len(decoded) != len(original) {
		t.Fatalf("length mismatch: got %d, want %d", len(decoded), len(original))
	}

	for i := range original {
		if math.Abs(float64(decoded[i]-original[i])) > 1e-5 {
			t.Errorf("value mismatch at %d: got %v, want %v", i, decoded[i], original[i])
		}
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name      string
		a, b      []float32
		expected  float64
		tolerance float64
	}{
		{
			name:      "identical vectors",
			a:         []float32{1, 0, 0},
			b:         []float32{1, 0, 0},
			expected:  1.0,
			tolerance: 1e-5,
		},
		{
			name:      "orthogonal vectors",
			a:         []float32{1, 0},
			b:         []float32{0, 1},
			expected:  0.0,
			tolerance: 1e-5,
		},
		{
			name:      "opposite vectors",
			a:         []float32{1, 0},
			b:         []float32{-1, 0},
			expected:  -1.0,
			tolerance: 1e-5,
		},
		{
			name:      "45 degree vectors",
			a:         []float32{1, 1},
			b:         []float32{1, 0},
			expected:  1.0 / math.Sqrt(2),
			tolerance: 1e-5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			normA := vectorNorm(tt.a)
			sim := cosineSimilarity(tt.a, tt.b, normA)
			if math.Abs(sim-tt.expected) > tt.tolerance {
				t.Errorf("got %v, want %v", sim, tt.expected)
			}
		})
	}
}

func TestVectorNorm(t *testing.T) {
	tests := []struct {
		name     string
		vec      []float32
		expected float64
	}{
		{
			name:     "unit vector",
			vec:      []float32{1, 0, 0},
			expected: 1.0,
		},
		{
			name:     "zero vector",
			vec:      []float32{0, 0},
			expected: 0.0,
		},
		{
			name:     "3-4-5 triangle",
			vec:      []float32{3, 4},
			expected: 5.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			norm := vectorNorm(tt.vec)
			if math.Abs(norm-tt.expected) > 1e-5 {
				t.Errorf("got %v, want %v", norm, tt.expected)
			}
		})
	}
}

func TestListEmbeddingsAndModelsExcludeSuppressed(t *testing.T) {
	db := newTestDB(t)

	for _, m := range []Memory{
		{ID: "active", Type: "insight", Content: "active", Title: "Active", Importance: 0.8, Source: "test"},
		{ID: "suppressed", Type: "insight", Content: "suppressed", Title: "Suppressed", Importance: 0.8, Source: "test"},
	} {
		if err := db.InsertMemory(m); err != nil {
			t.Fatalf("insert memory %s: %v", m.ID, err)
		}
	}

	if err := db.UpsertEmbedding("active", "model-a", []float32{1, 0}); err != nil {
		t.Fatalf("upsert active embedding: %v", err)
	}
	if err := db.UpsertEmbedding("suppressed", "model-b", []float32{0, 1}); err != nil {
		t.Fatalf("upsert suppressed embedding: %v", err)
	}
	if err := db.SuppressMemory("suppressed"); err != nil {
		t.Fatalf("suppress: %v", err)
	}

	embeddings, err := db.ListEmbeddings()
	if err != nil {
		t.Fatalf("list embeddings: %v", err)
	}
	if len(embeddings) != 1 {
		t.Fatalf("expected 1 active embedding, got %d", len(embeddings))
	}
	if _, ok := embeddings["active"]; !ok {
		t.Fatal("expected active embedding")
	}
	if _, ok := embeddings["suppressed"]; ok {
		t.Fatal("suppressed embedding should be excluded")
	}

	models, err := db.ListEmbeddingModels()
	if err != nil {
		t.Fatalf("list embedding models: %v", err)
	}
	if len(models) != 1 {
		t.Fatalf("expected 1 active embedding model, got %d", len(models))
	}
	if got := models["active"]; got != "model-a" {
		t.Fatalf("expected model-a for active, got %q", got)
	}
}

func TestNearestNeighborsSkipsSuppressed(t *testing.T) {
	db := newTestDB(t)

	for _, m := range []Memory{
		{ID: "a", Type: "insight", Content: "a", Title: "A", Importance: 0.8, Source: "test"},
		{ID: "b", Type: "insight", Content: "b", Title: "B", Importance: 0.8, Source: "test"},
	} {
		if err := db.InsertMemory(m); err != nil {
			t.Fatalf("insert memory %s: %v", m.ID, err)
		}
	}

	if err := db.UpsertEmbedding("a", "model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert embedding a: %v", err)
	}
	if err := db.UpsertEmbedding("b", "model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert embedding b: %v", err)
	}
	if err := db.SuppressMemory("b"); err != nil {
		t.Fatalf("suppress b: %v", err)
	}

	neighbors, err := db.NearestNeighbors([]float32{1, 0}, 10, nil)
	if err != nil {
		t.Fatalf("nearest neighbors: %v", err)
	}
	for _, n := range neighbors {
		if n.Memory.ID == "b" {
			t.Fatal("suppressed memory should not appear in neighbors")
		}
	}
}
