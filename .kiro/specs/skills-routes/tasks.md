# Implementation Plan: Skills Routes

## Overview

Expose the existing skills repository over HTTP. The work is in Go under `apps/server/`. It adds a `ListAll` repository operation (new sqlc query), then the services, controllers and routes layers of `features/skills`, then `skills.RegisterRoutes`, then the wiring in `app/app.go`, and finally the isolation test changes. Property tests use `pgregory.net/rapid` and run against an in-memory fake repository (`features/skills/internal/fakerepo`) so they need no database. Repository integration tests use the existing `testdb` helper and skip when no database URL is set.

## Tasks

- [x] 1. Add ListAll to the repository
  - [x] 1.1 Add the `ListAllSkills` sqlc query and regenerate
    - Add `-- name: ListAllSkills :many` with `SELECT * FROM skills ORDER BY name, id;` to `features/skills/queries/skills.sql`
    - Run `make sqlc` and keep the regenerated `features/skills/db/skills.sql.go`
    - _Requirements: 3.7_
  - [x] 1.2 Add `ListAll` to `SkillsRepository` and implement it
    - Add `ListAll(ctx) ([]Skill, error)` to the interface in `features/skills/repositories/skills_repository.go`
    - Implement it over `ListAllSkills` with an `opListAll` constant, the existing `toSkills` helper and `mapError`, following `ListRoots`
    - Return an empty non-nil slice when no skill exists
    - Update any existing test doubles that implement `SkillsRepository` so the build passes
    - _Requirements: 3.1, 3.3, 3.5, 3.7_
  - [x] 1.3 Write integration test for ListAll
    - In `skills_repository_integration_test.go` style using `testdb`: insert a mixed hierarchy and assert the result contains every skill ordered by name then id; assert an empty table returns an empty slice
    - _Requirements: 3.3, 3.5, 3.7_
  - [x] 1.4 Create the in-memory fake repository `features/skills/internal/fakerepo`
    - Implement all `SkillsRepository` methods in memory, including `ListAll` ordered by name then id, unique sibling names, parent existence, `ErrHasChildren` on delete and `ErrInvalidHierarchy` for self-parent
    - Allow tests to script an error per method and to record calls
    - _Requirements: 3.3, 8.1, 8.2, 8.3, 8.4, 8.5_

- [x] 2. Implement the skills service
  - [x] 2.1 Implement `features/skills/services/skills_service.go`
    - Define `SkillView` and `SkillsService` with `Create`, `Get`, `ListRoots`, `ListAll`, `ListChildren`, `Update` and `Delete`
    - Trim `name` with `strings.TrimSpace` before calling the repository on create and update
    - Map `repositories.Skill` to `SkillView`; return empty non-nil slices for empty lists
    - Add `mapRepoErr(op, err)` returning `apperrors.New(status, message, err)` per the design table (404, 409, 409, 422, 422, and 500 "Internal server error" for any other error)
    - _Requirements: 1.3, 5.3, 8.1, 8.2, 8.3, 8.4, 8.5, 8.6, 8.7_
  - [x] 2.2 Write property test for name trimming
    - **Property 1: Name is stored trimmed on create and update**
    - **Validates: Requirements 1.3, 5.3**
  - [x] 2.3 Write property test for error chain preservation
    - **Property 17: Mapped sentinel errors remain matchable with errors.Is**
    - **Validates: Requirements 8.7**
  - [x] 2.4 Write unit tests for the service
    - Table-driven sentinel to status and message mapping; unmapped error gives 500 with message "Internal server error"; list methods return empty non-nil slices
    - _Requirements: 8.1, 8.2, 8.3, 8.4, 8.5, 8.6_

