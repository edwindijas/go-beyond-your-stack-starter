# Implementation Plan: Skill Gap Analysis

## Overview

The plan builds the database change first, then the server feature `features/skill_gap` (data layer, service, HTTP), and the client feature `features/skill-gap` (data layer, components, page). The client data layer has no dependency on the server code, so the two tracks run side by side. Server commands run from `apps/server/`, client commands from `apps/client/`. Property tests are optional (`*`). Example tests ship with the code they cover, and client tests live in `__tests__/` folders.

## Tasks

- [x] 1. Database: language slug on skills
  - [x] 1.1 Add migration `000015_skills_language_slug`
    - Create the `.up.sql` and `.down.sql` with `make migrate-create name=skills_language_slug`.
    - Up: add nullable `language_slug`, the format CHECK `^[a-z0-9+#_-]+$`, and the partial unique index `skills_language_slug_uidx`.
    - Down: drop the index, the constraint and the column.
    - Extend `migrations/migrations_test.go` with examples for a valid slug, an invalid slug, a duplicate slug, two NULL slugs, and the up/down round trip.
    - _Requirements: 1.1, 1.2, 1.3, 1.5_
  - [x] 1.2 Seed `language_slug` from `data/lang/skills.json`
    - Add an optional `language_slug` to the seed entry in `features/skills/seeds/skills_seed.go`.
    - Write it on insert, and refresh it on an existing skill (extend `SeedSkillIfNotExists` and `UpdateSkillAttributesByName` in `features/skills/queries/skills.sql`, then the repository and `SeedSkill`).
    - Check which skills in `data/lang/skills.json` match a language in the mapping data (`bash`, `cpp`, `csharp`, `css`, `dart`, `go`, `java`, `javascript`, `kotlin`, `php`, `python`, `typescript`) and set their slugs. Report any mapping language that has no skill row.
    - Run `make sqlc` and update `skills_seed_test.go` with an example that seeds a slug and re-seeds a changed one.
    - _Requirements: 1.4_

- [x] 2. Server data layer for `features/skill_gap`
  - [x] 2.1 Add the sqlc entry and queries
    - Add a `features/skill_gap` entry to `sqlc.yaml` with the same overrides as the `concepts` entry.
    - Write `features/skill_gap/queries/skill_gap.sql` with `GetTargetSkill`, `ListSourceSkills` and `ListConceptCandidates` as in the design.
    - Run `make sqlc`. Do not edit generated files.
    - _Requirements: 3.1, 3.2, 3.3, 4.4, 5.1, 15.4_
  - [x] 2.2 Add domain types, the repository and the fake repository
    - Define `Level`, `Status`, `LearningAction`, `SkillRef`, `SourceSkill`, `SourceLanguage`, `CandidateInput`, `ConceptRow` and `Candidate` in `repositories/`.
    - Implement `Repository` over `db.Queries`, wrapping errors with `%w` and returning `ErrSkillNotFound` for a missing skill.
    - Cast `user_skills.skill_level` to `concept_level` through the text arrays passed to `ListConceptCandidates`.
    - Add `internal/fakerepo` with an in-memory `Repository` and a Go reference implementation of the candidate selection.
    - Add DB examples with `internal/testdb`: a user's `locked` flag changes nothing, another user's skills are never returned, and the candidate query returns one row per concept.
    - _Requirements: 3.5, 3.6, 8.1, 15.4_
  - [x] 2.3 Write property test for candidate selection
    - **Property 3: Candidate selection matches the reference**
    - Generate concepts, mapping rows (including rows with a null target construct) and sources, run each case in a rolled-back transaction, and compare `ListConceptCandidates` with the reference. Use at least 100 iterations.
    - **Validates: Requirements 4.1, 4.2, 4.3, 4.4, 5.1, 5.2, 5.3, 5.5, 15.4**

