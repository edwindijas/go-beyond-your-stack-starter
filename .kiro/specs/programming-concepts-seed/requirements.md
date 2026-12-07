# Requirements Document

## Introduction

This feature loads the programming concepts catalogue from `apps/server/data/programming` and the construct registry from `apps/server/data/lang/constructs.json` into PostgreSQL. It adds a seeder to the `concepts` feature and registers it in `cmd/seed`. The seeder writes concepts, concept relations, learning objectives, tags, constructs and similarity mappings with correct foreign keys.

Re-running the seeder applies changes to the data and removes rows that are no longer in the JSON. It keeps the numeric IDs of unchanged rows stable, so no relational data is broken.

Snippets (`snippets.json`) are out of scope and will be added later. HTTP routes are out of scope.

Existing tables used: `programming_concepts`, `concept_prerequisites`, `concept_related_concepts`, `concept_learning_objectives`, `tags`, `concept_tags`, `skill_similarity_mappings`. New table: `constructs`. Mappings are changed so they reference `constructs` and can hold an Empty_Mapping.

## Glossary

- **Seeder**: The Go function `Run(ctx, pool)` in `features/concepts/seeds` that loads the catalogue into the database.
- **Catalogue**: The set of `concept.json` and `comparison.json` files under `data/programming`, plus `data/lang/constructs.json`.
- **Concept**: A row in `programming_concepts`, identified in the JSON by `id` and in the database by `code`.
- **Code**: The unique natural key of a Concept (the JSON `id`, for example `prog.arrays`).
- **Construct**: A row in the new `constructs` table, identified by its `code` (for example `go.slices`) with a `language` key.
- **Mapping**: A row in `skill_similarity_mappings` describing how a source Construct relates to a target Construct for one Concept.
- **Empty_Mapping**: A Mapping whose target is `null`, as defined in `data/programming/README.md`.
- **Natural_Key**: The identifier from the JSON used to match rows between runs. Concepts, Constructs and tags use their code or name. Learning objectives use (Concept, position). Mappings use (Concept, source language, target language, source construct, target construct).
- **Database**: The PostgreSQL 16 instance reached through `DATABASE_URL`.
- **Run**: One execution of the Seeder.

## Requirements

### Requirement 1: Construct storage

**User Story:** As a developer, I want constructs stored in their own table, so that mappings reference them with foreign keys.

#### Acceptance Criteria

1. THE Database SHALL contain a `constructs` table with a generated numeric `id`, a unique `code`, a `language` key, a `name` and a `description`.
2. THE `constructs` table SHALL reject a `code` whose prefix before the first `.` differs from `language`.
3. THE `skill_similarity_mappings` table SHALL reference `constructs` through nullable `source_construct_id` and `target_construct_id` foreign keys.
4. THE `skill_similarity_mappings` table SHALL store `source_language` and `target_language` for every Mapping.
5. THE migration SHALL provide a `.down.sql` file that restores the previous schema.
6. THE migration SHALL keep the existing check constraints on score ranges.

### Requirement 2: Seed concepts

**User Story:** As a developer, I want every concept in the catalogue loaded, so that the database matches the files.

#### Acceptance Criteria

1. WHEN the Seeder runs, THE Seeder SHALL insert one `programming_concepts` row for every `concept.json` under `data/programming` that has no row with the same Code.
2. WHEN a Concept row exists with the same Code, THE Seeder SHALL update its `name`, `slug`, `description`, `level` and `category` to the JSON values.
3. WHEN a Concept has a `parent_id` Code, THE Seeder SHALL set the numeric `parent_id` to the `id` of the Concept with that Code.
4. WHEN a Concept has `parent_id` set to `null`, THE Seeder SHALL store a null `parent_id`.
5. THE Seeder SHALL resolve a `parent_id` Code that appears in the same Run regardless of file read order.
6. IF a `parent_id` Code matches no Concept in the Catalogue, THEN THE Seeder SHALL return an error naming the Concept and the missing Code.

### Requirement 3: Seed concept relations

**User Story:** As a developer, I want prerequisites and related concepts stored with correct foreign keys, so that the graph can be queried.

#### Acceptance Criteria

1. WHEN the Seeder runs, THE Seeder SHALL store one `concept_prerequisites` row for every prerequisite Code of every Concept, using the numeric IDs of both Concepts.
2. WHEN the Seeder runs, THE Seeder SHALL store one `concept_related_concepts` row for every related Code of every Concept, using the numeric IDs of both Concepts.
3. IF a prerequisite or related Code matches no Concept in the Catalogue, THEN THE Seeder SHALL return an error naming the Concept and the missing Code.
4. THE Seeder SHALL store each relation row at most once per Concept pair.

### Requirement 4: Seed learning objectives

**User Story:** As a developer, I want learning objectives attached to the right concept in order, so that lessons show them correctly.

#### Acceptance Criteria

1. WHEN the Seeder runs, THE Seeder SHALL store each learning objective with the numeric `concept_id` of its Concept and a `position` equal to its zero-based index in the JSON array.
2. WHEN a learning objective text at a given position changes in the JSON, THE Seeder SHALL update the existing row for that position and keep its `id`.
3. WHEN a Concept has fewer learning objectives than the database holds, THE Seeder SHALL delete the rows with a position at or above the new count.
4. WHEN a Concept has more learning objectives than the database holds, THE Seeder SHALL insert rows for the new positions.

