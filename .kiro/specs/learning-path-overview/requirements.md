# Requirements Document

## Introduction

This feature replaces the placeholder learning path detail page with a data-backed overview, and adds a task overview page. A user sees why a path was recommended, which concepts close their skill gap, how far they have progressed, and which task comes next. The user can start a path (which creates its tasks once) or continue it.

The feature builds on the existing `learning_paths` and `skill_gap` server features and the `learning-paths` client feature. It reuses the tables `user_path`, `user_path_tasks`, `user_skills`, `programming_concepts`, `concept_tasks` and `skill_similarity_mappings`.

Decisions taken from the existing code, which these requirements follow:

- The route `/learning-path/path/:skillId` stays the page for a skill the user has not started. The route `/learning-path/user/:userPathId` stays the page for a started path. The task overview is added under the started-path route as `/learning-path/user/:userPathId/task/:taskId`. The `:taskId` segment is a `user_path_tasks.id`.
- `user_path_tasks` has no `user_concept_id` column and the domain model does not need one, so no such column is added. Each task references its path through `path_id`, its concept through `concept_id`, and its task definition through `task_id`.
- `user_path_tasks` has no completion timestamp. One small migration adds a nullable `completed_at` column so the pages can show completion dates and last learning activity.
- There is no concept lesson or task execution page yet. Building one is out of scope. The "Start Task" and "Continue Task" actions open the task overview page of the selected task.
- Skills have no description column. The course description is composed from the skill, its language and the generated tasks.

## Glossary

- **Learning_Path_Service**: The Go service in `features/learning_paths/services` that applies the learning path business rules for the signed-in user.
- **Learning_Path_API**: The HTTP endpoints under `/api/v1/users/me/paths` served by the `learning_paths` feature.
- **Learning_Path_Repository**: The Go repository in `features/learning_paths/repositories` that reads and writes learning path rows through sqlc.
- **Overview_Page**: The client page at `/learning-path/user/:userPathId` that shows the course overview, skill gap overview, learning progress and primary action.
- **Preview_Page**: The client page at `/learning-path/path/:skillId` for a skill the user has not started. It shows the same sections as the Overview_Page, computed from the skill gap analysis without persisted tasks.
- **Task_Overview_Page**: The client page at `/learning-path/user/:userPathId/task/:taskId`.
- **Path**: A `user_path` row owned by one user for one target skill.
- **Task**: A `user_path_tasks` row of a Path. It references a `programming_concepts` row and, where one exists, a `concept_tasks` row.
- **Concept**: A `programming_concepts` row with a `level` of `basic`, `intermediate` or `advanced`, a `category` and an optional `parent_id`.
- **Skill_Gap**: The set of Concepts the skill gap analysis reports as still to be learned for the target skill, taking into account the user's `user_skills` and the `skill_similarity_mappings` rows between the languages involved.
- **Task_Order**: The deterministic order of the Tasks of a Path, defined by `user_path_tasks.sequence` and then `user_path_tasks.id`.
- **Next_Task**: The first Task in Task_Order whose `completed` value is false.
- **Progress**: The values `total_tasks`, `completed_tasks`, `remaining_tasks` and `progress_percentage` calculated from the Tasks of a Path.
- **Learning_Stage**: The Concept level (`basic`, `intermediate` or `advanced`) of the Next_Task, or `completed` when no Task is incomplete.
- **Owner**: The authenticated user whose id equals `user_path.user_id`.
- **Envelope**: The response format of `shared/response` used by every API response.

## Requirements

### Requirement 1: Learning path overview data

**User Story:** As a learner, I want one API call to return everything the overview page needs, so that the page shows real data.

#### Acceptance Criteria

