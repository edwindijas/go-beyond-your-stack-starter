# Implementation Plan: Learning Path Overview and Task Overview

## Overview

The plan adds the `completed_at` migration and sqlc queries, then the pure domain functions, repository, service and HTTP layer of `learning_paths`, then the client data layer, components and pages. Server property tests use `pgregory.net/rapid`. Client property tests use `fast-check`. Client tests live in `__tests__/` folders. Run `make sqlc` after editing queries and never edit generated files by hand.

## Tasks

- [x] 1. Database migration and queries
  - [x] 1.1 Add migration `000018_user_path_tasks_completed_at` (up and down)
    - Add nullable `completed_at`, backfill from `updated_at` for completed rows, add the `completed OR completed_at IS NULL` check constraint, and drop both in the down file
    - Extend `migrations/migrations_test.go` with up, backfill and down cases using fixtures in `migrations/testdata/`
    - Add the worklog decision entry to `.worklog/README.md` in the same commit
    - _Requirements: 7.6, 7.7, 12.7_
  - [x] 1.2 Add and regenerate sqlc queries
    - Add `LockUserSkillPath`, `GetUserPathBySkill`, `ListUserPathTasksDetailed`, `SetUserPathTaskCompleted` and `SyncUserPathCompleted` to `features/learning_paths/queries/learning_paths.sql`
    - Make `UpdateUserPathTask` and `CompleteUserPathTask` set `completed_at` so the check constraint holds
    - Run `make sqlc`
    - _Requirements: 3.8, 4.5, 7.2, 7.3, 7.4, 7.5, 11.3, 11.5_

- [x] 2. Domain functions in the service
  - [x] 2.1 Create `services/overview.go` with types and pure functions
    - Implement `computeProgress`, `orderTasks`, `statusOf`, `learningStage`, `primaryAction`, `neighbours`, `groupGap`, `buildStructure`, `difficultyOf`, `scopeOf`, `lastActivity` and the course description builder
    - _Requirements: 1.2, 1.3, 1.4, 1.5, 1.7, 2.4, 2.5, 2.6, 2.7, 2.8, 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.8, 5.3, 6.3, 6.4, 6.5_
  - [x] 2.2 Write property test for progress arithmetic and stage
    - **Property 1: Progress arithmetic**
    - **Property 2: Stage and primary action**
    - **Validates: Requirements 1.6, 1.7, 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 3.9**
  - [x] 2.3 Write property test for order, status partition and navigation
    - **Property 3: Order and status partition**
    - **Property 4: Task navigation**
    - **Validates: Requirements 5.1, 5.3, 5.4, 6.2, 6.4, 6.5**
  - [x] 2.4 Write property test for gap grouping
    - **Property 5: Gap grouping and addressed marker**
    - **Validates: Requirements 2.4, 2.5, 2.6, 2.7**
  - [x] 2.5 Write property test for scope, last activity and structure
    - **Property 6: Difficulty and scope**
    - **Property 7: Last activity**
    - **Property 8: Structure counts**
    - **Validates: Requirements 1.4, 1.5, 3.8, 6.3**

- [x] 3. Repository
  - [x] 3.1 Extend the repository and its transaction support
    - Add `StartPath`, `GetPath`, `FindPathBySkill`, `ListPathTasks` and `SetTaskCompleted` with `ErrPathNotFound` and `ErrTaskNotFound`
    - Run start under a transaction with the advisory lock and reuse `CreateUserPathWithTasks` for the insert
    - Run `SetTaskCompleted` and `SyncUserPathCompleted` in one transaction
    - Pass the pool from `app` so the repository can begin transactions
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.10, 5.5, 7.2, 7.3, 7.4, 7.5, 11.3_
  - [x] 3.2 Create `features/learning_paths/internal/fakerepo`
    - In-memory repository that enforces ownership, order and the completion rules for service and controller tests
    - _Requirements: 11.3, 13.1_
  - [x] 3.3 Write database tests with `internal/testdb`
    - Cover single path under concurrent starts, rollback on failure, sequence order, a task without definition, completed_at behavior and ownership scoping
    - **Property 9: Start idempotence** (database level)
    - **Property 10: Completion invariants** (database level)
    - **Validates: Requirements 4.1, 4.2, 4.3, 4.4, 4.5, 4.10, 7.2, 7.3, 7.4, 7.5, 11.3**

