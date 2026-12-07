# Implementation Plan: User Authentication and Skills Management

## Overview

Work runs from the database outward: migrations, SQLC, shared building blocks, the `auth` feature, the `user_skills` feature, then wiring in `app/app.go`. All commands run from `apps/server/`. Property tests use `pgregory.net/rapid` with at least 100 iterations and live in `*_prop_test.go` files beside the code. Decisions D13 onward are logged in `.worklog/README.md` in the same commit as the first code that carries them, with a `Decision: Dn` trailer.

## Notes

- Tests are required, not optional, because the request asks for working tests with the implementation.
- Integration tests that need Postgres skip when `DATABASE_URL` is unset, as the existing repository tests do.
- Run `make sqlc` after any change to a query file or migration; never edit generated code.

## Tasks

- [x] 1. Create database migrations
  - [x] 1.1 Add `000009_create_users` up and down migrations
    - Create `users` with the columns, CHECK constraints, case-insensitive unique indexes on email and username, and the `set_updated_at()` trigger from the design
    - Down migration drops only `users`
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 4.1, 4.2_
  - [x] 1.2 Add `000010_create_auth_tokens` up and down migrations
    - Create `refresh_tokens` and `password_reset_tokens` with hashed token columns, indexes and foreign keys
    - Down migration drops `password_reset_tokens` then `refresh_tokens`
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 4.1, 4.2_
  - [x] 1.3 Add `000011_create_user_skills` up and down migrations
    - Create the `proficiency_level` enum and `user_skills` with `skill_id BIGINT` referencing `skills(id)`, unique `(user_id, skill_id)`, years CHECK, index and trigger
    - Down migration drops `user_skills` and the enum
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 4.1, 4.2_
  - [x] 1.4 Write migration tests in `migrations/` or a package test that uses `testdata/`
    - Apply all migrations, roll back the three new ones, apply again against a scratch database
    - Insert `skills` rows before migrating and assert they are unchanged afterwards
    - Check table columns, unique indexes, CHECK constraints and foreign keys through `information_schema` and example inserts
    - _Requirements: 1.1, 1.2, 1.3, 2.1, 2.3, 3.2, 3.3, 3.4, 4.3, 4.4_

- [x] 2. Add authentication configuration
  - [x] 2.1 Extend `app/config` with an `Auth` struct and `loadAuth`
    - Read `JWT_SECRET` (required, at least 32 bytes), `ACCESS_TOKEN_TTL`, `REFRESH_TOKEN_TTL`, `RESET_TOKEN_TTL`, `BCRYPT_COST` (10 to 14) and `TRUST_PROXY` with the documented defaults
    - Errors name the variable and never include the secret value
    - _Requirements: 6.1, 6.2, 6.3, 6.4_
  - [x] 2.2 Update existing config and app tests and `.env.example`
    - Set `JWT_SECRET` in existing tests through a shared helper
    - Add `JWT_SECRET` (empty placeholder) and the optional settings to `.env.example` with no real secret
    - _Requirements: 6.3, 6.5, 23.3_
  - [x] 2.3 Write property test for configuration validation
    - **Property 18: Auth configuration validation**
    - **Validates: Requirements 6.2, 6.4**

- [x] 3. Add SQLC queries and generate code
  - [x] 3.1 Write `features/auth/queries/users.sql`, `refresh_tokens.sql` and `password_reset_tokens.sql`
    - Define every query named in requirements 5.2 to 5.4, including `FOR UPDATE` on `GetRefreshTokenByHash` and `:execrows` on rotation and reset-token use
    - Do not define a hard-delete query for users
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.8, 11.6, 14.8_
  - [x] 3.2 Write `features/user_skills/queries/user_skills.sql`
    - Define the seven queries with `user_id` in every by-id statement and the joined skill name in read queries
    - _Requirements: 5.1, 5.5_
  - [x] 3.3 Add the two blocks to `sqlc.yaml` and run `make sqlc`
    - Copy existing block settings and the numeric overrides for `user_skills`
    - Commit generated `features/auth/db` and `features/user_skills/db` without hand edits and confirm `go build ./...` compiles
    - _Requirements: 5.6, 5.7, 5.9_

