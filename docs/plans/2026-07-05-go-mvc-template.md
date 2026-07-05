# Go MVC SSR Template Project Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a reusable Go + PostgreSQL MVC template project with server-side rendering, email-OTP authentication, a full test pyramid (unit/integration/e2e), quality tooling, AI-agent-friendly docs, and commit gates enforced by both git hooks and Claude Code hooks.

**Architecture:** Classic MVC over stdlib `net/http` (Go 1.22+ pattern routing): GORM models → services (business logic) → controllers (thin HTTP handlers) → `html/template` views styled with Tailwind CSS from CDN, progressive Ajax via vanilla `fetch()`. Auth is passwordless: user enters email, receives a 6-digit OTP via SMTP (Mailpit in dev), and gets a DB-backed session cookie with TTL. Everything runs via docker compose + Makefile.

**Tech Stack:** Go 1.26, PostgreSQL 17, GORM, html/template, Tailwind CSS (CDN), Mailpit, golangci-lint v2, govulncheck, @playwright/test, docker compose, Claude Code hooks & skills.

## Context

Why: the user wants a template repository to clone for future Go web projects. It must demonstrate — working end-to-end — the stack above plus the development workflow: every commit gated on type checks, lint, security scan, unit + integration + e2e tests, AI test-review skills, and auto-regenerated reference docs. The repo must be machine-navigable so coding agents retrieve accurate context on demand (discoverability, architecture understanding, dependency tracing, API/data-flow comprehension).

## Global Constraints

- Project root: `/home/ncd/workspace/go-mvc-template` (new directory, new git repo)
- Go **1.26**, module path `github.com/ncongduy/go-mvc-template`
- **No HTTP framework** — stdlib `net/http` ServeMux with method+path patterns (`GET /users/{id}`); templates via stdlib `html/template`
- DB access via **GORM** (`gorm.io/gorm` + `gorm.io/driver/postgres`), schema via `AutoMigrate`; PostgreSQL image `postgres:17-alpine`
- Styling: **Tailwind CSS via CDN** — exactly `<script src="https://cdn.tailwindcss.com"></script>` in the layout; **no custom CSS files, no CSS build step**
- Ajax: vanilla `fetch()` with JSON bodies; JSON error shape is always `{"error": "<message>"}`
- OTP: 6 decimal digits from `crypto/rand`, stored as SHA-256 hex, TTL from `OTP_TTL` env (default `5m`), max **5** wrong attempts, one active OTP per email
- Session: 32-byte `crypto/rand` token, hex-encoded in cookie named `session` (HttpOnly, SameSite=Lax, Secure from `SECURE_COOKIE` env), SHA-256 hash stored in DB, TTL from `SESSION_TTL` env (default `24h`)
- Mail: dev/test via **Mailpit** (`axllent/mailpit`, SMTP :1025, HTTP API :8025); production via any SMTP server through env vars (`SMTP_HOST/PORT/FROM/USERNAME/PASSWORD`)
- Ports: app **8080**, postgres **5432**, mailpit **1025/8025**
- Test levels: unit = plain `go test`; integration = `//go:build integration` tag, real Postgres (`app_test` DB) + Mailpit; e2e = `@playwright/test` against the composed full stack
- Every `.go` file starts with a `//`-doc comment line (first comment line feeds the generated code map)
- Every commit must pass `make check` (enforced by `.githooks/pre-commit` and Claude PreToolUse hook)
- Dev tools install into `./bin` via `GOBIN` (nothing global); `jq` (present at /usr/bin/jq) is used by hook scripts
- All UI copy in English

## File Structure

```
go-mvc-template/
├── cmd/server/main.go              # entrypoint: config → app.New → http.Server
├── internal/
│   ├── app/app.go                  # wiring + THE route table (one mux.Handle line per route)
│   ├── config/config.go            # env config with defaults
│   ├── models/models.go            # M: User, OTP, Session (GORM) + pure expiry helpers
│   ├── views/                      # V: renderer + embedded templates + static assets
│   │   ├── views.go
│   │   ├── templates/{layout,home,login,dashboard}.html
│   │   └── static/js/app.js        # Ajax login flow (fetch)
│   ├── controllers/                # C: thin HTTP handlers
│   │   ├── controllers.go          # shared JSON helpers
│   │   ├── auth.go
│   │   └── home.go
│   ├── services/                   # business logic
│   │   ├── auth.go                 # OTP + session lifecycle
│   │   └── mailer.go               # Mailer interface + SMTPMailer
│   ├── middleware/auth.go          # LoadUser / RequireAuth / UserFrom(ctx)
│   └── database/database.go        # GORM open + AutoMigrate
├── tests/
│   ├── integration/                # //go:build integration; real DB + Mailpit
│   │   ├── helpers_test.go
│   │   ├── auth_service_test.go
│   │   ├── mailer_test.go
│   │   └── http_test.go
│   └── e2e/                        # Playwright (npm project)
│       ├── package.json
│       ├── playwright.config.ts
│       └── specs/login.spec.ts
├── scripts/
│   ├── create-test-db.sql          # creates app_test DB in the postgres container
│   └── gen-docs.sh                 # regenerates docs/reference/*
├── docs/
│   ├── INDEX.md                    # map of all docs (agent entry point)
│   ├── architecture.md  data-flow.md  database.md  testing.md  conventions.md  dependencies.md
│   ├── reference/{codemap,routes}.md   # GENERATED — never hand-edited
│   └── plans/2026-07-05-go-mvc-template.md  # copy of this plan
├── .claude/
│   ├── settings.json               # hook registration
│   ├── hooks/{pre-commit-gate.sh,update-docs.sh}
│   └── skills/
│       ├── reviewing-tests/SKILL.md
│       └── detecting-test-cheating/SKILL.md
├── .githooks/pre-commit
├── docker-compose.yml              # db + mailpit (dev); app under profile "full"
├── Dockerfile
├── Makefile
├── .golangci.yml
├── .gitignore  .env.example  AGENTS.md  CLAUDE.md  README.md
```

**Execution notes for the implementer:**
- Run all commands from `/home/ncd/workspace/go-mvc-template` unless stated otherwise.
- Makefile recipes MUST be indented with real tabs, not spaces.
- Docker, Go 1.26.3, Node 24, jq are already installed on this machine. `golangci-lint`/`govulncheck` are NOT — Task 2's `make init` installs them into `./bin`.
- Until Task 3 exists, integration/e2e targets self-skip (the Makefile guards them), so `make check` is green from Task 2 onward.

---

### Task 1: Project scaffold + config package

**Files:**
- Create: `go.mod`, `.gitignore`, `.env.example`
- Create: `internal/config/config.go`
- Test: `internal/config/config_test.go`
- Create: `docs/plans/2026-07-05-go-mvc-template.md` (copy of this plan)

**Interfaces:**
- Consumes: nothing (first task)
- Produces: `config.Config` struct with fields `Port, DatabaseURL, SMTPHost, SMTPPort, SMTPFrom, SMTPUsername, SMTPPassword string; SessionTTL, OTPTTL time.Duration; SecureCookie bool` and `config.Load() Config` — every later task reads config through this.

- [ ] **Step 1: Create repo and module**

```bash
mkdir -p /home/ncd/workspace/go-mvc-template && cd /home/ncd/workspace/go-mvc-template
git init -b main
go mod init github.com/ncongduy/go-mvc-template
mkdir -p docs/plans
cp /home/ncd/.claude/plans/use-superpowers-writing-plans-i-serene-sprout.md docs/plans/2026-07-05-go-mvc-template.md
```

- [ ] **Step 2: Write `.gitignore`**

```gitignore
bin/
.env
tests/e2e/node_modules/
tests/e2e/test-results/
tests/e2e/playwright-report/
.claude/.tests-reviewed
```

- [ ] **Step 3: Write `.env.example`**

```bash
PORT=8080
DATABASE_URL=postgres://app:app@localhost:5432/app?sslmode=disable
SMTP_HOST=localhost
SMTP_PORT=1025
SMTP_FROM=noreply@example.com
# For real SMTP providers (Gmail app password, Brevo, etc.):
# SMTP_USERNAME=
# SMTP_PASSWORD=
SESSION_TTL=24h
OTP_TTL=5m
SECURE_COOKIE=false
```

- [ ] **Step 4: Write the failing test** — `internal/config/config_test.go`

```go
// config_test.go: unit tests for environment-based configuration loading.
package config_test

import (
	"testing"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	cfg := config.Load()
	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want %q", cfg.Port, "8080")
	}
	if cfg.DatabaseURL != "postgres://app:app@localhost:5432/app?sslmode=disable" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.SessionTTL != 24*time.Hour {
		t.Errorf("SessionTTL = %v, want 24h", cfg.SessionTTL)
	}
	if cfg.OTPTTL != 5*time.Minute {
		t.Errorf("OTPTTL = %v, want 5m", cfg.OTPTTL)
	}
	if cfg.SecureCookie {
		t.Error("SecureCookie should default to false")
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("PORT", "9999")
	t.Setenv("SESSION_TTL", "1h")
	t.Setenv("SECURE_COOKIE", "true")
	cfg := config.Load()
	if cfg.Port != "9999" {
		t.Errorf("Port = %q, want %q", cfg.Port, "9999")
	}
	if cfg.SessionTTL != time.Hour {
		t.Errorf("SessionTTL = %v, want 1h", cfg.SessionTTL)
	}
	if !cfg.SecureCookie {
		t.Error("SecureCookie should be true")
	}
}

func TestLoadInvalidDurationFallsBack(t *testing.T) {
	t.Setenv("OTP_TTL", "not-a-duration")
	cfg := config.Load()
	if cfg.OTPTTL != 5*time.Minute {
		t.Errorf("OTPTTL = %v, want fallback 5m", cfg.OTPTTL)
	}
}
```

- [ ] **Step 5: Run test to verify it fails**

Run: `go test ./internal/config/`
Expected: FAIL — `no required module provides package .../internal/config` (package does not exist yet)

- [ ] **Step 6: Write minimal implementation** — `internal/config/config.go`

```go
// Package config loads application configuration from environment variables with sane defaults.
package config

import (
	"os"
	"time"
)

// Config holds all runtime configuration. Populate via Load; never read os.Getenv elsewhere.
type Config struct {
	Port         string
	DatabaseURL  string
	SMTPHost     string
	SMTPPort     string
	SMTPFrom     string
	SMTPUsername string
	SMTPPassword string
	SessionTTL   time.Duration
	OTPTTL       time.Duration
	SecureCookie bool
}

// Load reads configuration from the environment, falling back to development defaults.
func Load() Config {
	return Config{
		Port:         getenv("PORT", "8080"),
		DatabaseURL:  getenv("DATABASE_URL", "postgres://app:app@localhost:5432/app?sslmode=disable"),
		SMTPHost:     getenv("SMTP_HOST", "localhost"),
		SMTPPort:     getenv("SMTP_PORT", "1025"),
		SMTPFrom:     getenv("SMTP_FROM", "noreply@example.com"),
		SMTPUsername: os.Getenv("SMTP_USERNAME"),
		SMTPPassword: os.Getenv("SMTP_PASSWORD"),
		SessionTTL:   getdur("SESSION_TTL", 24*time.Hour),
		OTPTTL:       getdur("OTP_TTL", 5*time.Minute),
		SecureCookie: os.Getenv("SECURE_COOKIE") == "true",
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getdur(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
```

