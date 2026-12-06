# Requirements Document

## Introduction

The programming concept catalogue under `apps/server/data/programming` holds 391 language-independent concepts, one `concept.json` per directory. This feature adds two files beside every `concept.json`: `comparison.json` and `snippets.json`.

`comparison.json` holds a complete cross-language matrix for the concept. For every ordered pair of different tutor-enabled languages it records how the source language's construct for the concept relates to the target language's construct, with similarity scores along seven dimensions, an overall score, a relationship class and a learning action. `snippets.json` holds a short code example of the concept in each tutor-enabled language. Together they let the learning platform decide which concepts a learner can skip, adapt, review or learn as new.

Decisions recorded from clarification:

- Tutor-enabled languages are the entries in `apps/server/data/lang/skills.json` with `can_tutor: true` and `type: "language"`. Frameworks, libraries, databases and methodologies are excluded.
- The catalogue has no per-language concepts, so both sources and targets in a comparison are language-qualified construct identifiers (for example `javascript.arrays` and `go.slices`) defined in a language construct registry created by this feature.
- The comparison matrix is complete: every ordered pair of distinct tutor-enabled languages is present in every Comparison_File, in both directions, because similarity is not necessarily symmetrical.
- Comparison scores describe relationships between constructs only. Learner knowledge is never an input.

## Glossary

- **Catalogue**: The set of `concept.json` files under `apps/server/data/programming`.
- **Concept**: One language-independent entry in the Catalogue, identified by an `id` such as `prog.arrays`.
- **Concept_Directory**: The directory that contains a Concept's `concept.json`.
- **Tutor_Language**: A skill in `apps/server/data/lang/skills.json` with `can_tutor: true` and `type: "language"`.
- **Language_Key**: The lowercase identifier of a Tutor_Language used as a JSON key and as the prefix of Construct_IDs. The mapping is fixed: SQL to `sql`, JavaScript to `javascript`, Python to `python`, TypeScript to `typescript`, Node.js to `nodejs`, Java to `java`, PHP to `php`, CSS to `css`, C# to `csharp`, HTML to `html`, C++ to `cpp`, Dart to `dart`, Golang to `go`, Bash to `bash`, Kotlin to `kotlin`.
- **Construct**: A language feature, type or mechanism that a Tutor_Language provides, for example Go slices.
- **Construct_ID**: A string of the form `<language_key>.<construct-slug>`, where the construct slug is lowercase kebab-case, for example `go.slices`.
- **Construct_Registry**: The file `apps/server/data/lang/constructs.json`, which lists every valid Construct_ID per Language_Key with a name and a one-sentence description.
- **Comparison_File**: The file `comparison.json` in a Concept_Directory.
- **Snippets_File**: The file `snippets.json` in a Concept_Directory.
- **Source_Language**: The Language_Key at the first level of a Comparison_File.
- **Target_Language**: The Language_Key at the second level of a Comparison_File, always different from its Source_Language.
- **Mapping**: One object in a Comparison_File that compares one source Construct_ID with one target Construct_ID, or records that no counterpart exists.
- **Empty_Mapping**: A Mapping with `target` set to `null`, `relationship` `none`, `learning_action` `new`, all seven Dimension_Scores `0.0` and `overall_similarity` `0.0`.
- **Dimension**: One of `purpose`, `syntax`, `semantics`, `behaviour`, `memory`, `type_system`, `runtime`.
- **Dimension_Score**: A number from 0.0 to 1.0 inclusive, assigned to one Dimension of a Mapping.
- **Overall_Similarity**: The number from 0.0 to 1.0 that the Generator derives from a Mapping's seven Dimension_Scores using the Weighting_Formula.
- **Weighting_Formula**: The arithmetic mean of the seven Dimension_Scores, rounded to two decimal places.
- **Relationship**: One of `equivalent`, `similar`, `partial`, `different`, `none`.
- **Learning_Action**: One of `ignore`, `adapt`, `adapt_and_fill_gaps`, `new`, `review`.
- **Generator**: The tooling and procedure that produces the Comparison_Files, Snippets_Files and Construct_Registry.
- **Validator**: The Go command that checks the Comparison_Files, Snippets_Files and Construct_Registry against these requirements.
- **Skills_File**: `apps/server/data/lang/skills.json`.