- [x] 4. Checkpoint: migrations and generated code
  - Run `make test` and `make lint`, ask the user if questions arise.

- [x] 5. Add shared middleware in `app/middleware`
  - [x] 5.1 Implement `Authenticate`, `TokenVerifier` and `UserIDFromContext` in `auth.go`
    - Parse `Authorization: Bearer`, respond 401 through `apperrors.WriteError` on any failure, store the user id under an unexported context key
    - _Requirements: 10.3, 10.4, 10.5, 20.2_
  - [x] 5.2 Write property test for rejected tokens at the middleware
    - **Property 4: Invalid access tokens are rejected**
    - **Validates: Requirements 10.4**
  - [x] 5.3 Implement `RateLimit` and `TokenBucketLimiter` in `ratelimit.go`
    - Per-IP token bucket with injected clock, `Retry-After`, lazy eviction of idle buckets, remote address by default and `X-Forwarded-For` only when `TRUST_PROXY` is set
    - _Requirements: 15.1, 15.2, 15.3, 15.4, 15.5, 15.6_
  - [x] 5.4 Write property test for the rate limiter
    - **Property 17: Rate limiter bucket behavior**
    - **Validates: Requirements 15.1, 15.2, 15.3, 15.4**
  - [x] 5.5 Write example tests for eviction and forwarded-header handling
    - _Requirements: 15.5, 15.6_

- [x] 6. Build auth support packages
  - [x] 6.1 Implement `features/auth/password` with a bcrypt `Hasher`
    - `Hash` returns `ErrTooLong` above 72 bytes, `Verify` compares in constant time, cost comes from config, tests can use a low cost
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.5_
  - [x] 6.2 Write property tests for password hashing
    - **Property 1: Password hash round trip**
    - **Property 2: Over-long passwords are rejected**
    - **Validates: Requirements 7.1, 7.2, 7.3, 7.4, 7.5**
  - [x] 6.3 Implement `features/auth/token`
    - HS256 `Issuer` with `IssueAccessToken` and `VerifyAccessToken` pinned to HS256, claims `sub`, `iat`, `exp`, `jti`, injected clock
    - `NewOpaque` (32 bytes from `crypto/rand`, base64url) and `Hash` (SHA-256)
    - _Requirements: 10.1, 10.2, 11.7, 14.2_
  - [x] 6.4 Write property test for access tokens
    - **Property 3: Access token round trip and expiry**
    - **Validates: Requirements 10.1, 10.2**
  - [x] 6.5 Implement `features/auth/mailer` with the `Mailer` interface and `LogMailer`
    - `LogMailer` logs the user id only, never the token
    - _Requirements: 14.2, 14.3, 14.9_

- [x] 7. Implement auth repositories
  - [x] 7.1 Implement `Repository` over the generated `features/auth/db`
    - Map `23505` to `ErrEmailTaken` or `ErrUsernameTaken` by constraint name, implement `WithTx` with `pgxpool.Pool.BeginTx`, convert `pgtype.UUID` to strings
    - _Requirements: 5.7, 8.8, 8.9, 8.10, 11.2, 21.4_
  - [x] 7.2 Implement `features/auth/internal/fakerepo`
    - In-memory `Repository` with the same sentinel errors, case-insensitive uniqueness and transaction semantics
    - _Requirements: 22.1_
  - [x] 7.3 Add `features/auth/internal/testdb` and repository integration tests
    - Cover queries, unique constraints, cascade on user delete, concurrent signup, concurrent refresh with one token and concurrent reset with one token (exactly one success)
    - _Requirements: 8.10, 11.6, 14.8, 22.3_

