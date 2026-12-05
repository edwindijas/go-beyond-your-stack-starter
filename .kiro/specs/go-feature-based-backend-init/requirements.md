# Requirements Document

## Introduction

This feature initialises a Go backend with a feature-based architecture. The backend separates application infrastructure (`app/`) from independent business features (`features/`) and shared helpers (`shared/`). The only business feature delivered is `status`, which exposes `GET /api/status`. The goal is a minimal, idiomatic foundation that later accepts a database, authentication and further features without restructuring.

**Assumptions**

- The Go project root is `apps/server/` in the repository at `/Users/edwin/go-beyond-your-stack-starter`. The folder structure in this document is relative to that root. The root `README.md` and `STACK_TIERS.md` define no backend layout, and `apps/server/` is empty, so this location was chosen.
- The Go module path is `github.com/edwindijas/go-beyond-your-stack/apps/server`. It is a placeholder that the user can change in `go.mod`.
- Go 1.22 or later is used, so the standard `net/http` ServeMux supports method and path patterns such as `GET /api/status`. No third-party router is needed.
- The repository's rule "never keep a secret" applies. `.env.example` holds only non-secret placeholder values, and `.env` is git-ignored.
- The status feature's repository is an interface plus a minimal in-memory implementation with no external dependencies. This is the smallest implementation that keeps the repository layer present, as the request asks.

## Glossary

- **Server_Project**: The Go backend project rooted at `apps/server/`.
- **App**: The application-level code in `app/` that loads configuration, builds the handler and manages the HTTP server lifecycle.
- **Config**: The `app/config` package that reads settings from environment variables.
- **Middleware**: The `app/middleware` package that holds global HTTP middleware.
- **App_Errors**: The `app/errors` package that defines application error types and maps them to HTTP responses.
- **Router**: The `app/routes` package that composes feature routes into one `http.Handler`.
- **Server**: The component in `app/server.go` that runs the `net/http` `http.Server` and its graceful shutdown.
- **Feature**: A self-contained business module under `features/<name>/`.
- **Feature_Package**: The root file of a Feature (for example `features/status/status.go`) that constructs the Feature's dependencies and exposes its route registration.
- **Status_Feature**: The Feature at `features/status/`.
- **Status_Routes**: The `features/status/routes` package that defines the status endpoint.
- **Status_Controller**: The `features/status/controllers` package that handles HTTP for the status endpoint.
- **Status_Service**: The `features/status/services` package that holds the status business logic.
- **Status_Repository**: The `features/status/repositories` package that provides data access for the Status_Feature.
- **Response_Envelope**: The JSON structure `{"success": bool, "message": string, "data": any}` defined in `shared/response`.
- **Response_Helper**: The `shared/response` package that writes a Response_Envelope to an `http.ResponseWriter`.
- **Makefile**: The build automation file at the Server_Project root.
- **Status_Endpoint**: The HTTP endpoint `GET /api/status`.

## Requirements

### Requirement 1: Project layout and module

**User Story:** As a developer, I want a defined directory layout separating app infrastructure from business features, so that the codebase stays organised as it grows.

#### Acceptance Criteria

1. THE Server_Project SHALL contain the directories and files `app/config/config.go`, `app/middleware/middleware.go`, `app/errors/errors.go`, `app/routes/routes.go`, `app/app.go`, `app/server.go`, `features/status/controllers/status_controller.go`, `features/status/services/status_service.go`, `features/status/repositories/status_repository.go`, `features/status/routes/status_routes.go`, `features/status/status.go`, `shared/response/response.go`, `.env.example`, `.gitignore`, `go.mod`, `go.sum`, `README.md` and `Makefile`.
2. THE Server_Project SHALL declare a Go module in `go.mod` that specifies Go 1.22 or later.
3. THE Server_Project SHALL provide an executable entry point under `cmd/server/main.go` that constructs and runs the App.
4. THE Server_Project SHALL declare no third-party module dependency in `go.mod` unless a requirement in this document needs the dependency.
5. THE Server_Project SHALL contain no import cycle among its packages.
6. THE Server_Project SHALL contain no package under `features/` that imports a package from another Feature.

### Requirement 2: Layer responsibilities

**User Story:** As a developer, I want each layer to have one responsibility, so that I can change one layer without touching the others.

#### Acceptance Criteria

1. THE Status_Routes SHALL define HTTP endpoints, map each endpoint to a Status_Controller method and accept route-specific middleware.
2. THE Status_Controller SHALL extract request data, call the Status_Service and write the HTTP response through the Response_Helper.
3. THE Status_Controller SHALL contain no business logic.
4. THE Status_Service SHALL contain the business logic of the Status_Feature and SHALL depend on no type from `net/http`.
5. THE Status_Service SHALL obtain data only through the Status_Repository.
6. THE Status_Repository SHALL isolate data-access details from the Status_Service.
7. THE Status_Repository SHALL import no database driver and no database package.
8. THE Status_Controller SHALL receive the Status_Service through its constructor.
9. THE Status_Service SHALL receive the Status_Repository through its constructor.

