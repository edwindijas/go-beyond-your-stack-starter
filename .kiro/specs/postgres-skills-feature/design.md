# Design Document

## Overview

This design adds PostgreSQL connectivity, schema migrations and type-safe query generation to the Go server at `apps/server/`, and introduces a new `skills` feature as the first database-backed feature. The feature adds the `skills` table, its queries and a repository. It adds no HTTP endpoints.

Tooling, as requested:

- `github.com/jackc/pgx/v5` (`pgxpool`) for the connection pool.
- `golang-migrate` (CLI) for schema migrations.
- `sqlc` for generating Go code from SQL queries, using the `pgx/v5` SQL package.

Decisions made (the user accepted the recommended defaults when asked):

| Topic | Decision |
|---|---|
| Migration location | Per feature: `features/skills/migrations/` |
| Running migrations | Makefile targets that call the golang-migrate CLI. Not run at server startup. |
| Startup when Postgres is down | The server fails to start and exits with code 1 |
| Configuration | One `DATABASE_URL` environment variable |
| Local Postgres | `docker-compose.yml` in `apps/server/` |
| `id` | `BIGINT GENERATED ALWAYS AS IDENTITY` |
| Timestamps | `TIMESTAMPTZ NOT NULL DEFAULT now()`; `updated_at` maintained by a database trigger |
| `parent_id` | Nullable self-reference, `ON DELETE RESTRICT` |
| `name` uniqueness | Unique among siblings (same `parent_id`), and unique among root skills |
| Generated code | sqlc output is committed to git; `make sqlc` regenerates it |

Column names use snake_case (`parent_id`, `created_at`, `updated_at`), which is the Postgres convention. The Go domain type exposes `ParentID`, `CreatedAt` and `UpdatedAt`.

## Architecture

### Directory layout (new and changed files)

```
apps/server/
├── app/
│   ├── app.go                         # CHANGED: opens pool, closes it on shutdown (no skills wiring)
│   ├── config/config.go               # CHANGED: reads and validates DATABASE_URL
│   └── database/
│       └── database.go                # NEW: NewPool(ctx, url) with ping
├── features/
│   └── skills/
│       ├── skills.go                  # NEW: feature root, NewRepository(pool)
│       ├── migrations/
│       │   ├── 000001_create_skills_table.up.sql
│       │   └── 000001_create_skills_table.down.sql
│       ├── queries/
│       │   └── skills.sql             # sqlc input
│       ├── db/                        # sqlc output (committed, do not edit)
│       │   ├── db.go
│       │   ├── models.go
│       │   └── skills.sql.go
│       └── repositories/
│           └── skills_repository.go   # NEW: wraps sqlc Queries, returns domain types
├── sqlc.yaml                          # NEW
├── docker-compose.yml                 # NEW: dev Postgres
├── Makefile                           # CHANGED: db-up, db-down, migrate-*, sqlc
├── .env.example                       # CHANGED: DATABASE_URL
└── go.mod / go.sum                    # CHANGED: pgx/v5
```

### Dependency flow

```mermaid
graph TD
    main["cmd/server"] --> app["app"]
    app --> config["app/config"]
    app --> database["app/database"]
    database --> pgx["pgx/v5 pgxpool"]
    skills["features/skills (not wired yet)"] --> repo["features/skills/repositories"]
    repo --> sqlcdb["features/skills/db (sqlc)"]
    sqlcdb --> pgx
```

Rules that follow the existing project convention:

- `features/skills` does not import `app/*` or other features. It receives the pool through its constructor, typed as the sqlc-generated `DBTX` interface. This keeps the feature testable and independent.
- `app/database` owns pool creation. Features never read environment variables.
- The pool is created once in `app.New` and closed when `Run` returns. It is not passed to any feature in this change.
- `app` does not import `features/skills`. The skills feature compiles and is tested on its own, and is connected to the app when its routes are added.

### Startup and migration flow

