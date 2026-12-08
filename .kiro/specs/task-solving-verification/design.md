# Design Document

## Overview

A task is completed only when the server accepts a correct answer to its multiple-choice question. The client gets the question without the answer, posts one option id, and receives a verdict. The old `PUT .../tasks/{taskId}` endpoint that wrote a caller-supplied `completed` flag is removed.

Key decisions:

- **Two new endpoints in the existing `learning_paths` feature**, same layering (routes, controller, service, repository): `GET .../tasks/{taskId}/question` and `POST .../tasks/{taskId}/answer`. The `PUT .../tasks/{taskId}` route stays registered with no allowed methods, so it answers 405 instead of 404.
- **Snippets move into the database.** One migration adds `concept_snippets`, seeded from `snippets.json` by the existing concepts seeder. Options and explanations are then resolved by SQL, with no file access at request time. This is the only schema change.
- **Question selection.** The question whose `language` equals the path skill's `language_slug`. Fallback: `answer.reference_language` of the task definition.
- **No answer leakage.** A question response has option ids and code only. The option `source` pointer is never sent, because it names the language and concept of the correct snippet. An incorrect verdict carries the explanation of the chosen option only, so a wrong answer does not reveal the right one.
- **Completion is a single idempotent write.** `CompleteUserPathTask` sets `completed = true` and keeps an existing `completed_at`. No code path sets `completed` to false.
- **One shared client panel.** `QuizPanel` and its hooks serve both the modal on the lesson page and the solve page.
- **Lesson page is reduced.** The task overview response keeps its shape, because the dashboard, path overview and tests use it, and gains a `detail` object. The lesson and solve pages simply stop rendering the lists.

## Architecture

```mermaid
sequenceDiagram
    participant UI as QuizPanel (modal or solve page)
    participant API as Controller
    participant Svc as Service
    participant Repo as Repository
    participant DB as PostgreSQL
    UI->>API: GET /paths/{p}/tasks/{t}/question
    API->>Svc: GetQuestion(ctx, p, t)
    Svc->>Repo: GetTaskQuiz(user, p, t)
    Repo->>DB: task, skill language, multiple_choice
    Svc->>Repo: ListSnippets(pointers of options)
    Svc-->>UI: question text, options {id, code}
    UI->>API: POST /paths/{p}/tasks/{t}/answer {option_id}
    API->>Svc: SubmitAnswer(ctx, p, t, optionID)
    Svc->>Repo: GetTaskQuiz(...)
    Svc->>Svc: compare with correct_option_id
    alt correct
        Svc->>Repo: CompleteTask(user, p, t) [one transaction]
        Repo->>DB: set completed, keep completed_at, sync user_path.completed
    end
    Svc-->>UI: verdict {correct, explanation, overview if correct}
```

Dependency rules hold: the feature imports `shared/response`, `app/errors` and `app/middleware` only. The seeder change stays in `features/concepts`. The client stays inside `features/learning-paths`, and `components/Modal` is reused.

## Components and Interfaces

### Database

Migration `000019_create_concept_snippets`:

