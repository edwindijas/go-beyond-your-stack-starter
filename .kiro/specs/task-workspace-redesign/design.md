# Design Document

## Overview

The task page becomes a learning workspace: header, "About this task", "Your Challenge", hints, "Your Solution", a compact task navigator and a verification panel. The server starts to enforce task order. Code submissions are stored as `pending` so that a later LLM verification has data to work on.

Key decisions:

1. **One access function on the server.** A pure function `computeAccess(tasks)` in `services/task_access.go` returns `completed`, `current` or `locked` for every task. The overview, question, answer and both submission endpoints call one guard, `requireAccessible`. The client never decides access. It only renders what the server returns.
2. **Locked is 403 with the current task id. Foreign and missing tasks are 404.** A locked task is the caller's own, so naming the current task leaks nothing. `apperrors.AppError` gets an optional `Data` field so that the envelope can carry the id.
3. **The overview shrinks.** The task overview drops `progress`, `current`, `upcoming`, `completed` and `structure`. It gains `access`, `definition` (languages, reference language, type, flags), compact `previous` and `next` references and `current_task_id`. Other endpoints do not change. This is a breaking change for the overview response only, and its two client consumers (`TaskOverviewPage`, `SolveTaskPage`) are rewritten here. `SubmitAnswer` embeds a task overview in the verdict, so the verdict uses the same slim type.
4. **A code-writing task completes through its multiple-choice question for now.** Every catalogue task has such a question. Without it, the Current_Task of a code-writing task would block the path until AI verification exists. The page shows the editor and, below it, "Check your understanding". A code Submission never completes a task.
5. **Code editor: CodeMirror 6.** No editor library is installed. CodeMirror 6 gives syntax highlighting, line numbers, indentation and accessibility. Language packs load on demand (`@codemirror/lang-python`, `lang-java`, `lang-cpp`, `lang-go`). The alternative, a `<textarea>` with a highlight overlay, is smaller but has known caret and scroll sync problems and weak keyboard behaviour. This adds `@codemirror/state`, `@codemirror/view`, `@codemirror/commands`, `@codemirror/language` and the four language packs to `apps/client/package.json`.
6. **Drafts live in React state, in a reducer.** No browser storage (rule: tokens and data stay out of it, and Requirement 11.5). The latest stored Submission is the only persisted draft.
7. **Quiz modal and `/solve` page are removed.** `/solve` redirects to the task route. `QuizPanel` stays and is embedded in the workspace. `QuizModal`, `SolveTaskPage`, `TaskProgressSummary`, `TaskLesson` and `solveRoute` are deleted if nothing else uses them. `CurrentTaskCard`, `UpcomingTasks`, `CompletedTasks` and `LearningPathTimeline` belong to the path overview page and stay.

## Architecture

```mermaid
flowchart LR
  subgraph Client
    TP[TaskPage] --> LH[LessonHeader]
    TP --> TB[TaskBrief]
    TP --> HP[HintsPanel]
    TP --> SW[SolutionWorkspace]
    TP --> TN[TaskNavigator]
    TP --> LN[LockedNotice]
    SW --> CE[CodeEditor]
    SW --> LS[LanguageSelector]
    SW --> QP[QuizPanel]
    SW --> VP[VerificationPanel]
  end
  subgraph Server
    C[controllers] --> S[Service]
    S --> A[computeAccess / requireAccessible]
    S --> R[Repository]
    R --> DB[(user_path_tasks, concept_tasks, task_submissions)]
  end
  TP -- GET overview --> C
  SW -- POST/GET submissions --> C
  QP -- GET question / POST answer --> C
```

Access flow for every task endpoint:

```mermaid
sequenceDiagram
  participant U as Client
  participant C as Controller
  participant S as Service
  participant R as Repository
  U->>C: request(pathId, taskId)
  C->>S: method(ctx, pathId, taskId)
  S->>R: GetPath(user, pathId)
  R-->>S: path or ErrPathNotFound
  S->>R: ListPathTasks(user, pathId)
  S->>S: computeAccess(tasks)
  alt task not in path
    S-->>C: ErrTaskNotFound (404)
  else access is locked
    S-->>C: TaskLockedError{CurrentTaskID} (403)
  else
    S->>S: run the endpoint
  end
```

## Components and Interfaces

### Server

**`services/task_access.go`** (new)