```mermaid
sequenceDiagram
    participant Dev
    participant Make as Makefile
    participant PG as Postgres
    participant Srv as Server
    Dev->>Make: make db-up
    Make->>PG: docker compose up -d
    Dev->>Make: make migrate-up
    Make->>PG: migrate -path features/skills/migrations -database $DATABASE_URL up
    Dev->>Srv: make run
    Srv->>PG: pgxpool.New + Ping
    alt reachable
        Srv-->>Dev: listening on PORT
    else unreachable
        Srv-->>Dev: log error, exit code 1
    end
```

Limitation to know about: golang-migrate reads one directory per invocation, and version numbers share one `schema_migrations` table. With per-feature migration folders, adding a second feature with its own database tables means either passing several paths in the Makefile (running them in sequence breaks the shared version counter) or merging the folders. This design keeps `MIGRATIONS_PATH` as a Makefile variable pointing to the skills folder. Revisit when a second database-backed feature arrives.

## Components and Interfaces

### `app/config`

`Config` gains a `DatabaseURL string` field. The existing, unused `Database` field is replaced by it.

`New()` reads `DATABASE_URL`. It returns an error that names `DATABASE_URL` when the value is empty, or when `pgxpool.ParseConfig` rejects it. The error message must not include the URL, because it contains the password.

### `app/database`

```go
// NewPool creates a pgx connection pool for url and verifies connectivity.
func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error)
```

Behavior: `pgxpool.New(ctx, url)`, then `pool.Ping(ctx)` bounded by a 5 second timeout. On ping failure it closes the pool and returns a wrapped error without the URL.

### `app/app.go`

`New()` signature becomes `New(ctx context.Context) (*App, error)` so the pool can be created with the caller's context. `cmd/server/main.go` passes its signal context. `App` stores the pool. `Run` defers `pool.Close()`.

`app` does not import or wire `features/skills`. The feature stays independent until routes are added later. At that point `app.New` will pass the pool to the skills feature's route registrar, the same way `status.RegisterRoutes` is wired today. Until then the pool is opened, verified and closed by `app`, and nothing uses it.

### `features/skills`

```go
package skills

// NewRepository returns a Repository backed by Postgres.
func NewRepository(db db.DBTX) repositories.SkillsRepository
```

`repositories` package:

```go
type Skill struct {
    ID        int64
    Name      string
    ParentID  *int64
    CreatedAt time.Time
    UpdatedAt time.Time
}

var (
    ErrNotFound         = errors.New("skill not found")
    ErrDuplicateName    = errors.New("skill name already exists under this parent")
    ErrParentNotFound   = errors.New("parent skill not found")
    ErrHasChildren      = errors.New("skill has child skills")
    ErrInvalidHierarchy = errors.New("skill cannot be its own parent")
)

type SkillsRepository interface {
    Create(ctx context.Context, name string, parentID *int64) (Skill, error)
    GetByID(ctx context.Context, id int64) (Skill, error)
    ListRoots(ctx context.Context) ([]Skill, error)
    ListChildren(ctx context.Context, parentID int64) ([]Skill, error)
    Update(ctx context.Context, id int64, name string, parentID *int64) (Skill, error)
    Delete(ctx context.Context, id int64) error
}
```

The implementation maps pgx errors to the sentinel errors above:

| Postgres condition | SQLSTATE | Constraint | Sentinel |
|---|---|---|---|
| No row (`pgx.ErrNoRows`) | n/a | n/a | `ErrNotFound` |
| Unique violation | `23505` | `skills_name_parent_uidx`, `skills_name_root_uidx` | `ErrDuplicateName` |
| Foreign key violation on insert or update | `23503` | `skills_parent_id_fkey` | `ErrParentNotFound` |
| Foreign key violation on delete | `23503` | `skills_parent_id_fkey` | `ErrHasChildren` |
| Check violation | `23514` | `skills_no_self_parent` | `ErrInvalidHierarchy` |

Update and Delete distinguish the two foreign key cases by the operation, not by parsing the message. `Update` does not detect longer cycles (A → B → A). Cycle prevention is out of scope for this change and is noted under Error Handling.