### Requirement 5: Seed tags

**User Story:** As a developer, I want tags stored once and linked to concepts, so that I can filter concepts by tag.

#### Acceptance Criteria

1. WHEN the Seeder runs, THE Seeder SHALL store one `tags` row for each distinct tag name used by any Concept.
2. WHEN a tag name already exists, THE Seeder SHALL reuse the existing row and keep its `id`.
3. WHEN the Seeder runs, THE Seeder SHALL store one `concept_tags` row for every (Concept, tag) pair in the Catalogue.
4. WHEN a Concept no longer lists a tag, THE Seeder SHALL delete that `concept_tags` row.
5. WHEN no Concept uses a tag after the Run, THE Seeder SHALL delete that `tags` row.

### Requirement 6: Seed constructs

**User Story:** As a developer, I want the construct registry loaded, so that mappings can reference real constructs.

#### Acceptance Criteria

1. WHEN the Seeder runs, THE Seeder SHALL insert one `constructs` row for every entry in `data/lang/constructs.json` that has no row with the same Code.
2. WHEN a Construct row exists with the same Code, THE Seeder SHALL update its `name` and `description` and keep its `id`.
3. WHEN a Construct is no longer in `constructs.json` and no Mapping references it, THE Seeder SHALL delete that `constructs` row.
4. IF a Construct is no longer in `constructs.json` and a Mapping in the Catalogue still references it, THEN THE Seeder SHALL return an error naming the Construct and leave the Database unchanged.

### Requirement 7: Seed mappings

**User Story:** As a developer, I want comparison data stored against the right concept and constructs, so that skill gaps can be computed.

#### Acceptance Criteria

1. WHEN the Seeder runs, THE Seeder SHALL store one `skill_similarity_mappings` row for every Mapping in every `comparison.json`, with `skill_id` set to the numeric `id` of the Concept in the same directory.
2. THE Seeder SHALL set `source_construct_id` and `target_construct_id` to the `id` of the Construct with the matching Code.
3. WHEN a Mapping has a `null` source, THE Seeder SHALL store a null `source_construct_id`.
4. WHEN a Mapping is an Empty_Mapping, THE Seeder SHALL store a null `target_construct_id`, relationship `none`, learning action `new` and all scores `0`.
5. THE Seeder SHALL store the source language and target language from the enclosing JSON keys.
6. WHEN a Mapping already exists with the same Natural_Key, THE Seeder SHALL update its scores, `overall_similarity`, `relationship` and `learning_action` and keep its `id`.
7. WHEN a Mapping is no longer in the Catalogue, THE Seeder SHALL delete that row.
8. IF a Mapping source or target Code matches no Construct, THEN THE Seeder SHALL return an error naming the Concept and the missing Code.

### Requirement 8: Idempotent and change-aware re-runs

**User Story:** As a developer, I want to re-run the seeder safely, so that edits to the JSON reach the database without breaking IDs or relations.

#### Acceptance Criteria

1. WHEN the Seeder runs twice on an unchanged Catalogue, THE Seeder SHALL leave every table with the same rows, IDs and values as after the first Run.
2. WHEN the Seeder runs twice on an unchanged Catalogue, THE Seeder SHALL write no changed values on the second Run, so `updated_at` stays unchanged.
3. WHEN a Concept is changed in the Catalogue, THE Seeder SHALL keep the numeric `id` of that Concept and of every row that references it.
4. WHEN a Concept is removed from the Catalogue, THE Seeder SHALL delete its row and its learning objectives, prerequisites, related links, tags links and Mappings.
5. WHEN a removed Concept is the parent of other Concepts that remain, THE Seeder SHALL update the remaining children before deleting it, so the delete does not violate `parent_id`.
6. WHEN a removed Concept is still the parent of a Concept in the Catalogue, THE Seeder SHALL return an error naming both Concepts.
7. WHEN a relation (prerequisite, related Concept, tag link) is removed from the Catalogue, THE Seeder SHALL delete that relation row and keep the Concepts.

### Requirement 9: Atomicity and failure handling

**User Story:** As a developer, I want a failed seed to change nothing, so that the database is never left half-updated.

#### Acceptance Criteria

1. THE Seeder SHALL apply all writes of one Run in a single database transaction.
2. IF any step of a Run fails, THEN THE Seeder SHALL roll back the transaction and return a wrapped error.
3. IF the Catalogue fails validation by the `catalogue` package, THEN THE Seeder SHALL return an error and write nothing.
4. IF the context is cancelled during a Run, THEN THE Seeder SHALL roll back and return the context error.
5. IF a catalogue root is missing or has no concepts, THEN THE Seeder SHALL return an error and delete nothing.

### Requirement 10: Command integration

**User Story:** As a developer, I want `make seed` to load the concepts, so that I need one command.

#### Acceptance Criteria

1. THE `cmd/seed` command SHALL register the concepts seeder after the skills seeder.
2. WHEN `make seed` runs, THE `cmd/seed` command SHALL log the start of each seeder and exit 0 when all succeed.
3. IF a seeder fails, THEN THE `cmd/seed` command SHALL log the error and exit 1.
4. WHERE the environment variable `CATALOGUE_DIR` is set, THE Seeder SHALL read the Catalogue from that directory instead of `data/programming`.
5. THE Seeder SHALL use sqlc-generated queries with parameterized SQL only.
