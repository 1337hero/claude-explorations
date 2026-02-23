package cortex

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"vera-cortex/config"
	veradb "vera-cortex/db"
)

func TestRunEmbedReembedsWhenModelDiffers(t *testing.T) {
	d := testDB(t)

	if err := d.InsertMemory(veradb.Memory{
		ID:         "m1",
		Type:       "insight",
		Title:      "Title",
		Content:    "Content",
		Importance: 0.8,
		Source:     "test",
	}); err != nil {
		t.Fatalf("insert memory: %v", err)
	}
	if err := d.UpsertEmbedding("m1", "old-model", []float32{0.1, 0.9}); err != nil {
		t.Fatalf("upsert old embedding: %v", err)
	}

	var embedCalls int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api/tags" && r.Method == http.MethodGet:
			w.WriteHeader(http.StatusOK)
		case r.URL.Path == "/api/embed" && r.Method == http.MethodPost:
			atomic.AddInt32(&embedCalls, 1)
			resp := struct {
				Embeddings [][]float64 `json:"embeddings"`
				Model      string      `json:"model"`
			}{
				Embeddings: [][]float64{{1, 0}},
				Model:      "new-model",
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(resp)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	cfg := &config.Config{
		Embedding: config.EmbeddingConfig{
			Provider:   "ollama",
			BaseURL:    server.URL,
			Model:      "new-model",
			Dimensions: 2,
		},
	}

	if err := RunEmbed(context.Background(), d, cfg); err != nil {
		t.Fatalf("run embed: %v", err)
	}

	if atomic.LoadInt32(&embedCalls) == 0 {
		t.Fatal("expected embed endpoint to be called for model mismatch")
	}

	models, err := d.ListEmbeddingModels()
	if err != nil {
		t.Fatalf("list embedding models: %v", err)
	}
	if got := models["m1"]; got != "new-model" {
		t.Fatalf("expected model to be updated to new-model, got %q", got)
	}
}
