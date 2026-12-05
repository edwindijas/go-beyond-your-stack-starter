# Requirements Document

## Introduction

This feature adds PostgreSQL connectivity, schema migrations and generated queries to the Go server at `apps/server/`, and adds a `skills` feature that owns the `skills` table. The `skills` feature has no HTTP endpoints and is not wired into the running application yet. It stays independent until routes are added in a later change.

## Glossary

- **Server**: The Go HTTP server in `apps/server/`.
- **Config**: The `app/config` package that reads and validates environment variables.
- **Database_Package**: The `app/database` package that creates the Pool.
- **Pool**: The `pgxpool.Pool` connection pool from `github.com/jackc/pgx/v5`.
- **DATABASE_URL**: The environment variable holding the Postgres connection string.
- **Skills_Feature**: The Go package tree under `apps/server/features/skills/`.
- **Skills_Table**: The Postgres table `skills` with columns `id`, `name`, `parent_id`, `created_at` and `updated_at`.
- **Skills_Migration**: The golang-migrate `.up.sql` and `.down.sql` files under `apps/server/features/skills/migrations/` that create and drop the Skills_Table.
- **Migration_Tool**: The golang-migrate command line tool.
- **Query_Generator**: The sqlc command line tool configured by `apps/server/sqlc.yaml`.
- **Generated_Queries**: The Go code that the Query_Generator writes to `apps/server/features/skills/db/`.
- **Skills_Repository**: The Go interface and implementation in `features/skills/repositories/` that wraps the Generated_Queries and returns domain types.
- **Makefile**: The file `apps/server/Makefile`.
- **Dev_Database**: The Postgres container defined in `apps/server/docker-compose.yml`.
- **Root_Skill**: A skill whose `parent_id` is NULL.

## Requirements

### Requirement 1: Database Configuration

**User Story:** As a developer, I want the database connection string read from one environment variable, so that the Server can be configured per environment.

#### Acceptance Criteria

1. THE Config SHALL read the connection string from DATABASE_URL.
2. IF DATABASE_URL is unset or empty, THEN THE Config SHALL return an error that names DATABASE_URL.
3. IF DATABASE_URL cannot be parsed as a Postgres connection string, THEN THE Config SHALL return an error that names DATABASE_URL.
4. THE Config SHALL exclude the DATABASE_URL value from every error message it returns.
5. THE `.env.example` file SHALL contain a DATABASE_URL entry that points to the Dev_Database.

### Requirement 2: Connection at Startup

**User Story:** As a developer, I want the Server to connect to Postgres at startup, so that a missing database is found immediately.

#### Acceptance Criteria

1. WHEN the Server starts, THE Database_Package SHALL create a Pool from the DATABASE_URL value.
2. WHEN the Pool is created, THE Database_Package SHALL ping Postgres with a timeout of 5 seconds.
3. IF the ping fails or times out, THEN THE Database_Package SHALL close the Pool and return an error.
4. IF the Database_Package returns an error at startup, THEN THE Server SHALL exit with code 1 without listening for HTTP requests.
5. THE Database_Package SHALL exclude the DATABASE_URL value from every error message it returns.
6. WHEN the Server stops, THE Server SHALL close the Pool after the HTTP server has stopped.

### Requirement 3: Schema Migrations

**User Story:** As a developer, I want schema migrations managed with golang-migrate, so that database changes are versioned and repeatable.

#### Acceptance Criteria

1. THE Makefile SHALL provide a `migrate-up` target that applies all pending migrations from `features/skills/migrations` using the Migration_Tool and DATABASE_URL.
2. THE Makefile SHALL provide a `migrate-down` target that reverts one migration using the Migration_Tool and DATABASE_URL.
3. THE Makefile SHALL provide a `migrate-create` target that creates a new sequentially numbered SQL migration pair from a `name` argument.
4. THE Makefile SHALL read DATABASE_URL from `apps/server/.env` when the variable is not already set in the environment.
5. THE Server SHALL NOT run migrations at startup.

### Requirement 4: Skills Table

**User Story:** As a developer, I want a `skills` table that supports a hierarchy, so that skills can have parent skills.

#### Acceptance Criteria

