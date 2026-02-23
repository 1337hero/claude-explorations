package db

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func newTestDB(t *testing.T) *DB {
	t.Helper()
	database, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func TestOpenClose(t *testing.T) {
	db := newTestDB(t)
	if db == nil {
		t.Fatal("expected db, got nil")
	}
}

func TestInsertMemoryGetMemoryRoundtrip(t *testing.T) {
	db := newTestDB(t)

	m := Memory{
		ID:         "mem-1",
		Type:       "insight",
		Content:    "test content body",
		Title:      "Test Title",
		Importance: 0.85,
		Source:     "cli",
		Tags:       "test,roundtrip",
	}
	if err := db.InsertMemory(m); err != nil {
		t.Fatalf("insert: %v", err)
	}

	got, err := db.GetMemory("mem-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got == nil {
		t.Fatal("expected memory, got nil")
	}
	if got.ID != "mem-1" {
		t.Fatalf("id: want mem-1, got %s", got.ID)
	}
	if got.Type != "insight" {
		t.Fatalf("type: want insight, got %s", got.Type)
	}
	if got.Content != "test content body" {
		t.Fatalf("content: want 'test content body', got %s", got.Content)
	}
	if got.Title != "Test Title" {
		t.Fatalf("title: want 'Test Title', got %s", got.Title)
	}
	if got.Importance != 0.85 {
		t.Fatalf("importance: want 0.85, got %f", got.Importance)
	}
	if got.Source != "cli" {
		t.Fatalf("source: want cli, got %s", got.Source)
	}
	if got.Tags != "test,roundtrip" {
		t.Fatalf("tags: want test,roundtrip, got %s", got.Tags)
	}
	if got.CreatedAt == "" {
		t.Fatal("created_at should be auto-set")
	}
	if got.UpdatedAt == "" {
		t.Fatal("updated_at should be auto-set")
	}
}

func TestListByTypeExcludesSuppressed(t *testing.T) {
	db := newTestDB(t)

	if err := db.InsertMemory(Memory{ID: "vis-1", Type: "insight", Content: "visible", Title: "Visible", Importance: 0.7, Source: "test"}); err != nil {
		t.Fatalf("insert visible: %v", err)
	}
	if err := db.InsertMemory(Memory{ID: "vis-2", Type: "insight", Content: "also visible", Title: "Also Visible", Importance: 0.5, Source: "test"}); err != nil {
		t.Fatalf("insert visible 2: %v", err)
	}
	if err := db.InsertMemory(Memory{
		ID: "sup-1", Type: "insight", Content: "suppressed", Title: "Suppressed", Importance: 0.9, Source: "test",
		SuppressedAt: sql.NullString{String: now(), Valid: true},
	}); err != nil {
		t.Fatalf("insert suppressed: %v", err)
	}
	if err := db.InsertMemory(Memory{ID: "other-1", Type: "event", Content: "different type", Title: "Event", Importance: 0.8, Source: "test"}); err != nil {
		t.Fatalf("insert other type: %v", err)
	}

	list, err := db.ListByType("insight", 10)
	if err != nil {
		t.Fatalf("list by type: %v", err)
	}
	if len(list) != 2 {
		t.Fatalf("expected 2 insights, got %d", len(list))
	}
	if list[0].ID != "vis-1" {
		t.Fatalf("expected highest importance first, got %s", list[0].ID)
	}
}

func TestInsertEdgeEdgesFromRoundtrip(t *testing.T) {
	db := newTestDB(t)

	if err := db.InsertMemory(Memory{ID: "a", Type: "insight", Content: "a", Title: "A", Importance: 0.5, Source: "test"}); err != nil {
		t.Fatalf("insert a: %v", err)
	}
	if err := db.InsertMemory(Memory{ID: "b", Type: "insight", Content: "b", Title: "B", Importance: 0.5, Source: "test"}); err != nil {
		t.Fatalf("insert b: %v", err)
	}

	if err := db.InsertEdge(Edge{FromID: "a", ToID: "b", Relation: RelationDeepens, Weight: 1.4}); err != nil {
		t.Fatalf("insert edge: %v", err)
	}

	edges, err := db.EdgesFrom("a")
	if err != nil {
		t.Fatalf("edges from: %v", err)
	}
	if len(edges) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(edges))
	}
	if edges[0].FromID != "a" || edges[0].ToID != "b" {
		t.Fatalf("edge endpoints: want a->b, got %s->%s", edges[0].FromID, edges[0].ToID)
	}
	if edges[0].Relation != RelationDeepens {
		t.Fatalf("relation: want Deepens, got %s", edges[0].Relation)
	}
	if edges[0].Weight != 1.4 {
		t.Fatalf("weight: want 1.4, got %f", edges[0].Weight)
	}

	to, err := db.EdgesTo("b")
	if err != nil {
		t.Fatalf("edges to: %v", err)
	}
	if len(to) != 1 {
		t.Fatalf("expected 1 edge to b, got %d", len(to))
	}
}

