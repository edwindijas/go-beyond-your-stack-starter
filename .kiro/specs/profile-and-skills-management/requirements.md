# Requirements Document

## Introduction

DeepDive users need one place to see and manage their personal details and their skills. This feature builds the Profile_Page at `/settings/profile` with two read-only-by-default sections, Profile_Details and Skills_Section. Changes are made through modals. The feature also removes the separate Edit Skills entry from the User_Menu.

The workspace already contains pieces this feature builds on, and the requirements are written around them:

- A `users` table with `first_name`, `last_name`, `username` and `email`. It has no `bio` column, so Bio is out of scope.
- A `user_skills` table (migration 000011) with UUID `id` and `user_id`, a `BIGINT` `skill_id`, a `proficiency_level` enum (`beginner`, `intermediate`, `advanced`, `expert`) and `years_of_experience`. A `user_skills` feature serves it under `/api/v1/users/me/skills`. It is evolved by a new migration instead of being created again, because the table already exists. The `skills` table has `BIGINT` ids.
- Cookie-based authentication (D18) where `Authenticate` identifies the user from the token.
- A client scaffold where `/settings/profile` and `/settings/skills` show "Hello World!" pages.

Assumptions: email is shown but not editable, because changing it needs verification that does not exist yet. The Skill_Level values `beginner` and `expert` are mapped to `basic` and `advanced` during migration. Assessment-based locking is out of scope, and only the Locked_Flag and its enforcement are built.

## Glossary

- **Profile_Page**: The client page at `/settings/profile` that shows Profile_Details and Skills_Section.
- **Profile_Details**: The section of the Profile_Page that shows the Current_User's personal information.
- **Skills_Section**: The section of the Profile_Page that lists the Current_User's User_Skills.
- **Current_User**: The user identified by the access token of the request.
- **Profile_API**: The server endpoints for reading and updating the Current_User's profile.
- **User_Skills_API**: The server endpoints for the Current_User's User_Skills and the Available_Skills list.
- **Server**: The Go backend in `apps/server`, including the Profile_API and User_Skills_API.
- **Client**: The React application in `apps/client`.
- **Profile**: The Current_User's `first_name`, `last_name`, `username` and `email`, plus the User_Skill_Entries.
- **Editable_Profile_Fields**: `first_name`, `last_name` and `username`.
- **Immutable_Profile_Fields**: `id`, `email`, `is_active`, `email_verified_at`, `last_login_at`, `created_at` and `updated_at`.
- **Skills_Catalogue**: The `skills` table.
- **User_Skill**: A row of `user_skills` linking one user to one Skills_Catalogue entry.
- **User_Skill_Entry**: A User_Skill joined with its Skills_Catalogue entry, with `id`, `skill_id`, `skill_name`, `skill_type`, `skill_level`, `locked`, `created_at` and `updated_at`.
- **Skill_Level**: One of `basic`, `intermediate` or `advanced`.
- **Level_Label**: The display text of a Skill_Level: Basic, Intermediate or Advanced.
- **Locked_Flag**: The boolean `locked` column of a User_Skill. When true, the level cannot be changed and the User_Skill cannot be removed through the User_Skills_API.
- **Available_Skills**: The Skills_Catalogue entries that the Current_User has no User_Skill for.
- **Edit_Profile_Modal**: The modal on the Profile_Page for editing the Editable_Profile_Fields.
- **Add_Skill_Modal**: The modal on the Profile_Page for adding a User_Skill.
- **Edit_Skill_Modal**: The modal on the Profile_Page for changing the level of, or removing, one User_Skill.
- **User_Menu**: The dropdown opened from the profile trigger at the bottom of the Sidebar.
- **Sidebar**: The left navigation pane of the authenticated layout.
- **Response_Envelope**: The JSON envelope `{success, message, data}` written by `shared/response`.

## Requirements

### Requirement 1: User skills storage

**User Story:** As a developer, I want the existing `user_skills` table changed to hold a skill level and a lock flag, so that skills can be displayed, edited and later locked by assessments.