## Requirements

### Requirement 1: File layout and preservation

**User Story:** As a catalogue maintainer, I want the new files next to each concept, so that the existing hierarchy and files stay untouched.

#### Acceptance Criteria

1. THE Generator SHALL write one Comparison_File and one Snippets_File into every Concept_Directory in the Catalogue.
2. THE Generator SHALL name the files `comparison.json` and `snippets.json` exactly.
3. THE Generator SHALL leave every existing `concept.json` byte-for-byte unchanged.
4. THE Generator SHALL leave every existing file and directory in the Catalogue at its current path.
5. THE Generator SHALL create no central `similarity` or `snippets` directory.
6. THE Generator SHALL write every JSON file as UTF-8 with two-space indentation and a trailing newline.

### Requirement 2: Tutor language selection

**User Story:** As a catalogue maintainer, I want the language set derived from the skills file, so that the output follows the platform's tutoring scope.

#### Acceptance Criteria

1. THE Generator SHALL read the Tutor_Language set from the Skills_File.
2. THE Generator SHALL include a skill only when its `can_tutor` is `true` and its `type` is `"language"`.
3. THE Generator SHALL use the Language_Key defined in the Glossary as the key for each Tutor_Language.
4. IF a Tutor_Language in the Skills_File has no Language_Key defined in the Glossary, THEN THE Validator SHALL report an error naming that skill.
5. THE Generator SHALL evaluate every Tutor_Language for every Concept.

### Requirement 3: Construct registry

**User Story:** As a catalogue maintainer, I want a registry of valid language constructs, so that comparison targets are real, consistent and checkable.

#### Acceptance Criteria

1. THE Generator SHALL create the Construct_Registry at `apps/server/data/lang/constructs.json`.
2. THE Construct_Registry SHALL contain, for each Tutor_Language, a list of Constructs with `id`, `name` and `description` fields.
3. THE Construct_Registry SHALL contain only Constructs that exist in the stated language.
4. THE Construct_Registry SHALL use Construct_IDs whose prefix equals the Language_Key of the list that contains them.
5. IF two Constructs share a Construct_ID, THEN THE Validator SHALL report a duplicate-construct error.
6. THE Generator SHALL keep each Construct description to one sentence of at most 200 characters.

### Requirement 4: Cross-language comparison matrix

**User Story:** As a platform developer, I want a complete, predictable comparison matrix, so that the platform can look up any language pair without special cases and reuse the data for every learner.

#### Acceptance Criteria

1. THE Comparison_File SHALL be a JSON object with the structure `source_language -> target_language -> array of Mapping`.
2. THE Comparison_File SHALL contain exactly one Source_Language key for every Tutor_Language.
3. THE Comparison_File SHALL contain, under each Source_Language, exactly one Target_Language key for every Tutor_Language other than the Source_Language.
4. THE Comparison_File SHALL NOT map a Language_Key to itself at any level.
5. THE Generator SHALL write the comparison for each ordered pair separately, so that `javascript -> go` and `go -> javascript` are independent entries with independently derived scores.
6. THE Generator SHALL write every Target_Language entry even WHEN no meaningful relationship exists, using an Empty_Mapping.
7. THE Comparison_File SHALL contain no Language_Key outside the Tutor_Language set.
8. THE Generator SHALL write each Target_Language value as an array so that one Concept can map to several target Constructs.
9. THE Comparison_File SHALL give each Mapping the fields `source`, `target`, `scores`, `overall_similarity`, `relationship` and `learning_action`, plus the optional `relationship_note`, and no other fields.
10. THE Comparison_File SHALL give each `scores` object exactly the seven Dimension keys.
11. THE Generator SHALL apply the same Dimensions, Weighting_Formula, Relationship rules and Learning_Action rules to every Mapping in every Comparison_File.

