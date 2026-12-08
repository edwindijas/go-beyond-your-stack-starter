# Implementation Plan: Task Solving and Verification

## Overview

Server work comes first (snippets table, repository, service, HTTP), then the client (data layer, shared quiz panel, modal, pages). Property tests are optional and follow the design properties one to one. Run commands from `apps/server/` for the Go work and from `apps/client/` for the client work.

## Tasks

- [x] 1. Store snippets in the database
  - [x] 1.1 Add migration `000019_create_concept_snippets` with its down migration
    - Create `concept_snippets` as in the design, with the unique key, the not-blank checks, the foreign key and the `updated_at` trigger
    - The down migration drops the table. No other table changes
    - Extend `migrations/migrations_test.go` to check the table, the foreign key, the unique key and the down migration
    - _Requirements: 1.5, 1.6, 1.7_
  - [x] 1.2 Seed snippets from `snippets.json`
    - Add `UpsertConceptSnippets` and a stale-row delete to `features/concepts/queries`, then run `make sqlc`
    - Build snippet rows in `seeds/plan.go` from the loaded catalogue and upsert them in `seeds/apply.go` in batches
    - Fail the plan with the concept code when `code` or `description` is blank
    - Example tests with `seeds/testdata` fixtures: rows match entries, a removed language is deleted
    - Run `make seed` against the dev database to confirm the real catalogue loads
    - _Requirements: 1.1, 1.2, 1.3, 1.4_
  - [x] 1.3 Write property test for snippet seeding
    - **Property 11: Snippet seeding is idempotent and complete**
    - **Validates: Requirements 1.2, 1.3**
  - [x] 1.4 Write property test for blank snippet fields
    - **Property 12: Blank snippet fields are rejected**
    - **Validates: Requirements 1.4**

- [x] 2. Checkpoint: database and seeder
  - Run `make migrate-up`, `make seed` and `make test`. Ask the user if questions arise.

- [x] 3. Repository layer
  - [x] 3.1 Add learning_paths queries and regenerate sqlc
    - Add `GetTaskQuizSource`, `ListSnippetsByPointers`, `CompleteUserPathTaskInPath` and the task detail columns (`description`, `question`, `hints`) to the task list query
    - Remove `SetUserPathTaskCompleted`. Run `make sqlc`
    - _Requirements: 3.1, 6.3, 6.6, 7.4, 11.3, 12.2_
  - [x] 3.2 Implement repository methods
    - Add `GetQuizSource`, `ListSnippets` and `CompleteTask` (guarded update plus `SyncUserPathCompleted` in one `inTx`)
    - Decode `multiple_choice` and treat a question with no options, or an option without `id` or `source`, as corrupt data
    - Remove `SetTaskCompleted` from the `Repository` interface
    - Add the matching behaviour to `internal/fakerepo`
    - _Requirements: 3.1, 3.5, 6.1, 6.3, 6.4, 7.4_
  - [x] 3.3 Write repository DB tests
    - Test with `internal/testdb`: quiz source lookup, ownership miss, snippet resolution, completion keeps `completed_at`, a failure injected into the path sync rolls back the task update
    - _Requirements: 1.1, 6.3, 6.4_

