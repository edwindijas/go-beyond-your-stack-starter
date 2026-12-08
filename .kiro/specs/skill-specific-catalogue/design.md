# Design Document

## Overview

The catalogue files stay the source of truth. The Seeder loads the Programming_Catalogue and every Skill_Catalogue into `programming_concepts`, now with three new columns. The skill gap query filters on `supported` in SQL, and the service orders the result in Go.

No new package or abstraction is added. The changes extend four existing places:

| Area | Existing code | Change |
|---|---|---|
| Files and validation | `catalogue/` (`load.go`, `types.go`, `check_*.go`, `validate.go`) | Two new fields, a discovery function, cross-catalogue checks |
| Command | `cmd/validate-catalogue` | Validate all roots when no path is given |
| Database | `migrations/`, `features/concepts/seeds`, `queries` | Migration 000016, seeder loads all roots |
| Skill gap | `features/skill_gap` | Optional target, `supported` filter, new ordering |

### Key decisions

| # | Decision | Reason |
|---|---|---|
| 1 | One schema for both catalogues: the 12 existing fields plus `supported` and `learning_order`. | The brief asks for consistent structures. The existing parser, validators and seeder then work on both without branches. |
| 2 | `supported` holds slugs from `skills.json`. `"*"` marks a universal concept. | Matches `skills.language_slug`. An explicit `"*"` cannot be confused with a forgotten value. |
| 3 | Skill matching uses the Skill_Chain (own slug and ancestors). | Same rule as the current analysis, so React.js matches `react` and `javascript` concepts. |
| 4 | Folder name equals the skill slug. Discovery walks `skills.json`. | No hard-coded skill list. Adding a skill means adding a slug and a folder. |
| 5 | The database is the runtime source. The service never reads files. | `skill_gap` already works on database rows and mapping data. The seeder validates before writing. |
| 6 | Order is computed, and `learning_order` is the tie-break. | A hand-numbered global order cannot stay correct across two catalogues. Dependencies are already in the data. |
| 7 | `target_skill_id` becomes optional. | The brief describes a user-based path with no target. A target still narrows the concepts and keeps the mapping-based status. |
| 8 | Skill catalogues validate concept files only. Comparison and snippets checks stay on the Programming_Catalogue. | The comparison matrix is defined between tutor languages. It has no meaning for a concept such as `react.components`. |

### Points the spec decides that were not stated in the brief

- With a target, the concept set follows the **target's** chain, not the user's skills. Filtering by the user's skills would hide Go concepts from a Python developer who wants to learn Go.
- A user whose skills have no slug (for example only Docker) gets Universal concepts only. Only a user with no `user_skills` rows gets the entire catalogue.
- Without a target, a Universal concept is `ignore` when the user's highest skill level is at or above the concept level. This is the same "own skill" idea as today, applied to all languages.
- `supported` of backfilled concepts is `["*"]`. Narrowing is content work after review.

Say if any of these should change before implementation.

## Architecture

```mermaid
flowchart LR
    SJ[data/lang/skills.json] --> D[catalogue.Discover]
    D --> P[data/programming]
    D --> S1[data/lang/react]
    D --> S2[data/lang/sql]
    P & S1 & S2 --> V[catalogue.ValidateAll]
    V --> Seed[seeds: loadCatalogue + apply]
    Seed --> DB[(programming_concepts + supported, learning_order, catalogue)]
    DB --> Q[skill_gap queries]
    Q --> Svc[Gap_Analysis_Service: filter, classify, order]
```

### Directory structure

```text
apps/server/data/
├── programming/<level>/<slug>/concept.json       general concepts (unchanged layout)
└── lang/
    ├── skills.json                               adds language_slug for react, sql
    ├── constructs.json, snipets/                 unchanged
    ├── react/<level>/<concept-slug>/concept.json
    └── sql/<level>/<concept-slug>/concept.json
```

### Concept file

