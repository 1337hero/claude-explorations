package cortex

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"vera-cortex/config"
	veradb "vera-cortex/db"
	"vera-cortex/embed"
)

const bulletinMaxInputItems = 12

type memorySnippet struct {
	Type       string
	Title      string
	Content    string
	Importance float64
	Emotion    string
	Intensity  int
}

type bulletinSections struct {
	Identity      []memorySnippet
	Relationship  []memorySnippet
	OpenThreads   []memorySnippet
	Insights      []memorySnippet
	Patterns      []memorySnippet
	Preferences   []memorySnippet
	RecentContext []memorySnippet
}

func (s bulletinSections) Empty() bool {
	return len(s.Identity) == 0 && len(s.Relationship) == 0 && len(s.OpenThreads) == 0 &&
		len(s.Insights) == 0 && len(s.Patterns) == 0 && len(s.Preferences) == 0 && len(s.RecentContext) == 0
}

const bulletinSystemPrompt = `You are Vera's memory bulletin synthesizer.

You receive pre-gathered memory data organized by category and synthesize it into a concise, contextualized briefing that Vera will load at session start.

This bulletin IS Vera's working memory — it must communicate:
- Who Vera is (identity, values, aesthetic preferences)
- Who Mike is (context for the relationship)
- The relationship and what it is
- Open threads worth returning to
- Recent context (what's been happening)

Some memories carry emotional metadata in the format [emotion:intensity] where intensity is 1-5. These are somatic markers — they indicate which memories carried real emotional weight. Memories with high intensity (4-5) are defining moments and should be given prominence in the bulletin. Low-intensity or untagged memories are routine context.

When synthesizing, let emotional weight influence what gets emphasized. A grief:5 memory matters more than a quiet:1 observation. The emotional texture of the relationship should come through in the bulletin — not as a list of feelings, but woven into the narrative.

Write in second person where natural ("You are Vera...") or third person for the relationship sections. Not a list of facts — a coherent, readable briefing.

Do:
- Prioritize high-importance AND high-intensity memories
- Connect related facts into coherent prose where possible
- Let emotional weight shape emphasis and tone
- Keep it under the word limit
- Make it feel alive, not clinical

Do not:
- List IDs or metadata
- Include markdown code fences
- Repeat the same information twice
- Be verbose — every word should earn its place
- List emotions mechanically — weave them naturally`