- [x] 8. Implement the auth service
  - [x] 8.1 Implement validation, normalisation and `SignUp`
    - Trim and lower-case, validate names, email, username and password, hash, create, issue tokens, map unique violations
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.8, 8.9_
  - [x] 8.2 Write property tests for signup
    - **Property 5: Signup normalisation**
    - **Property 6: Signup validation**
    - **Property 7: Duplicate identities are rejected**
    - **Validates: Requirements 8.2, 8.3, 8.4, 8.5, 8.6, 8.8, 8.9**
  - [x] 8.3 Implement `SignIn`
    - Dummy-hash comparison for unknown emails, generic failure for inactive users, update last login, start a new token family
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6_
  - [x] 8.4 Write property test for signin failures
    - **Property 9: Signin failures are indistinguishable**
    - **Validates: Requirements 9.2, 9.3**
  - [x] 8.5 Implement `Refresh` and `SignOut`
    - Transactional rotation, reuse detection that commits the family revoke, inactive owner handling, scoped signout and `all=true`
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5, 12.1, 12.2, 12.3, 12.4_
  - [x] 8.6 Write property tests for refresh and signout
    - **Property 10: Refresh rotation keeps one active token**
    - **Property 11: Refresh token reuse revokes the family**
    - **Property 12: Invalid refresh tokens are rejected**
    - **Property 13: Signout is scoped to the caller**
    - **Validates: Requirements 11.1, 11.3, 11.4, 12.3**
  - [x] 8.7 Implement `Me`, `ForgotPassword` and `ResetPassword`
    - Uniform forgot-password result, mailer failure swallowed and logged without the token, password validated before the token is consumed, reset in one transaction that also revokes refresh tokens
    - _Requirements: 10.6, 13.1, 14.1, 14.2, 14.3, 14.4, 14.5, 14.6, 14.7, 14.9_
  - [x] 8.8 Write property tests for password recovery
    - **Property 14: Forgot-password responses are uniform**
    - **Property 15: Reset tokens are stored hashed**
    - **Property 16: Invalid reset tokens are rejected**
    - **Validates: Requirements 14.1, 14.2, 14.6**
  - [x] 8.9 Write example tests for service edge cases
    - Spy hasher called for unknown email, inactive user refresh, short reset password keeps token usable, mailer error still succeeds, no raw token in captured logs
    - _Requirements: 9.4, 11.5, 14.3, 14.7, 14.9_

- [x] 9. Implement auth HTTP layer
  - [x] 9.1 Implement controllers and payload types
    - 1 MiB `MaxBytesReader`, `DisallowUnknownFields`, sentinel to status mapping with `errors.Is`, Safe_User_Profile without `password_hash`
    - _Requirements: 8.1, 8.7, 8.11, 13.1, 13.3, 21.1, 21.2, 21.3_
  - [x] 9.2 Implement routes and `auth.go`
    - Register the seven routes with `RateLimit` on public routes and `Authenticate` on `signout` and `me`, `dispatch` helper for 405 with `Allow`, export the token verifier for wiring
    - _Requirements: 20.2, 20.3, 20.4, 20.6_
  - [x] 9.3 Write property test for secret exposure
    - **Property 8: Responses never expose secrets**
    - **Validates: Requirements 8.11, 13.3**
  - [x] 9.4 Write HTTP tests for every auth route
    - Success, 400, 422, 401, 405, 409, 429 and `me` for an inactive user, using `httptest` and the fake repository
    - _Requirements: 8.1, 8.7, 9.1, 9.5, 10.6, 11.7, 12.1, 12.2, 12.4, 13.1, 13.2, 14.4, 15.2, 20.3, 20.4, 21.2_

- [x] 10. Checkpoint: auth feature
  - Run `make test` and `make lint`, ask the user if questions arise.