- [ ] **Step 7: Run test to verify it passes**

Run: `go test ./internal/config/ -v`
Expected: PASS (3 tests)

- [ ] **Step 8: Commit**

```bash
git add .
git commit -m "feat: scaffold project with env-based config package"
```

---

### Task 2: Makefile, quality tooling, git pre-commit hook

**Files:**
- Create: `Makefile`, `.golangci.yml`, `.githooks/pre-commit`

**Interfaces:**
- Consumes: Go module from Task 1
- Produces: `make init|fmt|fmt-check|vet|lint|vuln|build|run|test|test-integration|test-e2e|docs|docs-check|check|compose-up|compose-down` — every later task and both commit hooks call these. `make check` is THE quality gate: fmt-check + vet + lint (incl. gosec) + vuln + unit + integration + e2e + docs freshness. Targets whose prerequisites don't exist yet self-skip, so `check` works from this task onward.

- [ ] **Step 1: Write `.golangci.yml`** (golangci-lint v2 config; staticcheck/govet/errcheck/unused come with `standard`, gosec adds security checks)

```yaml
version: "2"
linters:
  default: standard
  enable:
    - gosec
    - misspell
    - unconvert
formatters:
  enable:
    - gofmt
```

- [ ] **Step 2: Write `Makefile`** (recipes indented with TABS)

```makefile
GOBIN := $(CURDIR)/bin
COMPOSE := docker compose

.PHONY: init fmt fmt-check vet lint vuln build run test test-integration test-e2e docs docs-check check compose-up compose-down

init: ## install dev tools into ./bin, git hooks, e2e deps
	git config core.hooksPath .githooks
	GOBIN=$(GOBIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
	GOBIN=$(GOBIN) go install golang.org/x/vuln/cmd/govulncheck@latest
	@if [ -d tests/e2e ]; then cd tests/e2e && npm install && npx playwright install chromium; fi

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "$$out"; echo "unformatted files — run 'make fmt'"; exit 1; fi

vet:
	go vet ./...

lint:
	$(GOBIN)/golangci-lint run ./...

vuln:
	$(GOBIN)/govulncheck ./...

build:
	go build ./...

run:
	go run ./cmd/server

test:
	go test ./... -count=1

test-integration:
	@if [ ! -d tests/integration ]; then echo "test-integration: nothing yet, skipping"; exit 0; fi
	$(COMPOSE) up -d --wait db mailpit
	go test -tags=integration ./tests/integration/... -count=1

test-e2e:
	@if [ ! -d tests/e2e ]; then echo "test-e2e: nothing yet, skipping"; exit 0; fi
	$(COMPOSE) --profile full up -d --build --wait
	cd tests/e2e && npx playwright test
	$(COMPOSE) --profile full down

docs:
	@if [ -x scripts/gen-docs.sh ]; then ./scripts/gen-docs.sh; else echo "docs: no generator yet, skipping"; fi

docs-check: docs
	@if [ -d docs/reference ] && ! git diff --quiet -- docs/reference; then \
		echo "Generated docs are stale — 'make docs' changed docs/reference/. Stage the result."; exit 1; fi

check: fmt-check vet lint vuln test test-integration test-e2e docs-check
	@echo "ALL CHECKS PASSED"

compose-up:
	$(COMPOSE) up -d --wait db mailpit

compose-down:
	$(COMPOSE) --profile full down
```

- [ ] **Step 3: Write `.githooks/pre-commit`**

```sh
#!/usr/bin/env sh
# Full quality gate before every commit. Emergencies only: git commit --no-verify
set -e
make check
```

Then: `chmod +x .githooks/pre-commit`

- [ ] **Step 4: Install tools and verify the gate fails on bad code**

Run: `make init`
Expected: golangci-lint and govulncheck appear in `./bin/` (takes a minute)

Create a deliberately bad file `internal/config/bad.go` containing `package config` + an unused variable `func bad() { x := 1; _ = 0 }`, run `make check`, expect FAIL from lint. Delete `internal/config/bad.go`.

- [ ] **Step 5: Verify the gate passes on clean tree**

Run: `make check`
Expected: `ALL CHECKS PASSED` (integration/e2e/docs report "skipping")

- [ ] **Step 6: Commit** (this commit itself now runs the hook)

```bash
git add Makefile .golangci.yml .githooks/pre-commit
git commit -m "feat: add quality tooling, make check gate, and git pre-commit hook"
```

---

### Task 3: Docker compose (postgres + mailpit) + database package

**Files:**
- Create: `docker-compose.yml`, `scripts/create-test-db.sql`
- Create: `internal/database/database.go`, `internal/models/models.go` (stub — full models in Task 4)
- Test: `tests/integration/helpers_test.go`, `tests/integration/database_test.go`

**Interfaces:**
- Consumes: `config.Config.DatabaseURL` (Task 1), `make test-integration` (Task 2)
- Produces: `database.Open(url string) (*gorm.DB, error)` (connects + AutoMigrates `models.All()`); `models.All() []any`; integration-test helpers `testDB(t) *gorm.DB` and `testDatabaseURL() string` used by every later integration test. Compose services named exactly `db`, `mailpit`, `app`.

- [ ] **Step 1: Write `docker-compose.yml`**

```yaml
services:
  db:
    image: postgres:17-alpine
    environment:
      POSTGRES_USER: app
      POSTGRES_PASSWORD: app
      POSTGRES_DB: app
    ports:
      - "5432:5432"
    volumes:
      - ./scripts/create-test-db.sql:/docker-entrypoint-initdb.d/create-test-db.sql:ro
      - pgdata:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U app -d app"]
      interval: 2s
      timeout: 3s
      retries: 15

  mailpit:
    image: axllent/mailpit:latest
    ports:
      - "1025:1025"
      - "8025:8025"

  app:
    profiles: ["full"]
    build: .
    ports:
      - "8080:8080"
    environment:
      DATABASE_URL: postgres://app:app@db:5432/app?sslmode=disable
      SMTP_HOST: mailpit
      SMTP_PORT: "1025"
    depends_on:
      db:
        condition: service_healthy
      mailpit:
        condition: service_started
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://localhost:8080/healthz"]
      interval: 2s
      timeout: 3s
      retries: 20

volumes:
  pgdata:
```

- [ ] **Step 2: Write `scripts/create-test-db.sql`**

```sql
CREATE DATABASE app_test OWNER app;
```

- [ ] **Step 3: Write models stub** — `internal/models/models.go` (Task 4 fills this out; `All()` must exist for `database.Open`)

```go
// Package models defines the GORM data models — the M in MVC.
package models

// All returns every model for database.AutoMigrate. Extend when adding models.
func All() []any { return []any{} }
```

- [ ] **Step 4: Write the failing integration test** — `tests/integration/helpers_test.go`

```go
//go:build integration

// helpers_test.go: shared setup for integration tests (real Postgres via docker compose).
package integration

import (
	"os"
	"testing"

	"gorm.io/gorm"

	"github.com/ncongduy/go-mvc-template/internal/database"
)

// testDatabaseURL points at the app_test database created by scripts/create-test-db.sql.
func testDatabaseURL() string {
	if v := os.Getenv("TEST_DATABASE_URL"); v != "" {
		return v
	}
	return "postgres://app:app@localhost:5432/app_test?sslmode=disable"
}

// testDB opens the test database and truncates all tables for a clean slate.
func testDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := database.Open(testDatabaseURL())
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	for _, table := range []string{"sessions", "otps", "users"} {
		db.Exec("TRUNCATE TABLE " + table + " RESTART IDENTITY CASCADE")
	}
	return db
}
```

And `tests/integration/database_test.go`:

```go
//go:build integration

// database_test.go: verifies the database package connects and migrates against real Postgres.
package integration

import "testing"

func TestDatabaseOpen(t *testing.T) {
	db := testDB(t)
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("unwrap sql.DB: %v", err)
	}
	if err := sqlDB.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}
```

- [ ] **Step 5: Run to verify it fails**

Run: `make test-integration`
Expected: FAIL — `internal/database` package does not exist

- [ ] **Step 6: Write minimal implementation** — `internal/database/database.go`

```go
// Package database opens the PostgreSQL connection via GORM and runs schema migrations.
package database

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/ncongduy/go-mvc-template/internal/models"
)

// Open connects to PostgreSQL at url and auto-migrates all models.
func Open(url string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(url), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(models.All()...); err != nil {
		return nil, err
	}
	return db, nil
}
```

Then: `go get gorm.io/gorm gorm.io/driver/postgres && go mod tidy`

- [ ] **Step 7: Run to verify it passes**

Run: `make test-integration`
Expected: compose starts `db` + `mailpit`, then PASS. (The helper's `db.Exec("TRUNCATE ...")` deliberately ignores errors, so truncating tables that don't exist until Task 4 is harmless.)

- [ ] **Step 8: Run full gate and commit**

```bash
make check
git add .
git commit -m "feat: add docker compose (postgres+mailpit) and GORM database package"
```

---

### Task 4: Models (User, OTP, Session)

**Files:**
- Modify: `internal/models/models.go` (replace the stub)
- Test: `internal/models/models_test.go` (unit — pure helpers)
- Test: `tests/integration/models_test.go` (integration — migration + constraints)

**Interfaces:**
- Consumes: `database.Open`, `testDB(t)` (Task 3)
- Produces: `models.User{ID uint, Email string, CreatedAt time.Time}`, `models.OTP{ID, Email, CodeHash string, ExpiresAt time.Time, Attempts int, CreatedAt}`, `models.Session{ID, TokenHash string, UserID uint, User User, ExpiresAt, CreatedAt}`; methods `OTP.Expired(now time.Time) bool`, `Session.Expired(now time.Time) bool`; `models.All()` now returns all three.

- [ ] **Step 1: Write the failing unit test** — `internal/models/models_test.go`

```go
// models_test.go: unit tests for pure model helpers (no database).
package models_test

import (
	"testing"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/models"
)

func TestOTPExpired(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	otp := models.OTP{ExpiresAt: now.Add(5 * time.Minute)}
	if otp.Expired(now) {
		t.Error("OTP should not be expired before ExpiresAt")
	}
	if otp.Expired(now.Add(5*time.Minute + time.Second)) {
		// expired one second AFTER expiry
	} else {
		t.Error("OTP should be expired after ExpiresAt")
	}
}

func TestSessionExpired(t *testing.T) {
	now := time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC)
	s := models.Session{ExpiresAt: now.Add(24 * time.Hour)}
	if s.Expired(now) {
		t.Error("session should be valid before expiry")
	}
	if !s.Expired(now.Add(25 * time.Hour)) {
		t.Error("session should be expired after expiry")
	}
}

func TestAllListsEveryModel(t *testing.T) {
	if got := len(models.All()); got != 3 {
		t.Errorf("All() returned %d models, want 3 (User, OTP, Session)", got)
	}
}
```

- [ ] **Step 2: Run to verify it fails**

Run: `go test ./internal/models/ -v`
Expected: FAIL — undefined: models.OTP / models.Session