#### Acceptance Criteria

1. THE Server SHALL provide a new migration, with matching up and down files, that changes the existing `user_skills` table and does not create a second one.
2. THE migration SHALL give `user_skills` a `skill_level` column of type `VARCHAR(20)`, `NOT NULL`, with default `basic`.
3. THE migration SHALL give `user_skills` a CHECK constraint that allows only `basic`, `intermediate` and `advanced` in `skill_level`.
4. THE migration SHALL give `user_skills` a `locked` column of type `BOOLEAN`, `NOT NULL`, with default `FALSE`.
5. WHEN the migration runs on a table with rows, THE migration SHALL set `skill_level` to `basic` for rows that had `beginner`, keep `intermediate`, and set `advanced` for rows that had `advanced` or `expert`.
6. WHEN the migration runs, THE migration SHALL set `locked` to `FALSE` for every existing row.
7. WHEN the migration has run, THE `user_skills` table SHALL have no `proficiency_level` column, no `years_of_experience` column and no `proficiency_level` type.
8. THE `user_skills` table SHALL keep `user_id` as a UUID referencing `users (id)` with `ON DELETE CASCADE`, and `skill_id` as a BIGINT referencing `skills (id)` with `ON DELETE RESTRICT`.
9. THE `user_skills` table SHALL keep a UNIQUE constraint on `(user_id, skill_id)`.
10. THE `user_skills` table SHALL keep `created_at` and `updated_at` and update `updated_at` on every row update.
11. WHEN the down migration runs, THE migration SHALL restore the `proficiency_level` and `years_of_experience` columns, mapping `basic` to `beginner` and keeping the other two levels.

### Requirement 2: Profile retrieval

**User Story:** As a signed-in user, I want to load my profile and my skills in one request, so that the page shows names and levels without extra lookups.

#### Acceptance Criteria

1. WHEN an authenticated client sends `GET /api/v1/users/me/profile`, THE Profile_API SHALL respond 200 in the Response_Envelope with the Current_User's `first_name`, `last_name`, `username`, `email` and a `skills` array of User_Skill_Entries.
2. THE Profile_API SHALL build each User_Skill_Entry by joining `user_skills` with `skills` and SHALL return `skill_name` and `skill_type` from the Skills_Catalogue.
3. THE Profile_API SHALL order the `skills` array by `skill_name`, then by `id`.
4. WHEN the Current_User has no User_Skills, THE Profile_API SHALL return `skills` as an empty array and not as `null`.
5. THE Profile_API SHALL NOT include `password_hash` in any response.
6. IF a request to the Profile_API carries no valid access token, THEN THE Profile_API SHALL respond 401 in the Response_Envelope.
7. THE Profile_API SHALL identify the Current_User only from the access token and SHALL NOT read a user id from the path, query or body.

### Requirement 3: Profile update

**User Story:** As a signed-in user, I want to change my name and username, so that my profile is correct.

#### Acceptance Criteria

1. WHEN an authenticated client sends `PUT /api/v1/users/me/profile` with valid Editable_Profile_Fields, THE Profile_API SHALL save them and respond 200 with the updated Profile.
2. THE Profile_API SHALL trim `first_name`, `last_name` and `username` before validating and saving them.
3. IF `first_name` or `last_name` is empty after trimming or longer than 100 characters, THEN THE Profile_API SHALL respond 422 naming the failing field.
4. IF `username` is present, non-empty and not 3 to 100 characters from letters, digits, `_`, `.` and `-`, THEN THE Profile_API SHALL respond 422 naming `username`.
5. IF `username` is empty after trimming, THEN THE Profile_API SHALL save it as no username.
6. IF `username` equals, ignoring case, the username of another user, THEN THE Profile_API SHALL respond 409 and leave the Profile unchanged.
7. IF the request body contains a field that is not an Editable_Profile_Field, THEN THE Profile_API SHALL respond 422 and leave the Profile unchanged.
8. THE Profile_API SHALL NOT change any Immutable_Profile_Field.
9. IF a request to update the Profile carries no valid access token, THEN THE Profile_API SHALL respond 401.
10. IF validation fails, THEN THE Profile_API SHALL leave the stored Profile unchanged.