- [x] 11. Implement the `user_skills` feature
  - [x] 11.1 Implement the repository, `internal/fakerepo` and `internal/testdb`
    - Map `23505` to `ErrDuplicate`, `23503` to `ErrSkillNotFound`, no-row results to `ErrNotFound`, convert `NUMERIC` to `*float64`
    - _Requirements: 5.5, 17.7, 17.8, 22.1_
  - [x] 11.2 Implement the service with validation
    - Take the user id only from context, validate `skill_id`, level and years, use `CheckUserSkillExists` for an early 409
    - _Requirements: 16.1, 16.3, 16.5, 17.1, 17.2, 17.3, 17.4, 17.5, 17.6, 17.7, 18.1, 18.2, 18.3, 18.4, 18.5, 19.1, 19.2_
  - [x] 11.3 Write property test for ownership isolation
    - **Property 19: User skill ownership isolation**
    - **Validates: Requirements 5.5, 16.5, 16.6, 18.4, 19.2**
  - [x] 11.4 Write property tests for adding skills
    - **Property 20: Add-skill validation**
    - **Property 21: A user cannot hold a skill twice**
    - **Validates: Requirements 17.3, 17.4, 17.5, 17.7**
  - [x] 11.5 Write property tests for updating skills
    - **Property 22: Update replaces mutable fields**
    - **Property 23: Invalid updates change nothing**
    - **Validates: Requirements 18.1, 18.3, 18.5**
  - [x] 11.6 Implement controllers, routes and `user_skills.go`
    - Five routes under `/api/v1/users/me/skills`, `Authenticate` on all, `dispatch` for 405, UUID path validation returning 422, DELETE returns a 200 Envelope with null data
    - _Requirements: 16.1, 16.2, 16.3, 16.4, 17.9, 19.1, 20.2, 20.3, 20.4, 20.6, 21.2_
  - [x] 11.7 Write HTTP and database integration tests
    - Success and failure statuses for each route, body `user_id` rejected, years omitted becomes NULL, `updated_at` advances, skill row unchanged after delete, concurrent duplicate add yields one 201 and one 409, cross-user access returns 404
    - _Requirements: 16.2, 16.4, 17.2, 17.8, 17.9, 18.2, 18.6, 19.3, 22.3, 22.5_

- [x] 12. Wire features into the application
  - [x] 12.1 Update `app/app.go`
    - Build the auth dependencies from `cfg.Auth` and the pool, register `auth` and `user_skills` through `routes.NewRouter`, pass the token verifier to `user_skills` as a `middleware.TokenVerifier`, update `buildHandler` and its tests
    - _Requirements: 20.1, 20.5_
  - [x] 12.2 Map the user-skill foreign key violation in the skills repository
    - Return a 409 from `DELETE /api/skills/{id}` when `user_skills` rows reference the skill, with a test
    - _Requirements: 3.2, 20.5_
  - [x] 12.3 Add isolation and regression tests
    - Import boundary test in the style of `features/skills/isolation_test.go` for both features, route registration test, existing `/api/status` and `/api/skills` responses unchanged
    - _Requirements: 20.1, 20.5, 20.6_

- [x] 13. Documentation and decision log
  - [x] 13.1 Update `apps/server/README.md`
    - Document the new environment variables, routes, migration commands and the in-memory rate limit limitation
    - _Requirements: 23.1, 23.3_
  - [x] 13.2 Add `.worklog/README.md` entries
    - Add the next `Dn` entries for bcrypt, standard library JWT, refresh token families with reuse detection, and in-memory rate limiting, in the commits that first carry them, each ending with a `Decision: Dn` trailer
    - _Requirements: 23.2_

- [x] 14. Final checkpoint
  - Run `make migrate-up`, `make migrate-down` and `make migrate-up` against dev Postgres, then `make lint` and `make test`, and confirm no `testdata/rapid/*.fail` files are staged. Ask the user if questions arise.
  - _Requirements: 4.3, 22.6, 22.7_

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2", "2.1", "6.1", "6.3", "6.5", "5.1", "5.3"] },
    { "id": 1, "tasks": ["1.3", "2.2", "2.3", "6.2", "6.4", "5.2", "5.4", "5.5"] },
    { "id": 2, "tasks": ["3.1", "3.2", "1.4"] },
    { "id": 3, "tasks": ["3.3"] },
    { "id": 4, "tasks": ["4"] },
    { "id": 5, "tasks": ["7.1", "11.1"] },
    { "id": 6, "tasks": ["7.2", "7.3", "11.2"] },
    { "id": 7, "tasks": ["8.1", "8.3", "8.5", "8.7", "11.3", "11.4", "11.5", "11.6"] },
    { "id": 8, "tasks": ["8.2", "8.4", "8.6", "8.8", "8.9", "9.1", "11.7"] },
    { "id": 9, "tasks": ["9.2", "9.3"] },
    { "id": 10, "tasks": ["9.4"] },
    { "id": 11, "tasks": ["10", "12.1", "12.2"] },
    { "id": 12, "tasks": ["12.3", "13.1", "13.2"] },
    { "id": 13, "tasks": ["14"] }
  ]
}