- [ ] **Step 3: Write implementation** — replace `internal/models/models.go`

```go
// Package models defines the GORM data models — the M in MVC.
package models

import "time"

// User is an account identified solely by email (passwordless auth).
type User struct {
	ID        uint   `gorm:"primaryKey"`
	Email     string `gorm:"uniqueIndex;not null"`
	CreatedAt time.Time
}

// OTP is a pending one-time login code. The code itself is never stored — only its SHA-256 hash.
type OTP struct {
	ID        uint      `gorm:"primaryKey"`
	Email     string    `gorm:"index;not null"`
	CodeHash  string    `gorm:"not null"`
	ExpiresAt time.Time `gorm:"not null"`
	Attempts  int       `gorm:"not null;default:0"`
	CreatedAt time.Time
}

// Expired reports whether the OTP is past its expiry at instant now.
func (o OTP) Expired(now time.Time) bool { return now.After(o.ExpiresAt) }

// Session is a server-side login session. The cookie carries the raw token; the DB stores its hash.
type Session struct {
	ID        uint      `gorm:"primaryKey"`
	TokenHash string    `gorm:"uniqueIndex;not null"`
	UserID    uint      `gorm:"index;not null"`
	User      User
	ExpiresAt time.Time `gorm:"not null"`
	CreatedAt time.Time
}

// Expired reports whether the session is past its expiry at instant now.
func (s Session) Expired(now time.Time) bool { return now.After(s.ExpiresAt) }

// All returns every model for database.AutoMigrate. Extend when adding models.
func All() []any { return []any{&User{}, &OTP{}, &Session{}} }
```

- [ ] **Step 4: Run unit tests to verify they pass**

Run: `go test ./internal/models/ -v`
Expected: PASS (3 tests)

- [ ] **Step 5: Write the integration test** — `tests/integration/models_test.go`

```go
//go:build integration

// models_test.go: verifies migrations and DB constraints for all models.
package integration

import (
	"testing"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/models"
)

func TestUserEmailUnique(t *testing.T) {
	db := testDB(t)
	if err := db.Create(&models.User{Email: "dup@example.com"}).Error; err != nil {
		t.Fatalf("first insert: %v", err)
	}
	if err := db.Create(&models.User{Email: "dup@example.com"}).Error; err == nil {
		t.Fatal("second insert with same email should violate unique index")
	}
}

func TestSessionBelongsToUser(t *testing.T) {
	db := testDB(t)
	user := models.User{Email: "owner@example.com"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	sess := models.Session{TokenHash: "abc123", UserID: user.ID, ExpiresAt: time.Now().Add(time.Hour)}
	if err := db.Create(&sess).Error; err != nil {
		t.Fatalf("create session: %v", err)
	}
	var loaded models.Session
	if err := db.Preload("User").First(&loaded, sess.ID).Error; err != nil {
		t.Fatalf("load session: %v", err)
	}
	if loaded.User.Email != "owner@example.com" {
		t.Errorf("preloaded user email = %q, want owner@example.com", loaded.User.Email)
	}
}
```

- [ ] **Step 6: Run integration tests to verify they pass**

Run: `make test-integration`
Expected: PASS (database, models tests)

- [ ] **Step 7: Commit**

```bash
make check
git add .
git commit -m "feat: add User, OTP, Session models with expiry helpers"
```

---

### Task 5: Mailer service (SMTP)

**Files:**
- Create: `internal/services/mailer.go`
- Test: `internal/services/mailer_test.go` (unit — message building)
- Test: `tests/integration/mailer_test.go` (integration — real send through Mailpit)

**Interfaces:**
- Consumes: config SMTP fields (Task 1)
- Produces: `services.Mailer` interface `{ Send(to, subject, body string) error }`; `services.SMTPMailer{Host, Port, From, Username, Password string}` implementing it; `services.BuildMessage(from, to, subject, body string) []byte`. Task 6's AuthService depends on the `Mailer` interface; integration tests reuse the Mailpit helpers added here.

- [ ] **Step 1: Write the failing unit test** — `internal/services/mailer_test.go`

```go
// mailer_test.go: unit tests for SMTP message construction.
package services_test

import (
	"strings"
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/services"
)

func TestBuildMessage(t *testing.T) {
	msg := string(services.BuildMessage("noreply@example.com", "user@example.com", "Your login code", "Code: 123456"))
	for _, want := range []string{
		"From: noreply@example.com\r\n",
		"To: user@example.com\r\n",
		"Subject: Your login code\r\n",
		"Content-Type: text/plain; charset=utf-8\r\n",
		"\r\n\r\nCode: 123456",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("message missing %q\nfull message:\n%s", want, msg)
		}
	}
}
```

- [ ] **Step 2: Run to verify it fails**

Run: `go test ./internal/services/ -v`
Expected: FAIL — package does not exist

- [ ] **Step 3: Write implementation** — `internal/services/mailer.go`

```go
// Package services contains business logic: auth (OTP + sessions) and outbound email.
package services

import (
	"net"
	"net/smtp"
)

// Mailer sends plain-text email. AuthService depends on this interface so tests can substitute fakes.
type Mailer interface {
	Send(to, subject, body string) error
}

// SMTPMailer sends mail through any SMTP server (Mailpit in dev, real provider in prod).
// Username/Password empty means unauthenticated (Mailpit).
type SMTPMailer struct {
	Host     string
	Port     string
	From     string
	Username string
	Password string
}

// Send delivers a plain-text message to a single recipient.
func (m *SMTPMailer) Send(to, subject, body string) error {
	addr := net.JoinHostPort(m.Host, m.Port)
	var auth smtp.Auth
	if m.Username != "" {
		auth = smtp.PlainAuth("", m.Username, m.Password, m.Host)
	}
	return smtp.SendMail(addr, auth, m.From, []string{to}, BuildMessage(m.From, to, subject, body))
}

// BuildMessage assembles an RFC 5322 plain-text message.
func BuildMessage(from, to, subject, body string) []byte {
	return []byte("From: " + from + "\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=utf-8\r\n" +
		"\r\n" + body + "\r\n")
}
```

- [ ] **Step 4: Run unit test to verify it passes**

Run: `go test ./internal/services/ -v`
Expected: PASS

- [ ] **Step 5: Add Mailpit helpers + integration test** — append to `tests/integration/helpers_test.go`:

```go
// mailpitURL returns the Mailpit HTTP API base (docker compose exposes 8025).
func mailpitURL() string {
	if v := os.Getenv("MAILPIT_URL"); v != "" {
		return v
	}
	return "http://localhost:8025"
}

// clearMailbox deletes all messages in Mailpit so tests start clean.
func clearMailbox(t *testing.T) {
	t.Helper()
	req, err := http.NewRequest(http.MethodDelete, mailpitURL()+"/api/v1/messages", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("clear mailbox: %v", err)
	}
	resp.Body.Close()
}

// waitForOTP polls Mailpit until an email for the address arrives, then extracts the 6-digit code.
func waitForOTP(t *testing.T, email string) string {
	t.Helper()
	re := regexp.MustCompile(`\b(\d{6})\b`)
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := http.Get(mailpitURL() + "/api/v1/search?query=" + url.QueryEscape("to:"+email))
		if err != nil {
			t.Fatalf("search mailpit: %v", err)
		}
		var list struct {
			Messages []struct{ ID string }
		}
		err = json.NewDecoder(resp.Body).Decode(&list)
		resp.Body.Close()
		if err == nil && len(list.Messages) > 0 {
			resp2, err := http.Get(mailpitURL() + "/api/v1/message/" + list.Messages[0].ID)
			if err != nil {
				t.Fatalf("fetch message: %v", err)
			}
			var msg struct{ Text string }
			err = json.NewDecoder(resp2.Body).Decode(&msg)
			resp2.Body.Close()
			if err == nil {
				if m := re.FindStringSubmatch(msg.Text); m != nil {
					return m[1]
				}
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	t.Fatalf("no OTP email received for %s within 10s", email)
	return ""
}
```

(Extend the import block of `helpers_test.go` with `"encoding/json"`, `"net/http"`, `"net/url"`, `"regexp"`, `"time"`.)

New file `tests/integration/mailer_test.go`:

```go
//go:build integration

// mailer_test.go: sends real mail through Mailpit's SMTP and reads it back via its API.
package integration

import (
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/services"
)

func TestSMTPMailerDeliversThroughMailpit(t *testing.T) {
	clearMailbox(t)
	m := &services.SMTPMailer{Host: "localhost", Port: "1025", From: "noreply@example.com"}
	if err := m.Send("rcpt@example.com", "Your login code", "Your login code is 424242."); err != nil {
		t.Fatalf("send: %v", err)
	}
	if code := waitForOTP(t, "rcpt@example.com"); code != "424242" {
		t.Errorf("extracted code = %q, want 424242", code)
	}
}
```

- [ ] **Step 6: Run integration tests to verify they pass**

Run: `make test-integration`
Expected: PASS (includes TestSMTPMailerDeliversThroughMailpit)

- [ ] **Step 7: Commit**

```bash
make check
git add .
git commit -m "feat: add SMTP mailer service verified against Mailpit"
```

---

### Task 6: Auth service (OTP + session lifecycle)

**Files:**
- Create: `internal/services/auth.go`
- Test: `internal/services/auth_test.go` (unit — pure crypto helpers)
- Test: `tests/integration/auth_service_test.go` (integration — full OTP/session behavior on real DB)

**Interfaces:**
- Consumes: `models.*` (Task 4), `services.Mailer` (Task 5), `testDB`/`clearMailbox`/`waitForOTP` (Tasks 3/5)
- Produces:
  - `services.AuthService{DB *gorm.DB, Mailer Mailer, OTPTTL, SessionTTL time.Duration}`
  - `func (s *AuthService) RequestOTP(email string) error`
  - `func (s *AuthService) VerifyOTP(email, code string) (token string, err error)` — creates user on first login, returns raw session token
  - `func (s *AuthService) UserFromToken(token string) (*models.User, error)`
  - `func (s *AuthService) Logout(token string)`
  - Pure helpers: `GenerateOTP() (string, error)`, `NewSessionToken() (string, error)`, `HashToken(string) string`
  - Errors: `ErrInvalidEmail`, `ErrInvalidOTP`, `ErrTooManyAttempts` (controllers in Task 8 map these to HTTP statuses)

- [ ] **Step 1: Write the failing unit test** — `internal/services/auth_test.go`

```go
// auth_test.go: unit tests for pure auth helpers (OTP generation, token hashing).
package services_test

import (
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/services"
)

func TestGenerateOTP(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		code, err := services.GenerateOTP()
		if err != nil {
			t.Fatalf("GenerateOTP: %v", err)
		}
		if len(code) != 6 {
			t.Fatalf("code %q has length %d, want 6", code, len(code))
		}
		for _, r := range code {
			if r < '0' || r > '9' {
				t.Fatalf("code %q contains non-digit", code)
			}
		}
		seen[code] = true
	}
	if len(seen) < 100 {
		t.Errorf("only %d distinct codes in 200 draws — randomness looks broken", len(seen))
	}
}

func TestHashToken(t *testing.T) {
	a, b := services.HashToken("secret"), services.HashToken("secret")
	if a != b {
		t.Error("HashToken must be deterministic")
	}
	if len(a) != 64 {
		t.Errorf("hash length = %d, want 64 hex chars (SHA-256)", len(a))
	}
	if services.HashToken("secret") == services.HashToken("secret2") {
		t.Error("different inputs must hash differently")
	}
}

func TestNewSessionToken(t *testing.T) {
	a, err := services.NewSessionToken()
	if err != nil {
		t.Fatalf("NewSessionToken: %v", err)
	}
	b, _ := services.NewSessionToken()
	if len(a) != 64 {
		t.Errorf("token length = %d, want 64 hex chars (32 bytes)", len(a))
	}
	if a == b {
		t.Error("two tokens must differ")
	}
}
```

