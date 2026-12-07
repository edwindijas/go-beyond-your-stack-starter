# Implementation Plan: Profile and Skills Management

## Overview

Order follows the brief: migration, sqlc queries and generated code, backend, then client. Server work uses Go with `rapid`; client work uses TypeScript with `fast-check`. Property tests are optional (`*`) and each maps to one design property. Run `make sqlc` after changing any `queries/*.sql`, and never hand-edit generated files.

## Tasks

- [x] 1. Database migration
  - [x] 1.1 Create `migrations/000012_user_skills_level_and_lock.up.sql` and `.down.sql`
    - Add `skill_level` (default `basic`) and `locked` (default FALSE), map legacy levels, add the CHECK, drop `years_of_experience`, `proficiency_level` and its type
    - Down migration restores the columns and type and maps `basic` to `beginner`
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 1.7, 1.8, 1.9, 1.10, 1.11_
  - [x] 1.2 Add migration tests in `migrations/migrations_test.go`
    - Seed rows with all four legacy levels, run up, check mapping, `locked = false`, removed columns and type
    - Check CHECK, UNIQUE, both foreign keys and the `updated_at` trigger by violating or exercising them
    - Run down and check the restored mapping
    - _Requirements: 1.2, 1.3, 1.5, 1.6, 1.7, 1.8, 1.9, 1.10, 1.11_
  - [x] 1.3 Add the decision entry to `.worklog/README.md` using the next free ID
    - Record "evolve the existing `user_skills` table instead of recreating it", with options, choice and reason, in the same commit as the migration
    - _Requirements: 18.5_

- [x] 2. user_skills backend changes
  - [x] 2.1 Rewrite `features/user_skills/queries/user_skills.sql` and run `make sqlc`
    - Use `skill_level` and `locked`, add `UpdateUserSkillLevel` and `DeleteUnlockedUserSkill` with `NOT locked`, add `ListAvailableSkills`, return `s.type`
    - Remove the years and old update/delete queries
    - _Requirements: 4.1, 4.2, 4.3, 6.7, 7.6, 8.4, 18.2_
  - [x] 2.2 Update `repositories/user_skills_repository.go`
    - New `UserSkill`, `SkillRef` with type, `NewUserSkill`, `ErrLocked`, `UpdateLevel`, `Delete` and `ListAvailable`
    - On zero affected rows call `Get` to return `ErrNotFound` or `ErrLocked`
    - Update the DB test in `user_skills_repository_db_test.go` for locked rows, ownership and available skills
    - _Requirements: 1.8, 4.2, 6.2, 6.6, 6.7, 7.2, 7.3, 7.6_
  - [x] 2.3 Update `internal/fakerepo` and `internal/testdb`
    - The fake must match the SQL semantics for locked rows, ownership, duplicates and the available list, and allow tests to seed a locked row
    - _Requirements: 6.2, 7.2, 18.3_
  - [x] 2.4 Update `services/user_skills_service.go`
    - Levels `basic|intermediate|advanced`, default `basic` on add, `UpdateLevel`, `Remove`, `ListAvailable`, new `ErrLocked`
    - Remove the years validation
    - _Requirements: 5.1, 5.2, 5.3, 5.5, 5.6, 5.7, 6.1, 6.2, 6.3, 6.5, 7.1, 7.2, 7.4_
  - [x] 2.5 Update controller and routes
    - Request bodies `{skill_id, skill_level?}` and `{skill_level}` with unknown fields rejected, resource without `user_id`, `proficiency_level` or `years_of_experience`
    - Add `GET /api/v1/users/me/skills/available`, map `ErrLocked` to 409, keep 405 with `Allow`
    - _Requirements: 4.1, 4.4, 5.4, 6.4, 6.2, 7.2, 8.1, 8.3, 8.5_
  - [x] 2.6 Write property test for skill level validation
    - **Property 3: Skill level validation**
    - **Validates: Requirements 5.2, 5.7, 6.3**
  - [x] 2.7 Write property test for new skills being unlocked
    - **Property 4: New skills are unlocked**
    - **Validates: Requirements 5.1, 5.3, 5.4**
  - [x] 2.8 Write property test for one entry per user and skill
    - **Property 5: One entry per user and skill**
    - **Validates: Requirements 5.6**
  - [x] 2.9 Write model-based property test for locked protection and catalogue invariance
    - Also run a reduced version against Postgres through `testdb`
    - **Property 6: Locked skills are protected and the store matches a reference model**
    - **Validates: Requirements 5.8, 6.1, 6.2, 7.1, 7.2, 7.5**
  - [x] 2.10 Write property test for ownership isolation
    - **Property 7: Ownership isolation**
    - **Validates: Requirements 2.7, 6.6, 7.3**
  - [x] 2.11 Write property test for available skills
    - **Property 8: Available skills are the catalogue minus holdings**
    - **Validates: Requirements 4.1, 4.2, 4.3**
  - [x] 2.12 Update `user_skills_http_test.go` and the service unit tests
    - Cover 401 on every route, 404 for a missing skill, 409 duplicate, 409 locked on update and delete, 422 for bad id, level and unknown fields, 500 hiding internals
    - Remove tests for the retired fields
    - _Requirements: 4.4, 5.5, 5.9, 6.4, 6.5, 6.8, 7.4, 7.7, 8.1, 8.6_

