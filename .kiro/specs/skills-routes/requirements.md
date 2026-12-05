# Requirements Document

## Introduction

This feature exposes the existing skills feature over HTTP and connects it to the main router. The skills feature (`features/skills`) already provides a `SkillsRepository` with Create, GetByID, ListRoots, ListChildren, Update and Delete operations, and sentinel errors for failure cases. Skills form a hierarchy: a skill has an optional parent skill, and names are unique among siblings.

The new endpoints follow the conventions of the status feature: a feature root package exposes `RegisterRoutes`, the feature is split into routes, controllers and services layers, every response uses the shared Response_Envelope, and failures are written through the application error writer.

This spec supersedes two constraints of the earlier `postgres-skills-feature` spec: Requirement 8.4 (the skills feature has no routes) and Requirement 8.3 (the `app` package does not import `features/skills`). The constraint that `features/skills` does not import `app` packages or other features remains in force.

## Glossary

- **Skills_API**: The set of HTTP endpoints for skills added by this feature.
- **Skills_Feature**: The Go package tree rooted at `apps/server/features/skills`.
- **Skills_Repository**: The `SkillsRepository` interface of the Skills_Feature.
- **Skills_Controller**: The component that decodes skill requests, validates them, calls the Skills_Service, and writes responses.
- **Skills_Service**: The component between the Skills_Controller and the Skills_Repository that applies skill business rules.
- **Skills_Router**: The component that maps skill paths and HTTP methods to Skills_Controller handlers.
- **Main_Router**: The `http.ServeMux` built by `routes.NewRouter` from the registrars listed in `buildHandler` in `app/app.go`.
- **Response_Envelope**: The JSON object `{"success": bool, "message": string, "data": any}` written by `shared/response`.
- **Skill_Resource**: The JSON representation of a skill: `id` (integer), `name` (string), `parent_id` (integer or null), `created_at` (RFC 3339 string), `updated_at` (RFC 3339 string).
- **Skill_Input**: The JSON request body for create and update: `name` (string, required) and `parent_id` (integer or null, optional).
- **Root_Skill**: A skill whose `parent_id` is null.
- **Isolation_Test**: The test in `features/skills/isolation_test.go` that enforces import boundaries of the Skills_Feature.
- **Valid_Skill_Name**: A name that, after trimming leading and trailing whitespace, has at least 1 and at most 255 characters.

## Requirements

### Requirement 1: Create a skill

**User Story:** As an API client, I want to create a skill, so that I can add it to the skill hierarchy.

#### Acceptance Criteria

1. WHEN a client sends `POST /api/skills` with a valid Skill_Input, THE Skills_API SHALL create the skill and respond with status 201 and a Response_Envelope whose `success` is true and whose `data` is the Skill_Resource of the created skill.
2. WHEN a client sends `POST /api/skills` with a Skill_Input that omits `parent_id` or sets `parent_id` to null, THE Skills_API SHALL create a Root_Skill.
3. WHEN a client sends `POST /api/skills` with a Skill_Input that has a Valid_Skill_Name, THE Skills_Service SHALL store the name trimmed of leading and trailing whitespace.

### Requirement 2: Get a skill

**User Story:** As an API client, I want to retrieve a skill by its identifier, so that I can read its details.

#### Acceptance Criteria

1. WHEN a client sends `GET /api/skills/{id}` for an existing skill, THE Skills_API SHALL respond with status 200 and a Response_Envelope whose `success` is true and whose `data` is the Skill_Resource of that skill.

### Requirement 3: List root skills or all skills

**User Story:** As an API client, I want to list the top-level skills, or optionally every skill regardless of its parent, so that I can either start browsing the hierarchy or get a flat view of all skills.

#### Acceptance Criteria

1. WHEN a client sends `GET /api/skills`, THE Skills_API SHALL respond with status 200 and a Response_Envelope whose `success` is true and whose `data` is a JSON array of the Skill_Resource of every Root_Skill, in the order returned by the Skills_Repository.
2. WHEN no Root_Skill exists, THE Skills_API SHALL respond with status 200 and a `data` value of an empty JSON array.
3. WHEN a client sends `GET /api/skills?all=true`, THE Skills_API SHALL respond with status 200 and a Response_Envelope whose `success` is true and whose `data` is a JSON array of the Skill_Resource of every skill, whether or not it has a parent and at any depth, ordered by `name` and then by `id`.
4. WHEN a client sends `GET /api/skills?all=false` or `GET /api/skills` without an `all` parameter, THE Skills_API SHALL list only Root_Skills as described in criterion 1.
5. WHEN `all=true` is used and no skill exists, THE Skills_API SHALL respond with status 200 and a `data` value of an empty JSON array.
6. IF the `all` query parameter is present with a value other than `true` or `false`, THEN THE Skills_API SHALL respond with status 400 and a Response_Envelope whose `success` is false and whose `message` identifies the `all` parameter.
7. THE Skills_Repository SHALL provide a `ListAll` operation that returns every skill ordered by `name` and then by `id`, backed by a new sqlc query, and the Skills_Feature SHALL regenerate the sqlc code so that it stays in sync.