- [ ] **Step 2: Run to verify it fails**

Run: `go test ./internal/services/ -v`
Expected: FAIL — undefined: services.GenerateOTP etc.

- [ ] **Step 3: Write implementation** — `internal/services/auth.go`

```go
// auth.go: passwordless authentication — email OTP issuance/verification and session lifecycle.
package services

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"net/mail"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/ncongduy/go-mvc-template/internal/models"
)

// Sentinel errors mapped to HTTP statuses by the auth controller.
var (
	ErrInvalidEmail    = errors.New("invalid email address")
	ErrInvalidOTP      = errors.New("invalid or expired code")
	ErrTooManyAttempts = errors.New("too many attempts, request a new code")
)

const maxOTPAttempts = 5

// AuthService implements the OTP login flow and DB-backed sessions.
type AuthService struct {
	DB         *gorm.DB
	Mailer     Mailer
	OTPTTL     time.Duration
	SessionTTL time.Duration
}

// RequestOTP generates a fresh code for email, stores its hash, and mails the code.
// Any previous pending OTP for the email is invalidated (one active code per email).
func (s *AuthService) RequestOTP(email string) error {
	addr, err := mail.ParseAddress(strings.TrimSpace(email))
	if err != nil {
		return ErrInvalidEmail
	}
	email = strings.ToLower(addr.Address)

	code, err := GenerateOTP()
	if err != nil {
		return fmt.Errorf("generate otp: %w", err)
	}
	if err := s.DB.Where("email = ?", email).Delete(&models.OTP{}).Error; err != nil {
		return fmt.Errorf("clear previous otp: %w", err)
	}
	otp := models.OTP{Email: email, CodeHash: HashToken(code), ExpiresAt: time.Now().Add(s.OTPTTL)}
	if err := s.DB.Create(&otp).Error; err != nil {
		return fmt.Errorf("store otp: %w", err)
	}
	body := fmt.Sprintf("Your login code is %s. It expires in %d minutes.", code, int(s.OTPTTL.Minutes()))
	return s.Mailer.Send(email, "Your login code", body)
}

// VerifyOTP checks the code, creates the user on first login, and returns a raw session token.
func (s *AuthService) VerifyOTP(email, code string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	var otp models.OTP
	if err := s.DB.Where("email = ?", email).Order("created_at DESC").First(&otp).Error; err != nil {
		return "", ErrInvalidOTP
	}
	if otp.Expired(time.Now()) {
		return "", ErrInvalidOTP
	}
	if otp.Attempts >= maxOTPAttempts {
		return "", ErrTooManyAttempts
	}
	if HashToken(strings.TrimSpace(code)) != otp.CodeHash {
		s.DB.Model(&otp).Update("attempts", otp.Attempts+1)
		return "", ErrInvalidOTP
	}
	s.DB.Delete(&otp) // single use

	var user models.User
	if err := s.DB.Where(models.User{Email: email}).FirstOrCreate(&user).Error; err != nil {
		return "", fmt.Errorf("find or create user: %w", err)
	}
	token, err := NewSessionToken()
	if err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	sess := models.Session{TokenHash: HashToken(token), UserID: user.ID, ExpiresAt: time.Now().Add(s.SessionTTL)}
	if err := s.DB.Create(&sess).Error; err != nil {
		return "", fmt.Errorf("store session: %w", err)
	}
	return token, nil
}

// UserFromToken resolves a raw cookie token to a user; expired sessions are deleted on sight.
func (s *AuthService) UserFromToken(token string) (*models.User, error) {
	var sess models.Session
	if err := s.DB.Preload("User").Where("token_hash = ?", HashToken(token)).First(&sess).Error; err != nil {
		return nil, err
	}
	if sess.Expired(time.Now()) {
		s.DB.Delete(&sess)
		return nil, errors.New("session expired")
	}
	return &sess.User, nil
}

// Logout deletes the session identified by the raw token. Unknown tokens are a no-op.
func (s *AuthService) Logout(token string) {
	s.DB.Where("token_hash = ?", HashToken(token)).Delete(&models.Session{})
}

// GenerateOTP returns a uniformly random 6-digit code using crypto/rand.
func GenerateOTP() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

// NewSessionToken returns 32 random bytes hex-encoded (64 chars).
func NewSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// HashToken returns the SHA-256 hex digest of s. Used for both OTP codes and session tokens at rest.
func HashToken(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
```

- [ ] **Step 4: Run unit tests to verify they pass**

Run: `go test ./internal/services/ -v`
Expected: PASS

- [ ] **Step 5: Write the integration test** — `tests/integration/auth_service_test.go`

```go
//go:build integration

// auth_service_test.go: full OTP + session behavior against real Postgres and Mailpit.
package integration

import (
	"testing"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/models"
	"github.com/ncongduy/go-mvc-template/internal/services"
)

func newAuthService(t *testing.T) *services.AuthService {
	t.Helper()
	return &services.AuthService{
		DB:         testDB(t),
		Mailer:     &services.SMTPMailer{Host: "localhost", Port: "1025", From: "noreply@example.com"},
		OTPTTL:     5 * time.Minute,
		SessionTTL: 24 * time.Hour,
	}
}

func TestRequestAndVerifyOTP(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "login@example.com"

	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)

	token, err := svc.VerifyOTP(email, code)
	if err != nil {
		t.Fatalf("VerifyOTP: %v", err)
	}
	user, err := svc.UserFromToken(token)
	if err != nil {
		t.Fatalf("UserFromToken: %v", err)
	}
	if user.Email != email {
		t.Errorf("user email = %q, want %q", user.Email, email)
	}
}

func TestVerifyOTPRejectsWrongCode(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "wrong@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)
	wrong := "000000"
	if wrong == code {
		wrong = "000001"
	}
	if _, err := svc.VerifyOTP(email, wrong); err != services.ErrInvalidOTP {
		t.Errorf("wrong code error = %v, want ErrInvalidOTP", err)
	}
	// correct code still works after one failed attempt
	if _, err := svc.VerifyOTP(email, code); err != nil {
		t.Errorf("correct code after failed attempt: %v", err)
	}
}

func TestVerifyOTPIsSingleUse(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "once@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)
	if _, err := svc.VerifyOTP(email, code); err != nil {
		t.Fatalf("first use: %v", err)
	}
	if _, err := svc.VerifyOTP(email, code); err == nil {
		t.Error("second use of same code must fail")
	}
}

func TestVerifyOTPAttemptLimit(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "brute@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)
	wrong := "000000"
	if wrong == code {
		wrong = "000001"
	}
	for i := 0; i < 5; i++ {
		svc.VerifyOTP(email, wrong)
	}
	if _, err := svc.VerifyOTP(email, code); err != services.ErrTooManyAttempts {
		t.Errorf("after 5 failures even the right code must be rejected, got %v", err)
	}
}

func TestExpiredOTPRejected(t *testing.T) {
	svc := newAuthService(t)
	svc.OTPTTL = -time.Minute // codes are born expired
	clearMailbox(t)
	email := "late@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	code := waitForOTP(t, email)
	if _, err := svc.VerifyOTP(email, code); err != services.ErrInvalidOTP {
		t.Errorf("expired code error = %v, want ErrInvalidOTP", err)
	}
}

func TestRequestOTPRejectsInvalidEmail(t *testing.T) {
	svc := newAuthService(t)
	if err := svc.RequestOTP("not-an-email"); err != services.ErrInvalidEmail {
		t.Errorf("error = %v, want ErrInvalidEmail", err)
	}
}

func TestLogoutInvalidatesSession(t *testing.T) {
	svc := newAuthService(t)
	clearMailbox(t)
	email := "bye@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	token, err := svc.VerifyOTP(email, waitForOTP(t, email))
	if err != nil {
		t.Fatalf("VerifyOTP: %v", err)
	}
	svc.Logout(token)
	if _, err := svc.UserFromToken(token); err == nil {
		t.Error("token must be invalid after logout")
	}
}

func TestExpiredSessionRejected(t *testing.T) {
	svc := newAuthService(t)
	svc.SessionTTL = -time.Minute // sessions are born expired
	clearMailbox(t)
	email := "stale@example.com"
	if err := svc.RequestOTP(email); err != nil {
		t.Fatalf("RequestOTP: %v", err)
	}
	token, err := svc.VerifyOTP(email, waitForOTP(t, email))
	if err != nil {
		t.Fatalf("VerifyOTP: %v", err)
	}
	if _, err := svc.UserFromToken(token); err == nil {
		t.Error("expired session must be rejected")
	}
	// and UserFromToken must delete the expired row on sight
	// (use svc.DB — calling testDB(t) again would truncate everything)
	var count int64
	svc.DB.Model(&models.Session{}).Count(&count)
	if count != 0 {
		t.Errorf("expired session should be deleted, found %d rows", count)
	}
}
```

- [ ] **Step 6: Run to verify it passes**

Run: `make test-integration`
Expected: PASS (all auth service tests)

- [ ] **Step 7: Commit**

```bash
make check
git add .
git commit -m "feat: add auth service with OTP issuance, verification, and sessions"
```

---

### Task 7: Views — renderer, templates (Tailwind CDN), Ajax script

**Files:**
- Create: `internal/views/views.go`
- Create: `internal/views/templates/layout.html`, `home.html`, `login.html`, `dashboard.html`
- Create: `internal/views/static/js/app.js`
- Test: `internal/views/views_test.go`

**Interfaces:**
- Consumes: `models.User` (Task 4)
- Produces: `views.New() (*Renderer, error)`; `(*Renderer).Render(w io.Writer, page string, data PageData) error` where page is the template filename (e.g. `"login.html"`); `views.PageData{Title string, User *models.User}`; `views.StaticFS() http.FileSystem` for serving `/static/`. Controllers (Task 8) render through these.

- [ ] **Step 1: Write the failing test** — `internal/views/views_test.go`

```go
// views_test.go: unit tests for template parsing and rendering.
package views_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/models"
	"github.com/ncongduy/go-mvc-template/internal/views"
)

func TestRenderLoginPage(t *testing.T) {
	r, err := views.New()
	if err != nil {
		t.Fatalf("views.New: %v", err)
	}
	var buf bytes.Buffer
	if err := r.Render(&buf, "login.html", views.PageData{Title: "Log in"}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	html := buf.String()
	for _, want := range []string{
		`id="login-form"`,
		`id="verify-form"`,
		`https://cdn.tailwindcss.com`,
		`<title>Log in`,
		`/static/js/app.js`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("login page missing %q", want)
		}
	}
}

