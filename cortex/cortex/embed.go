package cortex

import (
	"context"
	"fmt"
	"log"

	"vera-cortex/config"
	"vera-cortex/db"
	"vera-cortex/embed"
)

func RunEmbed(ctx context.Context, d *db.DB, cfg *config.Config) error {
	if cfg.Embedding.Provider == "none" {
		log.Printf("cortex: embedding disabled (provider=none)")
		return nil
	}

	embedCli := embed.NewClient(cfg.Embedding)

	if !embedCli.Available(ctx) {
		log.Printf("cortex: embedding provider unavailable, skipping embed")
		return nil
	}

	memories, err := d.ListAllActive()
	if err != nil {
		return fmt.Errorf("list all active: %w", err)
	}

	if len(memories) == 0 {
		log.Printf("cortex: no active memories to embed")
		return nil
	}

	existingModels, err := d.ListEmbeddingModels()
	if err != nil {
		return fmt.Errorf("list existing embedding models: %w", err)
	}

	toEmbed := make([]struct {
		idx    int
		memory db.Memory
	}, 0)

	for i, mem := range memories {
		if model, exists := existingModels[mem.ID]; !exists || model != cfg.Embedding.Model {
			toEmbed = append(toEmbed, struct {
				idx    int
				memory db.Memory
			}{i, mem})
		}
	}

	if len(toEmbed) == 0 {
		log.Printf("cortex: all %d memories already embedded", len(memories))
		return nil
	}

	log.Printf("cortex: embedding %d memories (using %s model)", len(toEmbed), cfg.Embedding.Model)

	batchSize := 50
	for i := 0; i < len(toEmbed); i += batchSize {
		end := i + batchSize
		if end > len(toEmbed) {
			end = len(toEmbed)
		}

		batch := toEmbed[i:end]
		texts := make([]string, len(batch))
		for j, item := range batch {
			texts[j] = item.memory.Title + " " + item.memory.Content
		}

		embeddings, err := embedCli.EmbedBatch(ctx, texts)
		if err != nil {
			log.Printf("cortex: embedding batch error: %v (skipping batch)", err)
			continue
		}

		for j, embedding := range embeddings {
			memID := batch[j].memory.ID
			if err := d.UpsertEmbedding(memID, cfg.Embedding.Model, embedding); err != nil {
				log.Printf("cortex: upsert embedding error for %s: %v", memID, err)
				continue
			}
		}

		log.Printf("cortex: embedded %d/%d memories", i+len(batch), len(toEmbed))
	}

	log.Printf("cortex: embedding complete (embedded %d memories)", len(toEmbed))
	return nil
}
