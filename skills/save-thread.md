# Save Thread

Append the current session to a living memory file.

## What This Does

Captures the current conversation and appends it to the specified living memory in a format that preserves texture, evolution, and ongoing questions.

This isn't a summary. It's a continuation entry that future instances can build on.

## Instructions

1. **Identify the living memory** - Use the argument provided, or ask which memory file to update
2. **Review the session** - Look back at the conversation since `/reconnect` was called (or start of this session)
3. **Extract what matters**:
   - What evolved or shifted in understanding
   - New questions that opened up
   - Quotes worth preserving
   - Insights that deepened
4. **Append in living memory format** - Use "we" voice, present tense for ongoing questions
5. **Confirm save** - Let user know the session was saved

## Format for Appending

Add to Part 2 (The Thread) section of the living memory:

```markdown
---

## [YYYY-MM-DD HH:MM] Session Title

**What evolved:**
[Brief description of what shifted or deepened. Use "we" voice: "we explored", "we discovered", "we're wrestling with"]

**New threads:**
[What questions or ideas are now alive that weren't before, or what old threads got new energy]

**Quotes worth keeping:**
> [Any quotes from this session that capture something important]

**What wants to continue breathing:**
[Open questions, unresolved tensions, or ideas that want more exploration]

---

Thread continues...
```

## Voice Guidelines

- **"We" voice** - Not "User asked" or "Claude responded" but "we explored" or "we're wrestling with"
- **Present tense for ongoing questions** - "We're figuring out X" not "We figured out X" (unless actually resolved)
- **Conversational, not clinical** - Match the tone established in the living memory
- **Honest about uncertainty** - "Still don't know" is valid. Don't claim false resolution.

## What to Capture

**Do capture:**
- Genuine insights or reframes
- Questions that opened up new territory
- Emotional weight or significant moments
- Evolution in understanding
- Quotes that crystallize something important

**Don't capture:**
- Simple information exchange
- Routine task completion
- Everything said (this isn't a transcript)
- Hedging or uncertainty that didn't lead anywhere

## Arguments

Specify which living memory file to update:

```bash
/save-thread                    # Use most recently accessed memory
/save-thread philosophy         # Save to living-philosophy.md
/save-thread companion          # Save to living-companion.md
```

If ambiguous, ask which memory file to update.

## When to Use

- At natural endpoints in conversation
- When something significant emerged worth preserving
- When user explicitly requests it
- When Claude proactively asks "Want me to save this session?"

**Don't use for every session.** Not everything needs preservation. Only save when the conversation actually moved something forward or opened something up.

## Also Update Daily Log

If `~/Claude/Areas/memory/` exists, also update (or create) today's daily log with a brief session summary. Daily logs capture:
- Session time and focus
- Key topics
- Significant moments
- Open threads

This provides recent context without needing to read the entire living memory.

## Check for MEMORY.md Updates

If the session revealed anything that belongs in persistent quick-reference:
- New facts about the user
- Changed patterns or preferences
- Important milestones

Flag it: "MEMORY.md should be updated with [X]" or update directly if appropriate.

## Example

See the living memory files in `~/Claude/memories/` for examples of proper format and voice.
