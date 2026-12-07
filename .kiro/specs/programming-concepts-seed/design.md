# Design Document

## Overview

The seeder loads `data/programming` (concepts and comparisons) and `data/lang/constructs.json` into PostgreSQL. It runs in one transaction and makes the database equal to the JSON: new rows are inserted, changed rows are updated in place, and rows missing from the JSON are deleted. Rows are matched by Natural_Key, never by numeric ID, so IDs of unchanged rows never move.

Key decisions:

| Decision | Choice | Reason |
|---|---|---|
| Matching | Natural keys (concept `code`, construct `code`, tag `name`, `(concept, position)`, mapping key) | IDs are generated and must stay stable across runs. |
| Write strategy | Set-based upserts with `unnest` arrays, `ON CONFLICT DO UPDATE ... WHERE ... IS DISTINCT FROM` | The catalogue holds 391 concepts and tens of thousands of mappings. Row-by-row calls are slow. The guard keeps `updated_at` unchanged when nothing changed (Req 8.2). |
| Deletion | Each table is reconciled against the full set from the JSON in the same transaction | Removes stale rows without touching IDs of kept rows (Req 8). |
| Parent links | Two passes: upsert concepts, then set `parent_id` from the code-to-ID map | Parents can appear after children in file order (Req 2.5). |
| Mapping schema | Replace text `source`/`target` with language columns and nullable construct FKs | Gives real foreign keys and can store an Empty_Mapping (Req 1, 7). |
| Validation | Run `catalogue.Validate` first and abort on errors | The seeder never writes a catalogue the validator rejects (Req 9.3). |
| Scope | No snippets | Snippets will be added later. |

Resolved overlaps between requirements: a missing construct in the registry is caught by the resolve step before any write (Req 6.4, 7.8). A removed Concept that is still a parent in the Catalogue cannot occur, because every `parent_id` must resolve to a Concept in the Catalogue (Req 2.6, 8.6).

## Architecture

```mermaid
flowchart TD
    CMD[cmd/seed main] -->|Run ctx, pool, Options| SEED[features/concepts/seeds]
    SEED --> LOAD[load.go: catalogue.Load, Validate, LoadRegistry, read comparison.json]
    LOAD --> PLAN[plan.go: in-memory Plan, resolve codes, no DB]
    PLAN --> APPLY[apply.go: transaction + ordered steps]
    APPLY --> Q[features/concepts/db sqlc queries]
    Q --> PG[(PostgreSQL)]
```

The load and plan steps do no database work, so any unresolved code fails before the transaction starts.

Apply order inside the transaction (parents before children, deletes last):

```mermaid
flowchart TD
    A[1 upsert constructs] --> B[2 upsert concepts, parent_id untouched]
    B --> C[3 set parent_id from code map]
    C --> D[4 upsert tags]
    D --> E[5 reconcile objectives, prerequisites, related, concept_tags]
    E --> F[6 upsert mappings, collect kept IDs]
    F --> G[7 delete stale mappings]
    G --> H[8 null parent_id of removed concepts, delete removed concepts]
    H --> I[9 delete unused tags, delete removed constructs]
```

Deleting a Concept cascades to objectives, prerequisites, related links, `concept_tags` and mappings (existing `ON DELETE CASCADE`). Deleting removed constructs happens after stale mappings are gone, because the mapping FK is `RESTRICT`.

## Components and Interfaces

### Package `features/concepts/seeds`

The seeder imports the top-level `catalogue` package for loading and validation. This is the only import beyond the feature's own packages and the standard library. It does not import `app/`.

```go
// DB is the handle the seeder needs. *pgxpool.Pool satisfies it.
type DB interface {
    Begin(ctx context.Context) (pgx.Tx, error)
}

// Options configures a Run. Zero value uses the defaults.
type Options struct {
    Root    string // catalogue root, default "data/programming"
    LangDir string // default: <Root>/../lang
}

// Result counts changes per table for logging.
type Result struct {
    Tables map[string]TableResult
}
type TableResult struct{ Inserted, Updated, Deleted int }

func Run(ctx context.Context, conn DB, opts Options) (Result, error)
```

Files:

- `load.go`: `loadCatalogue(opts) (*source, error)`. Calls `catalogue.Load`, `catalogue.ValidateEntries`, `catalogue.LoadLanguages`, `catalogue.LoadRegistry`, and parses each `comparison.json` into `catalogue.Comparison`. Any Issue with error severity becomes one wrapped error listing them. An empty root is an error (Req 9.5).
- `plan.go`: `buildPlan(src) (*plan, error)`. Pure function. Sorts everything by key for deterministic order and resolves codes. Returns an error naming the Concept and the missing code for an unknown parent, prerequisite, related Concept, or construct.
- `apply.go`: `apply(ctx, q *db.Queries, p *plan) (Result, error)`. Runs the steps above with the sqlc queries bound to the transaction.
- `seeds.go`: `Run`. Loads, plans, begins the transaction, applies, commits. A deferred `Rollback` covers every failure and context cancellation (Req 9.2, 9.4).

### Plan types (in memory)

```go
type plan struct {
    constructs []constructRow      // code, language, name, description
    concepts   []conceptRow        // code, name, slug, description, level, category, parentCode *string
    tags       []string
    objectives []objectiveRow      // conceptCode, position, text
    prereqs    []pairRow           // conceptCode, otherCode
    related    []pairRow
    conceptTag []pairRow           // conceptCode, tagName
    mappings   []mappingRow        // conceptCode, srcLang, tgtLang, srcCode *string, tgtCode *string, scores...
}
```

Code-to-ID translation happens in `apply` after the upserts return IDs, so the plan stays free of database values.

### sqlc queries (`features/concepts/queries/seed.sql`)

All queries are parameterized and generated into `features/concepts/db` (never hand-edited). Each upsert takes `unnest` arrays and returns `code` and `id`.

| Query | Purpose |
|---|---|
| `UpsertConstructs` | `INSERT ... SELECT FROM unnest(...) ON CONFLICT (code) DO UPDATE SET name, description WHERE IS DISTINCT FROM`, returns code, id, inserted flag. |
| `UpsertConceptsBase` | Upsert by `code` with `name, slug, description, level, category`. Does not touch `parent_id`. Returns code, id. |
| `SetConceptParents` | `UPDATE ... FROM unnest(ids, parent_ids) SET parent_id WHERE parent_id IS DISTINCT FROM`. |
| `UpsertTags` | `ON CONFLICT (name) DO NOTHING`, then select IDs by name. |
| `UpsertObjectives` | `ON CONFLICT (concept_id, position) DO UPDATE SET objective WHERE IS DISTINCT FROM`. |
| `DeleteStaleObjectives` | Delete rows of kept concepts where `(concept_id, position)` is not in the kept set. |
| `InsertPrerequisites`, `InsertRelated`, `InsertConceptTags` | `ON CONFLICT DO NOTHING`. |
| `DeleteStalePrerequisites`, `DeleteStaleRelated`, `DeleteStaleConceptTags` | Delete rows of kept concepts whose pair is not in the kept set. |
| `UpsertMappings` | Upsert on the mapping unique index, update scores/relationship/action `WHERE IS DISTINCT FROM`. Returns IDs of every kept row, changed or not (via a `RETURNING` on an `INSERT ... ON CONFLICT DO UPDATE` followed by a `SELECT` of the keys). |
| `DeleteStaleMappings` | `DELETE ... WHERE id <> ALL(@kept_ids)`. |
| `DetachRemovedConcepts` | `UPDATE SET parent_id = NULL WHERE code <> ALL(@codes)` for removed concepts, so the `RESTRICT` self-reference cannot block the delete. |
| `DeleteRemovedConcepts` | `DELETE WHERE code <> ALL(@codes)`. |
| `DeleteUnusedTags` | `DELETE FROM tags WHERE NOT EXISTS (concept_tags)`. |
| `DeleteRemovedConstructs` | `DELETE WHERE code <> ALL(@codes)`. |

Large arrays (the 80,000-scale mapping set) are sent in batches of 5,000 rows per statement to bound statement size.

### Wiring

`cmd/seed/main.go` adds a second entry to `seeders` after `skills`. The concepts runner reads `CATALOGUE_DIR` with `os.LookupEnv` and passes it as `Options.Root`. `.env.example` gets `CATALOGUE_DIR=data/programming` as a commented non-secret default. Per-seeder start is already logged by `main`; the concepts seeder logs the per-table counts.

### Impact on existing code

The mapping table change affects existing code that uses `source`/`target` text columns: `queries/skill_similarity_mappings.sql`, the regenerated `db/` files, `repositories/concepts_repository.go`, and tests in `schema_test.go`, `queries_test.go`, `concepts_prop_test.go`, `catalogue_load_test.go`. They are updated to the new columns. The list/filter queries filter by language and construct code through a join to `constructs`. The `catalogue_load_test.go` import path is left as is.

