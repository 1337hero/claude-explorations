package migrate

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"

	veradb "vera-cortex/db"
)

type MigrationReport struct {
	MemoriesInserted  int
	EdgesCreated      int
	SkippedDuplicates int
	SkippedEdges      int
	Rejected          int
	ByType            map[string]int
}

type memoryRecord struct {
	Title      string  `yaml:"title"`
	Content    string  `yaml:"content"`
	Type       string  `yaml:"type"`
	Importance float64 `yaml:"importance"`
	SourceFile string  `yaml:"source_file"`
	Notes      string  `yaml:"notes"`
}

type edgeDeclaration struct {
	From     string `yaml:"from"`
	To       string `yaml:"to"`
	Relation string `yaml:"relation"`
}

type rejectItem struct {
	Item   string `yaml:"item"`
	Reason string `yaml:"reason"`
}

type memoriesBlock struct {
	Memories []memoryRecord `yaml:"memories"`
}

type edgesBlock struct {
	Edges []edgeDeclaration `yaml:"edges"`
}

type rejectsBlock struct {
	Rejects []rejectItem `yaml:"rejects"`
}

var relationWeights = map[string]float64{
	"Supports":    1.0,
	"Deepens":     1.4,
	"Updates":     1.2,
	"Contradicts": 0.5,
	"RelatedTo":   0.9,
}

var yamlBlockRe = regexp.MustCompile("(?s)```ya?ml\\s*\\n(.*?)```")

func Run(veraRoot, dbPath string, dryRun bool) (MigrationReport, error) {
	report := MigrationReport{ByType: make(map[string]int)}

	guidePath := filepath.Join(veraRoot, "migration-guide.md")
	guideBytes, err := os.ReadFile(guidePath)
	if err != nil {
		return report, fmt.Errorf("read migration-guide.md: %w", err)
	}

	memories, edges, rejectCount := parseGuide(guideBytes)
	report.Rejected = rejectCount

	selfFiles := []struct {
		rel        string
		memType    string
		importance float64
	}{
		{"self/identity.md", "identity", 1.0},
		{"self/values.md", "identity", 0.90},
		{"self/preferences.md", "preference", 0.70},
		{"self/becoming.md", "insight", 0.85},
		{"self/reflections.md", "insight", 0.80},
		{"self/aesthetics.md", "insight", 0.85},
	}

	knownTitles := make(map[string]bool)
	for _, m := range memories {
		knownTitles[m.Title] = true
	}

	for _, sf := range selfFiles {
		path := filepath.Join(veraRoot, sf.rel)
		sections := parseSections(path)
		for _, s := range sections {
			if knownTitles[s.title] {
				continue
			}
			knownTitles[s.title] = true
			memories = append(memories, memoryRecord{
				Title:      s.title,
				Content:    truncate(s.content, 500),
				Type:       sf.memType,
				Importance: sf.importance,
				SourceFile: sf.rel,
			})
		}
	}

	dailyLogs := listMarkdown(filepath.Join(veraRoot, "Areas", "memory"), "TEMPLATE.md")
	for _, path := range dailyLogs {
		stem := strings.TrimSuffix(filepath.Base(path), ".md")
		if knownTitles[stem] {
			continue
		}
		knownTitles[stem] = true
		content := firstParagraph(path)
		if content == "" {
			continue
		}
		memories = append(memories, memoryRecord{
			Title:      stem,
			Content:    truncate(content, 500),
			Type:       "event",
			Importance: 0.50,
			SourceFile: "Areas/memory/" + filepath.Base(path),
		})
	}

	sessionFiles := listMarkdown(filepath.Join(veraRoot, "Areas", "sessions"), "")
	for _, path := range sessionFiles {
		stem := strings.TrimSuffix(filepath.Base(path), ".md")
		if knownTitles[stem] {
			continue
		}
		knownTitles[stem] = true
		content := sessionContent(path)
		if content == "" {
			continue
		}
		memories = append(memories, memoryRecord{
			Title:      stem,
			Content:    truncate(content, 500),
			Type:       "event",
			Importance: 0.60,
			SourceFile: "Areas/sessions/" + filepath.Base(path),
		})
	}

	if dryRun {
		printDryRun(memories, edges, report.Rejected)
		for _, m := range memories {
			report.ByType[m.Type]++
		}
		report.MemoriesInserted = len(memories)
		report.EdgesCreated = len(edges)
		return report, nil
	}

	db, err := veradb.Open(dbPath)
	if err != nil {
		return report, fmt.Errorf("open db: %w", err)
	}
	defer db.Close()

	for _, m := range memories {
		existing, err := db.GetMemoryByTitle(m.Title)
		if err != nil {
			log.Printf("  skip (lookup err): %s: %v", m.Title, err)
			continue
		}
		if existing != nil {
			report.SkippedDuplicates++
			continue
		}

		err = db.InsertMemory(veradb.Memory{
			Type:       m.Type,
			Content:    m.Content,
			Title:      m.Title,
			Importance: m.Importance,
			Source:     "migration",
		})
		if err != nil {
			log.Printf("  skip (insert err): %s: %v", m.Title, err)
			continue
		}
		report.MemoriesInserted++
		report.ByType[m.Type]++
	}

	for _, e := range edges {
		fromMem, err := db.GetMemoryByTitle(e.From)
		if err != nil || fromMem == nil {
			if err != nil {
				log.Printf("  edge skip (from lookup err): %q: %v", e.From, err)
			} else {
				log.Printf("  edge skip (from not found): %q", e.From)
			}
			report.SkippedEdges++
			continue
		}
		toMem, err := db.GetMemoryByTitle(e.To)
		if err != nil || toMem == nil {
			if err != nil {
				log.Printf("  edge skip (to lookup err): %q: %v", e.To, err)
			} else {
				log.Printf("  edge skip (to not found): %q", e.To)
			}
			report.SkippedEdges++
			continue
		}

		weight := relationWeights[e.Relation]
		if weight == 0 {
			weight = 1.0
		}

		err = db.InsertEdge(veradb.Edge{
			FromID:   fromMem.ID,
			ToID:     toMem.ID,
			Relation: e.Relation,
			Weight:   weight,
		})
		if err != nil {
			log.Printf("  edge skip (insert err): %q -> %q: %v", e.From, e.To, err)
			report.SkippedEdges++
			continue
		}
		report.EdgesCreated++
	}

	return report, nil
}

