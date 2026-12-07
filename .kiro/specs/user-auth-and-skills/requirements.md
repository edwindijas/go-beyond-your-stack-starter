# Requirements Document

## Introduction

This feature adds user accounts, authentication and per-user skill management to the Go backend in `apps/server`. It supports the "Skill profile" capability of the product: a signed-in developer stores the skills they already have, with a proficiency level and optional years of experience.

The design follows the existing code base, which was inspected before writing these requirements:

- Features live in `features/<name>/` with `routes`, `controllers`, `services`, `repositories`, `db`, `queries` and `internal` folders. Features may import `shared/response`, `app/errors` and `app/middleware`, but not other features or other `app` packages.
- Routes use the standard library `ServeMux` and are registered through `routes.NewRouter` in `app/app.go`.
- `sqlc.yaml` has one block per feature (`features/<name>/queries` to `features/<name>/db`), reads schema from `migrations/`, and uses `pgx/v5`.
- Migrations are numbered `NNNNNN_name.up.sql` / `.down.sql`; the last one is `000008`. A reusable `set_updated_at()` trigger function already exists.
- The existing `skills` table uses `BIGINT` identity ids, so `user_skills.skill_id` is `BIGINT`, not UUID or INTEGER.
- `golang.org/x/crypto` is already an indirect dependency, so bcrypt or Argon2id needs no new module.
- Configuration is read from environment variables in `app/config`.

Scope decisions made from that inspection:

- A separate `users` feature is not created. User rows are only used by authentication, so the `auth` feature owns the `users` queries. This avoids a feature importing another feature.
- Two features are added: `auth` and `user_skills`. Authenticated routes share one access-token middleware placed in `app/middleware`, which both features may import.
- Email verification is out of scope for the first version. `users.email_verified_at` is created but is not set or enforced; the `email_verification_tokens` table is deferred.
- Email delivery is out of scope. Password reset tokens are handed to a `Mailer` interface whose default implementation does not send email.
- Public routes use the `/api/v1` prefix as requested. Existing `/api/skills` and `/api/status` routes are unchanged.

## Glossary

- **Server**: The Go HTTP application in `apps/server`.
- **Auth_Feature**: The `features/auth` package group (routes, controllers, services, repositories, db, queries) that handles signup, signin, token refresh, signout, password recovery and the current-user lookup.
- **User_Skills_Feature**: The `features/user_skills` package group that manages the skills of the authenticated user.
- **Auth_Middleware**: The middleware in `app/middleware` that validates an access token and puts the authenticated user id in the request context.
- **Rate_Limiter**: The middleware in `app/middleware` that limits request frequency per client address on authentication routes.
- **Envelope**: The JSON response format written by `shared/response` (`success`, `message`, `data`).
- **User**: A row in the `users` table.
- **Safe_User_Profile**: A JSON representation of a User that contains id, first_name, last_name, username, email, is_active, email_verified_at, last_login_at, created_at and updated_at, and never contains a password hash.
- **Access_Token**: A short-lived signed JWT (HS256) that identifies a User on authenticated requests.
- **Refresh_Token**: A long-lived opaque random token. Only its SHA-256 hash is stored in the `refresh_tokens` table.
- **Token_Family**: The chain of Refresh_Tokens created by successive rotations of one signin.
- **Reset_Token**: A single-use opaque random token for password recovery. Only its SHA-256 hash is stored in the `password_reset_tokens` table.
- **Password_Hasher**: The component that hashes and verifies passwords with bcrypt (cost configurable, minimum 10).
- **Skill**: A row in the existing `skills` table, identified by a `BIGINT` id.
- **User_Skill**: A row in the `user_skills` table linking a User to a Skill with a proficiency level and optional years of experience.
- **Proficiency_Level**: One of `beginner`, `intermediate`, `advanced`, `expert`.
- **Mailer**: An interface used by the Auth_Feature to deliver a Reset_Token to a user. The default implementation does not send email.
- **JWT_Secret**: The signing secret read from the `JWT_SECRET` environment variable.
- **Migration**: A pair of `NNNNNN_name.up.sql` and `NNNNNN_name.down.sql` files in `apps/server/migrations/`.

## Requirements

### Requirement 1: Users table migration

**User Story:** As a developer, I want a `users` table, so that accounts can be stored with unique identifiers and hashed passwords.

