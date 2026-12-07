# Implementation Plan: Programming Concepts Database Layer

## Overview

Add migrations 000004 to 000007, a second sqlc entry, handwritten queries, generated Go code, a thin repository and integration tests. The SQL, queries and sqlc config are given in full in `design.md` (sections 4, 7). Copy them as written. Run everything from `apps/server`. Do not edit generated files. Do not add routes, services, controllers or an importer.

Commit order matters for the worklog: the first commit that carries code must also add the decision entries to `.worklog/README.md` and end with `Decision: Dn` trailers (see design section 2).

## Tasks

- [x] 1. Migrations
  - [x] 1.1 Create 000004 `create_programming_concepts`
    - Run `make migrate-create name=create_programming_concepts`, paste the up and down SQL from design section 4
    - Add worklog entries for the decisions (feature and sqlc layout, mapping model, score type, numeric key with `code`) in this commit and add the `Decision:` trailers
    - _Requirements: 1.1 to 1.7, 4.1, 4.3_
  - [x] 1.2 Create 000005 `create_concept_relations`, 000006 `create_tags`, 000007 `create_skill_similarity_mappings`
    - Same method, one commit per migration or one commit for all three. All concept references are `BIGINT` foreign keys to `programming_concepts(id)`
    - _Requirements: 2.1 to 2.4, 3.1 to 3.7, 4.1, 4.3_
  - [x] 1.3 Verify on a scratch database
    - `make db-up`, `make migrate-up`, `make migrate-down` four times, check version 3 state, `make migrate-up` again
    - _Requirements: 4.2, A1_

- [x] 2. Fix the existing skills test helper
  - Extend the reset string in `features/skills/internal/testdb/testdb.go` as described in design section 9, edit 1
  - Run `make test` twice with `TEST_DATABASE_URL` set and confirm both runs pass
  - Confirm `features/skills/schema_test.go` still passes
  - _Requirements: 7.2_

- [x] 3. sqlc configuration and queries
  - [x] 3.1 Add the second `sql` entry to `sqlc.yaml` (design 7.2). Do not create another config file
    - _Requirements: 5.2, 5.4_
  - [x] 3.2 Create the six files in `features/concepts/queries/` with the content in design 7.3
    - _Requirements: 5.1_
  - [x] 3.3 Run `sqlc compile`, then `make sqlc`
    - Commit the new `features/concepts/db/` and the regenerated `features/skills/db/models.go`. Say in the commit message that both are generated
    - Run `make sqlc` again and confirm `git diff --exit-code -- features/*/db` is empty
    - Run `go build ./...`
    - Compare the generated types with design section 8. Differences mean the SQL was copied wrongly
    - _Requirements: 5.3, 5.4, A12_

- [x] 4. Feature package and test helper
  - [x] 4.1 Create `features/concepts/internal/testdb/testdb.go`
    - Copy the skills helper. Use the same reset string as task 2. Fix the relative path comment
    - _Requirements: 7.1, 7.4_
  - [x] 4.2 Create `features/concepts/repositories/` and `features/concepts/concepts.go`
    - `Concept`, `HierarchyNode`, `ConceptSummary`, `SimilarityMapping` (with a `Scores` struct), `SimilarityFilter` and the `ConceptsRepository` interface from design 10.1
    - Constructor takes `db.DBTX` (as in `skills.NewRepository`). Transactions need a `pgxpool.Pool`, so `ReplaceConcept` takes the pool or a `BeginTx`-capable type through a small interface
    - Map `pgx.ErrNoRows` to `ErrNotFound`, SQLSTATE 23503 on delete to `ErrHasChildren`, 23505 to `ErrDuplicate`, 23514 to `ErrInvalid`. Match with `errors.Is` and wrap with `%w`, following `features/skills/repositories`
    - The public API of the repository uses `code` strings. Resolve codes to numeric IDs internally with `GetConceptByCode` and keep the numeric ID in `Concept.PK` (`json:"-"`). Never expose numeric IDs in the catalogue shape
    - Convert `ParentCode` (`pgtype.Text`) to `*string` and guarantee non-nil slices
    - Import no other feature
    - _Requirements: 6.1, 6.2, 6.3, 7.4_

- [x] 5. Integration and property tests
  - [x] 5.1 Schema and constraint tests: `TestMigrationsUpDownUp`, `TestConceptConstraints`, `TestConceptDeleteBehaviour`, `TestDuplicateRelationships`
    - _Requirements: A1 to A4_
  - [x] 5.2 Query tests: `TestConceptCRUD`, `TestRelatedConceptsSymmetric`, `TestObjectiveOrdering`, `TestTagQueries`, `TestConceptHierarchy`, `TestGetConceptDetail`, `TestSimilarityMappingQueries`
    - Fixtures in `testdata/`. No `t.Parallel`
    - _Requirements: A5, A6, A8, A9, A10_
  - [x] 5.3 Property tests with rapid: `TestScoreRangeProp`, `TestObjectiveOrderProp`
    - Delete any `testdata/rapid/*.fail` before committing
    - _Requirements: A6, A7_
  - [x] 5.4 `TestCatalogueLoadsIntoSchema`
    - Use the `catalogue` package to read concepts. Read `comparison.json` files directly. Load in two passes: all concepts parent-first (resolve `parent_id` through `GetConceptByCode`), then prerequisites, related links, objectives, tags and mappings, each resolving codes to numeric IDs. Skip entries with a null `source` or `target`, and skip directories without a `concept.json`. Assert the counts in A11. Do not assume any numeric ID value
    - _Requirements: A11_

- [x] 6. Final checks
  - `make lint`, `make test` (with a scratch `TEST_DATABASE_URL`), `make validate-catalogue path=data/programming`, `go build ./...`
  - Confirm `git status` shows no `.env`, `bin/` or `*.fail` files
  - _Requirements: 7.5, A12_
