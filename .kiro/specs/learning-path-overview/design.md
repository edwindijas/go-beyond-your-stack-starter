# Design Document

## Overview

The feature adds read endpoints, one completion endpoint and an idempotent start to the `learning_paths` server feature. It replaces the placeholder `LearningPathDetail` page in the `learning-paths` client feature with a data-backed Overview_Page and Preview_Page, and adds the Task_Overview_Page.

Key decisions:

1. **Pure domain functions.** Progress, status, ordering, grouping, navigation and gap grouping live in one package-private file of the service (`services/overview.go`) as pure functions over plain structs. Controllers only decode, call the service and write the Envelope. This keeps the rules testable with property tests and out of handlers (Requirement 12.1).
2. **Persisted tasks are the source of truth for started paths.** The gap shown on the Overview_Page is built from the tasks stored for the path. Live analysis is used only to add the learning status and explanation of each concept. This keeps the page consistent with what generated the tasks even when the user's skills change later (Requirement 2.9). The Preview_Page uses the live analysis alone.
3. **Start is idempotent, guarded by a transaction and an advisory lock.** `user_path` has no unique key on `(user_id, skill_id)`, and existing rows may already hold duplicates, so a new unique index could fail to apply. The repository opens a transaction, takes `pg_advisory_xact_lock(hashtextextended(user_id || ':' || skill_id, 0))`, looks up an existing path, and creates one only if none exists. A concurrent start waits for the lock and then finds the first path. A unique index was rejected because it needs a destructive de-duplication of existing data.
4. **One small migration.** `000018_user_path_tasks_completed_at` adds `completed_at TIMESTAMPTZ NULL` and backfills `updated_at` for completed rows. No `user_concept_id` and no new table are added.
5. **Skill gap through an interface.** `GapSource` grows one method, `Analyze`, that returns a feature-local `GapAnalysis` struct. `app/gap_source.go` adapts `skill_gap` to it, so `learning_paths` never imports `skill_gap` (Requirement 12.2). `MissingConceptIDs` stays and is derived from the same adapter call.
6. **Existing start endpoint is kept.** `POST /api/v1/users/me/paths` already generates a path. It becomes idempotent and gains `created` and `next_task_id` in the response. The existing client code that reads it keeps working because fields are only added.
7. **Task identity in URLs.** `:taskId` is `user_path_tasks.id`. Every task query joins `user_path` and filters by `path_id` and `user_id`, so a task id from another path or user returns the same 404 as a missing one.

## Architecture

```mermaid
flowchart LR
  subgraph Client
    OP[Overview_Page] --> H[hooks]
    PP[Preview_Page] --> H
    TP[Task_Overview_Page] --> H
    H --> API[learningPathsApi + Zod]
  end
  API -->|JSON Envelope| R[routes]
  subgraph Server learning_paths
    R --> C[controllers]
    C --> S[services]
    S --> D[overview.go pure functions]
    S --> Repo[repositories]
    Repo --> Q[sqlc db]
  end
  S -->|GapSource| A[app/gap_source.go]
  A --> SG[skill_gap service]
  Q --> PG[(PostgreSQL)]
```

Start flow:

```mermaid
sequenceDiagram
  participant UI as Preview_Page
  participant C as Controller
  participant S as Service
  participant G as GapSource
  participant R as Repository
  UI->>C: POST /users/me/paths {target_skill_id}
  C->>S: StartPath(ctx, skillID)
  S->>G: Analyze(skillID)
  G-->>S: GapAnalysis
  S->>R: StartPath(userID, skillID, conceptIDs)
  R->>R: BEGIN, advisory lock
  R->>R: find path for user and skill
  alt path exists
    R-->>S: existing path, created=false
  else none
    R->>R: insert path and tasks
    R-->>S: new path, created=true
  end
  R->>R: COMMIT
  S-->>C: StartResult(path, created, next task id)
  C-->>UI: 200 or 201 Envelope
```

## Components and Interfaces

### Migration

`000018_user_path_tasks_completed_at.up.sql`:

```sql
ALTER TABLE user_path_tasks ADD COLUMN completed_at TIMESTAMPTZ;
UPDATE user_path_tasks SET completed_at = updated_at WHERE completed;
ALTER TABLE user_path_tasks
    ADD CONSTRAINT user_path_tasks_completed_at_consistent
    CHECK (completed OR completed_at IS NULL);
```