#### Acceptance Criteria

1. THE Migration for users SHALL create a `users` table with columns `id` (UUID primary key, default `gen_random_uuid()`), `first_name` (VARCHAR(100) NOT NULL), `last_name` (VARCHAR(100) NOT NULL), `username` (VARCHAR(100) NULL), `email` (VARCHAR(255) NOT NULL), `password_hash` (TEXT NOT NULL), `is_active` (BOOLEAN NOT NULL default true), `email_verified_at` (TIMESTAMPTZ NULL), `last_login_at` (TIMESTAMPTZ NULL), `created_at` (TIMESTAMPTZ NOT NULL default now()) and `updated_at` (TIMESTAMPTZ NOT NULL default now()).
2. THE Migration for users SHALL create a unique index on `lower(email)` and a unique index on `lower(username)` where `username` is not NULL.
3. THE Migration for users SHALL add CHECK constraints that reject blank `first_name`, `last_name`, `email` and `password_hash` values and blank non-NULL `username` values.
4. THE Migration for users SHALL attach the existing `set_updated_at()` function as a BEFORE UPDATE trigger on `users`.
5. WHEN the down Migration for users runs, THE Migration SHALL drop the `users` table and leave the `skills` table and `set_updated_at()` function unchanged.

### Requirement 2: Authentication token tables migration

**User Story:** As a developer, I want tables for refresh tokens and password reset tokens, so that sessions and password recovery can be revoked, expired and audited without storing raw tokens.

#### Acceptance Criteria

1. THE Migration for auth tokens SHALL create a `refresh_tokens` table with columns `id` (UUID primary key), `user_id` (UUID NOT NULL referencing `users(id)` ON DELETE CASCADE), `family_id` (UUID NOT NULL), `token_hash` (BYTEA NOT NULL), `expires_at` (TIMESTAMPTZ NOT NULL), `revoked_at` (TIMESTAMPTZ NULL), `replaced_by` (UUID NULL referencing `refresh_tokens(id)`), `created_at` (TIMESTAMPTZ NOT NULL default now()).
2. THE Migration for auth tokens SHALL create a unique index on `refresh_tokens(token_hash)` and indexes on `refresh_tokens(user_id)`, `refresh_tokens(family_id)` and `refresh_tokens(expires_at)`.
3. THE Migration for auth tokens SHALL create a `password_reset_tokens` table with columns `id` (UUID primary key), `user_id` (UUID NOT NULL referencing `users(id)` ON DELETE CASCADE), `token_hash` (BYTEA NOT NULL), `expires_at` (TIMESTAMPTZ NOT NULL), `used_at` (TIMESTAMPTZ NULL) and `created_at` (TIMESTAMPTZ NOT NULL default now()).
4. THE Migration for auth tokens SHALL create a unique index on `password_reset_tokens(token_hash)` and an index on `password_reset_tokens(user_id)`.
5. THE Migration for auth tokens SHALL NOT include any column that holds a raw token value.
6. WHEN the down Migration for auth tokens runs, THE Migration SHALL drop `password_reset_tokens` and `refresh_tokens` in an order that satisfies foreign keys and leave `users` unchanged.

### Requirement 3: User skills table migration

**User Story:** As a developer, I want a `user_skills` table that references the existing `skills` table, so that each user's skills are stored without duplicating skill data.

#### Acceptance Criteria

1. THE Migration for user skills SHALL create a `proficiency_level` enum type with values `beginner`, `intermediate`, `advanced` and `expert`.
2. THE Migration for user skills SHALL create a `user_skills` table with columns `id` (UUID primary key), `user_id` (UUID NOT NULL referencing `users(id)` ON DELETE CASCADE), `skill_id` (BIGINT NOT NULL referencing `skills(id)` ON DELETE RESTRICT), `proficiency_level` (proficiency_level NOT NULL), `years_of_experience` (NUMERIC(4,1) NULL), `created_at` and `updated_at` (TIMESTAMPTZ NOT NULL default now()).
3. THE Migration for user skills SHALL add a unique constraint on `(user_id, skill_id)`.
4. THE Migration for user skills SHALL add a CHECK constraint that allows `years_of_experience` to be NULL or between 0 and 80 inclusive.
5. THE Migration for user skills SHALL create an index on `user_skills(skill_id)` and attach `set_updated_at()` as a BEFORE UPDATE trigger.
6. WHEN the down Migration for user skills runs, THE Migration SHALL drop `user_skills` and the `proficiency_level` type and leave `users` and `skills` unchanged.

