# Design Document

## Overview

This feature adds two generated files beside every `concept.json` in the catalogue (`apps/server/data/programming/**/`):

- `comparison.json`: a complete `source_language -> target_language -> []Mapping` matrix, covering every ordered pair of distinct tutor languages.
- `snippets.json`: one short code example per tutor language that can express the concept.

It also adds a language construct registry (`apps/server/data/lang/constructs.json`) that both files are checked against, and extends the `catalogue` Go package and the `validate-catalogue` CLI to check all of this. The actual comparison and snippet *content* is produced by an LLM-driven generation procedure (not a deterministic algorithm — there is no formula that scores "how similar are Go slices and JavaScript arrays"), so the "Generator" in the requirements is a human/agent process guided by a documented schema, not a Go program. A `normalise-comparisons` CLI tool mechanically re-derives `overall_similarity`/formatting from `scores` so generated content stays internally consistent.

### State of the code already in the repository

Before this feature, the repository already contains:

- `apps/server/data/lang/skills.json` — the existing skills tree (languages, frameworks, databases, etc. with `can_tutor`/`type`).
- `apps/server/data/lang/constructs.json` — **already populated** with all 15 tutor languages and real constructs (439 entries). It matches the schema this design specifies.
- `apps/server/catalogue/constructs.go` — `Construct`, `Registry`, `LoadRegistry`, `ParseRegistry`, `CheckRegistry`. This matches Requirement 3 and needs no behavioural change, but it references a `Language` type that does not exist yet in the package (see "Gaps" below).
- `apps/server/catalogue/comparison_examples_test.go`, `prop_coverage_report_test.go`, `prop_score_range_test.go`, and `cmd/validate-catalogue/prop_exit_status_test.go` — property/example tests for this feature were written ahead of the implementation and **currently fail to compile**. They are the authoritative source for the exported names this design must produce (`Language`, `LoadLanguages`, `Mapping`, `Scores`, `Overall`, `Comparison`, `Snippet`, `CheckComparison`, `CheckComparisonBytes`, `CheckCoverage`, `LangCoverage`, `Issue.Severity`, `SeverityError`, `SeverityWarning`, `SuggestedRelationship`, `ComparisonFileName`, `SnippetsFileName`, a CLI-level `Validate(root, langDir string, strict bool) Result`, and `Result{Issues, Summary, ExitCode}`). This design adopts that surface rather than inventing a new one, so the existing tests become the acceptance tests for the new code.
- `apps/server/cmd/normalise-comparisons/main.go` — calls `catalogue.NormaliseComparison`, which does not exist yet.
- `apps/server/data/programming/**/concept.json` — 391 concepts, no `comparison.json` or `snippets.json` yet (`find ... -name comparison.json` returns 0).

### Gaps and defects found in the existing code (flagged, not silently fixed by this design; see Tasks phase)

1. **`catalogue/constructs.go` does not compile.** It references `Language` (used as `[]Language` parameter type) but no such type is declared anywhere in the `catalogue` package yet. This design adds `Language` and `LoadLanguages` (Requirement 2) to `catalogue/language.go`, which resolves this.
2. **`cmd/normalise-comparisons/main.go` imports `goapp/catalogue`**, but the module path declared in `go.mod` is `github.com/edwindijas/go-beyond-your-stack/apps/server`. This import must be fixed to `github.com/edwindijas/go-beyond-your-stack/apps/server/catalogue` or the command cannot build.
3. **`catalogue/prop_score_range_test.go` contains corrupted test code.** Line 85 calls a chain of undefined identifiers (`bissuesOrNil`, `bissuesAlias`, `bissuesSelf`, …) that do not exist anywhere in the module. This is dead/broken code, not a spec the design must satisfy; this design treats lines 84–89 of that file as needing a rewrite down to the two real assertions (`CheckComparisonBytes` returns `[]Issue`, and `propScoreRangeHasScoreIssue(bissues)` is checked directly), and calls this out explicitly as a task so it is not implemented as-is.
4. **The CLI's current `run(args, stdout, stderr) int` in `cmd/validate-catalogue/main.go`** only validates `concept.json` files; `main_test.go` (pre-existing) still tests this narrower surface, while `prop_exit_status_test.go` (new) tests a different, wider function `Validate(root, langDir string, strict bool) Result`. Both must keep working: `Validate` becomes the new orchration function that `run` calls internally once a `langDir` is resolved, so `run`'s existing CLI contract (flags, exit codes 0/1/2, report text) is unchanged for its existing tests, and the comparison/snippet/registry checks are added into the same report.
5. **`catalogue/types.go`'s `Issue`** has only `Path` and `Message`. The new tests require a `Severity` field (`SeverityError` default/`SeverityWarning`). This is an additive change: `Severity` defaults to the zero value, and `comparison_examples_test.go` line 48 treats `is.Severity == SeverityError || is.Severity == ""` as "is an error" so existing issues with no `Severity` set keep counting as errors — no existing check needs to set `Severity` explicitly.

