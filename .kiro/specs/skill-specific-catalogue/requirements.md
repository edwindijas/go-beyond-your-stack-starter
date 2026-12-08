# Requirements Document

## Introduction

The programming concepts catalogue (`apps/server/data/programming`) holds 391 general concepts. Some do not apply to every language or framework, and there is no place for concepts that belong to one skill, such as React or SQL. This feature adds two things:

1. A `supported` field and a `learning_order` field on every concept.
2. A skill-specific catalogue under `apps/server/data/lang/<skill>/`, with the same concept schema and the same three levels.

The skill gap analysis (`features/skill_gap`) then returns only the concepts that apply to the user, in a defined learning order.

Decisions agreed during clarification:

- The database stays the single source for the skill gap service. The seeder loads both catalogues into `programming_concepts`. The service does not read catalogue files at request time.
- The existing endpoint `GET /api/v1/learning-paths/gap-analysis` changes behaviour. `target_skill_id` becomes optional.
- `supported` holds skill slugs (`skills.language_slug`). The value `"*"` means the concept applies to every skill.
- A skill matches through its own slug and the slugs of its ancestors in `skills.parent_id`.
- Skills get slugs by adding `language_slug` to `data/lang/skills.json`. The slug is also the folder name under `data/lang/`.
- General and skill-specific concepts use one schema: the 12 existing fields plus `supported` and `learning_order`. Skill concept IDs use `<slug>.<name>`, and the `prog.` prefix is for general concepts only.
- `learning_order` is a tie-break. The final order is computed from level, dependencies and `learning_order`.
- The response includes all applicable concepts, including those the user already knows.
- A catalogue that fails validation makes the seed fail. `make validate-catalogue` checks all roots.

## Glossary

- **Programming_Catalogue**: The general catalogue in `data/programming/<level>/<slug>/concept.json`.
- **Skill_Catalogue**: The catalogue of one skill in `data/lang/<slug>/<level>/<concept-slug>/concept.json`.
- **Catalogue_Root**: The Programming_Catalogue, or one Skill_Catalogue.
- **Skill_Slug**: The `language_slug` of a skill in `skills.json`. It is unique among skills and matches `^[a-z0-9+#_-]+$`.
- **Skill_Chain**: A skill's own slug plus the slugs of all its ancestors that have one. For example, React.js has the chain `react`, `javascript`.
- **Universal**: A concept whose `supported` is exactly `["*"]`.
- **Applicable**: A concept is applicable to a set of slugs when it is Universal or its `supported` shares at least one slug with the set.
- **Concept_Order**: The sort defined in Requirement 6.
- **Gap_Analysis_Service**: The service in `features/skill_gap/services`.
- **Seeder**: `features/concepts/seeds`, run by `make seed`.
- **Validator**: The `catalogue` package and the `validate-catalogue` command.

## Requirements

### Requirement 1: Concept schema

**User Story:** As a catalogue author, I want every concept to say which skills it applies to and where it sits in the learning sequence, so that learning paths only contain relevant concepts.

#### Acceptance Criteria

1. THE Validator SHALL require `supported` in every `concept.json`. It SHALL be a non-empty array of strings without duplicates.
2. THE Validator SHALL require each `supported` entry to be `"*"` or a Skill_Slug that exists in `skills.json`.
3. IF `supported` contains `"*"` and any other entry, THEN THE Validator SHALL report an error.
4. THE Validator SHALL require `learning_order` in every `concept.json`. It SHALL be an integer of at least 1, and unique within its Catalogue_Root and level.
5. THE Validator SHALL keep rejecting unknown fields and missing required fields, with the existing messages.
6. THE Validator SHALL require the ID of a Skill_Catalogue concept to match `^<slug>(\.[a-z0-9]+(-[a-z0-9]+)*)+$`, where `<slug>` is the Skill_Catalogue folder name. The last ID segment SHALL equal the concept slug.
7. THE Validator SHALL require `supported` of a Skill_Catalogue concept to be non-Universal and to include the Skill_Catalogue's own slug.
8. THE Validator SHALL report an ID that appears twice across the Programming_Catalogue and all Skill_Catalogues.

### Requirement 2: Skill catalogue structure and discovery

**User Story:** As a catalogue author, I want one folder per skill, found automatically, so that adding a skill needs no code change.

#### Acceptance Criteria