```go
type Access string

const (
	AccessCompleted Access = "completed"
	AccessCurrent   Access = "current"
	AccessLocked    Access = "locked"
)

// computeAccess maps each task id to its Access. Tasks are taken in Task_Order.
func computeAccess(ordered []TaskRow) map[int64]Access

// TaskLockedError means the task comes after the Current_Task.
type TaskLockedError struct{ CurrentTaskID int64 }
func (e *TaskLockedError) Error() string

// requireAccessible loads the path and tasks, returns the task row and its Access,
// ErrTaskNotFound when the task is not in the path, and *TaskLockedError when locked.
func (s *Service) requireAccessible(ctx context.Context, uid string, pathID, taskID int64) (TaskRow, []TaskRow, Access, error)
```

Rule: `completed` if the row is completed; else `current` if it is the first incomplete row in Task_Order; else `locked`. A completed row after the current one is `completed` (data can have it). When no row is incomplete, every row is `completed`.

**`services/overview_service.go`** changes: `GetTaskOverview` and `taskOverview` call `requireAccessible` first. The new response type:

```go
type TaskOverview struct {
	Task          TaskView       `json:"task"`
	Path          TaskPathRef    `json:"path"`
	Access        Access         `json:"access"`
	CurrentTaskID *int64         `json:"current_task_id"`
	Previous      *TaskNeighbour `json:"previous"`
	Next          *TaskNeighbour `json:"next"`
	Position      TaskPosition   `json:"position"`
}
type TaskView struct { // fields of the Task_Definition that the learner may see
	ID, Concept (name, description, level, category), Completed, CompletedAt,
	Definition *TaskDefinitionView // nil without a definition
}
type TaskDefinitionView struct {
	Title, Type, Difficulty string
	EstimatedMinutes        int32
	Description, Question, ExpectedOutcome string
	Hints, Tags, Languages  []string
	ReferenceLanguage       string
	HasChoiceQuestion       bool
}
type TaskNeighbour struct {
	ID     int64   `json:"id"`
	Title  *string `json:"title"`  // nil when the neighbour is locked
	Access Access  `json:"access"`
}
type TaskPosition struct{ Index, Total int } // "Task 3 of 12" for the navigator label only
```

`TaskPosition` is the only count in the response. It labels the navigator ("Task 3 of 12"), which Requirement 5.1 asks for ("current Task position"). The Task_Page shows it as text and never as a bar or percentage. `TaskDefinitionView` has no `answer` or `multiple_choice` member, so the type cannot carry them.

`TaskRow` gains `Languages []string`, `ReferenceLanguage *string`, `Tags []string`, `HasChoiceQuestion bool`. The query `ListUserPathTasksDetailed` adds `ct.tags`, `ct.answer->'languages'`, `ct.answer->>'reference_language'` and `jsonb_array_length(ct.multiple_choice) > 0`. `make sqlc` regenerates `db/`.

**`services/quiz.go`** changes: `GetQuestion(ctx, pathID, taskID, language string)` and `SubmitAnswer` call `requireAccessible`. `language == ""` keeps the current selection. A non-empty `language` must be in `answer.languages` (else `ErrInvalidLanguage`, 422) and selects that language's question. `SubmitAnswer` keeps selecting the question by skill language, then reference language. When the learner picked another language in the workspace, the client sends it in the answer body field `language` (optional). The server applies the same rule as for the question, so that the verified question is the one that was shown.

**`services/submissions.go`** (new)

```go
type Submission struct {
	ID        int64
	Language  string
	Code      string
	Status    string // always "pending" in this feature
	CreatedAt time.Time
}
func (s *Service) CreateSubmission(ctx, pathID, taskID int64, language, code string) (Submission, error)
func (s *Service) LatestSubmission(ctx, pathID, taskID int64) (Submission, error) // ErrSubmissionNotFound
```

`CreateSubmission` order of checks: user, ids, `requireAccessible` (404/403), Task has a definition of type `code-writing` (else 422), access is not `completed` (else `ErrTaskCompleted`, 409), language in `Languages`, `code` has a non-space character and at most 20000 runes (else 422), then insert. It never calls `CompleteTask`.

**Repository** gains `CreateSubmission(ctx, userID, pathID, taskID, conceptID, language, code) (Submission, error)` and `LatestSubmission(ctx, userID, pathID, taskID) (Submission, bool, error)`. Both filter on `user_id`. `features/learning_paths/internal/fakerepo` implements them for service tests.

