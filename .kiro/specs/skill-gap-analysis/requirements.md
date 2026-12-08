# Requirements Document

## Introduction

The Skill Gap Analysis feature tells a signed-in user which programming concepts they must learn to reach a chosen Target_Skill. It compares the programming concepts catalogue with the user's existing skills and the stored similarity mappings between languages. Each concept is classified as `ignore`, `adapt_and_fill_gaps` or `new`, and the result is grouped by Basic, Intermediate and Advanced level.

The feature is read-only. It computes the analysis on every request and stores nothing. It does not create or change learning paths (`user_path`) or path tasks (`user_path_tasks`). A later feature will turn the result into a learning path, and manual "I know this" overrides will be made there.

Decisions agreed during clarification:

- Each user skill is linked to a mapping language through a new `skills.language_slug` column.
- Proficiency caps the concept levels a skill can cover. Similarity then decides the status.
- A skill also counts as knowledge of its ancestor skills, at the same proficiency level.
- The `locked` flag on a user skill is ignored.
- The status comes from the stored `learning_action` of the best mapping row.
- `adapt` is treated as `adapt_and_fill_gaps`, and `review` is treated as `new`.

## Glossary

- **Gap_Analysis_Service**: The backend component that computes the analysis.
- **Gap_Analysis_API**: The HTTP endpoint that exposes the analysis to the client.
- **Gap_Analysis_Page**: The client page that shows the analysis.
- **Skills_Table**: The `skills` table of selectable skills, extended with `language_slug`.
- **Language_Slug**: A nullable text value on a skill that equals a `source_language` or `target_language` value in the Mapping_Table (for example `javascript`).
- **Mapping_Table**: The `skill_similarity_mappings` table. Each row links a concept (`skill_id`, which references `programming_concepts.id`) from a source language to a target language, with `overall_similarity` and `learning_action`.
- **Mapping_Row**: One row of the Mapping_Table.
- **Concept**: One row of `programming_concepts`, with `id`, `name`, `description`, `level`, `category` and `parent_id`.
- **Concept_Level**: The `level` of a Concept: `basic`, `intermediate` or `advanced`.
- **Proficiency_Level**: The `skill_level` of a user skill: `basic`, `intermediate` or `advanced`, ranked in that order from lowest to highest.
- **User_Skill**: A row of `user_skills` for the Authenticated_User.
- **Authenticated_User**: The user identified by the access token of the request.
- **Target_Skill**: The skill the user wants to learn, given by `target_skill_id`.
- **Target_Language**: The Language_Slug of the Target_Skill.
- **Source_Language**: A Language_Slug the user already knows, directly or through an ancestor skill.
- **Inherited_Skill**: An ancestor of a User_Skill's skill, found by following `skills.parent_id` repeatedly. It counts at the same Proficiency_Level as the User_Skill.
- **Effective_Level**: The highest Proficiency_Level among all User_Skills and Inherited_Skills that provide a given Source_Language.
- **Source_Skill**: The skill reported as the origin of a Source_Language. It is the User_Skill or Inherited_Skill with the highest Proficiency_Level for that language. A tie goes to the lower skill id.
- **Level_Cap**: The rule that a Source_Language only covers Concepts at or below its Effective_Level.
- **Candidate_Row**: A Mapping_Row for a Concept where the source language is a covered Source_Language, the target language is the Target_Language, and the target construct is not null.
- **Learning_Status**: One of `ignore`, `adapt_and_fill_gaps` or `new`.
- **Envelope**: The standard API response written by `response.Write`.

## Requirements

### Requirement 1: Link skills to mapping languages

**User Story:** As a developer, I want each skill to know its mapping language, so that the analysis can connect user skills to similarity mappings.

#### Acceptance Criteria

1. THE Skills_Table SHALL have a nullable Language_Slug column.
2. THE Skills_Table SHALL reject a Language_Slug that does not match the pattern `^[a-z0-9+#_-]+$`.
3. THE Skills_Table SHALL reject two skills that have the same non-null Language_Slug.
4. WHEN the skills seed runs, THE seed SHALL set the Language_Slug of each language skill that is defined with a slug in `data/lang/skills.json`.
5. THE migration that adds the Language_Slug column SHALL have a matching down migration that removes it.