1. WHEN the Owner requests the overview of a Path, THE Learning_Path_API SHALL return the Path id, the target skill name, type and language slug, the Path completion state and the Path start time in the Envelope.
2. WHEN the Owner requests the overview of a Path, THE Learning_Path_API SHALL return the course description, the difficulty level and the estimated learning scope.
3. THE Learning_Path_Service SHALL compose the course description from the target skill name, its language and the Task and Concept counts of the Path.
4. THE Learning_Path_Service SHALL set the difficulty level to the highest Concept level among the Tasks of the Path.
5. THE Learning_Path_Service SHALL calculate the estimated learning scope as the Task count, the Concept count and the sum of `concept_tasks.estimated_minutes` over the Tasks that have a task definition.
6. WHEN the Owner requests the overview of a Path, THE Learning_Path_API SHALL include the Progress of the Path.
7. WHEN the Owner requests the overview of a Path, THE Learning_Path_API SHALL include the primary action state `start`, `continue` or `completed`.
8. IF the requested Path does not exist or belongs to another user, THEN THE Learning_Path_API SHALL return a 404 Envelope that is identical for both cases.
9. IF the path id in the request is not a positive integer, THEN THE Learning_Path_API SHALL return a 422 Envelope.
10. WHEN the user requests the preview of a target skill, THE Learning_Path_API SHALL return the same overview shape computed from the skill gap analysis, with no persisted Tasks, the primary action state `start` and a flag that states whether the user already has a Path for that skill.

### Requirement 2: Skill gap overview

**User Story:** As a learner, I want to see why this path was recommended and what I need to learn, so that I understand what I already know and what is new.

#### Acceptance Criteria

1. WHEN the overview of a Path is requested, THE Learning_Path_API SHALL return the user's existing source skills that the Skill_Gap was computed from, each with its name and skill level.
2. WHEN the overview of a Path is requested, THE Learning_Path_API SHALL return the target skill and the target skill level.
3. WHEN the overview of a Path is requested, THE Learning_Path_API SHALL return each Concept of the Skill_Gap with its name, description, level, category, learning status and learning action from `skill_similarity_mappings`.
4. THE Learning_Path_Service SHALL group the Concepts of the Skill_Gap into foundational (`basic`), intermediate and advanced groups.
5. THE Learning_Path_Service SHALL include only Concepts that belong to the Skill_Gap or to the Tasks of the Path.
6. WHEN a Concept of the Skill_Gap has a Task in the Path, THE Learning_Path_API SHALL mark that Concept as addressed by the Path.
7. WHEN the user already holds the Concepts of the target skill at the required level, THE Learning_Path_API SHALL return those Concepts as already known, separately from the Skill_Gap.
8. IF the Skill_Gap contains no Concepts, THEN THE Learning_Path_API SHALL return empty groups and an empty-gap flag instead of any generated Tasks.
9. THE Learning_Path_Service SHALL reuse the existing skill gap analysis, so that the Skill_Gap shown equals the Skill_Gap used to generate the Tasks.

### Requirement 3: Progress calculation

**User Story:** As a learner, I want accurate progress figures, so that I can trust what the page tells me.

#### Acceptance Criteria

1. THE Learning_Path_Service SHALL calculate `total_tasks` as the count of Tasks of the Path.
2. THE Learning_Path_Service SHALL calculate `completed_tasks` as the count of Tasks of the Path with `completed` true.
3. THE Learning_Path_Service SHALL calculate `remaining_tasks` as `total_tasks` minus `completed_tasks`.
4. WHILE `total_tasks` is greater than zero, THE Learning_Path_Service SHALL calculate `progress_percentage` as `completed_tasks` divided by `total_tasks`, multiplied by 100.
5. WHILE `total_tasks` is zero, THE Learning_Path_Service SHALL set `progress_percentage` to 0.
6. THE Learning_Path_Service SHALL derive the Learning_Stage from the Next_Task, or set it to `completed` when `total_tasks` is greater than zero and `remaining_tasks` is zero.
7. WHEN the Owner requests the progress of a Path, THE Learning_Path_API SHALL return the Progress, the Learning_Stage, the Next_Task id and the last learning activity time.
8. THE Learning_Path_Service SHALL calculate the last learning activity time as the latest `completed_at` among the Tasks of the Path, or null when no Task has one.
9. THE Learning_Path_Service SHALL calculate Progress from persisted Task rows only, so that reloading a page returns the same values.

### Requirement 4: Starting a learning path

**User Story:** As a learner, I want "Start Learning" to create my tasks exactly once, so that I never get duplicates or lose progress.

#### Acceptance Criteria