### Requirement 4: Migration safety

**User Story:** As a developer, I want migrations that apply and roll back cleanly, so that I can change environments without data damage.

#### Acceptance Criteria

1. THE Migration files SHALL use sequential numbers continuing from `000008` and the `NNNNNN_name.up.sql` / `NNNNNN_name.down.sql` naming pattern.
2. THE Migration files SHALL NOT alter or drop any table, column, index or type that existed before this feature.
3. WHEN all new Migrations are applied, rolled back one by one and applied again against an empty database, THE Migrations SHALL succeed at every step.
4. WHEN the new Migrations are applied to a database that already contains `skills` rows, THE Migrations SHALL leave those rows unchanged.

### Requirement 5: SQLC queries and generated code

**User Story:** As a developer, I want all new database access to go through SQLC-generated code, so that queries are parameterised and type-checked.

#### Acceptance Criteria

1. THE Server SHALL contain SQLC query files `features/auth/queries/users.sql`, `features/auth/queries/refresh_tokens.sql`, `features/auth/queries/password_reset_tokens.sql` and `features/user_skills/queries/user_skills.sql`.
2. THE `users.sql` file SHALL define the queries CreateUser, GetUserByID, GetUserByEmail, GetUserByUsername, UpdateUser, UpdateUserPassword, UpdateLastLogin and DeactivateUser.
3. THE `refresh_tokens.sql` file SHALL define the queries CreateRefreshToken, GetRefreshTokenByHash, RevokeRefreshToken, RotateRefreshToken, RevokeRefreshTokenFamily, RevokeAllUserRefreshTokens and DeleteExpiredRefreshTokens.
4. THE `password_reset_tokens.sql` file SHALL define the queries CreatePasswordResetToken, GetPasswordResetTokenByHash, MarkPasswordResetTokenUsed, InvalidateUserPasswordResetTokens and DeleteExpiredPasswordResetTokens.
5. THE `user_skills.sql` file SHALL define the queries CreateUserSkill, GetUserSkills, GetUserSkillByID, UpdateUserSkill, DeleteUserSkill, DeleteAllUserSkills and CheckUserSkillExists, and every query that reads or writes by user skill id SHALL also filter by `user_id`.
6. THE `sqlc.yaml` file SHALL contain one added block per feature (`features/auth` and `features/user_skills`) that follows the existing block settings (`pgx/v5`, `emit_json_tags`, `timestamptz` to `time.Time`).
7. THE Server SHALL contain generated code in `features/auth/db` and `features/user_skills/db` produced by `make sqlc` and not edited by hand.
8. THE Server SHALL NOT define a hard-delete query for users in this version.
9. WHEN `go build ./...` runs after generation, THE Server SHALL compile without errors.

### Requirement 6: Configuration

**User Story:** As an operator, I want authentication settings read from environment variables, so that no secret is stored in code.

#### Acceptance Criteria

1. THE Server SHALL read `JWT_SECRET` from the environment and SHALL NOT contain any default or hardcoded signing secret.
2. IF `JWT_SECRET` is unset, empty or shorter than 32 bytes, THEN THE Server SHALL fail at startup with an error that names `JWT_SECRET` and does not print its value.
3. THE Server SHALL read optional `ACCESS_TOKEN_TTL` (default 15 minutes), `REFRESH_TOKEN_TTL` (default 168 hours), `RESET_TOKEN_TTL` (default 30 minutes) and `BCRYPT_COST` (default 12) as settings with documented defaults.
4. IF an optional auth setting is present and invalid, THEN THE Server SHALL fail at startup with an error that names the setting.
5. THE `.env.example` file SHALL list `JWT_SECRET` with an empty or clearly non-secret placeholder value and the optional settings with their defaults.

### Requirement 7: Password hashing

**User Story:** As a user, I want my password stored only as a salted hash, so that a database leak does not reveal it.

#### Acceptance Criteria