```sql
CREATE TABLE concept_snippets (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    concept_id  BIGINT      NOT NULL REFERENCES programming_concepts (id) ON DELETE CASCADE,
    language    TEXT        NOT NULL,
    code        TEXT        NOT NULL,
    description TEXT        NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT concept_snippets_concept_language_key UNIQUE (concept_id, language),
    CONSTRAINT concept_snippets_code_not_blank CHECK (code ~ '\S'),
    CONSTRAINT concept_snippets_description_not_blank CHECK (description ~ '\S'),
    CONSTRAINT concept_snippets_language_format CHECK (language ~ '^[a-z0-9+#_-]+$')
);
CREATE TRIGGER concept_snippets_set_updated_at
    BEFORE UPDATE ON concept_snippets
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

The down migration drops the table. Existing tables are not altered.

### Seeder (`features/concepts`)

- A `UpsertConceptSnippets` sqlc query takes parallel arrays (`concept_ids`, `languages`, `codes`, `descriptions`) and uses `ON CONFLICT (concept_id, language) DO UPDATE`.
- `plan.go` builds one snippet row per language entry of each loaded concept, using the `catalogue.Snippets` the loader already reads. `apply.go` upserts them after concepts, in batches like tasks. Rows whose language is no longer in the file are deleted for that concept.
- A blank `code` or `description` fails the plan with an error that names the concept code.

### Server queries (`features/learning_paths/queries`)

- `GetTaskQuizSource :one`. For `path_id`, `task_id` and `user_id`, returns `ct.multiple_choice`, `ct.answer`, `ut.completed` and `s.language_slug`, joined through `user_path_tasks`, `user_path`, `skills` and `concept_tasks`. No row means not found, whatever the reason.
- `ListSnippetsByPointers :many`. Takes arrays of concept codes and languages, joins `programming_concepts` and `concept_snippets`, and returns `concept_code`, `concept_name`, `language`, `code`, `description`.
- `CompleteUserPathTaskInPath :execrows`. Sets `completed = TRUE` and `completed_at = COALESCE(completed_at, now())` where `id`, `path_id` and the owner match. It never writes `FALSE`.
- `GetTaskDetail :one`. Returns `description`, `question` and `hints` of the definition.
- Removed: `SetUserPathTaskCompleted`. `SyncUserPathCompleted` stays. `UpdateUserPathTask`, `CompleteUserPathTask` and `UpdateUserPath` belong to the skills-routes feature or other callers, so they are not touched unless the compiler shows they are unused here.

sqlc output is regenerated with `make sqlc`.

### Repository

```go
type QuizSource struct {
    Completed         bool
    SkillLanguage     string          // may be empty
    ReferenceLanguage string
    Questions         []QuizQuestion  // decoded multiple_choice
}
type QuizQuestion struct {
    Language        string
    Question        string
    CorrectOptionID string
    Options         []QuizOption
}
type QuizOption struct {
    ID     string
    Source SnippetRef // {ConceptCode, Language}
}
type Snippet struct { ConceptName, Language, Code, Description string }

