# Implementation Plan: Task Workspace Redesign

## Overview

The plan starts with the server (data layer, access rule, slim overview, language-aware question and answer, submissions), then the client (data layer, code editor, pure helpers, components, page). Server code is Go in `apps/server`. Client code is TypeScript in `apps/client`. Property tests use `pgregory.net/rapid` on the server and `fast-check` on the client, with at least 100 iterations.

## Tasks

- [x] 1. Server data layer
  - [x] 1.1 Log the decisions in `.worklog/README.md`
    - Add D-entries for: server-enforced task order with 403 and `current_task_id`, code submissions stored as `pending` with no completion, multiple-choice as the interim verification rule for code-writing tasks, CodeMirror 6 as the editor.
    - Use the next free decision ids and follow the README entry format.
    - _Requirements: 1.1, 12.11, 9.4, 10.5_
  - [x] 1.2 Add migration `000020_create_task_submissions`
    - Write the up and down SQL from the design, after checking the users table and column names in earlier migrations.
    - Extend `migrations/migrations_test.go` to check the table, the status check constraint, the cascade on `user_path_tasks` and that the down migration drops the table.
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5_
  - [x] 1.3 Let `AppError` carry data
    - Add `Data any` and `NewWithData` to `app/errors`, and pass `Data` to `response.Write` in `WriteError`.
    - Add a test that existing callers still write `data: null` and that `NewWithData` writes its data.
    - _Requirements: 2.2, 18.7_
  - [x] 1.4 Extend queries, repository and fake repository
    - Extend `ListUserPathTasksDetailed` with `tags`, `languages`, `reference_language` and `has_choice_question`. Add `CreateTaskSubmission` and `GetLatestTaskSubmission` to `queries/learning_paths.sql` and run `make sqlc`.
    - Add the new `TaskRow` fields, and `CreateSubmission` and `LatestSubmission` to the `Repository` interface, the repository and `internal/fakerepo`.
    - Filter submissions by `user_id`, and add no update or delete query.
    - Add repository tests in `repositories/` against `internal/testdb`.
    - _Requirements: 3.2, 3.8, 13.1, 13.6, 13.7, 14.4_

- [x] 2. Task access rule
  - [x] 2.1 Implement `computeAccess`, `TaskLockedError` and `requireAccessible`
    - Create `services/task_access.go` as in the design. Read the path and tasks from the repository only.
    - Return `ErrTaskNotFound` for a task that is not in the path and `*TaskLockedError` for a locked task.
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7_
  - [x] 2.2 Write property test for task access classification
    - **Property 1: Task access classification**
    - **Validates: Requirements 1.1, 1.3, 1.4, 1.5, 1.6**

- [x] 3. Slim task overview
  - [x] 3.1 Replace the `TaskOverview` type and service
    - Implement `TaskView`, `TaskDefinitionView`, `TaskNeighbour` and `TaskPosition`, and call `requireAccessible` at the start of `GetTaskOverview`.
    - Set a neighbour `title` to nil when it is locked, and omit `answer` and `multiple_choice` from the types.
    - Update `SubmitAnswer` to embed the new overview type, and update existing overview tests.
    - _Requirements: 2.5, 2.6, 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.7, 3.8_
  - [x] 3.2 Map the new errors in the controller
    - Map `*TaskLockedError` to 403 "Complete your current task first" with `data.current_task_id`, and add the 409 and 422 mappings from the design.
    - Keep `mapTaskError` folding `ErrPathNotFound` into `ErrTaskNotFound`.
    - _Requirements: 1.7, 1.8, 1.9, 2.1, 2.2, 2.3_
  - [x] 3.3 Write property test for answer metadata exposure
    - **Property 5: Task data never exposes answer metadata**
    - **Validates: Requirements 3.3, 16.3**
  - [x] 3.4 Write property test for neighbour references
    - **Property 6: Neighbour references**
    - **Validates: Requirements 3.4, 3.5**

- [x] 4. Language-aware question and answer
  - [x] 4.1 Guard and extend the quiz service
    - Call `requireAccessible` in `GetQuestion` and `SubmitAnswer`. Add the optional `language` argument with `ErrInvalidLanguage` for a language outside `answer.languages`.
    - Keep the current question selection when `language` is empty, and keep Verified_Completion on a correct answer.
    - _Requirements: 2.1, 2.4, 16.5, 16.6, 16.7, 16.8, 16.9, 16.11_
  - [x] 4.2 Add the `language` parameter to the question and answer endpoints
    - Read the `language` query parameter in `GetQuestion`, and the optional `language` field in the answer body.
    - _Requirements: 16.7, 16.8, 16.11_
  - [x] 4.3 Write property test for the question language parameter
    - **Property 16: Question language parameter**
    - **Validates: Requirements 16.7, 16.8**
  - [x] 4.4 Write property test for foreign and missing tasks
    - **Property 2: Foreign and missing tasks are indistinguishable**
    - **Validates: Requirements 1.7**
  - [x] 4.5 Write property test for invalid ids
    - **Property 3: Invalid ids are rejected**
    - **Validates: Requirements 1.8**
  - [x] 4.6 Write property test for locked task refusal
    - **Property 4: Locked tasks are refused without leaking or changing anything**
    - **Validates: Requirements 2.1, 2.2, 2.3, 2.4, 14.3**