The `down` file drops the constraint and the column. A decision entry `D<n>` is added to `.worklog/README.md` in the same commit (Requirement 12.7).

### API (all under the existing authenticated middleware chain)

| Method and path | Purpose | Success | Errors |
|---|---|---|---|
| `POST /api/v1/users/me/paths` | Start (idempotent) | 201 new, 200 existing | 401, 404 skill, 422 invalid or empty gap or no language |
| `GET /api/v1/users/me/paths/preview?skill_id=` | Overview of an unstarted skill | 200 | 401, 404, 422 |
| `GET /api/v1/users/me/paths/{pathId}/overview` | Course, gap, progress, action | 200 | 401, 404, 422 |
| `GET /api/v1/users/me/paths/{pathId}/tasks` | Tasks in Task_Order | 200 | 401, 404, 422 |
| `GET /api/v1/users/me/paths/{pathId}/progress` | Progress, stage, next task | 200 | 401, 404, 422 |
| `GET /api/v1/users/me/paths/{pathId}/tasks/{taskId}/overview` | Task overview | 200 | 401, 404, 422 |
| `PUT /api/v1/users/me/paths/{pathId}/tasks/{taskId}` | Set `completed` | 200 | 401, 404, 422 |

The paths follow the existing `/api/v1/users/me/...` convention rather than the suggested `/learning-paths/:pathId/...`. Other methods return 405 with `Allow`. `{pathId}` and `{taskId}` are parsed with `r.PathValue` and must be positive `int64` values, otherwise 422. `preview` is registered before `{pathId}` patterns; Go's `ServeMux` prefers the more specific literal.

### Service (`features/learning_paths/services`)

```go
type GapSource interface {
    MissingConceptIDs(ctx context.Context, targetSkillID int64) ([]int64, error)
    Analyze(ctx context.Context, targetSkillID int64) (GapAnalysis, error)
}

type GapAnalysis struct {
    TargetSkill  GapSkill
    TargetLevel  string        // highest level among non-ignored concepts, "" when none
    CurrentLevel string        // user's level in the target skill, "" when none
    Sources      []GapSourceSkill // user's skills the analysis used (name, level)
    Concepts     []GapConcept  // every classified concept with status and explanation
}

func (s *Service) StartPath(ctx, skillID int64) (StartResult, error)
func (s *Service) PreviewPath(ctx, skillID int64) (Overview, error)
func (s *Service) GetOverview(ctx, pathID int64) (Overview, error)
func (s *Service) ListTasks(ctx, pathID int64) ([]TaskItem, error)
func (s *Service) GetProgress(ctx, pathID int64) (ProgressView, error)
func (s *Service) GetTaskOverview(ctx, pathID, taskID int64) (TaskOverview, error)
func (s *Service) SetTaskCompleted(ctx, pathID, taskID int64, completed bool) (TaskOverview, error)
```

`GeneratePath` is replaced by `StartPath`. The user id always comes from `middleware.UserIDFromContext`. Sentinel errors: `ErrUnauthorized`, `ErrInvalidSkill`, `ErrSkillNotFound`, `ErrTargetNoLanguage`, plus new `ErrPathNotFound`, `ErrTaskNotFound`, `ErrNothingToLearn`, `ErrInvalidID`.

Pure functions in `overview.go`:

```go
func computeProgress(tasks []TaskRow) Progress
func orderTasks(tasks []TaskRow) []TaskRow                 // sequence, then id
func statusOf(tasks []TaskRow) []TaskItem                  // current / completed / upcoming
func learningStage(tasks []TaskRow) string
func primaryAction(p Progress) string                      // start | continue | completed
func neighbours(ordered []TaskRow, id int64) (prev, next *int64, ok bool)
func groupGap(concepts []GapConcept, tasks []TaskRow) GapGroups
func buildStructure(tasks []TaskRow) []StructureGroup
func difficultyOf(tasks []TaskRow) string
func scopeOf(tasks []TaskRow) Scope
func lastActivity(tasks []TaskRow) *time.Time
```

### Repository (`features/learning_paths/repositories`)

New methods:

```go
StartPath(ctx, userID string, skillID int64, conceptIDs []int64) (StartedPath, error) // created flag
GetPath(ctx, userID string, pathID int64) (UserPath, error)               // ErrPathNotFound
ListPathTasks(ctx, userID string, pathID int64) ([]TaskRow, error)        // ErrPathNotFound when path not owned
FindPathBySkill(ctx, userID string, skillID int64) (UserPath, bool, error)
SetTaskCompleted(ctx, userID string, pathID, taskID int64, completed bool) error // ErrTaskNotFound
```