1. THE Skills_Migration SHALL create the Skills_Table with `id` as a `BIGINT` generated always as identity primary key.
2. THE Skills_Migration SHALL create the `name` column as `TEXT NOT NULL`.
3. THE Skills_Migration SHALL create the `parent_id` column as a nullable `BIGINT` that references `skills (id)` with `ON DELETE RESTRICT`.
4. THE Skills_Migration SHALL create the `created_at` and `updated_at` columns as `TIMESTAMPTZ NOT NULL DEFAULT now()`.
5. WHEN a row in the Skills_Table is updated, THE Skills_Table SHALL set `updated_at` to the current time through a database trigger.
6. IF a row is inserted or updated with a `name` that is empty or contains only whitespace, THEN THE Skills_Table SHALL reject the change.
7. IF a row is inserted or updated with `parent_id` equal to its own `id`, THEN THE Skills_Table SHALL reject the change.
8. IF a row is inserted or updated so that two skills with the same non-NULL `parent_id` have the same `name`, THEN THE Skills_Table SHALL reject the change.
9. IF a row is inserted or updated so that two Root_Skills have the same `name`, THEN THE Skills_Table SHALL reject the change.
10. IF a skill that is the `parent_id` of another skill is deleted, THEN THE Skills_Table SHALL reject the deletion.
11. WHEN the Skills_Migration `.down.sql` file is applied, THE Skills_Migration SHALL drop the Skills_Table and the `set_updated_at` function.

### Requirement 5: Query Generation

**User Story:** As a developer, I want type-safe query code generated from SQL, so that database access is checked at build time.

#### Acceptance Criteria

1. THE Query_Generator SHALL read the schema from `features/skills/migrations` and the queries from `features/skills/queries`.
2. THE Query_Generator SHALL write the Generated_Queries to `features/skills/db` using the `pgx/v5` SQL package.
3. THE Makefile SHALL provide a `sqlc` target that runs the Query_Generator.
4. THE queries file SHALL define queries to create a skill, get a skill by `id`, list Root_Skills ordered by `name`, list the children of a skill ordered by `name`, update the `name` and `parent_id` of a skill, and delete a skill.
5. THE Generated_Queries SHALL be committed to version control.

### Requirement 6: Skills Repository

**User Story:** As a developer, I want a repository for skills, so that later layers can use skills without knowing SQL.

#### Acceptance Criteria

1. THE Skills_Repository SHALL provide create, get by `id`, list Root_Skills, list children, update and delete operations.
2. THE Skills_Repository SHALL return a domain `Skill` with `ID`, `Name`, `ParentID`, `CreatedAt` and `UpdatedAt`, where `ParentID` is nil for a Root_Skill.
3. IF a get, update or delete targets an `id` that does not exist, THEN THE Skills_Repository SHALL return `ErrNotFound`.
4. IF a create or update violates a sibling or root `name` uniqueness rule, THEN THE Skills_Repository SHALL return `ErrDuplicateName`.
5. IF a create or update references a `parent_id` that does not exist, THEN THE Skills_Repository SHALL return `ErrParentNotFound`.
6. IF a delete targets a skill that has child skills, THEN THE Skills_Repository SHALL return `ErrHasChildren`.
7. IF an update sets `parent_id` equal to the skill's own `id`, THEN THE Skills_Repository SHALL return `ErrInvalidHierarchy`.
8. IF the database returns an error that is not listed in criteria 3 to 7, THEN THE Skills_Repository SHALL return that error wrapped with the operation name so that `errors.Is` still matches it.

### Requirement 7: Local Development Database

**User Story:** As a developer, I want a local Postgres, so that I can run the Server and tests without installing Postgres.

#### Acceptance Criteria

1. THE Dev_Database SHALL run Postgres 16 and expose port 5432.
2. THE Dev_Database SHALL persist its data in a named volume.
3. THE Dev_Database SHALL define a `pg_isready` health check.
4. THE Makefile SHALL provide a `db-up` target that starts the Dev_Database and a `db-down` target that stops it.

### Requirement 8: Feature Independence

**User Story:** As a developer, I want the skills feature to stay independent of the application wiring, so that it can be connected when its routes exist.

#### Acceptance Criteria

1. THE Skills_Feature SHALL NOT import any package under `app/`.
2. THE Skills_Feature SHALL NOT import any other feature package.
3. THE `app` package SHALL NOT import the Skills_Feature.
4. THE Skills_Feature SHALL NOT register any HTTP route.
5. THE Skills_Feature SHALL receive its database access through a constructor parameter and SHALL NOT read environment variables.

### Requirement 9: Optional Integration Tests

**User Story:** As a developer, I want the integration tests to be optional, so that the test suite runs without a database.

#### Acceptance Criteria

1. WHEN neither TEST_DATABASE_URL nor DATABASE_URL is set, THE integration tests SHALL skip with a message that names the missing variable.
2. WHERE TEST_DATABASE_URL is set, THE integration tests SHALL use it instead of DATABASE_URL.
3. WHEN `make test` runs without a database, THE test suite SHALL pass.
