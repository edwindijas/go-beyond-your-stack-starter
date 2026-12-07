# Tech

## Stack
- **Language**: Go 1.23 (module `github.com/edwindijas/go-beyond-your-stack/apps/server`).
- **HTTP**: standard library `net/http` with `ServeMux` method patterns (e.g. `GET /api/status`). No web framework.
- **Database**: PostgreSQL 16 (docker compose) via `pgx/v5`.
- **Queries**: `sqlc` generates `features/skills/db` from `features/skills/queries/*.sql`. Never hand-edit generated files.
- **Migrations**: `golang-migrate`, files in `apps/server/migrations/` (`NNNNNN_name.up.sql` and `.down.sql`).
- **Config**: environment variables (`PORT`, `DATABASE_URL`). See `.env.example`.
- **Tests**: `testing` plus property-based tests with `pgregory.net/rapid` (`*_prop_test.go`).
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

## Code style and conventions
- Run `gofmt` and `go vet` before finishing. Use idiomatic Go: small interfaces, `context.Context` first, wrapped errors (`fmt.Errorf("...: %w", err)`), sentinel errors matched with `errors.Is`.
- Every API response uses the envelope in `shared/response` (`response.Write(w, status, success, message, data)`). Unknown routes return a 404 envelope. Wrong methods return 405.
- Parameterized SQL only (via sqlc). Validate input at the controller/service boundary and return 422 for invalid input.
- Tests live beside the code as `*_test.go`. Add property tests for validation/invariants. Use `features/skills/internal/fakerepo` and `internal/testdb` for service/DB tests.
- Do not commit `testdata/rapid/*.fail` files, `.env`, or `bin/`.
- Never put secrets in code, logs or `.env.example`.
