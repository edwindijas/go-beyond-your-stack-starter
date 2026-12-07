# Requirements Document

## Introduction

This feature stores the programming concepts catalogue (`apps/server/data/programming/`) and the cross-language similarity data (`comparison.json` per concept) in PostgreSQL, and generates the Go access code with sqlc. It covers migrations, handwritten SQL queries, the sqlc configuration, generated Go code, a thin repository that rebuilds the catalogue's JSON shape, and integration tests.

**Out of scope:** HTTP routes, controllers, services, a catalogue importer or seed command, and any change to catalogue data. Importing is a follow-up task (see Risks in the design).

## Glossary

- **Concept**: a row in `programming_concepts`. Its primary key `id` is an auto-increment number. Its public identifier is `code`, the catalogue's `prog.*` string (the `id` field in `concept.json`).
- **Code**: the `prog.*` string stored in `programming_concepts.code`.
- **Mapping**: a row in `skill_similarity_mappings`, describing how a source language construct relates to a target language construct for one Concept.
- **Handwritten SQL**: migration files and `queries/*.sql`.
- **Generated code**: Go files in `features/concepts/db/` written only by `sqlc generate`.

## Requirements

### Requirement 1: Programming concepts table

1. THE migration SHALL create `programming_concepts` with `id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY`, `code TEXT NOT NULL UNIQUE`, `name`, `slug`, `description`, `level`, `category`, nullable `parent_id BIGINT`, `created_at` and `updated_at`. `name` keeps the display title (for example "Abstraction"). The catalogue's string `id` is stored in `code`.
2. `parent_id` SHALL be a foreign key to `programming_concepts(id)` with `ON DELETE RESTRICT`. Every other table SHALL reference a concept through its numeric `id`, never through `code`.
3. THE table SHALL reject a concept that is its own parent, a `code` not matching `^prog(\.[a-z0-9]+(-[a-z0-9]+)*)+$`, a `code` whose last segment differs from `slug`, a non-kebab-case `slug` or `category`, and blank `name` or `description`.
4. `(level, slug)` SHALL be unique, matching the catalogue rule that the last ID segment is unique within a level.
5. `level` SHALL be a Postgres enum `concept_level` (`basic`, `intermediate`, `advanced`).
6. `updated_at` SHALL be maintained by the existing `set_updated_at()` trigger function.
7. `sub_concepts` SHALL NOT be stored. Children SHALL be read with `WHERE parent_id = $1`.

### Requirement 2: Concept relation tables

1. All concept foreign key columns are `BIGINT`. `concept_prerequisites(concept_id, prerequisite_concept_id)` and `concept_related_concepts(concept_id, related_concept_id)` SHALL have a composite primary key, foreign keys to `programming_concepts(id)` with `ON DELETE CASCADE`, and a check rejecting equal columns.
2. `concept_learning_objectives(id, concept_id, objective, position)` SHALL have an identity primary key, a cascading foreign key, a non-blank `objective`, `position >= 0`, and `UNIQUE (concept_id, position)` that is `DEFERRABLE INITIALLY DEFERRED` so a reorder can run in one statement.
3. `tags(id, name)` SHALL have an identity primary key and a unique, kebab-case `name`. `concept_tags(concept_id, tag_id)` SHALL have a composite primary key. `concept_id` cascades on delete. `tag_id` is `ON DELETE RESTRICT`.
4. Related concepts SHALL be stored in both directions, because the catalogue requires symmetry. The `Add` and `Remove` queries SHALL write and delete both rows in one statement.

### Requirement 3: Skill similarity mappings table

1. THE migration SHALL create `skill_similarity_mappings` with the columns listed in the design. Each key of the `scores` object SHALL be its own `NUMERIC(4,3) NOT NULL` column named `scores_<key>`. No JSON or JSONB column SHALL be used.
2. Every score column and `overall_similarity` SHALL have a CHECK constraint `BETWEEN 0 AND 1`.
3. `skill_id BIGINT` SHALL reference `programming_concepts(id)` with `ON DELETE CASCADE`. It SHALL NOT reference the existing `skills` table, which holds technologies, not catalogue concepts.
4. `UNIQUE (skill_id, source, target)` SHALL prevent duplicate mappings. A check SHALL reject `source = target`.
5. `relationship` and `learning_action` SHALL be Postgres enums (`similarity_relationship`, `learning_action`) holding the values present in the catalogue data.
6. Mappings SHALL be directional. A row for A to B and a row for B to A are separate rows with their own scores.
7. Catalogue entries whose `source` or `target` is `null` SHALL NOT be stored. Both columns are `NOT NULL`.

