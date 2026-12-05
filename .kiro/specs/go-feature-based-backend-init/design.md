# Design Document

## Overview

This design describes a minimal, idiomatic Go backend at `apps/server/` that separates application infrastructure (`app/`) from independent business features (`features/`) and shared cross-cutting helpers (`shared/`). The only business feature is `status`, exposed as `GET /api/status`. The design uses only the Go standard library (`net/http` with the Go 1.22+ `ServeMux` method/pattern routing), so no third-party router or framework dependency is introduced.

The architecture follows a layered structure inside each feature (routes → controller → service → repository), mirroring a common MVC-ish backend convention so that a database or auth layer can be added later without restructuring:

- `app/` owns process bootstrap: configuration, middleware composition, error mapping, route aggregation and HTTP server lifecycle.
- `features/<name>/` owns one business capability end to end, isolated from other features.
- `shared/` owns code every feature may depend on (currently just the response envelope), but never vice versa.

Design goals, derived directly from the requirements:
- Minimal footprint: only the standard library, no external modules (Requirement 1.4, 11.5).
- Clear one-way dependency flow: `shared` ← `features/*/*` ← `app` ← `cmd`, with no feature importing another feature (Requirement 1.5, 1.6).
- Each layer has exactly one responsibility and depends on the layer below only through an interface or constructor injection (Requirement 2).
- Consistent JSON response shape across all endpoints (Requirement 4).
- Config, routing and middleware are pure, constructible objects with no package-level mutable state, so they are testable without a running server (Requirement 5.5, 6.1, 6.6).
- Graceful shutdown and sane HTTP timeouts (Requirement 8).

## Architecture

### Directory layout

```
apps/server/
├── cmd/
│   └── server/
│       └── main.go                 # entry point: builds App, runs it, maps exit code
├── app/
│   ├── app.go                      # App struct: wires Config, Router, Server
│   ├── server.go                   # Server struct: net/http.Server + graceful shutdown
│   ├── config/
│   │   └── config.go               # Config: reads env vars, validates PORT
│   ├── middleware/
│   │   └── middleware.go           # Logging middleware, Recovery middleware, Chain()
│   ├── errors/
│   │   └── errors.go               # AppError type, WriteError()
│   └── routes/
│       └── routes.go               # Router: aggregates feature route registrations
├── features/
│   └── status/
│       ├── status.go               # Feature package root: NewStatusFeature(), RegisterRoutes()
│       ├── routes/
│       │   └── status_routes.go    # maps GET /status -> controller method
│       ├── controllers/
│       │   └── status_controller.go
│       ├── services/
│       │   └── status_service.go
│       └── repositories/
│           └── status_repository.go
├── shared/
│   └── response/
│       └── response.go             # Envelope type + Write()/WriteJSON() helpers
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── README.md
└── Makefile
```

### Dependency flow

```mermaid
graph TD
    cmd["cmd/server (main)"] --> app["app (App)"]
    app --> config["app/config"]
    app --> routesPkg["app/routes (Router)"]
    app --> mw["app/middleware"]
    app --> appErrors["app/errors"]
    app --> server["app/server (Server)"]
    routesPkg --> statusFeature["features/status (Feature package)"]
    statusFeature --> statusRoutes["features/status/routes"]
    statusRoutes --> statusController["features/status/controllers"]
    statusController --> statusService["features/status/services"]
    statusController --> response["shared/response"]
    statusController --> appErrors
    statusService --> statusRepository["features/status/repositories"]
    mw --> response
```

No arrow points from `shared` or `features/status/*` back toward `app`, and no feature package is imported by another feature package, satisfying Requirement 1.5 and 1.6. `app/routes` depends on the feature's exported registration function only (`status.RegisterRoutes`), so adding a feature means writing a new `features/<name>` package and adding one call in `app/app.go` (Requirement 6.3, 11.2).

### Request lifecycle for `GET /api/status`

```mermaid
sequenceDiagram
    participant Client
    participant ServeMux as http.ServeMux
    participant Recovery as Recovery mw
    participant Logging as Logging mw
    participant Controller as StatusController
    participant Service as StatusService
    participant Repo as StatusRepository
    participant Resp as shared/response

    Client->>ServeMux: GET /api/status
    ServeMux->>Recovery: handle
    Recovery->>Logging: handle (deferred recover wraps this)
    Logging->>Controller: handle (deferred log wraps this)
    Controller->>Service: GetStatus(ctx)
    Service->>Repo: GetStatus(ctx)
    Repo-->>Service: "ok", nil
    Service-->>Controller: "ok", nil
    Controller->>Resp: Write(w, 200, envelope)
    Resp-->>Client: 200 application/json Envelope
```

