# Server

A minimal Go backend with a feature-based layout. It uses only the standard library (`net/http`) for the server and routing. The only feature today is `status`, which serves `GET /api/status`.

## Prerequisites

- Go 1.23 or later (`go.mod` declares `go 1.23`; routing patterns like `GET /api/status` need Go 1.22+).
- `make`.

No other tools are needed. `pgregory.net/rapid` is used by the property-based tests only and is fetched by `go test`.

## Environment setup

The server reads its settings from environment variables. It does not load `.env` files itself, so export the variables in your shell.

`.env.example` lists every variable the server reads:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT`   | `8080`  | Listen port, an integer from 1 to 65535. An invalid value stops startup with an error naming `PORT`. |

To use a local `.env` (git-ignored):

```sh
cp .env.example .env
set -a; source .env; set +a
```

If `PORT` is unset or empty, the server listens on `8080`. Never put secrets in `.env.example`.

## Make targets

Run these from `apps/server/`.

| Target       | What it does |
|--------------|--------------|
| `make run`   | Runs the server with `go run ./cmd/server`. |
| `make build` | Compiles the binary to `bin/server`. |
| `make test`  | Runs all tests with `go test ./...`. |
| `make lint`  | Fails if `gofmt -l .` lists any file, then runs `go vet ./...`. |

Stop the server with `Ctrl+C` (`SIGINT`) or `SIGTERM`. It stops accepting connections and waits up to 10 seconds for in-flight requests.

## Calling the status endpoint

Start the server with `make run`, then in another terminal:

```sh
curl -i http://localhost:8080/api/status
```

Expected response:

```
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"success":true,"message":"Server is up and running","data":{"status":"ok"}}
```

Other responses use the same envelope `{"success": bool, "message": string, "data": any}`:

- Unknown path: `404` with message `Route not found`.
- Method other than `GET` on `/api/status`: `405` with message `Method not allowed`.
- Panic in a handler: `500` with `success: false`.

## Directory layout

```
apps/server/
├── cmd/server/main.go        # entry point: builds the App, handles SIGINT/SIGTERM, sets exit code
├── app/                      # application infrastructure
│   ├── app.go                # wires config, router and middleware; feature registrations live here
│   ├── server.go             # http.Server with timeouts and graceful shutdown
│   ├── config/               # reads and validates environment variables
│   ├── middleware/           # Logging, Recovery and Chain
│   ├── errors/               # AppError type and WriteError
│   └── routes/               # NewRouter: composes feature registrars, 404 fallback
├── features/                 # one self-contained directory per business feature
│   └── status/
│       ├── status.go         # RegisterRoutes: builds repository, service, controller and routes
│       ├── routes/           # maps endpoints to controller methods, accepts route middleware
│       ├── controllers/      # HTTP in/out, no business logic
│       ├── services/         # business logic, no net/http types
│       └── repositories/     # data-access interface and in-memory implementation
├── shared/response/          # JSON response envelope helper used by every feature
├── .env.example
├── .gitignore
├── Makefile
├── go.mod
└── go.sum
```

Dependencies point one way: `shared` ← `features/*` ← `app` ← `cmd`. A feature must not import another feature.

## Adding a new feature

Using a feature called `widgets` as an example:

1. Create `features/widgets/` with the same layers as `status`: `repositories/` (an interface plus an implementation), `services/`, `controllers/` and `routes/`.
2. Pass the repository to the service and the service to the controller through their constructors.
3. In the controller, write responses with `shared/response` and report errors with `apperrors.WriteError`.
4. In `routes/`, write a `Register(mux *http.ServeMux, controller *Controller, mws ...middleware.Middleware)` function that mounts the endpoints under `/api/...`. Pass route-specific middleware (for example, authentication later) through `mws`.
5. In `features/widgets/widgets.go`, add `RegisterRoutes(mux *http.ServeMux)`, which builds the repository, service and controller and calls `routes.Register`.
6. In `app/app.go`, add one line to the `routes.NewRouter(...)` call:

   ```go
   router := routes.NewRouter(
       status.RegisterRoutes,
       widgets.RegisterRoutes,
   )
   ```

7. Add tests next to the code, then run `make lint` and `make test`.

No other feature or app package needs to change.