### Requirement 4: Available skills

**User Story:** As a signed-in user, I want to see which skills I can still add, so that I do not pick one I already have.

#### Acceptance Criteria

1. WHEN an authenticated client sends `GET /api/v1/users/me/skills/available`, THE User_Skills_API SHALL respond 200 with the Available_Skills, each with `id`, `name` and `type`.
2. THE User_Skills_API SHALL exclude every Skills_Catalogue entry for which the Current_User has a User_Skill.
3. THE User_Skills_API SHALL order the Available_Skills by `name`.
4. IF the request carries no valid access token, THEN THE User_Skills_API SHALL respond 401.

### Requirement 5: Adding a skill

**User Story:** As a signed-in user, I want to add a skill from the catalogue with a level, so that my profile shows what I know.

#### Acceptance Criteria

1. WHEN an authenticated client sends `POST /api/v1/users/me/skills` with an existing `skill_id` and a valid `skill_level`, THE User_Skills_API SHALL create a User_Skill for the Current_User and respond 201 with the User_Skill_Entry.
2. WHEN the request omits `skill_level`, THE User_Skills_API SHALL create the User_Skill with `skill_level` `basic`.
3. THE User_Skills_API SHALL create every new User_Skill with `locked` set to `FALSE`, regardless of any `locked` value in the request.
4. IF the request contains a `user_id`, a `locked` field or any other unknown field, THEN THE User_Skills_API SHALL respond 422 and create no User_Skill.
5. IF `skill_id` does not match a Skills_Catalogue entry, THEN THE User_Skills_API SHALL respond 404 and create no User_Skill.
6. IF the Current_User already has a User_Skill for `skill_id`, THEN THE User_Skills_API SHALL respond 409 and create no User_Skill.
7. IF `skill_level` is not `basic`, `intermediate` or `advanced`, THEN THE User_Skills_API SHALL respond 422 and create no User_Skill.
8. THE User_Skills_API SHALL NOT create or change any Skills_Catalogue entry when adding a User_Skill.
9. IF a request to add a skill carries no valid access token, THEN THE User_Skills_API SHALL respond 401.

### Requirement 6: Changing a skill level

**User Story:** As a signed-in user, I want to change the level of one of my skills, so that my profile stays accurate.

#### Acceptance Criteria

1. WHEN an authenticated client sends `PUT /api/v1/users/me/skills/{id}` with a valid `skill_level` for an unlocked User_Skill of the Current_User, THE User_Skills_API SHALL save the level and respond 200 with the updated User_Skill_Entry.
2. IF the User_Skill has `locked` set to `TRUE`, THEN THE User_Skills_API SHALL respond 409 with a message saying the level is locked and leave the User_Skill unchanged.
3. IF `skill_level` is not `basic`, `intermediate` or `advanced`, THEN THE User_Skills_API SHALL respond 422 and leave the User_Skill unchanged.
4. IF the request body contains `locked`, `skill_id`, `user_id` or any other unknown field, THEN THE User_Skills_API SHALL respond 422 and leave the User_Skill unchanged.
5. IF `{id}` is not a UUID, THEN THE User_Skills_API SHALL respond 422.
6. IF `{id}` does not match a User_Skill of the Current_User, THEN THE User_Skills_API SHALL respond 404, including when `{id}` belongs to another user.
7. THE User_Skills_API SHALL make the check of `locked` and the level update one atomic database statement, so that a concurrent lock cannot be overwritten.
8. IF a request to change a level carries no valid access token, THEN THE User_Skills_API SHALL respond 401.

### Requirement 7: Removing a skill

**User Story:** As a signed-in user, I want to remove a skill I no longer want listed, so that my profile stays relevant.

#### Acceptance Criteria

