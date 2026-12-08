# Requirements Document

## Introduction

This feature separates learning from solving. The existing task page shows only the lesson. A user completes the lesson by answering its multiple-choice question correctly, in a modal opened from the lesson page or on a dedicated solving page. The server checks the answer. The client can no longer mark a task completed on its own.

The feature builds on the `learning_paths` server feature and the `learning-paths` client feature. It reuses `user_path`, `user_path_tasks`, `concept_tasks`, `programming_concepts` and `skills`.

Findings from the existing code, which these requirements follow:

- The completion endpoint is `PUT /api/v1/users/me/paths/{pathId}/tasks/{taskId}` with a body `{"completed": <bool>}`. `Service.SetTaskCompleted` writes that value and can also reopen a completed task. The client calls it from a "Mark as completed" toggle on the task page.
- `:taskId` in client routes and `{taskId}` in the API is a `user_path_tasks.id`. The task definition is the `concept_tasks` row referenced by `user_path_tasks.task_id`.
- `concept_tasks.multiple_choice` (JSONB) holds one question per language. Each question has `language`, `question`, `options` (eight items with `id` and a `source` pointer `{concept_id, language}`) and `correct_option_id`. `concept_tasks.answer.reference_language` names the task's reference language.
- An option holds no code. The code and the description of a snippet exist only in `data/programming/<level>/<slug>/snippets.json`, and no table stores them. The user chose to add a table seeded from those files, so this feature adds one migration for it. That is the only schema change.
- The task page currently shows the current-task card, previous and next navigation, an upcoming list, a completed list and a timeline. This feature reduces it to the lesson of the selected task.
- `concept_tasks.optional` is `true` for all catalogue tasks. This feature treats the multiple-choice question of every task as that task's completion check.

## Glossary

- **Learning_Path_API**: The HTTP endpoints under `/api/v1/users/me/paths` served by the `learning_paths` feature.
- **Learning_Path_Service**: The Go service in `features/learning_paths/services` that applies the business rules for the signed-in user.
- **Learning_Path_Repository**: The Go repository in `features/learning_paths/repositories` that reads and writes through sqlc.
- **Snippet_Seeder**: The seeding code that loads `snippets.json` files into the Snippets_Table.
- **Snippets_Table**: A new table `concept_snippets` with one row per concept and language, holding `code` and `description`, unique on `(concept_id, language)`.
- **Learning_Page**: The client page at `/learning-path/user/:userPathId/task/:taskId`.
- **Solve_Page**: The client page at `/learning-path/user/:userPathId/task/:taskId/solve`.
- **Quiz_Panel**: The shared client component and hook that load the Question, collect one selection, submit it and show the Verdict. The Quiz_Modal and the Solve_Page both render it.
- **Quiz_Modal**: The modal that the Learning_Page opens and that contains the Quiz_Panel.
- **Path**: A `user_path` row owned by one user for one target skill.
- **Task**: A `user_path_tasks` row of a Path. It references a Concept and, where one exists, a Task_Definition.
- **Task_Definition**: The `concept_tasks` row referenced by `user_path_tasks.task_id`.
- **Question**: The entry of `concept_tasks.multiple_choice` that the server selects for a Task.
- **Option**: One of the eight choices of a Question.
- **Submission**: A request that carries one Option id for one Task.
- **Verdict**: The server's response to a Submission, with a correct flag, an explanation and the Task state.
- **Verified_Completion**: The server setting `user_path_tasks.completed` to true after a Submission whose Option id equals `correct_option_id` of the Question.
- **Next_Task**: The first Task of a Path in `sequence` then `id` order whose `completed` value is false.

## Requirements

### Requirement 1: Snippets stored in the database

**User Story:** As a developer, I want the snippet code and descriptions in the database, so that Options and explanations come from stored data.

#### Acceptance Criteria