### Requirement 3: Status endpoint

**User Story:** As an operator, I want a status endpoint, so that I can confirm the server is running.

#### Acceptance Criteria

1. WHEN a client sends `GET /api/status`, THE Server SHALL respond with HTTP status 200.
2. WHEN a client sends `GET /api/status`, THE Server SHALL respond with the JSON body `{"success": true, "message": "Server is up and running", "data": {"status": "ok"}}`.
3. WHEN a client sends `GET /api/status`, THE Server SHALL set the response header `Content-Type` to `application/json; charset=utf-8`.
4. WHEN the Status_Controller handles a request, THE Status_Controller SHALL call the Status_Service with the request's `context.Context`.
5. WHEN the Status_Service is called, THE Status_Service SHALL return the status value `ok` obtained from the Status_Repository.
6. IF the Status_Service returns an error, THEN THE Status_Controller SHALL respond through the App_Errors mapping with a Response_Envelope whose `success` is false.
7. WHEN a client sends a request to `/api/status` with a method other than `GET`, THE Server SHALL respond with HTTP status 405 and a Response_Envelope whose `success` is false.

### Requirement 4: Shared response envelope

**User Story:** As a developer, I want one JSON response structure, so that every endpoint returns a consistent shape.

#### Acceptance Criteria

1. THE Response_Helper SHALL serialise every response as a Response_Envelope with the fields `success`, `message` and `data`.
2. WHEN the Response_Helper writes a response, THE Response_Helper SHALL set the `Content-Type` header to `application/json; charset=utf-8` before writing the status code.
3. WHEN the Response_Helper writes a response, THE Response_Helper SHALL write the HTTP status code supplied by the caller.
4. WHEN the Response_Helper writes a response with no data, THE Response_Helper SHALL set `data` to JSON `null`.
5. IF the Response_Helper fails to encode a response body, THEN THE Response_Helper SHALL log the failure.
6. FOR ALL values of `success`, `message` and `data` that are JSON-serialisable, encoding a Response_Envelope to JSON then decoding the JSON SHALL produce an equivalent Response_Envelope (round-trip property).

### Requirement 5: Configuration

**User Story:** As an operator, I want configuration from environment variables, so that I can deploy without code changes.

#### Acceptance Criteria

1. WHEN the App starts, THE Config SHALL read its settings from environment variables.
2. WHERE the environment variable `PORT` is unset or empty, THE Config SHALL use the value `8080`.
3. WHERE the environment variable `PORT` is set to a non-empty value, THE Config SHALL use that value as the listen port.
4. IF the `PORT` value is not an integer from 1 through 65535, THEN THE Config SHALL return an error that names the variable `PORT`.
5. THE Config SHALL return a configuration value from its constructor and SHALL keep no package-level mutable state.
6. THE `.env.example` file SHALL list every environment variable that the Config reads, with a non-secret example value.
7. THE `.gitignore` file SHALL exclude `.env` files other than `.env.example`, compiled binaries and the build output directory.

### Requirement 6: Application bootstrap and routing

**User Story:** As a developer, I want routing separated from the server bootstrap, so that I can test routes without starting a server and register features independently.

#### Acceptance Criteria

1. THE App SHALL construct its dependencies explicitly through constructors and SHALL use no package-level mutable state.
2. THE Router SHALL build an `http.Handler` from the standard library `http.ServeMux` without a third-party router.
3. THE Router SHALL accept Feature route registrations so that adding a Feature requires one registration call in `app/app.go` and no change to other Features.
4. THE Router SHALL mount the Status_Feature routes under the `/api` prefix.
5. THE Feature_Package SHALL expose a function that registers the Feature's routes on a given `http.ServeMux`.
6. THE Router SHALL be constructible and callable in tests without starting a network listener.
7. WHEN a request path matches no registered route, THE Router SHALL respond with HTTP status 404 and a Response_Envelope whose `success` is false and whose `message` is `Route not found`.

### Requirement 7: Global middleware and error handling

**User Story:** As an operator, I want request logging and failure containment, so that I can observe the server and keep it running after a fault.

#### Acceptance Criteria

