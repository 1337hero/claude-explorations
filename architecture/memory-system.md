# Memory System Architecture

## The Problem

Every Claude Code session starts fresh. For ongoing work — whether that's a persistent agent, a companion, or a long-running project — this means context is rebuilt from scratch every time. File-based memory (markdown files, MEMORY.md) works initially but hits walls:

- **No decay**: Old memories accumulate forever, drowning signal in noise
- **No consolidation**: Duplicate or overlapping memories pile up
- **No semantic search**: Finding relevant context requires exact keyword matches
- **No prioritization**: A passing observation weighs the same as a core identity trait
- **Manual maintenance**: Someone has to edit the files by hand

## The Solution: A Memory Graph

The cortex engine stores memories in a SQLite graph database with five maintenance operations that run on cron:

```
consolidate → decay → prune → reindex → bulletin
```

### Data Model

**Memories** are typed nodes with importance scores and emotional metadata:

```sql
memories (
  id, type, content, title,
  importance,           -- 0.0 to 1.0, decays over time
  source,               -- where it came from (session, migration, cli)
  emotion,              -- somatic marker (joy, grief, tension, breakthrough, ...)
  intensity,            -- 1-5 emotional weight
  created_at, updated_at, accessed_at, access_count,
  archived, suppressed_at
)
```

Memory types: `identity`, `relationship`, `insight`, `pattern`, `thread`, `preference`, `event`, `observation`

**Edges** connect related memories:

```sql
edges (
  id, from_id, to_id,
  relation,             -- updates, related_to, contradicts, supports
  weight,               -- connection strength
  created_at
)
```

**Sessions** log conversations with emotional tone:

```sql
sessions (id, date, summary, emotion, intensity, created_at)
```

### The Pipeline

**1. Consolidate** — Find semantically similar memories using embeddings (all-MiniLM via Ollama). Pairs above `merge_threshold` (0.95) auto-merge. Pairs above `similarity_threshold` (0.85) get evaluated by Haiku: merge, relate, or keep. This prevents the same insight from appearing 12 times in slightly different words.

**2. Decay** — Reduce importance scores on older memories by a configurable factor (0.95 per run). Exempt types that should never fade: `identity`, `relationship`, `thread`. Memories with high emotional intensity (>= 4) are also exempt — the things that hit hardest stick longest. This mirrors how human memory works.

**3. Prune** — Delete memories that have been suppressed for more than 30 days and have no active edge connections. Suppressed memories are those that lost a merge — the older duplicate gets suppressed, the newer one carries forward.

**4. Reindex** — Compute centrality scores for the memory graph. Memories with more connections rank higher. This surfaces the nodes that are structurally important to the knowledge base.

**5. Bulletin** — Synthesize a MEMORY.md briefing from the top memories across all types. Uses Claude Haiku to generate a coherent, readable summary that the agent loads at session start. This is the agent's working memory — regenerated nightly from the graph.

### Emotional Metadata

Inspired by research on somatic markers in human cognition — the idea that emotions tag memories with significance signals that influence future decision-making. Memories carry `emotion` and `intensity` fields:

- High-intensity memories (4-5) are exempt from decay — they're defining moments
- The bulletin synthesizer weighs emotional intensity when choosing what to emphasize
- Session logging captures emotional tone, which propagates to insights and threads created during that session

This isn't sentiment analysis. It's a human (or agent) marking "this mattered" at the time of recording.

### Hybrid Search

The system supports both full-text search (FTS5) and vector similarity search (embeddings). The bulletin generator uses hybrid search for insight and pattern retrieval — combining keyword relevance with semantic similarity to surface the most relevant context.

Embeddings are generated via Ollama running locally (all-MiniLM, 384 dimensions). No external API calls for search — everything runs on your hardware.

## Why SQLite

- Single file, no server process, trivially backed up
- WAL mode for concurrent reads during cron runs
- FTS5 built in — no external search engine
- Embedding storage as BLOBs alongside the data they describe
- Foreign keys and triggers for referential integrity
- Works on any machine, from a Raspberry Pi to a homelab server
