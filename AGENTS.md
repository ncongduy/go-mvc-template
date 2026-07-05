# Agent Guide — go-mvc-template

Go 1.26 SSR web template: MVC, PostgreSQL via GORM, stdlib net/http, html/template + Tailwind (CDN),
passwordless email-OTP auth with DB-backed session cookies. No frontend framework, no HTTP framework.

## Commands

| Task | Command |
|---|---|
| One-time setup (tools into ./bin, git hooks, e2e deps) | `make init` |
| Start dev dependencies (postgres + mailpit) | `make compose-up` |
| Run dev server on :8080 | `make run` |
| Unit tests | `make test` |
| Integration tests (real DB + SMTP) | `make test-integration` |
| E2E browser tests (full docker stack) | `make test-e2e` |
| Lint / typecheck / security scan | `make lint` `make vet` `make vuln` |
| Regenerate docs/reference | `make docs` |
| Full pre-commit gate (everything above) | `make check` |

Dev email UI: http://localhost:8025 (Mailpit — all outbound mail lands here).

## Retrieval map — read the narrowest thing that answers your question

- **What endpoints exist?** → `docs/reference/routes.md` (generated) or `internal/app/app.go` (the only route table)
- **What does file X do?** → `docs/reference/codemap.md` (generated, one line per file)
- **How is the code layered?** → `docs/architecture.md`
- **How does login/session data flow?** → `docs/data-flow.md`
- **DB schema?** → `docs/database.md`; models in `internal/models/models.go`
- **How do I test / where does a test belong?** → `docs/testing.md`
- **Naming & style rules?** → `docs/conventions.md`
- **Why does dependency X exist?** → `docs/dependencies.md`
- **Everything else** → `docs/INDEX.md`

## Hard rules

1. Every commit must pass `make check` — enforced by `.githooks/pre-commit` and the Claude PreToolUse hook.
2. New/changed tests must be reviewed with the `reviewing-tests` skill before committing (the gate checks the `.claude/.tests-reviewed` marker).
3. Never edit `docs/reference/*` by hand — run `make docs`.
4. Every `.go` file starts with a one-line `//` doc comment (feeds the code map).
5. Controllers stay thin: decode → service call → render/JSON. Business logic lives in `internal/services`.
6. All config through `internal/config` — never `os.Getenv` elsewhere.