1. THE Middleware SHALL provide a request-logging middleware that logs the HTTP method, path, response status code and duration of each request.
2. THE Middleware SHALL provide a panic-recovery middleware.
3. IF a handler panics, THEN THE panic-recovery middleware SHALL log the panic value and respond with HTTP status 500 and a Response_Envelope whose `success` is false.
4. THE Middleware SHALL provide a function that applies a list of middleware to an `http.Handler` in a stated order.
5. WHEN the App builds its handler, THE App SHALL apply the panic-recovery middleware outside the request-logging middleware so that recovered panics are logged with a status code.
6. THE App_Errors SHALL define an application error type that carries an HTTP status code and a client-safe message.
7. WHEN a controller passes an App_Errors error to the error-writing function, THE App_Errors SHALL write a Response_Envelope with the error's HTTP status code and client-safe message.
8. IF a controller passes an error that is not an App_Errors error to the error-writing function, THEN THE App_Errors SHALL log the error and write HTTP status 500 with the message `Internal server error`.

### Requirement 8: HTTP server lifecycle

**User Story:** As an operator, I want a server with timeouts and graceful shutdown, so that slow clients cannot hold resources and deployments do not drop in-flight requests.

#### Acceptance Criteria

1. THE Server SHALL use the standard library `http.Server`.
2. THE Server SHALL set `ReadHeaderTimeout` to 5 seconds, `ReadTimeout` to 10 seconds, `WriteTimeout` to 10 seconds and `IdleTimeout` to 60 seconds.
3. WHEN the process receives `SIGINT` or `SIGTERM`, THE App SHALL cancel the root `context.Context` passed to the Server.
4. WHEN the root `context.Context` is cancelled, THE Server SHALL stop accepting new connections and wait up to 10 seconds for in-flight requests to complete.
5. IF in-flight requests remain after 10 seconds, THEN THE Server SHALL close the remaining connections and return an error describing the timeout.
6. WHEN the Server shuts down because of context cancellation, THE Server SHALL return a nil error and `main` SHALL exit with code 0.
7. IF the listener cannot bind to the configured port, THEN THE Server SHALL return an error and `main` SHALL exit with a non-zero code.
8. WHEN the Server starts listening, THE Server SHALL log the listen address.

### Requirement 9: Tests

**User Story:** As a developer, I want automated tests for the status endpoint, so that I can detect regressions.

#### Acceptance Criteria

1. THE Server_Project SHALL include Go tests for the Status_Endpoint that use `net/http/httptest` and the handler built by the Router.
2. WHEN the status test sends `GET /api/status`, THE test SHALL assert the HTTP status 200, the `Content-Type` header, and the decoded body fields `success`, `message` and `data.status`.
3. THE Server_Project SHALL include a test that asserts the 404 Response_Envelope for an unknown route.
4. THE Server_Project SHALL include a test that asserts the 405 Response_Envelope for a non-`GET` request to `/api/status`.
5. THE Server_Project SHALL include a test for the Status_Service that uses a stub Status_Repository.
6. THE Server_Project SHALL include a test for the Config that covers the default port, a valid port and an invalid port.
7. THE Server_Project SHALL include a test for the panic-recovery middleware that asserts the 500 Response_Envelope.
8. WHEN `make test` runs, THE Makefile SHALL execute all tests in the Server_Project and exit with code 0 if every test passes.

### Requirement 10: Tooling and documentation

**User Story:** As a developer, I want simple build commands and clear setup instructions, so that I can run the project in minutes.

#### Acceptance Criteria

1. THE Makefile SHALL provide the targets `run`, `build`, `test` and `lint`.
2. WHEN `make build` runs, THE Makefile SHALL compile the server binary into a `bin/` directory.
3. WHEN `make lint` runs, THE Makefile SHALL run `gofmt -l` and `go vet ./...`, and SHALL exit with a non-zero code if `gofmt -l` lists any file or `go vet` reports an issue.
4. THE Server_Project SHALL require no linting or tooling dependency beyond the Go toolchain.
5. WHEN `go build ./...` and `go vet ./...` run at the Server_Project root, THE Go toolchain SHALL complete with exit code 0.
6. THE `README.md` of the Server_Project SHALL document the prerequisites, the environment variable setup from `.env.example`, the `make` targets, the command to call `GET /api/status`, the directory layout and the steps to add a new Feature.

### Requirement 11: Extensibility and scope

**User Story:** As a developer, I want the foundation to accept a database, authentication and new features later, so that I do not restructure the project when requirements grow.

#### Acceptance Criteria

1. THE Status_Repository SHALL be defined as an interface in the `repositories` package, so that a database-backed implementation can replace the in-memory implementation without changing the Status_Service.
2. THE Server_Project SHALL accept a new Feature by adding a directory under `features/` and one registration call in `app/app.go`.
3. THE Router SHALL accept route-specific middleware per route group, so that authentication middleware can later apply to selected routes.
4. THE Server_Project SHALL implement no business Feature other than the Status_Feature.
5. THE Server_Project SHALL import no database driver and no authentication library.
