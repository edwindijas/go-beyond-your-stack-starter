# Design Document

## Overview

This design adds two features to `apps/server`: `auth` (accounts, sessions, password recovery) and `user_skills` (the signed-in user's skills). Both follow the existing feature layout (`routes → controllers → services → repositories → db`) and the existing wiring (`RegisterRoutes` returning a `func(*http.ServeMux)` that `app/app.go` passes to `routes.NewRouter`).

### Key decisions

| # | Decision | Reason |
|---|---|---|
| 1 | Two features, `auth` and `user_skills`. No `users` feature. | Features may not import each other. Only `auth` reads or writes `users`, so it owns those queries. `user_skills` reaches users only through the user id in the request context. |
| 2 | One shared `app/middleware/auth.go` provides `Authenticate(verifier)` and `UserIDFromContext(ctx)`. | Both features may import `app/middleware`, so neither imports the other. The middleware depends on a small `TokenVerifier` interface; `auth` supplies the implementation. |
| 3 | bcrypt via `golang.org/x/crypto/bcrypt`. | Already in `go.sum` as an indirect dependency, no new module. The 72-byte input limit is validated explicitly. Argon2id would also be acceptable but needs parameter tuning. |
| 4 | HS256 JWT built on the standard library (`crypto/hmac`, `encoding/base64`, `encoding/json`), about 80 lines, in `features/auth/token`. | The spec only needs one algorithm and four claims. This avoids a new dependency. The parser pins `alg` to HS256 and rejects everything else. Trade-off: we own the parsing code, so it is covered by property tests. If the user prefers `golang-jwt/jwt/v5`, only this package changes. |
| 5 | Refresh tokens are 32 random bytes, base64url encoded, stored as SHA-256 (`BYTEA`). Rotation with token families and reuse detection. | SHA-256 is enough for high-entropy random tokens (no salt or slow hash needed). Families let a replayed token revoke the whole chain. |
| 6 | `skill_id` is `BIGINT`. | The existing `skills.id` is `BIGINT GENERATED ALWAYS AS IDENTITY`. |
| 7 | Rate limiter is an in-memory token bucket per client IP in `app/middleware/ratelimit.go`. | No new dependency, fits one process. Not shared across instances. Documented limitation. |
| 8 | Password reset hands the raw token to a `Mailer` interface. The default `LogMailer` logs only the recipient user id and never the token. | No mail provider is in scope. The interface is the integration seam. |
| 9 | Business errors are sentinel errors in services, mapped to `apperrors.New(status, msg, cause)` in controllers and written with `apperrors.WriteError`. | Matches the existing code. |
| 10 | DELETE returns 200 with an Envelope whose `data` is null. | Every endpoint in the project returns the Envelope, and 204 cannot carry one. Requirement 19.1 allows either. |
| 11 | Transactions use a `TxRunner` on the repository: `WithTx(ctx, func(Repository) error) error`, implemented with `pgxpool.Pool.BeginTx`. | Rotation and password reset need several writes to succeed or fail together. |

Decisions 3, 4, 5 and 7 each get a `.worklog/README.md` entry (next ids start at D13) in the commit that first carries them.

### Out of scope

Email verification flow and `email_verification_tokens`, real email delivery, multi-instance rate limiting, access token revocation lists, and user hard delete.

## Architecture

```mermaid
flowchart LR
    Client --> Router[routes.NewRouter]
    Router --> AuthRoutes[auth/routes]
    Router --> USRoutes[user_skills/routes]
    AuthRoutes -->|public| RL[RateLimit]
    AuthRoutes -->|protected| MW[middleware.Authenticate]
    USRoutes --> MW
    MW --> Ctx[(ctx: user id)]
    AuthRoutes --> AC[auth controllers]
    USRoutes --> UC[user_skills controllers]
    AC --> AS[auth services]
    UC --> US[user_skills services]
    AS --> AR[auth repositories]
    US --> UR[user_skills repositories]
    AR --> ADB[auth/db sqlc]
    UR --> UDB[user_skills/db sqlc]
    ADB --> PG[(PostgreSQL)]
    UDB --> PG
```

### Request flows

```mermaid
sequenceDiagram
    participant C as Client
    participant A as auth service
    participant R as repository (tx)
    C->>A: POST /auth/refresh {refresh_token}
    A->>A: sha256(token)
    A->>R: WithTx
    R->>R: SELECT ... FOR UPDATE by hash
    alt revoked_at set
        R->>R: revoke family
        A-->>C: 401
    else valid and user active
        R->>R: insert new token (same family)
        R->>R: mark old revoked, replaced_by = new
        A-->>C: 200 new access + refresh
    end
```

### File layout

```
apps/server/
├── app/
│   ├── app.go                      # add auth + user_skills registrars, wire config, pool
│   ├── config/config.go            # add Auth settings (JWT_SECRET, TTLs, BCRYPT_COST)
│   └── middleware/
│       ├── auth.go                 # Authenticate, UserIDFromContext, TokenVerifier
│       └── ratelimit.go            # RateLimit(limiter) middleware + limiter
├── features/
│   ├── auth/
│   │   ├── auth.go                 # RegisterRoutes(deps)
│   │   ├── routes/ controllers/ services/ repositories/
│   │   ├── token/                  # HS256 access tokens, refresh/reset token generation + hashing
│   │   ├── password/               # bcrypt Hasher
│   │   ├── mailer/                 # Mailer interface, LogMailer
│   │   ├── db/ queries/{users,refresh_tokens,password_reset_tokens}.sql
│   │   └── internal/{fakerepo,testdb}
│   └── user_skills/
│       ├── user_skills.go
│       ├── routes/ controllers/ services/ repositories/
│       ├── db/ queries/user_skills.sql
│       └── internal/{fakerepo,testdb}
├── migrations/
│   ├── 000009_create_users.{up,down}.sql
│   ├── 000010_create_auth_tokens.{up,down}.sql
│   └── 000011_create_user_skills.{up,down}.sql
└── sqlc.yaml                       # two new blocks
```

`internal/testdb` helpers are small and mirror `features/skills/internal/testdb`. Go's `internal` rule means each feature needs its own copy rather than importing the skills one. The helpers only open a pool from `DATABASE_URL` and reset tables.

## Components and Interfaces

### Configuration (`app/config`)

```go
type Auth struct {
    JWTSecret       []byte
    AccessTokenTTL  time.Duration // default 15m
    RefreshTokenTTL time.Duration // default 168h
    ResetTokenTTL   time.Duration // default 30m
    BcryptCost      int           // default 12, range 10..14
    TrustProxy      bool          // TRUST_PROXY, default false
}
type Config struct { Port, DatabaseURL string; Auth Auth }
```

`config.New` reads `JWT_SECRET`, `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL`, `RESET_TOKEN_TTL`, `BCRYPT_COST` and `TRUST_PROXY`. Errors name the variable and never include the secret. Durations use `time.ParseDuration` and must be positive. Existing config tests keep passing because the new required variable is read in a separate function, `loadAuth`, that `New` calls; existing tests set `JWT_SECRET` through a shared helper.

### Shared middleware (`app/middleware`)

```go
type TokenVerifier interface {
    VerifyAccessToken(token string) (userID string, err error)
}
func Authenticate(v TokenVerifier) Middleware
func UserIDFromContext(ctx context.Context) (string, bool)

type Limiter interface { Allow(key string) (ok bool, retryAfter time.Duration) }
func RateLimit(l Limiter, clientIP func(*http.Request) string) Middleware
func NewTokenBucketLimiter(rate float64, burst int, idleTTL time.Duration, now func() time.Time) *TokenBucketLimiter
```

User ids are carried as `string` (canonical UUID text) so no UUID library is required. The project does not currently depend on `google/uuid`; `pgtype.UUID` from pgx is used inside repositories, and services work with strings validated by a small `parseUUID` helper using `pgtype.UUID.Scan`.

`Authenticate` reads `Authorization: Bearer <token>`, calls the verifier, stores the user id under an unexported context key, and answers 401 with `apperrors.WriteError` on any failure with the message `Unauthorized`.

`RateLimit` answers 429 with `Retry-After` (whole seconds, rounded up). Default limits: 10 requests per minute per IP with burst 5 on `signin`, `signup`, `refresh`, `forgot-password`, `reset-password`. A background sweep is avoided; stale buckets are evicted lazily on `Allow` when the map grows past a threshold and entries are older than `idleTTL`.

### Auth feature

Repository interfaces (all methods take `ctx` first):

```go
type UserRepository interface {
    Create(ctx, NewUser) (User, error)               // ErrEmailTaken, ErrUsernameTaken
    GetByID(ctx, id string) (User, error)            // ErrNotFound
    GetByEmail(ctx, email string) (User, error)
    GetByUsername(ctx, username string) (User, error)
    Update(ctx, id string, UpdateUser) (User, error)
    UpdatePassword(ctx, id, hash string) error
    UpdateLastLogin(ctx, id string, at time.Time) error
    Deactivate(ctx, id string) error
}
type TokenRepository interface {
    CreateRefreshToken(ctx, NewRefreshToken) (RefreshToken, error)
    GetRefreshTokenByHash(ctx, hash []byte) (RefreshToken, error)       // FOR UPDATE inside a tx
    RotateRefreshToken(ctx, oldID, newID string) error                  // sets revoked_at, replaced_by if revoked_at IS NULL
    RevokeRefreshTokenFamily(ctx, familyID string) error
    RevokeAllUserRefreshTokens(ctx, userID string) error
    DeleteExpiredRefreshTokens(ctx, before time.Time) (int64, error)
    CreatePasswordResetToken(ctx, NewResetToken) error
    GetPasswordResetTokenByHash(ctx, hash []byte) (ResetToken, error)
    MarkPasswordResetTokenUsed(ctx, id string, at time.Time) (bool, error) // false if already used
    InvalidateUserPasswordResetTokens(ctx, userID string, at time.Time) error
    DeleteExpiredPasswordResetTokens(ctx, before time.Time) (int64, error)
}
type Repository interface {
    UserRepository
    TokenRepository
    WithTx(ctx context.Context, fn func(Repository) error) error
}
```

Service (`services.AuthService`) has `SignUp`, `SignIn`, `Refresh`, `SignOut`, `Me`, `ForgotPassword`, `ResetPassword`. It depends on `Repository`, `password.Hasher`, `token.Issuer`, `mailer.Mailer`, a `Clock func() time.Time` and `Config`. Sentinel errors: `ErrInvalidInput` (wrapping field details), `ErrEmailTaken`, `ErrUsernameTaken`, `ErrInvalidCredentials`, `ErrInvalidToken`, `ErrInvalidResetToken`, `ErrUnauthorized`.

Behavior notes:

- **SignUp** validates and normalises, hashes, calls `Create`, then issues tokens. A unique violation (`pgconn.PgError` code `23505`, constraint `users_email_lower_uidx` or `users_username_lower_uidx`) maps to the matching sentinel. The pre-check "does it exist" is not needed because the constraint is authoritative and race-free.
- **SignIn** looks up by email. When not found it verifies against a package-level dummy bcrypt hash created at the configured cost, then returns `ErrInvalidCredentials`. Inactive users also return `ErrInvalidCredentials`. On success it updates last login and creates a refresh token with a new `family_id`.
- **Refresh** runs in `WithTx`: lookup by hash `FOR UPDATE`; if not found or expired return `ErrInvalidToken`; if `revoked_at` is set revoke the family and return `ErrInvalidToken` (the family revoke is committed, so the transaction returns nil and the service returns the sentinel after commit); load user, if inactive revoke family and return `ErrInvalidToken`; otherwise create the next token and rotate.
- **SignOut** hashes the presented token, looks it up, and revokes the family only when `token.UserID == authenticated user`. With `all=true` it calls `RevokeAllUserRefreshTokens`. It always returns success for unknown or foreign tokens.
- **ForgotPassword** always returns nil for a syntactically valid email. For an existing active user it invalidates older tokens, creates a new one and calls the mailer. The work is done inline; a mailer error is logged and swallowed. To limit timing differences the unknown-email path performs no extra work, which is acceptable because the public response is identical and the route is rate limited.
- **ResetPassword** validates the password first (so a bad password does not consume the token), then in one `WithTx`: lookup, check not used and not expired, `MarkPasswordResetTokenUsed` (an `UPDATE ... WHERE used_at IS NULL` that reports rows affected, which makes concurrent use safe), `UpdatePassword`, `RevokeAllUserRefreshTokens`.

`token` package:

```go
type Issuer struct { secret []byte; ttl time.Duration; now func() time.Time }
func (i Issuer) IssueAccessToken(userID string) (string, time.Time, error)
func (i Issuer) VerifyAccessToken(tok string) (string, error)   // satisfies middleware.TokenVerifier
func NewOpaque() (raw string, hash []byte, err error)           // 32 bytes crypto/rand, base64url, sha256
func Hash(raw string) []byte
```

`password` package: `Hasher{cost}` with `Hash(plain) (string, error)` and `Verify(hash, plain string) bool`. `Hash` returns `ErrTooLong` above 72 bytes.

Controllers decode JSON with `http.MaxBytesReader` (1 MiB) and `json.Decoder.DisallowUnknownFields`, call the service, and respond with `response.Write`. Routes use the same `dispatch` pattern as `features/skills/routes` for 405 handling with an `Allow` header.

#### Route table

| Route | Middleware (outer to inner) |
|---|---|
| `POST /api/v1/auth/signup` | RateLimit |
| `POST /api/v1/auth/signin` | RateLimit |
| `POST /api/v1/auth/refresh` | RateLimit |
| `POST /api/v1/auth/forgot-password` | RateLimit |
| `POST /api/v1/auth/reset-password` | RateLimit |
| `POST /api/v1/auth/signout` | Authenticate |
| `GET /api/v1/auth/me` | Authenticate |

#### Payloads

```json
// POST signup
{"first_name":"Ada","last_name":"Lovelace","username":"ada","email":"ada@example.com","password":"correct horse"}
// 201 data
{"user":{"id":"…","first_name":"Ada","last_name":"Lovelace","username":"ada","email":"ada@example.com","is_active":true,"email_verified_at":null,"last_login_at":null,"created_at":"…","updated_at":"…"},
 "access_token":"…","access_token_expires_at":"…","refresh_token":"…","refresh_token_expires_at":"…","token_type":"Bearer"}
// POST signin  {"email":"…","password":"…"}      → 200 same data shape
// POST refresh {"refresh_token":"…"}              → 200 {access_token, refresh_token, …}
// POST signout {"refresh_token":"…"} or {"all":true} → 200 data null
// POST forgot-password {"email":"…"}              → 202 "If the account exists, a reset message has been sent"
// POST reset-password {"token":"…","new_password":"…"} → 200
```

Status mapping: validation 422, malformed JSON or unknown fields 400, duplicates 409, bad credentials or tokens 401, bad reset token 400, rate limited 429, unexpected 500.

### User skills feature

```go
type Repository interface {
    Create(ctx, userID string, in NewUserSkill) (UserSkill, error)   // ErrSkillNotFound (FK 23503), ErrDuplicate (23505)
    List(ctx, userID string) ([]UserSkill, error)
    Get(ctx, userID, id string) (UserSkill, error)                   // ErrNotFound
    Update(ctx, userID, id string, in UpdateUserSkill) (UserSkill, error)
    Delete(ctx, userID, id string) error                              // ErrNotFound when no row
    DeleteAll(ctx, userID string) error
    Exists(ctx, userID string, skillID int64) (bool, error)
}
type UserSkill struct {
    ID, UserID string
    Skill      SkillRef // {ID int64, Name string}
    ProficiencyLevel string
    YearsOfExperience *float64
    CreatedAt, UpdatedAt time.Time
}
```

Every read and write query takes `user_id` as a parameter, and the service gets it only from `middleware.UserIDFromContext`. Controllers never read a user id from the body or path. `Create` is one `INSERT ... RETURNING` followed by a join read inside a single CTE query so the response carries the skill name in one round trip. Unique and foreign key violations map to `ErrDuplicate` and `ErrSkillNotFound` from the Postgres error code, not from a pre-check; `CheckUserSkillExists` exists for the explicit query requirement and is used by the service for a cheap early 409.

Validation: `skill_id > 0`; level in `{beginner, intermediate, advanced, expert}`; `years_of_experience` nil or `0 ≤ y ≤ 80` and finite. PUT replaces `proficiency_level` and `years_of_experience` only; unknown fields (including `skill_id` and `user_id`) are rejected with 400 by `DisallowUnknownFields`, except that POST also rejects `user_id` the same way.

Routes (`/api/v1/users/me/skills` and `/api/v1/users/me/skills/{id}`) are wrapped with `middleware.Authenticate`, dispatching GET/POST and GET/PUT/DELETE respectively with 405 and `Allow` otherwise.

### Wiring in `app/app.go`

`New` builds `Auth` from config, constructs one `pgxpool.Pool`, then:

```go
authFeature := auth.RegisterRoutes(auth.Deps{Pool: pool, Config: cfg.Auth})   // returns registrar and a TokenVerifier
verifier := authFeature.Verifier
routes.NewRouter(
    status.RegisterRoutes,
    skills.RegisterRoutes(skillsRepo),
    authFeature.Register,
    userskills.RegisterRoutes(pool, verifier),
)
```

`app` imports both features (allowed: `app/` composes features). `user_skills` receives the verifier as a `middleware.TokenVerifier`, so it does not import `auth`. `buildHandler` is extended with the new dependencies; existing tests that call it are updated.

An optional janitor goroutine calling `DeleteExpired*` is not added; the delete queries are provided and a `make` target or cron can call them later.

## Data Models

### Migration 000009 `create_users`

```sql
CREATE TABLE users (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    first_name        VARCHAR(100) NOT NULL,
    last_name         VARCHAR(100) NOT NULL,
    username          VARCHAR(100),
    email             VARCHAR(255) NOT NULL,
    password_hash     TEXT NOT NULL,
    is_active         BOOLEAN NOT NULL DEFAULT true,
    email_verified_at TIMESTAMPTZ,
    last_login_at     TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT users_first_name_not_blank CHECK (first_name ~ '\S'),
    CONSTRAINT users_last_name_not_blank  CHECK (last_name ~ '\S'),
    CONSTRAINT users_email_not_blank      CHECK (email ~ '\S'),
    CONSTRAINT users_password_hash_not_blank CHECK (password_hash ~ '\S'),
    CONSTRAINT users_username_not_blank   CHECK (username IS NULL OR username ~ '\S')
);
CREATE UNIQUE INDEX users_email_lower_uidx    ON users (lower(email));
CREATE UNIQUE INDEX users_username_lower_uidx ON users (lower(username)) WHERE username IS NOT NULL;
CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

Down: `DROP TABLE users;` (the trigger goes with it; `set_updated_at()` stays).

`gen_random_uuid()` is built in from PostgreSQL 13; the project uses PostgreSQL 16.

### Migration 000010 `create_auth_tokens`

```sql
CREATE TABLE refresh_tokens (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    family_id   UUID NOT NULL,
    token_hash  BYTEA NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ,
    replaced_by UUID REFERENCES refresh_tokens (id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX refresh_tokens_token_hash_uidx ON refresh_tokens (token_hash);
CREATE INDEX refresh_tokens_user_id_idx    ON refresh_tokens (user_id);
CREATE INDEX refresh_tokens_family_id_idx  ON refresh_tokens (family_id);
CREATE INDEX refresh_tokens_expires_at_idx ON refresh_tokens (expires_at);

CREATE TABLE password_reset_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash BYTEA NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX password_reset_tokens_token_hash_uidx ON password_reset_tokens (token_hash);
CREATE INDEX password_reset_tokens_user_id_idx ON password_reset_tokens (user_id);
```

Down: drop `password_reset_tokens`, then `refresh_tokens`.

### Migration 000011 `create_user_skills`

```sql
CREATE TYPE proficiency_level AS ENUM ('beginner', 'intermediate', 'advanced', 'expert');

CREATE TABLE user_skills (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    skill_id            BIGINT NOT NULL REFERENCES skills (id) ON DELETE RESTRICT,
    proficiency_level   proficiency_level NOT NULL,
    years_of_experience NUMERIC(4,1),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT user_skills_user_skill_uniq UNIQUE (user_id, skill_id),
    CONSTRAINT user_skills_years_range CHECK (years_of_experience IS NULL OR years_of_experience BETWEEN 0 AND 80)
);
CREATE INDEX user_skills_skill_id_idx ON user_skills (skill_id);
CREATE TRIGGER user_skills_set_updated_at BEFORE UPDATE ON user_skills
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

Down: `DROP TABLE user_skills; DROP TYPE proficiency_level;`.

`ON DELETE RESTRICT` on `skill_id` means deleting a skill that users hold fails. This interacts with the existing `DELETE /api/skills/{id}`: the skills repository does not map this FK violation today and would return 500. The spec's tasks add a small mapping of that case to a 409 in the skills repository, which is the only change to existing code outside wiring. If the user prefers `ON DELETE CASCADE`, that is a one-line change.

### SQLC

Two new blocks in `sqlc.yaml` copy the existing block settings. Because the `years_of_experience` NUMERIC needs a Go type, the `user_skills` block uses the same `pg_catalog.numeric` overrides as the concepts block (non-null `float64`, nullable `*float64`). UUID columns are generated as `pgtype.UUID` and converted to strings in repositories. The `proficiency_level` enum becomes a generated string type; repositories convert it.

Query naming follows requirement 5. Notable queries:

```sql
-- name: CreateUser :one
INSERT INTO users (first_name, last_name, username, email, password_hash)
VALUES ($1, $2, $3, lower($4), $5) RETURNING *;

-- name: GetRefreshTokenByHash :one
SELECT * FROM refresh_tokens WHERE token_hash = $1 FOR UPDATE;

-- name: RotateRefreshToken :execrows
UPDATE refresh_tokens SET revoked_at = now(), replaced_by = $2
WHERE id = $1 AND revoked_at IS NULL;

-- name: MarkPasswordResetTokenUsed :execrows
UPDATE password_reset_tokens SET used_at = now()
WHERE id = $1 AND used_at IS NULL AND expires_at > now();

-- name: GetUserSkillByID :one
SELECT us.*, s.name AS skill_name
FROM user_skills us JOIN skills s ON s.id = us.skill_id
WHERE us.id = $1 AND us.user_id = $2;

-- name: DeleteUserSkill :execrows
DELETE FROM user_skills WHERE id = $1 AND user_id = $2;
```

`GetRefreshTokenByHash` is called inside a transaction in `Refresh`, so `FOR UPDATE` serialises concurrent rotations of the same token. Everywhere else a transaction is not open and the lock is released at statement end.

## Error Handling

| Condition | Source | Status | Message |
|---|---|---|---|
| Malformed JSON, unknown field, body over 1 MiB | controller | 400 (413 for oversize) | "Invalid request body" |
| Field validation | service `ErrInvalidInput` | 422 | field-level message, no values echoed |
| Duplicate email / username / user skill | `23505` | 409 | "Email already registered", "Username already taken", "Skill already added" |
| Unknown `skill_id` | `23503` | 404 | "Skill not found" |
| Bad credentials, inactive account | service | 401 | "Invalid email or password" |
| Bad bearer or refresh token | middleware / service | 401 | "Unauthorized" |
| Bad reset token | service | 400 | "Invalid or expired reset token" |
| User skill missing or not owned | repository | 404 | "User skill not found" |
| Rate limit exceeded | middleware | 429 | "Too many requests" + `Retry-After` |
| Wrong method | routes | 405 | "Method not allowed" + `Allow` |
| Anything else | controller | 500 | "Internal server error" (cause logged, never sent) |

The 413 above covers the 1 MiB limit (requirement 21.2); the read uses `http.MaxBytesReader` and detects `*http.MaxBytesError`.

Logging never includes passwords, raw tokens or hashes. The default `LogMailer` logs the user id only.

## Testing Strategy

Layers, following the existing conventions (`testing` plus `rapid`, fakes in `internal/fakerepo`, DB tests through `internal/testdb`):

- **Property tests** (`*_prop_test.go`, `rapid`, at least 100 iterations each) for the correctness properties below. They run against fake repositories, the pure `token`, `password` and limiter packages, and `httptest` handlers.
- **Example tests** for happy paths, specific statuses (400 versus 422), 405 handling, body-size limit, mailer failure, inactive accounts, and the signin dummy hash (a spy `Hasher` asserts `Verify` is called for unknown emails).
- **Integration tests with Postgres** (skipped when `DATABASE_URL` is unset, like the existing repository integration tests): schema introspection for each migration; migration up, down, up; existing `skills` rows unchanged; unique and foreign key behavior; concurrent signup, concurrent refresh with the same token and concurrent reset with the same token (using goroutines and asserting exactly one success); ownership filters on every `user_skills` query.
- **Smoke tests**: import boundary check in the style of `features/skills/isolation_test.go`, route registration in `app_test.go`, existing `/api/status` and `/api/skills` responses unchanged, `go build ./...`.
- bcrypt tests use cost 4 through a test-only constructor to keep runs fast; production config enforces 10 to 14.

Property tests use a fake clock and a fake repository so they are deterministic. Generators produce valid and invalid names, emails, usernames, passwords, levels and years; invalid generators are built by mutating a valid value in exactly one field so a failure points at one rule.

## Correctness Properties

*A property is a statement that must hold for all valid inputs. Each property below maps to one `rapid` test.*

### Property 1: Password hash round trip

*For any* password of at most 72 bytes, verifying the password against its hash returns true, verifying any different password returns false, and hashing the same password twice produces two different hashes, none of which contains the plain password.

**Validates: Requirements 7.1, 7.2, 7.3, 7.4**

### Property 2: Over-long passwords are rejected

*For any* password longer than 72 bytes, hashing returns the too-long error and produces no hash.

**Validates: Requirements 7.5**

### Property 3: Access token round trip and expiry

*For any* user id and TTL, a token issued at time t verifies to the same user id at any time before t+TTL and fails verification at or after t+TTL.

**Validates: Requirements 10.1, 10.2**

### Property 4: Invalid access tokens are rejected

*For any* token that is malformed, has a modified payload or signature, is signed with a different secret, declares an algorithm other than HS256, or lacks a valid `sub`, the Authenticate middleware responds 401 and does not call the next handler.

**Validates: Requirements 10.4**

### Property 5: Signup normalisation

*For any* valid signup input with arbitrary surrounding whitespace and mixed-case email, the stored first name, last name and username are trimmed and the stored email is lower-case.

**Validates: Requirements 8.2**

### Property 6: Signup validation

*For any* signup input in which exactly one field violates its rule (name length, email format, username format, password length), the service rejects it with an invalid-input error, and *for any* input where all fields are valid, validation succeeds.

**Validates: Requirements 8.3, 8.4, 8.5, 8.6**

### Property 7: Duplicate identities are rejected

*For any* existing user and any signup whose email equals the existing email or whose username equals the existing username in any letter case, signup returns the matching conflict error and the user count is unchanged.

**Validates: Requirements 8.8, 8.9**

### Property 8: Responses never expose secrets

*For any* user, the JSON of every auth response that includes a user profile contains neither the password hash nor the plain password.

**Validates: Requirements 8.11, 13.3**

### Property 9: Signin failures are indistinguishable

*For any* unknown email with any password, and *for any* known email with a wrong password, and for an inactive account, signin returns the same status and the same body.

**Validates: Requirements 9.2, 9.3**

### Property 10: Refresh rotation keeps one active token

*For any* sequence of N successful refreshes starting from a signin, the token family contains exactly one unrevoked token, every earlier token is revoked and points to its successor through `replaced_by`.

**Validates: Requirements 11.1**

### Property 11: Refresh token reuse revokes the family

*For any* rotation history and any earlier, already-rotated token replayed afterwards, the replay returns 401 and every token in the family is revoked.

**Validates: Requirements 11.4**

### Property 12: Invalid refresh tokens are rejected

*For any* refresh token string that is unknown, malformed or expired, refresh returns 401 and changes no stored token.

**Validates: Requirements 11.3**

### Property 13: Signout is scoped to the caller

*For any* two users and any token of user B presented by user A on signout, the response is 200 and none of user B's tokens become revoked.

**Validates: Requirements 12.3**

### Property 14: Forgot-password responses are uniform

*For any* syntactically valid email, whether or not it belongs to a user, forgot-password returns the same status and the same body.

**Validates: Requirements 14.1**

### Property 15: Reset tokens are stored hashed

*For any* user that requests a reset, the stored value equals the SHA-256 of the raw token handed to the mailer, the raw token appears nowhere in the stored record, and the raw token has at least 32 bytes of entropy.

**Validates: Requirements 14.2**

### Property 16: Invalid reset tokens are rejected

*For any* reset token that is unknown, expired or already used, reset-password returns 400 and the user's password hash is unchanged.

**Validates: Requirements 14.6**

### Property 17: Rate limiter bucket behavior

*For any* limit, burst, client address and request count n sent at one instant, exactly min(n, burst) requests are allowed for that address, requests from a different address are unaffected, and after the refill interval requests are allowed again.

**Validates: Requirements 15.1, 15.2, 15.3, 15.4**

### Property 18: Auth configuration validation

*For any* `JWT_SECRET` shorter than 32 bytes, and *for any* invalid optional setting value, `config.New` returns an error that names the variable and does not contain the secret value.

**Validates: Requirements 6.2, 6.4**

### Property 19: User skill ownership isolation

*For any* set of users and user skills, listing returns exactly the caller's own skills, and get, update and delete of an id that belongs to another user return not-found (the same result as a non-existent id) and leave every row unchanged.

**Validates: Requirements 5.5, 16.5, 16.6, 18.4, 19.2**

### Property 20: Add-skill validation

*For any* add-skill request, the request is accepted only when `skill_id` is a positive integer, the level is one of the four levels, and the years are absent or within 0 to 80; any other request returns 422.

**Validates: Requirements 17.3, 17.4, 17.5**

### Property 21: A user cannot hold a skill twice

*For any* user and skill, a second add of the same skill returns 409 and the existing user skill is unchanged.

**Validates: Requirements 17.7**

### Property 22: Update replaces mutable fields

*For any* owned user skill and any valid level and optional years, a successful update returns exactly those values, leaves `skill_id` and `user_id` unchanged, and does not decrease `updated_at`.

**Validates: Requirements 18.1, 18.3**

### Property 23: Invalid updates change nothing

*For any* owned user skill and any invalid level or years, the update returns 422 and the stored row is unchanged.

**Validates: Requirements 18.5**

## Risks and Mitigations

| Risk | Mitigation |
|---|---|
| Hand-written JWT code has a flaw | Pinned algorithm, constant-time `hmac.Equal`, required claims, property tests for tampering. Swap to a vetted library is isolated to `token`. |
| In-memory rate limits reset on restart and are per instance | Documented. Acceptable for a single-instance hackathon deployment. |
| `ON DELETE RESTRICT` makes `DELETE /api/skills/{id}` fail for held skills | Map the FK violation to 409 in the skills repository (task in plan). |
| `config.New` now requires `JWT_SECRET`, breaking existing tests and local runs | Update `.env.example`, `.env` instructions and the test helpers in the same change. |
| bcrypt cost slows tests | Low cost constructor for tests only. |
| Access token cannot be revoked before expiry | Short TTL, documented in requirement 12.5. |
| Timing differences on forgot-password reveal account existence | Uniform response, rate limit. Constant-time work is not attempted. |