Middleware order: `Recovery(Logging(mux))`. Recovery is the outermost call so that a panic anywhere inside, including inside the logging middleware's post-processing, is still caught; Logging runs just inside Recovery so that every request — including one that panics — gets a status code attached to its log line (Requirement 7.5).

## Components and Interfaces

### `app/config`

```go
package config

type Config struct {
    Port string // normalized numeric string, e.g. "8080"
}

// New reads PORT from the environment (via os.Getenv), defaults to "8080"
// when unset or empty, validates it is an integer in [1, 65535], and
// returns an error naming "PORT" otherwise. No package-level state is kept;
// each call re-reads the environment.
func New() (Config, error)
```

`New` is a plain constructor function, not a singleton, so tests can set environment variables and call it repeatedly without shared state (Requirement 5.5, 5.1–5.4).

### `shared/response`

```go
package response

type Envelope struct {
    Success bool   `json:"success"`
    Message string `json:"message"`
    Data    any    `json:"data"`
}

// Write sets Content-Type, writes statusCode, then encodes the Envelope.
// If data is nil, Data marshals to JSON null.
// If encoding fails, Write logs the failure (headers/status are already sent).
func Write(w http.ResponseWriter, statusCode int, success bool, message string, data any)
```

Only one exported function is needed; controllers and middleware call `response.Write` directly. This satisfies Requirement 4.1–4.5 in one place so every endpoint, current and future, shares identical serialization behavior.

### `app/errors`

```go
package apperrors

type AppError struct {
    StatusCode int
    Message    string // client-safe
    Err        error  // wrapped internal cause, not exposed to the client
}

func (e *AppError) Error() string
func (e *AppError) Unwrap() error

func New(statusCode int, message string, cause error) *AppError

// WriteError inspects err: if it is (or wraps) an *AppError, it writes that
// error's StatusCode/Message via response.Write. Otherwise it logs err and
// writes HTTP 500 with the generic message "Internal server error".
func WriteError(w http.ResponseWriter, err error)
```

This isolates the mapping from "any Go error" to "HTTP response" in one function, used by every controller (Requirement 7.6–7.8, 3.6).

### `app/middleware`

```go
package middleware

type Middleware func(http.Handler) http.Handler

// Logging logs method, path, status code and duration for each request.
// It wraps the ResponseWriter to capture the status code written downstream.
func Logging(next http.Handler) http.Handler

// Recovery recovers a panic in next, logs the panic value, and writes a 500
// Envelope with success=false if no response has been written yet.
func Recovery(next http.Handler) http.Handler

// Chain applies middlewares to h in the given order, so that
// Chain(h, A, B) behaves as A(B(h)) - the first argument is outermost.
func Chain(h http.Handler, mws ...Middleware) http.Handler
```

`app/app.go` builds its handler as `middleware.Chain(mux, middleware.Recovery, middleware.Logging)`, making Recovery outermost (Requirement 7.4, 7.5).

### `app/routes`

```go
package routes

// RouteRegistrar is implemented by a Feature package: it registers all of
// that feature's endpoints on mux, optionally wrapping them with
// route-specific middleware before attaching to mux.
type RouteRegistrar func(mux *http.ServeMux)

// NewRouter builds the top-level http.Handler. It registers a NotFound
// fallback (404 Envelope) and then invokes each registrar in order, so
// features are composed purely through function calls with no global
// registry.
func NewRouter(registrars ...RouteRegistrar) http.Handler
```

`NewRouter` has no dependency on `net`/listeners, so it is constructible and callable in tests via `httptest.NewRequest` + `ServeHTTP` (Requirement 6.6). The 404 fallback is implemented with `mux.Handle("/", notFoundHandler)` registered before feature routes, since a more specific registered pattern (e.g. `GET /api/status`) takes precedence over `/` in Go 1.22's `ServeMux` matching.

Go's `ServeMux` returns a plain `405 Method Not Allowed` with an empty body when a path matches a pattern but not its method only when patterns are registered per-method for the *same* path without a catch-all; to guarantee the Response_Envelope on 405 (Requirement 3.7), the status route registers an explicit handler for the bare path `/api/status` that checks `r.Method` and calls `apperrors.WriteError` with a 405 `AppError` for any verb other than `GET`, instead of relying on the mux's default 405 behavior.

### `features/status` (Feature package root)