- [x] 4. Service layer
  - [x] 4.1 Implement question selection and `GetQuestion`
    - Pure `selectQuestion`: skill language, then reference language, then not found
    - Return the question text and options with `id` and `code` only
    - Add `ErrQuestionNotFound`; a missing snippet row is an internal error
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 3.9_
  - [x] 4.2 Implement `SubmitAnswer`
    - Validate the option id, compare with `CorrectOptionID` from the database, build the explanation from the chosen option's snippet
    - Add `ErrInvalidOption`. On a correct answer call `CompleteTask`, then build the task overview. On an incorrect answer change nothing
    - _Requirements: 4.1, 4.4, 4.5, 4.6, 4.9, 5.1, 5.3, 5.4, 5.5, 6.1, 6.2, 6.5, 6.7_
  - [x] 4.3 Remove blind completion from the service
    - Delete `SetTaskCompleted` from `Service`, `Servicer` and tests that call it, and replace those tests with ones for the new behaviour
    - _Requirements: 7.2, 7.4, 12.6_
  - [x] 4.4 Write property test for question selection
    - **Property 6: Question selection by language**
    - **Validates: Requirements 3.3, 3.4**
  - [x] 4.5 Write property test for the verdict
    - **Property 1: Verdict equals comparison with the stored answer**
    - **Validates: Requirements 4.1, 4.9, 5.4**
  - [x] 4.6 Write property test for incorrect submissions
    - **Property 2: Incorrect submissions change nothing**
    - **Validates: Requirements 5.1, 6.2, 6.7, 6.8**
  - [x] 4.7 Write property test for monotonic completion
    - **Property 3: Completion is monotonic and keeps its timestamp**
    - **Validates: Requirements 6.4, 6.6, 6.7**
  - [x] 4.8 Write property test for progress after completion
    - **Property 4: A correct submission completes the task and updates progress**
    - **Validates: Requirements 6.1, 6.5**
  - [x] 4.9 Write property test for answer leakage
    - **Property 5: Responses never leak the answer**
    - **Validates: Requirements 3.2, 5.2, 11.2**
  - [x] 4.10 Write property test for explanations
    - **Property 7: Explanation comes from the chosen option**
    - **Validates: Requirements 5.3**
  - [x] 4.11 Write property test for ownership isolation
    - **Property 8: Ownership isolation**
    - **Validates: Requirements 3.6, 4.5**
  - [x] 4.12 Write property test for question options
    - **Property 10: Question options carry id and code**
    - **Validates: Requirements 3.1**

- [x] 5. HTTP layer
  - [x] 5.1 Add controller handlers, routes and error mapping
    - `GetQuestion` and `SubmitAnswer` handlers using `pathAndTaskIDs` and `decodeBody` with a `submitAnswerRequest{OptionID}` body
    - Register `.../question` (GET) and `.../answer` (POST) behind the auth middleware. Keep `.../tasks/{taskId}` registered with no allowed methods so it answers 405
    - Map `ErrQuestionNotFound` to 404 and `ErrInvalidOption` to 422; remove the `SetTaskCompleted` handler and request type
    - _Requirements: 3.5, 3.6, 3.7, 3.8, 4.2, 4.3, 4.4, 4.7, 4.8, 7.1, 12.1_
  - [x] 5.2 Add `detail` to the task overview
    - Add `detail` with `description`, `question` and `hints` of the requested task to `TaskOverview`. Leave list items unchanged
    - Never select `answer` or `multiple_choice` into response types
    - _Requirements: 11.1, 11.2, 11.3, 7.5_
  - [x] 5.3 Write HTTP tests
    - 401, 404 (foreign path and task, same body), 405 (including `PUT` on the old route), 413, 422 and envelope checks for both endpoints
    - End-to-end: wrong answer leaves the task open, then the right answer completes it and the overview and dashboard counts update
    - `detail` present and no answer keys in the overview body
    - _Requirements: 3.7, 3.8, 3.9, 4.7, 4.8, 5.4, 7.1, 7.5, 11.1, 12.1_
  - [x] 5.4 Write property test for invalid submissions
    - **Property 9: Invalid submissions are rejected without effect**
    - **Validates: Requirements 4.3, 4.4**

- [x] 6. Checkpoint: server complete
  - Run `make lint` and `make test`. Ask the user if questions arise.

- [x] 7. Client data layer
  - [x] 7.1 Add schemas and API functions
    - `schemas/quizSchemas.ts` with `questionSchema` and `verdictSchema`; add `detail` to `taskOverviewSchema`
    - Add `getQuestion` and `submitAnswer` to `learningPathsApi`, using `parseData`
    - Tests in `api/__tests__` and `schemas/__tests__`
    - _Requirements: 8.16, 11.1_
  - [x] 7.2 Add hooks
    - `useQuestion` (`useQuery`, no retry) and `useSubmitAnswer` (`useMutation`); on a correct verdict invalidate overview, userPaths, tasks, progress, taskOverviews and the dashboard prefix
    - Confirm the dashboard key prefix in `dashboardKeys.ts` and add `learningPathsKeys.dashboard`
    - Tests in `hooks/__tests__`
    - _Requirements: 8.1, 8.6, 8.13_
  - [x] 7.3 Write property test for response schemas
    - **Property 14: Response schemas accept valid shapes and reject missing fields**
    - **Validates: Requirements 8.16**

