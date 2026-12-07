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
| `make seed`  | Seeds initial data (`go run ./cmd/seed`): loads the repository-root `skills.json` into `skills`. Safe to re-run; existing names are skipped. Run it from `apps/server` after `make migrate-up`. |
| `make build` | Compiles the binary to `bin/server`. |
| `make test`  | Runs all tests with `go test ./...`. |
| `make lint`  | Fails if `gofmt -l .` lists any file, then runs `go vet ./...`. |

Stop the server with `Ctrl+C` (`SIGINT`) or `SIGTERM`. It stops accepting connections and waits up to 10 seconds for in-flight requests.

## Database setup (skills feature)

The `skills` feature stores data in PostgreSQL. It is not wired into `app` yet and registers no routes. Run these from `apps/server/`.

1. Install the tools (both need Go; make sure `$(go env GOPATH)/bin` is on your `PATH`):

   ```sh
   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
   go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
   ```

   Docker is also required for the dev database.

2. Set `DATABASE_URL`. `.env.example` has a value for the local dev database. The Makefile reads `.env` and keeps a `DATABASE_URL` already set in your shell.

   ```sh
   cp .env.example .env
   ```

3. Start the dev database: `make db-up` (stop it with `make db-down`).
4. Apply migrations: `make migrate-up` (`make migrate-down` reverts the last one; `make migrate-create name=<name>` adds a new one).
5. Generate the query code: `make sqlc`. Run it again after editing `features/skills/queries/*.sql` or a migration.

### Recovering from a dirty migration

If a migration fails partway, `migrate` marks the database as dirty and refuses to run. Fix the cause (by hand in the database or in the migration file), then set the version to the last migration that fully applied and retry:

```sh
migrate -path features/skills/migrations -database "$DATABASE_URL" force <version>
make migrate-up
```

### Limitation: migrations are per feature

`make migrate-*` points at `features/skills/migrations` only. Migrations from another feature that adds a database would not run with these targets. Adding a second feature with migrations means either extending the Makefile with a path per feature or merging the directories. Each feature would also need its own `migrate` version table, because feature directories share one database.

## Concepts seeder

`make seed` also loads the programming concepts catalogue into PostgreSQL, after the skills seed. Run `make migrate-up` first.

- `CATALOGUE_DIR` sets the catalogue root. It defaults to `data/programming` (relative to `apps/server`). Set it in your shell or `.env` to seed from another directory.
- **Transactional:** the whole run is one transaction. Any error or cancelled context rolls back and leaves the database unchanged.
- **Change-aware:** rows are matched by natural key (for example the concept `code`). Only rows whose values differ are updated, and rows no longer in the catalogue are deleted. IDs of unchanged rows stay the same.
- **Idempotent:** running it twice on the same catalogue changes nothing on the second run. The log shows per-table counts.
- **Snippets are out of scope:** `snippets.json` files are not loaded.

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