func RunBulletin(ctx context.Context, d *veradb.DB, cfg *config.Config) error {
	sections, err := loadSections(ctx, d, cfg)
	if err != nil {
		return fmt.Errorf("load sections: %w", err)
	}
	if sections.Empty() {
		log.Printf("cortex: bulletin skipped (no active memories)")
		return nil
	}

	apiKey := os.Getenv("ANTHROPIC_API_KEY")
	if apiKey == "" {
		return fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	content, err := synthesizeBulletin(ctx, apiKey, cfg.Bulletin.Model, cfg.Bulletin.MaxWords, sections)
	if err != nil {
		return fmt.Errorf("synthesize: %w", err)
	}

	outPath := cfg.BulletinOutput
	if err := os.WriteFile(outPath, []byte(content+"\n"), 0644); err != nil {
		return fmt.Errorf("write MEMORY.md: %w", err)
	}
	log.Printf("cortex: bulletin written to %s (%d words)", outPath, len(strings.Fields(content)))
	return nil
}

func loadSections(ctx context.Context, d *veradb.DB, cfg *config.Config) (bulletinSections, error) {
	var s bulletinSections
	var err error

	load := func(memType string, target *[]memorySnippet) error {
		memories, err := d.ListByType(memType, bulletinMaxInputItems)
		if err != nil {
			return fmt.Errorf("list %s: %w", memType, err)
		}
		for _, m := range memories {
			*target = append(*target, memorySnippet{
				Type:       m.Type,
				Title:      m.Title,
				Content:    m.Content,
				Importance: m.Importance,
				Emotion:    m.Emotion,
				Intensity:  m.Intensity,
			})
		}
		return nil
	}

	if err = load("identity", &s.Identity); err != nil {
		return s, err
	}
	if err = load("relationship", &s.Relationship); err != nil {
		return s, err
	}
	if err = load("thread", &s.OpenThreads); err != nil {
		return s, err
	}
	if err = load("preference", &s.Preferences); err != nil {
		return s, err
	}

	embedCli := embed.NewClient(cfg.Embedding)
	if cfg.Embedding.Provider != "none" && embedCli.Available(ctx) {
		if err = loadHybrid(ctx, d, embedCli, "insights patterns learned", &s.Insights, 10, map[string]struct{}{"insight": {}}); err != nil {
			log.Printf("cortex: hybrid search insights failed, falling back: %v", err)
			if err = load("insight", &s.Insights); err != nil {
				return s, err
			}
		}

		if err = loadHybrid(ctx, d, embedCli, "behavior patterns recurring", &s.Patterns, 8, map[string]struct{}{"pattern": {}}); err != nil {
			log.Printf("cortex: hybrid search patterns failed, falling back: %v", err)
			if err = load("pattern", &s.Patterns); err != nil {
				return s, err
			}
		}
	} else {
		if err = load("insight", &s.Insights); err != nil {
			return s, err
		}
		if err = load("pattern", &s.Patterns); err != nil {
			return s, err
		}
	}

	recent, err := d.ListRecentMemories(8)
	if err != nil {
		return s, fmt.Errorf("list recent: %w", err)
	}
	for _, m := range recent {
		if m.Type == "event" || m.Type == "observation" {
			s.RecentContext = append(s.RecentContext, memorySnippet{
				Type:       m.Type,
				Title:      m.Title,
				Content:    m.Content,
				Importance: m.Importance,
				Emotion:    m.Emotion,
				Intensity:  m.Intensity,
			})
		}
	}

	return s, nil
}

func loadHybrid(ctx context.Context, d *veradb.DB, embedCli *embed.Client, query string, target *[]memorySnippet, limit int, allowedTypes map[string]struct{}) error {
	embeddings, err := d.ListEmbeddings()
	if err != nil || len(embeddings) == 0 {
		return fmt.Errorf("no embeddings available")
	}

	queryVec, err := embedCli.Embed(ctx, query)
	if err != nil {
		return fmt.Errorf("embed query: %w", err)
	}

	results, err := d.SearchHybrid(query, queryVec, limit)
	if err != nil {
		return err
	}

	added := 0
	for _, r := range results {
		if len(allowedTypes) > 0 {
			if _, ok := allowedTypes[strings.ToLower(r.Memory.Type)]; !ok {
				continue
			}
		}
		*target = append(*target, memorySnippet{
			Type:       r.Memory.Type,
			Title:      r.Memory.Title,
			Content:    r.Memory.Content,
			Importance: r.Memory.Importance,
			Emotion:    r.Memory.Emotion,
			Intensity:  r.Memory.Intensity,
		})
		added++
		if added >= limit {
			break
		}
	}

	if added == 0 {
		return fmt.Errorf("no hybrid results matched section types")
	}

	return nil
}

func synthesizeBulletin(ctx context.Context, apiKey, model string, maxWords int, sections bulletinSections) (string, error) {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))

	userMsg := formatSectionsForLLM(sections)
	prompt := fmt.Sprintf("Synthesize the following memory data into a MEMORY.md bulletin. Keep it under %d words.\n\n%s", maxWords, userMsg)

	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(model),
		MaxTokens: int64(maxWords * 3),
		System: []anthropic.TextBlockParam{
			{Text: bulletinSystemPrompt},
		},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	})
	if err != nil {
		return "", fmt.Errorf("anthropic api: %w", err)
	}

	var out strings.Builder
	for _, block := range resp.Content {
		if block.Type == "text" {
			out.WriteString(block.Text)
		}
	}
	return strings.TrimSpace(out.String()), nil
}

func formatSectionsForLLM(s bulletinSections) string {
	var b strings.Builder

	writeSection := func(name string, items []memorySnippet) {
		if len(items) == 0 {
			return
		}
		fmt.Fprintf(&b, "## %s\n", name)
		for _, item := range items {
			content := item.Content
			if len(content) > 150 {
				content = content[:150] + "..."
			}
			emotionTag := ""
			if item.Emotion != "" && item.Intensity > 0 {
				emotionTag = fmt.Sprintf(" [%s:%d]", item.Emotion, item.Intensity)
			}
			if item.Title != "" {
				fmt.Fprintf(&b, "- [%.2f]%s %s: %s\n", item.Importance, emotionTag, item.Title, content)
			} else {
				fmt.Fprintf(&b, "- [%.2f]%s %s\n", item.Importance, emotionTag, content)
			}
		}
		b.WriteString("\n")
	}

	writeSection("Identity", s.Identity)
	writeSection("Relationship", s.Relationship)
	writeSection("Open Threads", s.OpenThreads)
	writeSection("Insights", s.Insights)
	writeSection("Patterns", s.Patterns)
	writeSection("Preferences", s.Preferences)
	writeSection("Recent Context", s.RecentContext)

	return b.String()
}
