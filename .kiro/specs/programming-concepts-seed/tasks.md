# Implementation Plan: Programming Concepts Seed

## Overview

Add a `constructs` table and reshape `skill_similarity_mappings`, then build a transactional, change-aware seeder in `features/concepts/seeds` and register it in `cmd/seed`. All commands run from `apps/server/`. Snippets are out of scope.

## Tasks

- [x] 1. Add the constructs and mapping migration
  - [x] 1.1 Create `migrations/000008_constructs_and_mapping_fks.up.sql` and `.down.sql`
    - Create `constructs` with unique `code`, `language`, format and prefix checks, `updated_at` trigger.
    - Delete existing mapping rows, then replace `source`/`target` with `source_language`, `target_language`, nullable `source_construct_id` and `target_construct_id` FKs (`ON DELETE RESTRICT`).
    - Add the `source_language <> target_language` check, the `(target_construct_id IS NULL) = (relationship = 'none')` check, the `COALESCE` unique index and the lookup indexes. Keep the score range checks.
    - Write the down migration to restore the old columns from construct codes and drop `constructs`.
    - Use `make migrate-create name=constructs_and_mapping_fks` to create the files.
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6_
  - [x] 1.2 Extend `features/concepts/schema_test.go` for the new schema
    - Cover the `constructs` columns, the code prefix check, the FKs, the `none` check, the unique index with NULL construct IDs, the kept score checks, and migrate down then up.
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6_

- [x] 2. Update the sqlc queries and generated code
  - [x] 2.1 Rewrite `features/concepts/queries/skill_similarity_mappings.sql` for the new columns
    - Use language columns and a join to `constructs` for source/target code filters and lists.
    - Update `repositories/concepts_repository.go` to match.
    - _Requirements: 1.3, 1.4_
  - [x] 2.2 Create `features/concepts/queries/seed.sql` with the set-based seed queries
    - Add the upsert, reconcile and delete queries listed in the design, using `unnest` arrays, `IS DISTINCT FROM` guards and parameterized SQL only.
    - _Requirements: 2.1, 2.2, 2.3, 3.1, 3.2, 3.4, 4.1, 4.2, 4.3, 4.4, 5.1, 5.2, 5.3, 5.4, 5.5, 6.1, 6.2, 6.3, 7.1, 7.6, 7.7, 8.2, 8.4, 8.5, 8.7, 10.5_
  - [x] 2.3 Run `make sqlc` and fix existing tests that use the old mapping columns
    - Update `queries_test.go`, `concepts_prop_test.go`, `schema_test.go` and `catalogue_load_test.go` to the new shape. Do not hand-edit generated files.
    - _Requirements: 1.3, 1.4_

- [x] 3. Checkpoint: build and existing tests
  - Run `make migrate-up`, `make sqlc`, `make lint` and `make test`. Ask the user if questions arise.

- [x] 4. Implement the seeder
  - [x] 4.1 Create `features/concepts/seeds/load.go`
    - Load concepts with `catalogue.Load`, validate with `catalogue.ValidateEntries`, load languages and the registry, and parse each `comparison.json`.
    - Return one wrapped error for validation errors and `ErrEmptyCatalogue` for a missing or empty root.
    - _Requirements: 9.3, 9.5, 10.4_
  - [x] 4.2 Create `features/concepts/seeds/plan.go` with the pure `buildPlan`
    - Sort rows deterministically, build tag, relation and mapping rows, and return `ErrUnresolved` naming the Concept and the missing code for unknown parent, prerequisite, related and construct codes.
    - Represent Empty_Mappings with a nil target code, relationship `none`, action `new` and zero scores.
    - _Requirements: 2.5, 2.6, 3.3, 6.4, 7.3, 7.4, 7.5, 7.8_
  - [x] 4.3 Write unit tests for `buildPlan` in `plan_test.go`
    - Cover each unresolved reference kind, an Empty_Mapping, a null source and deterministic order.
    - _Requirements: 2.6, 3.3, 7.3, 7.4, 7.8_
  - [x] 4.4 Create `features/concepts/seeds/apply.go`
    - Run the nine ordered steps from the design with batches of 5,000 rows, translating codes to IDs from the upsert results, and return per-table counts.
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 3.1, 3.2, 3.4, 4.1, 4.2, 4.3, 4.4, 5.1, 5.2, 5.3, 5.4, 5.5, 6.1, 6.2, 6.3, 7.1, 7.2, 7.6, 7.7, 8.3, 8.4, 8.5, 8.7_
  - [x] 4.5 Create `features/concepts/seeds/seeds.go` with `Run(ctx, DB, Options)`
    - Load, plan, begin the transaction, apply, commit, and log per-table counts. Use a deferred rollback so any error or cancelled context leaves the database unchanged.
    - _Requirements: 8.1, 9.1, 9.2, 9.4, 10.4_

