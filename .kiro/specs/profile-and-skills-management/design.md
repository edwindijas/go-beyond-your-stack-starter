# Design Document

## Overview

This feature adds the Profile_Page at `/settings/profile`, evolves the existing `user_skills` table and feature, and adds a small `profile` server feature that returns the user and their skills in one response.

### Key decisions

| Decision | Choice | Reason |
|---|---|---|
| Table | Evolve `user_skills` with migration 000012 | The table, its UUID keys, its feature and its tests already exist. A second `CREATE TABLE` would fail. |
| Level column | `skill_level VARCHAR(20)` with a CHECK, as the brief specifies, not a Postgres enum | Matches the brief. The old `proficiency_level` enum type is dropped. |
| Old fields | Drop `years_of_experience` and `proficiency_level` | The brief defines a new shape. The client has no UI for them, so no consumer is lost. |
| Profile endpoint | New `features/profile` with `GET`/`PUT /api/v1/users/me/profile` | Reading `users` and `user_skills` together would break the rule that a feature must not import another feature. A new feature with its own sqlc package owns the join. |
| Available skills | `GET /api/v1/users/me/skills/available` in the `user_skills` feature | It depends on `user_skills` rows, so it belongs there. |
| Locked enforcement | One SQL statement per write: `... WHERE id = $1 AND user_id = $2 AND NOT locked`. On zero rows the repository runs a second read to tell "locked" from "not found" | The lock check and the write cannot be separated by a concurrent change. The second read only picks the error. |
| Locked HTTP status | 409 Conflict | The request is valid but conflicts with the state of the resource. |
| Bio and email | Bio not built, email read-only | `users` has no bio column. Email change needs verification that does not exist. |
| Client API access | Export `apiRequest`, `ApiError` and `authKeys` from `@/features/auth` | The profile feature may import only the public `index.ts` of auth. This reuses cookie auth and the single-flight refresh (D18). |
| Client feature | New `features/profile`, route moved out of `features/settings` | Settings may not import another feature. `/settings/skills` becomes a redirect. |
| Modal | New reusable `components/Modal` | No modal exists. Three modals share focus handling and ARIA. |

## Architecture

```mermaid
flowchart LR
  subgraph Client
    PP[ProfilePage] --> H[profile hooks<br/>React Query]
    H --> A[profile api + Zod]
    A --> R[apiRequest from auth]
  end
  R -->|cookie auth| MW[Authenticate + RequireJSONContentType]
  subgraph Server
    MW --> PR[profile routes/controller/service/repo]
    MW --> UR[user_skills routes/controller/service/repo]
    PR --> DB[(users, user_skills, skills)]
    UR --> DB
  end
```

Server flow stays routes → controllers → services → repositories. `app/app.go` registers one new registrar, `profile.RegisterRoutes(pool, authFeature.Verifier)`.

### Server layout

```
features/profile/
  profile.go          RegisterRoutes(conn, verifier)
  routes/ controllers/ services/ repositories/
  db/ queries/profile.sql
  internal/fakerepo, internal/testdb
features/user_skills/   (changed)
  queries/user_skills.sql   skill_level, locked, ListAvailableSkills
  repositories/ services/ controllers/ routes/ internal/fakerepo
migrations/000012_user_skills_level_and_lock.{up,down}.sql
sqlc.yaml               new `profile` block
```

### Client layout

```
src/components/Modal/        Modal.tsx, Modal.styles.ts, Modal.stories.tsx, index.ts, __tests__/
src/features/profile/
  api/profileApi.ts          get/update profile, list available, add/update/remove skill
  schemas/profileSchemas.ts  Zod: profile response, edit form, skill forms
  hooks/                     useProfile, useUpdateProfile, useAvailableSkills,
                             useAddSkill, useUpdateSkill, useRemoveSkill
  components/                ProfileDetails, SkillsSection, SkillRow, EditProfileModal,
                             AddSkillModal, EditSkillModal, StatusMessage (each with .styles.ts)
  pages/ProfilePage.tsx
  skillLevels.ts             value/label table
  profile.routes.tsx         exports profileRoutes (settings/profile)
  index.ts
```

Each folder has a `__tests__/` for its tests.

## Components and interfaces

### Migration 000012

Up (single transaction, golang-migrate runs each file in one):