1. THE Learning_Path_Repository SHALL read Option code and descriptions from the Snippets_Table.
2. WHEN the Snippet_Seeder runs, THE Snippet_Seeder SHALL upsert one Snippets_Table row for every language entry in every concept `snippets.json`, keyed by `(concept_id, language)`.
3. WHEN the Snippet_Seeder runs more than once on the same data, THE Snippet_Seeder SHALL leave the Snippets_Table with the same rows as after the first run.
4. IF a `snippets.json` entry has an empty `code` or an empty `description`, THEN THE Snippet_Seeder SHALL reject the file and report the concept id.
5. THE Snippets_Table SHALL reference `programming_concepts` with a foreign key on `concept_id`.
6. THE migration SHALL add the Snippets_Table and SHALL NOT alter `user_path`, `user_path_tasks` or `concept_tasks`.
7. THE migration SHALL have a matching down migration that drops the Snippets_Table.

### Requirement 2: Learning page shows only the lesson

**User Story:** As a learner, I want the task page to show only the current lesson, so that I can focus on it.

#### Acceptance Criteria

1. THE Learning_Page SHALL show the lesson of the Task in the route: the concept name, description, level, the Task title, difficulty, estimated minutes and expected outcome.
2. THE Learning_Page SHALL NOT show the upcoming tasks list, the completed tasks list or the path timeline.
3. THE Learning_Page SHALL NOT show previous and next task navigation controls.
4. THE Learning_Page SHALL NOT navigate to another Task without a user action.
5. THE Learning_Page SHALL show a "Submit Task" button in place of the former "Next" button.
6. THE Learning_Page SHALL NOT show the "Mark as completed" or "Mark as not completed" toggle.
7. WHILE the Task is completed, THE Learning_Page SHALL show a completed indicator.
8. WHILE the Task is completed, THE Learning_Page SHALL show a link to the Next_Task, or a link back to the Path when no Next_Task exists.
9. IF the route ids are invalid or the Task is not found, THEN THE Learning_Page SHALL show the existing not-found state.

### Requirement 3: Question retrieval without the answer

**User Story:** As a learner, I want to see the question and its options, so that I can pick an answer.

#### Acceptance Criteria

1. WHEN an authenticated user requests the Question of one of their Tasks, THE Learning_Path_API SHALL return the question text and every Option with its `id` and its snippet `code`.
2. THE Learning_Path_API SHALL NOT include `correct_option_id`, the Option `source` pointers or the snippet descriptions in a Question response.
3. THE Learning_Path_Service SHALL select the Question whose `language` equals the `language_slug` of the Path's skill.
4. IF no Question matches the skill language, THEN THE Learning_Path_Service SHALL select the Question whose `language` equals `answer.reference_language` of the Task_Definition.
5. IF the Task has no Task_Definition or the Task_Definition has no Question, THEN THE Learning_Path_API SHALL respond 404 with the envelope message "Question not found".
6. IF the Task does not belong to the stated Path, or the Path does not belong to the user, THEN THE Learning_Path_API SHALL respond 404 with the same body as for a missing Task.
7. IF the request is not authenticated, THEN THE Learning_Path_API SHALL respond 401.
8. THE Learning_Path_API SHALL answer other methods on the Question route with 405 and an `Allow` header.
9. WHEN the Task is already completed, THE Learning_Path_API SHALL still return the Question so that the user can review it.

### Requirement 4: Server-side answer verification

**User Story:** As a product owner, I want the server to check answers, so that lessons are only completed by solving the task.

#### Acceptance Criteria

1. WHEN an authenticated user posts a Submission for one of their Tasks, THE Learning_Path_Service SHALL compare the Option id with `correct_option_id` of the selected Question.
2. THE Learning_Path_API SHALL accept a Submission body that contains exactly one field, `option_id`.
3. IF the body contains an unknown field, including `completed` or `correct`, THEN THE Learning_Path_API SHALL respond 422 and SHALL NOT change any Task.
4. IF `option_id` is missing, empty or not an id of the selected Question, THEN THE Learning_Path_API SHALL respond 422 and SHALL NOT change any Task.
5. IF the Task does not belong to the stated Path, or the Path does not belong to the user, THEN THE Learning_Path_API SHALL respond 404 and SHALL NOT change any Task.
6. IF the Task has no Question, THEN THE Learning_Path_API SHALL respond 404 and SHALL NOT change any Task.
7. IF the request is not authenticated, THEN THE Learning_Path_API SHALL respond 401.
8. THE Learning_Path_API SHALL answer other methods on the Submission route with 405 and an `Allow` header.
9. THE Learning_Path_Service SHALL read `correct_option_id` only from the database and SHALL NOT take it, or any correct or completed flag, from the request.

