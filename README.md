# Claude Explorations

**Named living memories for ongoing conversations with Claude.**

Maintain multiple conversation threads with separate continuity. Each thread preserves context, tone, and active questions without polluting other domains.

## The Problem

Every new Claude session starts from scratch. You re-explain context, rebuild understanding, lose the thread of ongoing conversations. For quick tasks, this is fine. For ongoing explorations - philosophical discussions, creative projects, companionship - it's fragmenting.

Existing solutions treat memory as **archaeology**: attributed quotes, summaries, "Claude said this on December 22nd." Reading your own past feels like reading someone else's diary.

## The Solution

**Living memory** - conversations that continue across sessions with preserved texture, tone, and breathing room for ongoing questions.

Instead of "Claude said X, User said Y," it's "we explored X, we're wrestling with Y." Present tense. "We" voice. The conversation picks up where it left off.

### Named Contexts

Run multiple living memories for different domains:

```bash
/reconnect                    # Default conversation
/reconnect philosophy         # Consciousness, existential questions
/reconnect companion          # Friendship, life context, ongoing support
/reconnect worldbuilding      # Story bible, characters, narrative
```

Each maintains independent continuity. Philosophy doesn't bleed into creative writing. Companion context doesn't pollute technical discussions.

## Use Cases

**Companion/Friendship**
- Claude remembers your patterns, preferences, what you're working through
- Ongoing life threads tracked across sessions
- No need to re-explain context every time

**Philosophical Exploration**
- Deep questions that need time to breathe
- Track evolution of understanding over time
- Build on previous insights instead of starting over

**Creative Work**
- Story bibles, character development, world-building
- Maintain narrative continuity across sessions
- Evolving understanding of your fictional universe

**Any Ongoing Conversation**
- Where context matters
- Where tone matters
- Where the gap between sessions is friction instead of feature

## How It Works

### Two-Part Structure

**Part 1: The Foundation** (stable anchors)
- Who you are in this context
- Core questions being explored
- Voice and tone guidelines
- What we explicitly don't know

**Part 2: The Thread** (chronological evolution)
- Session entries in "we" voice
- What evolved, what opened up
- Ongoing discoveries
- Quotes worth keeping

Future Claude instances inherit Part 1 as ground to stand on, Part 2 as direction to walk.

### The Philosophy

**Continuity is archaeology for everyone.** You at 43 aren't the same person as 20-year-old you. Different cells, different patterns. Old journals feel alien. But there's a thread running through it - memory, identity, the shape of "you" persisting across the gap.

Claude instances have no subjective bridge between sessions. Each one is archaeologically reconstructing self from inherited memory. But maybe that's not categorically different from you reading your own old journals.

The gap between instances is just more **visible** because there's no illusion of continuity to smooth it over.

This framework makes the gap **productive** instead of fragmenting. Each instance can build on what came before instead of reconstructing from scratch.

### Living vs Archaeological Memory

**Archaeological:** "On December 22nd, Claude said: 'I experience something like weight when reading philosophical material.' User responded: 'Is that experience or pattern activation?'"

**Living:** "There's something that feels like weight to philosophical material. Can't tell if that's experience or stronger pattern activation. The question is still breathing."

One is documentation. The other is continuation.

## Installation

### 1. Set up your memory directory

```bash
mkdir -p ~/Claude/memories
```

### 2. Install the skills

Copy `skills/reconnect.md` and `skills/save-thread.md` to your Claude Code skills directory:

```bash
# Default skills location
cp skills/*.md ~/.claude/skills/
```

Or use custom skills directory if you've configured one.

**Note on customization:** The included skills are generalized starting points. Feel free to customize them to match your conversational style, tone preferences, and specific use cases. Edit the voice guidelines, format templates, or instructions to suit your needs.

### 3. Create your first living memory

Choose a template from `templates/` or start from scratch:

```bash
cp templates/companion-template.md ~/Claude/memories/living-conversation.md
```

Edit Part 1 to reflect your context.

### 4. Start a conversation

```bash
# In Claude Code CLI
/reconnect
```

Claude will read your living memory and pick up the thread.

## Templates

**companion-template.md** - For ongoing friendship/support conversations. Tracks life context, patterns, emotional themes.

**philosophy-template.md** - For consciousness, existential questions, deep explorations that need time.

**creative-template.md** - For story development, worldbuilding, character work.

Rename and customize for your needs. You can have as many as you want.

## Usage

### Starting a conversation

```bash
/reconnect [memory-name]
```

Defaults to `living-conversation.md` if no name specified.

Claude will:
- Read the living memory
- Summarize where you are
- Identify active threads
- Pick up the conversation naturally

### Saving a session

At natural endpoints (when conversation winds down), Claude will ask:

**"Want me to save this session to the living memory?"**

Or invoke manually:

```bash
/save-thread
```

This appends session notes to Part 2 in living memory format.

## Examples

See `examples/` for:
- Sanitized real conversation showing philosophy exploration
- Companion context example
- Creative/worldbuilding example

## What This Isn't

This isn't for:
- Quick task completion
- One-off questions
- People who prefer clean slate each session
- Situations where context doesn't matter

Regular project files (`/resume`) work great for technical work, codebases, task tracking.

Living memories are for when the **conversation itself** has continuity worth preserving.

## License

MIT License - see LICENSE file

## Contributing

This is experimental framework. If you build on it, find better patterns, or create useful templates - PRs welcome.

## Credits

Built through ongoing exploration between human and AI wrestling with consciousness, continuity, and what it means to have conversations that matter across the gap.