- [x] 4. Service and gap adapter
  - [x] 4.1 Extend `GapSource` and the app adapter
    - Add `Analyze` and the `GapAnalysis` types to the service package
    - Implement them in `app/gap_source.go` by mapping `skill_gap` results, deriving target level and current level, and keeping `MissingConceptIDs`
    - Add adapter tests for error mapping and level derivation
    - _Requirements: 2.1, 2.2, 2.3, 2.9, 12.2_
  - [x] 4.2 Implement the service methods
    - Add `StartPath` (replacing `GeneratePath`), `PreviewPath`, `GetOverview`, `ListTasks`, `GetProgress`, `GetTaskOverview` and `SetTaskCompleted`
    - Build the started-path gap from stored tasks and enrich it with live analysis status; build the preview from the analysis alone
    - Return `ErrNothingToLearn` for an empty gap or no seeded tasks, and validate ids
    - _Requirements: 1.1, 1.2, 1.6, 1.7, 1.8, 1.9, 1.10, 2.1, 2.2, 2.3, 2.8, 4.1, 4.4, 4.6, 4.7, 4.8, 4.9, 5.1, 5.2, 5.6, 5.7, 6.1, 6.6, 6.7, 7.1, 7.8, 11.3_
  - [x] 4.3 Write service tests with `fakerepo`
    - Cover overview loading, skill gap content, start with no tasks, duplicate start, continue, next task, fully completed path, empty gap, removed task definition and another user's path
    - **Property 9: Start idempotence**
    - **Property 10: Completion invariants**
    - **Property 11: Reads do not mutate**
    - **Property 12: Cross-user isolation**
    - **Validates: Requirements 1.8, 4.4, 5.7, 6.6, 7.1, 7.2, 7.3, 7.4, 7.5, 11.3, 13.1, 13.2**

- [x] 5. Checkpoint - server domain
  - Run `make sqlc`, `make lint` and `make test`. Ask the user if questions arise.

- [x] 6. HTTP layer
  - [x] 6.1 Add controllers and routes
    - Add handlers and routes for preview, overview, tasks, progress, task overview and the completion update, and extend `POST /api/v1/users/me/paths` with `created` and `next_task_id`
    - Parse `{pathId}` and `{taskId}` with `r.PathValue`, return 405 with `Allow`, map the new sentinel errors, and decode the completion body with unknown fields rejected
    - Wire the pool and the extended gap source in `app` and `learning_paths.go`
    - _Requirements: 1.9, 4.6, 4.7, 4.8, 4.9, 5.7, 6.6, 6.7, 7.8, 7.9, 11.1, 11.2, 11.4, 12.1_
  - [x] 6.2 Write controller tests with `httptest`
    - Cover status codes, Envelope shape, 401, 404 bodies identical for missing and foreign ids, 405 `Allow`, invalid ids and the invalid completion body
    - _Requirements: 1.8, 1.9, 6.6, 6.7, 7.9, 11.1, 11.2, 11.4, 13.1_

- [x] 7. Client data layer
  - [x] 7.1 Add schemas, API functions, keys and hooks
    - Create `schemas/overviewSchemas.ts` and extend `learningPathsApi.ts` with start, preview, overview, tasks, progress, task overview and completion calls
    - Add `useOverview`, `usePreview`, `useTaskOverview`, `useStartPath` and `useSetTaskCompleted`, extend `learningPathsKeys.ts`, and invalidate overview, user paths and task keys after mutations
    - Add `taskRoute` to `utils/paths.ts`
    - _Requirements: 8.1, 9.2, 9.4, 12.3_
  - [x] 7.2 Add `utils/taskGroups.ts` with a `fast-check` property test
    - Implement `splitTasks` and `neighbours`
    - **Property 13: Client task grouping**
    - **Validates: Requirements 10.2, 10.5, 10.6, 10.8, 13.4**
  - [x] 7.3 Write tests for schemas, API functions and hooks
    - Cover valid and invalid response parsing, `ApiError` mapping, query invalidation and the start mutation
    - _Requirements: 12.3, 13.3_