```go
package status

// RegisterRoutes constructs the feature's repository, service and
// controller, then registers its routes on mux. This is the single
// function app/app.go calls to mount the feature (Requirement 6.5, 11.2).
func RegisterRoutes(mux *http.ServeMux)
```

### `features/status/repositories`

```go
package repositories

// StatusRepository is the data-access boundary for the status feature.
// A future database-backed implementation can satisfy this interface
// without changing StatusService (Requirement 11.1).
type StatusRepository interface {
    GetStatus(ctx context.Context) (string, error)
}

// InMemoryStatusRepository is the only implementation needed today: it
// always returns "ok" and imports no database driver (Requirement 2.7).
type InMemoryStatusRepository struct{}

func NewInMemoryStatusRepository() *InMemoryStatusRepository
func (r *InMemoryStatusRepository) GetStatus(ctx context.Context) (string, error)
```

### `features/status/services`

```go
package services

type StatusService struct {
    repo repositories.StatusRepository
}

// NewStatusService receives the repository through its constructor
// (Requirement 2.9) and depends on no net/http type (Requirement 2.4).
func NewStatusService(repo repositories.StatusRepository) *StatusService

func (s *StatusService) GetStatus(ctx context.Context) (string, error)
```

### `features/status/controllers`

```go
package controllers

type StatusController struct {
    service *services.StatusService
}

// NewStatusController receives the service through its constructor
// (Requirement 2.8).
func NewStatusController(service *services.StatusService) *StatusController

// GetStatus handles GET /api/status: calls the service with r.Context(),
// and on success writes {"success":true,"message":"Server is up and
// running","data":{"status": <value>}}. On error it delegates to
// apperrors.WriteError (Requirement 3.6).
func (c *StatusController) GetStatus(w http.ResponseWriter, r *http.Request)
```

### `features/status/routes`

```go
package routes

// Register maps GET /api/status to controller.GetStatus and a non-GET
// request on the same path to a 405 Envelope, then attaches both to mux
// with any supplied route-specific middleware applied first
// (Requirement 2.1, 11.3).
func Register(mux *http.ServeMux, controller *controllers.StatusController, mws ...middleware.Middleware)
```

### `app/app.go` and `app/server.go`

```go
package app

type App struct {
    cfg     config.Config
    handler http.Handler
}

// New reads Config, builds the Router from all feature registrars
// (currently only status.RegisterRoutes), wraps it with middleware.Chain,
// and returns an App. No package-level mutable state is used
// (Requirement 6.1).
func New() (*App, error)

// Run starts the Server and blocks until ctx is cancelled or the server
// fails, returning the resulting error.
func (a *App) Run(ctx context.Context) error
```

```go
package app

type Server struct {
    httpServer *http.Server
}

// NewServer builds an *http.Server with ReadHeaderTimeout=5s,
// ReadTimeout=10s, WriteTimeout=10s, IdleTimeout=60s (Requirement 8.2).
func NewServer(addr string, handler http.Handler) *Server

// Run starts listening (logging the listen address, Requirement 8.8), and
// blocks. When ctx is cancelled it calls httpServer.Shutdown with a 10s
// timeout (Requirement 8.4); if shutdown does not complete in time it
// closes remaining connections and returns a timeout error (Requirement
// 8.5); on clean shutdown it returns nil (Requirement 8.6); if ListenAndServe
// fails to bind, it returns that error (Requirement 8.7).
func (s *Server) Run(ctx context.Context) error
```

`cmd/server/main.go` builds a root context cancelled on `SIGINT`/`SIGTERM` via `signal.NotifyContext`, calls `app.New()` then `a.Run(ctx)`, and maps a nil error to exit code 0 and a non-nil error to a non-zero exit code (Requirement 8.3, 8.6, 8.7).

## Data Models

### Response_Envelope

| Field     | Type   | JSON tag  | Notes                                   |
|-----------|--------|-----------|------------------------------------------|
| Success   | bool   | `success` | required                                 |
| Message   | string | `message` | required, human-readable                 |
| Data      | any    | `data`    | `null` when the caller passes no data    |

### AppError

| Field      | Type  | Notes                                          |
|------------|-------|-------------------------------------------------|
| StatusCode | int   | HTTP status to write                           |
| Message    | string| Client-safe text, placed in `Envelope.Message` |
| Err        | error | Internal cause, logged only, never serialized  |

### Config

| Field | Type   | Source             | Validation                              |
|-------|--------|--------------------|-------------------------------------------|
| Port  | string | `PORT` env var     | integer in `[1, 65535]`, default `"8080"` |

