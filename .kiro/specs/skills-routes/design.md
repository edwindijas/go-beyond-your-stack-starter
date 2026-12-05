# Design Document

## Overview

This feature adds an HTTP layer on top of the existing `features/skills` repository and registers it on the main router, following the same routes → controllers → services layering already used by `features/status`. It adds one new repository capability (`ListAll`) backed by a new sqlc query, so `GET /api/skills` can serve either the root-only view or a flat view of the whole hierarchy depending on an `all` query parameter.

Two design decisions were confirmed with the user during requirements and carry into this design without further discussion:

- `PUT /api/skills/{id}` replaces both `name` and `parent_id` of a skill (a full replace, not a partial patch). Omitting `parent_id` or sending it as `null` moves the skill to the root.
- `features/skills` is permitted to import `app/errors` and `app/middleware`, in addition to `shared/response`, to follow the status feature's conventions. It still must not import any other `app` package or any other feature.

## Architecture

The skills feature gains three new sub-packages, mirroring `features/status`:

```
features/skills/
  routes/        -- maps HTTP method+path to controller methods, owns 405 handling
  controllers/   -- decodes/validates requests, calls the service, writes responses
  services/      -- business rules (trimming, validation delegation) between controller and repository
  repositories/  -- existing SkillsRepository, gains ListAll
  db/            -- existing sqlc-generated code, gains ListAllSkills
  skills.go      -- existing root package, gains RegisterRoutes
```

`app/app.go`'s `buildHandler` is extended to also construct the skills repository from the pool and pass `skills.RegisterRoutes` to `routes.NewRouter`, alongside `status.RegisterRoutes`. Because `RouteRegistrar` is `func(mux *http.ServeMux)` and takes no other arguments, `skills.RegisterRoutes` cannot itself take a repository as a parameter — see "RegisterRoutes signature" below for how the repository is supplied.

```mermaid
flowchart LR
    subgraph app
        AppGo[app.go buildHandler] --> Routes[routes.NewRouter]
    end
    subgraph skills feature
        RegisterRoutes[skills.RegisterRoutes] --> SkillsRouter[skills/routes.Register]
        SkillsRouter --> Controller[skills/controllers.SkillsController]
        Controller --> Service[skills/services.SkillsService]
        Service --> Repo[repositories.SkillsRepository]
        Repo --> DB[(skills db / sqlc)]
    end
    Routes --> SkillsRouter
    Routes --> StatusRouter[status.RegisterRoutes]
    AppGo -. constructs .-> Repo
```

## Components and Interfaces

### RegisterRoutes signature and repository wiring

The status feature's `RegisterRoutes(mux *http.ServeMux)` constructs its own in-memory repository internally, because that repository has no external dependency. The skills repository needs a database handle, which only `app` has (via `pool`). Introducing a parameter breaks the `routes.RouteRegistrar` signature `func(mux *http.ServeMux)` that `routes.NewRouter` accepts.

Decision: keep `RouteRegistrar` unchanged and have the skills feature expose a constructor that *returns* a `RouteRegistrar` closed over the repository, rather than changing `RouteRegistrar` itself:

```go
// features/skills/skills.go
func RegisterRoutes(repo repositories.SkillsRepository) routes.RouteRegistrar {
    service := services.NewSkillsService(repo)
    controller := controllers.NewSkillsController(service)
    return func(mux *http.ServeMux) {
        skillsroutes.Register(mux, controller)
    }
}
```

`app/app.go` changes to:

```go
func buildHandler(repo skillsrepo.SkillsRepository) http.Handler {
    router := routes.NewRouter(
        status.RegisterRoutes,
        skills.RegisterRoutes(repo),
    )
    return middleware.Chain(router, middleware.Recovery, middleware.Logging)
}
```

`New` builds the repository from the pool (`skills.NewRepository(pool)`, already exported) and passes it to `buildHandler`. This satisfies Requirement 10.1–10.3 while keeping `app/routes.RouteRegistrar` untouched, so `status.RegisterRoutes` and the router/middleware tests for 404/405/logging/recovery keep working unmodified.

