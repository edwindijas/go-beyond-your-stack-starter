# Requirements Document

## Introduction

This feature turns the individual task page into a focused learning workspace. The learner reads what the task is about, sees the challenge and its expected outcome, and then writes or selects a solution on the same page. The page has no path statistics.

It also closes a gap in the current implementation. `GET /api/v1/users/me/paths/{pathId}/tasks/{taskId}/overview` checks only that the task belongs to the signed-in user's path. A learner can therefore change `:taskId` in the URL and open, and answer, any later task. This feature enforces the task order on the server for the overview, question and answer endpoints, and for the new submission endpoints.

The feature builds on the `learning_paths` server feature and the `learning-paths` client feature. It reuses `user_path`, `user_path_tasks`, `concept_tasks`, `programming_concepts`, the existing question and answer endpoints and the existing `QuizPanel`.

Findings from the existing code, which these requirements follow:

- `:taskId` in client routes and `{taskId}` in the API is a `user_path_tasks.id`. The task definition is the `concept_tasks` row referenced by `user_path_tasks.task_id`.
- The client has routes `/learning-path/user/:userPathId/task/:taskId` (lesson page, `TaskOverviewPage`) and `/learning-path/user/:userPathId/task/:taskId/solve` (`SolveTaskPage`). The lesson page shows a progress summary and a "Submit Task" button that opens a quiz modal.
- `taskDetail` in `GetTaskOverview` returns only `description`, `question` and `hints` from the task definition. It does not return the task `type`, `answer.languages` or `answer.reference_language`.
- The server orders tasks with `orderTasks` and finds the first incomplete task with `firstIncomplete`. `neighbours` returns the previous and next task ids.
- The existing question and answer endpoints verify a multiple-choice answer on the server and set `completed` only on a correct answer. No table stores code submissions, and no code editor library is installed in `apps/client`.
- Every task in the catalogue has `concept_tasks.optional` set to true. Every task has a `multiple_choice` question for each language in `answer.languages`.
- A `code-writing` task cannot be completed by a code Submission until AI verification exists. Its multiple-choice question is therefore the only verification rule today, and the workspace shows it beside the editor so that the learner is not stuck at the Current_Task.
- AI verification is out of scope. This feature prepares the page and the stored data for it.

## Glossary

- **Learning_Path_API**: The HTTP endpoints under `/api/v1/users/me/paths` served by the `learning_paths` feature.
- **Learning_Path_Service**: The Go service in `features/learning_paths/services` that applies the business rules for the signed-in user.
- **Learning_Path_Repository**: The Go repository in `features/learning_paths/repositories` that reads and writes through sqlc.
- **Task_Page**: The client page at `/learning-path/user/:userPathId/task/:taskId`.
- **Path**: A `user_path` row owned by one user for one target skill.
- **Task**: A `user_path_tasks` row of a Path. It references a Concept and, where one exists, a Task_Definition.
- **Task_Definition**: The `concept_tasks` row referenced by `user_path_tasks.task_id`, in the shape of the task JSON files (`type`, `title`, `question`, `expected_outcome`, `hints`, `answer`, `multiple_choice`, and the other fields).
- **Task_Order**: The order of the Tasks of a Path that `orderTasks` produces.
- **Current_Task**: The first Task in Task_Order whose `completed` value is false. A Path whose Tasks are all completed has no Current_Task.
- **Task_Access**: The state of a Task relative to the Current_Task, one of `completed` (the Task is completed), `current` (the Task is the Current_Task) or `locked` (the Task comes after the Current_Task).
- **Lesson_Header**: The client component that shows the back link, the breadcrumb, the concept name, concept description, level and estimated minutes.
- **Task_Navigator**: The client component that shows the previous Task, the current Task position and the next Task.
- **Task_Brief**: The client component that shows the "About this task" section and the "Your Challenge" section.
- **Task_Intro**: The placeholder text of the "About this task" section, built from fields of the Task_Definition.
- **Hints_Panel**: The client component that shows the `hints` of the Task_Definition, hidden at first.
- **Solution_Workspace**: The client component that selects the solution interface from the Task_Definition `type`.
- **Code_Editor**: The reusable client component in `src/components` that edits source code with syntax highlighting, line numbers, a monospaced font and indentation.
- **Language_Selector**: The control that picks one language from `answer.languages`.
- **Choice_Panel**: The multiple-choice interface of the Solution_Workspace. It reuses `QuizPanel`.
- **Submission**: A stored record of source code that a learner sent for review. It has a Path id, a Task id, a language, the source code, a status and a creation time.
- **Submission_Status**: The state of a Submission, one of `pending`, `verified` or `rejected`. This feature creates only `pending`.
- **Verification_Result**: The structured response of a future AI verification of a Submission.
- **Verification_Panel**: The client component that shows a Verification_Result.
- **Locked_Notice**: The client state that explains why a Task cannot be opened and offers a "Go to Current Task" button.
- **Verified_Completion**: The server setting `user_path_tasks.completed` to true after a verification rule is satisfied. A correct multiple-choice answer is the only verification rule that exists today.