**Controllers and routes**

| Route | Methods | Notes |
|---|---|---|
| `/{pathId}/tasks/{taskId}/overview` | GET | slim overview, 403 when locked |
| `/{pathId}/tasks/{taskId}/question?language=` | GET | optional `language` |
| `/{pathId}/tasks/{taskId}/answer` | POST | body `{option_id, language?}` |
| `/{pathId}/tasks/{taskId}/submissions` | POST | body `{language, code}`, 201 |
| `/{pathId}/tasks/{taskId}/submissions/latest` | GET | 404 "Submission not found" when none |

`mapError` adds: `*TaskLockedError` gives 403 "Complete your current task first" with `Data = {"current_task_id": id}`; `ErrInvalidLanguage` and `ErrInvalidSubmission` give 422; `ErrTaskCompleted` gives 409; `ErrSubmissionNotFound` gives 404. `mapTaskError` keeps folding `ErrPathNotFound` into `ErrTaskNotFound`. The submissions body is decoded with the existing `decodeBody`, so unknown fields give 422. The size cap `maxBodyBytes` must allow 20000 runes (80000 bytes worst case). It is raised for this route only, with a `decodeBodyLimit` variant.

**`app/errors`**: `AppError` gets `Data any` and `NewWithData(status, message, data, cause)`. `WriteError` passes `Data` to `response.Write`. Existing callers are unchanged.

**Migration `000020_create_task_submissions`**

```sql
CREATE TABLE task_submissions (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    path_id    BIGINT      NOT NULL,
    task_id    BIGINT      NOT NULL REFERENCES user_path_tasks (id) ON DELETE CASCADE,
    concept_id BIGINT      NOT NULL REFERENCES programming_concepts (id) ON DELETE RESTRICT,
    language   TEXT        NOT NULL CHECK (language ~ '\S'),
    code       TEXT        NOT NULL CHECK (code ~ '\S'),
    status     TEXT        NOT NULL DEFAULT 'pending'
               CHECK (status IN ('pending', 'verified', 'rejected')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX task_submissions_task_idx ON task_submissions (task_id, user_id, created_at DESC, id DESC);
```

The migration implementer confirms the `users.id` table and column name against `000001` and drops the `path_id` column if the task row already identifies the path. The down migration is `DROP TABLE task_submissions;`. The table has no update or delete query.

### Client (`apps/client/src`)

New or changed, all under `features/learning-paths` unless noted:

| Unit | Role |
|---|---|
| `pages/TaskPage.tsx` (replaces `TaskOverviewPage`, `SolveTaskPage`) | Parses ids, calls `useTaskOverview`, renders the states and the sections in order |
| `components/LessonHeader` | Back link, breadcrumb, concept name and description, level and minutes, completed indicator |
| `components/TaskNavigator` | Previous, "Task i of n", next, locked indicator |
| `components/TaskBrief` + `utils/taskIntro.ts` | "About this task" (`buildTaskIntro(definition, conceptName)`) and "Your Challenge" |
| `components/HintsPanel` | Collapsible hints, individual and "Show all" |
| `components/SolutionWorkspace` | Selects interfaces from `workspaceRegistry`, owns drafts |
| `components/solution/CodeSolution`, `ChoiceSolution` | The two registered interfaces |
| `components/LanguageSelector` | `<select>` from `languages`, labels from `languageLabels.ts` |
| `components/VerificationPanel` | Shows a `VerificationResult` or the pending state |
| `components/LockedNotice` | Message and "Go to Current Task" button |
| `hooks/useSubmitCode`, `hooks/useLatestSubmission` | Mutation and query for submissions |
| `hooks/useQuestion` | Gains a `language` argument and key |
| `hooks/useDrafts` + `utils/drafts.ts` | Reducer for per-language drafts |
| `schemas/taskSchemas.ts` | Zod: slim overview, submission request and response, verification result |
| `src/components/CodeEditor` | Reusable CodeMirror wrapper with story and tests |
| `features/auth` `ApiError` | Gains optional `data`, set from the error envelope, so that the 403 body reaches the page |

`workspaceRegistry`:

```ts
type WorkspaceEntry = (props: WorkspaceProps) => ReactNode;
const registry: Record<string, WorkspaceEntry> = { 'code-writing': CodeSolution };
// ChoiceSolution is added when hasChoiceQuestion is true, for any type.
```

