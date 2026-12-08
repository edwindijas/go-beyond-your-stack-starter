# Tech

## Stack
- **Language**: Go 1.25 (`go.mod` declares `go 1.25.0`, which the `goai` dependency requires; module `github.com/edwindijas/go-beyond-your-stack/apps/server`).
- **HTTP**: standard library `net/http` with `ServeMux` method patterns (e.g. `GET /api/status`). No web framework.
- **Database**: PostgreSQL 16 (docker compose) via `pgx/v5`.
- **Queries**: `sqlc` generates `features/skills/db` from `features/skills/queries/*.sql`. Never hand-edit generated files.
- **Migrations**: `golang-migrate`, files in `apps/server/migrations/` (`NNNNNN_name.up.sql` and `.down.sql`).
- **LLM**: `github.com/zendev-sh/goai` (provider packages `compat`, `anthropic`, `google`) behind `apps/server/internal/llm`. The model is built once at startup from `LLM_PROVIDER`, `LLM_BASE_URL`, `LLM_API_KEY` and `LLM_MODEL`. An empty `LLM_MODEL` switches the learning assistant off (its endpoint answers 503). Prompts are Markdown files in `internal/llm/prompts/<agent>/`. Chats are never stored.
- **Config**: environment variables (`PORT`, `DATABASE_URL`, `COOKIE_SECURE`, `ACCESS_TOKEN_TTL`). `COOKIE_SECURE` (boolean, default `false`) adds the `Secure` attribute to the auth cookie, and an invalid value fails startup. `ACCESS_TOKEN_TTL` defaults to 30 days (`720h`). See `.env.example`.
- **Tests**: `testing` plus property-based tests with `pgregory.net/rapid` (`*_prop_test.go`).
- **Client** (`apps/client`): React 19, TypeScript (strict), Vite, `styled-components`, `react-router` (data router, `createBrowserRouter`), Storybook (`@storybook/react-vite`), npm. Server state uses React Query (`@tanstack/react-query`). Validation uses Zod. Tests use Vitest and Testing Library, with `fast-check` for property-based tests. Lint uses ESLint and Prettier.
- **Tooling**: Python 3 stdlib-only script `tools/check_snippets.py` (with `test_check_snippets.py`).

## Commands (run from `apps/server/`)
| Command | Purpose |
|---|---|
| `make run` | Run the server (`go run ./cmd/server`) |
| `make build` | Build `bin/server` |
| `make test` | `go test -p 1 ./...` |
| `make lint` | `gofmt -l .` must be empty, then `go vet ./...` |
| `make db-up` / `make db-down` | Start/stop dev Postgres |
| `make migrate-up` / `migrate-down` | Apply / revert one migration |
| `make migrate-create name=<name>` | New sequential migration |
| `make sqlc` | Regenerate `features/skills/db` |
| `make seed` | Load root `skills.json` into `skills` (idempotent) |
| `make validate-catalogue path=<dir>` | Validate the concepts catalogue |
| `make normalise-comparisons path=<dir>` | Normalise comparison files |

## Client commands (run from `apps/client/`)
| Command | Purpose |
|---|---|
| `npm run dev` | Vite dev server on port 5173. `/api` is proxied to `http://localhost:8080`, so the Go server needs no CORS code |
| `npm run build` | Typecheck, then build to `dist/` |
| `npm run lint` | ESLint (includes import boundaries), then `prettier --check` |
| `npm run typecheck` | `tsc -b --noEmit` |
| `npm test` | Vitest, single run |
| `npm run storybook` / `build-storybook` | Run or build Storybook |

## Client conventions
- Cross-folder imports use the `@/` alias for `src/`. Use relative imports inside a folder.
- Style with `styled-components` and theme tokens (`theme.colors`, `theme.spacing`). No hard-coded colors outside `src/theme`. Transient props use a `$` prefix (for example `$variant`).
- Every reusable component in `src/components` has a `*.stories.tsx` and a `*.test.tsx` beside it.
- Optional `VITE_API_BASE_URL` is documented in `apps/client/.env.example`. Never put secrets in client env files, because Vite exposes `VITE_*` values to the browser.
- Server state goes through React Query (`@tanstack/react-query`). Components call `useQuery`/`useMutation` through feature hooks in `features/<name>/hooks/`, never directly.
- Validate form input and API response shapes with Zod schemas kept in the feature folder (for example `features/<name>/schemas/`).
- Client property tests use `fast-check` (`*.prop.test.ts(x)` beside the code).
- Access tokens live in HTTP-only cookies. The client never stores tokens in browser storage (`localStorage`, `sessionStorage`).
- Run `npm run lint`, `typecheck` and `test` before finishing.

## Code style and conventions
- Run `gofmt` and `go vet` before finishing. Use idiomatic Go: small interfaces, `context.Context` first, wrapped errors (`fmt.Errorf("...: %w", err)`), sentinel errors matched with `errors.Is`.
- Every API response uses the envelope in `shared/response` (`response.Write(w, status, success, message, data)`). Unknown routes return a 404 envelope. Wrong methods return 405.
- Parameterized SQL only (via sqlc). Validate input at the controller/service boundary and return 422 for invalid input.
- Tests live beside the code as `*_test.go`. Add property tests for validation/invariants. Use `features/skills/internal/fakerepo` and `internal/testdb` for service/DB tests.
- Do not commit `testdata/rapid/*.fail` files, `.env`, or `bin/`.
- Never put secrets in code, logs or `.env.example`.