## Data Models

### Migration `000008_constructs_and_mapping_fks`

```sql
CREATE TABLE constructs (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code        TEXT        NOT NULL,
    language    TEXT        NOT NULL,
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT constructs_code_key UNIQUE (code),
    CONSTRAINT constructs_language_format CHECK (language ~ '^[a-z0-9+#_-]+$'),
    CONSTRAINT constructs_code_prefix CHECK (split_part(code, '.', 1) = language),
    CONSTRAINT constructs_name_not_blank CHECK (name ~ '\S')
);
CREATE INDEX constructs_language_idx ON constructs (language);
-- plus set_updated_at trigger
```

Changes to `skill_similarity_mappings`:

- Add `source_language TEXT NOT NULL`, `target_language TEXT NOT NULL`, `source_construct_id BIGINT REFERENCES constructs(id) ON DELETE RESTRICT`, `target_construct_id BIGINT REFERENCES constructs(id) ON DELETE RESTRICT`.
- Drop `source`, `target`, their format and `source <> target` checks, the old unique key and the two old indexes.
- Add `CHECK (source_language <> target_language)`.
- Add `CHECK ((target_construct_id IS NULL) = (relationship = 'none'))`, which matches the README rule that `none` holds exactly when `target` is `null`.
- Add a unique index `(skill_id, source_language, target_language, COALESCE(source_construct_id, 0), COALESCE(target_construct_id, 0))`, used as the upsert conflict target (plain `UNIQUE` would treat NULLs as distinct).
- Add indexes on `(source_language, target_language)`, `source_construct_id` and `target_construct_id`.
- Keep the seven score range checks, the overall range check and the enum columns.

Existing rows: the old rows hold construct IDs only as text, and no constructs exist yet to link them to. The up migration therefore deletes existing rows of `skill_similarity_mappings` before adding the `NOT NULL` columns. This table is only ever filled by importing `comparison.json`, so `make seed` restores it. The down migration restores the old columns by copying construct codes back into `source`/`target` text and dropping `constructs`; Empty_Mappings have no text target and are deleted on the way down because the old `target` is `NOT NULL`.

### Natural keys and reconciliation

| Table | Natural key | Reconciliation |
|---|---|---|
| `constructs` | `code` | upsert; delete when not in JSON |
| `programming_concepts` | `code` | upsert; `parent_id` set in pass 2; delete when not in JSON |
| `tags` | `name` | insert if missing; delete when unused |
| `concept_learning_objectives` | `(concept_id, position)` | upsert; delete positions beyond the new count |
| `concept_prerequisites`, `concept_related_concepts`, `concept_tags` | pair of IDs | insert if missing; delete pairs not in JSON |
| `skill_similarity_mappings` | `(skill_id, source_language, target_language, source_construct_id, target_construct_id)` | upsert; delete rows not kept |

The `concept_learning_objectives (concept_id, position)` unique constraint is deferrable, so updating by position does not trip it. Related-concept links are stored in both directions, as the JSON lists them (the validator enforces symmetry).

## Error Handling

- Every error is wrapped with context, for example `fmt.Errorf("upsert concepts: %w", err)`.
- Validation errors from `catalogue` return one error listing up to the first 20 issues with their path (Req 9.3).
- A missing parent, prerequisite, related Concept or construct returns a sentinel-wrapped error: `ErrUnresolved` with the Concept code and the missing code. Callers match with `errors.Is`.
- An unreadable or empty root returns `ErrEmptyCatalogue` before any transaction starts, so nothing is deleted (Req 9.5).
- Any step error, panic-free context cancellation, or commit failure rolls back through the deferred `tx.Rollback` (Req 9.1, 9.2, 9.4). The context error is returned wrapped, so `errors.Is(err, context.Canceled)` holds.
- `cmd/seed` logs the error and exits 1 (Req 10.3).
- Secrets are never logged. Only counts, codes and file paths are.

## Testing Strategy

Tests live beside the code. Fixtures sit in `features/concepts/seeds/testdata/`. Database tests use `features/concepts/internal/testdb` and run with `go test -p 1`.