- [x] 3. Implement the skills controller
  - [x] 3.1 Add the resource and input types in `features/skills/controllers`
    - Define `skillResource` with the five JSON fields and `toSkillResource(services.SkillView)` that formats timestamps with `t.UTC().Format(time.RFC3339)` and keeps `parent_id` null for roots
    - Define `skillInput` with a pointer `Name` and `ParentID`, plus encode and parse helpers used by the round-trip tests
    - _Requirements: 12.1, 12.2, 12.3, 12.4_
  - [x] 3.2 Implement `SkillsServicer` and the handlers
    - Define the `SkillsServicer` interface and `SkillsController` with `Create`, `List`, `Get`, `Update`, `Delete` and `ListChildren`
    - Decode bodies with `http.MaxBytesReader` (1 MiB), `DisallowUnknownFields`, and a trailing-data check; respond 413 for oversized bodies and 400 for other decode failures
    - Validate `name` (present, string, trimmed length 1 to 255) and `parent_id` (null or integer >= 1) and respond 422 with messages naming the field
    - Parse `{id}` with `strconv.ParseInt(s, 10, 64)` and require >= 1, else 400
    - In `List`, treat an absent `all` or `all=false` as roots, `all=true` as all skills, and any other value as 400 naming `all`
    - Respond 201 for create and 200 otherwise; delete returns `data: null`; write errors through `apperrors.WriteError`
    - Reject invalid requests before calling the service
    - _Requirements: 1.1, 1.2, 2.1, 3.1, 3.2, 3.3, 3.4, 3.5, 3.6, 4.1, 4.2, 4.3, 5.1, 5.2, 6.1, 7.1, 7.2, 7.3, 7.4, 7.5, 7.6, 7.7, 9.3, 12.4_
  - [x] 3.3 Write property test for resource serialization
    - **Property 19: Skill resources serialize with exactly the required fields**
    - **Validates: Requirements 12.1, 12.2**
  - [x] 3.4 Write property test for timestamp serialization
    - **Property 20: Timestamps serialize as UTC RFC 3339**
    - **Validates: Requirements 12.3**
  - [x] 3.5 Write property test for Skill_Resource round trip
    - **Property 21: Skill_Resource round-trips through JSON**
    - **Validates: Requirements 12.5**
  - [x] 3.6 Write property test for Skill_Input round trip
    - **Property 22: Skill_Input round-trips through JSON**
    - **Validates: Requirements 12.6**
  - [x] 3.7 Write property test for invalid id segments
    - **Property 10: Invalid id path segments are rejected**
    - **Validates: Requirements 7.1**
  - [x] 3.8 Write property test for malformed bodies
    - **Property 11: Malformed request bodies are rejected**
    - **Validates: Requirements 7.2**
  - [x] 3.9 Write property test for unknown fields
    - **Property 12: Unknown fields are rejected**
    - **Validates: Requirements 7.3**
  - [x] 3.10 Write property test for invalid names
    - **Property 13: Invalid names are rejected with 422**
    - **Validates: Requirements 7.4**
  - [x] 3.11 Write property test for invalid parent_id values
    - **Property 14: Invalid parent_id values are rejected with 422**
    - **Validates: Requirements 7.5**
  - [x] 3.12 Write property test for invalid `all` values
    - **Property 5: Invalid `all` values are rejected**
    - **Validates: Requirements 3.6**
  - [x] 3.13 Write property test for sentinel error status mapping
    - **Property 15: Repository sentinel errors map to the correct status code**
    - **Validates: Requirements 8.1, 8.2, 8.3, 8.4, 8.5**
  - [x] 3.14 Write property test for unmapped errors
    - **Property 16: Unmapped repository errors become a generic 500 without leaking details**
    - **Validates: Requirements 8.6**
  - [x] 3.15 Write unit tests for the controller
    - Body exactly 1 MiB accepted and 1 MiB plus one byte gives 413; a service stub that calls `t.Fatal` proves no service call happens on validation failure; empty lists serialize as `[]`; delete responds with `data: null`
    - _Requirements: 3.2, 3.5, 4.2, 6.1, 7.6, 7.7_

- [x] 4. Implement the skills routes
  - [x] 4.1 Implement `features/skills/routes/skills_routes.go`
    - `Register(mux, controller, mws ...middleware.Middleware)` registers `/api/skills`, `/api/skills/{id}` and `/api/skills/{id}/children` with manual method dispatch, following `status/routes.Register`
    - Answer unsupported methods with 405, an `Allow` header listing the supported methods for that pattern, and the error envelope
    - Apply route-specific middleware in the same form as the status route
    - _Requirements: 9.1, 9.2, 9.3, 10.6_
  - [x] 4.2 Write property test for 405 handling
    - **Property 18: Unsupported methods yield a 405 envelope with the correct Allow header**
    - **Validates: Requirements 9.1**
  - [x] 4.3 Write unit tests for the router
    - All six method and path combinations reach the controller; route-specific middleware wraps the handler; `Content-Type` is `application/json; charset=utf-8` for each method
    - _Requirements: 9.2, 9.3, 10.6_