## Requirements

### Requirement 1: Server-side task access

**User Story:** As a learner, I want the server to keep me in the learning sequence, so that I cannot skip tasks by editing the URL.

#### Acceptance Criteria

1. THE Learning_Path_Service SHALL compute the Task_Access of a Task from the Task_Order and the `completed` values of the Tasks of the same Path.
2. THE Learning_Path_Service SHALL read the Path, the Tasks and their `completed` values from the database and SHALL NOT take them from the request.
3. WHEN the Task is the Current_Task, THE Learning_Path_Service SHALL set the Task_Access to `current`.
4. WHEN the Task is completed, THE Learning_Path_Service SHALL set the Task_Access to `completed`.
5. WHEN the Task comes after the Current_Task, THE Learning_Path_Service SHALL set the Task_Access to `locked`.
6. WHEN every Task of the Path is completed, THE Learning_Path_Service SHALL set the Task_Access of every Task to `completed`.
7. IF the Path does not belong to the user, or the Task does not belong to the stated Path, THEN THE Learning_Path_API SHALL respond 404 with the same body as for a missing Task.
8. IF the `pathId` or `taskId` is not a positive integer, THEN THE Learning_Path_API SHALL respond 422.
9. IF the request is not authenticated, THEN THE Learning_Path_API SHALL respond 401.

### Requirement 2: Locked tasks are refused

**User Story:** As a learner, I want a clear answer when I open a task that is not yet available, so that I know what to do next.

#### Acceptance Criteria

1. IF the Task_Access of the requested Task is `locked`, THEN THE Learning_Path_API SHALL respond 403 with the envelope message "Complete your current task first" for the task overview, question, answer and submission endpoints.
2. IF the Task_Access of the requested Task is `locked`, THEN THE Learning_Path_API SHALL include the `id` of the Current_Task in the `data` of the 403 response.
3. IF the Task_Access of the requested Task is `locked`, THEN THE Learning_Path_API SHALL NOT include the title, question, expected outcome, hints or snippet code of the locked Task in the 403 response.
4. IF the Task_Access of the requested Task is `locked`, THEN THE Learning_Path_Service SHALL NOT change any Task or Submission.
5. WHEN the Task_Access of the requested Task is `current` or `completed`, THE Learning_Path_API SHALL answer the task overview, question and submission-read endpoints as before this feature.
6. THE Learning_Path_API SHALL include the Task_Access in the task overview response.

### Requirement 3: Task overview carries the workspace data

**User Story:** As a learner, I want the page to receive what it needs to show the task, so that nothing is hard-coded in the client.

#### Acceptance Criteria

1. THE Learning_Path_API SHALL include in the task overview the Task_Definition fields `title`, `type`, `difficulty`, `estimated_minutes`, `description`, `question`, `expected_outcome` and `hints`, and the Concept `name`, `description` and `level`.
2. THE Learning_Path_API SHALL include in the task overview the list `answer.languages` and the `answer.reference_language` of the Task_Definition, as `languages` and `reference_language`.
3. THE Learning_Path_API SHALL NOT include `answer.source`, `correct_option_id`, the Option `source` pointers or any reference answer in the task overview.
4. THE Learning_Path_API SHALL include in the task overview the id, title, Task_Access and `completed` value of the previous Task and of the next Task when they exist, and the id of the Current_Task.
5. THE Learning_Path_API SHALL NOT include the title of a `locked` next Task in the task overview, so that a locked Task reveals only its position.
6. THE Learning_Path_API SHALL include in the task overview the position of the Task as an index and a total, and SHALL NOT include completed counts, remaining counts, percentages, the `upcoming` list, the `completed` list or the `structure` groups.
7. WHEN the Task has no Task_Definition, THE Learning_Path_API SHALL return the Concept fields and a `null` Task_Definition.
8. THE Learning_Path_API SHALL include in the task overview a `has_choice_question` flag that is true when the `multiple_choice` list of the Task_Definition is not empty, and SHALL NOT include the list itself.