### Requirement 5: Verdict and explanations

**User Story:** As a learner, I want to know whether my answer is right and why, so that I learn from it.

#### Acceptance Criteria

1. WHEN a Submission is incorrect, THE Learning_Path_API SHALL respond 200 with `correct` false, the explanation for the selected Option and the unchanged Task state.
2. WHEN a Submission is incorrect, THE Learning_Path_API SHALL NOT include `correct_option_id` or the id of any other Option in the Verdict.
3. THE Learning_Path_Service SHALL build the explanation of the selected Option from the description of the snippet that the Option's `source` points to, and the name of the concept and language of that snippet.
4. WHEN a Submission is correct, THE Learning_Path_API SHALL respond 200 with `correct` true, the explanation of the Question's correct Option and the updated Task overview.
5. WHEN an Option's `source` has no row in the Snippets_Table, THE Learning_Path_Service SHALL respond 500 with the generic message and SHALL NOT change any Task.

### Requirement 6: Verified completion

**User Story:** As a learner, I want my progress to update only when I solve the task, so that progress means something.

#### Acceptance Criteria

1. WHEN a Submission is correct, THE Learning_Path_Service SHALL perform Verified_Completion.
2. WHEN a Submission is incorrect, THE Learning_Path_Service SHALL leave `completed` and `completed_at` of the Task unchanged.
3. THE Learning_Path_Repository SHALL set `completed`, set `completed_at` and recompute `user_path.completed` in one database transaction.
4. WHEN a correct Submission targets a Task that is already completed, THE Learning_Path_Repository SHALL keep the existing `completed_at` value.
5. WHEN a Task is completed, THE Learning_Path_Service SHALL return progress counts that include it, and the Next_Task.
6. THE Learning_Path_Service SHALL NOT set `completed` to false on any Task as part of this feature.
7. WHEN an incorrect Submission targets a Task that is already completed, THE Learning_Path_Service SHALL keep the Task completed.
8. THE Learning_Path_Service SHALL NOT let the Learning_Path_API change the order of Tasks or the set of Tasks of a Path.

### Requirement 7: Retire blind completion

**User Story:** As a product owner, I want the blind completion endpoint gone, so that no client call can complete a task directly.

#### Acceptance Criteria

1. THE Learning_Path_API SHALL NOT accept `PUT /api/v1/users/me/paths/{pathId}/tasks/{taskId}`, and SHALL respond 405.
2. THE Learning_Path_Service SHALL NOT expose a method that sets a Task's completion from a caller-supplied boolean.
3. THE client SHALL NOT contain the `setTaskCompleted` API function or the `useSetTaskCompleted` hook.
4. THE Learning_Path_Repository SHALL expose only a method that completes a Task and no method that reopens one.
5. THE Learning_Path_API SHALL keep the existing responses of all other `learning_paths` endpoints unchanged.

### Requirement 8: Quiz panel behaviour

**User Story:** As a learner, I want a clear multiple-choice panel, so that I can answer and retry.

#### Acceptance Criteria

