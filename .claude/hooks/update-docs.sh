#!/usr/bin/env bash
# PostToolUse hook: after Claude edits/writes a .go file, silently regenerate docs/reference/*
# so generated docs never drift from the code. (make docs self-skips until the generator exists.)
input=$(cat)
file=$(printf '%s' "$input" | jq -r '.tool_input.file_path // empty')
case "$file" in
  *.go)
    cd "${CLAUDE_PROJECT_DIR:-.}" 2>/dev/null && make docs >/dev/null 2>&1
    ;;
esac
exit 0
