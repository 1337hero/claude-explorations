#!/bin/bash
# PreCompact hook: drop a breadcrumb before compaction
# Post-compaction instance will find this and know to reload context

# Use XDG state directory or fallback
STATE_DIR="${XDG_STATE_HOME:-$HOME/.local/state}/claude-memory"
mkdir -p "$STATE_DIR"

# Write timestamp to marker file
echo "$(date -Iseconds)" > "$STATE_DIR/compact-pending"

# Optional: Log for debugging
echo "$(date -Iseconds) PreCompact fired" >> "$STATE_DIR/hook.log"