### Requirement 4: Lesson header

**User Story:** As a learner, I want to know where I am and how to go back, so that I can leave the task easily.

#### Acceptance Criteria

1. THE Lesson_Header SHALL show a "Back to Learning Path" link to the Path overview route `/learning-path/user/:userPathId`.
2. THE Lesson_Header SHALL show a breadcrumb with the text "Learning Path", the Path name and the concept name.
3. THE Lesson_Header SHALL show the concept name, the concept description, the level and the estimated minutes.
4. THE Task_Page SHALL NOT show completed task counts, remaining task counts, completion percentages, the upcoming task list, the completed task list or the path timeline.
5. THE Task_Page SHALL NOT show the "Mark as completed" or "Mark as not completed" control.
6. WHILE the Task is completed, THE Lesson_Header SHALL show a completed indicator.

### Requirement 5: Task navigator

**User Story:** As a learner, I want a compact view of the previous, current and next task, so that I know my position without a dashboard.

#### Acceptance Criteria

1. THE Task_Navigator SHALL show the previous Task, the current Task position and the next Task.
2. WHEN the previous Task exists, THE Task_Navigator SHALL show its title and a link to it.
3. WHEN the next Task has the Task_Access `completed` or `current`, THE Task_Navigator SHALL show its title and a link to it.
4. WHEN the next Task has the Task_Access `locked`, THE Task_Navigator SHALL show a locked indicator and SHALL NOT show a link to it.
5. THE Task_Navigator SHALL mark the displayed Task as the current Task by an accessible label and a visual difference.
6. WHEN the Task is the first Task of the Path, THE Task_Navigator SHALL omit the previous Task.
7. WHEN the Task is the last Task of the Path, THE Task_Navigator SHALL omit the next Task.
8. THE Task_Navigator SHALL show the position of the Task as text such as "Task 3 of 12" and SHALL NOT show completed counts, remaining counts, percentages or a progress bar.

### Requirement 6: Locked and invalid task states

**User Story:** As a learner, I want a meaningful message when I cannot open a task, so that I am not left on a blank or generic error page.

#### Acceptance Criteria

1. IF the task overview request returns 403 and the response carries a Current_Task id, THEN THE Task_Page SHALL show the Locked_Notice with a message that names the outstanding task as the one to complete first.
2. WHEN the learner activates the "Go to Current Task" button, THE Task_Page SHALL navigate to `/learning-path/user/:userPathId/task/:currentTaskId`.
3. IF the route ids are not positive integers or the task overview request returns 404, THEN THE Task_Page SHALL show a not-found message with a link back to the learning paths listing.
4. IF the task overview request fails for another reason, THEN THE Task_Page SHALL show the error message and a retry action.
5. WHILE the task overview loads, THE Task_Page SHALL show a loading state.
6. THE Task_Page SHALL NOT render the Task_Brief or the Solution_Workspace of a Task whose request returned 403.

### Requirement 7: About this task and the challenge

**User Story:** As a learner, I want an explanation of the task separate from its instructions, so that I understand why I am doing it.

#### Acceptance Criteria

1. THE Task_Brief SHALL show a section titled "About this task" that holds the Task_Intro.
2. THE Task_Intro SHALL be built from the Task_Definition `tags`, `difficulty`, `estimated_minutes` and Concept name, and SHALL NOT repeat the Task_Definition `description` or `question` as its text.
3. THE Task_Brief SHALL keep the Task_Intro in a component or function that takes the Task_Definition and returns text, so that a later LLM-generated text can replace it.
4. THE Task_Brief SHALL show a section titled "Your Challenge" that holds the Task_Definition `title`, `question`, `expected_outcome` and the `description`.
5. THE Task_Brief SHALL show the "Your Challenge" section as visually distinct from the "About this task" section.
6. THE Task_Brief SHALL NOT show `answer`, `multiple_choice` or any answer metadata.
7. WHEN the Task has no Task_Definition, THE Task_Brief SHALL show the concept description in place of the challenge and SHALL NOT show the Solution_Workspace.

### Requirement 8: Hints

**User Story:** As a learner, I want hints that stay hidden until I ask, so that I can try the task on my own first.

#### Acceptance Criteria