### sqlc configuration (`apps/server/sqlc.yaml`)

```yaml
version: "2"
sql:
  - engine: "postgresql"
    schema: "features/skills/migrations"
    queries: "features/skills/queries"
    gen:
      go:
        package: "db"
        out: "features/skills/db"
        sql_package: "pgx/v5"
        emit_json_tags: true
        overrides:
          - db_type: "timestamptz"
            go_type: "time.Time"
```

sqlc reads the golang-migrate `.up.sql` files as the schema and ignores `.down.sql` files. The `timestamptz` override applies to non-null columns, which is every timestamp column in this schema.

### Queries (`features/skills/queries/skills.sql`)

```sql
-- name: CreateSkill :one
INSERT INTO skills (name, parent_id) VALUES ($1, $2) RETURNING *;

-- name: GetSkill :one
SELECT * FROM skills WHERE id = $1;

-- name: ListRootSkills :many
SELECT * FROM skills WHERE parent_id IS NULL ORDER BY name;

-- name: ListChildSkills :many
SELECT * FROM skills WHERE parent_id = $1 ORDER BY name;

-- name: UpdateSkill :one
UPDATE skills SET name = $2, parent_id = $3 WHERE id = $1 RETURNING *;

-- name: DeleteSkill :execrows
DELETE FROM skills WHERE id = $1;
```

`Delete` returns `ErrNotFound` when `DeleteSkill` affects zero rows. `updated_at` is set by the trigger, so `UpdateSkill` does not set it.

### Makefile targets

| Target | Command |
|---|---|
| `db-up` | `docker compose up -d postgres` |
| `db-down` | `docker compose down` |
| `migrate-create name=<x>` | `migrate create -ext sql -dir $(MIGRATIONS_PATH) -seq $(name)` |
| `migrate-up` | `migrate -path $(MIGRATIONS_PATH) -database "$$DATABASE_URL" up` |
| `migrate-down` | `migrate -path $(MIGRATIONS_PATH) -database "$$DATABASE_URL" down 1` |
| `sqlc` | `sqlc generate` |

`MIGRATIONS_PATH := features/skills/migrations`. The migrate targets load `.env` through `include .env` guarded with `-include`, and export it. The `migrate` and `sqlc` CLIs are installed by the developer (documented in the README). The Postgres driver for the CLI requires the `postgres` build tag, which `brew install golang-migrate` includes.

## Data Models

### Table `skills`

`000001_create_skills_table.up.sql`:

