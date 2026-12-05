# Implementation Plan: Postgres Connection, Migrations and Skills Feature

## Overview

Add Postgres connectivity to `apps/server/` (pgx/v5 pool, `DATABASE_URL` config, startup check), the tooling for migrations (golang-migrate) and query generation (sqlc), and a self-contained `skills` feature with its table, queries and repository. The work is in Go. The skills feature is not wired into `app` and has no routes. Property-based testing does not apply, so tests are unit and integration tests. Integration tests skip when no database URL is set.

## Tasks

- [x] 1. Add the pgx dependency and the environment example
  - Run `go get github.com/jackc/pgx/v5` in `apps/server/` and keep the `go` directive compatible with the chosen pgx release (pin to the newest pgx v5 release that supports Go 1.23 if needed)
  - Add `DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_dev?sslmode=disable` to `.env.example`
  - Confirm `.gitignore` excludes `.env`
  - _Requirements: 1.5_

- [x] 2. Read DATABASE_URL in Config
  - [x] 2.1 Add DATABASE_URL to `app/config/config.go`
    - Replace the unused `Database` field with `DatabaseURL`
    - Return an error naming `DATABASE_URL` when it is empty or rejected by `pgxpool.ParseConfig`, without including the value in the message
    - Update the existing config tests so they set `DATABASE_URL`
    - _Requirements: 1.1, 1.2, 1.3, 1.4_
  - [x] 2.2 Write config unit tests
    - Cover missing, empty, malformed and valid values; assert the error names `DATABASE_URL` and does not contain the value
    - _Requirements: 1.1, 1.2, 1.3, 1.4_

- [x] 3. Create the connection pool and use it in App
  - [x] 3.1 Implement `app/database/database.go`
    - `NewPool(ctx, url)` creates a `pgxpool.Pool`, pings with a 5 second timeout, closes the pool and returns a wrapped error on failure, and never includes the URL in errors
    - _Requirements: 2.1, 2.2, 2.3, 2.5_
  - [x] 3.2 Write database package tests
    - Failure case with an unreachable host and a short timeout (no database needed); assert the error omits the URL
    - Success case against a real database, skipped when no database URL is set
    - _Requirements: 2.1, 2.2, 2.3, 2.5_
  - [x] 3.3 Wire the pool into `app.New`, `app.Run` and `cmd/server/main.go`
    - Change `New` to `New(ctx)`, create the pool after config loads, store it on `App`, and close it after the HTTP server stops in `Run`
    - Make `main` pass its signal context and exit with code 1 when `New` fails
    - Do not import `features/skills` from `app`
    - Update existing app tests for the new signature and for `DATABASE_URL`
    - _Requirements: 2.4, 2.6, 8.3_

- [x] 4. Checkpoint: config and connection
  - Ensure `go build ./...` and `go test ./...` pass without a database; ask the user if questions arise

- [x] 5. Add the local database and migration tooling
  - [x] 5.1 Add `docker-compose.yml` and Makefile `db-up` and `db-down` targets
    - Service `postgres` on image `postgres:16`, port 5432, database `skills_dev`, user and password `postgres`, named volume, `pg_isready` healthcheck
    - _Requirements: 7.1, 7.2, 7.3, 7.4_
  - [x] 5.2 Add Makefile `migrate-up`, `migrate-down` and `migrate-create` targets
    - Define `MIGRATIONS_PATH := features/skills/migrations`
    - Use `-include .env` and `export` so `DATABASE_URL` comes from `.env` when it is not already set
    - `migrate-create name=<x>` runs `migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)`
    - Do not run migrations from the Server
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5_

- [x] 6. Write the skills migration
  - Create `features/skills/migrations/000001_create_skills_table.up.sql` with the `set_updated_at` function, the `skills` table, the check constraints, the two partial unique indexes and the trigger, as written in the design
  - Create `000001_create_skills_table.down.sql` that drops the table and the function
  - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9, 4.10, 4.11_