1. WHEN an authenticated client sends `DELETE /api/v1/users/me/skills/{id}` for an unlocked User_Skill of the Current_User, THE User_Skills_API SHALL delete it and respond 200.
2. IF the User_Skill has `locked` set to `TRUE`, THEN THE User_Skills_API SHALL respond 409 with a message saying the skill is locked and keep the User_Skill.
3. IF `{id}` does not match a User_Skill of the Current_User, THEN THE User_Skills_API SHALL respond 404, including when `{id}` belongs to another user.
4. IF `{id}` is not a UUID, THEN THE User_Skills_API SHALL respond 422.
5. THE User_Skills_API SHALL NOT delete any Skills_Catalogue entry when removing a User_Skill.
6. THE User_Skills_API SHALL make the check of `locked` and the delete one atomic database statement.
7. IF a request to remove a skill carries no valid access token, THEN THE User_Skills_API SHALL respond 401.

### Requirement 8: Retired fields and server conventions

**User Story:** As a maintainer, I want the evolved API to follow the project conventions, so that it stays consistent and safe.

#### Acceptance Criteria

1. THE User_Skills_API SHALL return `skill_level` and `locked` in every User_Skill_Entry and SHALL NOT return `proficiency_level` or `years_of_experience`.
2. THE Server SHALL write every response of the Profile_API and User_Skills_API in the Response_Envelope.
3. WHEN a client uses an unsupported method on a Profile_API or User_Skills_API path, THE Server SHALL respond 405 with an `Allow` header.
4. THE Server SHALL read and write the database through `sqlc`-generated queries with parameterised SQL only.
5. THE Server SHALL apply the Authenticate and JSON content-type middleware to every route of the Profile_API and User_Skills_API.
6. IF an unexpected error occurs, THEN THE Server SHALL respond 500 with a generic message and SHALL NOT include internal error text in the response.

### Requirement 9: Profile page layout and loading

**User Story:** As a signed-in user, I want a clear settings page, so that I can see my information at a glance.

#### Acceptance Criteria

1. THE Client SHALL render the Profile_Page at `/settings/profile` inside the authenticated layout.
2. THE Profile_Page SHALL show a page heading "Profile" with the text "Manage your personal information and skills." below it.
3. THE Profile_Page SHALL show Profile_Details first and the Skills_Section below it, separated visually.
4. WHILE the Profile is loading, THE Profile_Page SHALL show a loading state for both sections.
5. IF loading the Profile fails, THEN THE Profile_Page SHALL show an error message and a Retry action that loads it again.
6. THE Client SHALL load the Profile through one React Query hook in the profile feature's `hooks/` folder, and components SHALL NOT call `useQuery` or `useMutation` directly.
7. THE Client SHALL validate the Profile response with a Zod schema.
8. THE Profile_Page SHALL NOT display any database identifier.

### Requirement 10: Profile details section

**User Story:** As a signed-in user, I want my details shown read-only with an Edit button, so that I do not change them by accident.

#### Acceptance Criteria

1. THE Profile_Details SHALL show First name, Last name, Email and Username as read-only text.
2. WHERE the Current_User has no username, THE Profile_Details SHALL show a placeholder such as "Not set" in the Username row.
3. THE Profile_Details SHALL show an Edit button at the right end of its section header.
4. WHEN the user activates the Edit button, THE Client SHALL open the Edit_Profile_Modal.
5. THE Profile_Details SHALL contain no input element while the Edit_Profile_Modal is closed.

### Requirement 11: Edit profile modal

**User Story:** As a signed-in user, I want to edit my details in a modal, so that I can change them with clear Save and Cancel actions.

#### Acceptance Criteria