### Requirement 4: List child skills

**User Story:** As an API client, I want to list the children of a skill, so that I can browse down the hierarchy.

#### Acceptance Criteria

1. WHEN a client sends `GET /api/skills/{id}/children` for an existing skill, THE Skills_API SHALL respond with status 200 and a Response_Envelope whose `success` is true and whose `data` is a JSON array of the Skill_Resource of every direct child of that skill, in the order returned by the Skills_Repository.
2. WHEN the skill has no children, THE Skills_API SHALL respond with status 200 and a `data` value of an empty JSON array.
3. WHEN a client sends `GET /api/skills/{id}/children` for a skill that does not exist, THE Skills_API SHALL respond with status 404.

### Requirement 5: Update a skill

**User Story:** As an API client, I want to rename or move a skill, so that I can keep the hierarchy accurate.

#### Acceptance Criteria

1. WHEN a client sends `PUT /api/skills/{id}` with a valid Skill_Input for an existing skill, THE Skills_API SHALL replace the name and parent of the skill and respond with status 200 and a Response_Envelope whose `success` is true and whose `data` is the updated Skill_Resource.
2. WHEN a client sends `PUT /api/skills/{id}` with a Skill_Input that omits `parent_id` or sets `parent_id` to null, THE Skills_API SHALL make the skill a Root_Skill.
3. WHEN a client sends `PUT /api/skills/{id}` with a Skill_Input that has a Valid_Skill_Name, THE Skills_Service SHALL store the name trimmed of leading and trailing whitespace.

### Requirement 6: Delete a skill

**User Story:** As an API client, I want to delete a skill, so that I can remove skills that are no longer needed.

#### Acceptance Criteria

1. WHEN a client sends `DELETE /api/skills/{id}` for an existing skill that has no children, THE Skills_API SHALL delete the skill and respond with status 200 and a Response_Envelope whose `success` is true and whose `data` is null.
2. WHEN a client has deleted a skill with `DELETE /api/skills/{id}`, THE Skills_API SHALL respond with status 404 to a subsequent `GET /api/skills/{id}` for the same identifier.

### Requirement 7: Request validation

**User Story:** As an API client, I want invalid requests rejected with a clear message, so that I can correct them.

#### Acceptance Criteria

1. IF the `{id}` path segment is not a base-10 integer greater than or equal to 1 that fits in a signed 64-bit integer, THEN THE Skills_API SHALL respond with status 400, a Response_Envelope whose `success` is false and whose `data` is null.
2. IF the request body of a create or update request is not a single valid JSON object, THEN THE Skills_API SHALL respond with status 400 and a Response_Envelope whose `success` is false.
3. IF the request body of a create or update request contains a field other than `name` and `parent_id`, THEN THE Skills_API SHALL respond with status 400 and a Response_Envelope whose `success` is false.
4. IF the `name` of a Skill_Input is missing, is not a string, or is not a Valid_Skill_Name, THEN THE Skills_API SHALL respond with status 422 and a Response_Envelope whose `success` is false and whose `message` identifies the `name` field.
5. IF the `parent_id` of a Skill_Input is neither null nor an integer greater than or equal to 1, THEN THE Skills_API SHALL respond with status 422 and a Response_Envelope whose `success` is false and whose `message` identifies the `parent_id` field.
6. IF the request body of a create or update request exceeds 1 MiB, THEN THE Skills_API SHALL respond with status 413 and a Response_Envelope whose `success` is false.
7. IF a validation check fails, THEN THE Skills_Controller SHALL reject the request before calling the Skills_Repository.

### Requirement 8: Error mapping

**User Story:** As an API client, I want repository failures reported with meaningful HTTP status codes, so that I can react to each failure.

#### Acceptance Criteria