**Effect on existing tests**: `app/app_test.go`'s `newTestApp` currently calls `buildHandler()` with no arguments. Since `buildHandler` gains a required parameter, `newTestApp` must pass a repository. The design uses a minimal in-memory fake `SkillsRepository` (defined alongside the test, satisfying the interface) so `app` tests keep running without Postgres, consistent with the comment "these tests run without Postgres." No other existing test changes.

### features/skills/skills.go (root package)

```go
// NewRepository returns a SkillsRepository backed by the given database handle. (existing, unchanged)
func NewRepository(db db.DBTX) repositories.SkillsRepository

// RegisterRoutes builds the Skills_Service and Skills_Controller from repo and
// returns a RouteRegistrar that attaches the skills routes to a mux.
func RegisterRoutes(repo repositories.SkillsRepository) routes.RouteRegistrar
```

### features/skills/routes

```go
// Register maps GET/POST /api/skills, GET/PUT/DELETE /api/skills/{id} and
// GET /api/skills/{id}/children to controller methods, and answers any other
// method on those paths with 405 + Allow header, following status/routes.Register.
func Register(mux *http.ServeMux, controller *controllers.SkillsController, mws ...middleware.Middleware)
```

Implementation uses three `http.ServeMux` patterns (Go 1.22+ method-aware patterns are available per `go.mod`'s `go 1.23`, but the status feature uses the older manual-dispatch style with `mux.Handle(path, ...)` plus a method switch to control the 405 body/Allow header precisely). This design follows the same manual-dispatch style for consistency with `status/routes.go` and to retain full control of the `Allow` header and the 405 envelope: each of the three path patterns gets one `http.HandlerFunc` that switches on `r.Method`, writing 405 with `Allow` set to the comma-joined supported methods for that pattern when the method doesn't match.

Patterns and supported methods:

| Pattern | Methods |
|---|---|
| `/api/skills` | GET, POST |
| `/api/skills/{id}` | GET, PUT, DELETE |
| `/api/skills/{id}/children` | GET |

The `{id}` path parameter is extracted with `r.PathValue("id")` (Go 1.22+ `ServeMux` patterns support named segments), using patterns `"/api/skills/{id}"` and `"/api/skills/{id}/children"` registered via `mux.HandleFunc`. The `{id}` segment is parsed and validated in the controller (Requirement 7.1), not in the router.

### features/skills/controllers

```go
type SkillsServicer interface {
    Create(ctx context.Context, name string, parentID *int64) (services.SkillView, error)
    Get(ctx context.Context, id int64) (services.SkillView, error)
    ListRoots(ctx context.Context) ([]services.SkillView, error)
    ListAll(ctx context.Context) ([]services.SkillView, error)
    ListChildren(ctx context.Context, parentID int64) ([]services.SkillView, error)
    Update(ctx context.Context, id int64, name string, parentID *int64) (services.SkillView, error)
    Delete(ctx context.Context, id int64) error
}

type SkillsController struct {
    service SkillsServicer
}

func NewSkillsController(service SkillsServicer) *SkillsController

func (c *SkillsController) Create(w http.ResponseWriter, r *http.Request)
func (c *SkillsController) List(w http.ResponseWriter, r *http.Request)     // handles both ?all=true and root listing
func (c *SkillsController) Get(w http.ResponseWriter, r *http.Request)
func (c *SkillsController) Update(w http.ResponseWriter, r *http.Request)
func (c *SkillsController) Delete(w http.ResponseWriter, r *http.Request)
func (c *SkillsController) ListChildren(w http.ResponseWriter, r *http.Request)
```

The controller depends on an interface (`SkillsServicer`), not the concrete `*services.SkillsService`, following the same pattern as `controllers.StatusGetter`. This keeps controller unit tests decoupled from the real service.

**Request decoding and validation** (Requirement 7), performed entirely in the controller before any service/repository call:

1. Read the body with `http.MaxBytesReader(w, r.Body, 1<<20)` (1 MiB) wrapped so an oversized body yields a decode error; on that error respond 413 (Requirement 7.6).
2. `json.NewDecoder(body)`; call `.DisallowUnknownFields()` so an extra field triggers a decode error (Requirement 7.3); decode into a `skillInput struct { Name *string; ParentID *int64 }` (pointer `Name` so "missing" is distinguishable from empty string).
3. Confirm the decoded value is a single JSON object and the stream has no trailing tokens (call `Decode` once, then try `Decode(&struct{}{})` expecting `io.EOF`) to reject bodies like `{"name":"a"}{"name":"b"}` or top-level arrays/scalars (Requirement 7.2).
4. If any of steps 1–3 fail, respond 400 (Requirement 7.2) except the 413 case from step 1, which takes precedence when the failure is caused by the size limit (detected via `errors.As` against `*http.MaxBytesError` where available, else by checking the error text sentinel documented by `net/http`).
5. Validate `Name`: must be non-nil, and after `strings.TrimSpace` have length in `[1, 255]`; else respond 422 identifying `name` (Requirement 7.4).
6. Validate `ParentID`: nil is allowed; if non-nil, must be `>= 1`; else respond 422 identifying `parent_id` (Requirement 7.5).
7. Only after all checks pass does the controller call the service (Requirement 7.7).

For `{id}` path segments (Get, Update, Delete, ListChildren): parse with `strconv.ParseInt(idStr, 10, 64)`; reject (400) if parsing fails, or the parsed value is `< 1` (Requirement 7.1). `ParseInt` with bitSize 64 already rejects values that overflow a signed 64-bit integer.

For the `all` query parameter on `List`: read `r.URL.Query().Get("all")`. Empty (absent) or `"false"` → list roots. `"true"` → list all. Any other value → 400 identifying `all` (Requirement 3.6).

**Response shape** (Requirement 12): the controller defines

```go
type skillResource struct {
    ID        int64   `json:"id"`
    Name      string  `json:"name"`
    ParentID  *int64  `json:"parent_id"`
    CreatedAt string  `json:"created_at"` // RFC3339, UTC
    UpdatedAt string  `json:"updated_at"`
}
```

and a `toSkillResource(services.SkillView) skillResource` function that formats timestamps with `t.UTC().Format(time.RFC3339)`, guaranteeing exactly five keys and `parent_id: null` when the domain value's `ParentID` is `nil`.

### features/skills/services

```go
type SkillView struct {
    ID        int64
    Name      string
    ParentID  *int64
    CreatedAt time.Time
    UpdatedAt time.Time
}

type SkillsService struct {
    repo repositories.SkillsRepository
}

func NewSkillsService(repo repositories.SkillsRepository) *SkillsService

func (s *SkillsService) Create(ctx context.Context, name string, parentID *int64) (SkillView, error)
func (s *SkillsService) Get(ctx context.Context, id int64) (SkillView, error)
func (s *SkillsService) ListRoots(ctx context.Context) ([]SkillView, error)
func (s *SkillsService) ListAll(ctx context.Context) ([]SkillView, error)
func (s *SkillsService) ListChildren(ctx context.Context, parentID int64) ([]SkillView, error)
func (s *SkillsService) Update(ctx context.Context, id int64, name string, parentID *int64) (SkillView, error)
func (s *SkillsService) Delete(ctx context.Context, id int64) error
```

The service is responsible for:
- Trimming `name` with `strings.TrimSpace` before calling the repository, for both `Create` and `Update` (Requirements 1.3, 5.3). The controller has already confirmed the trimmed name is non-empty and ≤255 chars, so the service only trims and forwards.
- Mapping `repositories.Skill` to `SkillView` (a `net/http`-independent type, keeping the service free of HTTP concerns, matching `StatusService`'s pattern of returning plain values).
- Mapping repository sentinel errors to `*apperrors.AppError` (Requirement 8), via a `mapRepoErr(op string, err error) error` helper:

  | Repository sentinel | AppError status | AppError message |
  |---|---|---|
  | `repositories.ErrNotFound` | 404 | `"Skill not found"` |
  | `repositories.ErrDuplicateName` | 409 | `"A skill with this name already exists under this parent"` |
  | `repositories.ErrHasChildren` | 409 | `"Skill has child skills"` |
  | `repositories.ErrParentNotFound` | 422 | `"Parent skill not found"` |
  | `repositories.ErrInvalidHierarchy` | 422 | `"A skill cannot be its own parent"` |
  | anything else (including `nil` passthrough) | 500 | `"Internal server error"` |

  `mapRepoErr` always sets the sentinel (or the original error, for the unmapped case) as the `AppError.Err` cause via `apperrors.New(status, message, err)`, so `errors.Is(mapped, repositories.ErrNotFound)` etc. still succeeds through `AppError.Unwrap` (Requirement 8.7). The controller calls `apperrors.WriteError` with whatever the service returns, exactly like `StatusController.GetStatus` does; the service, not the controller, decides the mapping, consistent with the Service/Controller split and Requirement 8.7's wording ("WHEN the Skills_Service maps...").

### Repository and db changes

`repositories.SkillsRepository` gains one method:

```go
type SkillsRepository interface {
    Create(ctx context.Context, name string, parentID *int64) (Skill, error)
    GetByID(ctx context.Context, id int64) (Skill, error)
    ListRoots(ctx context.Context) ([]Skill, error)
    ListAll(ctx context.Context) ([]Skill, error) // new
    ListChildren(ctx context.Context, parentID int64) ([]Skill, error)
    Update(ctx context.Context, id int64, name string, parentID *int64) (Skill, error)
    Delete(ctx context.Context, id int64) error
}
```

New sqlc query, added to `features/skills/queries/skills.sql`:

```sql
-- name: ListAllSkills :many
SELECT * FROM skills ORDER BY name, id;
```

`make sqlc` (already wired in the `Makefile`) regenerates `features/skills/db/skills.sql.go` with a `ListAllSkills(ctx context.Context) ([]Skill, error)` method, which `skillsRepository.ListAll` calls and converts with the existing `toSkills` helper, following the same `opListAll` constant + `mapError` pattern already used by `ListRoots`/`ListChildren`.

### Isolation test changes

`isolation_test.go` currently has two tests:

- `TestAppDoesNotImportSkillsFeature` — asserts `app` never imports `features/skills`. This must be **removed or inverted**, since Requirement 11.1/11.5 now require `app` to import `features/skills` (via `app.go` calling `skills.NewRepository` and `skills.RegisterRoutes`). The design removes this test; the constraint it enforced is superseded and there is no replacement assertion needed in the other direction, since nothing in the spec forbids `app` from importing `features/skills`.
- `TestSkillsFeatureIsIndependent` — asserts `features/skills` never imports any `app/*` package or any other feature. This must be **relaxed** to allow `app/errors` and `app/middleware` specifically (Requirement 11.2–11.4), while continuing to forbid every other `app` package and every other feature. The design changes the `app` check from "any prefix of `modulePath/app`" to "any prefix of `modulePath/app` except exactly `modulePath/app/errors`, `modulePath/app/middleware`, or their sub-packages."

A third check is added to enforce Requirement 11.6 specifically (`repositories` and `db` sub-packages must not import `app` at all, even though the feature root/controllers/services may):

- `TestSkillsRepositoriesAndDBDoNotImportApp` — walks only `features/skills/repositories` and `features/skills/db` and fails if any import has the `app` prefix.

## Data Models

No new persisted data model: `ListAll` reuses the existing `skills` table and the existing `Skill` sqlc/domain struct. The only schema-adjacent addition is the new sqlc query file entry; no migration is needed since `ListAllSkills` is a read-only query over the existing table.

Wire-level `Skill_Resource` and `Skill_Input` are defined in the design above (controllers package). `SkillView` is the internal, HTTP-independent service/controller boundary type, mirroring `repositories.Skill` but decoupled so the controller never imports `repositories` directly — the controller only depends on `services.SkillView` and the `SkillsServicer` interface, keeping controllers/services/repositories as the three independently testable layers from Requirement 10's RegisterRoutes description.

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system-essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Name is stored trimmed on create and update

For any valid skill name (1–255 characters after trimming) surrounded by arbitrary leading/trailing whitespace, creating or updating a skill with that name SHALL result in a stored/returned name equal to the trimmed name.

**Validates: Requirements 1.3, 5.3**

### Property 2: Get after create returns an equivalent resource

For any valid Skill_Input, creating a skill and then getting it by the returned id SHALL yield a Skill_Resource with the same name and parent_id as the input (trimmed name, and parent_id null when omitted).

**Validates: Requirements 2.1**

### Property 3: Listing roots returns exactly the created root skills

For any set of skills created with a mix of null and non-null parent_id, listing with no `all` parameter, `all=false`, or omitted `all`, SHALL return exactly the subset whose parent_id is null, and SHALL exclude every skill with a non-null parent_id.

**Validates: Requirements 3.1, 3.2, 3.4**

### Property 4: Listing all skills returns every skill ordered by name then id

For any set of skills created at arbitrary depths (roots, children, grandchildren), `GET /api/skills?all=true` SHALL return exactly that full set, with no omissions or duplicates, sorted first by name and then by id.

**Validates: Requirements 3.3, 3.5**

### Property 5: Invalid `all` values are rejected

For any string value for the `all` query parameter other than `"true"` or `"false"`, `GET /api/skills` SHALL respond with status 400 and a message that identifies the `all` parameter.

**Validates: Requirements 3.6**

### Property 6: Listing children returns exactly the direct children

For any skill with an arbitrary set of direct children and grandchildren, `GET /api/skills/{id}/children` SHALL return exactly the direct children of that skill, excluding grandchildren and the skill itself.

**Validates: Requirements 4.1, 4.2**

### Property 7: Children of a non-existent skill yield 404

For any id that does not correspond to an existing skill (never created, or created then deleted), `GET /api/skills/{id}/children` SHALL respond with status 404.

**Validates: Requirements 4.3**

### Property 8: Update replaces both name and parent

For any existing skill and any valid Skill_Input, updating the skill and then getting it by id SHALL yield a Skill_Resource whose name and parent_id equal exactly the (trimmed) name and parent_id from the update input, regardless of the skill's previous name or parent.

**Validates: Requirements 5.1, 5.2**

### Property 9: Delete removes the skill

For any created skill with no children, deleting it SHALL respond with status 200 and `data: null`, and a subsequent get of the same id SHALL respond with status 404.

**Validates: Requirements 6.1, 6.2**

### Property 10: Invalid id path segments are rejected

For any string that is not a base-10 representation of an integer greater than or equal to 1 fitting in a signed 64-bit integer, using that string as the `{id}` path segment on any skills endpoint that takes an id SHALL respond with status 400.

**Validates: Requirements 7.1**

### Property 11: Malformed request bodies are rejected

For any byte sequence that is not a single valid JSON object (truncated JSON, a JSON array, a JSON scalar, or trailing data after a valid object), sending it as the body of a create or update request SHALL respond with status 400.

**Validates: Requirements 7.2**

### Property 12: Unknown fields are rejected

For any valid Skill_Input JSON object with an arbitrary extra field injected (arbitrary key not equal to `name` or `parent_id`, arbitrary JSON value), sending it as the body of a create or update request SHALL respond with status 400.

**Validates: Requirements 7.3**

### Property 13: Invalid names are rejected with 422

For any JSON object whose `name` field is absent, not a string, or a string that is empty or all-whitespace after trimming, or longer than 255 characters after trimming, sending it as the body of a create or update request SHALL respond with status 422 and a message identifying `name`.

**Validates: Requirements 7.4**

### Property 14: Invalid parent_id values are rejected with 422

For any JSON value for `parent_id` that is not null and not an integer greater than or equal to 1 (negative, zero, a float, a string, a boolean, or an array/object), sending it as the body of a create or update request SHALL respond with status 422 and a message identifying `parent_id`.

**Validates: Requirements 7.5**

### Property 15: Repository sentinel errors map to the correct status code

For any of the five repository sentinel errors (`ErrNotFound`, `ErrDuplicateName`, `ErrHasChildren`, `ErrParentNotFound`, `ErrInvalidHierarchy`) returned by a stubbed repository, the Skills_API SHALL respond with the corresponding status code (404, 409, 409, 422, 422 respectively) and `success: false`.

**Validates: Requirements 8.1, 8.2, 8.3, 8.4, 8.5**

### Property 16: Unmapped repository errors become a generic 500 without leaking details

For any error that is not one of the five sentinel errors (an arbitrary wrapped or plain error with arbitrary message text) returned by a stubbed repository, the Skills_API SHALL respond with status 500 and message "Internal server error", and the response body SHALL NOT contain the original error's message text.

**Validates: Requirements 8.6**

### Property 17: Mapped sentinel errors remain matchable with errors.Is

For any of the five repository sentinel errors, after the Skills_Service maps it to an error for the controller to write, `errors.Is` of that mapped error against the original sentinel SHALL be true.

**Validates: Requirements 8.7**

### Property 18: Unsupported methods yield a 405 envelope with the correct Allow header

For any of the three skills route patterns and any HTTP method not in that pattern's supported method set, sending a request with that method to that pattern SHALL respond with status 405, an `Allow` header listing exactly that pattern's supported methods, and `success: false`.

**Validates: Requirements 9.1**

### Property 19: Skill resources serialize with exactly the required fields

For any skill domain value (arbitrary id, name, nullable parent id, timestamps), serializing it to a Skill_Resource SHALL produce a JSON object with exactly the keys `id`, `name`, `parent_id`, `created_at`, `updated_at`, and `parent_id` SHALL be JSON null exactly when the domain value's parent is nil.

**Validates: Requirements 12.1, 12.2**

### Property 20: Timestamps serialize as UTC RFC 3339

For any `time.Time` value in an arbitrary time zone, serializing it as part of a Skill_Resource SHALL produce a string that parses as RFC 3339 and represents the same instant converted to UTC.

**Validates: Requirements 12.3**

### Property 21: Skill_Resource round-trips through JSON

For any Skill_Resource value, encoding it to JSON, decoding it back, and encoding again SHALL produce a byte-for-byte identical JSON document (and an equal Skill_Resource after the second decode).

**Validates: Requirements 12.5**

### Property 22: Skill_Input round-trips through JSON

For any valid Skill_Input value (valid name, nullable parent_id), parsing it from JSON and re-encoding the parsed value SHALL produce a JSON document that parses back to an equal Skill_Input.

**Validates: Requirements 12.6**

## Error Handling

All error handling flows through the existing `app/errors` and `shared/response` packages, unchanged:

- The controller never writes raw status codes for repository/service failures; it always calls `apperrors.WriteError(w, err)` with whatever the service returned, exactly as `StatusController.GetStatus` does.
- Validation failures detected in the controller (Requirement 7) are constructed as `apperrors.New(statusCode, message, nil)` and passed to `apperrors.WriteError`, so they get the same envelope shape as repository-driven failures, without a wrapped cause (nothing to hide, no sentinel to preserve).
- Service-level sentinel-to-status mapping (`mapRepoErr`) always passes the original error as the `AppError`'s cause, so `apperrors.WriteError`'s existing behavior (log the cause, respond with the AppError's status/message, never leak `Err` in the body) is reused unmodified — no changes are needed to `app/errors`.
- Method-not-allowed handling in `features/skills/routes` reuses `apperrors.New(http.StatusMethodNotAllowed, "Method not allowed", nil)` and sets the `Allow` header before calling `apperrors.WriteError`, exactly like `status/routes.go`.
- A panic anywhere in the skills handler chain is caught by the existing global `middleware.Recovery`, unchanged, since skills routes are registered on the same mux wrapped by the same `middleware.Chain(router, middleware.Recovery, middleware.Logging)`.

## Testing Strategy

**Property-based tests** (minimum 100 iterations each, using `pgregory.net/rapid` — already a dependency per `go.mod` and used throughout `shared/response` and `app/*` tests):

- Properties 1, 2, 3, 6, 8, 9 require a repository: use the existing `features/skills/internal/testdb` Postgres-backed fixture for true end-to-end property tests at the repository/service boundary (skipped when no test database is configured, consistent with `skills_repository_integration_test.go`), OR an in-memory fake `SkillsRepository` for the controller/HTTP-level property tests (faster, no DB dependency, used for properties that only need repository *behavior* such as sentinel-error mapping). Both styles already exist in the codebase (`testdb` for repository integration tests; none yet for an in-memory fake, which this feature introduces alongside the controller tests).
- Properties 4, 5, 7, 10–14, 18–22 do not require real persistence and are tested against the controller/router layer with an in-memory fake repository.
- Properties 15, 16, 17 are tested at the service layer with a fake repository that returns a scripted error, verifying the mapped `AppError`'s status, message, and `errors.Is` behavior directly (no HTTP needed for 17; HTTP status/body needed for 15/16).
- Each property test is tagged with a comment: `// Feature: skills-routes, Property N: <title>` followed by `// **Validates: Requirements X.Y**`, matching the convention in `shared/response/response_roundtrip_prop_test.go` and `features/status/routes/status_routes_method_prop_test.go`.

**Unit tests** (specific examples and edge cases, complementary to the properties above):

- `ListAll`/`ListRoots` on an empty table return an empty JSON array, not null (Requirements 3.2, 3.5).
- `GET /api/skills/{id}/children` on a skill with zero children returns an empty array (Requirement 4.2).
- Request body exactly at and one byte over the 1 MiB limit (Requirement 7.6, boundary case).
- The controller never calls the repository when validation fails, verified with a repository stub that fails the test (`t.Fatal`) if any method is invoked (Requirement 7.7).
- `RegisterRoutes` wiring: a repository + `RegisterRoutes` + a mux produces working handlers for all six documented method/path combinations (Requirements 9.2, 10.1).
- `buildHandler` registers both `status.RegisterRoutes` and `skills.RegisterRoutes(repo)`, and an unmatched path still returns the existing 404 envelope (Requirements 10.2, 10.4).
- `app.New`/`newTestApp`-style test: a skills request (e.g. `GET /api/skills`) succeeds through the full middleware chain without a database by using a fake repository, and a panic inside a skills handler is caught by `Recovery` and logged by `Logging` in the same order as the status route (Requirement 10.5).
- Passing a route-specific middleware to `skills/routes.Register` wraps the skills handler, mirroring the existing `status/routes.Register(mux, controller, mws...)` test pattern (Requirement 10.6).
- `Content-Type: application/json; charset=utf-8` on at least one skills response of each HTTP method (Requirement 9.3; broad coverage already exists in `shared/response` tests).
- Isolation test additions/changes themselves act as unit-style static checks: `TestSkillsFeatureIsIndependent` updated to allow `app/errors`/`app/middleware`, `TestAppDoesNotImportSkillsFeature` removed, and a new `TestSkillsRepositoriesAndDBDoNotImportApp` added (Requirements 11.1–11.6).
- `ListAll` repository integration test using `testdb`, inserting a mixed hierarchy and asserting sort order by name then id (Requirement 3.7).

**Integration tests**: the existing `features/skills/repositories/skills_repository_integration_test.go` style (Postgres via `testdb`) is extended with `ListAll` coverage; no new infrastructure is introduced.