func parseGuide(data []byte) ([]memoryRecord, []edgeDeclaration, int) {
	var memories []memoryRecord
	var edges []edgeDeclaration
	rejectCount := 0

	matches := yamlBlockRe.FindAllSubmatch(data, -1)
	for _, match := range matches {
		block := match[1]

		var mb memoriesBlock
		if err := yaml.Unmarshal(block, &mb); err == nil && len(mb.Memories) > 0 {
			memories = append(memories, mb.Memories...)
			continue
		}

		var eb edgesBlock
		if err := yaml.Unmarshal(block, &eb); err == nil && len(eb.Edges) > 0 {
			edges = append(edges, eb.Edges...)
			continue
		}

		var rb rejectsBlock
		if err := yaml.Unmarshal(block, &rb); err == nil && len(rb.Rejects) > 0 {
			rejectCount += len(rb.Rejects)
			continue
		}
	}

	return memories, edges, rejectCount
}

type section struct {
	title   string
	content string
}

func parseSections(path string) []section {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Printf("  skip file (read err): %s: %v", path, err)
		return nil
	}

	lines := strings.Split(string(data), "\n")
	var sections []section
	var current *section
	var contentLines []string

	flush := func() {
		if current == nil {
			return
		}
		text := strings.TrimSpace(strings.Join(contentLines, "\n"))
		if len(text) < 20 {
			current = nil
			contentLines = nil
			return
		}
		current.content = text
		sections = append(sections, *current)
		current = nil
		contentLines = nil
	}

	for _, line := range lines {
		if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "### ") {
			flush()
			title := strings.TrimSpace(strings.TrimLeft(line, "#"))
			current = &section{title: title}
			contentLines = nil
			continue
		}
		if current != nil {
			if strings.HasPrefix(line, "# ") {
				flush()
				continue
			}
			contentLines = append(contentLines, line)
		}
	}
	flush()

	for i := range sections {
		if isGenericTitle(sections[i].title) {
			words := strings.Fields(sections[i].content)
			if len(words) > 6 {
				words = words[:6]
			}
			sections[i].title = strings.Join(words, " ")
		}
	}

	return sections
}