- [x] 5. Wire the seeder into the command
  - [x] 5.1 Register the concepts seeder in `cmd/seed/main.go` after skills
    - Read `CATALOGUE_DIR` with `os.LookupEnv` and pass it as `Options.Root`.
    - _Requirements: 10.1, 10.2, 10.3, 10.4_
  - [x] 5.2 Document the seeder
    - Add `CATALOGUE_DIR=data/programming` as a commented non-secret default in `.env.example`, a short section in `apps/server/README.md`, and the decisions in `.worklog/README.md` using the next `Dn` IDs.
    - _Requirements: 10.4_

- [x] 6. Write tests for the seeder
  - [x] 6.1 Create the test fixtures and integration tests
    - Put a small fixture catalogue in `features/concepts/seeds/testdata/`. Test a first seed, an Empty_Mapping row, objective order, removal of a parent with children, a cancelled context and an empty root with a seeded database.
    - _Requirements: 7.4, 8.4, 8.5, 9.4, 9.5_
  - [x] 6.2 Write property test for database equals catalogue
    - **Property 1: Database equals catalogue**
    - **Validates: Requirements 2.1, 2.2, 2.3, 2.4, 3.1, 3.2, 3.4, 4.1, 4.3, 4.4, 5.1, 5.3, 5.4, 5.5, 6.1, 6.3, 7.1, 7.2, 7.3, 7.5, 7.7, 8.4, 8.5, 8.7**
  - [x] 6.3 Write property test for idempotent re-runs
    - **Property 2: Re-running is idempotent**
    - **Validates: Requirements 8.1, 8.2**
  - [x] 6.4 Write property test for ID stability
    - **Property 3: IDs of unchanged natural keys are stable**
    - **Validates: Requirements 2.2, 4.2, 5.2, 6.2, 7.6, 8.3**
  - [x] 6.5 Write property test for input order independence
    - **Property 4: Input order does not matter**
    - **Validates: Requirements 2.5**
  - [x] 6.6 Write property test for unresolvable input
    - **Property 5: Unresolvable or invalid input changes nothing**
    - **Validates: Requirements 2.6, 3.3, 6.4, 7.8, 9.2, 9.3**
  - [x] 6.7 Test the delivered catalogue
    - Seed the real `data/programming`, compare concept count with `catalogue.Load`, and check that a second run changes no row.
    - _Requirements: 8.1, 8.2_
  - [x] 6.8 Add `cmd/seed` tests
    - Check the seeder order, exit 0 on success, exit 1 on failure and the `CATALOGUE_DIR` override.
    - _Requirements: 10.1, 10.2, 10.3, 10.4_

- [x] 7. Final checkpoint
  - Run `make lint` and `make test`, run `make seed` twice against the dev database, and confirm the second run reports no inserts, updates or deletes. Ask the user if questions arise.

## Notes

- Tasks marked `*` are optional property and test tasks. Skip them for a faster first pass.
- Run `go test -p 1 ./...` because database tests share one Postgres instance.
- Each property test runs at least 100 iterations with `pgregory.net/rapid`. Do not commit `testdata/rapid/*.fail` files.

## Task Dependency Graph

```json
{
"waves": [
  { "id": 0, "tasks": ["1.1"] },
  { "id": 1, "tasks": ["1.2", "2.1", "2.2"] },
  { "id": 2, "tasks": ["2.3"] },
  { "id": 3, "tasks": ["3"] },
  { "id": 4, "tasks": ["4.1", "4.2"] },
  { "id": 5, "tasks": ["4.3", "4.4"] },
  { "id": 6, "tasks": ["4.5"] },
  { "id": 7, "tasks": ["5.1", "5.2", "6.1"] },
  { "id": 8, "tasks": ["6.2", "6.3", "6.4", "6.5", "6.6", "6.7", "6.8"] },
  { "id": 9, "tasks": ["7"] }
]
}
```