`New` takes a `db.DBTX` that may also implement `Begin(ctx) (pgx.Tx, error)`; `app` passes the `pgxpool.Pool`. A small `txBeginner` interface keeps the fake repository simple. `SetTaskCompleted` runs in one transaction: update the task, then recompute `user_path.completed` with `NOT EXISTS (incomplete task)`. `CreateUserPathWithTasks` is reused for the insert inside `StartPath`.

New sqlc queries in `queries/learning_paths.sql`:

- `LockUserSkillPath` (`SELECT pg_advisory_xact_lock(...)`).
- `GetUserPathBySkill :one` filtered by `user_id` and `skill_id`, oldest first.
- `ListUserPathTasksDetailed :many`, extending `GetUserPathTasks` with `completed_at`, `ct.expected_outcome`, `ct.description AS task_description`, and `c.parent_id`.
- `SetUserPathTaskCompleted :execrows` sets `completed` and `completed_at` (`CASE WHEN $3 THEN COALESCE(completed_at, now()) ELSE NULL END`) joined to `user_path` by `path_id` and `user_id`.
- `SyncUserPathCompleted :exec` sets `user_path.completed` from the task rows.

Generated files in `db/` are produced with `make sqlc` and never edited by hand. `CreateUserPathTask`, `UpdateUserPathTask` and `CompleteUserPathTask` keep their current behavior. `UpdateUserPathTask` and `CompleteUserPathTask` also set `completed_at` using the same expression so every write path keeps the check constraint satisfied.

### Controllers and routes

The controller adds one method per endpoint and extends `Servicer`. `mapError` maps `ErrPathNotFound` and `ErrTaskNotFound` to the same 404 message ("Learning path not found" and "Task not found"), `ErrNothingToLearn` and `ErrInvalidID` to 422. The completion body is decoded with the existing `decodeBody` (unknown fields rejected) into `struct{ Completed *bool }`; a nil pointer gives 422.

### App wiring

`app/gap_source.go` implements `Analyze` by calling `skill_gap` `Analyze` and mapping `Analysis` to `GapAnalysis`. `Analyze` computes `CurrentLevel` from the analysis `Source` of the user's own target skill when present.

### Client (`apps/client/src/features/learning-paths`)

Routes added to `learning-paths.routes.tsx`:

- `learning-path/path/:skillId` renders `PreviewPage` (the existing `:pathId` param is renamed because it holds a `skills.id`).
- `learning-path/user/:userPathId` renders `OverviewPage`.
- `learning-path/user/:userPathId/task/:taskId` renders `TaskOverviewPage`.

Files:

```
api/learningPathsApi.ts            + start, preview, overview, tasks, progress, taskOverview, setTaskCompleted
schemas/overviewSchemas.ts         Zod schemas for every new response
hooks/useOverview.ts, usePreview.ts, useTaskOverview.ts, useStartPath.ts, useSetTaskCompleted.ts
hooks/learningPathsKeys.ts         + overview, preview, tasks, taskOverview keys
utils/taskGroups.ts                splitTasks, neighbours (pure, used by the task page)
utils/paths.ts                     + taskRoute(userPathId, taskId)
components/                        LearningPathHeader, CourseOverview, SkillGapOverview, LearningProgress,
                                   PrimaryAction, TaskProgressSummary, CurrentTaskCard, UpcomingTasks,
                                   CompletedTasks, LearningPathTimeline, TaskNavigation, TaskStatusBadge
pages/                             PreviewPage, OverviewPage, TaskOverviewPage
```

Each component has `<Name>.tsx`, `<Name>.styles.ts`, `<Name>.stories.tsx` and `__tests__/<Name>.test.tsx`, and uses named exports. `LearningPathDetail`, `NewPathDetailPage`, `UserPathDetailPage` and `utils/dummyProgress.ts` are removed. `ProgressBar`, `DetailStatus`, `QueryError`, `SkillIllustration` are reused. `useStartPath` invalidates the user paths and overview keys on success and the page navigates with `taskRoute(path.id, next_task_id)`. `PreviewPage` calls `useUserPaths` and redirects with `<Navigate replace>` when a path for the skill exists (Requirement 9.10), in addition to the `has_path` flag from the preview response.

