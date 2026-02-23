package db

import (
	"testing"
)

func TestNormalizeScore(t *testing.T) {
	tests := []struct {
		name     string
		score    float64
		min      float64
		max      float64
		expected float64
	}{
		{
			name:     "in range",
			score:    0.5,
			min:      0,
			max:      1,
			expected: 0.5,
		},
		{
			name:     "below range",
			score:    -10,
			min:      0,
			max:      1,
			expected: 0,
		},
		{
			name:     "above range",
			score:    2,
			min:      0,
			max:      1,
			expected: 1,
		},
		{
			name:     "equal min max",
			score:    0.5,
			min:      0.5,
			max:      0.5,
			expected: 0.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := normalizeScore(tt.score, tt.min, tt.max)
			if result != tt.expected {
				t.Errorf("got %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestSearchHybridFallsBackToSubstringWhenFTSEmpty(t *testing.T) {
	db := newTestDB(t)

	if err := db.InsertMemory(Memory{
		ID:         "m1",
		Type:       "insight",
		Title:      "Needle",
		Content:    "needlestack value",
		Importance: 0.9,
		Source:     "test",
	}); err != nil {
		t.Fatalf("insert memory: %v", err)
	}

	results, err := db.SearchHybrid("needle", nil, 10)
	if err != nil {
		t.Fatalf("search hybrid: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected substring fallback results, got none")
	}
	if results[0].Memory.ID != "m1" {
		t.Fatalf("expected m1 first, got %s", results[0].Memory.ID)
	}
}

func TestSearchHybridExcludesSuppressedFromVectorResults(t *testing.T) {
	db := newTestDB(t)

	active := Memory{
		ID:         "active",
		Type:       "insight",
		Title:      "Active",
		Content:    "alpha topic",
		Importance: 0.8,
		Source:     "test",
	}
	suppressed := Memory{
		ID:         "suppressed",
		Type:       "insight",
		Title:      "Suppressed",
		Content:    "alpha topic",
		Importance: 0.9,
		Source:     "test",
	}

	if err := db.InsertMemory(active); err != nil {
		t.Fatalf("insert active: %v", err)
	}
	if err := db.InsertMemory(suppressed); err != nil {
		t.Fatalf("insert suppressed: %v", err)
	}

	if err := db.UpsertEmbedding("active", "test-model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert active embedding: %v", err)
	}
	if err := db.UpsertEmbedding("suppressed", "test-model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert suppressed embedding: %v", err)
	}

	if err := db.SuppressMemory("suppressed"); err != nil {
		t.Fatalf("suppress memory: %v", err)
	}

	results, err := db.SearchHybrid("alpha", []float32{1, 0}, 10)
	if err != nil {
		t.Fatalf("search hybrid: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one result")
	}
	for _, r := range results {
		if r.Memory.ID == "suppressed" {
			t.Fatal("suppressed memory should not appear in hybrid results")
		}
	}
}