1. THE Skill_Catalogue of a skill SHALL live in `data/lang/<slug>/<level>/<concept-slug>/concept.json`, where `<level>` is `basic`, `intermediate` or `advanced` and equals the concept's `level`.
2. THE discovery function SHALL read `data/lang/skills.json` and, for each skill that has a Skill_Slug, look for the directory `data/lang/<slug>/`.
3. IF the directory of a skill does not exist, THEN discovery SHALL skip that skill and report no issue.
4. IF a directory in `data/lang/` is not a Skill_Slug from `skills.json` and not on the reserved list (`snipets`), THEN THE Validator SHALL report an error.
5. IF a Skill_Catalogue directory exists but holds no `concept.json`, THEN THE Validator SHALL report an error.
6. THE discovery function SHALL NOT use a hard-coded list of skills.
7. THE Validator SHALL report two skills in `skills.json` that share a Skill_Slug.
8. THE change SHALL add `language_slug` to `data/lang/skills.json` for React.js (`react`) and SQL (`sql`), and keep all existing slugs unchanged.
9. THE Programming_Catalogue SHALL stay independently loadable. Loading it SHALL NOT read any Skill_Catalogue.

### Requirement 3: Cross-catalogue references

**User Story:** As a catalogue author, I want skill concepts to build on general concepts without copying them.

#### Acceptance Criteria

1. A concept's `parent_id`, `prerequisites` and `related_concepts` MAY reference a concept in its own Catalogue_Root.
2. A Skill_Catalogue concept MAY also reference a Programming_Catalogue concept in `prerequisites` and `related_concepts`. A Programming_Catalogue concept SHALL NOT reference a Skill_Catalogue concept.
3. A Skill_Catalogue concept SHALL NOT reference a concept in another Skill_Catalogue.
4. THE Validator SHALL report a reference to an ID that does not exist.
5. THE Validator SHALL keep the existing symmetry rule for `related_concepts` and the `sub_concepts` / `parent_id` agreement rule.
6. THE Validator SHALL report a prerequisite or parent P of concept C as an error when P is neither Universal nor covers every slug of C. P covers a slug when its `supported` contains that slug or one of its ancestors. This ensures a prerequisite is never filtered out when its dependent concept is included.
7. THE Validator SHALL keep the rule that a concept's level is never lower than the level of any prerequisite.

### Requirement 4: Skill gap service reads both catalogues

**User Story:** As a learner, I want my learning path to include only concepts that apply to my skills and my target.

#### Acceptance Criteria

1. THE Gap_Analysis_API SHALL accept an optional `target_skill_id`. A malformed value SHALL still return 422. An unknown skill SHALL still return 404.
2. WHEN `target_skill_id` is given, THE Gap_Analysis_Service SHALL return the concepts Applicable to the Skill_Chain of the target skill.
3. WHEN `target_skill_id` is absent and the user has at least one row in `user_skills`, THE Gap_Analysis_Service SHALL return the concepts Applicable to the union of the Skill_Chains of the user's skills. A user whose skills have no slug SHALL get the Universal concepts only.
4. WHEN `target_skill_id` is absent and the user has no rows in `user_skills`, THE Gap_Analysis_Service SHALL return every concept of every catalogue, and never an empty list because the user has no skills.
5. WHEN `target_skill_id` is given and the target skill has no Skill_Slug, THE Gap_Analysis_Service SHALL keep returning the existing "target has no language" error.
6. THE Gap_Analysis_Service SHALL return each concept at most once.
7. THE Gap_Analysis_Service SHALL read each user skill's `skill_level` from `user_skills`.
8. THE response SHALL add `catalogue`, `supported` and `learning_order` to each concept, and `target` SHALL be `null` when no target was given.
9. THE Gap_Analysis_Service SHALL NOT read catalogue files.

### Requirement 5: Status of a concept

**User Story:** As a learner, I want the concepts I already know to be marked, not hidden.

#### Acceptance Criteria