- [x] 8. Client components
  - [x] 8.1 Add `dismissOnEscape` to `Modal`
    - Optional prop, default true. Update the story and tests in `__tests__`
    - _Requirements: 9.5_
  - [x] 8.2 Build `QuizPanel`
    - Phases `loading`, `error`, `answering`, `submitting`, `incorrect`, `correct`; radio group with code per option; Submit Answer, Try again and retry actions; explanation and success state; next-task or path link after a correct verdict
    - Styles in `QuizPanel.styles.ts` with `Styled` names and theme tokens, a story and tests in `__tests__`
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7, 8.8, 8.9, 8.10, 8.11, 8.12, 8.14, 8.15_
  - [x] 8.3 Write property test for the quiz panel
    - **Property 13: Quiz panel keeps a single selection and submits it**
    - **Validates: Requirements 8.4, 8.6**
  - [x] 8.4 Build `QuizModal`
    - Wrap `Modal` around `QuizPanel`; block close, backdrop and Escape while a submission is pending
    - Story and tests
    - _Requirements: 9.2, 9.3, 9.5_
  - [x] 8.5 Build `TaskLesson`
    - Lesson fields, the Submit Task button, the completed badge and the next-task or path link
    - Story and tests
    - _Requirements: 2.1, 2.5, 2.7, 2.8_

- [x] 9. Pages and routes
  - [x] 9.1 Refactor the learning page
    - `TaskOverviewPage` renders the back link, `TaskProgressSummary`, `TaskLesson` and `QuizModal`, and drops the lists, timeline, navigation and the completion toggle
    - Delete `useSetTaskCompleted`, its test and `learningPathsApi.setTaskCompleted`. Report components left unused
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 2.7, 2.8, 2.9, 7.3, 9.1, 9.3, 9.4_
  - [x] 9.2 Add the solve page and route
    - `SolveTaskPage` with title, concept and task description, expected outcome, hints, `QuizPanel` and a link back to the lesson
    - Add `solveRoute` to `utils/paths.ts` and register `learning-path/user/:userPathId/task/:taskId/solve`
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6_
  - [x] 9.3 Write page and router tests
    - Update `TaskOverviewPage` and router tests: no lists, Submit Task opens the modal, no navigation before a correct verdict, completed state after success, solve route renders, invalid ids show not-found
    - _Requirements: 2.2, 2.4, 9.1, 9.4, 10.1, 10.5, 12.6_

- [x] 10. Worklog and docs
  - Add decisions to `.worklog/README.md` with the next free ids: snippets table, verification endpoints and retirement of `PUT`, question selection and answer hiding. Commit each with a `Decision: Dn` trailer when the first code that carries it is committed
  - Note the new endpoints in `apps/server/README.md`
  - _Requirements: 12.7_

- [x] 11. Final checkpoint
  - Run `make lint`, `make test`, `npm run lint`, `npm run typecheck` and `npm test`. Ask the user if questions arise.
  - _Requirements: 12.6_

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1"] },
    { "id": 1, "tasks": ["1.2"] },
    { "id": 2, "tasks": ["1.3", "1.4"] },
    { "id": 3, "tasks": ["2"] },
    { "id": 4, "tasks": ["3.1"] },
    { "id": 5, "tasks": ["3.2"] },
    { "id": 6, "tasks": ["3.3", "4.1"] },
    { "id": 7, "tasks": ["4.2"] },
    { "id": 8, "tasks": ["4.3", "4.4", "4.5", "4.6", "4.7", "4.8", "4.9", "4.10", "4.11", "4.12"] },
    { "id": 9, "tasks": ["5.1", "5.2"] },
    { "id": 10, "tasks": ["5.3", "5.4"] },
    { "id": 11, "tasks": ["6"] },
    { "id": 12, "tasks": ["7.1"] },
    { "id": 13, "tasks": ["7.2", "7.3"] },
    { "id": 14, "tasks": ["8.1"] },
    { "id": 15, "tasks": ["8.2"] },
    { "id": 16, "tasks": ["8.3", "8.4", "8.5"] },
    { "id": 17, "tasks": ["9.1"] },
    { "id": 18, "tasks": ["9.2"] },
    { "id": 19, "tasks": ["9.3"] },
    { "id": 20, "tasks": ["10"] },
    { "id": 21, "tasks": ["11"] }
  ]
}
```
