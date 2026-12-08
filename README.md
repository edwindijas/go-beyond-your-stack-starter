# Go beyond your stack

A service that helps a developer learn skills in an unfamiliar stack. You store your skills and a goal, the service finds the gaps against a skill graph, builds a learning path, checks your progress with quizzes, and offers an LLM learning assistant that degrades gracefully when the model is unavailable.

Built for the Proxify Hackathons 2026 challenge "Go beyond your stack".

**Stack built in: Go** (backend), with a React + TypeScript client.

## Contents

- [Core capabilities](#core-capabilities)
- [Tech stack](#tech-stack)
- [Prerequisites](#prerequisites)
- [Quick start](#quick-start)
- [Configuration](#configuration)
- [Running the apps](#running-the-apps)
- [Make targets](#make-targets)
- [Client commands](#client-commands)
- [Testing and linting](#testing-and-linting)
- [Troubleshooting](#troubleshooting)
- [Repository layout](#repository-layout)
- [More documentation](#more-documentation)
- [Rules and submission](#rules-and-submission)

## Core capabilities

| Capability | What it does |
|---|---|
| Skill profile | Stores a user's skills, levels, experience and goal (a role, a project or a new stack). |
| Gap analysis | Lists the skills and programming concepts missing for the goal, from the skill graph. |
| Learning path | Shows the path to reach the missing skills. |
| Progress check | Reports when a step is done (by answering its quiz), what comes next, and what changes if the path changes. |
| Agent feature | An LLM learning assistant. When `LLM_MODEL` is empty or a model call fails, the service degrades gracefully instead of breaking. |

## Tech stack

| Area | Technology |
|---|---|
| Backend | Go 1.25, standard library `net/http` (`ServeMux` method patterns), no web framework |
| Database | PostgreSQL 16 (Docker Compose), `pgx/v5` |
| Queries | `sqlc` (generated code, never edited by hand) |
| Migrations | `golang-migrate` |
| LLM | [`goai`](https://github.com/zendev-sh/goai) with OpenAI-compatible, Anthropic and Gemini providers |
| Backend tests | `testing` and property-based tests with `pgregory.net/rapid` |
| Client | React 19, TypeScript (strict), Vite, `styled-components`, `react-router`, React Query, Zod |
| Client tests | Vitest, Testing Library, `fast-check`, Storybook |

## Prerequisites

Install these before you start.

| Tool | Version | Used for | Check |
|---|---|---|---|
| [Git](https://git-scm.com/) | any recent | Cloning the repo | `git --version` |
| [Go](https://go.dev/dl/) | 1.25 or later | Backend (`go.mod` declares `go 1.25.0`) | `go version` |
| [Node.js](https://nodejs.org/) and npm | Node 22 LTS or later (20.19 is the minimum Vite 8 supports) | Client | `node -v`, `npm -v` |
| [Docker](https://docs.docker.com/get-docker/) with Compose | recent | Local PostgreSQL | `docker compose version` |
| `make` | GNU Make or compatible | Backend task runner | `make --version` |
| [`migrate`](https://github.com/golang-migrate/migrate) | v4, built with the `postgres` tag | Database migrations | `migrate -version` |
| [`sqlc`](https://sqlc.dev/) | recent | Regenerating query code | `sqlc version` |
| `openssl` | any | Generating `JWT_SECRET` | `openssl version` |

You also need an LLM API key (or a local model server) to try the learning assistant. It is optional: without it the rest of the app works and the assistant endpoint answers `503`.

### Installing the tools

**macOS (Homebrew)**

```sh
brew install go node make golang-migrate sqlc
brew install --cask docker
```

Homebrew's `golang-migrate` includes the PostgreSQL driver.

**Any OS with Go installed**

```sh
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

`go install` puts binaries in `$(go env GOPATH)/bin`. Add that folder to your `PATH`, then open a new terminal:

```sh
export PATH="$PATH:$(go env GOPATH)/bin"
```

The `postgres` build tag matters. Without it `migrate` fails with `unknown driver postgres`.

**Linux:** install Go from [go.dev/dl](https://go.dev/dl/), Node from [nodejs.org](https://nodejs.org/) or a version manager such as `nvm`, and Docker from the Docker docs. `make` comes from `build-essential` (Debian/Ubuntu) or `base-devel` (Arch).

**Windows:** use WSL 2 and follow the Linux steps inside it. The Makefile and shell snippets assume a POSIX shell.

## Quick start

Run these from a fresh clone. Steps 2 to 7 happen in `apps/server`.

```sh
# 1. Clone
git clone <your-repository-url>
cd go-beyond-your-stack-starter

# 2. Create the server config
cd apps/server
cp .env.example .env

# 3. Set a JWT secret (see Configuration). Paste the output into .env as JWT_SECRET=...
openssl rand -base64 48

# 4. Start PostgreSQL
make db-up

# 5. Apply migrations
make migrate-up

# 6. Load the skills and the concepts catalogue
make seed

# 7. Run the API on http://localhost:8080
make run
```

In a second terminal, start the client:

```sh
cd apps/client
npm install
npm run dev
```

Open http://localhost:5173. The dev server proxies `/api` to the API, so you do not need any CORS setup.

> **Port note:** `apps/client/vite.config.ts` currently proxies `/api` to `http://127.0.0.1:4000`, while the server defaults to port `8080`. Either set `PORT=4000` in `apps/server/.env` or change the proxy `target` in `vite.config.ts` to `http://127.0.0.1:8080`. Otherwise the client shows network errors.

Check that the API is up:

```sh
curl -i http://localhost:8080/api/status
```

Expected body: `{"success":true,"message":"Server is up and running","data":{"status":"ok"}}`

## Configuration

### Server (`apps/server/.env`)

`cp .env.example .env` creates a git-ignored `.env`. The server loads `.env` from its working directory at startup (a missing file is fine, a malformed one stops startup). The Makefile also reads `.env`, and a `DATABASE_URL` already exported in your shell wins over the file.

| Variable | Default | Required | Description |
|---|---|---|---|
| `PORT` | `8080` | no | Listen port, 1 to 65535. |
| `DATABASE_URL` | none | **yes** | PostgreSQL connection string. The `.env.example` value matches the Docker Compose database. |
| `JWT_SECRET` | none | **yes** | HMAC key for access tokens, at least 32 bytes. Generate one with `openssl rand -base64 48`. |
| `ACCESS_TOKEN_TTL` | `720h` | no | Access token lifetime, a Go duration such as `15m` or `720h`. |
| `REFRESH_TOKEN_TTL` | `168h` | no | Refresh token lifetime. |
| `RESET_TOKEN_TTL` | `30m` | no | Password reset token lifetime. |
| `BCRYPT_COST` | `12` | no | bcrypt cost, 10 to 14. |
| `TRUST_PROXY` | `false` | no | Take the client IP for rate limiting from `X-Forwarded-For`. Enable only behind a trusted proxy. |
| `COOKIE_SECURE` | `false` | no | Adds `Secure` to the auth cookie. Set `true` when served over HTTPS. An invalid value stops startup. |
| `CATALOGUE_DIR` | `data/programming` | no | Catalogue root read by `make seed`. |
| `LLM_PROVIDER` | `openai-compat` | no | `openai-compat`, `anthropic` or `gemini`. |
| `LLM_BASE_URL` | none | for `openai-compat` | API endpoint, for example `https://api.openai.com/v1` or a local server URL. |
| `LLM_API_KEY` | none | depends | API key. Leave empty or use `none` for local models. |
| `LLM_MODEL` | none | no | Exact model id. **Empty switches the learning assistant off** (its endpoint answers `503`). |
| `TEST_DATABASE_URL` | falls back to `DATABASE_URL` | no | Database used by the integration tests. |

**Using a local model** (for example Ollama or LM Studio):

```sh
LLM_PROVIDER=openai-compat
LLM_BASE_URL=http://localhost:11434/v1
LLM_API_KEY=none
LLM_MODEL=<model name you have pulled>
```

**Secrets.** Never commit `.env`, API keys or tokens, and never put them in `.env.example`, logs or this README. Keep `JWT_SECRET` and `LLM_API_KEY` only in your own `.env` or shell.

### Client (`apps/client/.env`)

Optional. Copy `apps/client/.env.example` to `apps/client/.env` only if you need it.

| Variable | Default | Description |
|---|---|---|
| `VITE_API_BASE_URL` | empty | API origin for cross-origin setups. Leave empty to use the dev proxy. |

Vite exposes every `VITE_*` value to the browser, so never put secrets in the client env. Access tokens live in HTTP-only cookies and the client never stores them in browser storage.

## Running the apps

| Task | Where | Command |
|---|---|---|
| Start PostgreSQL | `apps/server` | `make db-up` |
| Run the API | `apps/server` | `make run` |
| Run the client | `apps/client` | `npm run dev` |
| Run Storybook | `apps/client` | `npm run storybook` (http://localhost:6006) |
| Stop PostgreSQL | `apps/server` | `make db-down` |

Stop the API with `Ctrl+C`. It stops accepting connections and waits up to 10 seconds for in-flight requests.

`make db-down` stops the container but keeps the data in the `postgres_data` Docker volume. To wipe the database, run `docker compose down -v` in `apps/server`, then `make db-up`, `make migrate-up` and `make seed` again.

### Production-style build

```sh
cd apps/server && make build        # writes bin/server
cd apps/client && npm run build     # writes dist/
```

Run `bin/server` from `apps/server` with the same environment variables. Set `COOKIE_SECURE=true` when serving over HTTPS.

## Make targets

Run these from `apps/server/`.

| Target | What it does |
|---|---|
| `make run` | Run the server (`go run ./cmd/server`). |
| `make build` | Build `bin/server`. |
| `make test` | Run all tests with `go test -p 1 ./...`. |
| `make lint` | Fail if `gofmt -l .` lists a file, then run `go vet ./...`. |
| `make db-up` / `make db-down` | Start or stop the dev PostgreSQL container. |
| `make migrate-up` | Apply all pending migrations. |
| `make migrate-down` | Revert one migration. |
| `make migrate-create name=<name>` | Create a new sequential migration pair in `migrations/`. |
| `make sqlc` | Regenerate `features/skills/db` from `features/skills/queries/*.sql`. |
| `make seed` | Load skills and the programming concepts catalogue. Safe to re-run. Run `make migrate-up` first. |
| `make validate-catalogue path=<dir>` | Validate the concepts catalogue, for example `path=data/programming`. |
| `make normalise-comparisons path=<dir>` | Normalise comparison files. |

## Client commands

Run these from `apps/client/`.

| Command | Purpose |
|---|---|
| `npm install` | Install dependencies. |
| `npm run dev` | Vite dev server on port 5173, with `/api` proxied to the API (see the port note in Quick start). |
| `npm run build` | Typecheck, then build to `dist/`. |
| `npm run lint` | ESLint (including import boundaries), then Prettier check. |
| `npm run typecheck` | `tsc -b --noEmit`. |
| `npm test` | Vitest, single run. |
| `npm run storybook` | Storybook on port 6006. |
| `npm run build-storybook` | Static Storybook build. |

## Testing and linting

Backend (from `apps/server`):

```sh
make db-up && make migrate-up   # the integration tests need a migrated database
make lint
make test
```

Set `TEST_DATABASE_URL` to run the tests against a separate database. Tests run with `-p 1` because packages share one database.

Frontend (from `apps/client`):

```sh
npm run lint
npm run typecheck
npm test
```

Property-based tests: `*_prop_test.go` (rapid) on the server and `*.prop.test.ts(x)` (fast-check) on the client. Do not commit `testdata/rapid/*.fail` files.

After editing catalogue data, run `make validate-catalogue path=data/programming`.

## Troubleshooting

| Symptom | Likely cause and fix |
|---|---|
| `DATABASE_URL is required but unset or empty` | There is no `.env` in `apps/server`, or you ran the server from another folder. Run `cp .env.example .env` and start from `apps/server`. |
| `JWT_SECRET is required and must be at least 32 bytes` | Set `JWT_SECRET` in `.env`. Use `openssl rand -base64 48`. |
| `migrate: command not found` | Install `migrate` and add `$(go env GOPATH)/bin` to `PATH` (see [Installing the tools](#installing-the-tools)). |
| `unknown driver postgres` | `migrate` was built without the `postgres` tag. Reinstall with the `go install -tags 'postgres' ...` command above. |
| `sqlc: command not found` | Install `sqlc` and check `PATH`. You only need it after editing queries or migrations. |
| `connection refused` on port 5432 | The database is not running. Run `make db-up`, wait for the health check, and retry. Another local PostgreSQL on port 5432 also causes this. |
| `Dirty database version N` | A migration failed partway. Fix the cause, then run `migrate -path migrations -database "$DATABASE_URL" force <last good version>` and `make migrate-up`. |
| Sign-in works but the session is lost over HTTPS | Set `COOKIE_SECURE=true`. Over plain HTTP, keep it `false`, or the browser drops the cookie. |
| Learning assistant answers `503` | `LLM_MODEL` is empty. Set the `LLM_*` variables and restart the server. |
| Client shows network errors | The API is not running, or its port differs from the proxy target in `vite.config.ts` (currently 4000). Start it with `make run` and align the ports, or set `VITE_API_BASE_URL`. |
| `go: go.mod requires go >= 1.25.0` | Upgrade Go. |
| Port 8080 or 5173 already in use | Change `PORT` in `.env` (and the proxy target in `vite.config.ts`), or stop the other process. |

## Repository layout

```
.
├── README.md                Project overview and setup (this file)
├── STACK_TIERS.md           Challenge stack tiers (reference)
├── skills.json              Skill graph: {id, name, parent_id}
├── .worklog/README.md       Decision log
├── .kiro/                   Specs and steering rules
└── apps/
    ├── client/              React + Vite frontend (run npm here)
    └── server/              Go module root (run make here)
        ├── cmd/             Entrypoints: server, seed, validate-catalogue, normalise-comparisons, backfill-catalogue
        ├── app/             Wiring: config, middleware, errors, routes
        ├── features/        One folder per feature (auth, skills, user_skills, profile, skill_gap,
        │                    learning_paths, learning_assistant, concepts, status)
        ├── internal/llm/    LLM model setup and Markdown prompts
        ├── shared/response/ JSON response envelope used by every feature
        ├── catalogue/       Loader and validators for the concepts catalogue
        ├── data/            Language skills and the programming concepts catalogue
        ├── migrations/      golang-migrate SQL files
        ├── docker-compose.yml, sqlc.yaml, Makefile, .env.example
        └── README.md        Detailed server and API notes
```

Server features follow one layout: `routes` to `controllers` to `services` to `repositories`. Every API response uses the envelope `{"success": bool, "message": string, "data": any}`.

## More documentation

- [`apps/server/README.md`](apps/server/README.md): server setup details, auth and skills API, gap analysis rules, task verification, seeders.
- [`apps/client/README.md`](apps/client/README.md): client setup, structure and the Skill Gap page.
- [`.worklog/README.md`](.worklog/README.md): decision log.
- [`.kiro/specs/`](.kiro/specs/): feature specs (requirements, design, tasks).

## Rules and submission

- Solo entry. No client code or client data in the repo, video or examples.
- Never commit secrets. Only `.env.example` with non-secret defaults.
- Do not squash, rebase or force-push. Log decisions in `.worklog/README.md` using IDs `D1`, `D2`, and so on.
- Submit through the challenge page in the Proxify Hackathons app before **Wed 9 Dec, 09:00 CET**. Questions go to the `#hackathon-2026` Slack channel.
- The submission needs: a public repository link, this README naming the stack and how to run it, a demo video of up to 3 minutes showing all five core capabilities, the decision log, and the agent files and session logs (with paths, emails and account IDs removed).
