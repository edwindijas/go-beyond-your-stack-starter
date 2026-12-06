# Implementation Plan: Concept Comparison and Snippets

## Overview

The plan has three stages. First it repairs the four pre-existing defects that stop `apps/server/catalogue` and `cmd/normalise-comparisons` from compiling. Then it implements the remaining checks (comparison, snippets, coverage), the normaliser, the orchestrating `Validate` function and the CLI changes. Finally it authors `comparison.json` and `snippets.json` for all 391 concepts (103 basic, 138 intermediate, 150 advanced) and documents the schema.

State found in `apps/server` when this plan was written:

- Already present: `data/lang/constructs.json` (populated), `catalogue/constructs.go`, `catalogue/comparison_examples_test.go`, `catalogue/prop_coverage_report_test.go`, `catalogue/prop_score_range_test.go`, `cmd/validate-catalogue/prop_exit_status_test.go`, and a `cmd/normalise-comparisons/main.go` stub.
- Missing: `catalogue/language.go`, `comparison.go`, `snippets.go`, `coverage.go`, `Severity` on `Issue`, `NormaliseComparison`, and every `comparison.json` and `snippets.json`.
- The pre-written tests are the acceptance tests for the exported names listed in the design. Do not change their expectations except where a task below says so.
- Implementation language: Go 1.23, property tests with `pgregory.net/rapid` (already a dependency), minimum 100 iterations per property.

## Tasks

- [x] 1. Fix pre-existing defects so the module compiles
  - [x] 1.1 Add the `Language` type and `LoadLanguages`
    - Create `apps/server/catalogue/language.go` with `Language{Name, Key}`, the fixed Name to Language_Key table, and `LoadLanguages(path string) ([]Language, []Issue)`
    - Include only skills with `can_tutor` true and `type` "language", keep file order, and report an Issue naming any such skill that has no Language_Key (excluded from the result)
    - This resolves the undefined `Language` reference in `catalogue/constructs.go`
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5_

  - [x] 1.2 Fix the import path in `cmd/normalise-comparisons`
    - In `apps/server/cmd/normalise-comparisons/main.go` replace `goapp/catalogue` with `github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue`
    - The command will still not build until task 6.1 adds `NormaliseComparison`
    - _Requirements: 1.6_

  - [x] 1.3 Repair the corrupted test in `catalogue/prop_score_range_test.go`
    - In `TestPropScoreRangeAllInRangeNoScoreError`, remove the nonsense block around line 85 (the `bissuesOrNil(bissuesAlias(...))` chain and its empty `if` body)
    - Keep the two real assertions: `CheckComparisonBytes` result is stored in `bissues`, then `propScoreRangeHasScoreIssue(bissues)` fails the test when true
    - Search the rest of the file for other undefined `bissues*` identifiers and remove them
    - _Requirements: 7.2, 7.3_

  - [x] 1.4 Rename in-memory `Validate` to `ValidateEntries`
    - In `apps/server/catalogue/validate.go` rename `Validate(entries []Entry) []Issue` to `ValidateEntries`
    - Update every caller in `catalogue/*.go`, `catalogue/*_test.go` (including `prop_valid_test.go`, `prop_dupids_test.go`, `prop_related_test.go`, `gen_test.go`) and `cmd/validate-catalogue/main.go`
    - This frees the name `Validate` for the new `Validate(root, langDir string, strict bool) Result` that `prop_exit_status_test.go` calls
    - _Requirements: 12.6, 12.7_

  - [x] 1.5 Add `Severity` to `Issue`
    - In `apps/server/catalogue/types.go` add `type Severity string`, constants `SeverityError` and `SeverityWarning`, a `Severity` field on `Issue`, and `func (i Issue) IsError() bool` that returns true unless `Severity == SeverityWarning`
    - Existing call sites that omit `Severity` must keep compiling and still count as errors
    - _Requirements: 9.8, 12.7, 13.3_

  - [x] 1.6 Write property test for language derivation
    - **Property 1: Language derivation matches the skills file**
    - Generate skill lists with mixed `can_tutor`, `type` and known or unknown names, write them to a temp `skills.json`, and compare `LoadLanguages` output with an independent filter
    - Add one example test that the real `data/lang/skills.json` yields the 15 documented keys
    - **Validates: Requirements 2.1, 2.2, 2.4**

- [x] 2. Checkpoint - Package compiles
  - Run `go build ./catalogue/... ./cmd/validate-catalogue/...` and `go vet ./catalogue/...` in `apps/server`
  - Only test files that reference not-yet-written functions (`CheckComparison`, `CheckCoverage`, and similar) may still fail to compile
  - Ensure all tests pass, ask the user if questions arise.