- [x] 3. profile backend feature
  - [x] 3.1 Add the `profile` block to `sqlc.yaml`, write `features/profile/queries/profile.sql` and run `make sqlc`
    - `GetProfileUser`, `UpdateProfileUser` and `ListProfileSkills` with named columns only
    - _Requirements: 2.1, 2.2, 2.3, 2.5, 3.1, 8.4, 18.2_
  - [x] 3.2 Write `repositories`, `internal/fakerepo` and `internal/testdb`
    - `Get(ctx, userID)` and `Update(ctx, userID, in)`, skills as `[]` when empty, unique violation on username maps to `ErrUsernameTaken`
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 3.6_
  - [x] 3.3 Write `services`
    - Trim, validate names and username with the auth rules, empty username becomes none, user id only from context
    - _Requirements: 2.7, 3.1, 3.2, 3.3, 3.4, 3.5, 3.8, 3.10_
  - [x] 3.4 Write `controllers`, `routes` and `profile.go`
    - `GET` and `PUT /api/v1/users/me/profile`, strict body decoding, 405 with `Allow`, error mapping (422, 409, 500)
    - Add an isolation test that forbids imports of other features
    - _Requirements: 2.1, 2.6, 3.1, 3.3, 3.6, 3.7, 3.9, 8.2, 8.3, 8.5, 8.6, 18.1_
  - [x] 3.5 Register the feature in `app/app.go`
    - Add `profile.RegisterRoutes(pool, authFeature.Verifier)` to `buildHandler`
    - _Requirements: 2.1, 8.5, 18.1_
  - [x] 3.6 Write property test for profile input validation
    - **Property 1: Profile input validation and normalisation**
    - **Validates: Requirements 3.2, 3.3, 3.4, 3.8, 3.10**
  - [x] 3.7 Write property test for profile skills ordering
    - **Property 9: Profile skills ordering**
    - **Validates: Requirements 2.2, 2.3**
  - [x] 3.8 Write property test for response safety and envelope across both features
    - **Property 10: Response safety and envelope**
    - **Validates: Requirements 2.5, 8.2, 8.3**
  - [x] 3.9 Write example and HTTP tests for the profile feature
    - 200 with empty `skills` as `[]`, 401, 405, 415, 422 on bad fields and unknown fields, 409 on a username that differs only by case, immutable fields unchanged
    - _Requirements: 2.1, 2.4, 2.6, 3.1, 3.5, 3.6, 3.7, 3.9_

- [x] 4. Server checkpoint
  - Run `make sqlc`, `make lint` and `make test` from `apps/server/`. Ensure all tests pass, ask the user if questions arise.

- [x] 5. Client foundations
  - [x] 5.1 Export the shared request helpers from `@/features/auth`
    - Export `apiRequest`, `jsonRequest`, `ApiError` and `authKeys` from `features/auth/index.ts`, backed by the existing `request`, with no behaviour change
    - Add tests for the exports in `features/auth/api/__tests__`
    - _Requirements: 17.6_
  - [x] 5.2 Add `danger`, `success` and `overlay` colour tokens in `src/theme`
    - Keep the no-hex-outside-theme test passing
    - _Requirements: 17.2_
  - [x] 5.3 Build `components/Modal` with `Modal.tsx`, `Modal.styles.ts`, `Modal.stories.tsx`, `index.ts`
    - Portal, `role="dialog"`, `aria-modal`, `aria-labelledby`, focus in, focus trap, Escape, focus return, optional backdrop dismissal
    - Tests in `__tests__/Modal.test.tsx`
    - _Requirements: 15.1, 15.2, 15.3, 15.4, 15.5, 15.6_
  - [x] 5.4 Add `features/profile/skillLevels.ts` with the value and label table
    - _Requirements: 12.1, 13.2_
  - [x] 5.5 Write property test for the level label round trip
    - **Property 11: Level label round trip**
    - **Validates: Requirements 12.1, 13.2**