GetQuizSource(ctx, userID string, pathID, taskID int64) (QuizSource, error) // ErrTaskNotFound
ListSnippets(ctx, refs []SnippetRef) (map[SnippetRef]Snippet, error)
CompleteTask(ctx, userID string, pathID, taskID int64) error                // replaces SetTaskCompleted
```

`CompleteTask` runs in `inTx`: the guarded update, then `SyncUserPathCompleted`. A zero-row update returns `ErrTaskNotFound`. `GetTaskDetail` fields are added to `TaskRow` (the `TaskDescription` field already exists) so the overview reads them without another call; `question` and `hints` are added to the task-list query.

### Service

```go
GetQuestion(ctx, pathID, taskID int64) (Question, error)
SubmitAnswer(ctx, pathID, taskID int64, optionID string) (Verdict, error)
```

- `selectQuestion(src QuizSource) (QuizQuestion, bool)` is a pure function: match `SkillLanguage`, else `ReferenceLanguage`, else not found.
- `GetQuestion` resolves each option's snippet and returns `{question, options: [{id, code}]}`. A missing snippet row is an internal error.
- `SubmitAnswer` validates the id against the question's options, compares with `CorrectOptionID`, and builds the explanation from the snippet the chosen option points to: `"<Concept name> in <language>: <description>"`. On a correct answer it calls `CompleteTask`, then rebuilds the task overview with the existing `taskOverview` helper. On an incorrect answer it returns the explanation and a nil overview.
- `SetTaskCompleted` is deleted from the service, `Servicer` and fake repository.

### HTTP

| Route | Method | Success | Errors |
|---|---|---|---|
| `/api/v1/users/me/paths/{pathId}/tasks/{taskId}/question` | GET | 200 `Question` | 401, 404, 405 |
| `/api/v1/users/me/paths/{pathId}/tasks/{taskId}/answer` | POST | 200 `Verdict` | 401, 404, 405, 413, 422 |
| `/api/v1/users/me/paths/{pathId}/tasks/{taskId}` | any | none | 405 |

Request: `{"option_id": "b"}`, decoded with the existing strict `decodeBody` (unknown fields give 422). Response data:

```json
// Question
{ "question": "Which snippet ...?", "options": [ { "id": "a", "code": "..." } ] }
// Verdict
{ "correct": false, "explanation": "...", "task": null }
{ "correct": true,  "explanation": "...", "task": { /* TaskOverview */ } }
```

`mapTaskError` already hides whether a task, path or owner is the cause. A new `ErrQuestionNotFound` maps to 404 "Question not found". A new `ErrInvalidOption` maps to 422 "option_id is not an option of this question".

The `TaskOverview` JSON gains `detail: { description, question, hints }` (null when the row has no definition). `answer` and `multiple_choice` are never selected into the response structs.

### Client (`features/learning-paths`)

```
api/learningPathsApi.ts       + getQuestion, submitAnswer   - setTaskCompleted
schemas/quizSchemas.ts        questionSchema, verdictSchema
hooks/useQuestion.ts          useQuery
hooks/useSubmitAnswer.ts      useMutation, invalidates on correct
hooks/useSetTaskCompleted.ts  deleted (and its test)
components/QuizPanel.tsx      (+ .styles.ts, story, tests)
components/QuizModal.tsx      Modal + QuizPanel (+ .styles.ts, story, tests)
components/TaskLesson.tsx     lesson content, Submit Task, completed state
pages/TaskOverviewPage.tsx    lesson page, reduced
pages/SolveTaskPage.tsx       new
utils/paths.ts                + solveRoute(userPathId, taskId)
learning-paths.routes.tsx     + { path: 'learning-path/user/:userPathId/task/:taskId/solve' }
```

- `QuizPanel` props: `pathId`, `taskId`, `nextTaskId`, `completed`, `onSolved?`. It owns the selection and verdict state. Phases: `loading`, `error`, `answering`, `submitting`, `incorrect`, `correct`.
- `QuizModal` wraps the existing `Modal`. While a submission is pending it sets `dismissOnBackdrop={false}` and ignores close. `Modal` gains an optional `dismissOnEscape` prop (default true) so Escape can be blocked too. Its story and tests are updated.
- `useSubmitAnswer` on a correct verdict invalidates `overview`, `userPaths`, `tasks`, `progress`, `taskOverviews` and the dashboard query. Importing the dashboard key from `@/features/dashboard` is not allowed across features, so the hook uses the literal prefix through a constant `learningPathsKeys.dashboard`, with a comment naming the dashboard feature as its owner. The implementation task confirms the real prefix in `dashboardKeys.ts`.
- `TaskOverviewPage` renders `TaskProgressSummary`, the back link and `TaskLesson`. It drops `CurrentTaskCard`, `TaskNavigation`, `UpcomingTasks`, `CompletedTasks` and `LearningPathTimeline` from this page. Those components stay because other pages and stories use them. Any component left unused after this change is reported, not deleted.
- `SolveTaskPage` shows the title, concept description, task description, expected outcome and hints from `detail`, then `QuizPanel`.
- Completed state, on both pages: a badge and a link to `taskRoute(pathId, next_task_id)`, or to `userPathRoute(pathId)` when there is none.

## Data Models

Stored data is unchanged apart from `concept_snippets`. `concept_tasks.multiple_choice` keeps its current shape. Go types decode it with `encoding/json`. A question with no options, or an option without an `id` or `source`, is treated as corrupt data and gives a 500.

Zod:

```ts
questionSchema = z.object({
  question: z.string(),
  options: z.array(z.object({ id: z.string(), code: z.string() })).min(2),
});
verdictSchema = z.object({
  correct: z.boolean(),
  explanation: z.string(),
  task: taskOverviewSchema.nullable(),
});
```

## Error Handling

| Condition | Response |
|---|---|
| Not signed in | 401 |
| Path or task missing, in another path, or owned by another user | 404 "Task not found" (same body) |
| No definition or no question for the task | 404 "Question not found" |
| Body not JSON | 400 |
| Unknown field, missing or empty `option_id`, id not in the question | 422, no state change |
| Body over 1 KiB | 413 |
| Option source with no snippet row, database error | 500 generic message, cause logged |
| Wrong answer | 200 with `correct: false` (not an error) |

Concurrent correct submissions are safe: the update is idempotent and `COALESCE` keeps the first `completed_at`. A failure in `SyncUserPathCompleted` rolls back the task update. On the client, a failed question load shows the message and a retry. A failed submission keeps the selection and allows a resubmit.

## Testing Strategy

**Server (property tests with `pgregory.net/rapid`, at least 100 iterations each; example and DB tests with `testing`).** Service properties use `features/learning_paths/internal/fakerepo`. Repository and HTTP checks use `internal/testdb`. Rapid generators produce questions with 2 to 8 options, random option ids, random language sets and random submission sequences.

- Seeder: idempotence (property), blank fields rejected (property), foreign key and unique key (example).
- HTTP: 401, 404, 405, 413, 422, envelope shape, `PUT` gives 405, `detail` present, an end-to-end run that submits a wrong answer and then the right one.
- Transaction: a failure injected into the path sync leaves the task open (example).

**Client (Vitest, Testing Library, `fast-check` at 100 runs where noted).** Component states of `QuizPanel`, `QuizModal`, `TaskLesson`, `TaskOverviewPage` and `SolveTaskPage` use example tests with a mocked API module (fixtures in `__tests__/testdata`). Property tests cover radio-group single selection, the submitted id, and Zod schema behaviour. Storybook stories are added for each new reusable component. UI rendering is not covered by property tests.

Run `make lint`, `make test`, `npm run lint`, `npm run typecheck` and `npm test` at the end.

## Correctness Properties

*A property is a rule that must hold for every valid input of the system.*

### Property 1: Verdict equals comparison with the stored answer

*For any* stored question and *for any* option id that belongs to it, the service returns `correct` true if and only if the id equals `correct_option_id` of that question.

**Validates: Requirements 4.1, 4.9, 5.4**

### Property 2: Incorrect submissions change nothing

*For any* task state and *for any* incorrect option id, submitting it leaves `completed`, `completed_at`, the task sequence and the set of tasks of the path unchanged, and the verdict has `correct` false and a non-empty explanation.

**Validates: Requirements 5.1, 6.2, 6.7, 6.8**

### Property 3: Completion is monotonic and keeps its timestamp

*For any* sequence of submissions, correct or incorrect, on one task, `completed` never changes from true to false, and once set, `completed_at` never changes.

**Validates: Requirements 6.4, 6.6, 6.7**

### Property 4: A correct submission completes the task and updates progress

*For any* path with open tasks and *for any* open task, a correct submission sets that task completed, increases `completed_tasks` by exactly one, decreases `remaining_tasks` by one, and leaves every other task unchanged.

**Validates: Requirements 6.1, 6.5**

### Property 5: Responses never leak the answer

*For any* stored question, the serialised question response contains no `correct_option_id` key, no option `source` pointer and no snippet description. The serialised task overview contains no `answer`, `multiple_choice` or `correct_option_id` key. *For any* incorrect submission, the serialised verdict contains neither the correct option id as a value of `correct_option_id` nor the explanation of any option other than the chosen one.

**Validates: Requirements 3.2, 5.2, 11.2**

### Property 6: Question selection by language

*For any* set of questions with distinct languages, *for any* skill language and reference language, `selectQuestion` returns the question of the skill language when present, otherwise the question of the reference language when present, otherwise not found.

**Validates: Requirements 3.3, 3.4**

### Property 7: Explanation comes from the chosen option

*For any* option of a question, the explanation of a submission of that option contains the stored description of the snippet that the option's source points to.

**Validates: Requirements 5.3**

### Property 8: Ownership isolation

*For any* user, path and task such that the path or task does not belong to the user, both the question request and the submission give the same not-found result as for a missing task, and no task in the system changes.

**Validates: Requirements 3.6, 4.5**

### Property 9: Invalid submissions are rejected without effect

*For any* request body that has an unknown field, a missing or empty `option_id`, or an `option_id` that is not an option of the question, the API responds 422 and no task changes.

**Validates: Requirements 4.3, 4.4**

### Property 10: Question options carry id and code

*For any* stored question whose snippets exist, the question response lists every option once, in stored order, each with its id and the code of its snippet, and nothing else.

**Validates: Requirements 3.1**

### Property 11: Snippet seeding is idempotent and complete

*For any* valid set of `snippets.json` files, after one seeding run the table holds exactly one row per concept and language entry with the file's code and description, and a second run changes nothing.

**Validates: Requirements 1.2, 1.3**

### Property 12: Blank snippet fields are rejected

*For any* snippet entry whose `code` or `description` is empty or whitespace, the seeder returns an error naming the concept and writes nothing.

**Validates: Requirements 1.4**

### Property 13: Quiz panel keeps a single selection and submits it

*For any* question with n options and *for any* sequence of option clicks, exactly one radio is checked after the first click, and submitting posts the id of the last clicked option.

**Validates: Requirements 8.4, 8.6**

### Property 14: Response schemas accept valid shapes and reject missing fields

*For any* generated question or verdict object, the Zod schema accepts it, and removing any required field makes the schema reject it.

**Validates: Requirements 8.16**
