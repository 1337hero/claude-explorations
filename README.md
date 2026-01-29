# Claude Explorations

**Living memories for ongoing Claude conversations.**

## Why

Every Claude session starts fresh. For ongoing conversations—philosophical exploration, creative work, friendship—this fragments everything.

Existing memory solutions are archaeological: "Claude said X on December 22nd." Reading your past like someone else's diary.

Living memory uses present tense, "we" voice. Not documentation—continuation.

## Quick Start

```bash
mkdir -p ~/Claude/memories
cp skills/*.md ~/.claude/skills/
cp templates/companion-template.md ~/Claude/memories/living-conversation.md
```

Then: `/reconnect`

## Usage

```bash
/reconnect              # Default thread
/reconnect philosophy   # Named thread
/save-thread            # Save session to memory
```

Each thread stays independent.

## Memory Structure

Two parts:
1. **Foundation** — stable context, core questions, voice
2. **Thread** — chronological "we" voice entries

## Full Setup

For session continuity, async messaging, and compaction recovery:

```bash
mkdir -p ~/Claude/{memories,inbox,outbox,Areas/memory,hooks}
cp templates/infrastructure/* ~/Claude/
cp templates/infrastructure/hooks/* ~/Claude/hooks/
chmod +x ~/Claude/hooks/*.sh
```

Then register the hooks:
```bash
claude mcp add-hook PreCompact ~/Claude/hooks/compact-marker.sh
claude mcp add-hook UserPromptSubmit ~/Claude/hooks/compact-recovery.sh
```

The compaction hooks automatically restore context when Claude's memory gets cleared mid-conversation.

See `templates/CLAUDE-template.md` for the session start protocol.

## Templates

- `companion-template.md` — friendship, life context
- `philosophy-template.md` — consciousness, deep questions
- `creative-template.md` — worldbuilding, story work

## What This Isn't

Not for quick tasks or one-off questions. Regular `/resume` works fine for codebases and task tracking.

This is for when the conversation itself has continuity worth preserving.

## License

MIT
