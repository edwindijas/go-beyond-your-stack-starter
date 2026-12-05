# Implementation Plan: Go Feature-Based Backend Init

## Overview

Implement the Go backend at `apps/server/` bottom-up: project scaffold, then shared and app infrastructure packages (response, errors, config, middleware, router, server), then the `status` feature layers (repository, service, controller, routes, feature root), and finally the `App` bootstrap, `main.go`, integration tests and README. Only the Go standard library is used in production code. `pgregory.net/rapid` is a test-only dependency. Each property test carries the comment `// Feature: go-feature-based-backend-init, Property N: <text>` and runs at least 100 iterations.

## Tasks

- [x] 1. Set up project scaffold
  - Create the directory layout under `apps/server/` as in the design
  - Create `go.mod` (module `github.com/edwindijas/go-beyond-your-stack/apps/server`, Go 1.22+) and add `pgregory.net/rapid` so `go.sum` exists
  - Create `.gitignore` excluding `.env` files other than `.env.example`, compiled binaries and `bin/`
  - Create `.env.example` listing `PORT=8080`
  - Create `Makefile` with `run`, `build` (output to `bin/`), `test` (`go test ./...`) and `lint` (fails if `gofmt -l .` lists files, plus `go vet ./...`)
  - _Requirements: 1.1, 1.2, 1.4, 5.6, 5.7, 10.1, 10.2, 10.3, 10.4_

- [x] 2. Implement shared response helper
  - [x] 2.1 Implement `shared/response/response.go`
    - Define `Envelope` and `Write(w, statusCode, success, message, data)`
    - Set `Content-Type: application/json; charset=utf-8` before `WriteHeader`; nil data encodes as `null`; log encoding failures
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5_

  - [x] 2.2 Write property test for status code fidelity
    - **Property 4: Response_Helper writes the exact status code it is given**
    - **Validates: Requirements 4.3**

  - [x] 2.3 Write property test for envelope round trip
    - **Property 5: Envelope encode/decode round-trip**
    - **Validates: Requirements 4.1, 4.6**

  - [x] 2.4 Write unit tests for response helper
    - Header is set before the status code (call-order recording writer)
    - `nil` data yields JSON `null`; non-serialisable data logs a failure
    - _Requirements: 4.2, 4.4, 4.5_

- [x] 3. Implement application errors
  - [x] 3.1 Implement `app/errors/errors.go` (package `apperrors`)
    - Define `AppError` with `Error`, `Unwrap`, and `New`
    - Implement `WriteError`: `*AppError` (via `errors.As`) writes its status and message; any other error is logged and writes 500 `Internal server error`
    - _Requirements: 7.6, 7.7, 7.8_

  - [x] 3.2 Write property test for error mapping
    - **Property 11: WriteError maps errors by type**
    - **Validates: Requirements 7.6, 7.7, 7.8, 3.6**

- [x] 4. Implement configuration
  - [x] 4.1 Implement `app/config/config.go`
    - `Config{Port string}` and `New()` reading `PORT`, default `8080`, validating integer in 1..65535, error naming `PORT`
    - No package-level state
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5_

  - [x] 4.2 Write property test for PORT classification
    - **Property 6: Config classifies `PORT` by validity**
    - **Validates: Requirements 5.3, 5.4**

  - [x] 4.3 Write unit tests for config
    - Default port, one valid port, one invalid port (use `t.Setenv`)
    - _Requirements: 9.6, 5.2, 5.3, 5.4_

- [x] 5. Implement middleware
  - [x] 5.1 Implement `app/middleware/middleware.go`
    - `Middleware` type, `Logging` (status-capturing writer; logs method, path, status, duration), `Recovery` (logs panic, writes 500 envelope), `Chain` (first argument outermost)
    - _Requirements: 7.1, 7.2, 7.3, 7.4_

  - [x] 5.2 Write property test for logging middleware
    - **Property 8: Logging middleware records method, path and resulting status**
    - **Validates: Requirements 7.1**

  - [x] 5.3 Write property test for recovery middleware
    - **Property 9: Recovery middleware converts any panic into a 500 envelope**
    - **Validates: Requirements 7.3**

  - [x] 5.4 Write property test for chain ordering
    - **Property 10: Chain invokes middleware in the supplied order**
    - **Validates: Requirements 7.4**

  - [x] 5.5 Write unit test for recovery middleware
    - A panicking handler yields the 500 envelope with `success` false
    - _Requirements: 9.7, 7.3_