func isGenericTitle(title string) bool {
	lower := strings.ToLower(title)
	genericPrefixes := []string{"cycle ", "section ", "part ", "chapter "}
	for _, p := range genericPrefixes {
		if strings.HasPrefix(lower, p) {
			return true
		}
	}
	return false
}

func listMarkdown(dir, exclude string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Printf("  skip dir (read err): %s: %v", dir, err)
		return nil
	}
	var paths []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		if exclude != "" && e.Name() == exclude {
			continue
		}
		paths = append(paths, filepath.Join(dir, e.Name()))
	}
	return paths
}

func firstParagraph(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	var para []string
	inPara := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") || strings.HasPrefix(trimmed, "---") {
			if inPara {
				break
			}
			continue
		}
		if trimmed == "" {
			if inPara {
				break
			}
			continue
		}
		inPara = true
		para = append(para, trimmed)
	}
	return strings.Join(para, " ")
}

func sessionContent(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}

	text := string(data)
	idx := strings.Index(text, "## What Happened")
	if idx >= 0 {
		after := text[idx:]
		lines := strings.Split(after, "\n")
		return extractSentences(lines[1:], 3)
	}

	return firstParagraph(path)
}

func extractSentences(lines []string, max int) string {
	var text []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "##") {
			break
		}
		if trimmed == "" && len(text) > 0 {
			break
		}
		if trimmed != "" {
			text = append(text, trimmed)
		}
	}

	joined := strings.Join(text, " ")
	sentences := splitSentences(joined)
	if len(sentences) > max {
		sentences = sentences[:max]
	}
	return strings.Join(sentences, " ")
}

func splitSentences(text string) []string {
	re := regexp.MustCompile(`[.!?]+\s+`)
	parts := re.Split(text, -1)
	locs := re.FindAllStringIndex(text, -1)

	var sentences []string
	for i, part := range parts {
		if strings.TrimSpace(part) == "" {
			continue
		}
		s := part
		if i < len(locs) {
			s += text[locs[i][0]:locs[i][1]-1]
		}
		sentences = append(sentences, strings.TrimSpace(s))
	}
	return sentences
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen]
}

func printDryRun(memories []memoryRecord, edges []edgeDeclaration, rejectCount int) {
	fmt.Println("=== DRY RUN ===")
	fmt.Println()
	fmt.Printf("%-60s | %-12s | %-4s | %s\n", "TITLE", "TYPE", "IMP", "SOURCE")
	fmt.Println(strings.Repeat("-", 100))
	for _, m := range memories {
		title := m.Title
		if len(title) > 58 {
			title = title[:55] + "..."
		}
		src := m.SourceFile
		if len(src) > 30 {
			src = "..." + src[len(src)-27:]
		}
		fmt.Printf("%-60s | %-12s | %.2f | %s\n", title, m.Type, m.Importance, src)
	}

	fmt.Println()
	fmt.Printf("Memories: %d\n", len(memories))
	fmt.Printf("Edges:    %d\n", len(edges))
	fmt.Printf("Rejects:  %d\n", rejectCount)

	byType := make(map[string]int)
	for _, m := range memories {
		byType[m.Type]++
	}
	fmt.Println()
	fmt.Println("By type:")
	for t, c := range byType {
		fmt.Printf("  %-12s %d\n", t, c)
	}
}