- [x] 6. Client profile feature
  - [x] 6.1 Write `schemas/profileSchemas.ts`
    - Profile response, user skill, available skill, edit-profile form (same rules as the server) and level schemas, with tests in `schemas/__tests__`
    - _Requirements: 9.7, 11.4_
  - [x] 6.2 Write `api/profileApi.ts`
    - Get and update profile, list available skills, add, update and remove a skill, all through `apiRequest` and parsed with Zod
    - Tests in `api/__tests__` for paths, bodies and parse failures
    - _Requirements: 9.6, 9.7, 17.5, 17.6_
  - [x] 6.3 Write the hooks in `hooks/`
    - `useProfile`, `useUpdateProfile`, `useAvailableSkills`, `useAddSkill`, `useUpdateSkill`, `useRemoveSkill`, with invalidation of `['profile']`, the available list and `authKeys.me` as designed
    - Tests in `hooks/__tests__`
    - _Requirements: 9.6, 11.7, 13.9, 14.4, 14.6_
  - [x] 6.4 Build `ProfileDetails` and `EditProfileModal` with `.styles.ts`, stories and tests
    - Read-only rows, "Not set" placeholder, Edit button in the header, prefilled form, Zod errors, pending state, error message, Cancel and Escape discard
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8, 11.9, 11.10_
  - [x] 6.5 Build `SkillsSection` and `SkillRow`
    - Header with Add Skill, rows with name, label, Locked badge and Edit, empty state, no inputs while closed
    - _Requirements: 12.1, 12.2, 12.3, 12.4, 12.5, 12.6, 12.7, 12.8_
  - [x] 6.6 Build `AddSkillModal`
    - Available skills select, level radios with Basic default, Save disabled until a skill is chosen, loading, empty, error with Retry, pending, success, failure and cancel
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5, 13.6, 13.7, 13.8, 13.9, 13.10, 13.11_
  - [x] 6.7 Build `EditSkillModal`
    - Read-only name, level radios, Save disabled when unchanged, Remove with confirm, locked state with the exact explanation text, failure and cancel
    - _Requirements: 14.1, 14.2, 14.3, 14.4, 14.5, 14.6, 14.7, 14.8, 14.9, 14.10_
  - [x] 6.8 Build `StatusMessage`, `ProfilePage` and `profile.routes.tsx`, add `profileRoutes` to `app/router.tsx` and `features/profile/index.ts`
    - Heading and subtitle, loading state, error with Retry, live region, sections in order
    - Update `app/__tests__/router*.test.tsx` for the new page title
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.8, 15.7, 17.1, 17.3, 17.4_
  - [x] 6.9 Write property test for the edit form schema
    - **Property 2: Edit form schema matches the server rules**
    - **Validates: Requirements 11.4**
  - [x] 6.10 Write property test for skills list rendering
    - **Property 12: Skills list rendering**
    - **Validates: Requirements 9.8, 12.1, 12.3, 12.5**
  - [x] 6.11 Write property test for the edit skill modal lock state
    - **Property 13: Edit skill modal reflects the lock**
    - **Validates: Requirements 14.1, 14.2, 14.7, 14.10**
  - [x] 6.12 Write property test for edit profile prefill and cancel
    - **Property 14: Edit profile modal prefill and cancel**
    - **Validates: Requirements 11.1, 11.9, 11.10**

- [x] 7. Sidebar and settings routes
  - [x] 7.1 Remove Edit Skills from `layout/user-menu/menuItems.ts`
    - Update `UserMenu.test.tsx`, `Sidebar` and `AppShell` tests that list the item or `/settings/skills`
    - _Requirements: 16.1, 16.2, 16.3, 16.4_
  - [x] 7.2 Update `features/settings/settings.routes.tsx`
    - Remove the profile route, redirect `settings/skills` to `/settings/profile`, delete `EditSkillsPage`, `EditProfilePage` and their tests, update `settings.pages.test.tsx`, add a redirect test
    - _Requirements: 16.5, 16.6_

- [x] 8. Final checkpoint
  - Run `make lint` and `make test` in `apps/server/`, and `npm run lint`, `npm run typecheck` and `npm test` in `apps/client/`. Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked `*` are optional property tests. Each cites one design property.
- Client tests go in `__tests__/` folders, and stories stay beside their components.
- The migration and the decision log entry belong in the same commit, which ends with a `Decision: Dn` trailer.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "5.1", "5.2", "5.4"] },
    { "id": 1, "tasks": ["1.2", "1.3", "2.1", "3.1", "5.3", "5.5", "6.1"] },
    { "id": 2, "tasks": ["2.2", "3.2", "6.2", "6.9"] },
    { "id": 3, "tasks": ["2.3", "3.3", "6.3"] },
    { "id": 4, "tasks": ["2.4", "3.4", "6.4", "6.5", "6.6", "6.7"] },
    { "id": 5, "tasks": ["2.5", "3.5", "6.8", "7.1"] },
    { "id": 6, "tasks": ["2.6", "2.7", "2.8", "2.9", "2.10", "2.11", "2.12", "3.6", "3.7", "3.8", "3.9", "6.10", "6.11", "6.12", "7.2"] },
    { "id": 7, "tasks": ["4"] },
    { "id": 8, "tasks": ["8"] }
  ]
}
```