1. WHEN the Edit_Profile_Modal opens, THE Client SHALL fill the first name, last name and username inputs with the current values.
2. THE Edit_Profile_Modal SHALL offer inputs only for the Editable_Profile_Fields and SHALL show email as read-only text.
3. THE Edit_Profile_Modal SHALL have Save and Cancel buttons.
4. IF a field fails the Zod schema, THEN THE Edit_Profile_Modal SHALL show the message next to that field and SHALL NOT send a request.
5. WHEN the user activates Save with valid values, THE Client SHALL send the update to the Profile_API.
6. WHILE the update request is pending, THE Edit_Profile_Modal SHALL disable Save and show a pending label.
7. WHEN the update succeeds, THE Client SHALL close the Edit_Profile_Modal, refresh the shown Profile and show a success message.
8. IF the Profile_API responds with an error, THEN THE Edit_Profile_Modal SHALL stay open, keep the user's input and show the error message.
9. WHEN the user activates Cancel or presses Escape, THE Client SHALL close the Edit_Profile_Modal and discard unsaved input.
10. WHEN the Edit_Profile_Modal is reopened after a cancel, THE Client SHALL show the saved values and not the discarded input.

### Requirement 12: Skills section

**User Story:** As a signed-in user, I want to see my skills with their levels, so that I know what my profile says.

#### Acceptance Criteria

1. THE Skills_Section SHALL list every User_Skill_Entry with its skill name, its Level_Label and an Edit button.
2. THE Skills_Section SHALL show an Add Skill button at the right end of its section header.
3. WHERE a User_Skill_Entry has `locked` set to `TRUE`, THE Skills_Section SHALL show a Locked indicator on that row.
4. WHEN the Current_User has no User_Skills, THE Skills_Section SHALL show an empty state that explains how to add a skill.
5. THE Skills_Section SHALL show skills in the order returned by the Profile_API.
6. THE Skills_Section SHALL be read-only by default and SHALL contain no input element while all skill modals are closed.
7. WHEN the user activates the Add Skill button, THE Client SHALL open the Add_Skill_Modal.
8. WHEN the user activates the Edit button of a skill, THE Client SHALL open the Edit_Skill_Modal for that skill.

### Requirement 13: Add skill modal

**User Story:** As a signed-in user, I want to pick a skill and level in a modal, so that I can add it to my profile.

#### Acceptance Criteria

1. WHEN the Add_Skill_Modal opens, THE Client SHALL load the Available_Skills and show them as selectable options.
2. THE Add_Skill_Modal SHALL offer Basic, Intermediate and Advanced as level options with Basic selected by default.
3. THE Add_Skill_Modal SHALL keep Save disabled until a skill is selected.
4. WHILE the Available_Skills are loading, THE Add_Skill_Modal SHALL show a loading state.
5. IF the Available_Skills list is empty, THEN THE Add_Skill_Modal SHALL show a message that there are no more skills to add and keep Save disabled.
6. IF loading the Available_Skills fails, THEN THE Add_Skill_Modal SHALL show an error message and a Retry action.
7. WHEN the user activates Save with a skill selected, THE Client SHALL send the selected `skill_id` and `skill_level` to the User_Skills_API.
8. WHILE the add request is pending, THE Add_Skill_Modal SHALL disable Save.
9. WHEN the add succeeds, THE Client SHALL close the modal, refresh the Profile and the Available_Skills, and show a success message.
10. IF the add fails, THEN THE Add_Skill_Modal SHALL stay open with the selection kept and show the error message.
11. WHEN the user activates Cancel or presses Escape, THE Client SHALL close the Add_Skill_Modal without saving.

### Requirement 14: Edit skill modal

**User Story:** As a signed-in user, I want to change or remove a skill from a modal, so that I can keep my levels accurate.

#### Acceptance Criteria