### Status data

The status value itself is a plain `string` (`"ok"`) flowing from `StatusRepository.GetStatus` → `StatusService.GetStatus` → controller, with no dedicated struct, since Requirement 3.2 fixes the response shape to `{"status": "ok"}` and no further status fields are in scope (Requirement 11.4).

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system—essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Controller forwards the request's context to the service

For any incoming HTTP request carrying an arbitrary `context.Context` (including contexts with attached values or deadlines), when `StatusController.GetStatus` handles the request, the context received by the stub `StatusService` SHALL be the same context as `r.Context()`.

**Validates: Requirements 3.4**

### Property 2: Service returns the repository's value unchanged

For any string value returned by a stub `StatusRepository.GetStatus` (including the empty string and non-ASCII strings), when the repository reports no error, `StatusService.GetStatus` SHALL return that exact string and a nil error.

**Validates: Requirements 3.5**

### Property 3: Non-`GET` requests to the status path always yield a 405 envelope

For any HTTP method other than `GET` (including arbitrary non-empty method tokens), a request to `/api/status` using that method SHALL receive HTTP status 405 and a Response_Envelope whose `success` field is `false`.

**Validates: Requirements 3.7**

### Property 4: Response_Helper writes the exact status code it is given

For any valid HTTP status code integer in `[100, 599]`, calling `response.Write` with that code SHALL result in the `http.ResponseWriter` recording that same status code, regardless of the `success`, `message` and `data` values passed alongside it.

**Validates: Requirements 4.3**

### Property 5: Envelope encode/decode round-trip

For all values of `success` (bool), `message` (string) and `data` (any JSON-serialisable value) used to build a Response_Envelope, encoding the envelope to JSON and then decoding that JSON SHALL produce an envelope with fields equal to the original `success`, `message` and `data`.

**Validates: Requirements 4.1, 4.6**

### Property 6: Config classifies `PORT` by validity

For any string value assigned to the `PORT` environment variable: if the string represents an integer in `[1, 65535]`, `config.New` SHALL succeed and return a `Config` whose `Port` equals that value; otherwise `config.New` SHALL return an error whose message names `PORT`.

**Validates: Requirements 5.3, 5.4**

### Property 7: Unregistered paths always yield a 404 envelope

For any request path that does not match a route registered on the Router (excluding `/api/status` and any other explicitly registered path), a request to that path SHALL receive HTTP status 404 and a Response_Envelope with `success` equal to `false` and `message` equal to `Route not found`.

**Validates: Requirements 6.7**

### Property 8: Logging middleware records method, path and resulting status

For any HTTP method, any request path, and any status code written by an inner handler, after the request passes through the `Logging` middleware, the captured log output SHALL contain that method, that path and that status code.

**Validates: Requirements 7.1**

### Property 9: Recovery middleware converts any panic into a 500 envelope

For any panic value raised by an inner handler (string, error, or arbitrary value), the `Recovery` middleware SHALL log the panic value and cause the response to be HTTP status 500 with a Response_Envelope whose `success` field is `false`.

**Validates: Requirements 7.3**

### Property 10: Chain invokes middleware in the supplied order

For any sequence of marker middlewares, each of which appends its own identifier to a shared trace when invoked, `middleware.Chain(handler, m1, m2, ..., mn)` serving one request SHALL produce a trace whose identifiers appear in exactly the order `m1, m2, ..., mn`.

**Validates: Requirements 7.4**

### Property 11: WriteError maps errors by type

For any `*AppError` constructed with an arbitrary status code and client-safe message, `apperrors.WriteError` SHALL write a response with that exact status code and an Envelope whose `message` equals that client-safe message and whose `success` is `false`. For any error that is not an `*AppError` (arbitrary message, arbitrary wrapped type), `apperrors.WriteError` SHALL log the error and write HTTP status 500 with an Envelope whose `message` equals `Internal server error` and whose `success` is `false`.

**Validates: Requirements 7.6, 7.7, 7.8, 3.6**

### Property 12: Route-specific middleware applies only to its own route group

For any marker middleware attached to one route group and any second, distinct route group with no middleware attached, a request to the first route group SHALL observe the marker's effect, and a request to the second route group SHALL NOT observe that effect.

**Validates: Requirements 11.3**


## Error Handling

