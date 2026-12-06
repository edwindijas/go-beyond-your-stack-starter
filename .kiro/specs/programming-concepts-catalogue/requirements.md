# Requirements Document

## Introduction

This feature delivers a language-independent catalogue of programming concepts, stored as one `concept.json` file per concept in a directory tree grouped by level (`basic`, `intermediate`, `advanced`). The catalogue is the data foundation for a learning platform that later builds learner skill profiles, cross-language competency maps, skill gap analyses and personalised learning paths. This feature covers only the catalogue data and a Validator that checks it. It excludes lesson content, language-specific mappings and any AI dependency.

Assumptions made for this spec:

- The catalogue root is `apps/server/data/programming/`, next to the existing `apps/server/data/lang/` data.
- The Validator is a command-line program written in Go, placed under `apps/server/cmd/`, consistent with the existing `cmd/seed` and `cmd/server` programs.
- Directory layout is `programming/<level>/<slug>/concept.json`. Sub-concepts are stored as sibling directories under the same level, and hierarchy is expressed only through `parent_id` and `sub_concepts`.

## Glossary

- **Catalogue**: The full set of Concept_Files under the Catalogue_Root.
- **Catalogue_Root**: The directory `apps/server/data/programming/`.
- **Concept**: A single programming idea a learner needs to understand, independent of any programming language.
- **Concept_File**: A `concept.json` file that describes exactly one Concept.
- **Concept_ID**: The unique string identifier of a Concept, formatted as `prog.` followed by one or more dot-separated slug segments (for example `prog.arrays` or `prog.oop.classes`).
- **Slug**: A lowercase kebab-case string made of letters, digits and single hyphens, used as the final segment of a Concept_ID and as the Concept directory name.
- **Level**: One of `basic`, `intermediate` or `advanced`.
- **Category**: A lowercase kebab-case string naming the subject area of a Concept (for example `data-structures`).
- **Parent_Concept**: The Concept referenced by another Concept's `parent_id`.
- **Root_Concept**: A Concept whose `parent_id` is `null`.
- **Prerequisite_Graph**: The directed graph whose edges run from each Concept to every Concept listed in its `prerequisites`.
- **Hierarchy_Graph**: The directed graph whose edges run from each Concept to its `parent_id`.
- **Validator**: The command-line program that checks the Catalogue and prints a Summary_Report.
- **Summary_Report**: The Validator's output containing catalogue counts and validation errors.
- **Related_Concept**: A Concept referenced in `related_concepts` that is associated with another Concept but is not a prerequisite or a child.

## Requirements

### Requirement 1: Catalogue directory structure

**User Story:** As a curriculum maintainer, I want each concept stored in its own file inside a level-based directory tree, so that concepts can be edited, reviewed and versioned independently.

#### Acceptance Criteria

1. THE Catalogue SHALL store each Concept in exactly one Concept_File.
2. THE Catalogue SHALL place each Concept_File at the path `<Catalogue_Root>/<level>/<slug>/concept.json`, where `<level>` equals the Concept's `level` and `<slug>` equals the Concept's `slug`.
3. THE Catalogue SHALL contain a top-level directory for each of the Levels `basic`, `intermediate` and `advanced`.
4. THE Catalogue SHALL contain no Concept_File that describes more than one Concept.
5. THE Catalogue SHALL contain no Concept_File that has a directory name different from the Concept's `slug`.

### Requirement 2: Concept identification

**User Story:** As a platform developer, I want stable, unique, language-independent IDs, so that learner profiles and learning paths can reference concepts reliably over time.

#### Acceptance Criteria

1. THE Catalogue SHALL assign each Concept a Concept_ID that is unique across the whole Catalogue.
2. THE Catalogue SHALL format each Concept_ID as `prog.` followed by dot-separated Slug segments.
3. THE Catalogue SHALL derive each Concept_ID from the Concept's name and position in the conceptual hierarchy, and not from a sequence number or directory order.
4. THE Catalogue SHALL use Concept_IDs that contain no programming language name.
5. WHEN a Concept has a Parent_Concept, THE Catalogue SHALL set the Concept's `slug` to the last segment of its Concept_ID.

### Requirement 3: Concept metadata schema

**User Story:** As a platform developer, I want every concept to follow one schema with consistent field types, so that downstream services can parse the catalogue without special cases.

#### Acceptance Criteria

1. THE Catalogue SHALL include in each Concept_File the fields `id`, `name`, `slug`, `description`, `level`, `category`, `parent_id`, `prerequisites`, `learning_objectives`, `sub_concepts`, `related_concepts` and `tags`.
2. THE Catalogue SHALL store `id`, `name`, `slug`, `description`, `level` and `category` as non-empty strings.
3. THE Catalogue SHALL store `parent_id` as either a string or `null`.
4. THE Catalogue SHALL store `prerequisites`, `learning_objectives`, `sub_concepts`, `related_concepts` and `tags` as arrays of strings.
5. THE Catalogue SHALL include at least one entry in `learning_objectives` and at least one entry in `tags` for each Concept.
6. THE Catalogue SHALL store `level` as one of `basic`, `intermediate` or `advanced`.
7. THE Catalogue SHALL contain no Concept_File with fields beyond those listed in criterion 1.
8. THE Catalogue SHALL contain no programming-language-specific implementation, code sample or language-specific competency mapping in any Concept_File.