```sql
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE skills (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    parent_id  BIGINT      REFERENCES skills (id) ON DELETE RESTRICT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT skills_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT skills_no_self_parent CHECK (parent_id IS NULL OR parent_id <> id)
);

CREATE UNIQUE INDEX skills_name_parent_uidx ON skills (parent_id, name) WHERE parent_id IS NOT NULL;
CREATE UNIQUE INDEX skills_name_root_uidx   ON skills (name)            WHERE parent_id IS NULL;

CREATE TRIGGER skills_set_updated_at
    BEFORE UPDATE ON skills
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

Two partial unique indexes are used because a plain `UNIQUE (parent_id, name)` treats NULL parents as distinct, which would allow duplicate root names. This avoids `NULLS NOT DISTINCT`, which needs Postgres 15 or later. Name comparison is case-sensitive.

`000001_create_skills_table.down.sql`:

```sql
DROP TABLE IF EXISTS skills;
DROP FUNCTION IF EXISTS set_updated_at();
```

Dropping the table also drops its indexes and trigger. `set_updated_at` is a generic function that later features may reuse. If one does, its creation should move to its own migration before that feature lands.

### Local Postgres (`docker-compose.yml`)

Service `postgres` using image `postgres:16`, port `5432:5432`, database `skills_dev` (user and password `postgres` for local development only), named volume for data, and a `pg_isready` healthcheck.

### Environment

`.env.example` gains:

```
DATABASE_URL=postgres://postgres:postgres@localhost:5432/skills_dev?sslmode=disable
```

The real `.env` is gitignored already (confirm in `apps/server/.gitignore` during implementation) and must be updated by the developer.

### Dependencies

`go.mod` adds `github.com/jackc/pgx/v5`. The `go` directive stays at 1.23 unless the chosen pgx release requires a newer version. If it does, pin to the newest pgx v5 release that supports Go 1.23. golang-migrate and sqlc are external CLI tools and are not added to `go.mod`.

## Error Handling

- **Missing or malformed `DATABASE_URL`**: `config.New` returns an error naming `DATABASE_URL`. `main` logs it and exits with code 1.
- **Postgres unreachable at startup**: `database.NewPool` returns a wrapped error after the 5 second ping timeout. `app.New` returns it, and `main` exits with code 1.
- **Secrets in errors**: no error or log line includes the connection string.
- **Repository errors**: pgx errors are mapped to the sentinel errors listed under Components. Unmapped errors are returned wrapped with the operation name (`fmt.Errorf("create skill: %w", err)`), so callers can use `errors.Is`.
- **Pool shutdown**: `Run` closes the pool after the HTTP server stops, so in-flight requests finish first.
- **Cycles**: a cycle longer than one level (A → B → A) is not prevented by this change. It would need a recursive check or trigger. This is a known gap, to be addressed when endpoints let users re-parent skills.
- **Migration failure or dirty state**: handled by golang-migrate. The README documents `migrate force <version>` for recovering from a dirty state.

## Testing Strategy

Property-based testing does not fit this change: it is configuration, SQL schema, generated code and a thin mapping layer, with no pure functions over a large input space. The strategy uses example-based and integration tests instead.

**Unit tests (no database)**

- `config`: `DATABASE_URL` missing, empty, malformed (for example `not a url` and `http://x`), and valid. Assert the error names `DATABASE_URL` and does not contain the URL value. Existing tests set `DATABASE_URL` where needed so they keep passing.
- Repository error mapping: a table-driven test of the mapping function with `*pgconn.PgError` values for each SQLSTATE and constraint name, plus `pgx.ErrNoRows`, plus an unrelated error.

**Integration tests (require Postgres)**

- Run against the `docker-compose` database using `DATABASE_URL` (or `TEST_DATABASE_URL`). Tests skip with a clear message when the variable is unset, so `make test` still works without a database.
- Each test creates its own schema or truncates `skills`, applying the `.up.sql` file directly.
- Cover: migration up then down then up; `database.NewPool` success and failure (bad host, with a short timeout); create root and child; get; list roots and children ordered by name; update name and parent; delete; delete of a parent with children returns `ErrHasChildren`; duplicate sibling name and duplicate root name return `ErrDuplicateName`; same name under different parents is allowed; non-existent parent returns `ErrParentNotFound`; self-parent returns `ErrInvalidHierarchy`; blank name is rejected; `updated_at` changes on update while `created_at` does not; `ErrNotFound` for get, update and delete of a missing id.

**Smoke checks**

- `sqlc generate` produces no diff against the committed `features/skills/db/`.
- `go build ./...`, `go vet ./...` and `make lint` pass.
- `make db-up`, `make migrate-up` and `make run` start the server against the local database.

**Correctness properties**: not applicable, for the reasons given above.

## Requirements Traceability

| Requirement | Covered in |
|---|---|
| 1. Database Configuration | Components: `app/config`; Data Models: Environment; Error Handling |
| 2. Connection at Startup | Components: `app/database`, `app/app.go`; Startup and migration flow; Error Handling |
| 3. Schema Migrations | Components: Makefile targets; Architecture: Startup and migration flow |
| 4. Skills Table | Data Models: Table `skills` |
| 5. Query Generation | Components: sqlc configuration, Queries |
| 6. Skills Repository | Components: `features/skills` repository and error mapping |
| 7. Local Development Database | Data Models: Local Postgres; Makefile targets |
| 8. Feature Independence | Architecture: Dependency flow and rules; Components: `app/app.go` |
| 9. Optional Integration Tests | Testing Strategy: Integration tests |
