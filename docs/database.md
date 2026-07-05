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