### Requirement 2: Gap analysis endpoint

**User Story:** As a signed-in user, I want to request the gap analysis for a target skill, so that I can see what I need to learn.

#### Acceptance Criteria

1. THE Gap_Analysis_API SHALL answer `GET /api/v1/learning-paths/gap-analysis` with the query parameter `target_skill_id`.
2. WHEN the request has no valid access token, THE Gap_Analysis_API SHALL respond with 401 in the Envelope.
3. WHEN the request method is not GET, THE Gap_Analysis_API SHALL respond with 405 in the Envelope and an `Allow: GET` header.
4. IF `target_skill_id` is missing or is not a positive integer, THEN THE Gap_Analysis_API SHALL respond with 422 in the Envelope.
5. IF no skill has the id `target_skill_id`, THEN THE Gap_Analysis_API SHALL respond with 404 in the Envelope.
6. IF the Target_Skill has no Language_Slug, THEN THE Gap_Analysis_API SHALL respond with 422 in the Envelope.
7. WHEN the request is valid, THE Gap_Analysis_API SHALL respond with 200 in the Envelope and the analysis as `data`.
8. THE Gap_Analysis_Service SHALL take the user from the request context and never from a request parameter.

### Requirement 3: Resolve the user's source languages

**User Story:** As a user with several skills, I want all of them to count, so that my existing knowledge is not overlooked.

#### Acceptance Criteria

1. WHEN the analysis runs, THE Gap_Analysis_Service SHALL read every User_Skill of the Authenticated_User.
2. THE Gap_Analysis_Service SHALL treat each ancestor of a User_Skill's skill as an Inherited_Skill at the same Proficiency_Level.
3. THE Gap_Analysis_Service SHALL ignore a User_Skill or Inherited_Skill that has no Language_Slug as a source of knowledge.
4. WHEN several skills provide the same Source_Language, THE Gap_Analysis_Service SHALL set the Effective_Level of that language to the highest Proficiency_Level among them.
5. THE Gap_Analysis_Service SHALL ignore the `locked` value of a User_Skill.
6. THE Gap_Analysis_Service SHALL read the skills of the Authenticated_User only.
7. WHEN the Authenticated_User has no User_Skill, THE Gap_Analysis_Service SHALL return a successful analysis in which every Concept has the status `new`.

### Requirement 4: Level cap

**User Story:** As a user, I want my proficiency to limit what my skills are assumed to cover, so that a beginner skill does not hide advanced gaps.

#### Acceptance Criteria

1. THE Gap_Analysis_Service SHALL let a Source_Language with Effective_Level `basic` cover only Concepts with Concept_Level `basic`.
2. THE Gap_Analysis_Service SHALL let a Source_Language with Effective_Level `intermediate` cover Concepts with Concept_Level `basic` and `intermediate`.
3. THE Gap_Analysis_Service SHALL let a Source_Language with Effective_Level `advanced` cover Concepts with every Concept_Level.
4. THE Gap_Analysis_Service SHALL use only Candidate_Rows from Source_Languages that cover the Concept's Concept_Level.

### Requirement 5: Best candidate selection

**User Story:** As a user, I want the most relevant of my skills to decide each concept, so that the result reflects how closely my knowledge transfers.

#### Acceptance Criteria

1. THE Gap_Analysis_Service SHALL select, for each Concept, the Candidate_Row with the highest `overall_similarity`.
2. WHEN two Candidate_Rows have the same `overall_similarity`, THE Gap_Analysis_Service SHALL select the row whose Source_Language has the higher Effective_Level.
3. WHEN two Candidate_Rows still tie, THE Gap_Analysis_Service SHALL select the row whose Source_Skill has the lower skill id.
4. THE Gap_Analysis_Service SHALL return the same selection for the same inputs on every request.
5. THE Gap_Analysis_Service SHALL NOT use Proficiency_Level to rank Candidate_Rows beyond the Level_Cap and the tie-break in criterion 2.

### Requirement 6: Classification

**User Story:** As a user, I want every concept labelled as ignore, adapt or new, so that I know how much effort each one needs.

#### Acceptance Criteria

