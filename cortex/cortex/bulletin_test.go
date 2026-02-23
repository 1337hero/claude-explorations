package cortex

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"vera-cortex/config"
	veradb "vera-cortex/db"
	"vera-cortex/embed"
)

func testDB(t *testing.T) *veradb.DB {
	t.Helper()
	dir := t.TempDir()
	d, err := veradb.Open(filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { d.Close() })
	return d
}

func testConfig() *config.Config {
	return &config.Config{
		Embedding: config.EmbeddingConfig{
			Provider: "none",
		},
	}
}

func seedMemory(t *testing.T, d *veradb.DB, memType, title, content string, importance float64) {
	t.Helper()
	err := d.InsertMemory(veradb.Memory{
		Type:       memType,
		Title:      title,
		Content:    content,
		Importance: importance,
		Source:     "test",
	})
	if err != nil {
		t.Fatalf("insert memory: %v", err)
	}
}

func TestLoadSections(t *testing.T) {
	d := testDB(t)
	cfg := testConfig()

	seedMemory(t, d, "identity", "Core Identity", "I am Vera", 0.95)
	seedMemory(t, d, "identity", "Voice", "Direct and warm", 0.90)
	seedMemory(t, d, "relationship", "Mike", "Builder, father, thinker", 0.90)
	seedMemory(t, d, "thread", "Shenandoah", "Story bible work", 0.80)
	seedMemory(t, d, "insight", "ADHD scaffolding", "External structure matters", 0.75)
	seedMemory(t, d, "pattern", "Session rhythm", "Check in then dive deep", 0.70)
	seedMemory(t, d, "preference", "Depth over surface", "Shallow feels wasteful", 0.85)
	seedMemory(t, d, "event", "Reorganized filesystem", "Feb 17 restructure", 0.60)
	seedMemory(t, d, "observation", "Energy shift", "More grounded lately", 0.55)

	sections, err := loadSections(context.Background(), d, cfg)
	if err != nil {
		t.Fatalf("loadSections: %v", err)
	}

	checks := []struct {
		name  string
		items []memorySnippet
		want  int
	}{
		{"Identity", sections.Identity, 2},
		{"Relationship", sections.Relationship, 1},
		{"OpenThreads", sections.OpenThreads, 1},
		{"Insights", sections.Insights, 1},
		{"Patterns", sections.Patterns, 1},
		{"Preferences", sections.Preferences, 1},
	}

	for _, c := range checks {
		if len(c.items) != c.want {
			t.Errorf("%s: got %d items, want %d", c.name, len(c.items), c.want)
		}
	}

	if len(sections.RecentContext) < 1 || len(sections.RecentContext) > 2 {
		t.Errorf("RecentContext: got %d items, want 1 or 2 (depends on ListRecentMemories limit vs total)", len(sections.RecentContext))
	}

	if sections.Empty() {
		t.Error("sections should not be empty")
	}
}

func TestLoadSectionsEmpty(t *testing.T) {
	d := testDB(t)
	cfg := testConfig()

	sections, err := loadSections(context.Background(), d, cfg)
	if err != nil {
		t.Fatalf("loadSections: %v", err)
	}
	if !sections.Empty() {
		t.Error("sections should be empty on fresh db")
	}
}

func TestFormatSectionsForLLM(t *testing.T) {
	sections := bulletinSections{
		Identity: []memorySnippet{
			{Type: "identity", Title: "Core", Content: "I am Vera", Importance: 0.95},
		},
		Relationship: []memorySnippet{
			{Type: "relationship", Title: "Mike", Content: "Builder and thinker", Importance: 0.90},
		},
	}

	output := formatSectionsForLLM(sections)

	if len(output) == 0 {
		t.Fatal("formatted output should not be empty")
	}
	for _, want := range []string{"## Identity", "## Relationship", "Core", "Mike"} {
		if !contains(output, want) {
			t.Errorf("output missing %q", want)
		}
	}
}

func TestFormatSectionsContentTruncation(t *testing.T) {
	long := ""
	for i := 0; i < 200; i++ {
		long += "x"
	}

	sections := bulletinSections{
		Identity: []memorySnippet{
			{Type: "identity", Title: "Long", Content: long, Importance: 0.9},
		},
	}

	output := formatSectionsForLLM(sections)
	if !contains(output, "...") {
		t.Error("long content should be truncated with ...")
	}
}

func TestLoadHybridFiltersByAllowedTypes(t *testing.T) {
	d := testDB(t)

	seedMemory(t, d, "insight", "Useful insight", "alpha context", 0.9)
	seedMemory(t, d, "pattern", "Pattern note", "alpha context", 0.9)

	insights, err := d.ListByType("insight", 10)
	if err != nil {
		t.Fatalf("list insight: %v", err)
	}
	patterns, err := d.ListByType("pattern", 10)
	if err != nil {
		t.Fatalf("list pattern: %v", err)
	}

	if len(insights) != 1 || len(patterns) != 1 {
		t.Fatalf("seed data mismatch: insights=%d patterns=%d", len(insights), len(patterns))
	}

	if err := d.UpsertEmbedding(insights[0].ID, "test-model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert insight embedding: %v", err)
	}
	if err := d.UpsertEmbedding(patterns[0].ID, "test-model", []float32{1, 0}); err != nil {
		t.Fatalf("upsert pattern embedding: %v", err)
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/tags" && r.Method == http.MethodGet:
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/api/embed" && r.Method == http.MethodPost:
			resp := struct {
				Embeddings [][]float64 `json:"embeddings"`
				Model      string      `json:"model"`
			}{
				Embeddings: [][]float64{{1, 0}},
				Model:      "test-model",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	embedClient := embed.NewClient(config.EmbeddingConfig{
		BaseURL:    server.URL,
		Model:      "test-model",
		Dimensions: 2,
	})

	var got []memorySnippet
	if err := loadHybrid(context.Background(), d, embedClient, "alpha", &got, 10, map[string]struct{}{"insight": {}}); err != nil {
		t.Fatalf("loadHybrid: %v", err)
	}
	if len(got) == 0 {
		t.Fatal("expected at least one filtered hybrid result")
	}
	for _, item := range got {
		if item.Type != "insight" {
			t.Fatalf("expected only insight results, got type %q", item.Type)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestBulletinOutputPathResolves(t *testing.T) {
	abs, err := filepath.Abs("./testdata/MEMORY.md")
	if err != nil {
		t.Fatalf("resolve path: %v", err)
	}
	dir := filepath.Dir(abs)
	if _, err := os.Stat(dir); err != nil {
		t.Skipf("parent dir %s does not exist (expected in CI): %v", dir, err)
	}
}