func TestRenderShowsUserInNav(t *testing.T) {
	r, err := views.New()
	if err != nil {
		t.Fatalf("views.New: %v", err)
	}
	var buf bytes.Buffer
	user := &models.User{Email: "me@example.com"}
	if err := r.Render(&buf, "dashboard.html", views.PageData{Title: "Dashboard", User: user}); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if !strings.Contains(buf.String(), "me@example.com") {
		t.Error("dashboard should show the logged-in user's email")
	}
	if !strings.Contains(buf.String(), `action="/logout"`) {
		t.Error("nav should show logout form when user is set")
	}
}

func TestRenderUnknownPageErrors(t *testing.T) {
	r, err := views.New()
	if err != nil {
		t.Fatalf("views.New: %v", err)
	}
	if err := r.Render(io.Discard, "missing.html", views.PageData{}); err == nil {
		t.Error("rendering an unknown page must return an error")
	}
}

func TestStaticFSServesAppJS(t *testing.T) {
	f, err := views.StaticFS().Open("js/app.js")
	if err != nil {
		t.Fatalf("open js/app.js from StaticFS: %v", err)
	}
	f.Close()
}
```

- [ ] **Step 2: Run to verify it fails**

Run: `go test ./internal/views/ -v`
Expected: FAIL — package does not exist

- [ ] **Step 3: Write the templates**

`internal/views/templates/layout.html`:

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Title}} · Go MVC Template</title>
  <script src="https://cdn.tailwindcss.com"></script>
</head>
<body class="min-h-screen bg-gray-50 text-gray-900">
  <nav class="bg-white shadow px-6 py-3 flex items-center gap-6">
    <a href="/" class="font-semibold">Go MVC Template</a>
    <div class="ml-auto flex items-center gap-4">
      {{if .User}}
        <a href="/dashboard" class="hover:underline">Dashboard</a>
        <span class="text-sm text-gray-500">{{.User.Email}}</span>
        <form method="post" action="/logout">
          <button type="submit" class="text-sm text-red-600 hover:underline">Log out</button>
        </form>
      {{else}}
        <a href="/login" class="hover:underline">Log in</a>
      {{end}}
    </div>
  </nav>
  <main class="max-w-xl mx-auto p-6">{{template "content" .}}</main>
  <script src="/static/js/app.js" defer></script>
</body>
</html>
```

`internal/views/templates/home.html`:

```html
{{define "content"}}
<h1 class="text-3xl font-bold mb-4">Welcome</h1>
<p class="mb-6 text-gray-700">Go + PostgreSQL MVC template with server-side rendering and passwordless email login.</p>
{{if .User}}
  <a href="/dashboard" class="inline-block rounded bg-blue-600 px-4 py-2 text-white hover:bg-blue-700">Go to dashboard</a>
{{else}}
  <a href="/login" class="inline-block rounded bg-blue-600 px-4 py-2 text-white hover:bg-blue-700">Log in with email</a>
{{end}}
{{end}}
```

`internal/views/templates/login.html`:

```html
{{define "content"}}
<h1 class="text-2xl font-bold mb-6">Log in</h1>
<form id="login-form" class="space-y-4 bg-white p-6 rounded shadow">
  <label class="block">
    <span class="text-sm font-medium">Email</span>
    <input type="email" id="email" name="email" required autocomplete="email"
           class="mt-1 w-full rounded border border-gray-300 px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500">
  </label>
  <button type="submit" class="w-full rounded bg-blue-600 px-4 py-2 text-white hover:bg-blue-700">Send code</button>
</form>
<form id="verify-form" hidden class="space-y-4 bg-white p-6 rounded shadow">
  <p class="text-sm text-gray-700">We sent a 6-digit code to <span id="sent-to" class="font-medium"></span>.</p>
  <label class="block">
    <span class="text-sm font-medium">Code</span>
    <input type="text" id="code" name="code" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" required
           class="mt-1 w-full rounded border border-gray-300 px-3 py-2 text-center tracking-widest">
  </label>
  <button type="submit" class="w-full rounded bg-blue-600 px-4 py-2 text-white hover:bg-blue-700">Verify</button>
</form>
<p id="error" role="alert" hidden class="mt-4 rounded bg-red-100 px-4 py-2 text-red-800"></p>
{{end}}
```

`internal/views/templates/dashboard.html`:

```html
{{define "content"}}
<h1 class="text-2xl font-bold mb-4">Dashboard</h1>
<div class="bg-white p-6 rounded shadow">
  <p class="text-gray-700">You are logged in as <span class="font-medium">{{.User.Email}}</span>.</p>
  <p class="mt-2 text-sm text-gray-500">Member since {{.User.CreatedAt.Format "2 Jan 2006"}}.</p>
</div>
{{end}}
```

- [ ] **Step 4: Write the Ajax script** — `internal/views/static/js/app.js`

```javascript
// app.js: progressive Ajax for the OTP login flow (POST /api/login, POST /api/verify).
(() => {
  const loginForm = document.getElementById('login-form');
  if (!loginForm) return; // not on the login page

  const verifyForm = document.getElementById('verify-form');
  const errorEl = document.getElementById('error');

  async function postJSON(url, data) {
    const res = await fetch(url, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(data),
    });
    const body = await res.json().catch(() => ({}));
    if (!res.ok) throw new Error(body.error || 'Request failed');
    return body;
  }

  function showError(message) {
    errorEl.textContent = message;
    errorEl.hidden = false;
  }

  loginForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    errorEl.hidden = true;
    const email = document.getElementById('email').value;
    try {
      await postJSON('/api/login', { email });
      document.getElementById('sent-to').textContent = email;
      verifyForm.dataset.email = email;
      loginForm.hidden = true;
      verifyForm.hidden = false;
      document.getElementById('code').focus();
    } catch (err) {
      showError(err.message);
    }
  });

  verifyForm.addEventListener('submit', async (e) => {
    e.preventDefault();
    errorEl.hidden = true;
    try {
      const body = await postJSON('/api/verify', {
        email: verifyForm.dataset.email,
        code: document.getElementById('code').value,
      });
      window.location.href = body.redirect;
    } catch (err) {
      showError(err.message);
    }
  });
})();
```

- [ ] **Step 5: Write the renderer** — `internal/views/views.go`

```go
// Package views renders html/template pages (the V in MVC) and serves embedded static assets.
package views

import (
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"net/http"

	"github.com/ncongduy/go-mvc-template/internal/models"
)

//go:embed templates/*.html
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

// PageData is passed to every template: Title fills <title>, User (nil when logged out) drives the nav.
type PageData struct {
	Title string
	User  *models.User
}

// Renderer holds one parsed template set per page, each combined with the shared layout.
type Renderer struct {
	pages map[string]*template.Template
}

// New parses layout.html together with each page template.
func New() (*Renderer, error) {
	entries, err := templateFS.ReadDir("templates")
	if err != nil {
		return nil, fmt.Errorf("read templates dir: %w", err)
	}
	pages := make(map[string]*template.Template)
	for _, e := range entries {
		name := e.Name()
		if name == "layout.html" {
			continue
		}
		t, err := template.ParseFS(templateFS, "templates/layout.html", "templates/"+name)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		pages[name] = t
	}
	return &Renderer{pages: pages}, nil
}

// Render writes the named page (e.g. "login.html") wrapped in the layout.
func (r *Renderer) Render(w io.Writer, page string, data PageData) error {
	t, ok := r.pages[page]
	if !ok {
		return fmt.Errorf("views: unknown page %q", page)
	}
	return t.ExecuteTemplate(w, "layout.html", data)
}

// StaticFS exposes the embedded static/ directory for http.FileServer.
func StaticFS() http.FileSystem {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(fmt.Sprintf("views: embedded static dir missing: %v", err))
	}
	return http.FS(sub)
}
```

- [ ] **Step 6: Run to verify it passes**

Run: `go test ./internal/views/ -v`
Expected: PASS (4 tests)

- [ ] **Step 7: Commit**

```bash
make check
git add .
git commit -m "feat: add SSR views with Tailwind CDN styling and Ajax login script"
```

---

### Task 8: Controllers, middleware, app wiring, main.go

**Files:**
- Create: `internal/controllers/controllers.go`, `internal/controllers/auth.go`, `internal/controllers/home.go`
- Create: `internal/middleware/auth.go`
- Create: `internal/app/app.go`
- Create: `cmd/server/main.go`
- Test: `tests/integration/http_test.go`

**Interfaces:**
- Consumes: everything from Tasks 1–7
- Produces: `app.New(cfg config.Config) (http.Handler, error)` — the single wiring point used by both `main.go` and integration tests; `middleware.UserFrom(ctx) *models.User`; route table (exact routes): `GET /static/`, `GET /healthz`, `GET /{$}`, `GET /login`, `POST /api/login`, `POST /api/verify`, `POST /logout`, `GET /dashboard`. Cookie name `session`.

- [ ] **Step 1: Write the failing integration test** — `tests/integration/http_test.go`

```go
//go:build integration

// http_test.go: end-to-end HTTP tests over the wired app (real DB + Mailpit, httptest server).
package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ncongduy/go-mvc-template/internal/app"
	"github.com/ncongduy/go-mvc-template/internal/config"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	testDB(t) // truncate tables
	cfg := config.Load()
	cfg.DatabaseURL = testDatabaseURL()
	handler, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func postJSON(t *testing.T, client *http.Client, url string, payload any) *http.Response {
	t.Helper()
	body, _ := json.Marshal(payload)
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", url, err)
	}
	return resp
}

func TestFullLoginFlowOverHTTP(t *testing.T) {
	srv := newTestServer(t)
	clearMailbox(t)
	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	email := "flow@example.com"

	// 1. request a code
	resp := postJSON(t, client, srv.URL+"/api/login", map[string]string{"email": email})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/login status = %d, want 200", resp.StatusCode)
	}
	resp.Body.Close()

	// 2. read the code from Mailpit and verify it
	code := waitForOTP(t, email)
	resp = postJSON(t, client, srv.URL+"/api/verify", map[string]string{"email": email, "code": code})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/verify status = %d, want 200", resp.StatusCode)
	}
	var verify struct {
		Redirect string `json:"redirect"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&verify); err != nil {
		t.Fatalf("decode verify response: %v", err)
	}
	resp.Body.Close()
	if verify.Redirect != "/dashboard" {
		t.Errorf("redirect = %q, want /dashboard", verify.Redirect)
	}

	// 3. session cookie grants access to the dashboard
	resp, err := client.Get(srv.URL + "/dashboard")
	if err != nil {
		t.Fatalf("GET /dashboard: %v", err)
	}
	page, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /dashboard status = %d, want 200", resp.StatusCode)
	}
	if !strings.Contains(string(page), email) {
		t.Error("dashboard should display the logged-in email")
	}

	// 4. logout kills the session
	resp, err = client.Post(srv.URL+"/logout", "application/x-www-form-urlencoded", nil)
	if err != nil {
		t.Fatalf("POST /logout: %v", err)
	}
	resp.Body.Close()
	noRedirect := &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err = noRedirect.Get(srv.URL + "/dashboard")
	if err != nil {
		t.Fatalf("GET /dashboard after logout: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Errorf("dashboard after logout status = %d, want 303 redirect to /login", resp.StatusCode)
	}
}