```sql
ALTER TABLE user_skills
    ADD COLUMN skill_level VARCHAR(20) NOT NULL DEFAULT 'basic',
    ADD COLUMN locked      BOOLEAN     NOT NULL DEFAULT FALSE;

UPDATE user_skills SET skill_level = CASE proficiency_level::text
    WHEN 'beginner'     THEN 'basic'
    WHEN 'intermediate' THEN 'intermediate'
    ELSE 'advanced' END;      -- advanced, expert

ALTER TABLE user_skills
    ADD CONSTRAINT user_skills_level_check
        CHECK (skill_level IN ('basic', 'intermediate', 'advanced')),
    DROP CONSTRAINT user_skills_years_range,
    DROP COLUMN proficiency_level,
    DROP COLUMN years_of_experience;
DROP TYPE proficiency_level;
```

Down recreates the type and both columns, maps `basic`→`beginner`, keeps the other two, and drops `skill_level`, `locked` and the check. `years_of_experience` returns as NULL, because the data is gone.

Kept as is: UUID `id` and `user_id`, `BIGINT skill_id`, `user_skills_user_skill_uniq`, `user_skills_skill_id_idx`, and the `set_updated_at` trigger.

### user_skills queries (sqlc)

```sql
-- name: CreateUserSkill :one      INSERT (user_id, skill_id, skill_level); locked uses the column default
-- name: GetUserSkills :many       JOIN skills; ORDER BY s.name, us.id
-- name: GetUserSkillByID :one     WHERE us.id = $1 AND us.user_id = $2
-- name: UpdateUserSkillLevel :one UPDATE ... SET skill_level = $3
--                                 WHERE id = $1 AND user_id = $2 AND NOT locked  RETURNING + skill join
-- name: DeleteUnlockedUserSkill :execrows
--                                 DELETE ... WHERE id = $1 AND user_id = $2 AND NOT locked
-- name: ListAvailableSkills :many SELECT s.id, s.name, s.type FROM skills s
--                                 WHERE NOT EXISTS (SELECT 1 FROM user_skills us
--                                   WHERE us.skill_id = s.id AND us.user_id = $1) ORDER BY s.name, s.id
```

`UpdateUserSkill`, `DeleteUserSkill` and the years logic are removed. `DeleteAllUserSkills` and `CheckUserSkillExists` stay.

### user_skills Repository

```go
type UserSkill struct {
    ID, UserID string
    Skill      SkillRef   // ID, Name, Type
    SkillLevel string
    Locked     bool
    CreatedAt, UpdatedAt time.Time
}
type NewUserSkill struct { SkillID int64; SkillLevel string }

var ErrLocked = errors.New("user skill is locked")

type Repository interface {
    Create(ctx, userID string, in NewUserSkill) (UserSkill, error)   // ErrSkillNotFound, ErrDuplicate
    List(ctx, userID string) ([]UserSkill, error)
    Get(ctx, userID, id string) (UserSkill, error)
    UpdateLevel(ctx, userID, id, level string) (UserSkill, error)   // ErrNotFound, ErrLocked
    Delete(ctx, userID, id string) error                            // ErrNotFound, ErrLocked
    DeleteAll(ctx, userID string) error
    Exists(ctx, userID string, skillID int64) (bool, error)
    ListAvailable(ctx, userID string) ([]SkillRef, error)
}
```

When `UpdateLevel` or `Delete` affects no row, the repository calls `Get`. `ErrNotFound` from `Get` is returned as is. A found row means it was locked, so `ErrLocked` is returned. `Get` is scoped to the user, so another user's id is always `ErrNotFound`.

### user_skills Service and HTTP

Service methods: `List`, `Get`, `Add(AddInput{SkillID, SkillLevel})`, `UpdateLevel(id, level)`, `Remove(id)`, `ListAvailable`. A new sentinel `ErrLocked` is mapped from the repository. `Add` defaults an empty `SkillLevel` to `basic` and validates against `basic|intermediate|advanced`. The service takes the user id only from `middleware.UserIDFromContext`.

| Method and path | Success | Errors |
|---|---|---|
| `GET /api/v1/users/me/skills` | 200 list | 401 |
| `POST /api/v1/users/me/skills` body `{skill_id, skill_level?}` | 201 entry | 401, 404 skill, 409 duplicate, 422 |
| `GET /api/v1/users/me/skills/available` | 200 list of `{id, name, type}` | 401 |
| `GET /api/v1/users/me/skills/{id}` | 200 entry | 401, 404, 422 |
| `PUT /api/v1/users/me/skills/{id}` body `{skill_level}` | 200 entry | 401, 404, 409 locked, 422 |
| `DELETE /api/v1/users/me/skills/{id}` | 200 | 401, 404, 409 locked, 422 |

