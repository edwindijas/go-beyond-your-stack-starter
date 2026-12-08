# Design Document

## Overview

The Skill Gap Analysis feature answers one question for a signed-in user: for a chosen Target_Skill, which of the programming concepts do I already know (`ignore`), need to adapt (`adapt_and_fill_gaps`), or need to learn from scratch (`new`)?

The result is computed on every request from data that already exists. Nothing is stored and nothing is written. The backend is a new Go feature, `features/skill_gap`, with one read-only endpoint. The client is a new feature, `features/skill-gap`, with one page.

### Key decisions

| # | Decision | Reason |
|---|---|---|
| 1 | New server feature `features/skill_gap` with its own sqlc entry, instead of extending `features/learning_paths`. | Requirement 15 keeps the analysis apart from path execution. A feature may not import another feature, so a separate feature cannot grow ties to `user_path` code. |
| 2 | Add a nullable `skills.language_slug` column. | The Mapping_Table names languages as text (`javascript`). Nothing links a skill row to that text today. |
| 3 | The best mapping row per concept is chosen in one SQL query (`LEFT JOIN LATERAL ... ORDER BY ... LIMIT 1`). | Requirement 15.4. The database returns about 340 rows instead of up to 87,000 mapping rows. |
| 4 | Skill inheritance and per-language level resolution happen in Go, after one recursive-CTE query. | The rules (highest level, then lowest id) are easier to unit test and to property test in Go. |
| 5 | The user's own Target_Skill is not a mapping row. The service gives it precedence over mapping rows for concepts under its level cap. | No mapping row exists between a language and itself (`source_language <> target_language` is a table constraint). |
| 6 | Explanations are Go templates. | Requirement 9.1. No LLM, so there is no failure mode to handle. |
| 7 | The client query uses `staleTime: 0` and `refetchOnMount: 'always'` instead of being invalidated from other features. | A client feature may not import another feature. The profile feature changes skills on a different page, so the analysis page is unmounted at that time and always refetches when it opens. |
| 8 | The new client feature `skill-gap` has its own small call to `GET /api/v1/learning-paths/skills` for the selector. | The same import rule prevents reusing the `learning-paths` hook. |

### Assumptions to confirm during review

- **Rows without a target construct** (`relationship = none`) are never candidates. A concept with no candidate is listed once as `new`.
- **Source constructs** are optional in the join (a LEFT JOIN), because the table allows a null source construct.
- **Slugs for the seed.** Only skills that have a language in the mapping data get a slug. The mapping data covers `bash`, `cpp`, `csharp`, `css`, `dart`, `go`, `java`, `javascript`, `kotlin`, `php`, `python` and `typescript`. The tasks include checking `data/lang/skills.json` for which of these have a skill row.

## Architecture

```mermaid
flowchart LR
    subgraph Client["apps/client: features/skill-gap"]
        Page[SkillGapPage] --> Hook[useGapAnalysis]
        Page --> TargetHook[useTargetSkills]
        Hook --> Api[skillGapApi + Zod]
        TargetHook --> Api
    end
    Api -->|GET /api/v1/learning-paths/gap-analysis?target_skill_id=N| Routes
    subgraph Server["apps/server: features/skill_gap"]
        Routes[routes] --> Ctl[controllers]
        Ctl --> Svc[services]
        Svc --> Repo[repositories]
        Repo --> Sqlc[db: sqlc]
    end
    Sqlc --> PG[(Postgres)]
```

### Request flow

```mermaid
sequenceDiagram
    participant C as Controller
    participant S as Service
    participant R as Repository
    C->>S: Analyze(ctx, targetSkillID)
    S->>S: user id from context (else ErrUnauthorized)
    S->>R: GetSkill(targetSkillID)
    R-->>S: skill, or ErrSkillNotFound
    S->>S: no language_slug: ErrTargetNoLanguage
    S->>R: ListSourceSkills(userID)
    R-->>S: user skills plus ancestors that have a slug
    S->>S: resolveSources: one entry per language
    S->>R: ListConceptCandidates(target language, other sources)
    R-->>S: one row per concept with its best candidate or none
    S->>S: apply own-skill precedence, classify, explain, summarise
    S-->>C: Analysis
```

