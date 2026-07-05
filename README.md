# go-mvc-template

Template for Go server-side-rendered web apps: **MVC · PostgreSQL (GORM) · stdlib net/http ·
html/template + Tailwind (CDN) · passwordless email-OTP login · session cookies · full test
pyramid · commit gates · AI-agent-friendly docs**.

## Quickstart

    make init                 # tools into ./bin, git hooks, e2e deps (once)
    make compose-up           # postgres :5432 + mailpit :1025/:8025
    make run                  # app on http://localhost:8080

Log in at http://localhost:8080/login with any email — the code arrives in Mailpit:
http://localhost:8025.

## Everyday commands

    make test                 # unit tests
    make test-integration     # against real postgres + mailpit
    make test-e2e             # playwright against the full docker stack
    make check                # the whole gate (runs on every commit)
    make docs                 # regenerate docs/reference/*

## Documentation

- Humans: this file → `docs/INDEX.md`
- Agents: `AGENTS.md` / `CLAUDE.md` (commands, retrieval map, hard rules)

## Using as a template

1. Copy the repo, `git init -b main`, update the module path in `go.mod` and all imports
   (`grep -rl ncongduy/go-mvc-template --include='*.go' | xargs sed -i 's|github.com/ncongduy/go-mvc-template|YOUR/MODULE|g'`).
2. `make init && make compose-up && make check` — everything must be green before you start.
3. For production: real SMTP creds via `SMTP_*` env vars, `SECURE_COOKIE=true` behind TLS,
   and replace the Tailwind CDN with a built stylesheet if you need one.

## Production notes

- Auth: OTPs and session tokens stored only as SHA-256 hashes; codes are single-use,
  5 attempts max, 5-minute TTL; sessions expire server-side (default 24h, `SESSION_TTL`).
- The Tailwind Play CDN is a dev convenience, not a production asset pipeline.
- `AutoMigrate` is fine for a template; switch to versioned migrations for long-lived schemas.

## Notes for this environment

- The app's default port is 8080 (`docker-compose.yml`'s `app` service host port is
  configurable via `APP_PORT`, default `8080`). If port 8080 is already bound by something
  else on your machine, run with `APP_PORT=<port> BASE_URL=http://localhost:<port> make check`
  (or `make test-e2e`) to use an alternate host port for the containerized app.