### Requirement 4: Hierarchy and relationships

**User Story:** As a learning-path designer, I want parent, prerequisite, child and related relationships, so that I can model both conceptual structure and learning order.

#### Acceptance Criteria

1. THE Catalogue SHALL set `parent_id` of each Root_Concept to `null`.
2. WHEN a Concept has a non-null `parent_id`, THE Catalogue SHALL set `parent_id` to the Concept_ID of an existing Concept.
3. THE Catalogue SHALL list in the `sub_concepts` of each Concept exactly the Concept_IDs of the Concepts whose `parent_id` equals that Concept's `id`.
4. THE Catalogue SHALL list in `prerequisites` only Concept_IDs of existing Concepts.
5. THE Catalogue SHALL list in `related_concepts` only Concept_IDs of existing Concepts other than the Concept itself.
6. THE Catalogue SHALL make each Related_Concept link symmetric, so that if Concept A lists Concept B in `related_concepts`, Concept B lists Concept A.
7. THE Catalogue SHALL give each Concept exactly one canonical Concept_File, and Concepts that belong to several subject areas SHALL be linked through `related_concepts` instead of being duplicated.
8. THE Catalogue SHALL define Concurrency and Parallelism as separate Concepts that list each other in `related_concepts`.
9. THE Catalogue SHALL list a Concept's Parent_Concept in `prerequisites` only when the parent must be understood first.
10. THE Catalogue SHALL set the `level` of each Concept to a Level no lower than the Level of every Concept in its `prerequisites`.

### Requirement 5: Basic level coverage

**User Story:** As a beginner learner, I want the foundational concepts of programming catalogued, so that my starting knowledge can be mapped and my gaps identified.

#### Acceptance Criteria

1. THE Catalogue SHALL contain a Concept at Level `basic` for each topic listed under Programming fundamentals, Variables and constants, Data types, Operators and expressions, Logic and control flow, Loops and iteration, Basic data structures, Functions, Input and output, and Basic problem-solving in the source task statement.
2. THE Catalogue SHALL represent Arrays, Strings, Objects, Variables, Loops, Boolean operations and Functions each as a separate Concept.
3. THE Catalogue SHALL represent each sub-topic that offers distinct learning value (for example array indexing, string interpolation, short-circuit evaluation and operator precedence) as its own Concept linked to its Parent_Concept.
4. THE Catalogue SHALL include foundational Concepts that the source task statement does not list but that learners need, including at minimum abstraction, decomposition, state, comments and documentation, and numeral systems and binary representation.

### Requirement 6: Intermediate level coverage

**User Story:** As a learner with basic skills, I want the application-development concepts catalogued, so that I can plan a path toward building real software.

#### Acceptance Criteria

1. THE Catalogue SHALL contain a Concept at Level `intermediate` for each topic listed under Advanced functions, Object-oriented programming, Data structures, Algorithms, Error handling, File handling, Modules and packages, Asynchronous programming, Databases, Networking and web development, and Testing in the source task statement.
2. THE Catalogue SHALL represent each sorting algorithm named in the source task statement (bubble, selection, insertion, merge and quick sort) as a separate Concept.
3. THE Catalogue SHALL represent each data structure named in the source task statement as a separate Concept.
4. THE Catalogue SHALL include foundational intermediate Concepts that the source task statement does not list, including at minimum version control, regular expressions, date and time handling, text encoding, and code readability and refactoring.

### Requirement 7: Advanced level coverage

**User Story:** As an experienced learner, I want systems and software-engineering concepts catalogued, so that advanced goals such as architecture or distributed systems can be mapped.

#### Acceptance Criteria

1. THE Catalogue SHALL contain a Concept at Level `advanced` for each topic listed under Advanced programming paradigms, Advanced data structures and algorithms, Memory management, Concurrency and parallelism, Advanced networking, Advanced API development, Software architecture and design, Distributed systems, Security, Performance and optimisation, and Development and deployment in the source task statement.
2. THE Catalogue SHALL represent each design pattern named in the source task statement (repository, factory, observer, strategy and adapter) as a separate Concept.
3. THE Catalogue SHALL represent each SOLID principle as a separate Concept linked to a SOLID principles Parent_Concept.
4. THE Catalogue SHALL include advanced Concepts that the source task statement does not list, including at minimum concurrency models, consistency models, idempotency, compilers and interpreters internals, and API contract design.

### Requirement 8: Language independence and content boundaries

**User Story:** As a platform developer, I want the catalogue to describe ideas rather than language features, so that it can be reused for any programming language.

#### Acceptance Criteria