### Algorithm

1. **Sources.** The query returns every skill the user has, plus every ancestor of those skills (following `skills.parent_id`), each carrying the user's level. Only skills with a `language_slug` are kept.
2. **One entry per language.** For each slug, `resolveSources` keeps the highest level. A tie keeps the lower skill id. That skill is the Source_Skill.
3. **Split.** The entry whose slug equals the Target_Language, if any, is the *own* entry. All others are mapping sources.
4. **Candidates.** For each concept, the database picks among mapping rows where the source language is a mapping source, `src.level >= concept.level` (the Level_Cap), `target_language` is the Target_Language and `target_construct_id` is not null. Order: `overall_similarity DESC`, then source level `DESC`, then source skill id `ASC`. The first row is kept.
5. **Own skill first.** If the own entry exists and its level is at or above the concept's level, the concept is `ignore` and its source is the own skill. The mapping row is not used.
6. **Classification.** Otherwise the status comes from the row's `learning_action`:

   | `learning_action` | Status |
   |---|---|
   | `ignore` | `ignore` |
   | `adapt`, `adapt_and_fill_gaps` | `adapt_and_fill_gaps` |
   | `review`, `new` | `new` |
   | no row | `new` |

7. **Explanation.** A template selected by the case (see below).
8. **Summary.** Counts per status, overall and per concept level.

Concepts are classified one by one. `parent_id` is returned unchanged and never used in the classification.

## Components and Interfaces

### Database

**Migration `000015_skills_language_slug`**

```sql
ALTER TABLE skills
    ADD COLUMN language_slug TEXT,
    ADD CONSTRAINT skills_language_slug_format CHECK (language_slug IS NULL OR language_slug ~ '^[a-z0-9+#_-]+$');

CREATE UNIQUE INDEX skills_language_slug_uidx ON skills (language_slug) WHERE language_slug IS NOT NULL;
```

The down migration drops the index and the column. No other table changes.

**Indexes.** The lateral lookup filters on `skill_id`, `source_language` and `target_language`. The existing unique index `skill_similarity_mappings_key_uidx` starts with `(skill_id, source_language, target_language, ...)`, so it already serves this lookup. No new index is needed. `user_skills_user_skill_uniq` serves the user lookup, and the primary key and `parent_id` lookups serve the ancestor walk.

**Seed changes** (`features/skills`): the seed file entry gets an optional `language_slug`. The insert and the attribute refresh both write it, so a re-run updates existing rows. `data/lang/skills.json` gets slugs for the skills that have a mapping language.

### sqlc (`features/skill_gap/queries/skill_gap.sql`)

A new entry in `sqlc.yaml` outputs to `features/skill_gap/db`, with the same overrides as the `concepts` entry (numeric to `float64`, nullable numeric to `*float64`).

```sql
-- name: GetTargetSkill :one
SELECT id, name, language_slug FROM skills WHERE id = $1;

-- name: ListSourceSkills :many
-- The user's skills and all their ancestors, each with the user's level.
WITH RECURSIVE chain AS (
    SELECT s.id, s.parent_id, us.skill_level
    FROM user_skills us JOIN skills s ON s.id = us.skill_id
    WHERE us.user_id = $1
    UNION
    SELECT p.id, p.parent_id, c.skill_level
    FROM chain c JOIN skills p ON p.id = c.parent_id
)
SELECT DISTINCT s.id AS skill_id, s.name AS skill_name,
       s.language_slug, chain.skill_level
FROM chain JOIN skills s ON s.id = chain.id
WHERE s.language_slug IS NOT NULL;

-- name: ListConceptCandidates :many
-- One row per concept. The best candidate columns are null when none exists.
WITH src AS (
    SELECT t.language, t.level::concept_level AS level, t.skill_id
    FROM unnest(@source_languages::text[], @source_levels::text[], @source_skill_ids::bigint[])
         AS t(language, level, skill_id)
)
SELECT c.id, c.name, c.description, c.level, c.category, c.parent_id,
       best.source_skill_id, best.source_level, best.overall_similarity,
       best.learning_action, best.source_construct_code, best.target_construct_code
FROM programming_concepts c
LEFT JOIN LATERAL (
    SELECT src.skill_id AS source_skill_id, src.level AS source_level,
           m.overall_similarity, m.learning_action,
           sc.code AS source_construct_code, tc.code AS target_construct_code
    FROM skill_similarity_mappings m
    JOIN src ON src.language = m.source_language AND src.level >= c.level
    JOIN constructs tc ON tc.id = m.target_construct_id
    LEFT JOIN constructs sc ON sc.id = m.source_construct_id
    WHERE m.skill_id = c.id
      AND m.target_language = @target_language
    ORDER BY m.overall_similarity DESC, src.level DESC, src.skill_id ASC
    LIMIT 1
) best ON TRUE
ORDER BY c.level, c.category, c.name, c.id;
```