- [x] 5. Code submissions
  - [x] 5.1 Implement `CreateSubmission` and `LatestSubmission`
    - Create `services/submissions.go` with the check order from the design. Never call `CompleteTask`.
    - Add `ErrInvalidSubmission`, `ErrTaskCompleted` and `ErrSubmissionNotFound`.
    - _Requirements: 12.3, 12.5, 12.6, 12.7, 12.8, 12.9, 12.11, 12.12, 14.1, 14.2_
  - [x] 5.2 Add the submission controllers and routes
    - Add `POST .../submissions` (201) and `GET .../submissions/latest` with `methods` 405 handling. Decode the body strictly with a size limit that allows 20000 characters.
    - _Requirements: 12.1, 12.2, 12.4, 12.10, 14.1, 14.2, 18.7_
  - [x] 5.3 Write property test for invalid submissions
    - **Property 12: Invalid submissions are rejected and not stored**
    - **Validates: Requirements 12.4, 12.5, 12.6, 12.7**
  - [x] 5.4 Write property test for valid submissions
    - **Property 13: Valid submissions are stored as pending and read back**
    - **Validates: Requirements 12.9, 12.11, 13.7, 14.1, 17.7**
  - [x] 5.5 Write property test for completed tasks
    - **Property 14: Completed tasks refuse submissions**
    - **Validates: Requirements 12.12**
  - [x] 5.6 Write property test for submission privacy
    - **Property 15: Submissions are private to their user**
    - **Validates: Requirements 14.4**
  - [x] 5.7 Write HTTP example tests for the submission routes
    - Cover 401, 405 with `Allow`, 201 body, 404 "Submission not found", 422 for a non `code-writing` task, and 409 on a completed task.
    - Check that the other `learning_paths` endpoints keep their responses.
    - _Requirements: 1.9, 12.8, 12.10, 12.12, 14.2, 18.6_

- [x] 6. Checkpoint: server
  - Run `make sqlc`, `make lint` and `make test` from `apps/server`. Ask the user if questions arise.

- [x] 7. Client data layer
  - [x] 7.1 Add the editor dependencies
    - Add `@codemirror/state`, `@codemirror/view`, `@codemirror/commands`, `@codemirror/language`, `@codemirror/lang-python`, `@codemirror/lang-java`, `@codemirror/lang-cpp` and `@codemirror/lang-go` to `apps/client/package.json` and run `npm install`.
    - _Requirements: 10.5, 10.6_
  - [x] 7.2 Expose error data on `ApiError`
    - Add an optional `data` property to `ApiError` in `features/auth/api/authApi.ts`, set from the error envelope, and keep all existing constructor calls valid.
    - Add tests in the auth `__tests__` folder.
    - _Requirements: 6.1, 15.5_
  - [x] 7.3 Add Zod schemas
    - Create `schemas/taskSchemas.ts` with the slim task overview, the submission request and response, the lock error data and the `VerificationResult`. Remove the schemas that the old overview needs and nothing else uses.
    - _Requirements: 3.1, 3.2, 12.1, 15.7, 17.1, 17.2_
  - [x] 7.4 Add API functions and hooks
    - Add `submitCode` and `getLatestSubmission` to `learningPathsApi`, `language` to `getQuestion` and `submitAnswer`, and the hooks `useSubmitCode` and `useLatestSubmission`. Add `language` to the `useQuestion` key.
    - Invalidate the task overview after a 403 or a correct answer. Add hook and API tests in `__tests__` folders.
    - _Requirements: 11.4, 14.1, 15.5, 15.7, 16.7_
  - [x] 7.5 Write property test for the verification result schema
    - **Property 17: Verification result round trip**
    - **Validates: Requirements 17.1, 17.2, 17.5**

- [x] 8. Reusable code editor
  - [x] 8.1 Build `src/components/CodeEditor`
    - Create `CodeEditor.tsx`, `CodeEditor.styles.ts` and `index.ts` with CodeMirror 6, line numbers, indentation, Tab handling, on-demand language packs, a placeholder and a minimum of 15 lines.
    - Use theme tokens only and give it an accessible label.
    - _Requirements: 10.5, 10.6, 10.7, 10.8, 10.9, 10.10, 10.11, 10.12_
  - [x] 8.2 Add the story and tests
    - Add `CodeEditor.stories.tsx` and `__tests__/CodeEditor.test.tsx` for the label, placeholder, change events, disabled state and the language mapping.
    - _Requirements: 10.8, 10.9, 10.10_