1. WHEN the user starts a path for a target skill and has no Path for that skill, THE Learning_Path_Service SHALL create the Path and one Task per seeded task definition of each Concept in the Skill_Gap in one transaction.
2. WHEN Tasks are created, THE Learning_Path_Service SHALL set `completed` to false and assign `sequence` values in the existing learning order (concept level, then `learning_order`, then id, then task position).
3. WHEN Tasks are created, THE Learning_Path_Service SHALL set the `path_id`, `concept_id` and `task_id` of each Task to valid rows.
4. WHEN the user starts a path for a target skill and already has a Path for that skill, THE Learning_Path_Service SHALL return the existing Path and SHALL NOT create or change any Task.
5. WHEN two start requests for the same user and target skill run concurrently, THE Learning_Path_Service SHALL leave exactly one Path and one set of Tasks.
6. WHEN a start request succeeds, THE Learning_Path_API SHALL return the Path id, the Next_Task id and whether the Path was newly created.
7. IF the Skill_Gap contains no Concepts or none of its Concepts has a task definition, THEN THE Learning_Path_Service SHALL create no Path and THE Learning_Path_API SHALL return a 422 Envelope that states there is nothing to learn.
8. IF the target skill does not exist, THEN THE Learning_Path_API SHALL return a 404 Envelope.
9. IF the target skill has no programming language, THEN THE Learning_Path_API SHALL return a 422 Envelope.
10. IF the transaction fails, THEN THE Learning_Path_Service SHALL leave no Path and no Task from that request.

### Requirement 5: Task list and ordering

**User Story:** As a learner, I want my tasks listed in a fixed order with their status, so that I know what is done, current and upcoming.

#### Acceptance Criteria

1. WHEN the Owner requests the tasks of a Path, THE Learning_Path_API SHALL return every Task in Task_Order.
2. THE Learning_Path_API SHALL return for each Task its id, position in Task_Order, completion state, completion time, Concept name, Concept description, Concept level, Concept category, task title, difficulty, estimated minutes and expected outcome.
3. THE Learning_Path_Service SHALL set the status of the Next_Task to `current`, of each completed Task to `completed`, and of every other Task to `upcoming`.
4. THE Learning_Path_Service SHALL return the same Task_Order for the same stored rows on every request.
5. WHERE a Task has no task definition, THE Learning_Path_API SHALL return null for the task-definition fields and SHALL still return the Concept fields.
6. WHEN the Owner requests the tasks of a Path with no Tasks, THE Learning_Path_API SHALL return an empty list.
7. IF the Path does not exist or belongs to another user, THEN THE Learning_Path_API SHALL return a 404 Envelope.

### Requirement 6: Task overview data

**User Story:** As a learner, I want an overview of one task in the context of my path, so that I can move between tasks.

#### Acceptance Criteria

1. WHEN the Owner requests the overview of a Task, THE Learning_Path_API SHALL return the Task, the Progress of its Path, the current Task, the previous Task id, the next Task id, and the last learning activity time.
2. THE Learning_Path_Service SHALL return the upcoming Tasks and the completed Tasks of the Path with the Task overview.
3. THE Learning_Path_Service SHALL return the Path structure as Tasks grouped by Concept category and level, using the `parent_id` relationships of `programming_concepts`, with a completion count for each group.
4. THE Learning_Path_Service SHALL set the previous Task id to the id of the Task directly before the requested Task in Task_Order, or null when there is none.
5. THE Learning_Path_Service SHALL set the next Task id to the id of the Task directly after the requested Task in Task_Order, or null when there is none.
6. IF the Task does not exist, does not belong to the requested Path, or its Path belongs to another user, THEN THE Learning_Path_API SHALL return a 404 Envelope that is identical for all three cases.
7. IF the task id in the request is not a positive integer, THEN THE Learning_Path_API SHALL return a 422 Envelope.

### Requirement 7: Task completion and path completion

**User Story:** As a learner, I want completion to be stored and only set when I complete work, so that progress is honest.

#### Acceptance Criteria