1. WHEN the selected Candidate_Row has `learning_action` `ignore`, THE Gap_Analysis_Service SHALL set the Learning_Status to `ignore`.
2. WHEN the selected Candidate_Row has `learning_action` `adapt` or `adapt_and_fill_gaps`, THE Gap_Analysis_Service SHALL set the Learning_Status to `adapt_and_fill_gaps`.
3. WHEN the selected Candidate_Row has `learning_action` `review` or `new`, THE Gap_Analysis_Service SHALL set the Learning_Status to `new`.
4. IF a Concept has no Candidate_Row, THEN THE Gap_Analysis_Service SHALL set the Learning_Status to `new`.
5. THE Gap_Analysis_Service SHALL give each Concept exactly one Learning_Status.

### Requirement 7: Target skill already known

**User Story:** As a user who already has the target skill, I want my own skill to count, so that I am not told to relearn it.

#### Acceptance Criteria

1. WHERE the Authenticated_User has the Target_Skill or a descendant of it as a User_Skill, THE Gap_Analysis_Service SHALL set the Learning_Status to `ignore` for each Concept that the Level_Cap covers for that skill's Proficiency_Level.
2. WHERE the Authenticated_User has the Target_Skill as a User_Skill, THE Gap_Analysis_Service SHALL evaluate each Concept above that skill's Level_Cap using criteria 5.1 to 6.4.

### Requirement 8: Concept coverage and hierarchy

**User Story:** As a user, I want to see every concept and its place in the hierarchy, so that the analysis is complete and easy to follow.

#### Acceptance Criteria

1. THE Gap_Analysis_Service SHALL include every Concept in the analysis exactly once.
2. THE Gap_Analysis_Service SHALL return the `parent_id` of each Concept unchanged.
3. THE Gap_Analysis_Service SHALL classify each Concept independently of its parent and its children.
4. THE Gap_Analysis_Service SHALL NOT omit a Concept because its mapping has no target construct.

### Requirement 9: Explanations

**User Story:** As a user, I want to know why a concept is in my gap, so that I trust the result.

#### Acceptance Criteria

1. THE Gap_Analysis_Service SHALL give each Concept an explanation written from a template, without calling an LLM.
2. WHEN a Concept has a selected Candidate_Row, THE explanation SHALL name the Source_Skill, its Effective_Level, the Target_Skill and the similarity as a percentage.
3. WHEN a Concept has no Candidate_Row because the Level_Cap excluded every source, THE explanation SHALL say that the user's skills do not cover this Concept_Level.
4. WHEN a Concept has no Candidate_Row for any other reason, THE explanation SHALL say that no applicable knowledge was found.
5. WHEN the selected Candidate_Row has `learning_action` `review`, THE explanation SHALL say that the concept looks similar but needs to be learned again.
6. WHEN a Concept is covered by the user's own Target_Skill under Requirement 7, THE explanation SHALL name that skill and its Effective_Level.

### Requirement 10: Response structure and counts

**User Story:** As a frontend developer, I want a structured response, so that I can render the page without extra calculation.

#### Acceptance Criteria

1. THE Gap_Analysis_API SHALL return the Target_Skill id and name.
2. THE Gap_Analysis_API SHALL return a summary with the total number of Concepts and the number of Concepts for each Learning_Status.
3. THE Gap_Analysis_API SHALL return the same four counts for each Concept_Level.
4. THE Gap_Analysis_API SHALL return a flat list of concepts, each with `id`, `name`, `description`, `level`, `category`, `parent_id`, `learning_status` and `explanation`.
5. WHEN a Concept has a selected Candidate_Row, THE Gap_Analysis_API SHALL return for that Concept the Source_Skill (id, name and Effective_Level), the `overall_similarity`, and the source and target construct codes.
6. WHEN a Concept is covered by the user's own Target_Skill under Requirement 7, THE Gap_Analysis_API SHALL return the Source_Skill for that Concept and SHALL return the similarity and construct fields as null.
7. WHEN a Concept has no Source_Skill, THE Gap_Analysis_API SHALL return the source, similarity and construct fields as null.
8. THE Gap_Analysis_API SHALL make the counts of each Concept_Level add up to the level total, and the level totals add up to the summary total.
9. THE Gap_Analysis_API SHALL make the number of listed concepts equal the summary total.
10. THE Gap_Analysis_API SHALL order concepts by Concept_Level, then category, then name.