`concept_level` is an ordered enum, so `src.level >= c.level` implements the Level_Cap directly. The inner join to `constructs tc` removes rows with a null target construct.

Because the query reports the best row only, the service also needs the source skill's name. It already has the names from `ListSourceSkills`, and finds the source by id.

### Go: `features/skill_gap`

```
features/skill_gap/
  skill_gap.go         RegisterRoutes(conn, verifier), RegisterRepository(repo, verifier)
  routes/              GET-only pattern, 405 with Allow header, Authenticate middleware
  controllers/         parse and validate target_skill_id, map errors, write Envelope
  services/            Analyze, resolveSources, classify, explain, summarise
  repositories/        wraps db.Queries, returns plain structs
  db/, queries/        sqlc output and SQL
  internal/fakerepo/   in-memory Repository with a Go reference implementation of the selection
```

`RegisterRoutes(pool, authFeature.Verifier)` is added to the list in `app/app.go`, next to the other features.

**Repository**

```go
type Repository interface {
    GetSkill(ctx context.Context, id int64) (SkillRef, error)              // ErrSkillNotFound
    ListSourceSkills(ctx context.Context, userID string) ([]SourceSkill, error)
    ListConceptCandidates(ctx context.Context, in CandidateInput) ([]ConceptRow, error)
}
```

```go
type SkillRef struct{ ID int64; Name string; LanguageSlug *string }
type SourceSkill struct{ SkillID int64; SkillName, LanguageSlug string; Level Level }
type CandidateInput struct {
    TargetLanguage string
    Sources        []SourceLanguage // one per language, own language excluded
}
type ConceptRow struct {
    ID int64; Name, Description string; Level Level; Category string; ParentID *int64
    Candidate *Candidate // nil when no row qualified
}
type Candidate struct {
    SourceSkillID int64; SourceLevel Level; Similarity float64
    Action LearningAction; SourceConstruct *string; TargetConstruct string
}
```

**Service**

```go
type Service struct{ repo repositories.Repository }
func (s *Service) Analyze(ctx context.Context, targetSkillID int64) (Analysis, error)
```

Pure helpers, each unit tested and property tested:

- `resolveSources([]SourceSkill) []SourceLanguage`: one entry per slug, highest level, then lowest skill id, sorted by slug.
- `statusFor(LearningAction) Status`: the fold table above.
- `classify(row ConceptRow, own *SourceLanguage, sources map[int64]SourceLanguage) ConceptResult`: own-skill precedence, then candidate, then none. `sources` maps a skill id to its resolved entry, so the explanation can name the Source_Skill.
- `explain(...)`: the templates.
- `summarise([]ConceptResult) (Summary, Levels)`.

**Errors**

| Sentinel | HTTP |
|---|---|
| `ErrUnauthorized` | 401 |
| `ErrInvalidTarget` (controller, before the service) | 422 |
| `ErrSkillNotFound` | 404 |
| `ErrTargetNoLanguage` | 422 |
| anything else | 500, message hidden, error logged |

