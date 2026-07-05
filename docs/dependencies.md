# Dependencies

Policy: stdlib first; a dependency must earn its place. Trace exact versions in `go.mod`/`go.sum`.

## Runtime (go.mod)
| Module | Why | Used from |
|---|---|---|
| gorm.io/gorm | ORM: models, AutoMigrate, query building | `internal/database`, `internal/models`, `internal/services` |
| gorm.io/driver/postgres | GORM's PostgreSQL driver (wraps pgx) | `internal/database` |

Everything else is stdlib: net/http (routing), html/template (views), net/smtp (mail),
crypto/rand + crypto/sha256 (OTP/session security), embed (templates & static files).

## Dev / CI tools (installed by `make init` into ./bin)
| Tool | Why |
|---|---|
| golangci-lint v2 | lint + staticcheck (type-level bugs) + gosec (security) + gofmt check |
| govulncheck | known-vulnerability scan of the dependency graph |
| @playwright/test (tests/e2e) | real-browser e2e tests |

## Services (docker-compose.yml)
| Service | Image | Why |
|---|---|---|
| db | postgres:17-alpine | primary datastore (+ `app_test` DB for integration tests) |
| mailpit | axllent/mailpit | dev/test SMTP sink with HTTP API (tests read OTPs from it) |

## Frontend
| Dependency | How | Why |
|---|---|---|
| Tailwind CSS | CDN script tag in layout.html | utility CSS without a build step |