### Requirement 11: Overview on the page

**User Story:** As a user, I want a summary at the top of the page, so that I can see the size of my learning gap at once.

#### Acceptance Criteria

1. THE Gap_Analysis_Page SHALL show summary cards for the total concepts, the `new` concepts, the `adapt_and_fill_gaps` concepts and the `ignore` concepts.
2. THE Gap_Analysis_Page SHALL show the number of `new` concepts for Basic, Intermediate and Advanced.
3. THE Gap_Analysis_Page SHALL take every displayed count from the Gap_Analysis_API response without recounting it differently.
4. THE Gap_Analysis_Page SHALL offer a selector for the Target_Skill that lists the skills returned by the existing `GET /api/v1/learning-paths/skills` endpoint.
5. WHEN the user selects a Target_Skill, THE Gap_Analysis_Page SHALL request the analysis for it and keep the selection in the URL query.

### Requirement 12: Expandable level sections

**User Story:** As a user, I want each level in its own section, so that I can focus on one level at a time.

#### Acceptance Criteria

1. THE Gap_Analysis_Page SHALL show one section each for Basic, Intermediate and Advanced.
2. THE Gap_Analysis_Page SHALL show the total, `new`, `adapt_and_fill_gaps` and `ignore` counts in the header of each section.
3. WHEN the user activates a section header, THE Gap_Analysis_Page SHALL toggle that section between expanded and collapsed.
4. THE Gap_Analysis_Page SHALL expose the expanded state of each header to assistive technology through `aria-expanded`.
5. WHILE a section is collapsed, THE Gap_Analysis_Page SHALL NOT render the concept items of that section.
6. THE Gap_Analysis_Page SHALL NOT make a section's toggle depend on the state of another section.

### Requirement 13: Concept items

**User Story:** As a user, I want each concept to show its status and reason, so that I understand why it is in my path.

#### Acceptance Criteria

1. THE Gap_Analysis_Page SHALL show for each concept the name, the description, the status label and the explanation.
2. THE Gap_Analysis_Page SHALL use a different label text and style for `new`, `adapt_and_fill_gaps` and `ignore`.
3. THE Gap_Analysis_Page SHALL NOT use colour as the only difference between status labels.
4. WHEN a concept has a Source_Skill, THE Gap_Analysis_Page SHALL show its name and the similarity percentage.
5. WHERE a concept has a parent, THE Gap_Analysis_Page SHALL show the parent's name.
6. THE Gap_Analysis_Page SHALL list concepts that have a status other than `ignore` before concepts with the status `ignore`, within each section.

### Requirement 14: Page states and cache

**User Story:** As a user, I want clear feedback while the page loads or fails, so that I know what is happening.

#### Acceptance Criteria

1. WHILE the analysis request is pending, THE Gap_Analysis_Page SHALL show a loading state.
2. IF the analysis request fails, THEN THE Gap_Analysis_Page SHALL show an error message and a retry action.
3. IF the response contains no concepts, THEN THE Gap_Analysis_Page SHALL show an empty state.
4. WHILE no Target_Skill is selected, THE Gap_Analysis_Page SHALL ask the user to select one and SHALL NOT request an analysis.
5. WHEN a user skill is added, changed or removed, THE client SHALL mark cached analyses as stale so that the next view refetches them.
6. THE Gap_Analysis_Page SHALL read server data through a feature hook and validate the response with a Zod schema.
7. THE Gap_Analysis_Page SHALL be reachable from the authenticated shell navigation and SHALL redirect an unauthenticated user as other authenticated pages do.

### Requirement 15: Scope boundaries

**User Story:** As a maintainer, I want this feature kept separate from path execution, so that each can change independently.

#### Acceptance Criteria

1. THE Gap_Analysis_Service SHALL NOT write to any table when it computes an analysis.
2. THE Gap_Analysis_Service SHALL NOT read `user_path` or `user_path_tasks`.
3. THE Gap_Analysis_Service SHALL compute the analysis on each request and SHALL NOT store a snapshot.
4. THE Gap_Analysis_Service SHALL select only the Mapping_Rows needed for the Source_Languages and the Target_Language, and SHALL pick the best row per Concept in the database query.
