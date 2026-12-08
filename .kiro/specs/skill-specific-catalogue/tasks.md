# Implementation Plan: Skill-Specific Catalogue

## Overview

The plan changes the catalogue package first, then the data, the database and seeder, the skill gap feature, and the client. Each numbered group ends with a checkpoint. Dependencies are listed at the end.

Before the first code commit, add decision entries D26 to D29 to `.worklog/README.md` (see the design). Commits that carry a decision end with a `Decision: Dn` trailer. Do not squash, rebase or force-push.

## Tasks

- [ ] 1. Catalogue package: fields, discovery, validation (step 1: tolerant loader)
  - [-] 1.1 Add `Supported` and `LearningOrder` to `Concept` and the loader
    - Update `catalogue/types.go`, `catalogue/load.go` (`remainingTypeIssues` included).
    - Missing `supported` defaults to `["*"]` with a warning. Missing `learning_order` gives a warning.
    - Add `Entry.Catalogue`.
    - _Requirements: 1.5, 8.3_
  - [~] 1.2 Add field checks in `catalogue/check_supported.go`
    - Rules for `supported` and `learning_order` from Requirements 1.1 to 1.4 and 1.7.
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.7_
  - [~] 1.3 Add `catalogue/discover.go`
    - `Root`, `Discover`, the `language_slug` reader, reserved directory list, duplicate slug check.
    - _Requirements: 2.1 to 2.7, 2.9_
  - [~] 1.4 Make references and ID rules catalogue-aware
    - `ValidateEntriesWith(entries, extraIDs)` in `check_refs.go`. `ValidateEntries` calls it with `nil`.
    - ID regex by catalogue name in `check_naming.go`.
    - _Requirements: 1.6, 3.1, 3.4, 3.5_
  - [~] 1.5 Add `catalogue/check_cross.go` and `ValidateAllRoots`
    - Duplicate IDs, reference direction, coverage rule with ancestor slugs, level rule.
    - _Requirements: 1.8, 3.2, 3.3, 3.6, 3.7_
  - [~] 1.6 Tests
    - Fixtures in `catalogue/testdata/` (valid skill catalogue, orphan folder, empty folder, duplicate slug, bad refs, duplicate IDs).
    - Property tests (`prop_*_test.go`) for Property 8 and for duplicate detection.
    - Existing catalogue tests must pass unchanged.
    - _Requirements: 9.1, 9.2_
  - [~] 1.7 Checkpoint: `make lint`, `go test ./catalogue/...`

- [ ] 2. Command and data
  - [~] 2.1 Update `cmd/validate-catalogue`
    - No argument validates all roots. With a path, behave as today. Print one section per skill after the programming report.
    - Update the usage text and `data/programming/README.md` (new fields, new rules, new command behaviour). Keep the summary numbers unchanged.
    - _Requirements: 7.1 to 7.4_
  - [~] 2.2 Add `language_slug` for React.js (`react`) and SQL (`sql`) in `data/lang/skills.json`
    - Check the root `skills.json` and the skills seed so a re-seed keeps the slugs. Add a test that the seeded slugs match the file.
    - _Requirements: 2.8_
  - [~] 2.3 Write the backfill command (step 2)
    - Add `supported: ["*"]` and `learning_order` to the 391 files. Preserve field order, two-space format and trailing newline. Dry-run flag prints a diff count.
    - Run it, then run `make validate-catalogue` and `go test ./catalogue/...`.
    - Produce the review list of concepts whose `snippets.json` omits tutor languages, and save it in `.worklog` notes or the PR text. Do not narrow `supported` in this task.
    - _Requirements: 6.5, 8.1, 8.4_
  - [~] 2.4 Make both fields required (step 3)
    - Move them into `requiredKeys`, remove the defaults and the transitional warnings.
    - _Requirements: 1.1, 1.4, 8.3_
  - [~] 2.5 Add starter Skill_Catalogues
    - `data/lang/react/` and `data/lang/sql/`: at least 3 concepts per level each, with `prog.` prerequisites where they apply. Keep `learning_order` in steps of 10.
    - Run `make validate-catalogue` for all roots.
    - _Requirements: 2.1, 3.2, 9.1_
  - [~] 2.6 Checkpoint: `make validate-catalogue` exits 0 with no errors, `make test`

