package cortex

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"vera-cortex/config"
	veradb "vera-cortex/db"
)

func baseRunConfig(t *testing.T) *config.Config {
	t.Helper()
	return &config.Config{
		BulletinOutput: filepath.Join(t.TempDir(), "MEMORY.md"),
		Bulletin: config.BulletinConfig{
			Model:    "claude-haiku-4-5-20251001",
			MaxWords: 200,
		},
		Tasks: config.TasksConfig{
			Decay: config.DecayConfig{
				Factor:          0.95,
				ExemptTypes:     []string{"identity", "relationship", "thread"},
				ImportanceFloor: 0.1,
				OlderThanDays:   30,
			},
			Prune: config.PruneConfig{
				SuppressedDays: 30,
			},
		},
		Embedding: config.EmbeddingConfig{
			Provider: "none",
		},
	}
}

func TestRunAllReturnsErrorWhenAnyStepFails(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	d := testDB(t)
	cfg := baseRunConfig(t)

	if err := d.InsertMemory(veradb.Memory{
		ID:         "identity-1",
		Type:       "identity",
		Title:      "Core",
		Content:    "I am Vera",
		Importance: 0.9,
		Source:     "test",
	}); err != nil {
		t.Fatalf("insert memory: %v", err)
	}

	err := RunAll(context.Background(), d, cfg)
	if err == nil {
		t.Fatal("expected RunAll to return error when bulletin synthesis fails")
	}
	if !strings.Contains(err.Error(), "bulletin") {
		t.Fatalf("expected error to include failing step name 'bulletin', got: %v", err)
	}
}

func TestRunAllSucceedsWhenNoStepFails(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "")

	d := testDB(t)
	cfg := baseRunConfig(t)

	if err := RunAll(context.Background(), d, cfg); err != nil {
		t.Fatalf("expected RunAll to succeed, got: %v", err)
	}
}
