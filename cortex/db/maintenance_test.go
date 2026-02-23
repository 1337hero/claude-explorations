package db

import (
	"database/sql"
	"testing"
	"time"
)

func TestDecayExemptTypes(t *testing.T) {
	db := newTestDB(t)
	oldAccessed := time.Now().UTC().AddDate(0, 0, -45).Format(time.RFC3339)

	for _, m := range []Memory{
		{ID: "identity-1", Type: "identity", Content: "who I am", Title: "Identity", Importance: 0.8, Source: "test", AccessedAt: oldAccessed},
		{ID: "relationship-1", Type: "relationship", Content: "mike", Title: "Relationship", Importance: 0.8, Source: "test", AccessedAt: oldAccessed},
		{ID: "thread-1", Type: "thread", Content: "ongoing", Title: "Thread", Importance: 0.8, Source: "test", AccessedAt: oldAccessed},
		{ID: "event-1", Type: "event", Content: "happened", Title: "Event", Importance: 0.8, Source: "test", AccessedAt: oldAccessed},
		{ID: "insight-1", Type: "insight", Content: "realized", Title: "Insight", Importance: 0.8, Source: "test", AccessedAt: oldAccessed},
	} {
		if err := db.InsertMemory(m); err != nil {
			t.Fatalf("insert %s: %v", m.ID, err)
		}
	}

	report, err := db.DecayMemories(0.5, []string{"identity", "relationship", "thread"}, 0.1, 30, 4)
	if err != nil {
		t.Fatalf("decay: %v", err)
	}
	if report.Updated != 2 {
		t.Fatalf("expected 2 updated (event+insight), got %d", report.Updated)
	}

	for _, id := range []string{"identity-1", "relationship-1", "thread-1"} {
		m, err := db.GetMemory(id)
		if err != nil {
			t.Fatalf("get %s: %v", id, err)
		}
		if m.Importance != 0.8 {
			t.Fatalf("%s importance: want 0.8 (exempt), got %f", id, m.Importance)
		}
	}

	for _, id := range []string{"event-1", "insight-1"} {
		m, err := db.GetMemory(id)
		if err != nil {
			t.Fatalf("get %s: %v", id, err)
		}
		if m.Importance != 0.4 {
			t.Fatalf("%s importance: want 0.4 (decayed), got %f", id, m.Importance)
		}
	}
}

func TestDecayIntensityExemption(t *testing.T) {
	db := newTestDB(t)
	oldAccessed := time.Now().UTC().AddDate(0, 0, -45).Format(time.RFC3339)

	for _, m := range []Memory{
		{ID: "high-intensity", Type: "insight", Content: "defining moment", Title: "Defining", Importance: 0.8, Source: "test", AccessedAt: oldAccessed, Emotion: "grief", Intensity: 5},
		{ID: "mid-intensity", Type: "insight", Content: "significant", Title: "Significant", Importance: 0.8, Source: "test", AccessedAt: oldAccessed, Emotion: "tension", Intensity: 3},
		{ID: "low-intensity", Type: "event", Content: "routine", Title: "Routine", Importance: 0.8, Source: "test", AccessedAt: oldAccessed, Emotion: "quiet", Intensity: 1},
		{ID: "no-intensity", Type: "event", Content: "untagged", Title: "Untagged", Importance: 0.8, Source: "test", AccessedAt: oldAccessed},
	} {
		if err := db.InsertMemory(m); err != nil {
			t.Fatalf("insert %s: %v", m.ID, err)
		}
	}

	report, err := db.DecayMemories(0.5, nil, 0.1, 30, 4)
	if err != nil {
		t.Fatalf("decay: %v", err)
	}
	if report.Updated != 3 {
		t.Fatalf("expected 3 updated (mid+low+untagged), got %d", report.Updated)
	}

	m, err := db.GetMemory("high-intensity")
	if err != nil {
		t.Fatalf("get high-intensity: %v", err)
	}
	if m.Importance != 0.8 {
		t.Fatalf("high-intensity should be exempt, got importance %f", m.Importance)
	}

	m, err = db.GetMemory("mid-intensity")
	if err != nil {
		t.Fatalf("get mid-intensity: %v", err)
	}
	if m.Importance != 0.4 {
		t.Fatalf("mid-intensity should decay, got importance %f", m.Importance)
	}
}