The literal path `/skills/available` is more specific than `/skills/{id}`, so Go's `ServeMux` selects it. `decodeBody` keeps `DisallowUnknownFields`, so `user_id`, `locked` and old field names give 422. Responses carry `{id, skill:{id,name,type}, skill_level, locked, created_at, updated_at}`. `user_id` is dropped from the resource, because the client never needs it.

### profile feature

Queries (`features/profile/queries/profile.sql`, new sqlc block with package `db`):

```sql
-- name: GetProfileUser :one      SELECT id, first_name, last_name, username, email FROM users WHERE id = $1 AND is_active
-- name: UpdateProfileUser :one   UPDATE users SET first_name=$2, last_name=$3, username=$4 WHERE id=$1 RETURNING id, first_name, last_name, username, email
-- name: ListProfileSkills :many  SELECT us.id, us.skill_id, us.skill_level, us.locked, us.created_at, us.updated_at,
--                                       s.name AS skill_name, s.type AS skill_type
--                                FROM user_skills us JOIN skills s ON s.id = us.skill_id
--                                WHERE us.user_id = $1 ORDER BY s.name, us.id
```

Selecting named columns keeps `password_hash` out of the Go type. The repository returns `Profile{FirstName, LastName, Username *string, Email, Skills []ProfileSkill}`. `GET` runs `GetProfileUser` and `ListProfileSkills` and builds `skills` with `make([]..., 0, n)` so it encodes as `[]`.

Service rules for `PUT {first_name, last_name, username}`: trim all three, name length 1 to 100 runes, username empty → `nil`, otherwise 3 to 100 runes matching `^[A-Za-z0-9_.-]+$`. These match `features/auth/services/validate.go`. The rules are copied, not imported, because features must not import each other. A unique violation on `users_username_lower_uidx` maps to `ErrUsernameTaken` → 409. Field errors return 422 with the failing field named in the message. The controller decodes with `DisallowUnknownFields`.

### Wiring

`app/app.go` adds `profile.RegisterRoutes(pool, authFeature.Verifier)`. Both new route sets use `middleware.Authenticate` then `middleware.RequireJSONContentType`, and a `dispatch` helper that returns 405 with `Allow`. The `profile` isolation test mirrors the one in `user_skills`.

### Client: shared API access

`authApi.ts` already has a private `request` with cookie credentials and a single refresh. It is exported as `apiRequest(path, init)` plus a `jsonRequest(method, path, body?)` helper, and `features/auth/index.ts` adds `export { apiRequest, jsonRequest, ApiError, authKeys }`. No behaviour change.

### Client: types and hooks

```ts
type SkillLevel = 'basic' | 'intermediate' | 'advanced';
export const skillLevels: readonly { value: SkillLevel; label: string }[]; // Basic, Intermediate, Advanced

profileSchema     = { first_name, last_name, username: string|null, email, skills: UserSkillEntry[] }
userSkillSchema   = { id, skill: {id, name, type}, skill_level, locked, created_at, updated_at }
availableSkillSchema = { id, name, type }
editProfileSchema = { first_name, last_name, username }   // same rules as the server
```

Query keys: `['profile']` and `['profile','available-skills']`. Every mutation hook invalidates `['profile']`. Add and remove also invalidate the available list. `useUpdateProfile` also invalidates `authKeys.me`, so the sidebar name refreshes.

### Client: components

- `Modal` props: `{ open, title, onClose, children, footer?, dismissOnBackdrop? }`. It renders into a portal with `role="dialog"`, `aria-modal="true"` and `aria-labelledby`. It focuses the first focusable element on open, traps Tab, closes on Escape, and returns focus to the previously focused element on close. A confirmed-dirty guard is the caller's job: callers pass `dismissOnBackdrop={false}` while the form has changes.
- `ProfilePage`: heading, subtitle, `ProfileDetails`, `SkillsSection`, and one `StatusMessage` live region (`role="status"` for success, `role="alert"` for errors).
- `ProfileDetails`: definition list of four rows and an Edit button. Empty username shows "Not set".
- `SkillsSection`: header with Add Skill, then a list of `SkillRow` (name, level label, Locked badge, Edit button), or an empty state.
- `EditProfileModal`: A controlled form that validates with `editProfileSchema.safeParse`, with no form library added. Local state is reset on every open, so a cancel discards input.
- `AddSkillModal`: a select of available skills, a radio group of levels with Basic checked, Save disabled until a skill is chosen.
- `EditSkillModal`: skill name text, radio group, Save, and Remove skill with an inline confirm step. When `locked`, it disables the radios, omits Save and Remove, and shows the locked text.