The controller rejects a missing, non-numeric, zero or negative `target_skill_id` with 422 before the service is called. The `mapError` pattern follows `features/learning_paths/controllers`.

### API contract

`GET /api/v1/learning-paths/gap-analysis?target_skill_id=7`

```json
{
  "success": true,
  "message": "Skill gap analysis retrieved",
  "data": {
    "target_skill": { "id": 7, "name": "Python", "language": "python" },
    "summary": { "total": 340, "new": 120, "adapt_and_fill_gaps": 90, "ignore": 130 },
    "levels": {
      "basic":        { "total": 110, "new": 20, "adapt_and_fill_gaps": 30, "ignore": 60 },
      "intermediate": { "total": 120, "new": 50, "adapt_and_fill_gaps": 40, "ignore": 30 },
      "advanced":     { "total": 110, "new": 50, "adapt_and_fill_gaps": 20, "ignore": 40 }
    },
    "concepts": [
      {
        "id": 12,
        "name": "Variables",
        "description": "Named storage for values.",
        "level": "basic",
        "category": "variables-and-constants",
        "parent_id": null,
        "learning_status": "adapt_and_fill_gaps",
        "explanation": "You know JavaScript at advanced level, which is 75% similar to Python for this concept. You still need to learn how Python does it.",
        "source": {
          "skill": { "id": 3, "name": "JavaScript", "level": "advanced" },
          "similarity": 0.75,
          "source_construct": "javascript.variables",
          "target_construct": "python.variables"
        }
      }
    ]
  }
}
```

`source` is `null` when there is no Source_Skill. For a concept covered by the user's own Target_Skill, `source.skill` is set and `similarity`, `source_construct` and `target_construct` are null. The numbers above are illustrative.

### Explanation templates

| Case | Template (summary) |
|---|---|
| Candidate, `ignore` | "You know {source} at {level} level. It is {pct}% similar to {target} for this concept, so you can skip it." |
| Candidate, `adapt` or `adapt_and_fill_gaps` | "You know {source} at {level} level, which is {pct}% similar to {target} for this concept. You still need to learn how {target} does it." |
| Candidate, `review` | "{source} looks similar ({pct}%), but the concept differs enough in {target} that you should learn it again." |
| Candidate, `new` | "{source} is only {pct}% similar to {target} for this concept, so treat it as new." |
| Own target skill | "You already know {target} at {level} level, which covers this concept." |
| No candidate, level cap excluded all sources | "Your skills do not cover {concept level} concepts yet, so this is new." |
| No candidate, otherwise | "No applicable knowledge was found, so this is new." |

To tell the two "no candidate" cases apart, the service checks whether any mapping source has a level at or above the concept's level. If none has, the cap excluded them; otherwise there is simply no mapping row.

### Client: `features/skill-gap`

```
features/skill-gap/
  skill-gap.routes.tsx    exports RouteObject[] ('skill-gap')
  index.ts                exports skillGapRoutes
  api/skillGapApi.ts      getGapAnalysis(targetSkillId), listTargetSkills()
  schemas/skillGapSchemas.ts   Zod schemas for both responses
  hooks/skillGapKeys.ts, useGapAnalysis.ts, useTargetSkills.ts
  utils/groupByLevel.ts   concepts grouped by level, non-ignore first (stable)
  components/
    TargetSkillSelect, SummaryCards, LevelSection, ConceptItem, StatusBadge,
    GapStates (loading, error with retry, empty, no selection)
    each with a .styles.ts file; tests in __tests__/
  pages/SkillGapPage.tsx (+ .styles.ts)
```