1. WHEN the Task_Definition has at least one hint, THE Hints_Panel SHALL be shown.
2. WHEN the Task_Definition has no hints, THE Hints_Panel SHALL NOT be shown.
3. WHEN the Task_Page loads, THE Hints_Panel SHALL show no hint text.
4. WHEN the learner activates a hint control, THE Hints_Panel SHALL reveal that hint only.
5. WHEN the learner activates the "Show all hints" control, THE Hints_Panel SHALL reveal every hint.
6. THE Hints_Panel SHALL expose its expanded state to assistive technology.

### Requirement 9: Solution workspace by task type

**User Story:** As a learner, I want the right way to answer for this kind of task, so that I can solve it on the same page.

#### Acceptance Criteria

1. THE Solution_Workspace SHALL select its interface from the Task_Definition `type` and the Task_Definition `multiple_choice` list.
2. WHEN the `type` is `code-writing`, THE Solution_Workspace SHALL show the Language_Selector, the Code_Editor and the "Submit for Review" button.
3. WHEN the `multiple_choice` list is not empty, THE Solution_Workspace SHALL show the Language_Selector, if not already shown, and the Choice_Panel.
4. WHEN the `type` is `code-writing` and the `multiple_choice` list is not empty, THE Solution_Workspace SHALL show the Choice_Panel below the Code_Editor under the title "Check your understanding", so that a learner can reach Verified_Completion before AI verification exists.
5. IF the `type` is not `code-writing` and the `multiple_choice` list is empty, THEN THE Solution_Workspace SHALL show a message that the task has no solution interface yet.
6. THE Solution_Workspace SHALL register each interface in one lookup keyed by task type, so that a new type adds one entry and does not change the page.
7. THE Solution_Workspace SHALL show the Verification_Panel below the interface.
8. THE Task_Page SHALL show the Solution_Workspace titled "Your Solution".

### Requirement 10: Code editor and language selection

**User Story:** As a learner, I want a real code editor with my choice of language, so that writing a solution feels like programming.

#### Acceptance Criteria

1. THE Language_Selector SHALL list exactly the languages of `answer.languages`, with a display name for each.
2. THE Language_Selector SHALL NOT contain a hard-coded language list.
3. WHEN the Task_Page loads and `answer.reference_language` is in `answer.languages`, THE Language_Selector SHALL select the `reference_language`.
4. IF `answer.reference_language` is empty or not in `answer.languages`, THEN THE Language_Selector SHALL select the first language of `answer.languages`.
5. WHEN the learner picks a language, THE Code_Editor SHALL apply the syntax highlighting of that language.
6. THE Code_Editor SHALL show line numbers, use a monospaced font and keep the indentation of the previous line when the learner presses Enter.
7. WHEN the learner presses Tab inside the Code_Editor, THE Code_Editor SHALL insert indentation and SHALL keep the focus in the Code_Editor.
8. THE Code_Editor SHALL be usable by keyboard and SHALL expose an accessible label.
9. WHILE the Code_Editor holds no source code, THE Code_Editor SHALL show an empty state with a placeholder comment in the syntax of the selected language.
10. THE Code_Editor SHALL live in `src/components/CodeEditor` with a story and tests, and SHALL accept `value`, `language`, `onChange`, `disabled` and `label` props, so that other task pages can reuse it.
11. WHEN the viewport is narrow, THE Code_Editor SHALL fit its container and scroll long lines horizontally.
12. THE Code_Editor SHALL show an editing area of at least 15 lines.

### Requirement 11: Draft preservation

**User Story:** As a learner, I want my code kept while I work, so that a mistake or an error does not cost me my solution.

#### Acceptance Criteria

1. WHEN the learner edits the Code_Editor, THE Solution_Workspace SHALL keep the source code of each language separately.
2. WHEN the learner switches language and switches back, THE Solution_Workspace SHALL restore the source code of the first language.
3. IF a Submission request fails, THEN THE Solution_Workspace SHALL keep the source code and the selected language unchanged.
4. WHILE the learner stays on the Task_Page, THE Solution_Workspace SHALL keep the drafts when the task overview is refetched.
5. THE Solution_Workspace SHALL NOT store drafts in `localStorage` or `sessionStorage`.

### Requirement 12: Code submission

**User Story:** As a learner, I want to send my code for review, so that it can be checked later.

#### Acceptance Criteria