1. IF the Skills_Repository returns `ErrNotFound`, THEN THE Skills_API SHALL respond with status 404 and a Response_Envelope whose `success` is false and whose `data` is null.
2. IF the Skills_Repository returns `ErrDuplicateName`, THEN THE Skills_API SHALL respond with status 409 and a Response_Envelope whose `success` is false and whose `data` is null.
3. IF the Skills_Repository returns `ErrHasChildren`, THEN THE Skills_API SHALL respond with status 409 and a Response_Envelope whose `success` is false and whose `data` is null.
4. IF the Skills_Repository returns `ErrParentNotFound`, THEN THE Skills_API SHALL respond with status 422 and a Response_Envelope whose `success` is false and whose `data` is null.
5. IF the Skills_Repository returns `ErrInvalidHierarchy`, THEN THE Skills_API SHALL respond with status 422 and a Response_Envelope whose `success` is false and whose `data` is null.
6. IF the Skills_Repository returns an error that is not one of the sentinel errors, THEN THE Skills_API SHALL respond with status 500 and the message "Internal server error", and THE Skills_API SHALL omit the internal error text from the response body.
7. WHEN the Skills_Service maps a sentinel error to an HTTP status, THE Skills_Service SHALL preserve the original error as the cause so that the error chain still matches the sentinel with `errors.Is`.

### Requirement 9: Method handling and route patterns

**User Story:** As an API client, I want unsupported methods rejected consistently, so that I get the same error format as the rest of the API.

#### Acceptance Criteria

1. IF a client sends a method that is not supported for a Skills_API path, THEN THE Skills_Router SHALL respond with status 405, an `Allow` header listing the supported methods for that path, and a Response_Envelope whose `success` is false.
2. THE Skills_Router SHALL support GET and POST on `/api/skills`, GET, PUT and DELETE on `/api/skills/{id}`, and GET on `/api/skills/{id}/children`.
3. WHEN the Skills_Router writes a response, THE Skills_Router SHALL set the `Content-Type` header to `application/json; charset=utf-8`.

### Requirement 10: Registration on the main router

**User Story:** As a maintainer, I want the skills routes registered the same way as the status routes, so that adding the feature follows the existing convention.

#### Acceptance Criteria

1. THE Skills_Feature root package SHALL expose a `RegisterRoutes` function that builds the Skills_Service and Skills_Controller from a Skills_Repository and registers the Skills_Router on a given `http.ServeMux`.
2. THE `buildHandler` function SHALL pass the skills route registrar to `routes.NewRouter` together with the status registrar.
3. WHEN the App is created, THE App SHALL construct the Skills_Repository from its database pool and pass it to the skills route registrar.
4. WHEN a request matches a skills path, THE Main_Router SHALL dispatch it to the Skills_Router and THE Main_Router SHALL keep returning the 404 Response_Envelope for paths that match no registered route.
5. WHEN the Main_Router is wrapped by the global middleware chain, THE Skills_API SHALL be served inside the Recovery and Logging middleware, in the same order as the status route.
6. THE Skills_Router SHALL accept route-specific middleware in the same form as the status route's `Register` function.

### Requirement 11: Import boundaries

**User Story:** As a maintainer, I want the module boundaries to reflect that skills now has routes, so that the architecture stays consistent.

#### Acceptance Criteria

1. THE `app` package tree SHALL be permitted to import `features/skills`.
2. THE Skills_Feature SHALL import the shared response package and the `app/errors` and `app/middleware` packages only where needed to follow the status feature's conventions.
3. THE Skills_Feature SHALL NOT import any other `app` package or any other feature.
4. THE Isolation_Test SHALL fail WHEN a non-test file of the Skills_Feature imports an `app` package other than `app/errors` and `app/middleware`, or imports another feature.
5. THE Isolation_Test SHALL no longer fail WHEN a file under `app` imports `features/skills`.
6. THE Skills_Feature repositories and db packages SHALL NOT import any `app` package.

### Requirement 12: JSON serialization

**User Story:** As an API client, I want consistent JSON shapes, so that I can parse responses reliably.

#### Acceptance Criteria

1. THE Skills_Controller SHALL serialize every skill as a Skill_Resource with exactly the fields `id`, `name`, `parent_id`, `created_at` and `updated_at`.
2. THE Skills_Controller SHALL serialize `parent_id` as JSON null for a Root_Skill.
3. THE Skills_Controller SHALL serialize `created_at` and `updated_at` as RFC 3339 strings in UTC.
4. THE Skills_Controller SHALL parse a Skill_Input from JSON into the name and parent values passed to the Skills_Service.
5. FOR ALL Skill_Resource values, encoding to JSON, decoding, and encoding again SHALL produce an equivalent Skill_Resource (round-trip property).
6. FOR ALL valid Skill_Input values, encoding the parsed Skill_Input back to JSON and parsing it again SHALL produce an equivalent Skill_Input (round-trip property).