1. THE Password_Hasher SHALL produce a bcrypt hash for a password and SHALL NOT return or log the plain password.
2. WHEN a password and the hash created from it are verified, THE Password_Hasher SHALL report a match.
3. WHEN a different password is verified against a hash, THE Password_Hasher SHALL report a mismatch.
4. WHEN the same password is hashed twice, THE Password_Hasher SHALL produce two different hashes.
5. IF a password is longer than 72 bytes, THEN THE Password_Hasher SHALL reject it with a validation error instead of silently truncating it.

### Requirement 8: Signup

**User Story:** As a new user, I want to register an account, so that I can sign in and store my skills.

#### Acceptance Criteria

1. WHEN a client sends `POST /api/v1/auth/signup` with valid first_name, last_name, email and password and an optional username, THE Auth_Feature SHALL create a User with a hashed password and respond 201 with an Envelope whose data contains a Safe_User_Profile, an Access_Token and a Refresh_Token.
2. THE Auth_Feature SHALL trim first_name, last_name and username and lower-case email before validation and storage.
3. IF first_name or last_name is empty or longer than 100 characters after trimming, THEN THE Auth_Feature SHALL respond 422.
4. IF email is not a valid address of at most 255 characters, THEN THE Auth_Feature SHALL respond 422.
5. IF a provided username is not 3 to 100 characters of letters, digits, underscore, dot or hyphen, THEN THE Auth_Feature SHALL respond 422.
6. IF the password is shorter than 8 characters or longer than 72 bytes, THEN THE Auth_Feature SHALL respond 422.
7. IF the request body is not valid JSON or contains unknown fields, THEN THE Auth_Feature SHALL respond 400.
8. IF the email already belongs to a User, THEN THE Auth_Feature SHALL respond 409 without creating a User.
9. IF the username already belongs to a User, THEN THE Auth_Feature SHALL respond 409 without creating a User.
10. IF two signup requests with the same email run concurrently, THEN THE Auth_Feature SHALL create exactly one User and respond 409 to the other request by mapping the unique-constraint violation.
11. THE Auth_Feature SHALL NOT include `password_hash` or the plain password in any response or log line.

### Requirement 9: Signin

**User Story:** As a registered user, I want to sign in with email and password, so that I can access protected features.

#### Acceptance Criteria

1. WHEN a client sends `POST /api/v1/auth/signin` with a correct email and password for an active User, THE Auth_Feature SHALL respond 200 with a Safe_User_Profile, an Access_Token and a Refresh_Token and SHALL set `last_login_at` to the current time.
2. IF the email does not exist or the password does not match, THEN THE Auth_Feature SHALL respond 401 with the same message and the same status for both cases.
3. WHILE a User has `is_active` set to false, THE Auth_Feature SHALL respond 401 with the same generic message used for invalid credentials, without issuing tokens.
4. WHEN signin is attempted for a non-existent email, THE Auth_Feature SHALL still run a password hash comparison against a fixed dummy hash so response timing does not reveal whether the email exists.
5. IF email or password is missing or empty, THEN THE Auth_Feature SHALL respond 422.
6. WHEN signin succeeds, THE Auth_Feature SHALL store a new Refresh_Token hash that starts a new Token_Family.

### Requirement 10: Access tokens and authentication middleware

**User Story:** As a user, I want protected routes to accept only my valid access token, so that others cannot act as me.

#### Acceptance Criteria

1. THE Access_Token SHALL be a JWT signed with HS256 using the JWT_Secret and SHALL contain the claims `sub` (user id), `iat`, `exp` and `jti`.
2. THE Access_Token SHALL expire after the configured `ACCESS_TOKEN_TTL`.
3. WHEN a request to a protected route carries `Authorization: Bearer <valid Access_Token>`, THE Auth_Middleware SHALL place the user id in the request context and call the next handler.
4. IF the Authorization header is missing, malformed, expired, signed with another key, signed with an algorithm other than HS256 (including `none`), or has an invalid `sub`, THEN THE Auth_Middleware SHALL respond 401 with an Envelope and a generic message.
5. THE Auth_Middleware SHALL expose a function that returns the authenticated user id from a request context, so features can read it without importing the auth feature.
6. WHEN a protected request is authenticated for a User whose `is_active` is false or who no longer exists, THE Auth_Feature SHALL respond 401 on `GET /api/v1/auth/me`.

### Requirement 11: Refresh token rotation

**User Story:** As a signed-in user, I want to renew my session without re-entering my password, so that short-lived access tokens stay convenient.

