# Design Document

## Overview

The feature has two deliverables:

1. **Catalogue data**: one `concept.json` per concept under `apps/server/data/programming/<level>/<slug>/`.
2. **Validator**: a Go package `catalogue` (`apps/server/catalogue/`) and a thin CLI `apps/server/cmd/validate-catalogue/main.go`. A `make validate-catalogue` target runs it.

Key decisions:

- **Flat directories per level, hierarchy in data.** The directory is `<level>/<slug>/`, and `slug` is the last ID segment. Two concepts at the same level with the same last segment (for example `prog.arrays.iteration` and `prog.strings.iteration`) would share a directory. To avoid this, authors make the last segment unique within a level (`prog.arrays.iteration` and `prog.strings.character-iteration`). The filesystem cannot hold both files in one directory, so this is an authoring constraint, and a violation surfaces as a missing Concept_File or a path mismatch error.
- **Parent-child duplicated on both sides** (`parent_id` and `sub_concepts`) as the task requires. The Validator enforces they agree, so neither can drift.
- **Prerequisites are explicit and acyclic.** Parent is not an implicit prerequisite (Requirement 4.9). A prerequisite never points to a higher level (Requirement 4.10).
- **Related links are symmetric.** The Validator enforces symmetry rather than inferring it, so each file stays self-describing.
- **Strict schema.** Unknown fields are errors (Requirement 3.7), so the schema cannot silently diverge.
- **Go, standard library only** for the Validator, plus `pgregory.net/rapid` (already in `go.mod`) for property tests.
- **Authoring.** Concept files are the source of truth. A one-off generator is not kept in the repo. Coverage of Requirements 5 to 7 is checked by a coverage test against a checked-in list of required concept IDs.

## Architecture

```mermaid
flowchart LR
  CLI[cmd/validate-catalogue] --> L[catalogue.Load]
  L --> FS[(data/programming/**/concept.json)]
  L --> V[catalogue.Validate]
  V --> S[catalogue.Summarize]
  V --> R[Report writer]
  S --> R
  R --> OUT[stdout + exit code]
```

Flow: the CLI resolves the catalogue path (argument or default), `Load` walks the tree and parses each file strictly, `Validate` runs per-file checks then graph checks over the loaded set, and `Summarize` computes counts. The report writer prints the summary and sorted errors, and the CLI sets the exit code.

## Components and Interfaces

### Package `catalogue`

```go
// Concept mirrors concept.json.
type Concept struct {
    ID                 string   `json:"id"`
    Name               string   `json:"name"`
    Slug               string   `json:"slug"`
    Description        string   `json:"description"`
    Level              string   `json:"level"`
    Category           string   `json:"category"`
    ParentID           *string  `json:"parent_id"`
    Prerequisites      []string `json:"prerequisites"`
    LearningObjectives []string `json:"learning_objectives"`
    SubConcepts        []string `json:"sub_concepts"`
    RelatedConcepts    []string `json:"related_concepts"`
    Tags               []string `json:"tags"`
}

// Entry is a loaded file: its path (relative to the root, slash-separated) and parsed content.
type Entry struct {
    Path    string
    Concept Concept
}

// Issue is one validation error.
type Issue struct {
    Path    string // file path; empty for catalogue-wide issues
    Message string
}

type Summary struct {
    Total, Basic, Intermediate, Advanced int
    WithSubConcepts                      int // "parent concepts"
    WithPrerequisites                    int
    Errors                               int
}

// Load reads every concept.json under root. Files that fail to read or parse
// become Issues; the remaining files are still returned.
func Load(root string) ([]Entry, []Issue)

// Validate runs all checks over the loaded entries and returns all issues, sorted by (Path, Message).
func Validate(entries []Entry) []Issue

// Summarize counts concepts and errors.
func Summarize(entries []Entry, issues []Issue) Summary

// WriteReport prints the summary then one issue per line.
func WriteReport(w io.Writer, s Summary, issues []Issue)
```

### Check pipeline (inside `Validate`)

| Stage | Checks | Requirement |
|---|---|---|
| Schema | required fields, types, unknown fields, non-empty strings, non-empty `learning_objectives` and `tags`, description length, objective wording | 3.x, 8.3, 8.4, 9.3, 9.4 |
| Naming | ID format, last segment equals slug, directory equals slug, parent directory equals level, level value | 1.2, 1.5, 2.2, 2.5, 9.6, 9.7, 9.8 |
| Uniqueness | duplicate IDs, duplicate arrays entries | 2.1, 9.5, 9.16 |
| References | parent, prerequisites, sub_concepts, related exist; no self reference | 4.2, 4.4, 4.5, 9.9, 9.11 |
| Hierarchy | root has null parent; `sub_concepts` equals children; hierarchy acyclic | 4.1, 4.3, 9.10, 9.13 |
| Prerequisites | acyclic; level not below prerequisite level | 4.10, 9.12, 9.14 |
| Related | symmetry | 4.6, 9.15 |

