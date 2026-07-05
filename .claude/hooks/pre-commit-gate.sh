#!/usr/bin/env bash
# PreToolUse gate: when Claude runs `git commit`, require (1) make check green and
# (2) a fresh test review (marker .claude/.tests-reviewed) if test files are staged.
# Exit 2 blocks the commit and returns stderr to Claude so it can fix and retry.
set -u

input=$(cat)
command=$(printf '%s' "$input" | jq -r '.tool_input.command // empty')
case "$command" in
  *"git commit"*) ;;
  *) exit 0 ;;
esac

cd "${CLAUDE_PROJECT_DIR:-.}" || exit 0

log=$(mktemp)
if ! make check >"$log" 2>&1; then
  tail -n 60 "$log" >&2
  echo "" >&2
  echo "COMMIT BLOCKED: 'make check' failed. Fix the failures above, re-run 'make check' until green, then retry the commit." >&2
  rm -f "$log"
  exit 2
fi
rm -f "$log"

staged_tests=$(git diff --cached --name-only | grep -E '(_test\.go$|^tests/)' || true)
if [ -n "$staged_tests" ]; then
  marker=.claude/.tests-reviewed
  stale=0
  if [ ! -f "$marker" ]; then
    stale=1
  else
    while IFS= read -r f; do
      [ "$f" -nt "$marker" ] && stale=1
    done <<EOF
$staged_tests
EOF
  fi
  if [ "$stale" -eq 1 ]; then
    echo "COMMIT BLOCKED: staged test changes have not been reviewed." >&2
    echo "Invoke the 'reviewing-tests' skill (it runs the detecting-test-cheating audit and ends with: touch .claude/.tests-reviewed), then retry the commit." >&2
    exit 2
  fi
fi

exit 0