1. THE Learning_Path_Service SHALL NOT change `completed` on any read request, including the overview, task list, progress and Task overview requests.
2. WHEN a Task is marked completed, THE Learning_Path_Service SHALL store `completed` true and set `completed_at` to the current time when it was null.
3. WHEN a completed Task is marked completed again, THE Learning_Path_Service SHALL keep the original `completed_at`.
4. WHEN the last incomplete Task of a Path is marked completed, THE Learning_Path_Service SHALL set `user_path.completed` to true in the same transaction.
5. WHEN a Task is marked not completed, THE Learning_Path_Service SHALL clear `completed_at` and set `user_path.completed` to false in the same transaction.
6. THE migration for `completed_at` SHALL set `completed_at` to `updated_at` for existing Tasks with `completed` true.
7. THE migration for `completed_at` SHALL have a down migration that removes the column.
8. WHEN the Owner sends a completion update for a Task with a boolean `completed` value, THE Learning_Path_API SHALL apply Criteria 7.2 to 7.5 and return the updated Task and Progress.
9. IF the completion update body lacks a boolean `completed` value or contains an unknown field, THEN THE Learning_Path_API SHALL return a 422 Envelope.

### Requirement 8: Course overview and skill gap UI

**User Story:** As a learner, I want the overview page to explain my path clearly, so that I can decide to start or continue.

#### Acceptance Criteria

1. WHEN the Overview_Page loads, THE Overview_Page SHALL show the path name, description, target skill, difficulty level, estimated learning scope, overall progress, completed count and remaining count from the overview response.
2. WHEN the Overview_Page loads, THE Overview_Page SHALL show the skill gap section below the course overview, with the existing skills, the target skill and levels, and the Concepts grouped as foundational, intermediate and advanced.
3. THE Overview_Page SHALL show each Concept of the Skill_Gap with an indicator of whether the Path addresses it.
4. IF the overview response has an empty-gap flag, THEN THE Overview_Page SHALL show an empty state that states no concepts were identified, and SHALL NOT show a start action.
5. WHILE the overview request is pending, THE Overview_Page SHALL show a loading state.
6. IF the overview request fails, THEN THE Overview_Page SHALL show the error message and a retry action.
7. IF the overview request returns 404, THEN THE Overview_Page SHALL show a not-found state with a link back to the learning paths listing.
8. THE Overview_Page SHALL NOT use hard-coded progress values, and the `dummyProgress` module SHALL be removed.
9. THE Overview_Page SHALL render a single-column layout on narrow viewports.

### Requirement 9: Start, continue and completed actions

**User Story:** As a learner, I want one clear primary button that matches my progress.

#### Acceptance Criteria

1. WHILE the primary action state is `start`, THE Overview_Page SHALL show a "Start Learning" button.
2. WHEN the user activates "Start Learning" on the Preview_Page, THE Preview_Page SHALL send the start request, show a progress indication, and then navigate to the Task overview of the Next_Task.
3. WHILE the start request is pending, THE Preview_Page SHALL disable the "Start Learning" button so that it cannot be sent twice.
4. WHEN the start request succeeds with a newly created Path, THE Preview_Page SHALL show a confirmation message that the path was set up with its task count.
5. IF the start request fails, THEN THE Preview_Page SHALL show the error message, keep the button enabled and navigate nowhere.
6. WHILE the primary action state is `continue`, THE Overview_Page SHALL show a "Continue Learning" button.
7. WHEN the user activates "Continue Learning", THE Overview_Page SHALL navigate to the Task overview of the Next_Task without sending a request that creates Tasks.
8. WHILE the primary action state is `completed`, THE Overview_Page SHALL show a "Learning Completed" state and a "Review completed concepts" action.
9. WHEN the user activates "Review completed concepts", THE Overview_Page SHALL navigate to the Task overview of the first Task in Task_Order.
10. WHEN a user opens the Preview_Page for a skill for which a Path already exists, THE Preview_Page SHALL redirect to the Overview_Page of that Path.

### Requirement 10: Task overview UI

**User Story:** As a learner, I want to see my current, upcoming and completed tasks and move between them.

#### Acceptance Criteria