## Architecture

```mermaid
flowchart LR
  subgraph offline["Offline generation (human/agent-driven, not shipped code)"]
    SK[data/lang/skills.json] --> GEN[Generation procedure]
    CAT[data/programming/**/concept.json] --> GEN
    GEN --> REG[data/lang/constructs.json]
    GEN --> CMP[comparison.json per concept]
    GEN --> SNP[snippets.json per concept]
    CMP --> NORM[cmd/normalise-comparisons]
    NORM --> CMP
  end

  subgraph validation["Validation (Go, this feature adds to it)"]
    CLI[cmd/validate-catalogue] --> VAL[catalogue.Validate / CheckComparison / CheckCoverage]
    SK --> LL[catalogue.LoadLanguages]
    LL --> VAL
    REG --> LR[catalogue.LoadRegistry]
    LR --> VAL
    CAT --> LOAD[catalogue.Load]
    LOAD --> VAL
    CMP --> CCMP[catalogue.CheckComparison]
    SNP --> CSNP[catalogue.CheckSnippets]
    CCMP --> VAL
    CSNP --> VAL
    VAL --> COV[catalogue.CheckCoverage]
    COV --> REPORT[Report: summary + sorted issues]
    REPORT --> OUT[stdout + exit code]
  end
```

Flow: `LoadLanguages` reads `skills.json` and derives the Tutor_Language list with their Language_Keys (Requirement 2). `LoadRegistry` reads `constructs.json` and checks it against that language list (Requirement 3, already implemented). For every concept directory found by the existing `Load`, `CheckComparison` parses and checks `comparison.json` against the language list and registry (Requirements 4–9, 12), and `CheckSnippets` checks `snippets.json` (Requirements 10–11). `CheckCoverage` aggregates per-language counts across every concept to catch languages nobody used, and per-concept "all empty" warnings (Requirement 13). `Validate` (the CLI-facing orchestrator) merges concept-schema issues (existing), language/registry issues, per-concept comparison/snippet issues, and coverage issues, sorts them, and returns a `Result` with the same report format the CLI already prints, extended with severities.

## Components and Interfaces

### `catalogue/language.go` (new)

```go
// Language is one tutor-enabled language derived from skills.json.
type Language struct {
    Name string // skills.json "name", e.g. "Golang"
    Key  string // Language_Key, e.g. "go"
}

// languageKeys is the fixed Name -> Language_Key mapping from the Glossary.
var languageKeys = map[string]string{
    "SQL": "sql", "JavaScript": "javascript", "Python": "python",
    "TypeScript": "typescript", "Node.js": "nodejs", "Java": "java",
    "PHP": "php", "CSS": "css", "C#": "csharp", "HTML": "html",
    "C++": "cpp", "Dart": "dart", "Golang": "go", "Bash": "bash",
    "Kotlin": "kotlin",
}

type skillEntry struct {
    Name     string `json:"name"`
    Parent   *string `json:"parent"`
    Type     string `json:"type"`
    CanTutor bool   `json:"can_tutor"`
}

// LoadLanguages reads skills.json at path and returns every Tutor_Language
// (can_tutor true, type "language"), sorted by Name as they appear in the
// file. A skill with no entry in languageKeys produces an Issue naming the
// skill (Requirement 2.4) and is excluded from the returned slice.
func LoadLanguages(path string) ([]Language, []Issue)
```

`LoadLanguages` underlies Requirement 2 in full: it is the single place that knows the Name → Language_Key table, so every other check (comparison, snippets, registry, coverage) takes `[]Language` and never re-derives keys.

### `catalogue/constructs.go` (existing, needs `Language` only)