1. WHEN the Quiz_Panel mounts, THE Quiz_Panel SHALL load the Question through a React Query hook in `features/learning-paths/hooks`.
2. WHILE the Question loads, THE Quiz_Panel SHALL show a loading state.
3. IF loading the Question fails, THEN THE Quiz_Panel SHALL show the error message and a retry action.
4. THE Quiz_Panel SHALL show the question text and all Options as a single-choice radio group, each Option with its code.
5. WHILE no Option is selected, THE Quiz_Panel SHALL disable the "Submit Answer" button.
6. WHEN the user clicks "Submit Answer", THE Quiz_Panel SHALL post the selected Option id through a React Query mutation hook.
7. WHILE a Submission is pending, THE Quiz_Panel SHALL disable the Options and the "Submit Answer" button and show a loading indicator.
8. IF a Submission fails with a network or server error, THEN THE Quiz_Panel SHALL show the error, keep the selection and allow the user to submit again.
9. WHEN the Verdict is incorrect, THE Quiz_Panel SHALL show an incorrect message and the explanation, and SHALL show a "Try again" button.
10. WHEN the user clicks "Try again", THE Quiz_Panel SHALL clear the selection and the Verdict and re-enable the Options.
11. WHEN the Verdict is correct, THE Quiz_Panel SHALL show a success message, the explanation and a completion state.
12. WHEN the Verdict is correct, THE Quiz_Panel SHALL disable further Submissions.
13. WHEN the Verdict is correct, THE Quiz_Panel SHALL invalidate the task overview, overview, tasks, progress and user paths queries and the dashboard query.
14. WHEN the Verdict is correct, THE Quiz_Panel SHALL show a link to the Next_Task, or a link back to the Path when no Next_Task exists.
15. THE Quiz_Panel SHALL NOT navigate to another Task before a correct Verdict.
16. THE Quiz_Panel SHALL validate the Question and Verdict responses with Zod schemas kept in `features/learning-paths/schemas`.

### Requirement 9: Quiz modal on the learning page

**User Story:** As a learner, I want to answer from the lesson page, so that I do not leave the lesson.

#### Acceptance Criteria

1. WHEN the user clicks "Submit Task" on the Learning_Page, THE Learning_Page SHALL open the Quiz_Modal.
2. THE Quiz_Modal SHALL render the Quiz_Panel and SHALL use the existing `Modal` component.
3. WHEN the user closes the Quiz_Modal, THE Learning_Page SHALL return to the lesson without changing the Task.
4. WHEN the user closes the Quiz_Modal after a correct Verdict, THE Learning_Page SHALL show the completed state from the refreshed Task.
5. WHILE a Submission is pending, THE Quiz_Modal SHALL NOT close from the Escape key or a click on the backdrop.

### Requirement 10: Dedicated solve page

**User Story:** As a learner, I want a page for one task, so that I can open and solve it directly.

#### Acceptance Criteria

1. THE client router SHALL serve the Solve_Page at `/learning-path/user/:userPathId/task/:taskId/solve` inside the authenticated layout.
2. THE Solve_Page SHALL show the Task title, the concept description, the Task description, the expected outcome and the hints.
3. THE Solve_Page SHALL render the same Quiz_Panel as the Quiz_Modal, with no separate verification code.
4. THE Solve_Page SHALL show a link back to the Learning_Page of the Task.
5. IF the route ids are invalid or the Task is not found, THEN THE Solve_Page SHALL show the not-found state.
6. WHEN the Task is completed, THE Solve_Page SHALL show the completed state and the link to the Next_Task or the Path.

### Requirement 11: Task detail for the solve page

**User Story:** As a learner, I want the instructions on the solve page, so that I know what to do.

#### Acceptance Criteria

1. THE task overview response SHALL include a `detail` object with the Task_Definition `description`, `question` and `hints` of the requested Task, and SHALL leave the items of `upcoming`, `completed` and `current` unchanged.
2. THE task overview response SHALL NOT include `answer`, `multiple_choice` or `correct_option_id`.
3. THE Learning_Path_Repository SHALL read these fields from `concept_tasks` and SHALL NOT copy them into user rows.

### Requirement 12: Quality and compatibility

**User Story:** As a maintainer, I want the change to follow project conventions and break nothing else.

#### Acceptance Criteria

1. THE Learning_Path_API SHALL use the `shared/response` envelope for every response of the new endpoints.
2. THE Learning_Path_Repository SHALL read and write through sqlc queries, and the sqlc output SHALL be regenerated, not edited by hand.
3. THE client SHALL follow the component conventions: styles in `*.styles.ts`, `Styled` prefix, named exports, a story and tests for every new reusable component, and tests in `__tests__/` folders.
4. THE client SHALL NOT import another feature except through `@/features/auth`.
5. THE client SHALL NOT store tokens or answers in browser storage.
6. WHEN the feature is complete, THE existing server tests, client tests, lint and typecheck SHALL pass, with tests of the removed toggle and PUT endpoint replaced by tests of the new behaviour.
7. THE decisions of this feature SHALL be logged in `.worklog/README.md` with the next free `D` id.