1. WHEN the Task_Overview_Page loads, THE Task_Overview_Page SHALL show the path name, completion percentage, total, completed and upcoming counts, the current Task and the last learning activity when available.
2. THE Task_Overview_Page SHALL show the current Task visually distinct from other Tasks, with the Concept name, description, difficulty, category, status and expected outcome.
3. WHILE the current Task has not been completed and no earlier Task activity exists for it, THE Task_Overview_Page SHALL label the current Task action "Start Task".
4. WHILE the Path has at least one completed Task, THE Task_Overview_Page SHALL label the current Task action "Continue Task".
5. THE Task_Overview_Page SHALL list upcoming Tasks with Concept name, short description, difficulty, category, status and position in Task_Order.
6. THE Task_Overview_Page SHALL list completed Tasks with Concept name, completion status, completion date when available, and a review action.
7. THE Task_Overview_Page SHALL show the Path structure grouped by category and level, with a completion indicator for each group and each Concept.
8. THE Task_Overview_Page SHALL show previous, current and next Task navigation controls that follow Task_Order.
9. WHERE a previous or next Task does not exist, THE Task_Overview_Page SHALL disable that control.
10. WHEN the user selects an upcoming or completed Task, THE Task_Overview_Page SHALL navigate to the Task_Overview_Page of that Task.
11. WHILE the Task overview request is pending, THE Task_Overview_Page SHALL show a loading state.
12. IF the Task overview request fails, THEN THE Task_Overview_Page SHALL show the error message and a retry action.
13. IF the Task overview request returns 404, THEN THE Task_Overview_Page SHALL show a not-found state with a link to the learning paths listing.
14. WHEN every Task of the Path is completed, THE Task_Overview_Page SHALL show a completion state and SHALL omit the current Task card.
15. IF the Path has no Tasks, THEN THE Task_Overview_Page SHALL show an empty state.

### Requirement 11: Access control and input validation

**User Story:** As a user, I want my learning data private, so that nobody else can read or change it.

#### Acceptance Criteria

1. THE Learning_Path_API SHALL require an authenticated user on every endpoint of this feature.
2. IF a request has no authenticated user, THEN THE Learning_Path_API SHALL return a 401 Envelope.
3. THE Learning_Path_Service SHALL scope every Path and Task query by the authenticated user id from the request context, never by an id supplied in the request body or query.
4. IF an endpoint receives a method it does not support, THEN THE Learning_Path_API SHALL return a 405 Envelope with an `Allow` header.
5. THE Learning_Path_Repository SHALL use parameterized sqlc queries for every new query.

### Requirement 12: Reuse, structure and conventions

**User Story:** As a maintainer, I want the feature to follow the repository architecture, so that it stays consistent.

#### Acceptance Criteria

1. THE Learning_Path_API SHALL follow the routes, controllers, services and repositories layering of the `learning_paths` feature and SHALL NOT duplicate business rules in controllers.
2. THE `learning_paths` feature SHALL obtain the Skill_Gap through the `GapSource` interface wired in `app`, and SHALL NOT import the `skill_gap` feature.
3. THE client feature SHALL read server state through React Query hooks in `features/learning-paths/hooks/` and SHALL validate responses with Zod schemas in `features/learning-paths/schemas/`.
4. THE client components SHALL keep styles in `<Name>.styles.ts` files, use `Styled` prefixed names, use named exports and have a story and a test.
5. THE client tests SHALL sit in `__tests__/` folders beside the code under test.
6. WHEN the feature is complete, THE repository SHALL pass `make lint`, `make test`, `npm run lint`, `npm run typecheck` and `npm test`.
7. THE feature SHALL add one decision entry to `.worklog/README.md` for the `completed_at` migration, in the same commit as the migration.

### Requirement 13: Test coverage

**User Story:** As a maintainer, I want tests for the behaviors above, so that regressions are caught.

#### Acceptance Criteria

1. THE server test suite SHALL cover loading an overview, skill gap content, starting with no Tasks, duplicate start prevention, continuing, Next_Task selection, progress calculation, a fully completed Path, another user's Path, an empty Skill_Gap and a Task whose task definition was removed.
2. THE server test suite SHALL include property tests with `pgregory.net/rapid` for the Progress calculation and for Task_Order determinism.
3. THE client test suite SHALL cover loading, error, not-found and empty states, the three primary action states, the start flow, upcoming and completed lists, and Task navigation.
4. THE client test suite SHALL include `fast-check` property tests for the client-side grouping of Tasks into upcoming, current and completed.