- [x] 3. Implement comparison checks
  - [x] 3.1 Add comparison types, `Overall` and `SuggestedRelationship`
    - Create `apps/server/catalogue/comparison.go` with `ComparisonFileName`, `Scores`, `Mapping` (pointer `Target`, optional `RelationshipNote`), `Comparison`, the Relationship and Learning_Action constants, `Overall` (mean of seven scores rounded to two decimals) and `SuggestedRelationship` (ranges 0.90, 0.70, 0.40, 0.10)
    - JSON tags must match the schema: `type_system`, `overall_similarity`, `learning_action`, `relationship_note,omitempty`
    - _Requirements: 4.9, 4.10, 8.1, 9.1, 9.2, 9.3_

  - [x] 3.2 Write property test for `Overall`
    - **Property 2: Overall similarity is the mean of the seven scores**
    - **Validates: Requirements 8.1, 8.3**

  - [x] 3.3 Write property test for `SuggestedRelationship`
    - **Property 3: Suggested relationship matches the documented ranges**
    - Generate scores at two-decimal granularity so the boundaries (0.09/0.10, 0.39/0.40, 0.69/0.70, 0.89/0.90) are exercised; keep the explicit boundary table example test
    - **Validates: Requirements 9.3**

  - [x] 3.4 Implement `CheckComparison` and `CheckComparisonBytes`
    - In `apps/server/catalogue/comparison.go` implement the checks listed in the design: matrix completeness and no self-pairs, no keys outside the tutor set, no empty target arrays, construct ID resolution and prefix match, duplicate mappings, Empty_Mapping exclusivity, score range and type, `overall_similarity` tolerance 0.005, relationship/learning_action enums and derivation rules, the `none` and `target == nil` biconditional, `none` implies `new` and 0.0
    - Report an out-of-range relationship without `relationship_note` as an Issue with `SeverityWarning`
    - `CheckComparisonBytes` decodes with `DisallowUnknownFields`, reports invalid JSON and wrong-typed scores as Issues, then delegates to `CheckComparison`
    - Collect every issue; never stop at the first
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.7, 4.9, 4.10, 5.1, 5.3, 5.5, 5.6, 5.7, 7.2, 7.3, 8.2, 8.3, 9.8, 9.9, 9.10, 9.11, 9.12, 12.2, 12.3, 12.4, 12.5, 12.6_

  - [x] 3.5 Write property test for score range checks
    - **Property 4: Score range check**
    - Reuse and extend `catalogue/prop_score_range_test.go`
    - **Validates: Requirements 7.1, 7.2, 7.3**

  - [x] 3.6 Write property test for overall-similarity consistency
    - **Property 5: Overall-similarity consistency check**
    - **Validates: Requirements 8.2**

  - [x] 3.7 Write property test for relationship, learning action and target consistency
    - **Property 6: Relationship/learning-action/target consistency**
    - **Validates: Requirements 9.9, 9.10, 9.11, 9.12**

  - [x] 3.8 Write property test for the out-of-range relationship note
    - **Property 7: Out-of-range relationship needs a note**
    - **Validates: Requirements 9.8**

  - [x] 3.9 Write property test for matrix completeness
    - **Property 8: Matrix completeness**
    - **Validates: Requirements 4.2, 4.3, 4.4, 4.7, 12.4**

  - [x] 3.10 Write property test for construct ID resolution
    - **Property 9: Construct ID resolution**
    - **Validates: Requirements 5.1, 5.3, 5.5, 12.3**

  - [x] 3.11 Write property test for duplicate mappings and Empty_Mapping exclusivity
    - **Property 10: Duplicate mapping and Empty_Mapping exclusivity**
    - **Validates: Requirements 5.6, 5.7**

- [x] 4. Implement snippet checks
  - [x] 4.1 Implement `CheckSnippets` and `CheckSnippetsBytes`
    - Create `apps/server/catalogue/snippets.go` with `SnippetsFileName`, `Snippet`, `Snippets`
    - Check that each key is a tutor Language_Key, `language` equals its key, `code` and `description` are non-empty, and no other fields exist (`DisallowUnknownFields` in the Bytes variant)
    - Do not require every language to be present (requirement 11.6)
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 11.6, 12.2, 12.5_

  - [x] 4.2 Write property test for snippet structure
    - **Property 11: Snippet structure**
    - **Validates: Requirements 10.2, 10.3, 10.4, 10.5, 10.6**

  - [x] 4.3 Write property test for unknown-field rejection
    - **Property 14: Unknown-field rejection**
    - Cover both `Mapping` (via `CheckComparisonBytes`, `relationship_note` allowed) and `Snippet` (via `CheckSnippetsBytes`)
    - **Validates: Requirements 4.9, 10.2, 12.5**