1. THE Catalogue SHALL describe each Concept in terms that apply to more than one programming language.
2. WHERE a Concept is named after a feature that only some languages provide (for example goroutines, channels or promises), THE Catalogue SHALL describe the feature as a general mechanism and SHALL place it under a language-independent Parent_Concept.
3. THE Catalogue SHALL keep each `description` to a single sentence of at most 200 characters.
4. THE Catalogue SHALL keep each `learning_objectives` entry to a single sentence beginning with a verb such as "Understand", "Explain", "Describe" or "Identify".
5. THE Catalogue SHALL contain no lesson text, exercises or tutorials.

### Requirement 9: Validator checks

**User Story:** As a curriculum maintainer, I want an automated check of the catalogue, so that structural mistakes are caught before they reach the platform.

#### Acceptance Criteria

1. WHEN the Validator is run, THE Validator SHALL discover every `concept.json` file under the Catalogue_Root.
2. IF a Concept_File is not valid JSON, THEN THE Validator SHALL report an error that names the file and the parse failure.
3. IF a Concept_File lacks a required field or holds a field with the wrong type, THEN THE Validator SHALL report an error that names the file and the field.
4. IF a Concept_File contains a field not defined by the schema, THEN THE Validator SHALL report an error that names the file and the field.
5. IF two Concept_Files declare the same `id`, THEN THE Validator SHALL report an error that names the `id` and both files.
6. IF a `level` value is not `basic`, `intermediate` or `advanced`, THEN THE Validator SHALL report an error that names the file and the value.
7. IF a Concept_File's directory name differs from its `slug`, or its parent directory name differs from its `level`, THEN THE Validator SHALL report an error that names the file.
8. IF an `id` is not in the format `prog.` followed by dot-separated Slug segments, or its last segment differs from the `slug`, THEN THE Validator SHALL report an error that names the file and the `id`.
9. IF a non-null `parent_id`, a `prerequisites` entry, a `sub_concepts` entry or a `related_concepts` entry references a Concept_ID that does not exist, THEN THE Validator SHALL report an error that names the file, the field and the missing Concept_ID.
10. IF a Concept's `sub_concepts` differ from the set of Concepts whose `parent_id` equals that Concept's `id`, THEN THE Validator SHALL report an error that names the Concept and the differing Concept_IDs.
11. IF a Concept lists itself in `parent_id`, `prerequisites`, `sub_concepts` or `related_concepts`, THEN THE Validator SHALL report an error that names the file and the field.
12. IF the Prerequisite_Graph contains a cycle, THEN THE Validator SHALL report an error that lists the Concept_IDs in the cycle.
13. IF the Hierarchy_Graph contains a cycle, THEN THE Validator SHALL report an error that lists the Concept_IDs in the cycle.
14. IF a Concept's `level` is lower than the Level of any Concept in its `prerequisites`, THEN THE Validator SHALL report an error that names both Concepts.
15. IF a `related_concepts` link is not symmetric, THEN THE Validator SHALL report an error that names both Concepts.
16. IF a `prerequisites`, `sub_concepts`, `related_concepts` or `tags` array contains duplicate entries, THEN THE Validator SHALL report an error that names the file, the field and the duplicate entry.
17. WHEN the Validator finds one or more errors, THE Validator SHALL continue checking the remaining files and report all errors found.

### Requirement 10: Validator output and exit status

**User Story:** As a curriculum maintainer, I want a clear summary and a reliable exit status, so that I can read the catalogue's state and use the check in automation.

#### Acceptance Criteria

1. WHEN the Validator finishes, THE Validator SHALL print a Summary_Report containing the total number of Concepts, the number of Concepts per Level, the number of Concepts that have at least one entry in `sub_concepts`, the number of Concepts that have at least one prerequisite, and the number of validation errors.
2. WHEN the Validator finishes, THE Validator SHALL print each validation error on its own line, ordered by file path.
3. WHEN the Validator finds no validation errors, THE Validator SHALL exit with status code 0.
4. IF the Validator finds at least one validation error, THEN THE Validator SHALL exit with a non-zero status code.
5. IF the Catalogue_Root does not exist or contains no Concept_File, THEN THE Validator SHALL report an error and exit with a non-zero status code.
6. WHERE a catalogue path argument is supplied, THE Validator SHALL validate the Catalogue at that path instead of the default Catalogue_Root.
7. THE Validator SHALL produce identical output when run twice on an unchanged Catalogue.

### Requirement 11: Catalogue acceptance state

**User Story:** As a project owner, I want the delivered catalogue to pass its own validation, so that it is ready for the later integration work.

#### Acceptance Criteria

1. WHEN the Validator is run on the delivered Catalogue, THE Validator SHALL report zero validation errors.
2. THE Catalogue SHALL include a Summary_Report of the delivered state in the project documentation, listing the counts defined in Requirement 10, criterion 1.
3. THE Catalogue SHALL keep every Concept_ID unchanged when a Concept's `name`, `description`, `learning_objectives`, `tags` or `category` is edited.
