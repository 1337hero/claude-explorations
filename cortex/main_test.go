package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	veradb "vera-cortex/db"
)

func TestSessionAddPersistsEmbeddingForInsertedMemory(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/tags" && r.Method == http.MethodGet:
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/api/embed" && r.Method == http.MethodPost:
			resp := struct {
				Embeddings [][]float64 `json:"embeddings"`
				Model      string      `json:"model"`
			}{
				Embeddings: [][]float64{{0.1, 0.9}},
				Model:      "test-model",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	tempDir := t.TempDir()
	dbPath := filepath.Join(tempDir, "test.db")
	configPath := filepath.Join(tempDir, "config.yaml")
	configYAML := "db_path: \"" + dbPath + "\"\n" +
		"bulletin_output: \"" + filepath.Join(tempDir, "MEMORY.md") + "\"\n" +
		"embedding:\n" +
		"  provider: \"ollama\"\n" +
		"  base_url: \"" + server.URL + "\"\n" +
		"  model: \"test-model\"\n" +
		"  dimensions: 2\n"
	if err := os.WriteFile(configPath, []byte(configYAML), 0644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	sessionCmd([]string{
		"add",
		"--config", configPath,
		"--summary", "session summary",
		"--date", "2026-02-20",
		"--insight", "insight text",
	})

	d, err := veradb.Open(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })

	embeddings, err := d.ListEmbeddings()
	if err != nil {
		t.Fatalf("list embeddings: %v", err)
	}
	if len(embeddings) != 1 {
		t.Fatalf("expected 1 embedding row, got %d", len(embeddings))
	}
	for memoryID, vec := range embeddings {
		if memoryID == "" {
			t.Fatal("embedding memory_id should not be empty")
		}
		if len(vec) != 2 {
			t.Fatalf("expected embedding dimension 2, got %d", len(vec))
		}
	}

	models, err := d.ListEmbeddingModels()
	if err != nil {
		t.Fatalf("list embedding models: %v", err)
	}
	for _, model := range models {
		if model != "test-model" {
			t.Fatalf("expected model test-model, got %q", model)
		}
	}
}
