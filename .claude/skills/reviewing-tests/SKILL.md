---
name: reviewing-tests
description: Use when test files were added or changed, before committing — reviews test cases for coverage, correctness, and meaningful assertions
---

# Reviewing Tests

Review every staged test change plus the production code it exercises:

    git diff --cached --name-only | grep -E '(_test\.go$|^tests/)'
    git diff --cached

## Checklist — verify for each new/changed test

1. **Tests behavior, not implementation** — asserts on outputs and externally visible state, not private internals.
2. **Would fail if the feature broke** — mentally revert the production change; would this test go red? If not, it tests nothing.
3. **Meaningful assertions** — exact expected values where possible; no "not nil"-only or "no error"-only tests when the result can be checked.
4. **Edge cases covered** — empty/invalid input, expiry boundaries, wrong credentials, unauthorized access, repeated use.
5. **Independent and repeatable** — no ordering dependencies; DB state cleaned via `testDB(t)`; mailbox cleaned via `clearMailbox(t)`; no `time.Sleep`-based synchronization when polling with a deadline works.
6. **Right level of the pyramid** — pure logic in unit tests; DB/SMTP behavior in `tests/integration`; user-visible flows in `tests/e2e`. Flag tests placed at a higher level than necessary.
7. **Failure messages diagnose** — `t.Errorf` includes got and want.

## Wrap up

1. Run the **detecting-test-cheating** skill on the same diff.
2. Report findings to the user (file:line, problem, suggested fix). Fix real problems before committing.
3. Only after the review is clean, mark it done:

       touch .claude/.tests-reviewed

The pre-commit gate blocks commits with staged test changes newer than this marker.