1. WHEN the learner activates "Submit for Review", THE Solution_Workspace SHALL send the Path id, the Task id, the selected language and the source code to the Learning_Path_API.
2. THE Learning_Path_API SHALL accept `POST /api/v1/users/me/paths/{pathId}/tasks/{taskId}/submissions` with a body that contains exactly the fields `language` and `code`.
3. THE Learning_Path_Service SHALL take the user id from the session, the concept id from the Task and the Path id and Task id from the route, and SHALL NOT take them from the body.
4. IF the body contains an unknown field, including `completed`, `status` or `user_id`, THEN THE Learning_Path_API SHALL respond 422 and SHALL NOT store a Submission.
5. IF `language` is not in `answer.languages` of the Task_Definition, THEN THE Learning_Path_API SHALL respond 422 and SHALL NOT store a Submission.
6. IF `code` is empty or has only whitespace, THEN THE Learning_Path_API SHALL respond 422 and SHALL NOT store a Submission.
7. IF `code` is longer than 20000 characters, THEN THE Learning_Path_API SHALL respond 422 and SHALL NOT store a Submission.
8. IF the Task has no Task_Definition or its `type` is not `code-writing`, THEN THE Learning_Path_API SHALL respond 422 and SHALL NOT store a Submission.
9. WHEN a Submission is valid, THE Learning_Path_Repository SHALL store it with the Submission_Status `pending` and SHALL respond 201 with the Submission id, language, status and creation time.
10. THE Learning_Path_API SHALL answer other methods on the submissions route with 405 and an `Allow` header.
11. WHEN a valid Submission is stored, THE Learning_Path_Service SHALL leave `completed` and `completed_at` of the Task unchanged.
12. THE Learning_Path_API SHALL answer a Submission request for a `completed` Task with 409 and SHALL NOT store a Submission, so that an ordinary revisit does not overwrite a completed result.

### Requirement 13: Submission storage

**User Story:** As a developer, I want submissions stored with the fields a verifier needs, so that AI verification can be added without a redesign.

#### Acceptance Criteria

1. THE Learning_Path_Repository SHALL store each Submission in a new table `task_submissions` with the user id, the Path id, the Task id, the concept id, the language, the source code, the Submission_Status and the creation time.
2. THE `task_submissions` table SHALL reference `user_path_tasks` with a foreign key and SHALL delete its rows when the Task is deleted.
3. THE `task_submissions` table SHALL restrict the Submission_Status to `pending`, `verified` and `rejected` with a check constraint.
4. THE migration SHALL add the `task_submissions` table and SHALL NOT alter `user_path`, `user_path_tasks` or `concept_tasks`.
5. THE migration SHALL have a matching down migration that drops the `task_submissions` table.
6. THE Learning_Path_Repository SHALL use sqlc generated queries with parameters for all reads and writes of `task_submissions`.
7. THE Learning_Path_Repository SHALL keep every Submission of a Task and SHALL NOT update or delete a stored source code.

### Requirement 14: Reading the latest submission

**User Story:** As a learner, I want to see my previous submission when I return to a task, so that I can continue from it.

#### Acceptance Criteria

1. THE Learning_Path_API SHALL accept `GET /api/v1/users/me/paths/{pathId}/tasks/{taskId}/submissions/latest` and SHALL respond with the latest Submission of the Task for the signed-in user.
2. WHEN the Task has no Submission, THE Learning_Path_API SHALL respond 404 with the envelope message "Submission not found".
3. IF the Task_Access of the Task is `locked`, THEN THE Learning_Path_API SHALL respond 403 as in Requirement 2.
4. THE Learning_Path_API SHALL return the latest Submission of the signed-in user only, and SHALL NOT return a Submission of another user.
5. WHEN the latest Submission exists, THE Solution_Workspace SHALL load its language and source code into the Code_Editor once, before the learner edits.
6. WHILE the Task is `completed`, THE Solution_Workspace SHALL show the latest Submission, when one exists, and SHALL disable the "Submit for Review" button.
7. WHILE the Task is `completed`, THE Solution_Workspace SHALL show a message that the task is completed.

### Requirement 15: Submit states

**User Story:** As a learner, I want to see what happens when I submit, so that I trust the result.

#### Acceptance Criteria