Strict parsing uses `json.Decoder.DisallowUnknownFields`. Missing required fields are detected by decoding into `map[string]json.RawMessage` first and checking each key, because Go's zero values cannot distinguish absent from empty. Cycle detection is an iterative depth-first search with colouring; a cycle is reported once, as the ordered ID list starting from its smallest ID so output is deterministic.

### CLI

`validate-catalogue [path]`. Default path `data/programming` (relative to `apps/server`, matching `make` working directory). Exit 0 when no issues, 1 when issues exist or the root is missing or empty, 2 on usage errors.

## Data Models

Example `concept.json`:

```json
{
  "id": "prog.arrays",
  "name": "Arrays",
  "slug": "arrays",
  "description": "A collection of elements stored and accessed by indexed position.",
  "level": "basic",
  "category": "data-structures",
  "parent_id": "prog.data-structures",
  "prerequisites": ["prog.variables", "prog.data-types"],
  "learning_objectives": ["Understand what an array is."],
  "sub_concepts": ["prog.arrays.indexing", "prog.arrays.iteration"],
  "related_concepts": ["prog.strings", "prog.lists"],
  "tags": ["collections", "indexing"]
}
```

Rules:

- `id`: `^prog(\.[a-z0-9]+(-[a-z0-9]+)*)+$`. Last segment equals `slug`.
- `slug`, `category`: `^[a-z0-9]+(-[a-z0-9]+)*$`.
- `level`: `basic | intermediate | advanced`.
- `description`: one sentence, at most 200 characters (checked as: length at most 200 and no sentence terminator before the final character).
- `learning_objectives[i]`: first word in an allowed verb list (`Understand`, `Explain`, `Describe`, `Identify`, `Apply`, `Compare`, `Use`, `Recognise`, `Read`, `Write`, `Design`, `Analyse`, `Choose`, `Implement`) and a single sentence.

### Catalogue layout and taxonomy

Top-level roots (`parent_id: null`) are broad subject areas, for example `prog.fundamentals`, `prog.variables-and-constants`, `prog.data-types`, `prog.operators`, `prog.control-flow`, `prog.loops`, `prog.data-structures`, `prog.functions`, `prog.input-output`, `prog.problem-solving`, `prog.oop`, `prog.algorithms`, `prog.error-handling`, `prog.file-handling`, `prog.modules`, `prog.async`, `prog.databases`, `prog.networking`, `prog.testing`, `prog.paradigms`, `prog.memory`, `prog.concurrency`, `prog.api`, `prog.architecture`, `prog.distributed-systems`, `prog.security`, `prog.performance`, `prog.devops`. A root's `level` is the lowest level of its content. Children may be at a higher level than their parent (for example `prog.data-structures` at basic with `prog.data-structures.graphs` at intermediate).

Roots use the same `category` as their slug. Children inherit the root's category unless they clearly belong to another area.

Concurrency and parallelism are separate concepts: `prog.concurrency` is the root, with children `prog.concurrency.concurrency-fundamentals` and `prog.concurrency.parallelism-fundamentals` that list each other in `related_concepts`. Language-flavoured features are expressed as general mechanisms: goroutines as `prog.concurrency.lightweight-threads`, channels as `prog.concurrency.message-passing-channels`, promises as `prog.async.promises-futures`.

Coverage is locked by `catalogue/testdata/required_ids.txt`, a list of the concept IDs that Requirements 5 to 7 need. A test fails when any listed ID is missing from the delivered catalogue.

## Error Handling

- Unreadable file or invalid JSON: one `Issue` for that file; loading continues (Requirement 9.2, 9.17).
- Missing or empty root: `Load` returns one catalogue-wide issue; CLI exits 1 (Requirement 10.5).
- Reference to a missing ID: reported once per referencing field and ID; downstream graph checks skip edges to missing nodes so one bad ID does not cascade.
- Duplicate IDs: the first file in path order is used for graph checks; all duplicates are reported.
- Output order: issues sorted by path then message, so repeated runs match (Requirement 10.7).
- Unknown CLI flag or more than one argument: usage message on stderr, exit 2.

## Testing Strategy

Property-based tests use `pgregory.net/rapid` with at least 100 iterations (`-rapid.checks=100` or default 100). Each runs the Validator on a generated in-memory catalogue (a valid generator, then a targeted mutation). Example-based and smoke tests cover the rest.