- [x] 9. Pure helpers
  - [x] 9.1 Add `taskIntro`, `languageLabels` and `drafts` utilities
    - `buildTaskIntro(definition, conceptName)`, display names for language ids, `initialLanguage(languages, reference)` and the drafts reducer in `utils/` and `hooks/useDrafts.ts`.
    - _Requirements: 7.2, 7.3, 10.1, 10.3, 10.4, 11.1, 11.2_
  - [x] 9.2 Write property test for the task intro
    - **Property 8: Task intro is built from fields and does not copy the question**
    - **Validates: Requirements 7.2**
  - [x] 9.3 Write property test for language selection
    - **Property 10: Language selector and initial language**
    - **Validates: Requirements 10.1, 10.2, 10.3, 10.4**
  - [x] 9.4 Write property test for per-language drafts
    - **Property 11: Drafts are kept per language**
    - **Validates: Requirements 11.1, 11.2**

- [x] 10. Task page components
  - [x] 10.1 Build `LessonHeader` and `LockedNotice`
    - Each has `.tsx`, `.styles.ts`, a story and tests in `__tests__`. The notice button navigates to the current task route.
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 6.1, 6.2, 6.6_
  - [x] 10.2 Build `TaskNavigator`
    - Show the previous task, "Task i of n" and the next task, with a locked indicator and no link for a locked neighbour.
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 5.8_
  - [x] 10.3 Write property test for navigator links
    - **Property 7: Navigator links follow access**
    - **Validates: Requirements 5.2, 5.3, 5.4**
  - [x] 10.4 Build `TaskBrief` and `HintsPanel`
    - "About this task" from `buildTaskIntro`, "Your Challenge" with title, question, expected outcome and description. Hints hidden at first, revealed one by one or all, with `aria-expanded`.
    - _Requirements: 7.1, 7.4, 7.5, 7.6, 7.7, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6_
  - [x] 10.5 Write property test for hints
    - **Property 9: Hints reveal only what was asked**
    - **Validates: Requirements 8.3, 8.4, 8.5**
  - [x] 10.6 Build `LanguageSelector` and `VerificationPanel`
    - The selector lists only the given languages. The panel shows the pending state, a full result, omits empty lists and renders plain text.
    - _Requirements: 10.1, 10.2, 17.1, 17.3, 17.4, 17.5, 17.6_

- [x] 11. Workspace and page
  - [x] 11.1 Build `SolutionWorkspace`, `CodeSolution` and `ChoiceSolution`
    - Add the `workspaceRegistry`, the "Your Solution" section and "Check your understanding". Wire drafts, latest submission loading, the submitting, success and error states, and the disabled button for blank code or a completed task.
    - Pass `language` to `QuizPanel`, and keep `QuizPanel` free of modal code.
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8, 11.3, 11.4, 11.5, 12.1, 14.5, 14.6, 14.7, 15.1, 15.2, 15.3, 15.4, 15.6, 16.1, 16.2, 16.4, 16.5_
  - [x] 11.2 Build `TaskPage`, update routes and add the `/solve` redirect
    - Compose the sections in the order of Requirement 18.3 and handle the invalid, not-found, loading, locked and error states.
    - Replace `TaskOverviewPage` and `SolveTaskPage` in `learning-paths.routes.tsx`, and add page and router tests.
    - _Requirements: 4.1, 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 15.5, 16.10, 18.1, 18.2, 18.3, 18.5_
  - [x] 11.3 Remove unused components and update tests
    - Delete `QuizModal`, `SolveTaskPage`, `TaskProgressSummary`, `TaskLesson`, `solveRoute` and their stories and tests when nothing else imports them.
    - Fix the remaining tests, fixtures and schemas that used the old overview.
    - _Requirements: 4.4, 4.5, 16.10, 18.4_

- [x] 12. Checkpoint: client and full check
  - Run `npm run lint`, `npm run typecheck` and `npm test` in `apps/client`, and `make lint` and `make test` in `apps/server`. Ask the user if questions arise.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2", "1.3", "7.1", "7.2"] },
    { "id": 1, "tasks": ["1.4", "7.3", "8.1", "9.1"] },
    { "id": 2, "tasks": ["2.1", "7.4", "7.5", "8.2", "9.2", "9.3", "9.4", "10.1"] },
    { "id": 3, "tasks": ["2.2", "3.1", "10.2", "10.4", "10.6"] },
    { "id": 4, "tasks": ["3.2", "3.4", "4.1", "5.1", "10.3", "10.5", "11.1"] },
    { "id": 5, "tasks": ["4.2", "5.2", "11.2"] },
    { "id": 6, "tasks": ["3.3", "4.3", "4.4", "4.5", "4.6", "5.3", "5.4", "5.5", "5.6", "5.7", "11.3"] },
    { "id": 7, "tasks": ["6"] },
    { "id": 8, "tasks": ["12"] }
  ]
}
```