- [ ] 3. Database and seeder
  - [~] 3.1 Migration `000016_concepts_supported_order`
    - `make migrate-create name=concepts_supported_order`. Up and down as in the design. Add a migration test next to the existing ones.
    - _Requirements: 8.2, 8.6_
  - [~] 3.2 Update the concepts queries and regenerate
    - `features/concepts/queries/programming_concepts.sql` writes `catalogue`, `supported`, `learning_order`. Run `make sqlc`. Do not edit generated files.
    - _Requirements: 8.2_
  - [~] 3.3 Seeder loads all roots
    - `Options.DataDir`, discovery, `Entry.Catalogue`, `conceptRow` fields, validation before any write.
    - Keep `Root`-only behaviour for fixture tests.
    - _Requirements: 7.5, 7.6, 7.7_
  - [~] 3.4 Tests
    - Seed both catalogues; second run reports no changes; invalid skill catalogue writes nothing; no skill catalogue succeeds; skill concept with a `prog.` prerequisite resolves.
    - Update the existing seed property tests only where the new columns require it.
    - _Requirements: 7.5, 7.6, 7.7, 9.1_
  - [~] 3.5 Run `make migrate-up` and `make seed` on the dev database, and check counts
    - _Requirements: 8.1, 8.2_
  - [~] 3.6 Checkpoint: `make lint`, `make test`

- [ ] 4. Skill gap service
  - [~] 4.1 Queries and repository
    - Filter and new columns in `ListConceptCandidates`. Add `ListConceptPrerequisites`, `ListSkillChain`, and the user skill count. Run `make sqlc`.
    - Extend `repositories/types.go`, the repository and `internal/fakerepo`.
    - Keep the read-only SQL test passing.
    - _Requirements: 4.2 to 4.4, 4.7, 4.9_
  - [~] 4.2 Ordering in `services/order.go`
    - `orderConcepts` with Kahn and a heap. Warn on cycles.
    - Unit tests and Properties 4 to 6.
    - _Requirements: 6.1 to 6.4_
  - [~] 4.3 `Analyze` with an optional target
    - Filter selection table, classification for non-Universal and no-target cases, ordering, summary. Extend `Analysis` with `target` as a pointer and the three concept fields.
    - _Requirements: 4.1 to 4.8, 5.1 to 5.5_
  - [~] 4.4 Controller and routes
    - Optional `target_skill_id`. Keep the 422 and 404 cases.
    - _Requirements: 4.1, 4.5_
  - [~] 4.5 Tests
    - Cases listed in the design's Testing Strategy (service, HTTP, repository with real database). Properties 1 to 3 and 7.
    - Update `result_ordering_prop_test.go` to the new order and `skill_gap_invalid_id_prop_test.go` for the missing-id case. Record both in the commit message.
    - _Requirements: 9.1, 9.2_
  - [~] 4.6 Checkpoint: `make lint`, `make test`, manual `curl` of the endpoint with no target for a user without skills, with skills, and with a target

- [ ] 5. Client
  - [~] 5.1 Update the Zod schema and API function in `features/skill-gap/` for the new fields and nullable `target`
    - _Requirements: 4.8_
  - [~] 5.2 Add the "All applicable concepts" option to the selector and make the hook omit the parameter
    - Keep the page rendering in server order.
    - _Requirements: 4.1_
  - [~] 5.3 Tests in `__tests__/` folders: schema, hook, page, and a `fast-check` property that rendered order equals response order
    - _Requirements: 9.3_
  - [~] 5.4 Run `npm run lint`, `npm run typecheck`, `npm test` from `apps/client`
    - _Requirements: 9.4_

- [ ] 6. Final checks
  - [~] 6.1 Run `make lint`, `make test`, `make validate-catalogue`, and the client commands
  - [~] 6.2 Confirm decision entries D26 to D29 exist and each carrying commit has its trailer: `git log --grep="Decision: D26" --oneline`, and so on
  - [~] 6.3 Update `README.md` in `apps/server` and `.kiro/steering/structure.md` and `tech.md` for the new layout, fields and command behaviour

## Dependencies

```text
1 (catalogue) ──► 2.1, 2.3 ──► 2.4 ──► 2.5 ──► 2.6
1 ──► 3.3
2.2 ──► 2.5 (slugs before skill folders)
3.1 ──► 3.2 ──► 3.3 ──► 3.5 ──► 4
4.1 ──► 4.2 ──► 4.3 ──► 4.4 ──► 4.5
4.4 ──► 5
all ──► 6
```

Task 2.3 must finish before 2.4, and 2.4 before the seeder in 3.3 uses strict validation. Tasks 4.2 and 4.1 can run in parallel.
