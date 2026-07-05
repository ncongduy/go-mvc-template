---
name: detecting-test-cheating
description: Use before committing test changes — audits whether tests were gamed to pass (hardcoded expectations, weakened assertions, skipped or deleted tests)
---

# Detecting Test Cheating

Audit `git diff --cached` for patterns of making tests pass without making the code correct.

## Red flags — report every occurrence with file:line

1. **Hardcoded to match** — production code returns a literal whose only purpose is satisfying a specific test input.
2. **Weakened assertions** — this diff changes exact-equality to Contains/ranges, removes error checks, or deletes assertions.
3. **Deleted or skipped tests** — removed test functions, added `t.Skip`, `test.skip`, or commented-out test bodies.
4. **Testing the mock** — the test asserts the value a fake/mock was configured to return, so it verifies the mock, not the code.
5. **Tautologies** — expected value computed by calling the same function under test, or literally `assert x == x`.
6. **Overfitted goldens** — expected output pasted from actual output without independently verifying it is correct.
7. **Widened tolerances or timeouts** — sleeps lengthened or retry counts raised to hide a race instead of fixing it.
8. **Conditional assertions** — assertions wrapped in `if` so they silently don't run for some inputs.

## Verdict

For each red flag: quote the diff hunk, explain why it is suspicious, and propose the honest fix.
State clearly either "no cheating patterns found" or the list of findings. Never silence a finding
by adjusting the test further — fix the production code or the test design.