- [x] 5. Add `skills.RegisterRoutes`
  - [x] 5.1 Implement `RegisterRoutes(repo) routes.RouteRegistrar` in `features/skills/skills.go`
    - Build the service and controller from `repo` and return a registrar that calls `skillsroutes.Register`
    - _Requirements: 10.1, 10.2, 10.3_
  - [x] 5.2 Write property test for get after create
    - **Property 2: Get after create returns an equivalent resource**
    - **Validates: Requirements 2.1**
  - [x] 5.3 Write property test for listing roots
    - **Property 3: Listing roots returns exactly the created root skills**
    - **Validates: Requirements 3.1, 3.2, 3.4**
  - [x] 5.4 Write property test for listing all skills
    - **Property 4: Listing all skills returns every skill ordered by name then id**
    - **Validates: Requirements 3.3, 3.5**
  - [x] 5.5 Write property test for listing children
    - **Property 6: Listing children returns exactly the direct children**
    - **Validates: Requirements 4.1, 4.2**
  - [x] 5.6 Write property test for children of a missing skill
    - **Property 7: Children of a non-existent skill yield 404**
    - **Validates: Requirements 4.3**
  - [x] 5.7 Write property test for update
    - **Property 8: Update replaces both name and parent**
    - **Validates: Requirements 5.1, 5.2**
  - [x] 5.8 Write property test for delete
    - **Property 9: Delete removes the skill**
    - **Validates: Requirements 6.1, 6.2**
  - [x] 5.9 Write unit tests for RegisterRoutes
    - With the fake repository and a fresh mux, all six documented method and path combinations return working responses
    - _Requirements: 9.2, 10.1_

- [x] 6. Checkpoint: skills feature complete
  - Ensure `go build ./...` and `go test ./features/skills/...` pass, and `sqlc generate` leaves no diff. Ask the user if questions arise.

- [x] 7. Wire skills into the app
  - [x] 7.1 Update `app/app.go`
    - Change `buildHandler` to take a `skillsrepo.SkillsRepository` and pass `status.RegisterRoutes` and `skills.RegisterRoutes(repo)` to `routes.NewRouter`, keeping the `Recovery` then `Logging` chain
    - In `New`, build the repository with `skills.NewRepository(pool)` and pass it to `buildHandler`
    - _Requirements: 10.2, 10.3, 10.4, 10.5, 11.1_
  - [x] 7.2 Update `app/app_test.go` and related tests
    - Give `newTestApp` and other `buildHandler` callers a minimal in-memory fake `SkillsRepository` defined in the test file so tests run without Postgres
    - Add tests that `GET /api/skills` succeeds through the full middleware chain, an unmatched path still returns the 404 envelope, and a panic in a skills handler is recovered and logged in the same order as the status route
    - _Requirements: 10.2, 10.4, 10.5_

- [x] 8. Update the isolation test
  - [x] 8.1 Update `features/skills/isolation_test.go`
    - Remove `TestAppDoesNotImportSkillsFeature`
    - Relax `TestSkillsFeatureIsIndependent` so non-test files may import `app/errors` and `app/middleware` (and their sub-packages) but no other `app` package and no other feature
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5_
  - [x] 8.2 Add `TestSkillsRepositoriesAndDBDoNotImportApp`
    - Walk `features/skills/repositories` and `features/skills/db` and fail on any import with the `app` prefix
    - _Requirements: 11.6_

- [x] 9. Final checkpoint
  - Run `make lint` and `make test` without a database, then run the integration tests with `DATABASE_URL` set. Ensure all tests pass, ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster MVP.
- Each task references specific requirements for traceability.
- Property tests use `pgregory.net/rapid` with at least 100 iterations and a tag comment `// Feature: skills-routes, Property N: <title>` followed by `// **Validates: Requirements X.Y**`.
- Each property test lives in its own `_prop_test.go` file so parallel tasks do not collide.
- Update `apps/server/README.md` only if the user asks; documentation tasks are out of scope here.

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1"] },
    { "id": 1, "tasks": ["1.2"] },
    { "id": 2, "tasks": ["1.3", "1.4"] },
    { "id": 3, "tasks": ["2.1"] },
    { "id": 4, "tasks": ["2.2", "2.3", "2.4", "3.1"] },
    { "id": 5, "tasks": ["3.2", "3.3", "3.4", "3.5"] },
    { "id": 6, "tasks": ["3.6", "3.7", "3.8", "3.9", "3.10", "3.11", "3.12", "3.13", "3.14", "3.15"] },
    { "id": 7, "tasks": ["4.1"] },
    { "id": 8, "tasks": ["4.2", "4.3", "5.1"] },
    { "id": 9, "tasks": ["5.2", "5.3", "5.4", "5.5", "5.6", "5.7", "5.8", "5.9"] },
    { "id": 10, "tasks": ["6"] },
    { "id": 11, "tasks": ["7.1", "8.1"] },
    { "id": 12, "tasks": ["7.2", "8.2"] },
    { "id": 13, "tasks": ["9"] }
  ]
}
```

- [x] 10. Move controller tests into a dedicated folder
  - [x] 10.1 Move the nine tests that use only the exported controller API into `features/skills/controllers/tests/` (package `tests`)
    - Move the `testdata/rapid` failure file with them
  - [x] 10.2 Merge the four serialization property tests (Properties 19-22) into `features/skills/controllers/skill_types_test.go`
    - They use unexported names, so they stay in package `controllers`
  - [x] 10.3 Run `make lint` and `go test ./...`
