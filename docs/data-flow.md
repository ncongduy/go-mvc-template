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