- [x] 3. Server service
  - [x] 3.1 Implement source resolution and the status fold
    - Add `Level.Rank()`, `resolveSources` (one entry per slug, highest level, then lowest skill id, sorted by slug) and `statusFor`.
    - Add table-driven unit tests for both, including an empty input and a tie.
    - _Requirements: 3.1, 3.3, 3.4, 3.7, 6.1, 6.2, 6.3, 6.4_
  - [x] 3.2 Implement `Analyze`, classification, explanations and summary
    - Read the user id from context (`ErrUnauthorized`), load the target (`ErrSkillNotFound`, `ErrTargetNoLanguage`), resolve sources, split out the own entry, call `ListConceptCandidates`, then classify each concept with own-skill precedence.
    - Write the explanation templates and the `summarise` function for the overall and per-level counts.
    - Add unit tests for each explanation template, an empty source list (all `new`), and a counts example.
    - _Requirements: 2.8, 6.4, 6.5, 7.1, 7.2, 8.1, 8.2, 8.3, 8.4, 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 10.1, 10.2, 10.3, 10.8, 10.9, 10.10_
  - [x] 3.3 Write property test for source resolution
    - **Property 2: Source resolution**
    - Generate skill trees, slug assignments and user skills; compare `ListSourceSkills` plus `resolveSources` with a reference closure. Use at least 100 iterations.
    - **Validates: Requirements 3.1, 3.2, 3.3, 3.4**
  - [x] 3.4 Write property test for the classification fold
    - **Property 4: Classification fold**
    - **Validates: Requirements 6.1, 6.2, 6.3, 6.4, 6.5**
  - [x] 3.5 Write property test for own-skill precedence
    - **Property 5: Own target skill takes precedence**
    - **Validates: Requirements 7.1, 7.2**
  - [x] 3.6 Write property test for completeness
    - **Property 6: Completeness and hierarchy preservation**
    - **Validates: Requirements 8.1, 8.2, 8.4**
  - [x] 3.7 Write property test for hierarchy independence
    - **Property 7: Hierarchy independence**
    - **Validates: Requirements 8.3**
  - [x] 3.8 Write property test for count consistency
    - **Property 8: Count consistency**
    - **Validates: Requirements 10.2, 10.3, 10.8, 10.9**
  - [x] 3.9 Write property test for order independence
    - **Property 9: Order independence**
    - **Validates: Requirements 5.4**
  - [x] 3.10 Write property test for result ordering
    - **Property 10: Result ordering**
    - **Validates: Requirements 10.10**
  - [x] 3.11 Write property test for explanation content
    - **Property 11: Explanation content**
    - **Validates: Requirements 9.2**

- [x] 4. Checkpoint: server service
  - Run `make sqlc`, `make lint` and `make test` from `apps/server/`. Ask the user if questions arise.

- [x] 5. HTTP layer and wiring
  - [x] 5.1 Add controller, routes and registration
    - Controller: parse `target_skill_id` (positive integer, else 422), call the service, map `ErrUnauthorized` to 401, `ErrSkillNotFound` to 404, `ErrTargetNoLanguage` to 422, and anything else to 500. Write the response with `response.Write` and the contract from the design.
    - Routes: `GET /api/v1/learning-paths/gap-analysis` behind `Authenticate`, with 405 and an `Allow: GET` header for other methods.
    - Add `skill_gap.go` with `RegisterRoutes` and `RegisterRepository`, and add it to `routes.NewRouter` in `app/app.go`.
    - Add `httptest` examples with the fake repository for 200, 401, 404, 405, 422 (missing id, zero, negative, target without slug) and for two users getting different results.
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7, 2.8, 10.4, 10.5, 10.6, 10.7_
  - [x] 5.2 Write property test for invalid target ids
    - **Property 1: Invalid target ids are rejected**
    - **Validates: Requirements 2.4**
  - [x] 5.3 Add the read-only smoke test
    - Add a test that fails when the feature's SQL files contain `INSERT`, `UPDATE`, `DELETE`, `user_path` or `user_path_tasks`.
    - _Requirements: 15.1, 15.2_

- [x] 6. Checkpoint: server complete
  - Run `make lint` and `make test` from `apps/server/`. Ask the user if questions arise.

- [x] 7. Client data layer (`apps/client/src/features/skill-gap`)
  - [x] 7.1 Add schemas, API calls, keys and hooks
    - Zod schemas for the analysis response and for the skill list.
    - `skillGapApi` with `getGapAnalysis(targetSkillId)` and `listTargetSkills()`, using `apiRequest` from `@/features/auth`.
    - `skillGapKeys`, `useGapAnalysis` (`enabled` only with a target, `staleTime: 0`, `refetchOnMount: 'always'`, `retry: false`) and `useTargetSkills`.
    - Add status colour tokens to `src/theme` if the existing tokens do not fit.
    - Tests in `__tests__/`: schema accepts a valid response and rejects invalid ones, the hook does not request without a target, and the query options mark data stale.
    - _Requirements: 10.4, 11.4, 14.4, 14.5, 14.6_
  - [x] 7.2 Add the grouping and ordering utility
    - `utils/groupByLevel.ts` groups concepts by level and orders each group with non-`ignore` first, keeping the original order inside each part.
    - Add a parent-name lookup helper.
    - Add example tests in `utils/__tests__/`.
    - _Requirements: 12.1, 13.5, 13.6_
  - [x] 7.3 Write property test for concept ordering
    - **Property 13: Concept ordering within a section**
    - Use `fast-check`, in `utils/__tests__/groupByLevel.prop.test.ts`.
    - **Validates: Requirements 13.6**