1. WHEN the Edit_Skill_Modal opens, THE Client SHALL show the skill name as read-only text and the Skill_Level options with the current level selected.
2. WHILE the skill has `locked` set to `FALSE`, THE Edit_Skill_Modal SHALL enable the level options, a Save button and a Remove skill button.
3. WHEN the user activates Save with a changed level, THE Client SHALL send the new `skill_level` to the User_Skills_API.
4. WHEN the level update succeeds, THE Client SHALL close the modal, refresh the Profile and show a success message.
5. WHEN the user activates Remove skill, THE Client SHALL ask the user to confirm and, WHEN the user confirms, send the delete request.
6. WHEN the removal succeeds, THE Client SHALL close the modal, refresh the Profile and show a success message.
7. WHILE the skill has `locked` set to `TRUE`, THE Edit_Skill_Modal SHALL disable the level options, hide or disable Save and Remove skill, and show the text "This skill level is locked because it was determined by an assessment. Retake the assessment to update it."
8. IF an update or removal fails, THEN THE Edit_Skill_Modal SHALL stay open and show the error message.
9. WHEN the user activates Cancel or presses Escape, THE Client SHALL close the Edit_Skill_Modal without saving.
10. WHERE the selected level equals the current level, THE Edit_Skill_Modal SHALL keep Save disabled.

### Requirement 15: Modal behaviour and accessibility

**User Story:** As a user of the keyboard or a screen reader, I want the modals to behave like standard dialogs, so that I can use them without a mouse.

#### Acceptance Criteria

1. THE Client SHALL provide one reusable Modal component in `src/components` with a story and tests, used by all three modals.
2. WHEN a modal opens, THE Modal SHALL move focus into the modal.
3. WHILE a modal is open, THE Modal SHALL keep keyboard focus inside it.
4. WHEN a modal closes, THE Modal SHALL return focus to the element that opened it.
5. THE Modal SHALL expose `role="dialog"`, `aria-modal="true"` and an accessible name from its title.
6. WHEN the user activates the backdrop of a modal with unsaved changes, THE Modal SHALL stay open.
7. THE Client SHALL announce success and error messages to assistive technology through a live region.

### Requirement 16: Sidebar user menu

**User Story:** As a signed-in user, I want Edit Profile to be the one entry for profile and skills, so that the menu is not redundant.

#### Acceptance Criteria

1. THE User_Menu SHALL NOT contain an Edit Skills item.
2. THE User_Menu SHALL contain Edit Profile, Account Settings and Logout, in that order.
3. WHEN the user activates Edit Profile, THE Client SHALL navigate to `/settings/profile`.
4. THE Sidebar SHALL keep the My Skills navigation item linking to `/skills`.
5. WHEN a user opens `/settings/skills`, THE Client SHALL redirect to `/settings/profile`.
6. THE Client SHALL remove the Edit Skills page component and its test.

### Requirement 17: Client conventions

**User Story:** As a maintainer, I want the new client code to follow the repository rules, so that lint and tests stay green.

#### Acceptance Criteria

1. THE Client SHALL keep the profile code in a `features/profile` folder with `api/`, `schemas/`, `hooks/`, `components/` and `pages/` subfolders and export a `RouteObject[]` from its `index.ts`.
2. THE Client SHALL keep styled-components in `*.styles.ts` files with the `Styled` prefix and use theme tokens for colours.
3. THE Client SHALL use named exports only.
4. THE Client SHALL keep every test in a `__tests__/` folder of the code under test.
5. THE Client SHALL NOT store tokens or profile data in `localStorage` or `sessionStorage`.
6. THE Client SHALL send every request with `credentials: 'include'` through the shared API client, including its single refresh on a 401.
7. THE Client SHALL pass `npm run lint`, `npm run typecheck` and `npm test`.

### Requirement 18: Server conventions and decision log

**User Story:** As a maintainer, I want the server changes to follow the repository rules and be logged.

#### Acceptance Criteria

1. THE Server SHALL follow the feature layout routes → controllers → services → repositories, and a feature SHALL NOT import another feature.
2. THE Server SHALL regenerate `sqlc` output with `make sqlc` and SHALL NOT hand-edit generated files.
3. THE Server SHALL use `features/user_skills/internal/fakerepo` and `testdb` for service and database tests.
4. THE Server SHALL pass `make lint` and `make test`.
5. THE project SHALL record the decision to evolve the existing `user_skills` table in `.worklog/README.md` as the next decision ID, in the same commit as the migration.