- [x] 5. Implement coverage checks
  - [x] 5.1 Implement `CheckCoverage` and `LangCoverage`
    - Create `apps/server/catalogue/coverage.go`
    - Be the single source of "missing comparison.json / snippets.json" errors and of invalid-JSON errors for these files
    - Compute per-language counts (concepts with a non-null source or target, concepts with a snippet), error for a language unused everywhere, warning (`SeverityWarning`) for a concept whose comparison has only Empty_Mappings
    - Satisfy `catalogue/prop_coverage_report_test.go` and the coverage cases in `comparison_examples_test.go`
    - _Requirements: 12.1, 12.2, 13.1, 13.2, 13.3_

  - [x] 5.2 Write property test for coverage counts and unused languages
    - **Property 12: Coverage counts and unused-language detection**
    - **Validates: Requirements 13.1, 13.2**

  - [x] 5.3 Write property test for the all-empty-mapping warning
    - **Property 13: All-empty-mapping warning**
    - **Validates: Requirements 13.3**

- [x] 6. Implement the comparison normaliser
  - [x] 6.1 Implement `NormaliseComparison`
    - Create `apps/server/catalogue/normalise.go` with `NormaliseComparison(in []byte) ([]byte, error)`
    - Parse the file, round each score to two decimals, recompute `overall_similarity` with `Overall`, force Empty_Mapping fields to their fixed values, and emit UTF-8 JSON with two-space indentation, a trailing newline, and stable key order (source languages and targets sorted by key, fields in schema order)
    - Return an error for invalid JSON and leave the caller's file untouched
    - Do not change `relationship`, `learning_action` or `relationship_note`; those are authored judgments that `validate-catalogue` checks
    - Ensure `go build ./cmd/normalise-comparisons` succeeds
    - _Requirements: 1.6, 7.4, 8.1, 8.4_

  - [x] 6.2 Write tests for the normaliser
    - Unit tests: output is idempotent (normalising twice equals once), a file with a drifted `overall_similarity` or odd formatting is rewritten, an already-normalised file is returned byte-identical, invalid JSON returns an error
    - Unit test for `cmd/normalise-comparisons` `run`: rewritten and total counts, untouched file on parse error
    - _Requirements: 1.6, 7.4, 8.1, 8.4_

- [x] 7. Checkpoint - Checks and normaliser pass
  - Run `go test ./catalogue/...` and `go build ./...` in `apps/server`
  - Ensure all tests pass, ask the user if questions arise.