- [x] 8. Client UI
  - [x] 8.1 Build `StatusBadge` and `ConceptItem`
    - `StatusBadge`: labels **New**, **Adapt and fill gaps** and **Applicable knowledge**, each with its own glyph and colour token.
    - `ConceptItem`: name, description, badge, explanation, source skill with similarity percentage, and parent name.
    - Styles in `.styles.ts` files with `Styled` prefixes. Tests in `__tests__/`.
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5_
  - [x] 8.2 Build `LevelSection`
    - A header button with `aria-expanded` and `aria-controls`, the four counts in the header, and a region that renders items only while expanded. Each section keeps its own state.
    - Tests: toggle open and closed, independent sections, no items rendered while collapsed.
    - _Requirements: 12.1, 12.2, 12.3, 12.4, 12.5, 12.6_
  - [x] 8.3 Build `SummaryCards`, `TargetSkillSelect` and `GapStates`
    - `SummaryCards`: total, new, adapt and ignore, plus the `new` count for each level.
    - `TargetSkillSelect`: lists skills from `useTargetSkills`.
    - `GapStates`: loading, error with a retry action, empty, and no target selected.
    - Tests for each component and state.
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 14.1, 14.2, 14.3, 14.4_
  - [x] 8.4 Build `SkillGapPage`, routes and navigation
    - Read `?target=` with `useSearchParams`, update it from the selector, and compose the components. Expand the first section that has a `new` or `adapt_and_fill_gaps` concept.
    - Add `skill-gap.routes.tsx` (`skill-gap`) and `index.ts`, register the routes in `app/router.tsx`, and add a "Skill Gap" item to `layout/sidebar/navigation.ts`.
    - Page tests: selecting a skill sets the URL and requests the analysis, the displayed counts come from the response, and an unauthenticated user is redirected as on other pages. Update the router tests.
    - _Requirements: 11.5, 14.1, 14.2, 14.3, 14.4, 14.7_
  - [x] 8.5 Write property test for displayed counts
    - **Property 12: Displayed counts match the response**
    - Use `fast-check` to generate valid responses and compare the rendered counts, in `__tests__/`.
    - **Validates: Requirements 11.3**

- [x] 9. Documentation and decision log
  - Add worklog decisions in `.worklog/README.md` (next ids after D22), in the same commit as the first code that carries each: the `skills.language_slug` column, the separate `skill_gap` feature, and selection in SQL with own-skill precedence. End each such commit with a `Decision: Dn` trailer.
  - Document the endpoint and the classification rules in `apps/server/README.md`, and the page in `apps/client/README.md`.
  - _Requirements: 2.1, 6.1, 6.2, 6.3_

- [x] 10. Final checkpoint
  - Run `make lint` and `make test` in `apps/server/`, and `npm run lint`, `npm run typecheck` and `npm test` in `apps/client/`. Check that the dashboard counts match the API response against a seeded database. Ask the user if questions arise.

## Notes

- Tasks marked `*` are optional property tests. Each one maps to one property in the design.
- Never edit generated sqlc files. Change the SQL and run `make sqlc`.
- Do not commit `testdata/rapid/*.fail` files.
- Run `gofmt`, `go vet`, and the client `lint`, `typecheck` and `test` commands before finishing a task.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "7.1", "7.2"] },
    { "id": 1, "tasks": ["1.2", "7.3", "8.1"] },
    { "id": 2, "tasks": ["2.1", "8.2", "8.3"] },
    { "id": 3, "tasks": ["2.2", "8.4"] },
    { "id": 4, "tasks": ["2.3", "3.1", "8.5"] },
    { "id": 5, "tasks": ["3.2"] },
    { "id": 6, "tasks": ["3.3", "3.4", "3.5", "3.6", "3.7", "3.8", "3.9", "3.10", "3.11"] },
    { "id": 7, "tasks": ["4"] },
    { "id": 8, "tasks": ["5.1"] },
    { "id": 9, "tasks": ["5.2", "5.3"] },
    { "id": 10, "tasks": ["6"] },
    { "id": 11, "tasks": ["9"] },
    { "id": 12, "tasks": ["10"] }
  ]
}
```