| Source                                   | Handling                                                                                                           |
|-------------------------------------------|----------------------------------------------------------------------------------------------------------------------|
| `config.New` invalid `PORT`              | Returns `error` naming `PORT`; `app.New` propagates it; `main` logs it and exits non-zero (Requirement 5.4, 8.7).   |
| Service/repository error                  | Controller passes the error to `apperrors.WriteError`, which writes an `AppError`'s status/message, or 500 + `Internal server error` for any other error (Requirement 3.6, 7.6–7.8). |
| Panic inside any handler                  | `middleware.Recovery` recovers, logs the panic value, and (if no response was written yet) writes a 500 Envelope (Requirement 7.2, 7.3). |
| `response.Write` encoding failure         | Logged by `response.Write`; since headers and status are already sent, no further response write is attempted (Requirement 4.5). |
| Listener bind failure                     | `Server.Run` returns the `ListenAndServe` error; `main` exits non-zero (Requirement 8.7).                            |
| Shutdown timeout                          | `Server.Run` closes remaining connections and returns a timeout error after waiting 10s (Requirement 8.5).          |
| Unmatched route / wrong method            | Handled as normal control flow (404 / 405 Envelope), not as a Go `error` value — see Router and status routes above (Requirement 6.7, 3.7). |

All internal error causes (`AppError.Err`, panic values, encoding failures) are logged server-side via the standard `log` package and never serialized into the client-facing Envelope, keeping client responses free of internal detail.

## Testing Strategy

**Unit tests** (concrete examples, edge cases, wiring):
- Status endpoint: `GET /api/status` returns 200, the exact JSON body, and the `Content-Type` header (Requirement 9.1, 9.2, 3.1–3.3).
- Router: unknown path returns the 404 Envelope with message `Route not found`; `/api/status` is reachable only under the `/api` prefix (Requirement 6.4, 6.7, 9.3).
- Status routes: non-`GET` method on `/api/status` returns the 405 Envelope (Requirement 9.4, 3.7).
- `StatusService` with a stub `StatusRepository` (Requirement 9.5).
- `config.New`: default port, one valid port, one invalid port as concrete examples, in addition to the property test (Requirement 9.6).
- `middleware.Recovery`: a handler that panics results in the 500 Envelope (Requirement 9.7, 7.5 wiring check that Recovery is outermost).
- `response.Write`: header set before status code is written (recorded via a fake `http.ResponseWriter` that logs call order); writing with `data == nil` yields JSON `null`; a non-serialisable `data` value triggers a logged failure (Requirement 4.2, 4.4, 4.5).
- `app/server.go`: fixed timeout values are set on the constructed `http.Server`; shutdown on context cancellation waits for one slow in-flight request and returns nil; shutdown that exceeds 10s returns a timeout error and closes connections; a bind failure on an already-used port returns an error; the listen address is logged (Requirement 8.2, 8.4–8.8).
- All test and lint commands run through `make test` / `make lint` / `go build ./...` / `go vet ./...` at the project root, confirming exit code 0 (Requirement 9.8, 10.3, 10.5).

**Property tests** (universal properties, 12 properties defined above):
- Language/library: Go with [`pgregory.net/rapid`](https://pkg.go.dev/pgregory.net/rapid), a property-based testing library for Go. `rapid` is a test-only dependency (used only in `_test.go` files via `go.mod`'s separate `require` with no effect on the production binary), satisfying Requirement 1.4's "no third-party dependency unless a requirement needs it" because Requirement 9 needs a property-testing mechanism and the design explicitly commits to PBT for this feature; it is not imported by any non-test file.
- Each property test runs a minimum of 100 iterations (`rapid`'s default check count is configurable per call; tests explicitly request at least 100).
- Each test is tagged with a comment referencing its design property, using the format:
  `// Feature: go-feature-based-backend-init, Property N: <property text>`
- Each of the 12 properties above is implemented as exactly one `rapid`-based test function, generating the relevant inputs (contexts, strings, HTTP methods, status codes, JSON-serialisable values, `PORT` strings, paths, panic values, middleware orderings, error values) with `rapid` generators (`rapid.String()`, `rapid.IntRange()`, `rapid.SliceOf()`, custom generators composed via `rapid.Custom()` for structured values like `AppError`).
- Properties that exercise HTTP handlers use `net/http/httptest.NewRecorder()` and `httptest.NewRequest()` so no real network listener is started, keeping iterations fast and side-effect-free.

Together, unit tests pin down the concrete, literal behaviors the requirements specify (exact status codes, exact JSON bodies, exact header values, exact timeout durations), while property tests confirm the 12 universal behaviors hold across the full input space each depends on.
