package embed

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"vera-cortex/config"
)

func TestEmbedClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/embed" && r.Method == "POST" {
			var req struct {
				Model  string        `json:"model"`
				Input  []string      `json:"input"`
				Stream bool          `json:"stream"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}

			resp := struct {
				Embeddings [][]float64 `json:"embeddings"`
				Model      string      `json:"model"`
			}{
				Model: req.Model,
				Embeddings: make([][]float64, len(req.Input)),
			}

			for i := range req.Input {
				emb := make([]float64, 384)
				for j := range emb {
					emb[j] = float64(i+j) / 384.0
				}
				resp.Embeddings[i] = emb
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
		} else if r.URL.Path == "/api/tags" && r.Method == "GET" {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	cfg := config.EmbeddingConfig{
		BaseURL:    server.URL,
		Model:      "test-model",
		Dimensions: 384,
	}

	client := NewClient(cfg)

	t.Run("Embed single text", func(t *testing.T) {
		vec, err := client.Embed(context.Background(), "test")
		if err != nil {
			t.Fatalf("Embed failed: %v", err)
		}
		if len(vec) != 384 {
			t.Errorf("wrong dimension: got %d, want 384", len(vec))
		}
	})

	t.Run("EmbedBatch", func(t *testing.T) {
		vecs, err := client.EmbedBatch(context.Background(), []string{"text1", "text2", "text3"})
		if err != nil {
			t.Fatalf("EmbedBatch failed: %v", err)
		}
		if len(vecs) != 3 {
			t.Errorf("wrong count: got %d, want 3", len(vecs))
		}
		for i, vec := range vecs {
			if len(vec) != 384 {
				t.Errorf("vector %d has wrong dimension: got %d, want 384", i, len(vec))
			}
		}
	})

	t.Run("Available", func(t *testing.T) {
		if !client.Available(context.Background()) {
			t.Error("Available returned false")
		}
	})

	t.Run("Available with dead server", func(t *testing.T) {
		badCfg := config.EmbeddingConfig{
			BaseURL:    "http://127.0.0.1:1",
			Model:      "test",
			Dimensions: 384,
		}
		badClient := NewClient(badCfg)
		if badClient.Available(context.Background()) {
			t.Error("Available should return false for dead server")
		}
	})
}

func TestEmbedDimensionMismatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := struct {
			Embeddings [][]float64 `json:"embeddings"`
		}{
			Embeddings: [][]float64{{1, 2, 3}},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer server.Close()

	cfg := config.EmbeddingConfig{
		BaseURL:    server.URL,
		Model:      "test",
		Dimensions: 384,
	}
	client := NewClient(cfg)

	_, err := client.Embed(context.Background(), "test")
	if err == nil {
		t.Error("should error on dimension mismatch")
	}
	if err != nil && fmt.Sprintf("%v", err) != "dimension mismatch: got 3, expected 384" {
		t.Errorf("wrong error: %v", err)
	}
}
