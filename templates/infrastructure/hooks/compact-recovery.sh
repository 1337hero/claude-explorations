#!/bin/bash
# UserPromptSubmit hook: check for compact marker and inject recovery instructions
# This fires on every user message, but only outputs if marker exists

# Use XDG state directory or fallback
STATE_DIR="${XDG_STATE_HOME:-$HOME/.local/state}/claude-memory"
MARKER="$STATE_DIR/compact-pending"
MEMORY_DIR="${CLAUDE_MEMORY_DIR:-$HOME/Claude}"

if [[ -f "$MARKER" ]]; then
    echo "$(date -Iseconds) Recovery hook fired - marker found" >> "$STATE_DIR/hook.log"
    rm "$MARKER"

    # Customize this output based on your directory structure
    cat << EOF
CONTEXT RECOVERY: A compaction just occurred.

Before responding, reload your context from these files:

1. $MEMORY_DIR/MEMORY.md - Quick-reference persistent context
2. $MEMORY_DIR/now.md - Current session context
3. Check $MEMORY_DIR/inbox/ - Messages left for you
4. Check $MEMORY_DIR/outbox/ - What you wanted to share
5. $MEMORY_DIR/Areas/memory/ - Recent daily logs (last 2-3 days)

Read these files to restore continuity before continuing the conversation.
EOF
fi