- [x] 6. Implement the status feature
  - [x] 6.1 Implement `features/status/repositories/status_repository.go`
    - `StatusRepository` interface and `InMemoryStatusRepository` returning `"ok"`; no database imports
    - _Requirements: 2.6, 2.7, 11.1_

  - [x] 6.2 Implement `features/status/services/status_service.go`
    - `StatusService` with constructor-injected repository; no `net/http` import
    - _Requirements: 2.4, 2.5, 2.9, 3.5_

  - [x] 6.3 Write property and unit tests for the service
    - **Property 2: Service returns the repository's value unchanged**
    - Unit test with a stub repository, including the error path
    - **Validates: Requirements 3.5, 9.5**

  - [x] 6.4 Implement `features/status/controllers/status_controller.go`
    - `GetStatus` passes `r.Context()` to the service, writes the 200 envelope `{"status":"ok"}` with message `Server is up and running`, and delegates errors to `apperrors.WriteError`
    - _Requirements: 2.2, 2.3, 2.8, 3.1, 3.2, 3.3, 3.4, 3.6_

  - [x] 6.5 Write property test for context forwarding
    - **Property 1: Controller forwards the request's context to the service**
    - **Validates: Requirements 3.4**

  - [x] 6.6 Implement `features/status/routes/status_routes.go`
    - `Register(mux, controller, mws...)` maps `GET /api/status` to the controller and answers any other method on `/api/status` with a 405 `AppError` envelope; applies route-specific middleware
    - _Requirements: 2.1, 3.7, 11.3_

  - [x] 6.7 Write property test for non-GET methods
    - **Property 3: Non-`GET` requests to the status path always yield a 405 envelope**
    - **Validates: Requirements 3.7**

  - [x] 6.8 Write property test for route-scoped middleware
    - **Property 12: Route-specific middleware applies only to its own route group**
    - **Validates: Requirements 11.3**

  - [x] 6.9 Implement `features/status/status.go`
    - `RegisterRoutes(mux)` builds repository, service and controller, then calls `routes.Register`
    - _Requirements: 6.5, 11.2_

- [x] 7. Implement the router
  - [x] 7.1 Implement `app/routes/routes.go`
    - `RouteRegistrar` type and `NewRouter(registrars...)` using `http.ServeMux`, with a `/` fallback returning the 404 envelope `Route not found`
    - _Requirements: 6.2, 6.3, 6.6, 6.7_

  - [x] 7.2 Write property and unit tests for the router
    - **Property 7: Unregistered paths always yield a 404 envelope**
    - Unit test for the unknown-route 404 envelope
    - **Validates: Requirements 6.7, 9.3**

- [x] 8. Implement the HTTP server
  - [x] 8.1 Implement `app/server.go`
    - `NewServer(addr, handler)` with timeouts 5s/10s/10s/60s; `Run(ctx)` logs the listen address, shuts down gracefully with a 10s timeout, returns nil on clean shutdown, a timeout error after closing connections, or the bind error
    - _Requirements: 8.1, 8.2, 8.4, 8.5, 8.6, 8.7, 8.8_

  - [x] 8.2 Write unit tests for the server
    - Timeout values; graceful shutdown with an in-flight request returns nil; shutdown exceeding the limit returns an error; bind failure returns an error
    - _Requirements: 8.2, 8.4, 8.5, 8.6, 8.7_

- [x] 9. Checkpoint - Ensure all tests pass
  - Ensure all tests pass, ask the user if questions arise.

- [x] 10. Wire the application and entry point
  - [x] 10.1 Implement `app/app.go`
    - `New()` loads config, builds the router with `status.RegisterRoutes`, wraps it with `middleware.Chain(mux, Recovery, Logging)`; `Run(ctx)` starts the server on the configured port
    - _Requirements: 6.1, 6.3, 6.4, 7.5, 11.2_

  - [x] 10.2 Implement `cmd/server/main.go`
    - Create a context with `signal.NotifyContext` for `SIGINT`/`SIGTERM`, call `app.New()` and `Run`, and exit 0 on nil error or non-zero on error
    - _Requirements: 1.3, 8.3, 8.6, 8.7_

- [x] 11. Integration tests
  - [x] 11.1 Write status endpoint integration tests in `app/app_test.go`
    - Use `httptest` with the full handler: `GET /api/status` asserts 200, `Content-Type`, and `success`, `message`, `data.status`; non-GET gives 405 envelope; unknown route gives 404 envelope; a panicking route gives the 500 envelope
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.7, 3.1, 3.2, 3.3_

- [x] 12. Documentation
  - [x] 12.1 Write `apps/server/README.md`
    - Cover prerequisites, `.env.example` setup, `make` targets, a `curl` example for `GET /api/status`, the directory layout and the steps to add a new feature
    - _Requirements: 10.6_

- [x] 13. Final checkpoint - Ensure all tests pass
  - Ensure all tests pass, and that `go build ./...`, `go vet ./...` and `make lint` succeed. Ask the user if questions arise.
  - _Requirements: 9.8, 10.3, 10.5_

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster MVP
- Each task references specific requirements for traceability
- Checkpoints ensure incremental validation
- Property tests validate universal correctness properties
- Unit tests validate specific examples and edge cases

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1"] },
    { "id": 1, "tasks": ["2.1", "4.1", "6.1", "8.1"] },
    { "id": 2, "tasks": ["2.2", "2.3", "2.4", "3.1", "4.2", "4.3", "5.1", "6.2", "7.1", "8.2"] },
    { "id": 3, "tasks": ["3.2", "5.2", "5.3", "5.4", "5.5", "6.3", "6.4", "7.2"] },
    { "id": 4, "tasks": ["6.5", "6.6"] },
    { "id": 5, "tasks": ["6.7", "6.8", "6.9"] },
    { "id": 6, "tasks": ["9"] },
    { "id": 7, "tasks": ["10.1"] },
    { "id": 8, "tasks": ["10.2"] },
    { "id": 9, "tasks": ["11.1", "12.1"] },
    { "id": 10, "tasks": ["13"] }
  ]
}
```
