package cortex

import (
	"context"
	"testing"

	"vera-cortex/config"
	veradb "vera-cortex/db"
)

func TestRunConsolidateSuppressesOlderMemoryOnAutoMerge(t *testing.T) {
	d := testDB(t)

	older := veradb.Memory{
		ID:         "older",
		Type:       "insight",
		Title:      "Similar",
		Content:    "same concept",
		Importance: 0.6,
		Source:     "test",
		CreatedAt:  "2026-01-01T00:00:00Z",
		UpdatedAt:  "2026-01-01T00:00:00Z",
	}
	newer := veradb.Memory{
		ID:         "newer",
		Type:       "insight",
		Title:      "Similar newer",
		Content:    "same concept",
		Importance: 0.7,
		Source:     "test",
		CreatedAt:  "2026-01-02T00:00:00Z",
		UpdatedAt:  "2026-01-02T00:00:00Z",
	}
	for _, m := range []veradb.Memory{older, newer} {
		if err := d.InsertMemory(m); err != nil {
			t.Fatalf("insert memory %s: %v", m.ID, err)
		}
	}

	if err := d.UpsertEmbedding("older", "test-model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert older embedding: %v", err)
	}
	if err := d.UpsertEmbedding("newer", "test-model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert newer embedding: %v", err)
	}

	cfg := &config.Config{
		Embedding: config.EmbeddingConfig{
			SimilarityThreshold: 0.8,
			MergeThreshold:      0.95,
		},
	}

	if err := RunConsolidate(context.Background(), d, cfg); err != nil {
		t.Fatalf("run consolidate: %v", err)
	}

	olderGot, err := d.GetMemory("older")
	if err != nil {
		t.Fatalf("get older: %v", err)
	}
	if olderGot == nil || !olderGot.SuppressedAt.Valid {
		t.Fatalf("expected older memory to be suppressed, got %+v", olderGot)
	}

	newerGot, err := d.GetMemory("newer")
	if err != nil {
		t.Fatalf("get newer: %v", err)
	}
	if newerGot == nil || newerGot.SuppressedAt.Valid {
		t.Fatalf("expected newer memory to stay active, got %+v", newerGot)
	}

	edges, err := d.EdgesFrom("newer")
	if err != nil {
		t.Fatalf("edges from newer: %v", err)
	}
	if len(edges) == 0 {
		t.Fatal("expected updates edge from newer to older")
	}

	found := false
	for _, e := range edges {
		if e.ToID == "older" && e.Relation == veradb.RelationUpdates {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected Updates edge newer->older, got %+v", edges)
	}
}

func TestRunConsolidateWithoutAPIKeyFallsBackToRelatedEdge(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	d := testDB(t)

	a := veradb.Memory{
		ID:         "a",
		Type:       "insight",
		Title:      "ADHD scaffolding insight",
		Content:    "External structure helps momentum and focus.",
		Importance: 0.7,
		Source:     "test",
		CreatedAt:  "2026-01-01T00:00:00Z",
		UpdatedAt:  "2026-01-01T00:00:00Z",
	}
	b := veradb.Memory{
		ID:         "b",
		Type:       "insight",
		Title:      "Focus systems observation",
		Content:    "Structure improves focus and momentum over time.",
		Importance: 0.7,
		Source:     "test",
		CreatedAt:  "2026-01-03T00:00:00Z",
		UpdatedAt:  "2026-01-03T00:00:00Z",
	}
	for _, m := range []veradb.Memory{a, b} {
		if err := d.InsertMemory(m); err != nil {
			t.Fatalf("insert memory %s: %v", m.ID, err)
		}
	}

	// Similarity ~0.86: above threshold, below merge threshold.
	if err := d.UpsertEmbedding("a", "test-model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert embedding a: %v", err)
	}
	if err := d.UpsertEmbedding("b", "test-model", []float32{0.86, 0.51}); err != nil {
		t.Fatalf("upsert embedding b: %v", err)
	}

	cfg := &config.Config{
		Embedding: config.EmbeddingConfig{
			SimilarityThreshold: 0.85,
			MergeThreshold:      0.95,
		},
	}

	if err := RunConsolidate(context.Background(), d, cfg); err != nil {
		t.Fatalf("run consolidate: %v", err)
	}

	edgesFromA, err := d.EdgesFrom("a")
	if err != nil {
		t.Fatalf("edges from a: %v", err)
	}
	edgesFromB, err := d.EdgesFrom("b")
	if err != nil {
		t.Fatalf("edges from b: %v", err)
	}
	total := len(edgesFromA) + len(edgesFromB)
	if total != 1 {
		t.Fatalf("expected exactly 1 related edge from fallback decision, got %d", total)
	}

	if err := RunConsolidate(context.Background(), d, cfg); err != nil {
		t.Fatalf("run consolidate second time: %v", err)
	}
	edgesFromA2, err := d.EdgesFrom("a")
	if err != nil {
		t.Fatalf("edges from a second run: %v", err)
	}
	edgesFromB2, err := d.EdgesFrom("b")
	if err != nil {
		t.Fatalf("edges from b second run: %v", err)
	}
	total2 := len(edgesFromA2) + len(edgesFromB2)
	if total2 != 1 {
		t.Fatalf("expected no duplicate related edges after second run, got %d", total2)
	}
}