New theme tokens: `colors.danger`, `colors.success`, `colors.overlay`. No hex values appear outside `src/theme`.

### Sidebar and routes

`menuItems.ts` drops Edit Skills. `settings.routes.tsx` keeps `settings/account`, replaces the skills route with `{ path: 'settings/skills', element: <Navigate to="/settings/profile" replace /> }`, and drops the profile route. `app/router.tsx` adds `...profileRoutes`. `EditSkillsPage` and `EditProfilePage` and their tests are deleted. Router, sidebar and shell tests that list `Edit Skills` are updated.

## Data models

```
user_skills
  id UUID PK            user_id UUID FK users ON DELETE CASCADE
  skill_id BIGINT FK skills ON DELETE RESTRICT
  skill_level VARCHAR(20) NOT NULL DEFAULT 'basic' CHECK in (basic|intermediate|advanced)
  locked BOOLEAN NOT NULL DEFAULT FALSE
  created_at, updated_at TIMESTAMPTZ     UNIQUE (user_id, skill_id)
```

Profile response:

```json
{ "success": true, "message": "Profile retrieved", "data": {
  "first_name": "Edwin", "last_name": "C", "username": "edwin", "email": "e@x.com",
  "skills": [ { "id": "uuid", "skill": {"id": 3, "name": "Go", "type": "language"},
                "skill_level": "basic", "locked": false,
                "created_at": "...", "updated_at": "..." } ] } }
```

The brief lists `skill_id` and `skill_name` as separate fields. Here they sit inside the nested `skill` object, which matches the existing resource shape. The Profile_API repeats the same shape, so the client has one `userSkillSchema`.

## Error handling

| Case | Status | Source |
|---|---|---|
| No or invalid token | 401 | `Authenticate` |
| Non-JSON content type on cookie auth write | 415 | `RequireJSONContentType` |
| Unknown field, invalid level, bad field value, non-UUID id | 422 | controller/service |
| Skill or user skill not found, or owned by someone else | 404 | repository sentinel |
| Duplicate skill, username taken, locked skill | 409 | repository sentinel |
| Unsupported method | 405 + `Allow` | `dispatch` |
| Anything else | 500 generic | `apperrors`, cause logged only |

Client: `ApiError.message` from the envelope is shown in the modal that triggered the call. Page-load failures show an error with Retry. Network errors use the existing `Network error` message. A 401 triggers the single refresh in `apiRequest`; if it still fails the existing auth guard redirects to sign-in.

Duplicate add races: two concurrent adds hit the UNIQUE constraint and map to 409 through `mapError`, so the pre-check `Exists` is only a fast path.

## Testing strategy

Server uses `testing` and `pgregory.net/rapid` (at least 100 iterations per property, the rapid default is 100). Client uses Vitest, Testing Library and `fast-check` (`numRuns >= 100`). Property tests are tagged in a comment: `Feature: profile-and-skills-management, Property N: <text>`.

- **Property tests**: server properties run against `fakerepo`, which must implement the same locked and ownership semantics as the SQL, so a DB test (`testdb`) runs the same operation sequences against Postgres for P5 to P7 with fewer iterations.
- **Example/integration tests**: migration up/down with seeded legacy rows (all four old levels), schema constraints, atomic locked statements, username conflict by case, 401/405/415/500 per route, unknown fields, profile response without `password_hash`.
- **Client component tests** with a mocked `profileApi`: loading, error with Retry, empty states, Save/Cancel flows, pending state, success and error messages, confirm-before-remove, modal focus trap and focus return, Escape, menu items, `/settings/skills` redirect.
- **Not property-tested**: layout, styling, ARIA wiring and conventions. These use component tests, ESLint and `tsc`.
- Run `make lint`, `make test`, `make sqlc`, `npm run lint`, `typecheck` and `test` before finishing.

## Correctness Properties

*A property is a statement that holds for every valid input. Each one is implemented by one property-based test.*