func TestDecayImportanceFloor(t *testing.T) {
	db := newTestDB(t)
	oldAccessed := time.Now().UTC().AddDate(0, 0, -45).Format(time.RFC3339)

	if err := db.InsertMemory(Memory{
		ID: "floor-1", Type: "observation", Content: "low importance", Title: "Low",
		Importance: 0.15, Source: "test", AccessedAt: oldAccessed,
	}); err != nil {
		t.Fatalf("insert: %v", err)
	}

	_, err := db.DecayMemories(0.5, nil, 0.2, 30, 4)
	if err != nil {
		t.Fatalf("decay: %v", err)
	}

	m, err := db.GetMemory("floor-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if m.Importance != 0.15 {
		t.Fatalf("importance: want 0.15 (below floor, not decayed), got %f", m.Importance)
	}
}

func TestReindexMemoryCentrality(t *testing.T) {
	db := newTestDB(t)

	for _, m := range []Memory{
		{ID: "c-a", Type: "insight", Content: "a", Title: "A", Importance: 0.5, Source: "test"},
		{ID: "c-b", Type: "insight", Content: "b", Title: "B", Importance: 0.5, Source: "test"},
		{ID: "c-c", Type: "insight", Content: "c", Title: "C", Importance: 0.5, Source: "test"},
	} {
		if err := db.InsertMemory(m); err != nil {
			t.Fatalf("insert %s: %v", m.ID, err)
		}
	}

	if err := db.InsertEdge(Edge{FromID: "c-a", ToID: "c-b", Relation: RelationRelatedTo}); err != nil {
		t.Fatalf("insert edge ab: %v", err)
	}
	if err := db.InsertEdge(Edge{FromID: "c-b", ToID: "c-c", Relation: RelationRelatedTo}); err != nil {
		t.Fatalf("insert edge bc: %v", err)
	}

	report, err := db.ReindexMemoryCentrality()
	if err != nil {
		t.Fatalf("reindex: %v", err)
	}
	if report.MemoriesIndexed != 3 {
		t.Fatalf("indexed: want 3, got %d", report.MemoriesIndexed)
	}
	if report.MaxDegree != 2 {
		t.Fatalf("max degree: want 2, got %d", report.MaxDegree)
	}

	var scoreB float64
	if err := db.conn.QueryRow(`SELECT score FROM memory_centrality WHERE memory_id = ?`, "c-b").Scan(&scoreB); err != nil {
		t.Fatalf("scan c-b score: %v", err)
	}
	if scoreB != 1.0 {
		t.Fatalf("c-b score: want 1.0, got %f", scoreB)
	}

	var scoreA float64
	if err := db.conn.QueryRow(`SELECT score FROM memory_centrality WHERE memory_id = ?`, "c-a").Scan(&scoreA); err != nil {
		t.Fatalf("scan c-a score: %v", err)
	}
	if scoreA != 0.5 {
		t.Fatalf("c-a score: want 0.5, got %f", scoreA)
	}
}

