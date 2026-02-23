# Autonomous Thinking via Cron

An agent that only thinks when talked to is limited to reactive behavior. Cron-based thinking sessions give the agent time to process, consolidate, and prepare.

## The Pattern

A cron job runs the cortex maintenance pipeline on a schedule:

```yaml
# cron/jobs.yaml
maintenance:
  schedule: "0 4 * * *"    # 4am daily
  command: "vera-cortex run --config /path/to/config.yaml"
```

The `run` command executes the full pipeline:

```
consolidate → decay → prune → reindex → bulletin
```

After the pipeline runs, MEMORY.md is regenerated — so the next session starts with a fresh, consolidated view of the agent's knowledge.

## What This Enables

- **Memory consolidation happens offline.** Duplicate detection, importance decay, and bulletin synthesis run without consuming conversation time.
- **The agent's context improves between sessions.** Even if the user doesn't interact for days, the memory graph is maintained.
- **Scheduled reflection.** The agent can process inbox, write to a scratchpad, leave outbox messages — all without a human present.

## Implementation

The cortex binary is a standalone Go CLI. Cron just calls it. No daemon, no long-running process, no memory leaks. Runs, does its work, exits.

For the bulletin step, it needs an `ANTHROPIC_API_KEY` in the environment (uses Haiku for synthesis). All other steps are pure local computation.

Embeddings are generated via Ollama running locally — no external API calls for the search/consolidation pipeline.

## Beyond Maintenance

The cron pattern extends to any autonomous agent behavior:

- **Inbox processing** — Read and respond to messages left between sessions
- **Scratchpad writing** — Develop thoughts that emerge from the memory graph, not from conversation
- **Outbox preparation** — Leave messages or observations for the next human interaction

The key insight: an agent doesn't have to be "always on" to think. Periodic, scheduled cognition is enough for memory maintenance and slow reflection.