No functional change. `CheckRegistry(path string, reg Registry, langs []Language) []Issue` and `Registry.Has(id string) bool` already implement Requirement 3 completely: unknown language keys, missing constructs per language, id-prefix mismatch, duplicate ids, and description length are all checked. `Registry` is reused unmodified as the lookup table for comparison validation (Requirement 5.5, 12.3).

### `catalogue/comparison.go` (new)

```go
// ComparisonFileName is the name of the per-concept comparison file.
const ComparisonFileName = "comparison.json"

// Dimension names, fixed order for Scores.
type Scores struct {
    Purpose, Syntax, Semantics, Behaviour, Memory, TypeSystem, Runtime float64
}

const (
    RelEquivalent = "equivalent"
    RelSimilar    = "similar"
    RelPartial    = "partial"
    RelDifferent  = "different"
    RelNone       = "none"
)

const (
    ActionIgnore          = "ignore"
    ActionAdapt           = "adapt"
    ActionAdaptAndFill    = "adapt_and_fill_gaps"
    ActionNew             = "new"
    ActionReview          = "review"
)

// Mapping is one source-to-target construct comparison.
type Mapping struct {
    Source           string   `json:"source"`
    Target           *string  `json:"target"`
    Scores            Scores  `json:"scores"`
    Overall           float64 `json:"overall_similarity"`
    Relationship      string  `json:"relationship"`
    LearningAction     string `json:"learning_action"`
    RelationshipNote  string  `json:"relationship_note,omitempty"`
}

// Comparison is source_language -> target_language -> mappings.
type Comparison map[string]map[string][]Mapping

// Overall computes the Weighting_Formula: the mean of the seven dimension
// scores, rounded to two decimal places.
func Overall(s Scores) float64

// SuggestedRelationship returns the Relationship for an overall score using
// the suggested ranges in Requirement 9.3.
func SuggestedRelationship(overall float64) string

// CheckComparison parses and checks the comparison.json content for one
// concept against the tutor language list and construct registry. conceptID
// is the owning concept's id, used to report the file's path/context.
func CheckComparison(path, conceptID string, raw Comparison, langs []Language, reg Registry) []Issue

// CheckComparisonBytes parses raw JSON bytes first (reporting invalid JSON
// or unknown fields with DisallowUnknownFields) and then delegates to
// CheckComparison.
func CheckComparisonBytes(path, conceptID string, data []byte, langs []Language, reg Registry) []Issue
```

This covers Requirements 4–9 and the comparison-related parts of Requirement 12:

- Matrix completeness (4.2–4.4, 4.7, 12.4): every language appears as a source key; every other language appears as a target key under it; no language maps to itself; no key outside the tutor set; no missing pair.
- Field closure (4.9–4.10, 12.5): `Mapping` is decoded with `DisallowUnknownFields` via `CheckComparisonBytes`, so an unknown field is reported by the decode step itself, leaving `relationship_note` as the only optional field (Go's `json.Decoder.DisallowUnknownFields` naturally enforces "no other fields").
- Target/source resolution against the registry (5.1–5.6, 12.3): `reg.Has(id)` and prefix-equality checks against `Source_Language`/`Target_Language`.
- Duplicate mappings and Empty_Mapping exclusivity (5.6–5.7).
- Score range/type and rounding (7.1–7.4): enforced on the decoded `float64`s; `CheckComparisonBytes` additionally decodes scores from raw JSON numbers so a non-numeric score (string, bool) is caught as a JSON type error before `CheckComparison` even runs, and NaN/Inf values (which `encoding/json` accepts as ordinary floats are impossible, since JSON has no literal for them — a JSON number string that round-trips to Inf is instead caught by the range check since `math.IsInf` values exceed `[0,1]`).
- Overall-similarity consistency (8.1–8.4): `|Overall(scores) - mapping.Overall| <= 0.005`.
- Relationship/learning-action consistency (9.1, 9.3, 9.6, 9.7, 9.9–9.12): enum checks, the four `learning_action` derivation rules, the `none`⟺`target == nil` biconditional, and the "outside suggested range needs a note" warning (9.8, severity `SeverityWarning`).

### `catalogue/snippets.go` (new)

```go
// SnippetsFileName is the name of the per-concept snippets file.
const SnippetsFileName = "snippets.json"

// Snippet is one language's example for a concept.
type Snippet struct {
    Language    string `json:"language"`
    Code        string `json:"code"`
    Description string `json:"description"`
}

// Snippets is Language_Key -> Snippet.
type Snippets map[string]Snippet

// CheckSnippets checks decoded snippets.json content for one concept.
func CheckSnippets(path string, raw Snippets, langs []Language) []Issue

// CheckSnippetsBytes parses raw bytes (DisallowUnknownFields, so Snippet has
// exactly its three fields) then delegates to CheckSnippets.
func CheckSnippetsBytes(path string, data []byte, langs []Language) []Issue
```

Covers Requirement 10 fully (structure, `language` self-consistency, non-empty `code`/`description`, no fields outside the three, no language outside the tutor set). Requirement 11 (snippet content quality — idiomatic, runnable, no secrets) is inherently about generated *content*, which no static Go check can verify; this design treats 11.1–11.8 as generation-time instructions documented in the catalogue README (Requirement 14) and enforced by human/agent review, not by `CheckSnippets`. The one sub-clause that is mechanically checkable, 11.6 ("omit a language the concept cannot express" ⇒ the Snippets_File simply has no key for it, which is exactly what 10.1/10.6 already allow), falls out of `CheckSnippets` not requiring every language to be present.

### `catalogue/coverage.go` (new)

```go
// LangCoverage holds the counts for one language across the whole catalogue.
type LangCoverage struct {
    Key      string
    Mappings int // concepts with >=1 non-null source or target for this language
    Snippets int // concepts with a snippet for this language
}

// CheckCoverage walks every concept directory under root, reads its
// comparison.json/snippets.json, and returns:
//   - issues: missing-file, invalid-JSON, per-language "unused" errors
//     (13.2), and per-concept "all Empty_Mapping" warnings (13.3)
//   - cov: one LangCoverage per language in langs, same order as langs
func CheckCoverage(root string, entries []Entry, langs []Language, reg Registry) (issues []Issue, cov []LangCoverage)
```

Implements Requirement 13 and the coverage/file-presence parts of Requirement 12 (12.1, 12.2, 12.6 contribution). `CheckCoverage` re-reads the files from disk (rather than reuse in-memory parse results) because it is the single pass responsible for file-presence errors (12.1) independent of whether `CheckComparison`/`CheckSnippets` already ran over the same entries; `Validate` calls `CheckComparison`/`CheckSnippets` once per entry for detailed field checks and `CheckCoverage` once for the catalogue-wide aggregate, and both contribute to the same `[]Issue` slice without duplicating "missing file" reporting — `CheckCoverage` is the sole source of that specific error so it is not double-counted, and `CheckComparison`/`CheckSnippets` are only invoked when the corresponding file was found.

### `catalogue/types.go` (existing, extended)

```go
type Severity string

const (
    SeverityError   Severity = "error"
    SeverityWarning Severity = "warning"
)

type Issue struct {
    Path     string
    Message  string
    Severity Severity // zero value ("") is treated as SeverityError
}

func (i Issue) IsError() bool { return i.Severity != SeverityWarning }
```

Every pre-existing call site that builds `Issue{Path: ..., Message: ...}` continues to compile unchanged and is still a reported error, since the zero value of `Severity` is not `SeverityWarning`.

### `catalogue/validate.go` (existing, extended) and the CLI

```go
// Result is the outcome of a full validation run (concepts, languages,
// registry, comparisons, snippets, coverage).
type Result struct {
    Issues   []Issue
    Summary  Summary
    ExitCode int // 0 clean, 1 one or more errors (warnings alone do not set this)
}

// Validate runs the full check: concept schema/graph checks (existing),
// language/registry loading, and per-concept comparison/snippet/coverage
// checks. root is the programming catalogue root; langDir holds
// skills.json and constructs.json. When strict is true, a registry or
// language-load problem that prevents further comparison checks is still
// reported but does not abort the run early.
func ValidateAll(root, langDir string, strict bool) Result
```

`cmd/validate-catalogue/main.go` keeps its existing `run(args, stdout, stderr) int` / flag-parsing / usage contract (so `main_test.go`'s existing tests keep passing unchanged), but `run` now resolves `langDir` as `filepath.Join(filepath.Dir(root's parent), "lang")` — concretely, `data/lang` next to `data/programming` — and calls `ValidateAll` instead of calling `Load`/`Validate`/`Summarize` directly; `WriteReport` is extended to print `Severity` for warnings (e.g. `path: warning: message`) while keeping the existing `path: message` form for errors so the three pre-existing report-format tests in `main_test.go` (which only exercise concept-schema errors) see byte-identical output.

> Note: the new `prop_exit_status_test.go` calls a package-level `Validate(root, langDir string, strict bool) Result` directly (not `ValidateAll`). To match that test exactly, the orchestrator function is named `Validate` in the `catalogue` package, and this collides with the existing in-memory `Validate(entries []Entry) []Issue` in `validate.go`. The existing in-memory function is renamed to `ValidateEntries` (used by `Load`-based tests like `prop_valid_test.go`, `prop_dupids_test.go`, `prop_related_test.go`, `gen_test.go`, which must be updated to call `ValidateEntries`), freeing `Validate` for the new root/langDir/strict signature. This is the one call-signature break in the existing test suite that this design accepts, because the alternative (not matching the already-written `prop_exit_status_test.go`) leaves that test permanently uncompilable.

## Data Models

### `comparison.json` (per concept)

```json
{
  "<source_language_key>": {
    "<target_language_key>": [
      {
        "source": "javascript.arrays",
        "target": "go.slices",
        "scores": { "purpose": 1.0, "syntax": 0.5, "semantics": 0.8, "behaviour": 0.7, "memory": 0.4, "type_system": 0.5, "runtime": 0.6 },
        "overall_similarity": 0.64,
        "relationship": "partial",
        "learning_action": "adapt_and_fill_gaps",
        "relationship_note": "optional, required only when relationship is outside the suggested range"
      }
    ]
  }
}
```

One object per concept with exactly 15 source keys (one per Tutor_Language), each holding exactly 14 target keys (every other Tutor_Language), each an array of 1+ `Mapping` or exactly one `Empty_Mapping`.

### `snippets.json` (per concept)

```json
{
  "<language_key>": {
    "language": "<language_key>",
    "code": "...\\n...",
    "description": "One or two sentences."
  }
}
```

Zero or more keys (a language is omitted when it cannot express the concept), each key equal to its own `language` field.

### `constructs.json` (registry, already populated)

```json
{
  "<language_key>": [
    { "id": "<language_key>.<slug>", "name": "...", "description": "..." }
  ]
}
```

Already implemented and populated (439 constructs across 15 languages); this design's `Registry`/`LoadRegistry`/`CheckRegistry` types match this file as-is.

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

The checking logic (`LoadLanguages`, `CheckComparison`, `CheckSnippets`, `CheckCoverage`, `Overall`, `SuggestedRelationship`) is pure, input-varying Go logic, so property-based testing applies. The *content* of `comparison.json`/`snippets.json` (which constructs are meaningfully related, which snippet is idiomatic) is produced by a generation procedure outside this code, so no property below tests "is this comparison semantically correct" — only "does the checker correctly accept valid structures and reject invalid ones," which is exactly what Requirements 4–13 specify as machine-checkable.

### Property 1: Language derivation matches the skills file

*For any* list of skill entries, `LoadLanguages` returns exactly the entries with `can_tutor == true` and `type == "language"` that have a Language_Key, in input order, and reports one issue naming every such entry that has no Language_Key.

**Validates: Requirements 2.1, 2.2, 2.4**

### Property 2: Overall similarity is the mean of the seven scores

*For any* `Scores` with each dimension in [0, 1], `Overall(scores)` equals the arithmetic mean of the seven fields rounded to two decimal places, and is itself within [0, 1].

**Validates: Requirements 8.1, 8.3**

### Property 3: Suggested relationship matches the documented ranges

*For any* overall similarity in [0, 1], `SuggestedRelationship` returns `equivalent` for [0.90, 1.00], `similar` for [0.70, 0.89], `partial` for [0.40, 0.69], `different` for [0.10, 0.39], and `none` for [0.00, 0.09], with no gaps or overlaps at the boundaries.

**Validates: Requirements 9.3**

### Property 4: Score range check

*For any* mapping whose seven scores are drawn from inside [0, 1], `CheckComparison`/`CheckComparisonBytes` report no score-range issue; for any mapping with at least one score outside [0, 1] or non-numeric, they report a score issue.

**Validates: Requirements 7.1, 7.2, 7.3**

### Property 5: Overall-similarity consistency check

*For any* mapping, `CheckComparison` reports an issue if and only if its stated `overall_similarity` differs from `Overall(scores)` by more than 0.005.

**Validates: Requirements 8.2**

### Property 6: Relationship/learning-action/target consistency

*For any* mapping, `CheckComparison` reports an issue if and only if at least one of: `learning_action` does not follow from `relationship` by the fixed table (9.6, 9.7), `relationship == "none"` XOR `target == nil`, or `relationship == "none"` and (`learning_action != "new"` or `overall_similarity != 0`).

**Validates: Requirements 9.9, 9.10, 9.11, 9.12**

### Property 7: Out-of-range relationship needs a note

*For any* mapping whose `relationship` differs from `SuggestedRelationship(overall_similarity)`, `CheckComparison` reports a warning if and only if `relationship_note` is empty.

**Validates: Requirements 9.8**

### Property 8: Matrix completeness

*For any* set of tutor languages and any `Comparison` value built over a subset/superset of valid source/target pairs, `CheckComparison` reports an issue if and only if some Source_Language key is missing, some Target_Language key is missing under a present source, a key maps a language to itself, a key lies outside the tutor set, or a Target_Language array is empty.

**Validates: Requirements 4.2, 4.3, 4.4, 4.7, 12.4**

### Property 9: Construct ID resolution

*For any* mapping and any registry, `CheckComparison` reports an issue if and only if `source` (when non-null) or `target` (when non-null) is absent from the registry or has a prefix different from its Source_Language/Target_Language.

**Validates: Requirements 5.1, 5.3, 5.5, 12.3**

### Property 10: Duplicate mapping and Empty_Mapping exclusivity

*For any* Target_Language array, `CheckComparison` reports a duplicate-mapping issue if and only if two mappings share the same `(source, target)` pair, and reports an exclusivity issue if and only if the array mixes an Empty_Mapping with any other mapping.

**Validates: Requirements 5.6, 5.7**

### Property 11: Snippet structure

*For any* `Snippets` value, `CheckSnippets` reports an issue if and only if some key's `language` differs from the key, or `code`/`description` is empty, or the key lies outside the tutor set.

**Validates: Requirements 10.2, 10.3, 10.4, 10.5, 10.6**

### Property 12: Coverage counts and unused-language detection

*For any* catalogue of concepts with randomised comparison/snippet content, `CheckCoverage`'s per-language counts equal counts computed independently by re-reading the same files, and a language with zero mappings and zero snippets across the whole catalogue produces an error naming it.

**Validates: Requirements 13.1, 13.2**

### Property 13: All-empty-mapping warning

*For any* concept whose `comparison.json` contains only Empty_Mappings (or is structurally empty), `CheckCoverage` reports a warning for that concept's file.

**Validates: Requirements 13.3**

### Property 14: Unknown-field rejection

*For any* JSON object for a `Mapping` or `Snippet` with an extra field injected beyond the defined schema (other than `relationship_note` on `Mapping`), `CheckComparisonBytes`/`CheckSnippetsBytes` report an issue; the same object without the extra field does not.

**Validates: Requirements 4.9, 10.2, 12.5**

### Property 15: All errors are reported, never short-circuited

*For any* catalogue with *n* independently injected errors (missing file, invalid JSON, unknown field, unresolved construct id), `ValidateAll`/`Validate` reports at least *n* error-severity issues, and the process exit code is non-zero if and only if at least one error-severity issue exists; warning-only catalogues exit 0.

**Validates: Requirements 12.6, 12.7**

## Property Reflection

Several acceptance criteria collapse into one property to avoid redundant tests:

- 9.1/9.2 (enum membership) are subsumed by Property 6's "if and only if" framing together with Property 7 — any value outside the five-member enums already fails the derivation-table check, so a separate enum-membership property would duplicate Property 6.
- 5.2/5.4 ("set to null only in an Empty_Mapping" / "where no construct relates, source is null") are the same biconditional already stated as part of Property 6 (`relationship == "none"` XOR `target == nil`) extended to `source`; Property 9 covers the non-null resolution side, so no separate property is needed.
- 3.3/3.4 (construct id prefix/content correctness) are already fully covered by the existing, pre-implemented `CheckRegistry` and its own test suite (`prop_naming_test.go`-equivalent coverage already in the repo); this design does not re-state them as new properties.
- 1.1–1.6 (file layout, naming, byte-preservation of `concept.json`) are structural/generation-time constraints with no meaningful input variation for a property test (there is nothing to generate — "did the generator touch a file it should not have" is a single yes/no fact about a specific run); these become unit/integration tests instead (see Testing Strategy).

## Error Handling

- **Malformed JSON** (`comparison.json`/`snippets.json`/`constructs.json`/`skills.json`): every `Bytes`-suffixed parse function reports an error `Issue` naming the file and the underlying decode error, then returns zero value so the caller can still continue checking other files (mirrors the existing `Load`/`parseConcept` pattern of "collect every issue, never panic, never stop the walk").
- **Missing files**: `CheckCoverage` reports one error per missing `comparison.json`/`snippets.json`, naming the concept directory; it does not then invoke `CheckComparison`/`CheckSnippets` on a nonexistent file.
- **Unresolvable registry entries**: `reg.Has` returning false produces one error per occurrence rather than aborting; a construct registry that fails to parse at all (`LoadRegistry` returns `nil, issues`) means `CheckComparison` is called with an empty `Registry{}`, so every `source`/`target` resolution fails explicitly rather than panicking on a nil map (Go allows read access to a nil map, so this is safe but is called out so the behaviour — "every mapping looks unresolved" — is intentional, not accidental).
- **CLI-level failures** (bad path argument, too many arguments, `-h`): unchanged from the existing `run` function — exit code 2, usage printed to stderr only, nothing to stdout.
- **Aggregate exit status**: `ValidateAll`/`Validate` never stops at the first problem (Requirement 12.6); the CLI's final exit code is purely a function of whether any collected issue has `Severity != SeverityWarning` (Requirement 12.7), computed once after every check has run.

## Testing Strategy

**Unit and integration tests** (concrete examples, edge cases, file-system integration):

- `LoadLanguages`: real `skills.json` yields the 15 documented keys (already drafted as `TestCmpExRealSkillsHaveFifteenLanguageKeys`); a skill with no key produces a named issue (`TestCmpExSkillWithoutKeyIsIssue`).
- `LoadRegistry`/`CheckRegistry`: missing file (`TestCmpExMissingRegistryFile`); already covered by the pre-existing implementation's own tests otherwise.
- `CheckCoverage`: empty comparison warns (`TestCmpExEmptyComparisonWarns`); one concept mapping to two targets (`TestCmpExOneToMany`); two concepts mapping to the same target (`TestCmpExManyToOne`).
- `SuggestedRelationship` boundary table (`TestCmpExRelationshipBoundaries`) — exact boundary values are a fixed table, better as explicit examples than as a property already covered by Property 3.
- CLI integration: `cmd/validate-catalogue` end-to-end against the real `data/programming` + `data/lang` (delivered-catalogue test, in the style of `delivered_test.go`), confirming 391 concepts each have both new files once generation is complete, and the command still exits 0 on the full, real catalogue.
- Documentation/layout checks: a unit test asserting `concept.json` files are untouched (byte-for-byte hash comparison before/after a generation run is out of scope for this checker — enforced by the generation process and by not shipping any code path that writes `concept.json`), and that `README.md` under `data/programming` contains the required section headers (schema, Weighting_Formula, ranges, Language_Key table, registry format) — a plain string-presence check, not a property.
- `normalise-comparisons`: fix the broken import, then unit-test that it is idempotent on a single already-normalised file and rewrites a file whose `overall_similarity` or formatting drifted.

**Property-based tests** (Go, using the already-vendored `pgregory.net/rapid`, minimum 100 iterations, each tagged `// Feature: concept-comparison-snippets, Property N: <title>` per the design properties above):

- Properties 1–15 as specified above, implemented as a single `rapid.Check` per property.
- Properties 4, 6, 8, 9, 10, 11, 14 are largely already drafted in `comparison_examples_test.go`, `prop_score_range_test.go`, `prop_coverage_report_test.go`, and `cmd/validate-catalogue/prop_exit_status_test.go`; this design's task phase repairs the one corrupted test (`prop_score_range_test.go` line 85) and adds the remaining properties (1, 2, 3, 5, 7, 12, 13, 15) that are referenced by comment but not yet all present.

Both approaches are complementary: property tests confirm the checker is correct across the input space of JSON shapes and scores; unit/integration tests confirm the checker is wired to the filesystem, the CLI, and the real, delivered catalogue correctly.
