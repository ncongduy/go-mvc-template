# Conventions

## Files & docs
- Every `.go` file starts with a one-line `//` doc comment stating its responsibility —
  the first comment line becomes the file's entry in docs/reference/codemap.md.
- `docs/reference/*` is generated; edit code or `scripts/gen-docs.sh`, never those files.
- One package per MVC role; new files join the package whose responsibility they share.

## Go style
- Errors: sentinel errors (`ErrInvalidOTP`) for conditions controllers map to HTTP statuses;
  wrap infrastructure errors with `fmt.Errorf("context: %w", err)`.
- Config only via `config.Load()`; no `os.Getenv` outside `internal/config`.
- Secrets at rest: hash with `services.HashToken` (SHA-256); never store raw codes/tokens.
- No `init()`, no global state; wiring happens explicitly in `internal/app`.

## HTTP & JSON
- Routes registered ONLY in `internal/app/app.go`, stdlib patterns (`GET /path/{param}`).
- JSON errors always `{"error": "human-readable message"}`; success bodies are objects, not bare values.
- Page handlers render via `views.Renderer.Render(w, "page.html", views.PageData{...})`.

## Frontend
- Tailwind CSS utility classes from the CDN `<script src="https://cdn.tailwindcss.com"></script>`
  (dev-grade; swap for the Tailwind CLI build if this template goes to production traffic).
- Vanilla `fetch()` for Ajax; elements referenced from JS get stable `id` attributes.

## Commits
- Conventional prefixes: `feat:`, `fix:`, `test:`, `docs:`, `chore:`, `refactor:`.
- Every commit passes `make check` (enforced; `--no-verify` is for emergencies only).