func TestInsertSessionListRecentSessions(t *testing.T) {
	db := newTestDB(t)

	if err := db.InsertSession(Session{ID: "s1", Date: "2026-02-18", Summary: "first session"}); err != nil {
		t.Fatalf("insert s1: %v", err)
	}
	if err := db.InsertSession(Session{ID: "s2", Date: "2026-02-19", Summary: "second session"}); err != nil {
		t.Fatalf("insert s2: %v", err)
	}
	if err := db.InsertSession(Session{ID: "s3", Date: "2026-02-20", Summary: "third session"}); err != nil {
		t.Fatalf("insert s3: %v", err)
	}

	sessions, err := db.ListRecentSessions(2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("expected 2 sessions, got %d", len(sessions))
	}
	if sessions[0].Date != "2026-02-20" {
		t.Fatalf("expected newest first, got date %s", sessions[0].Date)
	}
	if sessions[1].Date != "2026-02-19" {
		t.Fatalf("expected second newest, got date %s", sessions[1].Date)
	}
}

func TestGetMemoryByTitle(t *testing.T) {
	db := newTestDB(t)

	if err := db.InsertMemory(Memory{ID: "t1", Type: "pattern", Content: "pattern content", Title: "Unique Title", Importance: 0.6, Source: "test"}); err != nil {
		t.Fatalf("insert: %v", err)
	}
	if err := db.InsertMemory(Memory{ID: "t2", Type: "event", Content: "event content", Title: "Other Title", Importance: 0.4, Source: "test"}); err != nil {
		t.Fatalf("insert: %v", err)
	}

	got, err := db.GetMemoryByTitle("Unique Title")
	if err != nil {
		t.Fatalf("get by title: %v", err)
	}
	if got == nil {
		t.Fatal("expected memory, got nil")
	}
	if got.ID != "t1" {
		t.Fatalf("id: want t1, got %s", got.ID)
	}

	missing, err := db.GetMemoryByTitle("Nonexistent")
	if err != nil {
		t.Fatalf("get missing: %v", err)
	}
	if missing != nil {
		t.Fatal("expected nil for missing title")
	}
}

func TestCountByType(t *testing.T) {
	db := newTestDB(t)

	for _, m := range []Memory{
		{ID: "c1", Type: "insight", Content: "a", Title: "A", Importance: 0.5, Source: "test"},
		{ID: "c2", Type: "insight", Content: "b", Title: "B", Importance: 0.5, Source: "test"},
		{ID: "c3", Type: "event", Content: "c", Title: "C", Importance: 0.5, Source: "test"},
		{ID: "c4", Type: "pattern", Content: "d", Title: "D", Importance: 0.5, Source: "test",
			SuppressedAt: sql.NullString{String: now(), Valid: true}},
	} {
		if err := db.InsertMemory(m); err != nil {
			t.Fatalf("insert %s: %v", m.ID, err)
		}
	}

	counts, err := db.CountByType()
	if err != nil {
		t.Fatalf("count by type: %v", err)
	}
	if counts["insight"] != 2 {
		t.Fatalf("insight count: want 2, got %d", counts["insight"])
	}
	if counts["event"] != 1 {
		t.Fatalf("event count: want 1, got %d", counts["event"])
	}
	if counts["pattern"] != 0 {
		t.Fatalf("pattern count: want 0 (suppressed), got %d", counts["pattern"])
	}
}