`CodeEditor` props: `value`, `language`, `onChange`, `disabled`, `label`, `minLines = 15`, `placeholder`. It loads the language pack through `import()` keyed by `language` and falls back to plain text for an unknown id. It does not import from `features`.

`useDrafts` state: `{ language: string; drafts: Record<string, string> }`. Actions: `edit(text)`, `switchLanguage(lang)`, `load(language, code)` (used once for the latest submission, ignored after the first edit). `initialLanguage(languages, reference)` is a pure function in `utils/drafts.ts`.

`TaskPage` states, in order: invalid ids or 404 gives not-found; pending gives skeleton; 403 with `data.current_task_id` gives `LockedNotice`; other error gives `QueryError` with retry; success renders the sections. A `submit` 403 sets the same locked state through the query cache (invalidate the overview).

Routes: `{ path: 'learning-path/user/:userPathId/task/:taskId', element: <TaskPage /> }` and `{ path: '.../solve', element: <Navigate> }` implemented with a small `SolveRedirect` component that reads params and replaces to the task route.

## Data Models

Overview JSON (client Zod schema `taskOverviewSchema`, replaces the old one):

```json
{
  "task": { "id": 12, "completed": false, "completed_at": null,
    "concept": { "name": "Memory Management", "description": "...", "level": "advanced", "category": "memory" },
    "definition": { "title": "Practise: Memory Management", "type": "code-writing", "difficulty": "advanced",
      "estimated_minutes": 35, "description": "...", "question": "...", "expected_outcome": "...",
      "hints": ["..."], "tags": ["memory"], "languages": ["python","java","cpp","go"],
      "reference_language": "python", "has_choice_question": true } },
  "path": { "id": 3, "name": "C#" },
  "access": "current",
  "current_task_id": 12,
  "previous": { "id": 11, "title": "Practise: Stacks", "access": "completed" },
  "next": { "id": 13, "title": null, "access": "locked" },
  "position": { "index": 3, "total": 12 }
}
```

Submission JSON: request `{ "language": "python", "code": "..." }`; response `{ "id": 5, "language": "python", "status": "pending", "created_at": "..." }`; latest adds `"code"`.

`VerificationResult` (client only, no endpoint yet):

```ts
{ status: 'pending' | 'verified' | 'rejected'; outcome_achieved: boolean; feedback: string;
  strengths: string[]; improvements: string[]; suggestions: string[]; recommendations: string[] }
```

The `title` of a locked `next` neighbour is `null`. A locked task's own 403 body carries only `current_task_id`.

## Error Handling

| Condition | Response | Client behaviour |
|---|---|---|
| No session | 401 | Existing refresh and sign-in flow |
| Bad id | 422 | Not-found state |
| Foreign path or task, or missing | 404, same body | Not-found state with link to listing |
| Locked task | 403 + `current_task_id` | `LockedNotice` with "Go to Current Task" |
| Unknown field, bad language, blank or long code, wrong task type | 422 | Inline error, drafts kept |
| Submission to a completed task | 409 | Inline message, button disabled while completed |
| No latest submission | 404 "Submission not found" | Treated as "no draft", no error shown |
| Network or 5xx | envelope message | Inline error with retry, drafts kept |

Server 500 responses keep the generic message. Hints, descriptions and Verification text render as React text nodes, never as HTML.

## Testing Strategy

- **Property tests, Go (`pgregory.net/rapid`, at least 100 iterations each):** access computation, locked refusal, foreign-task indistinguishability, answer leak, neighbours, submission validation, storage round trip, completion unchanged, per-user isolation, language parameter. They use `fakerepo`, and `testdb` for repository round trips.
- **Property tests, client (`fast-check`, at least 100 runs, `*.prop.test.ts(x)` in `__tests__/`):** navigator links, task intro, hints, language selection, drafts, verification schema.
- **Example tests:** components (header, brief, workspace states, locked notice, verification panel), hooks with mocked API, router (`/solve` redirect, locked flow), migration up and down, controller routes (405, 401, 409, 201).
- **Not property-tested:** layout, theme and visual hierarchy (checked in Storybook and by lint), `CodeEditor` highlighting (example tests plus story, because CodeMirror needs a real layout engine), configuration.
- Test files follow the `__tests__/` rule and fixtures go in `testdata/`. `make test`, `make lint`, `npm run lint`, `typecheck` and `test` must pass.

## Correctness Properties

A property is a statement that holds for all valid inputs.