- **Unit (no DB):** `buildPlan` resolves codes, orders deterministically and returns `ErrUnresolved` for each unknown reference type.
- **Migration tests:** extend `schema_test.go` for `constructs`, the new mapping columns, the FKs, the `constructs_code_prefix` check, the `relationship = 'none'` check, the unique index with NULL construct IDs, and migration down/up.
- **Integration (DB):** seed a small fixture catalogue and assert each table, FK targets, parent links, the Empty_Mapping row, and objective order. Re-run after edits (rename a concept, drop a tag, remove a concept with children, shrink objectives, remove a construct used by a mapping) and assert IDs and results. Cancel the context mid-run and assert nothing changed.
- **Delivered data:** one integration test seeds the real `data/programming` and checks counts against `catalogue.Load` (391 concepts) and that a second run changes nothing.
- **Command:** a test for `cmd/seed` order and exit codes with a fake seeder list.
- **Property-based:** `pgregory.net/rapid`, at least 100 iterations each, in `seeds/*_prop_test.go`, over generated small catalogues (see Correctness Properties).

## Correctness Properties

A property is a statement that holds for every valid input. These are checked with `pgregory.net/rapid`, at least 100 iterations each, against the test database. The generator builds small valid catalogues (up to about 12 concepts, 6 tags, 3 languages with a few constructs each). It includes parent hierarchies, prerequisites, symmetric related links, `null` sources and Empty_Mappings. An edit generator applies a random sequence of changes: rename, add, remove (including parents with children), shrink or grow objectives, drop tags and relations, and remove mappings or constructs.

The reference model is a pure function `expected(catalogue)` that returns the rows the database must hold, expressed with codes and names instead of numeric IDs. A `snapshot(db)` function reads the database into the same shape by joining numeric IDs back to codes.

### Property 1: Database equals catalogue

*For any* valid catalogue reached by any sequence of edits, after the seeder runs on each version in turn, `snapshot(db)` equals `expected(catalogue)` for concepts (with parent codes), prerequisites, related links, objectives (in position order), tags, concept-tag links, constructs and mappings (with languages, construct codes, scores, relationship and learning action). Every foreign key resolves to the row with the matching code.

**Validates: Requirements 2.1, 2.2, 2.3, 2.4, 3.1, 3.2, 3.4, 4.1, 4.3, 4.4, 5.1, 5.3, 5.4, 5.5, 6.1, 6.3, 7.1, 7.2, 7.3, 7.5, 7.7, 8.4, 8.5, 8.7**

### Property 2: Re-running is idempotent

*For any* valid catalogue, running the seeder a second time on the same catalogue leaves a full table snapshot, including numeric IDs and `updated_at` values, identical to the snapshot after the first run.

**Validates: Requirements 8.1, 8.2**

### Property 3: IDs of unchanged natural keys are stable

*For any* valid catalogue and any edit, every row whose natural key exists both before and after the edit keeps its numeric ID, and every row that references it still points to the same row. This holds for concepts, constructs, tags, objectives, relations and mappings.

**Validates: Requirements 4.2, 5.2, 6.2, 7.6, 8.3, 2.2**

### Property 4: Input order does not matter

*For any* valid catalogue, loading its concepts, tags, relations and mappings in any permutation yields the same `snapshot(db)` expressed by codes, including parent links that point to concepts listed later.

**Validates: Requirements 2.5**

### Property 5: Unresolvable or invalid input changes nothing

*For any* seeded database and any catalogue containing an unknown parent, prerequisite, related Concept or construct code, or failing validation, the seeder returns an error that names the Concept and, for unresolved codes, the missing code, and the database snapshot is identical to the snapshot before the run.

**Validates: Requirements 2.6, 3.3, 6.4, 7.8, 9.2, 9.3**

### Test mapping

| Property | Test file | Library |
|---|---|---|
| 1 | `seeds/seed_equivalence_prop_test.go` | rapid |
| 2 | `seeds/seed_idempotent_prop_test.go` | rapid |
| 3 | `seeds/seed_ids_prop_test.go` | rapid |
| 4 | `seeds/seed_order_prop_test.go` | rapid |
| 5 | `seeds/seed_errors_prop_test.go` | rapid |

Requirements not covered by a property use the example, edge-case and integration tests named in the Testing Strategy: 1.1 to 1.6 (schema and migration tests), 7.4 (Empty_Mapping example), 9.4 (cancelled context), 9.5 (empty root), and 10.1 to 10.4 (command tests). Requirements 8.6, 9.1 and 10.5 are covered by design: 8.6 cannot occur beyond 2.6, 9.1 is observed through Property 5, and 10.5 is enforced by using only sqlc queries.
