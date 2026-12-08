# Server

A minimal Go backend with a feature-based layout. It uses only the standard library (`net/http`) for the server and routing. The only feature today is `status`, which serves `GET /api/status`.

## Prerequisites

- Go 1.25 or later (`go.mod` declares `go 1.25.0`, required by the `goai` LLM SDK).
- `make`.

No other tools are needed. `pgregory.net/rapid` is used by the property-based tests only and is fetched by `go test`.

## Environment setup

The server reads its settings from environment variables. It does not load `.env` files itself, so export the variables in your shell.

`.env.example` lists every variable the server reads:

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT`   | `8080`  | Listen port, an integer from 1 to 65535. An invalid value stops startup with an error naming `PORT`. |
| `DATABASE_URL` | none | PostgreSQL connection string (see Database setup). |
| `JWT_SECRET` | none, **required** | HMAC key for access tokens, at least 32 bytes. Startup fails if it is missing or shorter. Generate one with `openssl rand -base64 48`. |
| `ACCESS_TOKEN_TTL` | `15m` | Access token lifetime (Go duration, positive). |
| `LLM_PROVIDER` | `openai-compat` | `openai-compat`, `anthropic` or `gemini`. |
| `LLM_BASE_URL` | | API endpoint. Required for `openai-compat`, optional for the others. |
| `LLM_API_KEY` | | API key. Empty or `none` for local models. Never sent to the browser or logged. |
| `LLM_MODEL` | | Exact model id. Empty switches the learning assistant off (503). |
| `REFRESH_TOKEN_TTL` | `168h` | Refresh token lifetime. |
| `RESET_TOKEN_TTL` | `30m` | Password reset token lifetime. |
| `BCRYPT_COST` | `12` | bcrypt cost, 10 to 14. |
| `TRUST_PROXY` | `false` | When `true`, the rate limiter takes the client IP from `X-Forwarded-For`. Enable it only behind a trusted proxy. |

To use a local `.env` (git-ignored):

```sh
cp .env.example .env
set -a; source .env; set +a
```

If `PORT` is unset or empty, the server listens on `8080`. Never put secrets in `.env.example` or in this README; leave `JWT_SECRET` empty there and set a real value only in your own shell or `.env`.

## Make targets

Run these from `apps/server/`.

| Target       | What it does |
|--------------|--------------|
| `make run`   | Runs the server with `go run ./cmd/server`. |
| `make seed`  | Seeds initial data (`go run ./cmd/seed`): loads `data/lang/skills.json` into `skills`, including `type` and `can_tutor`. Safe to re-run: existing names are not duplicated, and their `type` and `can_tutor` are refreshed. Run it from `apps/server` after `make migrate-up`. |
| `make build` | Compiles the binary to `bin/server`. |
| `make test`  | Runs all tests with `go test -p 1 ./...`. |
| `make lint`  | Fails if `gofmt -l .` lists any file, then runs `go vet ./...`. |

Stop the server with `Ctrl+C` (`SIGINT`) or `SIGTERM`. It stops accepting connections and waits up to 10 seconds for in-flight requests.

## Database setup (skills feature)

The `skills` and auth features store data in PostgreSQL. Run these from `apps/server/`.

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
migrate -path migrations -database "$DATABASE_URL" force <version>
make migrate-up
```

### Migrations

All migrations live in `migrations/` and run through the `make migrate-*` targets. The auth and user skills features add:

| Migration | Creates |
|-----------|---------|
| `000009_create_users` | `users` |
| `000010_create_auth_tokens` | `refresh_tokens`, `password_reset_tokens` |
| `000011_create_user_skills` | `user_skills` |

Run `make migrate-up` to apply them and `make migrate-down` to revert one at a time.

## Auth and user skills API

Responses use the standard envelope. Public routes are rate limited per client IP (default 10 requests per minute, burst 5) and answer `429` with `Retry-After`. Protected routes need `Authorization: Bearer <access token>` and answer `401` otherwise.

| Route | Access |
|-------|--------|
| `POST /api/v1/auth/signup`, `signin`, `refresh`, `forgot-password`, `reset-password` | Public, rate limited |
| `POST /api/v1/auth/signout`, `GET /api/v1/auth/me` | Protected |
| `GET`, `POST /api/v1/users/me/skills` | Protected |
| `GET`, `PUT`, `DELETE /api/v1/users/me/skills/{id}` | Protected |

Notes and limitations:

- **Signout:** it revokes refresh tokens only. An access token stays valid until it expires (`ACCESS_TOKEN_TTL`).
- **Rate limiter:** it is in memory, so limits are per process and not shared across server instances.
- **Password reset email:** the default `LogMailer` does not send email. It logs only the user id, so reset tokens are not delivered. Plug a real `Mailer` in to deliver them.
- **Deleting a skill:** `DELETE /api/skills/{id}` returns `409` while any user holds that skill.

## Skill gap analysis API

`GET /api/v1/learning-paths/gap-analysis?target_skill_id=<id>` tells the signed-in user, for each programming concept, whether the Target_Skill is already covered, needs adapting, or is new. It is read-only, needs authentication, and the result is computed on every request. The user comes from the token.

| Parameter | Rule |
|-----------|------|
| `target_skill_id` | Required positive integer. The skill must have a `language_slug`. |

| Status | Meaning |
|--------|---------|
| `200` | Envelope with `data` below, message `Skill gap analysis retrieved` |
| `401` | No valid token |
| `404` | Skill not found |
| `405` | Method other than `GET` (`Allow: GET`) |
| `422` | `target_skill_id` missing, not a positive integer, or the skill has no `language_slug` |
| `500` | Unexpected error (details hidden) |

`data` holds `target_skill` (`id`, `name`, `language`), `summary` (`total`, `new`, `adapt_and_fill_gaps`, `ignore`), `levels` (the same counts for `basic`, `intermediate`, `advanced`) and `concepts`, sorted by level, category, name. Each concept has `id`, `name`, `description`, `level`, `category`, `parent_id`, `learning_status`, `explanation` and `source`. `source` is `null` when no Source_Skill applies. For a concept covered by the user's own target skill, `source.skill` is set and `similarity`, `source_construct` and `target_construct` are `null`.

Classification rules:

1. **Sources.** The user's skills plus their ancestors (through `skills.parent_id`) that have a `language_slug`. Each language keeps the user's highest level, ties go to the lowest skill id.
2. **Own target skill first.** If the user holds the target language at or above the concept's level, the concept is `ignore`. No mapping row is used.
3. **Candidate.** Otherwise, among mapping rows from a source language to the target language with a target construct, and only from sources whose level is at or above the concept's level, the best row is the highest `overall_similarity`, then the highest source level, then the lowest source skill id.
4. **Status from the row's `learning_action`:** `ignore` gives `ignore`. `adapt` and `adapt_and_fill_gaps` give `adapt_and_fill_gaps`. `review` and `new` give `new`. No candidate gives `new`.
5. **Hierarchy.** `parent_id` is returned unchanged. Every concept is classified on its own.

Explanations are fixed Go templates, so there is no LLM call and no failure mode. Skills need `skills.language_slug` (migration 000015, set by `make seed` from `data/lang/skills.json`).

## Task verification API

A task is completed by answering its quiz. Both routes need authentication and use the standard envelope. A path or task the user does not own returns `404`.

| Route | Behaviour |
|-------|-----------|
| `GET /api/v1/users/me/paths/{pathId}/tasks/{taskId}/question` | Returns the question and its options (`id` and `code` only). The question is in the skill's language, else the task's reference language, else `404`. The correct option is never sent. |
| `POST /api/v1/users/me/paths/{pathId}/tasks/{taskId}/answer` | Body `{"option_id": "<id>"}`. Returns the verdict and an explanation from the chosen option's snippet. A correct answer completes the task and updates path progress. A wrong answer changes nothing. An unknown option id returns `422`, an oversized body `413`. |
| `GET .../tasks/{taskId}/overview` | Now includes `detail` (`description`, `question`, `hints`) for the requested task. |

`PUT .../tasks/{taskId}` was retired and answers `405`. Run `make seed` first so `concept_snippets` is filled (migration 000019).

## Concepts seeder

`make seed` also loads the programming concepts catalogue into PostgreSQL, after the skills seed. Run `make migrate-up` first.

- `CATALOGUE_DIR` sets the catalogue root. It defaults to `data/programming` (relative to `apps/server`). Set it in your shell or `.env` to seed from another directory.
- **Transactional:** the whole run is one transaction. Any error or cancelled context rolls back and leaves the database unchanged.
- **Change-aware:** rows are matched by natural key (for example the concept `code`). Only rows whose values differ are updated, and rows no longer in the catalogue are deleted. IDs of unchanged rows stay the same.
- **Idempotent:** running it twice on the same catalogue changes nothing on the second run. The log shows per-table counts.
- **Snippets:** each `snippets.json` entry is upserted into `concept_snippets` (unique per concept and language), and rows no longer in the catalogue are deleted. A blank `code` or `description` fails the run and names the concept.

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