## Data Models

Server response types (JSON, snake_case):

```
Overview {
  path: { id, skill: {id,name,type,language}, completed, started_at } | null   // null in preview
  course: { name, description, language, difficulty, scope: {tasks, concepts, estimated_minutes} }
  gap: { empty, existing_skills: [{name, level}], target_skill, current_level, target_level,
         groups: { basic: [GapConcept], intermediate: [...], advanced: [...] },
         known: [GapConcept], how_addressed: string }
  progress: Progress
  stage: "basic"|"intermediate"|"advanced"|"completed"|"not_started"
  action: "start"|"continue"|"completed"
  next_task_id: int|null
  has_path: bool          // preview only
}
GapConcept { id, name, description, level, category, learning_status, learning_action, explanation, addressed }
Progress { total_tasks, completed_tasks, remaining_tasks, progress_percentage, last_activity_at|null }
TaskItem { id, position, status: "current"|"completed"|"upcoming", completed, completed_at|null,
           concept: {id,name,description,level,category}, task: {title,difficulty,estimated_minutes,expected_outcome,type}|null }
TaskOverview { task: TaskItem, path: {id,name}, progress: Progress, current: TaskItem|null,
               previous_task_id|null, next_task_id|null, upcoming: [TaskItem], completed: [TaskItem],
               structure: [{category, level, total, completed, concepts: [{id,name,completed}]}] }
StartResult { path: {...}, created: bool, task_count, next_task_id }
```

`how_addressed` is a generated sentence: "This path covers N of M gap concepts across L levels with T tasks." `progress_percentage` is a float rounded to one decimal place in the response only. The stage `not_started` applies only to the preview.

Task rows read from the database:

```go
type TaskRow struct {
    ID, PathID, ConceptID int64
    TaskID *int64
    Sequence int
    Completed bool
    CompletedAt *time.Time
    ConceptName, ConceptDescription, ConceptCategory string
    ConceptLevel string        // basic | intermediate | advanced
    ConceptParentID *int64
    TaskTitle, TaskType, TaskDifficulty, ExpectedOutcome *string
    EstimatedMinutes *int32
}
```

## Error Handling

| Condition | Result |
|---|---|
| No user in context | 401 `Unauthorized` |
| Path missing, foreign, or task not in that path | 404, same body for every cause |
| Non-positive or non-numeric id | 422 |
| Unknown field or missing `completed` | 422 |
| Empty gap or no seeded tasks on start | 422 `Nothing to learn`, no rows created |
| Skill missing | 404 `Skill not found` |
| Target skill has no language | 422 |
| Unsupported method | 405 with `Allow` |
| Database or transaction failure | 500 generic message, cause logged, transaction rolled back |

The client maps `ApiError` status 404 to the not-found state, any other failure to the error state with a retry button, and start failures to an inline message with the button left enabled. Responses that fail Zod parsing raise `ApiError('Unexpected response from the server', 200)`, as the existing API module does.

Legacy rows with `task_id = NULL` are handled by the `LEFT JOIN`: task-definition fields are null and the UI falls back to the concept name and description.

## Testing Strategy

Server (Go 1.23, `testing`, `pgregory.net/rapid` with `-rapid.checks=100` at minimum):

- **Property tests** in `services/overview_prop_test.go` for the pure functions, with generators for task lists (random lengths, sequences, completion flags, levels, timestamps) and gap analyses.
- **Service tests** with a new `features/learning_paths/internal/fakerepo` for ownership isolation, start idempotence, completion rules and error mapping.
- **Database tests** with `internal/testdb` for the start transaction (single path under concurrent calls, rollback on failure), sequence ordering, the `completed_at` check constraint and the migration backfill. `migrations_test.go` covers the up and down of `000018`.
- **Controller tests** with `httptest` for status codes, Envelope shape, 405 `Allow` headers, 401 and 422 inputs.
- Query ownership is exercised by the property in P12 against the real database.

Client (Vitest, Testing Library, `fast-check`, tests in `__tests__/`):

- Component tests for each new component and the three pages with mocked API modules: loading, error, not-found, empty gap, `start`, `continue` and `completed` actions, start flow with pending and failure, upcoming and completed lists, navigation controls.
- Property tests for `utils/taskGroups.ts` (P3 and P4 on the client).
- Storybook stories for each new component.
- Responsive layout is verified manually in Storybook viewports, since jsdom has no layout.