### Requirement 4: Migrations

1. Migrations SHALL be numbered `000004` to `000007`, created with `make migrate-create`, each with `.up.sql` and `.down.sql`.
2. Applying all migrations to an empty database SHALL succeed. Reverting them with `down` SHALL leave exactly the state after `000003`.
3. No migration SHALL alter or drop an existing table, type or function.

### Requirement 5: Queries and sqlc

1. Handwritten queries SHALL live in `features/concepts/queries/` in six files named in the design, using the operations listed in the design.
2. `sqlc.yaml` SHALL gain a second `sql` entry in the existing file. No second config file SHALL be added.
3. Generated code SHALL be written to `features/concepts/db/` by `make sqlc` and SHALL NOT be edited by hand. `make sqlc` SHALL produce no further diff when run twice.
4. Score columns SHALL map to `float64`. The nullable `parent_id` SHALL map to `pgtype.Int8`, as `skills.parent_id` does.

### Requirement 6: Retrieval

1. A single query (`GetConceptDetailByCode`) SHALL return a concept with `prerequisites`, `sub_concepts` and `related_concepts` as arrays of codes, `learning_objectives` ordered by `position`, `tags` as names, and the parent's code, in one round trip.
2. Numeric IDs SHALL NOT appear in the reconstructed catalogue shape. Its `id` is `code` and its `parent_id` is the parent's `code`.
3. A repository method SHALL map that row to a struct that marshals to the catalogue's `concept.json` shape.
4. Mappings SHALL be retrievable by skill (numeric ID or code), by source, by target, by source and target together, and filtered by relationship and minimum overall similarity, each returning the individual score columns.

### Requirement 7: Tests and layout

1. Integration tests SHALL skip when neither `TEST_DATABASE_URL` nor `DATABASE_URL` is set, like the skills tests.
2. The skills test helper SHALL keep working after the new migrations exist (see design, "Impact on existing code").
3. Fixtures SHALL live in `testdata/` subfolders.
4. `features/concepts` SHALL import only `shared/response`, `app/errors` and `app/middleware` from the project, and no other feature.
5. `make lint`, `make test` and `make validate-catalogue path=data/programming` SHALL pass.

## Acceptance criteria

| # | Criterion | Verified by |
|---|---|---|
| A1 | `make migrate-up` on an empty database applies 7 migrations. `migrate down` x4 returns to version 3 with only the `skills` objects and `set_updated_at()` left. `up` again succeeds. | `TestMigrationsUpDownUp` |
| A2 | Inserting a concept with parent equal to itself, a malformed or duplicate `code`, a `code`/slug mismatch, or an unknown parent fails with the named constraint. | `TestConceptConstraints` |
| A3 | Deleting a concept with children fails (RESTRICT). Deleting a leaf removes its prerequisite, related, objective and tag rows and its mappings. | `TestConceptDeleteBehaviour` |
| A4 | Adding the same prerequisite, related pair, tag link or mapping twice leaves one row (query) or fails on the unique constraint (raw insert). | `TestDuplicateRelationships` |
| A5 | `AddRelatedConcept(a, b)` produces rows (a,b) and (b,a). `RemoveRelatedConcept(b, a)` removes both. | `TestRelatedConceptsSymmetric` |
| A6 | Objectives come back in `position` order. A swap of two positions in one transaction succeeds. | `TestObjectiveOrdering` |
| A7 | Any score or `overall_similarity` outside [0,1] is rejected. Any value inside [0,1] with up to 3 decimals is accepted and read back equal. | `TestScoreRangeProp` (rapid) |
| A8 | `GetConceptDetailByCode` on a concept with every relation returns all five arrays, holding codes (not numbers) where the catalogue holds concept IDs. On a concept with none it returns empty slices, not nil. | `TestGetConceptDetail` |
| A9 | `GetConceptHierarchy(root, depth)` returns the root and descendants to that depth, depth-first, with a path array. | `TestConceptHierarchy` |
| A10 | The six mapping lookups return rows with all seven score columns populated. `FilterSimilarityMappings` with `min_overall` and `relationship` returns only matching rows. | `TestSimilarityMappingQueries` |
| A11 | The full catalogue (391 concepts, 38,853 non-null mappings) loads without a constraint violation. | `TestCatalogueLoadsIntoSchema` (skipped unless the data directory exists) |
| A12 | `sqlc generate` leaves `git diff` empty on a second run. `sqlc compile`, `go build ./...`, `make lint` and `make test` pass. | CI commands in design |