func TestPruneSuppressedMemories(t *testing.T) {
	db := newTestDB(t)
	oldSuppressed := time.Now().UTC().AddDate(0, 0, -40).Format(time.RFC3339)

	if err := db.InsertMemory(Memory{
		ID: "active", Type: "insight", Content: "active", Title: "Active", Importance: 0.6, Source: "test",
	}); err != nil {
		t.Fatalf("insert active: %v", err)
	}

	if err := db.InsertMemory(Memory{
		ID: "has-edge", Type: "event", Content: "has edge", Title: "Edge", Importance: 0.3, Source: "test",
		SuppressedAt: sql.NullString{String: oldSuppressed, Valid: true},
	}); err != nil {
		t.Fatalf("insert has-edge: %v", err)
	}
	if err := db.InsertEdge(Edge{FromID: "has-edge", ToID: "active", Relation: RelationRelatedTo}); err != nil {
		t.Fatalf("insert edge: %v", err)
	}

	if err := db.InsertMemory(Memory{
		ID: "no-edge", Type: "observation", Content: "orphan", Title: "Orphan", Importance: 0.2, Source: "test",
		SuppressedAt: sql.NullString{String: oldSuppressed, Valid: true},
	}); err != nil {
		t.Fatalf("insert no-edge: %v", err)
	}

	report, err := db.PruneSuppressedMemories(30)
	if err != nil {
		t.Fatalf("prune: %v", err)
	}
	if report.Candidates != 2 {
		t.Fatalf("candidates: want 2, got %d", report.Candidates)
	}
	if report.SkippedActiveEdges != 1 {
		t.Fatalf("skipped active edges: want 1, got %d", report.SkippedActiveEdges)
	}
	if report.Deleted != 1 {
		t.Fatalf("deleted: want 1, got %d", report.Deleted)
	}

	kept, err := db.GetMemory("has-edge")
	if err != nil {
		t.Fatalf("get has-edge: %v", err)
	}
	if kept == nil {
		t.Fatal("expected has-edge to survive prune")
	}

	gone, err := db.GetMemory("no-edge")
	if err != nil {
		t.Fatalf("get no-edge: %v", err)
	}
	if gone != nil {
		t.Fatal("expected no-edge to be pruned")
	}
}

func TestConsolidateMemories(t *testing.T) {
	db := newTestDB(t)

	canonical := Memory{
		ID: "canon", Type: "insight", Title: "Same thought", Content: "Same thought content",
		Importance: 0.9, Source: "test", CreatedAt: "2026-01-01T00:00:00Z", UpdatedAt: "2026-01-01T00:00:00Z",
	}
	duplicate := Memory{
		ID: "dup", Type: "insight", Title: "Same thought", Content: "Same thought content",
		Importance: 0.5, Source: "test", CreatedAt: "2026-01-02T00:00:00Z", UpdatedAt: "2026-01-02T00:00:00Z",
	}
	for _, m := range []Memory{canonical, duplicate} {
		if err := db.InsertMemory(m); err != nil {
			t.Fatalf("insert %s: %v", m.ID, err)
		}
	}

	report, err := db.ConsolidateMemories()
	if err != nil {
		t.Fatalf("consolidate: %v", err)
	}
	if report.GroupsFound != 1 {
		t.Fatalf("groups: want 1, got %d", report.GroupsFound)
	}
	if report.DuplicatesFound != 1 {
		t.Fatalf("duplicates: want 1, got %d", report.DuplicatesFound)
	}
	if report.EdgesCreated != 1 {
		t.Fatalf("edges created: want 1, got %d", report.EdgesCreated)
	}
	if report.MemoriesSuppressed != 1 {
		t.Fatalf("suppressed: want 1, got %d", report.MemoriesSuppressed)
	}

	dupMem, err := db.GetMemory("dup")
	if err != nil {
		t.Fatalf("get dup: %v", err)
	}
	if dupMem == nil || !dupMem.SuppressedAt.Valid {
		t.Fatalf("expected dup suppressed, got %+v", dupMem)
	}

	edges, err := db.EdgesFrom("dup")
	if err != nil {
		t.Fatalf("edges from dup: %v", err)
	}
	if len(edges) != 1 || edges[0].Relation != RelationRelatedTo {
		t.Fatalf("expected RelatedTo edge from dup to canon, got %+v", edges)
	}
}