- [x] 8. Orchestrate validation and update the CLI
  - [x] 8.1 Implement `Validate(root, langDir string, strict bool) Result`
    - In `apps/server/catalogue/validate.go` add `Result{Issues, Summary, ExitCode}` and `Validate`
    - Run the existing concept checks (`Load` + `ValidateEntries`), `LoadLanguages`, `LoadRegistry` + `CheckRegistry`, `CheckComparison` and `CheckSnippets` for every concept whose file exists, and `CheckCoverage`
    - If the registry fails to load, continue with an empty `Registry{}` so every identifier reports as unresolved
    - Sort issues with `SortIssues`; `ExitCode` is 1 only when at least one issue is an error, so warnings alone give 0
    - _Requirements: 2.4, 3.5, 12.1, 12.2, 12.6, 12.7_

  - [x] 8.2 Update `cmd/validate-catalogue` to use `Validate`
    - In `apps/server/cmd/validate-catalogue/main.go` resolve `langDir` as the `lang` directory beside the catalogue root's parent (`data/lang` next to `data/programming`) and call `Validate`
    - Extend the report writer to print warnings as `path: warning: message` and keep error lines byte-identical so the existing `main_test.go` still passes
    - Keep the flags, usage text and exit codes 0, 1 and 2
    - _Requirements: 12.7, 12.8_

  - [x] 8.3 Add the `normalise-comparisons` Makefile target
    - In `apps/server/Makefile` add `normalise-comparisons` to `.PHONY` and a target that runs `go run ./cmd/normalise-comparisons $(path)`
    - Confirm `make validate-catalogue` still runs the full validation with no extra arguments
    - _Requirements: 12.8_

  - [x] 8.4 Write property test for exit status and error accumulation
    - **Property 15: All errors are reported, never short-circuited**
    - Reuse `cmd/validate-catalogue/prop_exit_status_test.go` (its comment labels this "Property 17"; keep the design's Property 15 in the tag you add)
    - **Validates: Requirements 12.6, 12.7**

- [x] 9. Checkpoint - Validator complete
  - Run `go test ./...` in `apps/server`
  - Run `go run ./cmd/validate-catalogue` and confirm it reports a missing `comparison.json` and `snippets.json` for each of the 391 concepts and no other error type
  - Ensure all tests pass, ask the user if questions arise.

- [x] 10. Author comparison and snippet content
  - [x] 10.1 Verify the construct registry against the validator
    - Run the validator and confirm `data/lang/constructs.json` produces no registry errors for the 15 tutor languages
    - Fix only genuine registry errors (duplicate id, wrong prefix, description over 200 characters or more than one sentence) in `apps/server/data/lang/constructs.json`
    - Leave the empty `data/lang/snipets` directory as it is; it is outside this spec
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.6_

  - [x] 10.2 Author files for the 103 basic concepts
    - For each directory under `apps/server/data/programming/basic`, write `comparison.json` and `snippets.json` next to the untouched `concept.json`
    - Each `comparison.json` covers all 15 source languages, each with 14 target arrays. Use only Construct_IDs from the registry, an Empty_Mapping where no counterpart exists, independently scored directions, and a `relationship_note` for any relationship outside its suggested range
    - Each `snippets.json` has one idiomatic, runnable example per language that can express the concept, using the same scenario across languages, with no secrets, external network calls or destructive file operations
    - Work in batches, then run `make normalise-comparisons` and `make validate-catalogue` after each batch and fix every error
    - Do not edit any `concept.json`
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 4.1, 4.5, 4.6, 4.8, 4.11, 5.2, 5.4, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 7.5, 7.6, 9.4, 9.5, 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_

  - [x] 10.3 Author files for the 138 intermediate concepts
    - Same procedure and rules as 10.2 for `apps/server/data/programming/intermediate`
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 4.1, 4.5, 4.6, 4.8, 4.11, 5.2, 5.4, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 7.5, 7.6, 9.4, 9.5, 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_

  - [x] 10.4 Author files for the 150 advanced concepts
    - Same procedure and rules as 10.2 for `apps/server/data/programming/advanced`
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 4.1, 4.5, 4.6, 4.8, 4.11, 5.2, 5.4, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 7.5, 7.6, 9.4, 9.5, 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_

  - [x] 10.5 Add the delivered-catalogue test
    - In `apps/server/catalogue/delivered_test.go` (or a new `delivered_comparison_test.go`) add tests that run `Validate` against the real `data/programming` and `data/lang` and assert zero errors, 391 concepts each with both files, and no language reported unused
    - Add a test that no `concept.json` was modified, by comparing its content with `git show HEAD:<path>` only when git is available, and skipping otherwise
    - _Requirements: 1.1, 1.3, 12.1, 12.7, 13.2_

- [x] 11. Document the schema
  - [x] 11.1 Update `apps/server/data/programming/README.md`
    - Add sections for the `comparison.json` and `snippets.json` schemas and layout, the Weighting_Formula, the Relationship ranges, the Learning_Action rules, the Language_Key table, and the `constructs.json` registry format
    - Add the snippet content rules from requirement 11 as authoring guidance
    - Add a unit test (plain string-presence check) in `catalogue` that the README contains these section headings
    - _Requirements: 14.1, 14.2, 14.3_

- [x] 12. Final checkpoint - Everything passes
  - Run `make test`, `make lint` and `make validate-catalogue` in `apps/server`
  - Confirm validation exits 0 and the coverage report lists every one of the 15 languages
  - Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster MVP. Skipping them leaves some pre-written tests in the repository (for example `prop_score_range_test.go`) that must still compile and pass.
- Task 1.3 edits a test file only to remove code that references identifiers that do not exist. No assertion is weakened.
- Task 1.4 is a deliberate breaking rename inside the module, accepted in the design so `prop_exit_status_test.go` compiles.
- Comparison and snippet content (tasks 10.2 to 10.4) is judged by the validator for structure and consistency only. Whether two constructs are meaningfully related needs human review of samples from each level.
- Each property test uses `rapid`, runs at least 100 iterations, and carries the tag `// Feature: concept-comparison-snippets, Property N: <title>`.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2", "1.3", "1.4", "1.5"] },
    { "id": 1, "tasks": ["1.6"] },
    { "id": 2, "tasks": ["2"] },
    { "id": 3, "tasks": ["3.1", "4.1"] },
    { "id": 4, "tasks": ["3.2", "3.3", "3.4", "4.2", "6.1"] },
    { "id": 5, "tasks": ["3.5", "3.6", "3.7", "3.8", "3.9", "3.10", "3.11", "4.3", "5.1", "6.2"] },
    { "id": 6, "tasks": ["5.2", "5.3"] },
    { "id": 7, "tasks": ["7"] },
    { "id": 8, "tasks": ["8.1"] },
    { "id": 9, "tasks": ["8.2", "8.3", "8.4"] },
    { "id": 10, "tasks": ["9"] },
    { "id": 11, "tasks": ["10.1", "11.1"] },
    { "id": 12, "tasks": ["10.2", "10.3", "10.4"] },
    { "id": 13, "tasks": ["10.5"] },
    { "id": 14, "tasks": ["12"] }
  ]
}
```