- **Generator**: builds a random valid catalogue: random slugs per level, a random forest for `parent_id`, `sub_concepts` computed from parents, prerequisites chosen only from concepts earlier in a random topological order and at the same or lower level, related links added symmetrically.
- **Mutations**: each introduces exactly one defect (duplicate ID, bad level, dangling reference, cycle, asymmetry, mismatched sub_concepts, and so on) and asserts the expected issue.
- **Example tests**: invalid JSON, unknown field, wrong type, missing field, empty root, CLI exit codes, report format.
- **Smoke tests**: the delivered catalogue validates with zero issues; required-ID coverage; Concurrency and Parallelism link; every Level directory exists; no file includes language names in IDs.
- **Not property-tested**: the authored content itself (descriptions, objectives, taxonomy quality). These are covered by schema checks and human review.

## Correctness Properties

### Property 1: Valid catalogues pass

*For any* generated valid catalogue, the Validator returns zero issues.

**Validates: Requirements 1.2, 1.5, 2.1, 2.2, 2.5, 3.1, 3.6, 4.2, 4.3, 4.4, 4.5, 4.6, 4.10, 9.1, 11.1**

### Property 2: Path, slug and ID naming rules

*For any* valid catalogue and any single mutation of a concept's directory name, level directory, slug or ID format, the Validator reports an issue that names that file, and the ID format check accepts a string if and only if it matches `prog.` followed by dot-separated Slug segments.

**Validates: Requirements 1.2, 1.5, 2.2, 2.5, 9.7, 9.8**

### Property 3: Duplicate IDs are reported

*For any* valid catalogue in which one concept's ID is changed to another concept's ID, the Validator reports an issue that names that ID and both files.

**Validates: Requirements 2.1, 9.5**

### Property 4: Schema mutations are reported

*For any* valid concept, removing any required field, replacing any field with a value of the wrong type, emptying a required string, emptying `learning_objectives` or `tags`, setting `level` to a string outside the three Levels, or adding an unknown field produces an issue that names the file and the field.

**Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 9.3, 9.4, 9.6**

### Property 5: Text content rules

*For any* generated description and learning objective, the Validator accepts the description if and only if it is at most 200 characters and a single sentence, and accepts the objective if and only if it is a single sentence starting with an allowed verb.

**Validates: Requirements 8.3, 8.4**

### Property 6: Reference integrity

*For any* valid catalogue, replacing any entry of `parent_id`, `prerequisites`, `sub_concepts` or `related_concepts` with an ID that does not exist, or with the concept's own ID, produces an issue that names the file, the field and the offending ID.

**Validates: Requirements 4.2, 4.4, 4.5, 9.9, 9.11**

### Property 7: Sub-concepts match children

*For any* valid catalogue, adding to or removing from any concept's `sub_concepts` an ID so that the list differs from the set of concepts whose `parent_id` equals that concept's `id` produces an issue that names the concept and the differing IDs.

**Validates: Requirements 4.3, 9.10**

### Property 8: Related links are symmetric

*For any* valid catalogue, removing one direction of any `related_concepts` link produces an issue that names both concepts.

**Validates: Requirements 4.6, 9.15**

### Property 9: Cycle detection

*For any* valid catalogue, adding a prerequisite edge from a concept to one of its transitive prerequisites (or itself through a path) produces an issue that lists the concepts in the cycle, and rewiring `parent_id` values (with `sub_concepts` updated to match) to form a loop produces the same for the Hierarchy_Graph.

**Validates: Requirements 9.12, 9.13**

### Property 10: Prerequisite level ordering

*For any* valid catalogue and any concept with a prerequisite, setting the concept's level lower than that prerequisite's level (with its directory moved to match) produces an issue that names both concepts.

**Validates: Requirements 4.10, 9.14**

### Property 11: Duplicate array entries are reported

*For any* valid concept and any of `prerequisites`, `sub_concepts`, `related_concepts` or `tags`, duplicating an existing entry produces an issue that names the file, the field and the entry.

**Validates: Requirements 9.16**

### Property 12: All errors are reported

*For any* valid catalogue and any set of k independent single-file defects in k distinct files, the Validator reports at least one issue for each of the k files, and Load returns an entry for every well-formed file.

**Validates: Requirements 9.1, 9.17**

### Property 13: Summary counts match the model

*For any* generated valid catalogue, the Summary values for total, per-Level counts, concepts with sub-concepts, and concepts with prerequisites equal the values computed from the generator's model, and the error count equals the number of issues.

**Validates: Requirements 10.1**

### Property 14: Report is ordered and deterministic

*For any* catalogue, valid or mutated, the report lists each issue on its own line in ascending path order, the number of issue lines equals the number of issues, and loading the files in any order produces byte-identical output.

**Validates: Requirements 10.2, 10.7**