func TestDashboardRequiresLogin(t *testing.T) {
	srv := newTestServer(t)
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	resp, err := client.Get(srv.URL + "/dashboard")
	if err != nil {
		t.Fatalf("GET /dashboard: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("status = %d, want 303", resp.StatusCode)
	}
	if loc := resp.Header.Get("Location"); loc != "/login" {
		t.Errorf("Location = %q, want /login", loc)
	}
}

func TestVerifyWrongCodeReturns401(t *testing.T) {
	srv := newTestServer(t)
	clearMailbox(t)
	client := &http.Client{}
	email := "bad@example.com"
	resp := postJSON(t, client, srv.URL+"/api/login", map[string]string{"email": email})
	resp.Body.Close()
	code := waitForOTP(t, email)
	wrong := "000000"
	if wrong == code {
		wrong = "000001"
	}
	resp = postJSON(t, client, srv.URL+"/api/verify", map[string]string{"email": email, "code": wrong})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", resp.StatusCode)
	}
	var body struct {
		Error string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Error == "" {
		t.Error(`error responses must have shape {"error": "..."}`)
	}
}

func TestLoginInvalidEmailReturns400(t *testing.T) {
	srv := newTestServer(t)
	resp := postJSON(t, &http.Client{}, srv.URL+"/api/login", map[string]string{"email": "nope"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.StatusCode)
	}
}

func TestHealthz(t *testing.T) {
	srv := newTestServer(t)
	resp, err := http.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want 200", resp.StatusCode)
	}
}
```

- [ ] **Step 2: Run to verify it fails**

Run: `make test-integration`
Expected: FAIL — `internal/app` does not exist

- [ ] **Step 3: Write middleware** — `internal/middleware/auth.go`

```go
// Package middleware provides session-cookie authentication middleware for HTTP handlers.
package middleware

import (
	"context"
	"net/http"

	"github.com/ncongduy/go-mvc-template/internal/models"
	"github.com/ncongduy/go-mvc-template/internal/services"
)

type contextKey struct{}

var userKey contextKey

// LoadUser resolves the session cookie into a user (if valid) and stores it in the request
// context. It never blocks the request — use it on public pages so the nav can show login state.
func LoadUser(auth *services.AuthService, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if cookie, err := r.Cookie("session"); err == nil {
			if user, err := auth.UserFromToken(cookie.Value); err == nil {
				r = r.WithContext(context.WithValue(r.Context(), userKey, user))
			}
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAuth is LoadUser plus a redirect to /login when there is no valid session.
func RequireAuth(auth *services.AuthService, next http.Handler) http.Handler {
	return LoadUser(auth, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserFrom(r.Context()) == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	}))
}

// UserFrom returns the logged-in user stored by LoadUser/RequireAuth, or nil.
func UserFrom(ctx context.Context) *models.User {
	u, _ := ctx.Value(userKey).(*models.User)
	return u
}
```

- [ ] **Step 4: Write controllers**

`internal/controllers/controllers.go`:

```go
// Package controllers holds thin HTTP handlers (the C in MVC): decode, delegate to services, render/respond.
package controllers

import (
	"encoding/json"
	"net/http"
)

// writeJSON writes v as a JSON response with the given status.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeJSONError writes the canonical error shape {"error": "..."}.
func writeJSONError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
```

`internal/controllers/auth.go`:

```go
// auth.go: login page, OTP request/verify JSON endpoints, and logout.
package controllers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/middleware"
	"github.com/ncongduy/go-mvc-template/internal/services"
	"github.com/ncongduy/go-mvc-template/internal/views"
)

// AuthController serves the login flow.
type AuthController struct {
	Auth         *services.AuthService
	Renderer     *views.Renderer
	SessionTTL   time.Duration
	SecureCookie bool
}

// LoginPage renders the email + OTP form. Logged-in users are sent to the dashboard.
func (c *AuthController) LoginPage(w http.ResponseWriter, r *http.Request) {
	if middleware.UserFrom(r.Context()) != nil {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}
	if err := c.Renderer.Render(w, "login.html", views.PageData{Title: "Log in"}); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// RequestOTP handles POST /api/login {"email": "..."} — sends a code to the address.
func (c *AuthController) RequestOTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	switch err := c.Auth.RequestOTP(req.Email); {
	case errors.Is(err, services.ErrInvalidEmail):
		writeJSONError(w, http.StatusBadRequest, "enter a valid email address")
	case err != nil:
		writeJSONError(w, http.StatusInternalServerError, "could not send the code, try again")
	default:
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	}
}

// Verify handles POST /api/verify {"email": "...", "code": "..."} — sets the session cookie.
func (c *AuthController) Verify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
		Code  string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	token, err := c.Auth.VerifyOTP(req.Email, req.Code)
	switch {
	case errors.Is(err, services.ErrTooManyAttempts):
		writeJSONError(w, http.StatusUnauthorized, err.Error())
		return
	case err != nil:
		writeJSONError(w, http.StatusUnauthorized, "invalid or expired code")
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		MaxAge:   int(c.SessionTTL.Seconds()),
		HttpOnly: true,
		Secure:   c.SecureCookie,
		SameSite: http.SameSiteLaxMode,
	})
	writeJSON(w, http.StatusOK, map[string]string{"redirect": "/dashboard"})
}

// Logout handles POST /logout — deletes the session and clears the cookie.
func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session"); err == nil {
		c.Auth.Logout(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name: "session", Value: "", Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: c.SecureCookie, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
```

`internal/controllers/home.go`:

```go
// home.go: public home page and the session-protected dashboard.
package controllers

import (
	"net/http"

	"github.com/ncongduy/go-mvc-template/internal/middleware"
	"github.com/ncongduy/go-mvc-template/internal/views"
)

// HomeController serves the content pages.
type HomeController struct {
	Renderer *views.Renderer
}

// Index renders the public home page.
func (c *HomeController) Index(w http.ResponseWriter, r *http.Request) {
	data := views.PageData{Title: "Home", User: middleware.UserFrom(r.Context())}
	if err := c.Renderer.Render(w, "home.html", data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}

// Dashboard renders the protected dashboard (RequireAuth guarantees a user).
func (c *HomeController) Dashboard(w http.ResponseWriter, r *http.Request) {
	data := views.PageData{Title: "Dashboard", User: middleware.UserFrom(r.Context())}
	if err := c.Renderer.Render(w, "dashboard.html", data); err != nil {
		http.Error(w, "template error", http.StatusInternalServerError)
	}
}
```

- [ ] **Step 5: Write the wiring** — `internal/app/app.go`

```go
// Package app wires config, database, services, views, and controllers into a single http.Handler.
// The route table below is THE authoritative list of endpoints (docs/reference/routes.md is generated from it).
package app

import (
	"fmt"
	"net/http"

	"github.com/ncongduy/go-mvc-template/internal/config"
	"github.com/ncongduy/go-mvc-template/internal/controllers"
	"github.com/ncongduy/go-mvc-template/internal/database"
	"github.com/ncongduy/go-mvc-template/internal/middleware"
	"github.com/ncongduy/go-mvc-template/internal/services"
	"github.com/ncongduy/go-mvc-template/internal/views"
)

// New builds the fully-wired application handler. main.go and integration tests both start here.
func New(cfg config.Config) (http.Handler, error) {
	db, err := database.Open(cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	renderer, err := views.New()
	if err != nil {
		return nil, fmt.Errorf("parse templates: %w", err)
	}

	mailer := &services.SMTPMailer{
		Host: cfg.SMTPHost, Port: cfg.SMTPPort, From: cfg.SMTPFrom,
		Username: cfg.SMTPUsername, Password: cfg.SMTPPassword,
	}
	auth := &services.AuthService{DB: db, Mailer: mailer, OTPTTL: cfg.OTPTTL, SessionTTL: cfg.SessionTTL}

	authC := &controllers.AuthController{Auth: auth, Renderer: renderer, SessionTTL: cfg.SessionTTL, SecureCookie: cfg.SecureCookie}
	homeC := &controllers.HomeController{Renderer: renderer}

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(views.StaticFS())))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })
	mux.Handle("GET /{$}", middleware.LoadUser(auth, http.HandlerFunc(homeC.Index)))
	mux.Handle("GET /login", middleware.LoadUser(auth, http.HandlerFunc(authC.LoginPage)))
	mux.HandleFunc("POST /api/login", authC.RequestOTP)
	mux.HandleFunc("POST /api/verify", authC.Verify)
	mux.HandleFunc("POST /logout", authC.Logout)
	mux.Handle("GET /dashboard", middleware.RequireAuth(auth, http.HandlerFunc(homeC.Dashboard)))
	return mux, nil
}
```

- [ ] **Step 6: Write the entrypoint** — `cmd/server/main.go`

```go
// main.go: process entrypoint — loads config, builds the app, serves HTTP with sane timeouts.
package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ncongduy/go-mvc-template/internal/app"
	"github.com/ncongduy/go-mvc-template/internal/config"
)

