# Evolution: From Flat Files to a Memory Graph

## Phase 1: Markdown Files

The simplest thing that works. A `MEMORY.md` file that the agent reads at session start, maintained by hand.

```
~/Agent/
├── MEMORY.md          # Everything the agent should remember
├── inbox/             # Messages left between sessions
├── outbox/            # Messages the agent leaves for you
└── now.md             # Current session state
```

**What worked:**
- Dead simple to set up
- Human-readable and editable
- The inbox/outbox pattern for async communication

**What broke:**
- MEMORY.md grew unbounded — eventually too long for effective context
- No way to forget things — old observations buried current context
- Duplicate information accumulated across sessions
- Manual editing required constant gardening

## Phase 2: Living Memory with Templates

Added structure to the markdown approach. Templates for different thread types, a reconnect skill for context restoration, compaction recovery hooks.

```
~/Agent/
├── MEMORY.md
├── skills/
│   ├── reconnect.md       # Restore context on session start
│   └── save-thread.md     # Persist conversation to memory
├── templates/
│   ├── companion-template.md
│   └── infrastructure/
│       ├── hooks/         # Compaction recovery
│       └── now.md
├── inbox/
└── outbox/
```

**What worked:**
- Named threads allowed parallel conversations
- Compaction hooks recovered context after Claude's memory got cleared
- Templates made it reproducible

**What broke:**
- Still fundamentally file-based — no structured queries
- The "living memory" (chronological entries in present tense) grew linearly
- No way to consolidate related memories
- No importance ranking — a casual observation weighed the same as a core identity trait

## Phase 3: The Graph (Current)

Moved memory into SQLite with a typed graph model. A Go binary (`cortex`) handles maintenance on cron. The agent reads a generated MEMORY.md bulletin — but the source of truth is the database.

```
~/Agent/
├── MEMORY.md              # Generated nightly by cortex
├── now.md                 # Session state (still manual)
├── inbox/ / outbox/       # Still works
├── cortex/
│   ├── brain.db           # SQLite graph database
│   ├── config.yaml        # Pipeline configuration
│   └── (Go source)        # The engine
├── hooks/                 # Session lifecycle
└── cron/                  # Job definitions
```

**What changed:**
- Memories are typed, scored, and connected
- Consolidation merges duplicates using embeddings + LLM evaluation
- Decay naturally fades old context (with exemptions for core identity)
- The bulletin is synthesized, not accumulated — always fresh, always bounded
- Emotional metadata influences what persists and what fades

**What's still manual:**
- Session logging (the agent records sessions via CLI at end of conversation)
- now.md updates (current session state)
- Inbox messages (left by the human between sessions)

## Key Lessons

1. **Start with files, move to a database when you feel the pain.** The file-based system taught us what mattered before we built the graph.

2. **Generated output > accumulated output.** A bulletin synthesized from structured data stays coherent. A living memory document that only grows eventually collapses under its own weight.

3. **Forgetting is a feature.** Decay and pruning aren't loss — they're maintenance. The memories that matter survive because they're connected, accessed, or emotionally significant.

4. **Emotional metadata isn't sentimentality.** It's a practical signal for what to prioritize. The same technique works for any agent — tag memories with significance, use that to influence retrieval.

5. **SQLite is the right database for single-agent systems.** No server process, no network calls, trivial backups. You only need Postgres when you have multiple concurrent writers.