### Property 1: Task access classification

*For any* ordered task list with arbitrary `completed` flags, `computeAccess` gives `completed` to every completed task, `current` to exactly the first incomplete task when one exists, and `locked` to every other incomplete task. When no task is incomplete, every task is `completed`.

**Validates: Requirements 1.1, 1.3, 1.4, 1.5, 1.6**

### Property 2: Foreign and missing tasks are indistinguishable

*For any* two users, any path and any task id, a request for a task that is missing, in another path or in another user's path gives the same 404 response body.

**Validates: Requirements 1.7**

### Property 3: Invalid ids are rejected

*For any* `pathId` or `taskId` that is not a positive integer, each task endpoint responds 422 and changes nothing.

**Validates: Requirements 1.8**

### Property 4: Locked tasks are refused without leaking or changing anything

*For any* path and any locked task, the overview, question, answer, submission and latest-submission endpoints respond 403 with `current_task_id` equal to the first incomplete task. The response body contains none of the locked task's title, question, expected outcome, hints or snippet code, and the stored tasks and submissions are unchanged.

**Validates: Requirements 2.1, 2.2, 2.3, 2.4, 14.3**

### Property 5: Task data never exposes answer metadata

*For any* task definition with any `answer` source and `correct_option_id`, and any valid `language` query parameter, the serialized overview and question responses contain neither `answer.source`, any `correct_option_id`, nor any Option `source` pointer.

**Validates: Requirements 3.3, 16.3**

### Property 6: Neighbour references

*For any* ordered task list and any task in it, `previous` and `next` are the adjacent tasks in Task_Order with their computed access, and `title` is null exactly when that neighbour is locked.

**Validates: Requirements 3.4, 3.5**

### Property 7: Navigator links follow access

*For any* previous or next neighbour with any access value, the navigator renders a link to it if and only if its access is not `locked`, and always renders a link to an existing previous task.

**Validates: Requirements 5.2, 5.3, 5.4**

### Property 8: Task intro is built from fields and does not copy the question

*For any* task definition, `buildTaskIntro` returns non-empty text that does not contain the definition's `description` or `question` as a substring.

**Validates: Requirements 7.2**

### Property 9: Hints reveal only what was asked

*For any* list of hints and any sequence of "reveal hint i" actions, the visible hint texts are exactly those revealed. After "Show all hints", every hint is visible. Before any action, none is visible.

**Validates: Requirements 8.3, 8.4, 8.5**

### Property 10: Language selector and initial language

*For any* non-empty `languages` list and any `reference_language`, the selector options equal `languages` in order, and the initial language is the `reference_language` when it is in the list and the first language otherwise.

**Validates: Requirements 10.1, 10.2, 10.3, 10.4**

### Property 11: Drafts are kept per language

*For any* sequence of edit and switch-language actions, the draft of each language equals the last text edited while that language was selected, and switching away and back restores it.

**Validates: Requirements 11.1, 11.2**

### Property 12: Invalid submissions are rejected and not stored

*For any* body that has an extra field, a language outside `answer.languages`, code that is empty or whitespace, or code longer than 20000 characters, the submissions endpoint responds 422 and stores nothing.

**Validates: Requirements 12.4, 12.5, 12.6, 12.7**

### Property 13: Valid submissions are stored as pending and read back

*For any* valid language and code, `CreateSubmission` stores a row with status `pending` and the same code, `LatestSubmission` returns the last stored submission of a sequence, earlier submissions remain unchanged, and the task's `completed` and `completed_at` and every other task are unchanged.

**Validates: Requirements 12.9, 12.11, 13.7, 14.1, 17.7**

### Property 14: Completed tasks refuse submissions

*For any* completed task and any valid language and code, the submissions endpoint responds 409 and stores nothing.

**Validates: Requirements 12.12**

### Property 15: Submissions are private to their user

*For any* two users who both submit to their own tasks, each user's latest submission is that user's own and never the other's.

**Validates: Requirements 14.4**

### Property 16: Question language parameter

*For any* language in `answer.languages`, the question endpoint returns the question stored for that language, and for any language outside the list it responds 422.

**Validates: Requirements 16.7, 16.8**

### Property 17: Verification result round trip

*For any* valid `VerificationResult`, serializing it to JSON and parsing it with the Zod schema gives an equal value, and the panel renders each non-empty list and omits each empty one.

**Validates: Requirements 17.1, 17.2, 17.5**