- [x] 7. Set up sqlc
  - [x] 7.1 Add `sqlc.yaml` and `features/skills/queries/skills.sql`
    - Configure the schema and queries paths, `pgx/v5`, output to `features/skills/db`, and the `timestamptz` to `time.Time` override
    - Define `CreateSkill`, `GetSkill`, `ListRootSkills`, `ListChildSkills`, `UpdateSkill` and `DeleteSkill`
    - _Requirements: 5.1, 5.2, 5.4_
  - [x] 7.2 Add the Makefile `sqlc` target and generate the code
    - Run `sqlc generate` and commit the output in `features/skills/db/`
    - _Requirements: 5.2, 5.3, 5.5_

- [x] 8. Implement the skills repository
  - [x] 8.1 Implement `features/skills/repositories/skills_repository.go`
    - Define `Skill`, the sentinel errors and the `SkillsRepository` interface
    - Implement it over the generated `Queries`, converting `pgtype` values to `*int64` and `time.Time`
    - Map pgx errors with a `mapError(op, err)` helper using SQLSTATE and constraint names; make `Delete` return `ErrNotFound` on zero affected rows; wrap unmapped errors with the operation name
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 6.8, 8.1, 8.2, 8.4, 8.5_
  - [x] 8.2 Write unit tests for error mapping
    - Table-driven cases for `pgx.ErrNoRows`, each SQLSTATE and constraint name, the update versus delete foreign key distinction, and an unrelated error that must stay matchable with `errors.Is`
    - _Requirements: 6.3, 6.4, 6.5, 6.6, 6.7, 6.8_
  - [x] 8.3 Add `features/skills/skills.go`
    - `NewRepository(db db.DBTX) repositories.SkillsRepository`
    - _Requirements: 8.5_

- [x] 9. Write integration tests
  - [x] 9.1 Add a test helper for the database
    - Read `TEST_DATABASE_URL`, falling back to `DATABASE_URL`; skip with a message naming the missing variable; apply the `.up.sql` file to a clean state for each test
    - _Requirements: 9.1, 9.2, 9.3_
  - [x] 9.2 Write schema tests
    - Up, down and up again; `updated_at` changes and `created_at` does not on update; blank name, self-parent, duplicate sibling, duplicate root and restricted parent delete are rejected; the same name under different parents is allowed
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9, 4.10, 4.11_
  - [x] 9.3 Write repository tests
    - Create root and child, get, list roots and children ordered by name, update name and parent, delete, and each sentinel error from Requirement 6
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7_

- [x] 10. Document and verify independence
  - Update `apps/server/README.md` with setup steps: installing `migrate` and `sqlc`, `make db-up`, `make migrate-up`, `make sqlc`, recovery with `migrate force`, and the per-feature migration limitation
  - Add a check, as a Go test or a Makefile step, that fails when `app` imports `features/skills` or when `features/skills` imports `app/` or another feature
  - _Requirements: 8.1, 8.2, 8.3, 8.4_

- [x] 11. Final checkpoint
  - Run `make lint` and `make test` without a database, then `make db-up`, `make migrate-up` and the integration tests with `DATABASE_URL` set; confirm `sqlc generate` leaves no diff; ask the user if questions arise

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster MVP.
- Each task references specific requirements for traceability.
- Property-based tests are not used in this spec.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1"] },
    { "id": 1, "tasks": ["2.1", "3.1", "5.1", "6"] },
    { "id": 2, "tasks": ["2.2", "3.2", "3.3", "5.2", "7.1"] },
    { "id": 3, "tasks": ["4", "7.2"] },
    { "id": 4, "tasks": ["8.1"] },
    { "id": 5, "tasks": ["8.2", "8.3", "9.1"] },
    { "id": 6, "tasks": ["9.2", "9.3", "10"] },
    { "id": 7, "tasks": ["11"] }
  ]
}
```