```json
{
  "id": "react.components",
  "name": "React Components",
  "slug": "components",
  "description": "Building reusable pieces of user interface as functions that return markup.",
  "level": "basic",
  "category": "react",
  "parent_id": null,
  "prerequisites": ["prog.functions.definition"],
  "learning_objectives": ["Explain what a React component is."],
  "sub_concepts": [],
  "related_concepts": [],
  "tags": ["components"],
  "supported": ["react"],
  "learning_order": 10
}
```

Rules for the new fields are in Requirements 1 to 3. Skill concept `category` is the skill slug for top-level topics, otherwise a kebab-case subject within the skill (a skill's folder already scopes it).

## Components and Interfaces

### `catalogue` package

- `types.go`: `Concept` gains `Supported []string` (`json:"supported"`) and `LearningOrder int` (`json:"learning_order"`).
- `load.go`: `requiredKeys` gains both keys. During the transition (task 1) the keys are optional in the loader, with defaults and warnings. Task 4 moves them into `requiredKeys` and removes the defaults. `remainingTypeIssues` gets cases for the new fields (`[]string`, `int`).
- `Entry` gains `Catalogue string`: `"programming"` or the skill slug. `Load(root)` is unchanged and still loads one root. The caller sets `Catalogue`.
- `discover.go` (new, about 60 lines):

  ```go
  // Root is one catalogue directory to load.
  type Root struct {
      Name string // "programming" or a skill slug
      Dir  string
  }

  // Discover returns the programming root and one root per skill in
  // skills.json that has a slug and a directory under langDir. It reports
  // directories under langDir that match no skill, and duplicate slugs.
  func Discover(programmingDir, langDir string) ([]Root, []Issue)
  ```

  It reads `language_slug` with a new small struct. `LoadLanguages` and its fixed `languageKeys` table stay unchanged, because they serve the comparison matrix.
- `check_supported.go` (new): the `supported` and `learning_order` rules (Requirement 1.1 to 1.4, 1.7), per root.
- `check_cross.go` (new): `ValidateAll(entries []Entry, skills []SkillSlug) []Issue`. It runs on the combined list and checks the ID prefix per catalogue (1.6), duplicate IDs (1.8), reference direction (3.2, 3.3), and the coverage rule (3.6). The coverage rule uses the `parent` chain from `skills.json` to expand slugs to ancestors.
- Existing `ValidateEntries` runs per root. It currently checks references against its own entries. For a Skill_Catalogue, references to `prog.` IDs would be reported as unresolved. The change gives `check_refs.go` an optional set of extra known IDs (`ValidateEntriesWith(entries, extraIDs)`), and `ValidateEntries(entries)` calls it with `nil`. Existing tests keep passing.
- `check_naming.go`: the ID regex becomes a function of the catalogue name: `^prog(...)+$` for `programming`, `^<slug>(...)+$` otherwise.
- `Validate(root, langDir, strict)` keeps its signature and behaviour for the Programming_Catalogue. A new `ValidateAllRoots(dataDir string) AllResult` runs `Discover`, `Validate` for the programming root, `ValidateEntriesWith` and the new checks for each skill root, and `ValidateAll` on the union.

### `cmd/validate-catalogue`

- `validate-catalogue` with no argument: `ValidateAllRoots("data")`. The Programming_Catalogue report is printed first, unchanged. A section `Skill catalogue: <slug>` with its counts follows for each skill.
- `validate-catalogue <path>`: as today. `make validate-catalogue path=data/lang/react` validates that root only, with `prog.` references resolved against `data/programming` automatically when the root's parent is a `lang` directory.
- The `make` target needs no change, because `$(path)` is empty without an argument.

### Migration `000016_concepts_supported_order`

```sql
ALTER TABLE programming_concepts
    ADD COLUMN catalogue      TEXT    NOT NULL DEFAULT 'programming',
    ADD COLUMN supported      TEXT[]  NOT NULL DEFAULT ARRAY['*'],
    ADD COLUMN learning_order INTEGER NOT NULL DEFAULT 0,
    ADD CONSTRAINT programming_concepts_supported_not_empty CHECK (cardinality(supported) > 0),
    ADD CONSTRAINT programming_concepts_learning_order_nonneg CHECK (learning_order >= 0);

ALTER TABLE programming_concepts
    DROP CONSTRAINT programming_concepts_code_format,
    DROP CONSTRAINT programming_concepts_level_slug_key,
    ADD CONSTRAINT programming_concepts_code_format
        CHECK (code ~ '^[a-z0-9+#_-]+(\.[a-z0-9]+(-[a-z0-9]+)*)+$'),
    ADD CONSTRAINT programming_concepts_catalogue_level_slug_key UNIQUE (catalogue, level, slug);
CREATE INDEX programming_concepts_catalogue_idx ON programming_concepts (catalogue);
```

- Unique `(level, slug)` becomes `(catalogue, level, slug)`. The existing rule that the last ID segment equals the slug stays as the `code_ends_with_slug` constraint. `code` stays globally unique.
- The `down` migration deletes rows where `catalogue <> 'programming'`, restores both constraints and drops the columns. It is destructive for skill rows only, and a re-seed restores them.
- Default `0` for `learning_order` is only for existing rows between migration and the next seed. The files require values of 1 or more.

### Seeder (`features/concepts/seeds`)

- `Options` gains `DataDir` (default `data`). `Root` and `LangDir` stay and keep their defaults, so existing tests and calls work. When `Root` is set explicitly to a non-default path, only that root is loaded, which keeps `testdata` fixtures simple.
- `loadCatalogue` calls `catalogue.Discover`, loads each root, sets `Entry.Catalogue`, and validates with `ValidateAllRoots`-equivalent checks. It keeps `issuesError` (first 20 issues) and runs before any database work (Requirement 7.5).
- `comparisons` stay loaded for the Programming_Catalogue only.
- `conceptRow` gains `Catalogue`, `Supported`, `LearningOrder`. The upsert in `queries/programming_concepts.sql` writes them, and `make sqlc` regenerates `db/`. References are resolved across the combined entry list, because the plan already looks up codes in one map.
- Seeding order: the existing apply steps already insert all concepts first and set parents and relations afterwards, so Skill_Catalogue concepts that reference `prog.` IDs need no new step.

### Skill gap

**Queries** (`features/skill_gap/queries/skill_gap.sql`)

`ListConceptCandidates` gets two parameters and returns three more columns.

```sql
-- new parameters
--   @include_all::boolean
--   @applicable_slugs::text[]     -- always contains '*' unless include_all
-- new filter
WHERE (@include_all::boolean OR c.supported && @applicable_slugs::text[])
-- new select columns
c.catalogue, c.supported, c.learning_order
```

The final `ORDER BY` is removed from SQL, because the service orders the result. A new query `ListConceptPrerequisites :many` returns `(concept_id, prerequisite_id)` pairs from `concept_prerequisites`. The service keeps only pairs whose two ends are in the result, and adds `parent_id` pairs. A test keeps asserting that the feature's SQL contains no write statements.

**Repository** (`repositories/types.go`, `skill_gap_repository.go`)

- `CandidateInput` gains `IncludeAll bool` and `ApplicableSlugs []string`.
- `ConceptRow` gains `Catalogue string`, `Supported []string`, `LearningOrder int`.
- `Repository` gains `ListPrerequisitePairs(ctx) ([]Pair, error)`. The fake repository in `internal/fakerepo` gets the same method.
- `ListUserSkillCount(ctx, userID) (int, error)` is new. It reads `user_skills` directly, because `ListSourceSkills` drops skills without a slug. One query: `SELECT count(*) FROM user_skills WHERE user_id = $1`.

**Service** (`services/analysis.go`, new `services/order.go`)

`Analyze(ctx, targetSkillID *int64)`:

1. Get user id from context, else `ErrUnauthorized`.
2. If a target is given: `GetSkill`, then `ErrTargetNoLanguage` if it has no slug (unchanged). Its chain comes from a new variant of the ancestor walk (`ListSkillChain(skillID)`), which reuses the recursive-CTE form of `ListSourceSkills`.
3. `ListSourceSkills(userID)` and `resolveSources` as today.
4. Choose the filter:

   | Case | `IncludeAll` | `ApplicableSlugs` |
   |---|---|---|
   | target given | false | `*` + target chain |
   | no target, user skill count 0 | true | none |
   | no target, count above 0 | false | `*` + slugs of all resolved sources (may be only `*`) |

5. `ListConceptCandidates` as today (the mapping lateral join runs only when a target exists; without a target the target language is empty and no candidate matches).
6. Classify each concept (Requirement 5):
   - Existing own-target and mapping rules for target mode, for Universal concepts.
   - For non-Universal concepts: `ignore` when `max level of resolved sources whose slug is in c.supported` ≥ concept level. Otherwise the mapping result, or `new`.
   - Without a target, Universal: `ignore` when the highest resolved level ≥ concept level, else `new`.
7. `orderConcepts(rows, pairs)` (below).
8. Summarise as today.

**Ordering** (`services/order.go`, a pure function)

```go
// orderConcepts returns rows in learning order: a topological sort over the
// edges whose ends are both in rows, taking the smallest ready key first.
func orderConcepts(rows []ConceptRow, edges []Pair) []ConceptRow
```

Kahn's algorithm with a binary heap (`container/heap`) keyed by `(levelRank, catalogueRank, learningOrder, code)`. Nodes left over after the queue empties (a cycle) are appended in key order and logged with `slog.Warn`. Complexity is O(n log n + e), with n about 400 to 600.

Why this satisfies the brief:

- Basic before intermediate: the key starts with level rank, and the validator guarantees a prerequisite's level is not higher.
- Skill concepts after their general prerequisites: they are edges, so the topological sort enforces it. Without an edge, general concepts of the same level come first (catalogue rank).
- Parent before children: `parent_id` edges.
- Different `learning_order` values in different catalogues never need coordination.

**Controller and routes**: `target_skill_id` is parsed only when present. An empty value counts as absent. Malformed values return 422 as today.

**Response** adds, per concept, `catalogue`, `supported`, `learning_order`. `target` is `null` without a target. Existing fields are unchanged.

### Client (`apps/client/src/features/skill-gap`)

- The Zod response schema accepts the three new fields and a nullable `target`.
- The target selector gets an empty option "All applicable concepts". The hook omits `target_skill_id` for it.
- The page renders concepts in the returned order. No cross-feature imports are added. New tests go in `__tests__/` folders.

## Data Models

- `Concept` in Go and `programming_concepts` in SQL, as above.
- `catalogue` is `programming` or a skill slug. It is derived by the seeder from the root and is not a field in the JSON.

## Error Handling

| Situation | Where | Result |
|---|---|---|
| `skills.json` unreadable | Validator, Seeder | Error issue, seed fails |
| Skill has a slug but no folder | Discover | Skipped, no issue |
| Folder matches no skill | Validator | Error: unknown skill catalogue directory |
| Empty skill folder, invalid JSON, unknown field, missing `supported` | Validator | Error with file path |
| Duplicate ID across catalogues | Validator | Error naming both files |
| Skill concept references another skill's concept, or general references skill | Validator | Error |
| Any error issue at seed time | Seeder | Nothing written, one error listing 20 issues |
| Malformed `target_skill_id` | Controller | 422, unchanged |
| Unknown target skill | Service | 404, unchanged |
| Target without slug | Service | 422, unchanged |
| Dependency cycle at runtime | `orderConcepts` | All concepts returned, warning logged |

## Compatibility and Migration Strategy

Three steps, each its own commit, so that the repository passes `make validate-catalogue` and `make test` after each:

1. **Tolerant loader.** The fields exist in `Concept`. A missing `supported` becomes `["*"]` with a warning, and a missing `learning_order` gives a warning. Nothing in the data changes.
2. **Backfill.** A one-off command `cmd/backfill-catalogue` (removed after use, or kept under `tools/` if useful) writes `supported: ["*"]` and `learning_order` into the 391 `concept.json` files. It keeps field order and the two-space JSON format, and does not touch `comparison.json`, `snippets.json` or `task.json`. `learning_order` follows Requirement 6.5. The README summary stays at 391 concepts.
3. **Strict loader.** Both fields become required. Skill catalogues and the migration are added.

IDs never change. The old query ordering `(level, category, name, id)` is replaced by the new order. The backfill uses the same sequence as its base, so output differs only where a prerequisite forces it. The existing ordering test is updated to the new rule, and this is the only intended change to existing test expectations.

Concepts with a narrower `supported` come from a later content review. The review list is generated from `snippets.json`: a tutor language missing from a concept's snippets is a hint that the concept may not apply to it.

## Testing Strategy

Go tests keep their current locations (`*_test.go` beside the code, fixtures in `testdata/`).

| Area | Tests |
|---|---|
| Loading | Programming_Catalogue loads with new fields; transitional defaults and warnings; strict mode errors; type errors for the new fields |
| Discovery | Fixture `testdata/lang/` with `skills.json`, two skills, one skill without folder, one orphan folder, one empty folder, a duplicate slug |
| Validation | `supported`: empty, duplicate, `"*"` plus slug, unknown slug, missing own slug in a skill concept. `learning_order`: zero, duplicate in a level, same value in different levels or catalogues. IDs: wrong prefix, duplicate across catalogues. References: skill to `prog.` allowed, reverse rejected, skill to skill rejected. Coverage rule with an ancestor slug |
| Seeder | Seeds both catalogues; second run changes nothing; any invalid catalogue writes nothing; no skill catalogues succeeds |
| Repository | Filter by `supported` against a real test database (`internal/testdb`); `include_all`; only-`*`; prerequisite pairs |
| Service | Target with chain (TypeScript includes `javascript` concepts); user with several skills; no skills returns everything; skills without slug returns Universal only; known concepts returned with `ignore`; no duplicates; order cases below |
| Ordering | Unit cases: level first, prerequisite beats lower `learning_order`, general before skill at the same level, parent before child, cycle fallback, deterministic under shuffled input |
| HTTP | Missing target returns 200; malformed target 422; unknown target 404; new fields present; old fields unchanged |
| Regression | Existing `skill_gap` suites pass, apart from the ordering test and the missing-target case, which change as stated above. The README and required-concept tests still pass |
| Client | Schema parses old and new responses; selector omits the parameter for "All applicable concepts"; page keeps server order |

### Correctness properties (property tests)

1. **Filter soundness**: every returned concept is Universal or shares a slug with the applicable set (unless `include_all`).
2. **Filter completeness**: every concept in the data that is applicable is returned.
3. **No duplicates**: IDs in the result are unique.
4. **Dependency order**: for every edge inside the result, the prerequisite appears before the dependent (cycle-free input).
5. **Level order without edges**: in an edge-free input, the sequence is non-decreasing by `(level, catalogue rank, learning_order)`.
6. **Order independence**: shuffling the input leaves the output unchanged.
7. **Count consistency**: summary counts equal the statuses of the returned concepts.
8. **Validator**: random valid catalogues produce no errors, and each injected single fault produces at least one error that names the faulty file.

## Decisions to log in `.worklog/README.md`

Entries are added in the same commit as the first code that carries them, with a `Decision: Dn` trailer. Next free ID is D26.

- D26: Skill catalogues use the same schema, and `supported` holds slugs with `"*"` for universal.
- D27: The database stays the runtime source, and the seeder loads all roots.
- D28: Learning order is computed (level, dependencies, catalogue, `learning_order`).
- D29: `target_skill_id` is optional, and the concept set follows the target's chain.