Criteria not covered by a property are covered by example, edge-case, integration or smoke tests. UI behavior (Requirements 8, 9 and 10) uses Testing Library example tests, and Requirement 8.9 has no automated test.

Final checks: `make lint`, `make test`, `npm run lint`, `npm run typecheck`, `npm test`.

## Correctness Properties

### Property 1: Progress arithmetic

*For any* list of task rows, `total_tasks` equals the list length, `completed_tasks` equals the number of rows with `completed` true, `remaining_tasks` equals `total_tasks - completed_tasks`, and `progress_percentage` equals `completed_tasks / total_tasks * 100` when `total_tasks > 0` and 0 otherwise, always between 0 and 100.

**Validates: Requirements 1.6, 3.1, 3.2, 3.3, 3.4, 3.5, 3.9**

### Property 2: Stage and primary action

*For any* list of task rows, the primary action is `start` when the list is empty, `completed` when every row is completed, and `continue` otherwise. The learning stage is `completed` when the action is `completed`, and otherwise the concept level of the first incomplete row in Task_Order.

**Validates: Requirements 1.7, 3.6**

### Property 3: Order and status partition

*For any* list of task rows in any input order, ordering yields rows sorted by `sequence` then `id`, and the result is identical for every permutation of the input. When at least one row is incomplete, exactly one row has status `current`, it is the first incomplete row, every completed row has status `completed`, and every other row has status `upcoming`. The three status sets are disjoint and their union is the whole list.

**Validates: Requirements 5.1, 5.3, 5.4, 6.2**

### Property 4: Task navigation

*For any* ordered task list and any task in it at index `i`, the previous id is the id at `i-1` (null when `i = 0`) and the next id is the id at `i+1` (null when `i` is the last index). For an id not in the list, navigation reports not found.

**Validates: Requirements 6.4, 6.5, 10.8**

### Property 5: Gap grouping and addressed marker

*For any* gap concept list and task list, every concept placed in a group appears in exactly one group, the group matches its level, concepts with status `ignore` appear only in the known list, the output contains only concepts from the gap or the task concepts, and a concept is marked addressed exactly when at least one task references it.

**Validates: Requirements 2.4, 2.5, 2.6, 2.7**

### Property 6: Difficulty and scope

*For any* non-empty task list, the difficulty equals the highest concept level by rank, the task count equals the list length, the concept count equals the number of distinct concept ids, and the estimated minutes equal the sum over rows that have a task definition.

**Validates: Requirements 1.4, 1.5**

### Property 7: Last activity

*For any* task list with optional completion times, the last activity equals the latest `completed_at` among completed rows, and is null when none has a value.

**Validates: Requirements 3.8**

### Property 8: Structure counts

*For any* task list, the sum of group totals equals the number of tasks, the sum of group completed counts equals the number of completed tasks, and each task appears in exactly one group.

**Validates: Requirements 6.3**

### Property 9: Start idempotence

*For any* user, skill and gap, calling start any number of times (including concurrently) leaves exactly one path for that user and skill, the task rows after the first call stay unchanged by later calls, and only the first call reports `created` true.

**Validates: Requirements 4.4, 4.5**

### Property 10: Completion invariants

*For any* sequence of complete and uncomplete operations on the tasks of a path, `user_path.completed` equals "every task is completed" after each operation, a task's `completed_at` is non-null exactly when its `completed` is true, and marking a completed task completed again leaves its `completed_at` unchanged.

**Validates: Requirements 7.2, 7.3, 7.4, 7.5**

### Property 11: Reads do not mutate

*For any* sequence of read requests (overview, tasks, progress, task overview, preview), the stored `user_path` and `user_path_tasks` rows are identical before and after.

**Validates: Requirements 7.1**

### Property 12: Cross-user isolation

*For any* two distinct users and any path and tasks owned by the first, every read and write endpoint called as the second user returns the same 404 body as for a nonexistent id, and the first user's rows are unchanged.

**Validates: Requirements 1.8, 5.7, 6.6, 11.3**

### Property 13: Client task grouping

*For any* task list, the client helper `splitTasks` returns upcoming, current and completed groups that match Property 3's partition, and `neighbours` matches Property 4.

**Validates: Requirements 10.2, 10.5, 10.6, 10.8**