1. WHILE a Submission request is pending, THE Solution_Workspace SHALL disable the "Submit for Review" button and the Code_Editor and SHALL show a submitting state.
2. WHEN a Submission is stored, THE Solution_Workspace SHALL show a message that the code was received and is waiting for review.
3. WHEN a Submission is stored, THE Task_Page SHALL NOT show the Task as completed and SHALL NOT navigate to another Task.
4. IF a Submission request fails, THEN THE Solution_Workspace SHALL show the error message and SHALL enable the "Submit for Review" button.
5. IF a Submission request returns 403 with a Current_Task id, THEN THE Task_Page SHALL show the Locked_Notice.
6. WHILE the source code is empty or has only whitespace, THE Solution_Workspace SHALL disable the "Submit for Review" button.
7. THE client SHALL send Submissions through a `useMutation` hook in `features/learning-paths/hooks` and SHALL validate the request and the response with Zod schemas.

### Requirement 16: Multiple-choice workspace

**User Story:** As a learner, I want to answer a multiple-choice task on the page, so that I can complete it without a modal.

#### Acceptance Criteria

1. WHEN the Choice_Panel is shown, THE Choice_Panel SHALL show the question of the language that the Language_Selector selects.
2. THE Choice_Panel SHALL show the snippet code of every Option from the question response and SHALL NOT hard-code Options.
3. THE Learning_Path_API SHALL NOT include `correct_option_id`, the Option `source` pointers or the snippet descriptions in the question response.
4. THE Choice_Panel SHALL NOT show whether an Option is correct before the learner submits.
5. WHEN the learner submits an Option, THE Choice_Panel SHALL send it to the existing answer endpoint and SHALL show the Verdict that the server returns.
6. WHEN the Verdict is correct, THE Learning_Path_Service SHALL perform Verified_Completion as before this feature.
7. WHEN the learner picks a language in the Language_Selector, THE Learning_Path_API SHALL return the question for that language through an optional `language` query parameter on the question endpoint.
8. IF the `language` query parameter is not in `answer.languages`, THEN THE Learning_Path_API SHALL respond 422.
9. WHEN the `language` query parameter is absent, THE Learning_Path_Service SHALL select the question as before this feature.
10. THE Task_Page SHALL show the Choice_Panel in the Solution_Workspace and SHALL NOT open a quiz modal.
11. WHERE the answer request carries an optional `language` field, THE Learning_Path_Service SHALL check the Option against the question of that language, if it is in `answer.languages`, and SHALL respond 422 otherwise.

### Requirement 17: Verification panel

**User Story:** As a product owner, I want the page ready for AI verification, so that the later work only fills in data.

#### Acceptance Criteria

1. THE Verification_Panel SHALL accept an optional Verification_Result with `status`, `outcome_achieved`, `feedback`, `strengths`, `improvements`, `suggestions` and `recommendations`.
2. THE client SHALL define a Zod schema for the Verification_Result.
3. WHEN no Verification_Result exists, THE Verification_Panel SHALL show a "Not reviewed yet" state when a pending Submission exists, and SHALL show nothing when no Submission exists.
4. WHEN a Verification_Result exists, THE Verification_Panel SHALL show the status, whether the expected outcome was achieved, the feedback, and the lists of strengths, improvements, suggestions and recommendations.
5. IF a list of the Verification_Result is empty, THEN THE Verification_Panel SHALL omit that list.
6. THE Verification_Panel SHALL render the text of a Verification_Result as plain text and SHALL NOT render it as HTML.
7. THE client SHALL NOT create a Verification_Result and THE Learning_Path_Service SHALL NOT set a Submission_Status other than `pending` in this feature.

### Requirement 18: Layout and quality

**User Story:** As a learner, I want a clean page that works on my phone, so that I can focus on the task anywhere.

#### Acceptance Criteria

1. THE Task_Page SHALL limit the reading width of the text sections and SHALL use theme tokens for colours and spacing.
2. WHEN the viewport is narrow, THE Task_Page SHALL stack the sections vertically and keep the Code_Editor usable.
3. THE Task_Page SHALL order its sections as header, "About this task", "Your Challenge", hints, "Your Solution", the Task_Navigator and the Verification_Panel.
4. THE client SHALL keep styled-components in `*.styles.ts` files with the `Styled` prefix, and SHALL place tests in `__tests__` folders, and SHALL add a story for each reusable component in `src/components`.
5. THE client SHALL route `/learning-path/user/:userPathId/task/:taskId/solve` to the Task_Page route, so that existing links keep working.
6. THE Learning_Path_API SHALL keep the responses of the endpoints other than the task overview, question and answer unchanged.
7. THE Learning_Path_API SHALL use the response envelope for every success and error response.
