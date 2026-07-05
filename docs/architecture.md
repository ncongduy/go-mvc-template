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