- The page reads `?target=` from the URL (`useSearchParams`), passes it to `useGapAnalysis`, and disables the query when it is absent.
- `useGapAnalysis` uses `useQuery` with `enabled: targetId !== undefined`, `staleTime: 0`, `refetchOnMount: 'always'`, `retry: false`.
- The Zod schema validates the whole response. A mismatch throws `ApiError('Unexpected response from the server')`, as the `learning-paths` API does.
- `LevelSection` renders a `<button aria-expanded aria-controls>` header and a region. The items render only when the section is expanded. All three sections start collapsed except the first one that has a `new` or `adapt_and_fill_gaps` concept (decision for the UI, easy to change).
- `StatusBadge` labels: **New**, **Adapt and fill gaps**, **Applicable knowledge**, each with a distinct glyph and theme colour, so colour is never the only signal.
- `ConceptItem` shows name, description, badge, explanation, the source skill with the similarity percentage, and the parent's name when present. The parent name comes from a lookup map built once per response.
- Items within a section: concepts that are not `ignore` first, then `ignore`, with the server order kept inside each group.
- Roughly 340 concepts are rendered at most, and only for expanded sections, so no list virtualisation is used.
- A navigation entry "Skill Gap" is added to `layout/sidebar/navigation.ts`, and `skillGapRoutes` to `app/router.tsx` under the authenticated shell.
- New theme tokens for the three statuses are added in `src/theme` if the existing ones do not fit.

## Data Models

**Existing tables used (read only)**: `skills`, `user_skills`, `programming_concepts`, `skill_similarity_mappings`, `constructs`.

**Changed table**: `skills` gains `language_slug TEXT NULL`, unique when not null.

**Not touched**: `user_path`, `user_path_tasks`. No new tables.

Level ordering is the same in the database (`concept_level` enum order) and in Go (`Level.Rank()`: basic 1, intermediate 2, advanced 3). `user_skills.skill_level` is a `VARCHAR` limited by a CHECK to the same three values, so `ListConceptCandidates` casts the text to `concept_level`.

## Error Handling

- Controller validation errors return 422 with a message and no database access.
- Unknown target returns 404. A target without a slug returns 422.
- Repository errors are wrapped with `fmt.Errorf("...: %w", err)` and mapped to a 500 envelope that hides internal details.
- A user with no usable skills is not an error: the result has every concept as `new`.
- A concept level that the database returns outside the three values is a programming error. `Level.Rank()` returns 0 and the concept is treated as uncovered, so the result stays valid.
- Client: loading, error with retry and empty states (Requirement 14). A 401 follows the existing auth handling in `apiRequest`.

## Testing Strategy

Server property tests use `pgregory.net/rapid` in `*_prop_test.go` files, with at least 100 iterations each. Client property tests use `fast-check`, in `*.prop.test.ts(x)` files inside `__tests__/`. Fixtures live in `testdata/`.

| Layer | Approach |
|---|---|
| Pure service functions (`resolveSources`, `statusFor`, `classify`, `explain`, `summarise`) | Property tests with generated inputs, plus table-driven examples for each explanation template. |
| SQL selection and ancestor walk | Property tests against Postgres through `internal/testdb`. Each iteration generates skills, user skills, concepts and mapping rows inside a transaction that is rolled back, then compares the query result with a Go reference implementation in `internal/fakerepo`. |
| Controller and routes | `net/http/httptest` examples for 401, 405, 404 and 422, plus a rapid property for invalid ids. |
| Migration, constraints, seed | Examples in the style of `migrations_test.go` and the skills seed tests. |
| Client components | Vitest and Testing Library examples for rendering, expand and collapse, and loading, error, empty and unselected states. |
| Client utilities | `fast-check` property tests for grouping and ordering. |
| Smoke | A test that fails if the feature's SQL files contain `INSERT`, `UPDATE`, `DELETE`, `user_path` or `user_path_tasks`. |

Not property tested: schema constraints, routing and rendering. These have fixed inputs or visual output, so examples are clearer.

## Correctness Properties

*A property is a statement that should hold for every valid input. Each is implemented by one property-based test.*

### Property 1: Invalid target ids are rejected

*For any* string that is not a positive decimal integer, a request with that `target_skill_id` returns 422 and the repository is not called.

**Validates: Requirements 2.4**

### Property 2: Source resolution

*For any* skill tree, set of user skills with levels, and slug assignment: the resolved sources contain exactly one entry per slug that appears on a user skill or one of its ancestors. Each entry's level is the highest level among the user skills that reach that slug (directly or through descendants). Each entry's Source_Skill has that highest level and the lowest id among skills that have it. Skills without a slug never appear.