Example (illustrative, with scores abbreviated for JavaScript to C# and Go and the remaining pairs elided):

```json
{
  "javascript": {
    "csharp": [
      {
        "source": "javascript.arrays",
        "target": "csharp.arrays",
        "scores": { "purpose": 1.0, "syntax": 0.5, "semantics": 0.8, "behaviour": 0.7, "memory": 0.4, "type_system": 0.5, "runtime": 0.6 },
        "overall_similarity": 0.64,
        "relationship": "partial",
        "learning_action": "adapt_and_fill_gaps"
      }
    ],
    "go": [
      {
        "source": "javascript.arrays",
        "target": "go.slices",
        "scores": { "purpose": 1.0, "syntax": 0.5, "semantics": 0.8, "behaviour": 0.7, "memory": 0.4, "type_system": 0.5, "runtime": 0.6 },
        "overall_similarity": 0.64,
        "relationship": "partial",
        "learning_action": "adapt_and_fill_gaps"
      },
      {
        "source": "javascript.arrays",
        "target": "go.arrays",
        "scores": { "purpose": 0.8, "syntax": 0.4, "semantics": 0.5, "behaviour": 0.4, "memory": 0.3, "type_system": 0.4, "runtime": 0.5 },
        "overall_similarity": 0.47,
        "relationship": "partial",
        "learning_action": "adapt_and_fill_gaps"
      }
    ]
  },
  "go": {
    "javascript": [
      {
        "source": "go.slices",
        "target": "javascript.arrays",
        "scores": { "purpose": 1.0, "syntax": 0.5, "semantics": 0.7, "behaviour": 0.7, "memory": 0.4, "type_system": 0.4, "runtime": 0.6 },
        "overall_similarity": 0.61,
        "relationship": "partial",
        "learning_action": "adapt_and_fill_gaps"
      }
    ],
    "csharp": [
      {
        "source": "go.goroutines",
        "target": null,
        "scores": { "purpose": 0.0, "syntax": 0.0, "semantics": 0.0, "behaviour": 0.0, "memory": 0.0, "type_system": 0.0, "runtime": 0.0 },
        "overall_similarity": 0.0,
        "relationship": "none",
        "learning_action": "new"
      }
    ]
  }
}
```

### Requirement 5: Mapping identifiers

**User Story:** As a platform developer, I want mapping identifiers that resolve, so that every reference can be followed and none is invented.

#### Acceptance Criteria

1. THE Generator SHALL set each Mapping `source` to a Construct_ID from the Construct_Registry whose prefix equals the Source_Language.
2. WHERE the Source_Language has no Construct related to the Concept, THE Generator SHALL set `source` to `null`.
3. THE Generator SHALL set each non-null Mapping `target` to a Construct_ID from the Construct_Registry whose prefix equals the Target_Language.
4. THE Generator SHALL set `target` to `null` only in an Empty_Mapping.
5. THE Generator SHALL NOT invent a Construct_ID and SHALL NOT write a target Construct_ID that is absent from the Construct_Registry.
6. IF a Target_Language array contains two Mappings with the same `source` and `target`, THEN THE Validator SHALL report a duplicate-mapping error.
7. THE Validator SHALL report an error WHEN a Target_Language array contains an Empty_Mapping together with any other Mapping.

### Requirement 6: Mapping selection

**User Story:** As a learner platform owner, I want only meaningful mappings, so that the data is accurate and unrelated constructs are never forced together.

#### Acceptance Criteria

1. THE Generator SHALL select each Mapping by comparing the meaning of the source Construct and the target Construct and not by comparing names.
2. WHERE several target Constructs in one Target_Language correspond to the Concept, THE Generator SHALL write one Mapping for each such Construct in that Target_Language array.
3. WHERE several source Constructs in one Source_Language correspond to the Concept, THE Generator SHALL write Mappings for each such source Construct against the related target Constructs.
4. WHERE one Construct relates to several Concepts, THE Generator SHALL write a Mapping involving that Construct in each of those Concepts' Comparison_Files.
5. WHERE the Target_Language has no meaningful counterpart for the Concept, THE Generator SHALL write exactly one Empty_Mapping for that pair.
6. THE Generator SHALL NOT force an unrelated Construct into a Mapping to avoid an Empty_Mapping.
7. THE Generator SHALL NOT write a placeholder Mapping with invented scores.

### Requirement 7: Dimension scoring

**User Story:** As a platform developer, I want per-dimension scores, so that I can see why two constructs are alike or different.

#### Acceptance Criteria

1. THE Generator SHALL assign each Mapping a Dimension_Score for `purpose`, `syntax`, `semantics`, `behaviour`, `memory`, `type_system` and `runtime`.
2. THE Validator SHALL report an error for any Dimension_Score below 0.0 or above 1.0.
3. THE Validator SHALL report an error for any Dimension_Score that is not a number.
4. THE Generator SHALL write each Dimension_Score with at most two decimal places.
5. THE Generator SHALL derive Dimension_Scores from the Concept and the Construct only and not from any learner data.
6. THE Generator SHALL NOT assume that equivalent Concepts share syntax or implementation, and SHALL score `syntax` and `runtime` separately from `purpose`.

### Requirement 8: Overall similarity

**User Story:** As a platform developer, I want one consistent overall score, so that mappings can be ranked and classified.

#### Acceptance Criteria

1. THE Generator SHALL compute each Overall_Similarity with the Weighting_Formula.
2. THE Validator SHALL report an error WHEN a Mapping's `overall_similarity` differs from the Weighting_Formula applied to its `scores` by more than 0.005.
3. THE Validator SHALL report an error for an `overall_similarity` below 0.0 or above 1.0.
4. THE Generator SHALL set `overall_similarity` to `0.0` for every Empty_Mapping.

### Requirement 9: Relationship and learning action

**User Story:** As a learner platform owner, I want a relationship class and learning action per mapping, so that the platform can decide what to skip, adapt or teach.

#### Acceptance Criteria

1. THE Generator SHALL set each Mapping `relationship` to one of the five Relationship values.
2. THE Generator SHALL set each Mapping `learning_action` to one of the five Learning_Action values.
3. THE Generator SHALL assign a Relationship from the Overall_Similarity using these suggested ranges: `equivalent` from 0.90 to 1.00, `similar` from 0.70 to 0.89, `partial` from 0.40 to 0.69, `different` from 0.10 to 0.39 and `none` from 0.00 to 0.09.
4. WHERE semantic or behavioural differences make the suggested range misleading, THE Generator SHALL assign the Relationship that better reflects the difference.
5. WHEN the Generator assigns a Relationship outside the suggested range, THE Generator SHALL set the Mapping `relationship_note` field to one sentence that gives the reason.
6. THE Generator SHALL set `learning_action` to `ignore` for `equivalent`, `adapt` for `similar`, `adapt_and_fill_gaps` for `partial`, and `new` for `none`.
7. THE Generator SHALL set `learning_action` to `review` for a `different` Mapping WHERE the target Construct shares its purpose with the Concept, and to `new` otherwise.
8. THE Validator SHALL report a warning WHEN a Mapping's Relationship is outside the suggested range and has no `relationship_note`.
9. THE Validator SHALL report an error for any `relationship` or `learning_action` value outside the defined enums.
10. THE Validator SHALL report an error WHEN a `learning_action` does not follow from the Mapping's `relationship` by criteria 9.6 and 9.7.
11. THE Validator SHALL report an error WHEN a Mapping has `relationship` `none` and its `target` is not `null`, or `target` is `null` and `relationship` is not `none`.
12. THE Validator SHALL report an error WHEN a Mapping has `relationship` `none` and its `learning_action` is not `new` or its `overall_similarity` is not `0.0`.

### Requirement 10: Snippets file structure

**User Story:** As a platform developer, I want a predictable snippets structure, so that I can display examples side by side.

#### Acceptance Criteria

1. THE Snippets_File SHALL be a JSON object whose keys are Language_Keys.
2. THE Snippets_File SHALL map each key to an object with the fields `language`, `code` and `description` and no other fields.
3. THE Snippets_File SHALL set `language` equal to the enclosing key.
4. THE Snippets_File SHALL store `code` as a non-empty JSON string with newlines escaped as `\n`.
5. THE Snippets_File SHALL store `description` as a non-empty string of one or two sentences that explains any important difference from other languages.
6. THE Snippets_File SHALL contain no Language_Key outside the Tutor_Language set.

### Requirement 11: Snippet content

**User Story:** As a learner, I want correct, idiomatic examples, so that I can run them and trust them.

#### Acceptance Criteria

1. THE Generator SHALL write for each snippet a short example that demonstrates the Concept in that language.
2. THE Generator SHALL write each snippet in the idiomatic style of its language.
3. THE Generator SHALL write each snippet so that it is valid for its language and, WHERE the language supports running a file, executable together with the imports or declarations it needs.
4. THE Generator SHALL use the same example scenario across languages for a Concept WHERE the languages can express it.
5. THE Generator SHALL include a code comment only WHERE the comment aids understanding.
6. WHERE a Tutor_Language cannot express the Concept, THE Generator SHALL omit that Language_Key from the Snippets_File.
7. THE Generator SHALL write no fabricated snippet that does not demonstrate the Concept.
8. THE Generator SHALL write no snippet that includes secrets, network calls to external hosts or destructive file operations.

### Requirement 12: Coverage validation

**User Story:** As a catalogue maintainer, I want an automated completeness check, so that gaps are caught before data reaches the platform.

#### Acceptance Criteria

1. THE Validator SHALL report an error for any Concept_Directory that lacks a Comparison_File or a Snippets_File.
2. THE Validator SHALL report an error for any Comparison_File or Snippets_File that is not valid JSON.
3. THE Validator SHALL report an error WHEN a Mapping `source` or non-null `target` is absent from the Construct_Registry or has a prefix that differs from its Source_Language or Target_Language key.
4. THE Validator SHALL report an error WHEN a Comparison_File lacks any Source_Language/Target_Language pair required by Requirement 4, contains a pair whose two keys are equal, or contains an empty Target_Language array.
5. THE Validator SHALL report an error WHEN a Mapping or snippet object contains a field outside the defined schema, except the optional `relationship_note`.
6. THE Validator SHALL report every error found in a run and not stop at the first.
7. WHEN the Validator finds no errors, THE Validator SHALL exit with status 0, and otherwise THE Validator SHALL exit with a non-zero status.
8. THE Validator SHALL be runnable through the existing `make validate-catalogue` workflow or an equivalent Makefile target.

### Requirement 13: Language coverage review

**User Story:** As a catalogue maintainer, I want evidence that every tutor language was considered, so that omissions are deliberate.

#### Acceptance Criteria

1. THE Generator SHALL produce a coverage report that lists, per Language_Key, the number of Concepts where it is a Source_Language with at least one non-null `source`, the number where it is a Target_Language with at least one non-null `target`, and the number with a snippet.
2. IF a Tutor_Language has no non-null `source`, no non-null `target` and no snippet in any Concept, THEN THE Validator SHALL report an error naming that language.
3. THE Validator SHALL report a warning for any Concept whose Comparison_File contains only Empty_Mappings.

### Requirement 14: Catalogue documentation

**User Story:** As a contributor, I want the schema documented, so that I can add or maintain concepts correctly.

#### Acceptance Criteria

1. THE Generator SHALL update `apps/server/data/programming/README.md` with the `comparison.json` and `snippets.json` schemas.
2. THE Generator SHALL document the Weighting_Formula, the Relationship ranges, the Learning_Action rules and the Language_Key mapping in that README.
3. THE Generator SHALL document the Construct_Registry format in that README.