#### Acceptance Criteria

1. WHEN a client sends `POST /api/v1/auth/refresh` with a valid, unexpired, unrevoked Refresh_Token, THE Auth_Feature SHALL issue a new Access_Token and a new Refresh_Token in the same Token_Family, revoke the presented token and record the new token as `replaced_by`, and respond 200.
2. THE Auth_Feature SHALL perform the revoke-and-issue steps of a rotation in one database transaction.
3. IF the Refresh_Token is unknown, expired or malformed, THEN THE Auth_Feature SHALL respond 401 with a generic message.
4. IF a Refresh_Token that was already revoked by rotation is presented again, THEN THE Auth_Feature SHALL revoke every token in its Token_Family and respond 401.
5. IF the owner of a Refresh_Token has `is_active` set to false, THEN THE Auth_Feature SHALL respond 401 and revoke the Token_Family.
6. WHEN two refresh requests present the same Refresh_Token concurrently, THE Auth_Feature SHALL accept at most one of them.
7. THE Auth_Feature SHALL accept the Refresh_Token in the JSON request body field `refresh_token`.

### Requirement 12: Signout

**User Story:** As a signed-in user, I want to sign out, so that my session can no longer be renewed.

#### Acceptance Criteria

1. WHEN an authenticated client sends `POST /api/v1/auth/signout` with a Refresh_Token that belongs to the authenticated User, THE Auth_Feature SHALL revoke that token's Token_Family and respond 200.
2. WHEN an authenticated client sends `POST /api/v1/auth/signout` with the body field `all` set to true, THE Auth_Feature SHALL revoke every Refresh_Token of the authenticated User.
3. WHEN the presented Refresh_Token is unknown or belongs to another User, THE Auth_Feature SHALL respond 200 and SHALL NOT revoke any token of another User.
4. WHEN a signed-out Refresh_Token is used on `POST /api/v1/auth/refresh`, THE Auth_Feature SHALL respond 401.
5. THE Auth_Feature SHALL document that an already issued Access_Token remains valid until it expires, because Access_Tokens are stateless and short-lived.

### Requirement 13: Current user

**User Story:** As a signed-in user, I want to read my own profile, so that a client can show who is signed in.

#### Acceptance Criteria

1. WHEN an authenticated client sends `GET /api/v1/auth/me`, THE Auth_Feature SHALL respond 200 with the Safe_User_Profile of the authenticated User.
2. IF no valid Access_Token is supplied, THEN THE Auth_Feature SHALL respond 401.
3. THE Auth_Feature SHALL NOT include `password_hash` in the response.

### Requirement 14: Password recovery

**User Story:** As a user who forgot a password, I want a time-limited, single-use reset link, so that I can regain access without exposing whether an email is registered.

#### Acceptance Criteria

1. WHEN a client sends `POST /api/v1/auth/forgot-password` with a syntactically valid email, THE Auth_Feature SHALL respond 202 with the same message and body whether or not a User with that email exists.
2. WHEN `forgot-password` is called for an existing active User, THE Auth_Feature SHALL invalidate that User's earlier unused Reset_Tokens, generate a Reset_Token of at least 32 random bytes from `crypto/rand`, store only its SHA-256 hash with an expiry of `RESET_TOKEN_TTL`, and pass the raw token to the Mailer.
3. IF the Mailer returns an error, THEN THE Auth_Feature SHALL log the failure without the raw token and still respond 202.
4. IF the email in `forgot-password` is syntactically invalid, THEN THE Auth_Feature SHALL respond 422.
5. WHEN a client sends `POST /api/v1/auth/reset-password` with a valid, unexpired, unused Reset_Token and a valid new password, THE Auth_Feature SHALL update the password hash, mark the Reset_Token used and revoke every Refresh_Token of that User in one database transaction, and respond 200.
6. IF the Reset_Token is unknown, expired or already used, THEN THE Auth_Feature SHALL respond 400 with a generic message.
7. IF the new password is shorter than 8 characters or longer than 72 bytes, THEN THE Auth_Feature SHALL respond 422 without consuming the Reset_Token.
8. WHEN two reset requests present the same Reset_Token concurrently, THE Auth_Feature SHALL accept at most one of them.
9. THE Server SHALL NOT write a raw Reset_Token or raw Refresh_Token to the logs or to any API response other than the response that issues a Refresh_Token.

