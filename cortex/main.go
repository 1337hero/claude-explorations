package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"vera-cortex/config"
	"vera-cortex/cortex"
	veradb "vera-cortex/db"
	"vera-cortex/embed"
	"vera-cortex/migrate"

	"github.com/google/uuid"
)

const usage = `Usage: vera-cortex <command> [flags]

Commands:
  run          Full maintenance pass: consolidate -> decay -> prune -> reindex -> bulletin
  bulletin     Generate MEMORY.md bulletin only
  consolidate  Find and merge duplicate memories
  decay        Apply importance decay to non-exempt memories
  prune        Delete suppressed memories (>30d, no active edges)
  reindex      Compute centrality scores
  migrate      Import markdown memories from migration-guide.md
  embed        Generate and store embeddings for all memories
  session      Log a session to the brain
    add        vera-cortex session add --summary "..." --date YYYY-MM-DD [--emotion "..."] [--intensity N] [--insight "..."] [--thread "..."]

Global flags:
  --config <path>    Path to config.yaml (default: ./config.yaml)
  --db <path>        Override db_path from config`

func main() {
	if len(os.Args) < 2 {
		fmt.Println(usage)
		os.Exit(0)
	}

	cmd := os.Args[1]
	if cmd == "--help" || cmd == "-h" || cmd == "help" {
		fmt.Println(usage)
		os.Exit(0)
	}

	switch cmd {
	case "run":
		runCmd(os.Args[2:])
	case "bulletin":
		bulletinCmd(os.Args[2:])
	case "consolidate":
		consolidateCmd(os.Args[2:])
	case "decay":
		decayCmd(os.Args[2:])
	case "prune":
		pruneCmd(os.Args[2:])
	case "reindex":
		reindexCmd(os.Args[2:])
	case "migrate":
		migrateCmd(os.Args[2:])
	case "embed":
		embedCmd(os.Args[2:])
	case "session":
		sessionCmd(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		fmt.Println(usage)
		os.Exit(1)
	}
}

type globalFlags struct {
	configPath string
	dbPath     string
}

func addGlobalFlags(fs *flag.FlagSet) *globalFlags {
	g := &globalFlags{}
	fs.StringVar(&g.configPath, "config", "./config.yaml", "path to config.yaml")
	fs.StringVar(&g.dbPath, "db", "", "override db_path from config")
	return g
}

func openFromFlags(g *globalFlags) (*config.Config, *veradb.DB) {
	cfg, err := config.Load(g.configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if g.dbPath != "" {
		cfg.DBPath = g.dbPath
	}
	d, err := veradb.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	return cfg, d
}

func runCmd(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	g := addGlobalFlags(fs)
	fs.Parse(args)

	cfg, d := openFromFlags(g)
	defer d.Close()

	if err := cortex.RunAll(context.Background(), d, cfg); err != nil {
		log.Fatalf("run: %v", err)
	}
}

func bulletinCmd(args []string) {
	fs := flag.NewFlagSet("bulletin", flag.ExitOnError)
	g := addGlobalFlags(fs)
	fs.Parse(args)

	cfg, d := openFromFlags(g)
	defer d.Close()

	if err := cortex.RunBulletin(context.Background(), d, cfg); err != nil {
		log.Fatalf("bulletin: %v", err)
	}
}

func consolidateCmd(args []string) {
	fs := flag.NewFlagSet("consolidate", flag.ExitOnError)
	g := addGlobalFlags(fs)
	fs.Parse(args)

	cfg, d := openFromFlags(g)
	defer d.Close()

	if err := cortex.RunConsolidate(context.Background(), d, cfg); err != nil {
		log.Fatalf("consolidate: %v", err)
	}
}

func decayCmd(args []string) {
	fs := flag.NewFlagSet("decay", flag.ExitOnError)
	g := addGlobalFlags(fs)
	fs.Parse(args)

	cfg, d := openFromFlags(g)
	defer d.Close()

	if err := cortex.RunDecay(context.Background(), d, cfg); err != nil {
		log.Fatalf("decay: %v", err)
	}
}

func pruneCmd(args []string) {
	fs := flag.NewFlagSet("prune", flag.ExitOnError)
	g := addGlobalFlags(fs)
	fs.Parse(args)

	cfg, d := openFromFlags(g)
	defer d.Close()

	if err := cortex.RunPrune(context.Background(), d, cfg); err != nil {
		log.Fatalf("prune: %v", err)
	}
}

func reindexCmd(args []string) {
	fs := flag.NewFlagSet("reindex", flag.ExitOnError)
	g := addGlobalFlags(fs)
	fs.Parse(args)

	cfg, d := openFromFlags(g)
	defer d.Close()

	if err := cortex.RunReindex(context.Background(), d, cfg); err != nil {
		log.Fatalf("reindex: %v", err)
	}
}

func migrateCmd(args []string) {
	fs := flag.NewFlagSet("migrate", flag.ExitOnError)
	g := addGlobalFlags(fs)
	veraRoot := fs.String("vera-root", "", "path to ~/Vera directory (required)")
	dryRun := fs.Bool("dry-run", false, "print what would be imported without writing to db")
	fs.Parse(args)

	if *veraRoot == "" {
		fmt.Fprintln(os.Stderr, "error: --vera-root is required")
		os.Exit(1)
	}

	cfg, err := config.Load(g.configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	dbPath := cfg.DBPath
	if g.dbPath != "" {
		dbPath = g.dbPath
	}

	report, err := migrate.Run(*veraRoot, dbPath, *dryRun)
	if err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if *dryRun {
		fmt.Printf("Dry run complete: %d memories, %d edges\n", report.MemoriesInserted, report.EdgesCreated)
	} else {
		fmt.Printf("Migration complete: %d memories inserted, %d edges created, %d duplicates skipped\n",
			report.MemoriesInserted, report.EdgesCreated, report.SkippedDuplicates)
		for t, n := range report.ByType {
			fmt.Printf("  %s: %d\n", t, n)
		}
	}
}

func embedCmd(args []string) {
	fs := flag.NewFlagSet("embed", flag.ExitOnError)
	g := addGlobalFlags(fs)
	fs.Parse(args)

	cfg, d := openFromFlags(g)
	defer d.Close()

	if err := cortex.RunEmbed(context.Background(), d, cfg); err != nil {
		log.Fatalf("embed: %v", err)
	}
}

func sessionCmd(args []string) {
	if len(args) < 1 || args[0] != "add" {
		fmt.Fprintln(os.Stderr, "usage: vera-cortex session add --summary \"...\" --date YYYY-MM-DD [--insight \"...\"] [--thread \"...\"]")
		os.Exit(1)
	}

	fs := flag.NewFlagSet("session add", flag.ExitOnError)
	g := addGlobalFlags(fs)
	summary := fs.String("summary", "", "session summary (required)")
	date := fs.String("date", time.Now().Format("2006-01-02"), "session date YYYY-MM-DD")
	emotion := fs.String("emotion", "", "emotional tone (joy, grief, tension, breakthrough, tenderness, frustration, wonder, quiet, playful)")
	intensity := fs.Int("intensity", 0, "emotional intensity 1-5 (0=untagged)")
	var insights multiFlag
	var threads multiFlag
	fs.Var(&insights, "insight", "insight to record (repeatable)")
	fs.Var(&threads, "thread", "thread to record (repeatable)")
	fs.Parse(args[1:])

	if *summary == "" {
		fmt.Fprintln(os.Stderr, "error: --summary is required")
		os.Exit(1)
	}
	if *intensity < 0 || *intensity > 5 {
		fmt.Fprintln(os.Stderr, "error: --intensity must be 0-5")
		os.Exit(1)
	}
	validEmotions := map[string]bool{
		"": true, "joy": true, "grief": true, "tension": true, "breakthrough": true,
		"tenderness": true, "frustration": true, "wonder": true, "quiet": true, "playful": true,
	}
	if !validEmotions[*emotion] {
		fmt.Fprintf(os.Stderr, "error: --emotion must be one of: joy, grief, tension, breakthrough, tenderness, frustration, wonder, quiet, playful\n")
		os.Exit(1)
	}

	cfg, d := openFromFlags(g)
	defer d.Close()

	if err := d.InsertSession(veradb.Session{
		Date:      *date,
		Summary:   *summary,
		Emotion:   *emotion,
		Intensity: *intensity,
	}); err != nil {
		log.Fatalf("insert session: %v", err)
	}
	log.Printf("session: logged for %s", *date)

	embedCli := embed.NewClient(cfg.Embedding)
	hasEmbedding := false
	if cfg.Embedding.Provider != "none" {
		if embedCli.Available(context.Background()) {
			hasEmbedding = true
		} else {
			log.Printf("session: embedding provider unavailable; continuing without embeddings")
		}
	}

	for _, insight := range insights {
		m := veradb.Memory{
			ID:         uuid.NewString(),
			Type:       "insight",
			Content:    insight,
			Title:      truncTitle(insight),
			Importance: 0.80,
			Source:     "session",
			Emotion:    *emotion,
			Intensity:  *intensity,
		}
		if err := d.InsertMemory(m); err != nil {
			log.Fatalf("insert insight: %v", err)
		}
		log.Printf("session: recorded insight")

		if hasEmbedding {
			vec, err := embedCli.Embed(context.Background(), m.Title+" "+m.Content)
			if err != nil {
				log.Printf("session: failed to embed insight: %v", err)
				continue
			}
			if err := d.UpsertEmbedding(m.ID, cfg.Embedding.Model, vec); err != nil {
				log.Printf("session: failed to upsert embedding: %v", err)
			}
		}
	}

	for _, thread := range threads {
		m := veradb.Memory{
			ID:         uuid.NewString(),
			Type:       "thread",
			Content:    thread,
			Title:      truncTitle(thread),
			Importance: 0.75,
			Source:     "session",
			Emotion:    *emotion,
			Intensity:  *intensity,
		}
		if err := d.InsertMemory(m); err != nil {
			log.Fatalf("insert thread: %v", err)
		}
		log.Printf("session: recorded thread")

		if hasEmbedding {
			vec, err := embedCli.Embed(context.Background(), m.Title+" "+m.Content)
			if err != nil {
				log.Printf("session: failed to embed thread: %v", err)
				continue
			}
			if err := d.UpsertEmbedding(m.ID, cfg.Embedding.Model, vec); err != nil {
				log.Printf("session: failed to upsert embedding: %v", err)
			}
		}
	}
}

type multiFlag []string

func (f *multiFlag) String() string { return strings.Join(*f, ", ") }
func (f *multiFlag) Set(val string) error {
	*f = append(*f, val)
	return nil
}

func truncTitle(s string) string {
	if len(s) <= 80 {
		return s
	}
	return s[:77] + "..."
}
