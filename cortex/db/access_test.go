package db

import "testing"

func TestListByTypeUpdatesAccessMetrics(t *testing.T) {
	db := newTestDB(t)

	if err := db.InsertMemory(Memory{
		ID:         "m1",
		Type:       "insight",
		Title:      "One",
		Content:    "one",
		Importance: 0.8,
		Source:     "test",
	}); err != nil {
		t.Fatalf("insert memory: %v", err)
	}

	results, err := db.ListByType("insight", 10)
	if err != nil {
		t.Fatalf("list by type: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	got, err := db.GetMemory("m1")
	if err != nil {
		t.Fatalf("get memory: %v", err)
	}
	if got == nil {
		t.Fatal("expected memory m1")
	}
	if got.AccessCount != 1 {
		t.Fatalf("expected access_count=1, got %d", got.AccessCount)
	}
	if got.AccessedAt == "" {
		t.Fatal("expected accessed_at to be set")
	}
}

func TestListAllActiveDoesNotUpdateAccessMetrics(t *testing.T) {
	db := newTestDB(t)

	if err := db.InsertMemory(Memory{
		ID:         "m1",
		Type:       "insight",
		Title:      "One",
		Content:    "one",
		Importance: 0.8,
		Source:     "test",
	}); err != nil {
		t.Fatalf("insert memory: %v", err)
	}

	results, err := db.ListAllActive()
	if err != nil {
		t.Fatalf("list all active: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	got, err := db.GetMemory("m1")
	if err != nil {
		t.Fatalf("get memory: %v", err)
	}
	if got == nil {
		t.Fatal("expected memory m1")
	}
	if got.AccessCount != 0 {
		t.Fatalf("expected access_count=0, got %d", got.AccessCount)
	}
	if got.AccessedAt != "" {
		t.Fatalf("expected accessed_at empty, got %q", got.AccessedAt)
	}
}

func TestSearchHybridUpdatesAccessOncePerResult(t *testing.T) {
	db := newTestDB(t)

	if err := db.InsertMemory(Memory{
		ID:         "m1",
		Type:       "insight",
		Title:      "Alpha",
		Content:    "alpha memory content",
		Importance: 0.8,
		Source:     "test",
	}); err != nil {
		t.Fatalf("insert memory: %v", err)
	}
	if err := db.UpsertEmbedding("m1", "test-model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert embedding: %v", err)
	}

	results, err := db.SearchHybrid("alpha", []float32{1, 0}, 10)
	if err != nil {
		t.Fatalf("search hybrid: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("expected at least one search result")
	}

	got, err := db.GetMemory("m1")
	if err != nil {
		t.Fatalf("get memory: %v", err)
	}
	if got == nil {
		t.Fatal("expected memory m1")
	}
	if got.AccessCount != 1 {
		t.Fatalf("expected access_count=1 after one hybrid query, got %d", got.AccessCount)
	}
}