### Requirement 15: Rate limiting

**User Story:** As an operator, I want authentication routes rate limited, so that password guessing and token spamming are slowed down.

#### Acceptance Criteria

1. THE Rate_Limiter SHALL limit requests per client IP address using a token bucket held in memory.
2. WHEN a client IP exceeds the limit on `signup`, `signin`, `refresh`, `forgot-password` or `reset-password`, THE Rate_Limiter SHALL respond 429 with an Envelope and a `Retry-After` header and SHALL NOT call the next handler.
3. WHEN the limit window passes, THE Rate_Limiter SHALL accept requests from that IP again.
4. THE Rate_Limiter SHALL keep separate buckets for different client IPs.
5. THE Rate_Limiter SHALL evict idle buckets so memory use does not grow without bound.
6. THE Rate_Limiter SHALL use the connection's remote address and SHALL NOT trust `X-Forwarded-For` unless a trusted-proxy setting is enabled.

### Requirement 16: List and read user skills

**User Story:** As a signed-in user, I want to see my skills, so that I know what my profile contains.

#### Acceptance Criteria

1. WHEN an authenticated client sends `GET /api/v1/users/me/skills`, THE User_Skills_Feature SHALL respond 200 with the list of the authenticated User's User_Skills, each including the nested skill `id` and `name`, ordered by skill name.
2. WHEN the authenticated User has no User_Skills, THE User_Skills_Feature SHALL respond 200 with an empty list.
3. WHEN an authenticated client sends `GET /api/v1/users/me/skills/{id}` for a User_Skill that belongs to the authenticated User, THE User_Skills_Feature SHALL respond 200 with that User_Skill.
4. IF the id in the path is not a valid UUID, THEN THE User_Skills_Feature SHALL respond 422.
5. IF the User_Skill does not exist or belongs to another User, THEN THE User_Skills_Feature SHALL respond 404 with the same message in both cases.
6. THE User_Skills_Feature SHALL return only User_Skills whose `user_id` equals the id from the Access_Token.

### Requirement 17: Add a user skill

**User Story:** As a signed-in user, I want to add a skill with a level and experience, so that my profile reflects what I know.

#### Acceptance Criteria

1. WHEN an authenticated client sends `POST /api/v1/users/me/skills` with an existing `skill_id` and a valid `proficiency_level` and optional `years_of_experience`, THE User_Skills_Feature SHALL create the User_Skill for the authenticated User and respond 201 with `id`, `user_id`, nested `skill`, `proficiency_level`, `years_of_experience`, `created_at` and `updated_at`.
2. THE User_Skills_Feature SHALL take the owner from the Access_Token and SHALL ignore or reject any `user_id` field in the request body.
3. IF `proficiency_level` is not one of the Proficiency_Levels, THEN THE User_Skills_Feature SHALL respond 422.
4. IF `years_of_experience` is negative or greater than 80, THEN THE User_Skills_Feature SHALL respond 422.
5. IF `skill_id` is missing or not a positive integer, THEN THE User_Skills_Feature SHALL respond 422.
6. IF `skill_id` does not match a row in `skills`, THEN THE User_Skills_Feature SHALL respond 404.
7. IF the authenticated User already has the Skill, THEN THE User_Skills_Feature SHALL respond 409 without changing the existing User_Skill.
8. IF two requests add the same Skill for the same User concurrently, THEN THE User_Skills_Feature SHALL create one User_Skill and respond 409 to the other by mapping the unique-constraint violation.
9. IF the request body is not valid JSON or contains unknown fields, THEN THE User_Skills_Feature SHALL respond 400.

### Requirement 18: Update a user skill

**User Story:** As a signed-in user, I want to change my level or experience for a skill, so that my profile stays current.

#### Acceptance Criteria

1. WHEN an authenticated client sends `PUT /api/v1/users/me/skills/{id}` with a valid `proficiency_level` and optional `years_of_experience` for a User_Skill that belongs to the authenticated User, THE User_Skills_Feature SHALL replace those two fields and respond 200 with the updated User_Skill.
2. WHEN a PUT request omits `years_of_experience`, THE User_Skills_Feature SHALL set it to NULL.
3. THE User_Skills_Feature SHALL NOT allow changing `skill_id` or `user_id` through a PUT request.
4. IF the User_Skill does not exist or belongs to another User, THEN THE User_Skills_Feature SHALL respond 404 and SHALL NOT modify any row.
5. IF `proficiency_level` or `years_of_experience` is invalid, THEN THE User_Skills_Feature SHALL respond 422 and SHALL NOT modify the row.
6. WHEN a User_Skill is updated, THE User_Skills_Feature SHALL advance its `updated_at`.

