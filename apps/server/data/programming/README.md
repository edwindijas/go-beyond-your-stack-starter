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

Every file has exactly these fields (the 12 original fields plus `supported` and `learning_order`). While the data is being backfilled, a missing `supported` defaults to `["*"]` and a missing `learning_order` is reported, both as warnings. Unknown fields are errors.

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
  "tags": ["collections", "indexing"],
  "supported": ["*"],
  "learning_order": 10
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

## Skill catalogues
Concepts specific to one skill live beside the programming catalogue, with the same schema:
```
data/lang/<language_slug>/<level>/<slug>/concept.json
```
- The directory name equals the `language_slug` of a skill in `data/lang/skills.json`. A folder that matches no skill, or holds no `concept.json`, is an error. A skill with no folder is skipped.
- IDs start with the skill slug (for example `react.components`) instead of `prog.`. IDs are unique across all catalogues.
- A skill concept may list `prog.` concepts in `prerequisites` and `related_concepts`. A programming concept never references a skill concept, and a skill concept never references another skill's concept.
- Skill concepts carry their own slug (or a descendant skill's slug) in `supported`. Comparison and snippets files stay in the programming catalogue only.

## Validating
Run from `apps/server`:
```sh
make validate-catalogue                       # all catalogues under data/
make validate-catalogue path=<dir>            # one catalogue root
make validate-catalogue path=data/lang/react  # one skill catalogue
```
- With no path the command validates `data/programming` and every skill catalogue. It prints the programming report first, unchanged, then a `Skill catalogue: <slug>` section for each skill with its own counts, then a `Cross-catalogue issues:` section for discovery and cross-catalogue problems, sorted by path. Output is identical across runs on unchanged data.
- With a path it validates that root only. When the path's parent directory is named `lang`, it is treated as a skill catalogue and its `prog.` references resolve against the programming catalogue beside it.
- Exit codes: 0 when there are no errors, 1 when there are errors or a root is missing or empty, 2 on usage errors. Errors print one per line after the counts, ordered by file path.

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

## Comparison and snippets files

Every concept directory also holds two generated files beside `concept.json`:

```
data/programming/<level>/<slug>/concept.json
data/programming/<level>/<slug>/comparison.json
data/programming/<level>/<slug>/snippets.json
```

All JSON files are UTF-8 with two-space indentation and a trailing newline. `concept.json` is never changed by the generation. There is no central `similarity` or `snippets` directory. The tutor languages are the entries in `data/lang/skills.json` with `can_tutor: true` and `type: "language"`.

## comparison.json schema

A `comparison.json` is a complete matrix of the form `source_language -> target_language -> array of Mapping`.

- There is exactly one source key per tutor language and, under each source, exactly one target key for every other tutor language. A language never maps to itself, and no key lies outside the tutor set.
- `javascript -> go` and `go -> javascript` are independent entries with independently derived scores.
- Each target value is an array, so one concept can map to several target constructs.
- Where the target language has no meaningful counterpart, the array holds exactly one Empty_Mapping. An Empty_Mapping never appears together with another mapping.
- Two mappings in one array must not share the same `source` and `target`.

Each Mapping has these fields and no others:

| Field | Type | Rules |
|---|---|---|
| `source` | string or `null` | A Construct_ID from the registry whose prefix is the source language key. `null` when the source language has no construct for the concept. |
| `target` | string or `null` | A Construct_ID from the registry whose prefix is the target language key. `null` only in an Empty_Mapping. |
| `scores` | object | Exactly the seven keys `purpose`, `syntax`, `semantics`, `behaviour`, `memory`, `type_system`, `runtime`. Each is a number from 0.0 to 1.0 with at most two decimals. |
| `overall_similarity` | number | From 0.0 to 1.0. Must match the Weighting_Formula within 0.005. |
| `relationship` | string | `equivalent`, `similar`, `partial`, `different` or `none`. |
| `learning_action` | string | `ignore`, `adapt`, `adapt_and_fill_gaps`, `new` or `review`. |
| `relationship_note` | string, optional | One sentence giving the reason when `relationship` is outside the suggested range. |

An Empty_Mapping has `target: null`, `relationship: "none"`, `learning_action: "new"`, all seven scores `0.0` and `overall_similarity: 0.0`.

Example (the other pairs are omitted here, but a real file contains all of them):

```json
{
  "javascript": {
    "go": [
      {
        "source": "javascript.arrays",
        "target": "go.slices",
        "scores": { "purpose": 1.0, "syntax": 0.5, "semantics": 0.8, "behaviour": 0.7, "memory": 0.4, "type_system": 0.5, "runtime": 0.6 },
        "overall_similarity": 0.64,
        "relationship": "partial",
        "learning_action": "adapt_and_fill_gaps"
      }
    ]
  }
}
```

Scores describe the relationship between constructs only. Learner knowledge is never an input. Equivalent concepts are not assumed to share syntax or implementation, so `syntax` and `runtime` are scored separately from `purpose`. Mappings are chosen by comparing meaning, not names, and unrelated constructs are never forced into a mapping to avoid an Empty_Mapping.

## snippets.json schema

A `snippets.json` is an object whose keys are language keys. Each value has exactly these fields:

| Field | Type | Rules |
|---|---|---|
| `language` | string | Equal to the enclosing key. |
| `code` | string | Non-empty. Newlines are escaped as `\n`. |
| `description` | string | Non-empty. One or two sentences that explain any important difference from other languages. |

No key may lie outside the tutor set. A language that cannot express the concept is omitted, so not every language needs an entry.

```json
{
  "go": {
    "language": "go",
    "code": "nums := []int{1, 2, 3}\nnums = append(nums, 4)",
    "description": "A slice grows with append, which may allocate a new backing array."
  }
}
```

## Snippet authoring guidance

- Write a short example that demonstrates the concept in that language.
- Use the idiomatic style of the language.
- The snippet must be valid for its language. Where the language can run a file, include the imports or declarations needed to run it.
- Use the same example scenario across languages for a concept wherever the languages can express it.
- Add a code comment only where it aids understanding.
- If a language cannot express the concept, omit its key. Never write a fabricated snippet that does not demonstrate the concept.
- A snippet must not contain secrets, network calls to external hosts, or destructive file operations.

## task.json schema
Every concept directory also holds an optional practice task beside `snippets.json`. The task holds no copy of the answer. It points to the snippets in `snippets.json`, which stay the single source of truth. Whether a user completed a task is user state and is never stored in the catalogue.
| Field | Type | Rules |
|---|---|---|
| `concept_id` | string | ID of the concept in the same directory. |
| `title` | string | `Practise: <concept name>`. |
| `type` | string | `code-writing`. |
| `optional` | boolean | Always `true`. A user may skip the task. |
| `difficulty` | string | `beginner`, `intermediate` or `advanced`, from the concept level. |
| `estimated_minutes` | number | 10, 20 or 35, from the concept level. |
| `description` | string | What the task is for and when to mark it complete. |
| `question` | string | The prompt shown to the user. |
| `expected_outcome` | string | What a correct solution does, from the first sentence of the reference snippet description. |
| `hints` | string[] | The concept description, then one goal per learning objective. |
| `tags` | string[] | Copied from the concept. |
| `answer` | object | `source` (`snippets.json`), `reference_language`, and `languages`, the keys in `snippets.json` that answer the task. |

### `multiple_choice`
`task.json` also holds a `multiple_choice` array with one question per language key in the concept's `snippets.json`. Each question has exactly one correct option and seven wrong options.
| Field | Type | Rules |
|---|---|---|
| `language` | string | The skill the question tests. |
| `question` | string | Asks for the snippet in that language that demonstrates the concept. |
| `options` | object[] | Eight items with ids `a` to `h`. Each has `id` and `source`, a `{concept_id, language}` pointer to a snippet in that concept's `snippets.json`. No code is copied. |
| `correct_option_id` | string | The option whose `source` is this concept in `language`. |
Wrong options come first from the same concept in other languages. When the concept has fewer than eight languages, the rest come from other concepts in the same language, preferring the same level. Options with identical code to the correct one are never used. Option order is shuffled by a seed derived from the concept and language, so regenerating gives the same file.

## Weighting_Formula

`overall_similarity` is the arithmetic mean of the seven dimension scores, rounded to two decimal places:

```
overall_similarity = round((purpose + syntax + semantics + behaviour + memory + type_system + runtime) / 7, 2)
```

The validator reports an error when the stated value differs from this by more than 0.005. An Empty_Mapping has `overall_similarity` `0.0`. The `normalise-comparisons` command re-derives this value from `scores`.

## Relationship ranges

The relationship is assigned from `overall_similarity` using these suggested ranges:

| Relationship | Overall similarity |
|---|---|
| `equivalent` | 0.90 to 1.00 |
| `similar` | 0.70 to 0.89 |
| `partial` | 0.40 to 0.69 |
| `different` | 0.10 to 0.39 |
| `none` | 0.00 to 0.09 |

When semantic or behavioural differences make the range misleading, assign the relationship that better reflects the difference and add a one-sentence `relationship_note`. The validator warns when a relationship is outside the range and has no note. A mapping has `relationship: "none"` exactly when `target` is `null`, and then `learning_action` is `new` and `overall_similarity` is `0.0`.

## Learning_Action rules

| Relationship | Learning action |
|---|---|
| `equivalent` | `ignore` |
| `similar` | `adapt` |
| `partial` | `adapt_and_fill_gaps` |
| `different` | `review` when the target construct shares its purpose with the concept, otherwise `new` |
| `none` | `new` |

The validator reports an error when `learning_action` does not follow from `relationship` by this table.

## Language_Key table

| Skill name | Language_Key |
|---|---|
| SQL | `sql` |
| JavaScript | `javascript` |
| Python | `python` |
| TypeScript | `typescript` |
| Node.js | `nodejs` |
| Java | `java` |
| PHP | `php` |
| CSS | `css` |
| C# | `csharp` |
| HTML | `html` |
| C++ | `cpp` |
| Dart | `dart` |
| Golang | `go` |
| Bash | `bash` |
| Kotlin | `kotlin` |

A tutor language with no key in this table is a validation error.

## Construct registry format

`data/lang/constructs.json` lists every valid construct per language key:

```json
{
  "go": [
    { "id": "go.slices", "name": "Slices", "description": "A dynamically sized view over an underlying array." }
  ]
}
```

- Each construct has `id`, `name` and `description`.
- `id` is `<language_key>.<construct-slug>` with a lowercase kebab-case slug, and its prefix equals the key of the list that holds it.
- Construct IDs are unique. A duplicate is an error.
- `description` is one sentence of at most 200 characters.
- Only constructs that exist in the stated language belong in the registry. Mapping `source` and `target` values must come from it. Never invent an ID.
