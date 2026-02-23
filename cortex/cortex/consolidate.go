package cortex

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"unicode"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"vera-cortex/config"
	veradb "vera-cortex/db"
)

func RunConsolidate(ctx context.Context, d *veradb.DB, cfg *config.Config) error {
	lexReport, err := d.ConsolidateMemories()
	if err != nil {
		log.Printf("cortex: lexical consolidation failed: %v", err)
	} else if lexReport.DuplicatesFound > 0 {
		log.Printf("cortex: lexical consolidate groups=%d duplicates=%d suppressed=%d edges=%d",
			lexReport.GroupsFound, lexReport.DuplicatesFound, lexReport.MemoriesSuppressed, lexReport.EdgesCreated)
	}

	candidates, err := d.FindSemanticCandidates(cfg.Embedding.SimilarityThreshold)
	if err != nil {
		log.Printf("cortex: semantic consolidation not available: %v", err)
		candidates = nil
	}

	if len(candidates) == 0 {
		log.Printf("cortex: no semantic candidates found")
		return nil
	}

	report := veradb.ConsolidationReport{}
	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	var client *anthropic.Client
	if apiKey != "" {
		c := anthropic.NewClient(option.WithAPIKey(apiKey))
		client = &c
	} else {
		log.Printf("cortex: ANTHROPIC_API_KEY not set; using heuristic fallback for semantic consolidation decisions")
	}

	for _, pair := range candidates {
		report.SemanticPairsEvaluated++

		if pair.Similarity >= cfg.Embedding.MergeThreshold {
			if err := mergePair(d, pair); err != nil {
				log.Printf("cortex: auto-merge error: %v", err)
				continue
			}
			report.AutoMerged++
			report.MemoriesSuppressed++
			report.EdgesCreated++
			continue
		}

		decision := ""
		if client == nil {
			decision = fallbackDecision(pair)
		} else {
			decision, err = askHaikuForDecision(ctx, client, pair)
			if err != nil {
				log.Printf("cortex: haiku decision error: %v", err)
				decision = fallbackDecision(pair)
			}
		}

		switch decision {
		case "merge":
			if err := mergePair(d, pair); err != nil {
				log.Printf("cortex: model merge error: %v", err)
				continue
			}
			report.ModelMerged++
			report.MemoriesSuppressed++
			report.EdgesCreated++

		case "relate":
			created, err := d.EnsureUndirectedEdge(pair.MemoryA.ID, pair.MemoryB.ID, veradb.RelationRelatedTo, pair.Similarity)
			if err != nil {
				log.Printf("cortex: edge error: %v", err)
				continue
			}
			report.ModelRelated++
			if created {
				report.EdgesCreated++
			}
		}
	}

	log.Printf("cortex: consolidate semantic_pairs=%d auto_merged=%d model_merged=%d model_related=%d suppressed=%d edges=%d",
		report.SemanticPairsEvaluated, report.AutoMerged, report.ModelMerged, report.ModelRelated, report.MemoriesSuppressed, report.EdgesCreated)
	return nil
}

func askHaikuForDecision(ctx context.Context, client *anthropic.Client, pair veradb.ConsolidationPair) (string, error) {
	prompt := fmt.Sprintf(`Two memories may be duplicates or related. Decide their relationship.

Memory A (%.2f similarity):
Title: %s
Content: %s

Memory B:
Title: %s
Content: %s

Respond with ONLY one word: "merge" "relate" or "keep"`, pair.Similarity, pair.MemoryA.Title, pair.MemoryA.Content[:minInt(100, len(pair.MemoryA.Content))], pair.MemoryB.Title, pair.MemoryB.Content[:minInt(100, len(pair.MemoryB.Content))])

	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model("claude-haiku-4-5-20251001"),
		MaxTokens: int64(10),
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return "", err
	}

	if len(resp.Content) == 0 {
		return "keep", nil
	}

	text := resp.Content[0].Text
	text = strings.TrimSpace(strings.ToLower(text))
	if strings.Contains(text, "merge") {
		return "merge", nil
	}
	if strings.Contains(text, "relate") {
		return "relate", nil
	}
	return "keep", nil
}

func mergePair(d *veradb.DB, pair veradb.ConsolidationPair) error {
	older, newer := olderAndNewer(pair)
	if err := d.SuppressMemory(older.ID); err != nil {
		return err
	}
	return d.InsertEdge(veradb.Edge{
		FromID:   newer.ID,
		ToID:     older.ID,
		Relation: veradb.RelationUpdates,
		Weight:   pair.Similarity,
	})
}

func olderAndNewer(pair veradb.ConsolidationPair) (older veradb.Memory, newer veradb.Memory) {
	a, b := pair.MemoryA, pair.MemoryB

	if a.CreatedAt != "" && b.CreatedAt != "" {
		if a.CreatedAt < b.CreatedAt {
			return a, b
		}
		if b.CreatedAt < a.CreatedAt {
			return b, a
		}
	}

	if a.ID <= b.ID {
		return a, b
	}
	return b, a
}

func fallbackDecision(pair veradb.ConsolidationPair) string {
	if pair.Similarity >= 0.90 {
		return "relate"
	}

	tokensA := decisionTokens(pair.MemoryA.Title + " " + pair.MemoryA.Content)
	tokensB := decisionTokens(pair.MemoryB.Title + " " + pair.MemoryB.Content)
	if jaccardSimilarity(tokensA, tokensB) >= 0.15 {
		return "relate"
	}
	return "keep"
}

func decisionTokens(text string) map[string]struct{} {
	clean := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) {
			return unicode.ToLower(r)
		}
		return ' '
	}, text)

	out := make(map[string]struct{})
	for _, tok := range strings.Fields(clean) {
		if len(tok) < 3 {
			continue
		}
		out[tok] = struct{}{}
	}
	return out
}

func jaccardSimilarity(a, b map[string]struct{}) float64 {
	if len(a) == 0 && len(b) == 0 {
		return 0
	}
	intersection := 0
	union := make(map[string]struct{}, len(a)+len(b))
	for k := range a {
		union[k] = struct{}{}
	}
	for k := range b {
		if _, ok := a[k]; ok {
			intersection++
		}
		union[k] = struct{}{}
	}
	return float64(intersection) / float64(len(union))
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