### Requirement 19: Remove a user skill

**User Story:** As a signed-in user, I want to remove a skill from my profile, so that I can correct mistakes.

#### Acceptance Criteria

1. WHEN an authenticated client sends `DELETE /api/v1/users/me/skills/{id}` for a User_Skill that belongs to the authenticated User, THE User_Skills_Feature SHALL delete it and respond 200 or 204 consistently with the Envelope convention chosen in the design.
2. IF the User_Skill does not exist or belongs to another User, THEN THE User_Skills_Feature SHALL respond 404 and SHALL NOT delete any row.
3. WHEN a User_Skill is deleted, THE User_Skills_Feature SHALL leave the referenced Skill row unchanged.

### Requirement 20: Route protection and registration

**User Story:** As a maintainer, I want routes registered in the existing router and protected by one middleware, so that the code stays consistent.

#### Acceptance Criteria

1. THE Server SHALL register the Auth_Feature and User_Skills_Feature through `routes.NewRouter` in `app/app.go` using the same registrar pattern as the skills feature.
2. THE Auth_Middleware SHALL protect `signout`, `me` and all `/api/v1/users/me/skills` routes.
3. WHEN a request uses a method not allowed for a registered auth or user skills path, THE Server SHALL respond 405 with an Envelope.
4. THE Server SHALL return every auth and user skills response, including errors, in the Envelope format.
5. THE Server SHALL NOT change the behavior of existing `/api/status` and `/api/skills` routes.
6. THE `auth` and `user_skills` features SHALL import only `shared/response`, `app/errors` and `app/middleware` from the rest of the module and SHALL NOT import each other or other features.

### Requirement 21: Error handling and information exposure

**User Story:** As a security reviewer, I want errors that do not leak internals, so that attackers learn nothing useful.

#### Acceptance Criteria

1. IF an unexpected error occurs in the Auth_Feature or User_Skills_Feature, THEN THE Server SHALL log the error and respond 500 with a generic message that contains no SQL, stack trace or token value.
2. THE Server SHALL limit request bodies for auth and user skills routes to 1 MiB.
3. THE Server SHALL use sentinel errors compared with `errors.Is` to map service errors to HTTP statuses in controllers.
4. THE Server SHALL set a request context that is passed to every repository call.

### Requirement 22: Testing

**User Story:** As a maintainer, I want automated tests for the new behavior, so that regressions are caught.

#### Acceptance Criteria

1. THE Server SHALL include unit tests with an in-memory fake repository in `features/auth/internal/fakerepo` and `features/user_skills/internal/fakerepo` for service behavior without a database.
2. THE Server SHALL include property-based tests with `pgregory.net/rapid` in files named `*_prop_test.go` for password hashing, access token validation, request validation and token rotation invariants.
3. THE Server SHALL include database tests using `internal/testdb` that cover the SQLC queries, unique constraints, foreign keys and ownership filters.
4. THE Server SHALL include a migration test that applies all new migrations, rolls them back and applies them again.
5. THE Server SHALL include HTTP-level tests for each route that cover success, validation failure, unauthorised access and cross-user access.
6. THE Server SHALL keep test fixtures in `testdata/` subfolders and SHALL NOT commit `testdata/rapid/*.fail` files.
7. WHEN `make lint` and `make test` run from `apps/server/`, THE Server SHALL pass both.

### Requirement 23: Documentation and decisions

**User Story:** As a maintainer, I want the new API and decisions documented, so that others can use and review it.

#### Acceptance Criteria

1. THE `apps/server/README.md` file SHALL document the new environment variables, the new routes and the migration commands.
2. WHEN a design decision such as the JWT library choice, bcrypt over Argon2id, or refresh token reuse detection is first implemented, THE commit that carries it SHALL add a `.worklog/README.md` entry with the next `Dn` id and end with a `Decision: Dn` trailer.
3. THE documentation and `.env.example` SHALL contain no real secret values.