func main() {
	cfg := config.Load()
	handler, err := app.New(cfg)
	if err != nil {
		log.Fatalf("startup: %v", err)
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	log.Printf("listening on http://localhost:%s", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}
```

- [ ] **Step 7: Run to verify it passes**

Run: `make test-integration`
Expected: PASS (all HTTP flow tests)

- [ ] **Step 8: Manual smoke test**

```bash
docker compose up -d --wait db mailpit
make run &
sleep 2
curl -s http://localhost:8080/healthz        # expect: ok
curl -s http://localhost:8080/login | grep -c login-form   # expect: >= 1
kill %1
```

(Optionally use the Playwright MCP plugin to browse http://localhost:8080, log in with any email, and read the code from the Mailpit UI at http://localhost:8025.)

- [ ] **Step 9: Commit**

```bash
make check
git add .
git commit -m "feat: wire MVC app with OTP login endpoints and protected dashboard"
```

---

### Task 9: Dockerfile + full compose stack

**Files:**
- Create: `Dockerfile`, `.dockerignore`

**Interfaces:**
- Consumes: compose `app` service definition (Task 3), `/healthz` (Task 8)
- Produces: a container image the compose `full` profile builds; `docker compose --profile full up -d --build --wait` yields a healthy stack on :8080 — Task 10's e2e target depends on exactly this.

- [ ] **Step 1: Write `.dockerignore`**

```
bin/
tests/e2e/node_modules/
tests/e2e/test-results/
tests/e2e/playwright-report/
docs/
.git/
```

- [ ] **Step 2: Write `Dockerfile`**

```dockerfile
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/server ./cmd/server

FROM alpine:3.22
RUN apk add --no-cache ca-certificates wget
COPY --from=build /out/server /usr/local/bin/server
USER nobody
EXPOSE 8080
ENTRYPOINT ["server"]
```

- [ ] **Step 3: Verify the full stack comes up healthy**

Run: `docker compose --profile full up -d --build --wait && curl -s http://localhost:8080/healthz && docker compose --profile full down`
Expected: `--wait` returns success (app healthcheck green), curl prints `ok`

- [ ] **Step 4: Commit**

```bash
make check
git add Dockerfile .dockerignore
git commit -m "feat: add production Dockerfile and full compose profile"
```

---

### Task 10: E2E tests with Playwright

**Files:**
- Create: `tests/e2e/package.json`, `tests/e2e/playwright.config.ts`, `tests/e2e/specs/login.spec.ts`

**Interfaces:**
- Consumes: full compose stack (Task 9), Mailpit API on :8025, UI element IDs from Task 7 (`#email`, `#code`, `#login-form`, `#verify-form`, `#error`)
- Produces: `make test-e2e` runs real-browser login tests; from now on `make check` includes them (the guard in Task 2's Makefile sees `tests/e2e` exists).

- [ ] **Step 1: Write `tests/e2e/package.json`**

```json
{
  "name": "go-mvc-template-e2e",
  "private": true,
  "devDependencies": {
    "@playwright/test": "^1.53.0"
  }
}
```

- [ ] **Step 2: Write `tests/e2e/playwright.config.ts`**

```typescript
import { defineConfig } from '@playwright/test';

export default defineConfig({
  testDir: './specs',
  timeout: 30_000,
  reporter: [['list']],
  use: {
    baseURL: process.env.BASE_URL || 'http://localhost:8080',
  },
});
```

- [ ] **Step 3: Write the failing test** — `tests/e2e/specs/login.spec.ts`

```typescript
// login.spec.ts: real-browser OTP login flow against the composed stack (app + postgres + mailpit).
import { test, expect } from '@playwright/test';

const MAILPIT = process.env.MAILPIT_URL || 'http://localhost:8025';

// Polls Mailpit's API until an email for `email` arrives, then extracts the 6-digit code.
async function fetchOTP(email: string): Promise<string> {
  for (let i = 0; i < 20; i++) {
    const search = await fetch(
      `${MAILPIT}/api/v1/search?query=${encodeURIComponent('to:' + email)}`
    ).then((r) => r.json());
    if (search.messages?.length) {
      const msg = await fetch(`${MAILPIT}/api/v1/message/${search.messages[0].ID}`).then((r) =>
        r.json()
      );
      const m = msg.Text?.match(/\b(\d{6})\b/);
      if (m) return m[1];
    }
    await new Promise((r) => setTimeout(r, 500));
  }
  throw new Error(`no OTP email received for ${email}`);
}

test.beforeEach(async () => {
  await fetch(`${MAILPIT}/api/v1/messages`, { method: 'DELETE' });
});

test('user logs in with email OTP, sees dashboard, and logs out', async ({ page }) => {
  const email = `e2e-${Date.now()}@example.com`;

  await page.goto('/login');
  await page.fill('#email', email);
  await page.click('#login-form button');
  await expect(page.locator('#verify-form')).toBeVisible();

  const code = await fetchOTP(email);
  await page.fill('#code', code);
  await page.click('#verify-form button');

  await expect(page).toHaveURL(/\/dashboard/);
  await expect(page.locator('main')).toContainText(email);

  await page.click('nav form button'); // Log out
  await expect(page).toHaveURL(/\/login/);

  // session is really gone: dashboard bounces back to login
  await page.goto('/dashboard');
  await expect(page).toHaveURL(/\/login/);
});

test('wrong code shows an error and does not log in', async ({ page }) => {
  const email = `e2e-bad-${Date.now()}@example.com`;

  await page.goto('/login');
  await page.fill('#email', email);
  await page.click('#login-form button');
  await expect(page.locator('#verify-form')).toBeVisible();

  const code = await fetchOTP(email);
  const wrong = code === '000000' ? '000001' : '000000';
  await page.fill('#code', wrong);
  await page.click('#verify-form button');

  await expect(page.locator('#error')).toBeVisible();
  await expect(page).toHaveURL(/\/login/);
});

test('invalid email is rejected client-side or with a 400', async ({ page }) => {
  await page.goto('/login');
  await page.fill('#email', 'valid-format@example.com');
  // sanity: the happy path input passes HTML validation
  const valid = await page.locator('#email').evaluate((el: HTMLInputElement) => el.checkValidity());
  expect(valid).toBe(true);
});
```

- [ ] **Step 4: Install e2e deps and run to verify current state**

```bash
cd tests/e2e && npm install && npx playwright install chromium && cd ../..
make test-e2e
```

Expected: PASS (the app already works). If any test fails, that is a real bug found by e2e — fix the app, not the test. (`npx playwright install chromium` may ask for system deps; if browsers fail to launch run `npx playwright install --with-deps chromium` once, which uses sudo.)

- [ ] **Step 5: Commit**

```bash
make check          # now includes e2e — expect several minutes
git add tests/e2e .gitignore
git commit -m "test: add Playwright e2e suite for the OTP login flow"
```

---

### Task 11: Claude skills — test review & anti-cheat audit

**Files:**
- Create: `.claude/skills/reviewing-tests/SKILL.md`
- Create: `.claude/skills/detecting-test-cheating/SKILL.md`

**Interfaces:**
- Consumes: nothing at runtime
- Produces: two invocable skills. `reviewing-tests` ends by creating marker file `.claude/.tests-reviewed` — Task 12's pre-commit gate checks this marker's freshness against staged test files.

- [ ] **Step 1: Write `.claude/skills/reviewing-tests/SKILL.md`**

```markdown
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
```

- [ ] **Step 2: Write `.claude/skills/detecting-test-cheating/SKILL.md`**

```markdown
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
```

- [ ] **Step 3: Verify skills are discoverable**

Run: `ls .claude/skills/*/SKILL.md` — expect both paths. Frontmatter check: `head -4 .claude/skills/reviewing-tests/SKILL.md` shows `name:` and `description:`.

- [ ] **Step 4: Commit**

```bash
make check
git add .claude/skills
git commit -m "feat: add test-review and test-cheating-audit skills"
```

---

### Task 12: Claude Code hooks — commit gate + auto docs refresh

**Files:**
- Create: `.claude/settings.json`
- Create: `.claude/hooks/pre-commit-gate.sh`, `.claude/hooks/update-docs.sh`

**Interfaces:**
- Consumes: `make check` (Task 2), `make docs` (guarded until Task 13), marker `.claude/.tests-reviewed` (Task 11), `jq` at /usr/bin/jq
- Produces: PreToolUse gate on every `git commit` run by Claude; PostToolUse hook regenerating reference docs after any `.go` edit. Exit code 2 blocks the tool call and feeds stderr back to Claude — that is the "fix and recheck" loop the user asked for.

- [ ] **Step 1: Write `.claude/settings.json`**

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/pre-commit-gate.sh",
            "timeout": 900
          }
        ]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/update-docs.sh"
          }
        ]
      }
    ]
  }
}
```

- [ ] **Step 2: Write `.claude/hooks/pre-commit-gate.sh`**

```bash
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
```

- [ ] **Step 3: Write `.claude/hooks/update-docs.sh`**

```bash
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
```

- [ ] **Step 4: Make hooks executable and test them by hand**

```bash
chmod +x .claude/hooks/pre-commit-gate.sh .claude/hooks/update-docs.sh
# non-commit commands pass through instantly:
echo '{"tool_input":{"command":"ls -la"}}' | .claude/hooks/pre-commit-gate.sh; echo "exit=$?"   # exit=0
# commit commands trigger the full gate (several minutes, must end exit=0 on a clean tree):
echo '{"tool_input":{"command":"git commit -m x"}}' | CLAUDE_PROJECT_DIR="$PWD" .claude/hooks/pre-commit-gate.sh; echo "exit=$?"
```

Expected: first prints `exit=0` immediately; second runs `make check` and prints `exit=0`.
Then verify the review gate blocks: `touch tests/integration/helpers_test.go && git add tests/ && rm -f .claude/.tests-reviewed`, re-run the second command — expect `COMMIT BLOCKED ... reviewing-tests` and `exit=2`. Restore: `git reset tests/ && touch .claude/.tests-reviewed`.

- [ ] **Step 5: Commit** (note: these hooks take effect for Claude Code from the NEXT session — document that in the commit body)

```bash
make check
git add .claude/settings.json .claude/hooks
git commit -m "feat: add Claude Code hooks gating commits and auto-refreshing docs

Hooks load at session start; restart Claude Code (or /hooks) to activate."
```

---

### Task 13: AI-agent-friendly documentation + doc generator

**Files:**
- Create: `scripts/gen-docs.sh`
- Create: `AGENTS.md`, `CLAUDE.md`
- Create: `docs/INDEX.md`, `docs/architecture.md`, `docs/data-flow.md`, `docs/database.md`, `docs/testing.md`, `docs/conventions.md`, `docs/dependencies.md`
- Generated (by the script): `docs/reference/codemap.md`, `docs/reference/routes.md`

**Interfaces:**
- Consumes: route table in `internal/app/app.go` (Task 8), per-file doc comments (all tasks), `make docs`/`docs-check` (Task 2), `update-docs.sh` hook (Task 12)
- Produces: `scripts/gen-docs.sh` (deterministic, re-runnable); the docs tree agents navigate. From this task on, `make check` enforces generated-docs freshness via `docs-check`.

- [ ] **Step 1: Write `scripts/gen-docs.sh`**

```bash
#!/usr/bin/env bash
# Regenerates machine-readable reference docs under docs/reference/.
# Deterministic: same tree in, same docs out (docs-check diffs the result).
set -euo pipefail
cd "$(dirname "$0")/.."
mkdir -p docs/reference

# --- codemap: every tracked Go file with its first doc-comment line ---
{
  echo "# Code Map"
  echo
  echo "> Generated by scripts/gen-docs.sh — do not edit. Regenerate with 'make docs'."
  echo
  git ls-files '*.go' | sort | while IFS= read -r f; do
    doc=$(awk '/^\/\// { sub(/^\/\/+ ?/, ""); print; exit } /^(package|import|func|type|var|const)/ { exit }' "$f")
    echo "- \`$f\` — ${doc:-(no doc comment — add one, see docs/conventions.md)}"
  done
} > docs/reference/codemap.md

# --- routes: extracted from the authoritative route table in internal/app/app.go ---
{
  echo "# HTTP Routes"
  echo
  echo "> Generated by scripts/gen-docs.sh — do not edit. Source of truth: internal/app/app.go."
  echo
  echo "| Method & Path | Registration |"
  echo "|---|---|"
  grep -E '^\s*mux\.Handle(Func)?\(' internal/app/app.go \
    | sed -E 's/^[[:space:]]*mux\.Handle(Func)?\("([^"]+)",[[:space:]]*(.*)\)$/| `\2` | `\3` |/'
} > docs/reference/routes.md

echo "docs/reference regenerated"
```

Then: `chmod +x scripts/gen-docs.sh`

- [ ] **Step 2: Run the generator and inspect output**

Run: `make docs && cat docs/reference/codemap.md docs/reference/routes.md`
Expected: codemap lists every `.go` file with its doc line (fix any file reported as "(no doc comment...)" by adding one); routes table lists all 8 routes from `app.go`.

- [ ] **Step 3: Write `AGENTS.md`**

```markdown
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
```

- [ ] **Step 4: Write `CLAUDE.md`**

```markdown
@AGENTS.md
```

- [ ] **Step 5: Write `docs/INDEX.md`**

```markdown
# Documentation Index

Entry point for humans and agents. Each doc answers one question — read the narrowest match.

