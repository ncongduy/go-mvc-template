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