- [x] 8. Client components
  - [x] 8.1 Build overview components
    - Create `TaskStatusBadge`, `LearningPathHeader`, `CourseOverview`, `LearningProgress` and `PrimaryAction` with `.styles.ts` files, stories and `__tests__/` tests
    - `PrimaryAction` renders "Start Learning", "Continue Learning" or "Learning Completed" with "Review completed concepts", and disables the button while pending
    - _Requirements: 8.1, 9.1, 9.3, 9.6, 9.8, 12.4, 12.5_
  - [x] 8.2 Build `SkillGapOverview`
    - Show existing skills, target skill and levels, concepts grouped by level with an addressed indicator, known concepts, the `how_addressed` text and the empty-gap state
    - Add styles, story and tests
    - _Requirements: 2.8, 8.2, 8.3, 8.4, 12.4, 12.5_
  - [x] 8.3 Build task overview components
    - Create `TaskProgressSummary`, `CurrentTaskCard`, `UpcomingTasks`, `CompletedTasks`, `LearningPathTimeline` and `TaskNavigation` with styles, stories and tests
    - Make the current task visually distinct, disable missing previous and next controls, and show empty and completed states
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7, 10.8, 10.9, 10.14, 10.15, 12.4, 12.5_

- [x] 9. Pages and routes
  - [x] 9.1 Build `PreviewPage` and `OverviewPage`
    - Show loading, error with retry, not-found and empty-gap states
    - On start: disable the button, show the confirmation, navigate to the next task, and keep the button enabled with an inline message on failure
    - Redirect `PreviewPage` to the overview when a path for the skill exists
    - Continue and review navigate without creating tasks
    - _Requirements: 8.1, 8.2, 8.4, 8.5, 8.6, 8.7, 8.9, 9.2, 9.3, 9.4, 9.5, 9.7, 9.9, 9.10_
  - [x] 9.2 Build `TaskOverviewPage`
    - Compose the new components with loading, error with retry, not-found, completed and empty states, and navigation to selected tasks
    - _Requirements: 10.1, 10.10, 10.11, 10.12, 10.13, 10.14, 10.15_
  - [x] 9.3 Update routes and remove placeholders
    - Register `learning-path/path/:skillId`, `learning-path/user/:userPathId` and `learning-path/user/:userPathId/task/:taskId`
    - Delete `LearningPathDetail`, `NewPathDetailPage`, `UserPathDetailPage`, `utils/dummyProgress.ts` and their tests, and update `index.ts` and any imports
    - _Requirements: 8.8, 12.3_
  - [x] 9.4 Write page tests
    - Cover the three primary action states, the start flow including pending and failure, continue without a creating request, the redirect, upcoming and completed lists, task navigation and all loading, error, not-found and empty states
    - _Requirements: 8.5, 8.6, 8.7, 9.1, 9.2, 9.3, 9.5, 9.6, 9.7, 9.8, 9.9, 9.10, 10.8, 10.10, 10.11, 10.12, 10.13, 13.3_

- [x] 10. Final checkpoint
  - Run `make lint`, `make test`, `npm run lint`, `npm run typecheck` and `npm test`, confirm the worklog entry exists, and ask the user if questions arise.
  - _Requirements: 12.6, 12.7_

## Notes

- Property tests use at least 100 iterations and carry the property number in the test name.
- The concept lesson and task execution page is out of scope. "Start Task" and "Continue Task" open the task overview.
- Commits that carry the migration decision end with a `Decision: Dn` trailer.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "2.1", "7.1", "7.2"] },
    { "id": 1, "tasks": ["1.2", "2.2", "2.3", "2.4", "2.5", "7.3", "8.1", "8.2", "8.3"] },
    { "id": 2, "tasks": ["3.1", "3.2", "4.1", "9.1", "9.2"] },
    { "id": 3, "tasks": ["3.3", "4.2", "9.3"] },
    { "id": 4, "tasks": ["4.3", "6.1", "9.4"] },
    { "id": 5, "tasks": ["5", "6.2"] },
    { "id": 6, "tasks": ["10"] }
  ]
}
```