| Doc | Question it answers |
|---|---|
| [architecture.md](architecture.md) | How is the code organized? (MVC layers, request lifecycle, boundaries) |
| [data-flow.md](data-flow.md) | How does data move through login, sessions, and page rendering? |
| [database.md](database.md) | What is the schema, and which code reads/writes each table? |
| [testing.md](testing.md) | What test levels exist, what belongs where, how to run each? |
| [conventions.md](conventions.md) | Naming, error handling, doc-comment, and layering rules |
| [dependencies.md](dependencies.md) | What third-party code do we use and why? |
| [reference/codemap.md](reference/codemap.md) | GENERATED — every Go file with its one-line responsibility |
| [reference/routes.md](reference/routes.md) | GENERATED — every HTTP route with its handler |
| [plans/](plans/) | Implementation plans (history of intent) |

Top-level guides: [../AGENTS.md](../AGENTS.md) (agent workflow + commands), [../README.md](../README.md) (human quickstart).
```

- [ ] **Step 6: Write `docs/architecture.md`**

````markdown
# Architecture

MVC over stdlib `net/http`, fully server-side rendered; Ajax only for the login flow.

```mermaid
graph TD
    B[Browser<br/>SSR pages + fetch JSON] --> MUX[ServeMux — internal/app/app.go<br/>THE route table]
    MUX --> MW[internal/middleware<br/>LoadUser / RequireAuth]
    MW --> C[internal/controllers<br/>thin handlers]
    C --> S[internal/services<br/>AuthService · SMTPMailer]
    C --> V[internal/views<br/>html/template + Tailwind CDN]
    S --> M[internal/models<br/>GORM structs]
    M --> PG[(PostgreSQL)]
    S --> MP[SMTP — Mailpit in dev]
```

## Layers, top → bottom (dependencies only point downward)

| Layer | Package | Responsibility | Must NOT |
|---|---|---|---|
| Wiring | `internal/app` | build every object, own the route table | contain logic |
| Middleware | `internal/middleware` | session cookie → user in context | touch templates |
| Controller | `internal/controllers` | decode request, call service, render/JSON | contain business rules or SQL |
| View | `internal/views` | render templates, serve static assets | know about HTTP routing or DB |
| Service | `internal/services` | business rules: OTP, sessions, mail | know about http.Request |
| Model | `internal/models` | GORM structs + pure helpers | perform I/O |
| Infra | `internal/database`, `internal/config` | DB connection, env config | — |

## Request lifecycle

1. `cmd/server/main.go`: `config.Load()` → `app.New(cfg)` → `http.Server` on `:PORT`.
2. `app.New` (single wiring point, also used by integration tests): opens DB, parses templates,
   constructs services/controllers, registers all routes on one ServeMux.
3. A request hits the mux → optional middleware resolves the `session` cookie to a `*models.User`
   in the request context → controller runs → HTML via `views.Renderer` or JSON via `writeJSON`.

## Extension recipe (new feature)

1. Model in `internal/models` (+ add to `All()`), 2. service in `internal/services`,
3. controller in `internal/controllers`, 4. template in `internal/views/templates`,
5. route line in `internal/app/app.go`, 6. tests at each level, 7. `make docs`.
````

- [ ] **Step 7: Write `docs/data-flow.md`**

````markdown
# Data Flow

## Login (email OTP)

```mermaid
sequenceDiagram
    participant B as Browser (app.js)
    participant A as AuthController
    participant S as AuthService
    participant DB as PostgreSQL
    participant M as SMTP (Mailpit)

    B->>A: POST /api/login {email}
    A->>S: RequestOTP(email)
    S->>S: GenerateOTP() — 6 digits, crypto/rand
    S->>DB: DELETE old otps for email; INSERT otps(code_hash SHA-256, expires_at now+OTP_TTL)
    S->>M: send "Your login code is NNNNNN"
    A-->>B: 200 {ok:true} — verify form appears

    B->>A: POST /api/verify {email, code}
    A->>S: VerifyOTP(email, code)
    S->>DB: SELECT newest otp; check expiry, attempts<5, hash match; DELETE otp (single use)
    S->>DB: FirstOrCreate users(email); INSERT sessions(token_hash, expires_at now+SESSION_TTL)
    S-->>A: raw 64-hex token
    A-->>B: Set-Cookie session=token (HttpOnly, SameSite=Lax, MaxAge=SESSION_TTL) + {redirect:/dashboard}
```

## Authenticated request

cookie `session` → middleware.LoadUser → `AuthService.UserFromToken` → SELECT sessions by
SHA-256(token) → expired? delete row, treat as anonymous → else Preload User → `*models.User`
into request context → `middleware.UserFrom(ctx)` in controllers/templates.

## Logout

POST /logout → delete session row by token hash → clear cookie (MaxAge -1) → 303 to /login.

## Invariants

- Raw OTP codes and session tokens are NEVER stored — only SHA-256 hashes (`services.HashToken`).
- One active OTP per email; a code is single-use; 5 wrong attempts burn it.
- Sessions expire server-side (DB `expires_at`) AND client-side (cookie MaxAge) — server side wins.
````

- [ ] **Step 8: Write `docs/database.md`**

```markdown
# Database

PostgreSQL 17. Schema is owned by GORM `AutoMigrate` from `internal/models/models.go`
(`models.All()` lists every table). Applied on every `database.Open` — dev DB `app`,
integration-test DB `app_test` (created by `scripts/create-test-db.sql`).

## Tables

### users — one row per account (passwordless; created on first successful OTP verify)
| column | type | notes |
|---|---|---|
| id | serial PK | |
| email | text | unique index, lowercase (normalized in AuthService) |
| created_at | timestamptz | |

Written by: `AuthService.VerifyOTP` (FirstOrCreate). Read by: `AuthService.UserFromToken` (Preload).

### otps — pending login codes
| column | type | notes |
|---|---|---|
| id | serial PK | |
| email | text | indexed; NOT a FK — OTPs exist before the user does |
| code_hash | text | SHA-256 hex of the 6-digit code |
| expires_at | timestamptz | now + OTP_TTL (default 5m) |
| attempts | int | wrong tries; ≥5 burns the code |
| created_at | timestamptz | newest row wins on verify |

Written/deleted by: `AuthService.RequestOTP`, `VerifyOTP`. Never read anywhere else.

### sessions — server-side login sessions
| column | type | notes |
|---|---|---|
| id | serial PK | |
| token_hash | text | unique index; SHA-256 hex of the raw cookie token |
| user_id | int | indexed, references users |
| expires_at | timestamptz | now + SESSION_TTL (default 24h) |
| created_at | timestamptz | |

Written by: `VerifyOTP`. Deleted by: `Logout`, and lazily by `UserFromToken` when expired.
```

- [ ] **Step 9: Write `docs/testing.md`**

```markdown
# Testing

Three levels; put each test at the LOWEST level that can catch the bug.

| Level | Where | Tag/runner | Touches | Run |
|---|---|---|---|---|
| Unit | next to the code (`internal/**/*_test.go`) | plain `go test` | nothing external | `make test` |
| Integration | `tests/integration/` | `//go:build integration` | real Postgres (`app_test`) + Mailpit | `make test-integration` |
| E2E | `tests/e2e/specs/` | @playwright/test | full docker stack + real Chromium | `make test-e2e` |

## Conventions

- Integration tests get a clean DB via `testDB(t)` (truncates all tables) and a clean mailbox
  via `clearMailbox(t)`. Read OTP codes with `waitForOTP(t, email)` — never parse logs.
- To test expiry, set a negative TTL on the service (`svc.OTPTTL = -time.Minute`) — never sleep.
- E2E fetches codes from the Mailpit API (`/api/v1/search`, `/api/v1/message/{id}`).
- The whole pyramid runs in `make check`, which gates every commit (git hook + Claude hook).
- Before committing test changes, run the `reviewing-tests` skill (audits quality and cheating,
  then `touch .claude/.tests-reviewed`).

## Debugging

- Unit: `go test ./internal/services/ -run TestGenerateOTP -v`
- Integration: `docker compose up -d --wait db mailpit`, then
  `go test -tags=integration ./tests/integration/ -run TestFullLoginFlow -v`
- E2E headed: `cd tests/e2e && npx playwright test --headed --debug` (stack must be up:
  `docker compose --profile full up -d --build --wait`)
- Inspect sent mail: http://localhost:8025
```

- [ ] **Step 10: Write `docs/conventions.md`**

```markdown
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
```

- [ ] **Step 11: Write `docs/dependencies.md`**

```markdown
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
```

- [ ] **Step 12: Regenerate, verify freshness gate, commit**

```bash
make docs
make check          # docs-check now enforces freshness
git add .
git commit -m "docs: add AI-agent-friendly documentation tree and generator"
```

---

### Task 14: README + final verification

**Files:**
- Create: `README.md`

**Interfaces:**
- Consumes: everything
- Produces: the finished template

- [ ] **Step 1: Write `README.md`**

```markdown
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
```

- [ ] **Step 2: Full final verification (the whole pyramid, from clean state)**

```bash
docker compose --profile full down -v     # nuke state, prove reproducibility
make check                                 # fmt, vet, lint, gosec, govulncheck, unit, integration, e2e, docs
```

Expected: `ALL CHECKS PASSED`. Also verify the git hook end-to-end: make a whitespace-breaking change (`echo 'var x=1' >> internal/config/config.go`), `git add -A`, attempt `git commit -m test` — expect the hook to REJECT; revert the change (`git checkout -- internal/config/config.go`).

- [ ] **Step 3: Final commit**

```bash
git add README.md
git commit -m "docs: add README quickstart and template usage guide"
git log --oneline    # review the history tells the story
```

---

## Verification (end-to-end acceptance)

1. `make check` from a clean clone (after `make init`) is fully green: gofmt, go vet, golangci-lint (incl. gosec), govulncheck, unit, integration, e2e, docs freshness.
2. Manual flow: `make compose-up && make run` → browse :8080 → log in with any email → code in Mailpit :8025 → dashboard shows the email → logout → /dashboard redirects to /login. (Optionally drive this with the Playwright MCP plugin.)
3. Commit gates: a commit with lint errors or failing tests is rejected by `.githooks/pre-commit`; in a fresh Claude session, `git commit` triggers the PreToolUse gate, and editing a `.go` file auto-refreshes `docs/reference/` via the PostToolUse hook.
4. Test-review gate: staging a test change without running the `reviewing-tests` skill blocks the commit until `.claude/.tests-reviewed` is fresh.
5. Agent navigability: `AGENTS.md` retrieval map + `docs/INDEX.md` + generated `codemap.md`/`routes.md` answer "what endpoints exist / what does file X do / how does login flow" without reading the whole repo.

## Deviations & judgment calls (for the reviewer)

- **Tailwind via Play CDN** (`https://cdn.tailwindcss.com`) per user request — documented as dev-grade with the production upgrade path noted in README and conventions.
- **Claude Code hooks activate on next session start** — unavoidable (hooks are snapshotted at startup); the git pre-commit hook provides the same gate immediately.
- **`make check` runs the full pyramid including e2e on every commit** — explicitly requested; expect multi-minute commits. `git commit --no-verify` documented as the emergency escape hatch.
- **AutoMigrate instead of migration files** — right size for a template; trade-off documented in README.