**Validates: Requirements 3.1, 3.2, 3.3, 3.4**

### Property 3: Candidate selection matches the reference

*For any* set of concepts, mapping rows (including rows with a null target construct) and resolved sources, the query returns for each concept the row chosen by the reference rule: restricted to sources whose level is at or above the concept level, to the Target_Language, and to non-null target constructs; ordered by `overall_similarity` descending, then source level descending, then source skill id ascending. A concept has no candidate exactly when no row qualifies. The result has one row per concept.

**Validates: Requirements 4.1, 4.2, 4.3, 4.4, 5.1, 5.2, 5.3, 5.5, 15.4**

### Property 4: Classification fold

*For any* concept result, the status is `ignore` for action `ignore`, `adapt_and_fill_gaps` for `adapt` and `adapt_and_fill_gaps`, `new` for `review` and `new`, and `new` when there is no candidate. Each concept has exactly one status.

**Validates: Requirements 6.1, 6.2, 6.3, 6.4, 6.5**

### Property 5: Own target skill takes precedence

*For any* concept rows and own-skill level, every concept at or below that level is `ignore` with the own skill as its source, and every concept above it receives the same result as when the user has no own skill.

**Validates: Requirements 7.1, 7.2**

### Property 6: Completeness and hierarchy preservation

*For any* concept set and mapping rows, the output contains each input concept exactly once, with `parent_id` unchanged, including concepts whose only mapping rows have no target construct.

**Validates: Requirements 8.1, 8.2, 8.4**

### Property 7: Hierarchy independence

*For any* concept set, replacing every `parent_id` with other valid values does not change any concept's status.

**Validates: Requirements 8.3**

### Property 8: Count consistency

*For any* analysis, the number of listed concepts equals the summary total. The summary counts equal the tally of statuses. Each level's counts equal the tally within that level. The level totals add up to the summary total, and each level's status counts add up to its total.

**Validates: Requirements 10.2, 10.3, 10.8, 10.9**

### Property 9: Order independence

*For any* set of user skills, presenting them to the service in a different order produces an identical analysis.

**Validates: Requirements 5.4**

### Property 10: Result ordering

*For any* concept set, the returned concepts are sorted by level (basic, intermediate, advanced), then category, then name.

**Validates: Requirements 10.10**

### Property 11: Explanation content

*For any* concept with a selected candidate, the explanation contains the Source_Skill name, its level, the Target_Skill name and the similarity as a rounded percentage.

**Validates: Requirements 9.2**

### Property 12: Displayed counts match the response

*For any* valid analysis response, the page shows the summary and per-level counts exactly as received.

**Validates: Requirements 11.3**

### Property 13: Concept ordering within a section

*For any* list of concepts in a section, the displayed order has every non-`ignore` concept before every `ignore` concept, keeps the original relative order inside each group, and contains the same concepts.

**Validates: Requirements 13.6**

### Requirement coverage by example tests

These criteria are not property tested. Each has an example test.

| Requirement | Test |
|---|---|
| 1.1 to 1.5 | Migration, constraint and seed examples |
| 2.1, 2.2, 2.3, 2.5, 2.6, 2.7, 2.8 | `httptest` examples with a fake repository |
| 3.5, 3.6 | Database examples (flip `locked`; add another user's skills) |
| 3.7 | Empty source list gives all `new` |
| 9.1 | Review check that `services` has no LLM dependency |
| 9.3 to 9.6 | One example per template |
| 10.1, 10.4 to 10.7 | Response shape example, Zod schema tests |
| 11.1, 11.2, 11.4, 11.5 | Component and page tests |
| 12.1 to 12.6 | `LevelSection` and page tests |
| 13.1 to 13.5 | `ConceptItem` and `StatusBadge` tests |
| 14.1 to 14.7 | Page, hook and router tests |
| 15.1, 15.2 | SQL text smoke test |
| 15.3 | Architectural (no table is added) |
