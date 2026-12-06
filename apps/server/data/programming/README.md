# Programming Concepts Catalogue

A language-independent catalogue of programming concepts. Each concept is one `concept.json` file. It holds no lesson text, code samples or language-specific mappings.

## Layout

```
data/programming/<level>/<slug>/concept.json
```

- `<level>` is `basic`, `intermediate` or `advanced`, and equals the concept's `level`.
- `<slug>` is the directory name and equals the concept's `slug`.
- Sub-concepts are sibling directories under the same level. Hierarchy is expressed only through `parent_id` and `sub_concepts`.
- Because the directory is the slug, the last ID segment must be unique within a level (for example `prog.arrays.iteration` and `prog.strings.character-iteration`).

## Schema

Every file has exactly these fields. Unknown fields are errors.

| Field | Type | Rules |
|---|---|---|
| `id` | string | `prog.` followed by dot-separated slug segments. Last segment equals `slug`. |
| `name` | string | Non-empty. |
| `slug` | string | Lowercase kebab-case. |
| `description` | string | One sentence, at most 200 characters. |
| `level` | string | `basic`, `intermediate` or `advanced`. |
| `category` | string | Lowercase kebab-case subject area. |
| `parent_id` | string or `null` | `null` for root concepts, otherwise the ID of an existing concept. |
| `prerequisites` | string[] | IDs of existing concepts. No duplicates. |
| `learning_objectives` | string[] | At least one. Each is a single sentence starting with a verb such as "Understand", "Explain", "Describe" or "Identify". |
| `sub_concepts` | string[] | Exactly the IDs of concepts whose `parent_id` is this concept's `id`. |
| `related_concepts` | string[] | IDs of other existing concepts. Links must be symmetric. |
| `tags` | string[] | At least one. No duplicates. |

Example:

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
  "related_concepts": ["prog.strings"],
  "tags": ["collections", "indexing"]
}
```

## ID and naming rules

- IDs match `^prog(\.[a-z0-9]+(-[a-z0-9]+)*)+$`. Slugs and categories match `^[a-z0-9]+(-[a-z0-9]+)*$`.
- An ID is derived from the concept's name and its place in the conceptual hierarchy. It is never a sequence number or based on directory order.
- IDs contain no programming language name. Features found only in some languages are described as general mechanisms (for example `prog.concurrency.lightweight-threads` instead of goroutines).
- IDs are stable. Editing `name`, `description`, `learning_objectives`, `tags` or `category` does not change the `id`.

## Relationships

- **Parent/child**: `parent_id` and `sub_concepts` are kept in agreement. The hierarchy has no cycles.
- **Prerequisites**: explicit and acyclic. A parent is a prerequisite only when it must be understood first. A concept's level is never lower than the level of any of its prerequisites.
- **Related concepts**: symmetric. If A lists B, B lists A. Concepts that belong to several subject areas are linked this way and are not duplicated. Concurrency and parallelism are separate concepts that list each other.

## Validating

Run from `apps/server`:

```sh
make validate-catalogue                  # validates data/programming
make validate-catalogue path=<dir>       # validates another catalogue root
```

The validator exits 0 when there are no errors, 1 when there are errors or the root is missing or empty, and 2 on usage errors. Errors print one per line after the summary, ordered by file path. Output is identical across runs on an unchanged catalogue.

The Go tests in `catalogue/` also check the delivered catalogue and the required-concept list in `catalogue/testdata/required_ids.txt`:

```sh
go test ./catalogue/...
```

## Summary report

Output of `make validate-catalogue` on the delivered catalogue:

```
Total concepts: 391
Basic: 103
Intermediate: 138
Advanced: 150
Concepts with sub-concepts: 43
Concepts with prerequisites: 368
Errors: 0
```

| Measure | Count |
|---|---|
| Total concepts | 391 |
| Basic | 103 |
| Intermediate | 138 |
| Advanced | 150 |
| Concepts with sub-concepts | 43 |
| Concepts with at least one prerequisite | 368 |
| Validation errors | 0 |

Regenerate these numbers after any catalogue change.
