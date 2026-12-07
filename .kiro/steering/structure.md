# Structure

```
.
├── README.md, STACK_TIERS.md   Challenge brief and stack tiers (reference only)
├── skills.json                 Skill graph: {id, name, parent_id}
├── .worklog/README.md          Decision log template
├── .kiro/specs/                Feature specs (requirements, design, tasks)
├── .kiro/steering/             Steering rules
├── tools/                      check_snippets.py and its tests/testdata
└── apps/
    ├── client/                 Empty
    └── server/                 Go module root (run make from here)
        ├── cmd/                Entrypoints: server, seed, validate-catalogue, normalise-comparisons
        ├── app/                Wiring: app.go, server.go, config/, database/, errors/, middleware/, routes/
        ├── features/           One folder per feature (status, skills)
        ├── shared/response/    Response envelope used by all features
        ├── catalogue/          Loader, validators and report for the concepts catalogue
        ├── data/
        │   ├── lang/           constructs.json, skills.json
        │   └── programming/<level>/<slug>/   concept.json, comparison.json, snippets.json
        ├── migrations/         golang-migrate SQL files
        ├── sqlc.yaml, docker-compose.yml, Makefile, .env.example
        └── README.md           Server setup details
```

## Feature layout (follow for every new feature)
```
features/<name>/
  <name>.go        RegisterRoutes(mux) entry point, wires dependencies
  routes/          Method+path mapping, 405 handling
  controllers/     Decode/validate requests, call service, write envelope
  services/        Business rules
  repositories/    Data access (wraps sqlc `db/` when DB-backed)
  db/, queries/    sqlc output and SQL (only for DB-backed features)
  internal/        Test helpers (fakerepo, testdb)
```
Flow: routes → controllers → services → repositories. Register a feature by adding its `RegisterRoutes` to `routes.NewRouter` in `app/app.go` (`RouteRegistrar` is `func(mux *http.ServeMux)`).

## Dependency rules
- A feature may import `shared/response`, `app/errors` and `app/middleware`. It must not import other `app` packages or other features.
- `app/` composes features. Features never import `app/app.go`.

## Catalogue data rules (`data/programming`)
- Path is `<level>/<slug>/` where level is `basic|intermediate|advanced` and matches the concept's `level`; the directory name equals `slug`.
- IDs start with `prog.`; the last segment equals the slug and is unique within a level.
- `concept.json` has exactly the schema fields in `data/programming/README.md`. Unknown fields are errors. `related_concepts` links must be symmetric. `sub_concepts` must match children's `parent_id`.
- After editing catalogue data, run `make validate-catalogue path=data/programming`.

## Test data
- Keep test data and fixtures inside a `testdata/` subfolder of the package under test (for example `catalogue/testdata/`, `tools/testdata/`).
- Do not place fixtures beside source files or at the package root. The exception is a Go module constraint that requires a different location.

## Specs
Larger changes are specified in `.kiro/specs/<feature>/` (requirements.md, design.md, tasks.md). Read the relevant spec before changing that feature.