### Property 1: Profile input validation and normalisation

*For any* strings `first_name`, `last_name` and `username`, the profile service accepts the update if and only if the trimmed names are 1 to 100 characters and the trimmed username is empty or 3 to 100 characters from `[A-Za-z0-9_.-]`. When it accepts, the stored values equal the trimmed inputs, an empty username is stored as none, and the Immutable_Profile_Fields are unchanged. When it rejects, the stored profile is unchanged.

**Validates: Requirements 3.2, 3.3, 3.4, 3.8, 3.10**

### Property 2: Edit form schema matches the server rules

*For any* strings in the three editable fields, `editProfileSchema` accepts them if and only if the server rules of Property 1 accept them, and the parsed output equals the trimmed input.

**Validates: Requirements 11.4**

### Property 3: Skill level validation

*For any* string `level`, adding a skill or updating a skill level succeeds only when `level` is `basic`, `intermediate` or `advanced` (or empty on add, which means `basic`). For every other string the operation fails with an invalid-input error and the stored skills are unchanged.

**Validates: Requirements 5.2, 5.7, 6.3**

### Property 4: New skills are unlocked

*For any* user, catalogue skill and valid level, a newly created User_Skill has `locked` equal to false and the requested level, and a request that also names `locked` or `user_id` is rejected without creating a row.

**Validates: Requirements 5.1, 5.3, 5.4**

### Property 5: One entry per user and skill

*For any* user and skill, adding the skill twice fails the second time with a duplicate error, and the user's list contains exactly one entry for that skill.

**Validates: Requirements 5.6**

### Property 6: Locked skills are protected and the store matches a reference model

*For any* sequence of add, update-level and remove operations on a set of skills where some User_Skills are locked, the repository state equals a simple in-memory model. Updates and removals of a locked User_Skill fail with a locked error and leave it unchanged. Updates and removals of an unlocked one take effect. The Skills_Catalogue is identical before and after the sequence.

**Validates: Requirements 5.8, 6.1, 6.2, 7.1, 7.2, 7.5**

### Property 7: Ownership isolation

*For any* two distinct users A and B and any User_Skill id owned by B, a get, update or removal by A fails with not-found, and B's skills and A's skills are unchanged. A profile read returns only the token user's data whatever ids appear in the request.

**Validates: Requirements 2.7, 6.6, 7.3**

### Property 8: Available skills are the catalogue minus holdings

*For any* catalogue and any set of User_Skills for a user, the available list equals the catalogue entries the user does not hold, ordered by name then id. Adding a skill removes exactly that entry from the list, and removing it puts it back.

**Validates: Requirements 4.1, 4.2, 4.3**

### Property 9: Profile skills ordering

*For any* set of User_Skills, the profile `skills` array is ordered by skill name, then by id, and has one entry per User_Skill, with the name from the Skills_Catalogue.

**Validates: Requirements 2.2, 2.3**

### Property 10: Response safety and envelope

*For any* request to a profile or user_skills route, whatever its method, authentication and body, the response body decodes as a Response_Envelope, never contains `password_hash`, and an unsupported method gets 405 with a non-empty `Allow` header.

**Validates: Requirements 2.5, 8.2, 8.3**

### Property 11: Level label round trip

*For every* Skill_Level, mapping it to its label and back through the label table returns the same level, and the labels are distinct.

**Validates: Requirements 12.1, 13.2**

### Property 12: Skills list rendering

*For any* list of User_Skill_Entries, the Skills_Section renders one row per entry in the given order, each row shows the entry's name and Level_Label, shows the Locked indicator if and only if `locked` is true, and the rendered page text contains none of the entries' ids.

**Validates: Requirements 9.8, 12.1, 12.3, 12.5**

### Property 13: Edit skill modal reflects the lock

*For any* User_Skill_Entry, the Edit_Skill_Modal shows the current level selected. If `locked` is true, the level options are disabled, Save and Remove are absent and the locked explanation is shown. If `locked` is false, the options are enabled, and Save is enabled if and only if the selected level differs from the current one.

**Validates: Requirements 14.1, 14.2, 14.7, 14.10**

### Property 14: Edit profile modal prefill and cancel

*For any* profile and any text typed into the fields, the Edit_Profile_Modal opens with the profile's current values, and after Cancel and reopening it shows the saved values and not the typed text.

**Validates: Requirements 11.1, 11.9, 11.10**