1. THE Gap_Analysis_Service SHALL keep the existing statuses `ignore`, `adapt_and_fill_gaps` and `new`, and SHALL keep the existing rules for a target skill (own target skill first, then the best mapping row).
2. FOR a non-Universal concept, THE Gap_Analysis_Service SHALL set the status to `ignore` when the user holds a skill whose Skill_Chain shares a slug with `supported` at a level at or above the concept level.
3. WHEN no target is given, THE Gap_Analysis_Service SHALL set the status of a Universal concept to `ignore` when the highest `skill_level` among the user's skills is at or above the concept level.
4. OTHERWISE a concept with no mapping candidate SHALL have the status `new`.
5. THE summary counts SHALL stay consistent with the returned concepts, as today.

### Requirement 6: Learning order

**User Story:** As a learner, I want prerequisites before the concepts that depend on them, across both catalogues.

#### Acceptance Criteria

1. THE Gap_Analysis_Service SHALL order the combined result with a topological sort over `parent_id` and `prerequisites` edges where both ends are in the result.
2. WHEN several concepts are ready at the same time, THE Gap_Analysis_Service SHALL pick the one with the smallest key `(level rank, catalogue rank, learning_order, id)`. Level rank is `basic`, `intermediate`, `advanced`. Catalogue rank is 0 for the Programming_Catalogue and 1 for any Skill_Catalogue.
3. THE order SHALL be the same for the same input, whatever the input order.
4. IF a dependency cycle reaches the service, THEN THE Gap_Analysis_Service SHALL still return all concepts, with the concepts in the cycle placed by the key in criterion 2, and SHALL log a warning. The Validator makes this case unreachable for a delivered catalogue.
5. THE backfill SHALL give existing concepts `learning_order` values in steps of 10, assigned per level in the order `(category, name, id)` after a topological sort. The existing relative order is kept except where a prerequisite requires otherwise.
6. THE `learning_order` value of a skill concept SHALL NOT need to be coordinated with the Programming_Catalogue values, because the catalogue rank and the dependency edges decide cross-catalogue order.

### Requirement 7: Validation and error handling

#### Acceptance Criteria

1. `make validate-catalogue` without `path` SHALL validate the Programming_Catalogue and every discovered Skill_Catalogue, then the cross-catalogue rules, and print one report. With `path=<dir>`, it SHALL validate that root only, as today.
2. THE report for the Programming_Catalogue SHALL keep its current format and numbers. Skill catalogues SHALL be printed in separate sections, one per skill.
3. THE Validator SHALL exit 0 with no errors, 1 with errors, and 2 on usage errors, as today.
4. THE Validator SHALL print issues ordered by path, and the output SHALL be identical across runs.
5. THE Seeder SHALL run the full validation before any database write. IF there is any error-severity issue in any catalogue, THEN THE Seeder SHALL write nothing and return one error that lists the first 20 issues.
6. WHEN `data/lang/` has no Skill_Catalogue, THE Seeder SHALL succeed with the Programming_Catalogue alone.
7. THE Seeder SHALL stay idempotent. A second run SHALL report no inserts and no updates.

### Requirement 8: Backward compatibility

#### Acceptance Criteria

1. ALL existing concept IDs SHALL stay unchanged.
2. THE Seeder and the database migration SHALL keep existing rows. The migration SHALL add `supported`, `learning_order` and `catalogue` columns with defaults so existing rows stay valid until the next seed.
3. THE loader SHALL treat a missing `supported` as `["*"]` and a missing `learning_order` as absent, each with a warning, until the backfill commit. The final commit SHALL make both required, as in Requirement 1.
4. ALL existing concepts SHALL be backfilled with `supported: ["*"]`. Narrowing individual concepts is separate content work. A review list SHALL be produced from `snippets.json` files that omit tutor languages.
5. THE existing API paths, status codes and the fields already in the response SHALL stay unchanged.
6. THE relaxed `programming_concepts` constraints SHALL still reject malformed codes.

### Requirement 9: Tests

#### Acceptance Criteria

1. Tests SHALL cover: loading the Programming_Catalogue; loading each Skill_Catalogue; discovery from `skills.json`; filtering by `supported`; combining catalogues; duplicate IDs; ordering; a user with several skills; a user with no skills; a user whose skills have no slug; missing and invalid skill catalogues; and the existing suites.
2. Property tests (`rapid`) SHALL cover filtering, no duplicates, and ordering invariants (Requirement 6).
3. Client tests SHALL live in `__tests__/` folders and use `fast-check` for properties.
4. `make lint`, `make test`, `make validate-catalogue`, `npm run lint`, `npm run typecheck` and `npm test` SHALL pass.
