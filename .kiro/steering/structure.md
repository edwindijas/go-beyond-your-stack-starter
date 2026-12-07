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
    ├── client/                 React + Vite frontend (run npm from here)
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

## Client layout (`apps/client/src`)
```
src/
  main.tsx            Entry point
  app/                Composition: App.tsx (providers), router.tsx (composes feature routes), NotFoundPage
  features/<name>/    One folder per feature: pages/, components/, api/, hooks/, <name>.routes.tsx, index.ts
  layout/shell/       App frame (header, <Outlet />)
  components/<Name>/  Reusable UI: <Name>.tsx, .stories.tsx, .test.tsx, index.ts
  theme/              tokens.ts, theme.ts, GlobalStyle.ts, styled.d.ts, index.ts
  test/setup.ts       Vitest setup
```
- A feature exports a `RouteObject[]` from `index.ts`. `app/router.tsx` nests it under the Shell route.
- Add only the subfolders a feature needs (`api/`, `hooks/` and `components/` appear when used).
- Tests and stories sit beside the code. Shared test setup is in `src/test/`.

### `features/auth` layout
```
features/auth/
  api/              HTTP calls to the auth endpoints
  schemas/          Zod schemas for forms and responses
  session/          Session state and provider
  hooks/            React Query hooks (useQuery/useMutation) wrapping api/
  components/       Auth UI (forms, route guards) with .styles.ts, stories and tests
  pages/            Sign-up and sign-in pages
  auth.routes.tsx   Exports the auth `RouteObject[]`
  index.ts          Public API: routes, guards and session hooks
```
- Other features (for example `dashboard`) may import `@/features/auth`, through its `index.ts` only. Never import `@/features/auth/<subpath>`.
- This is the only allowed cross-feature import. The exception lives in `apps/client/eslint.config.js`.

### Client component rules
- **Styles in a separate file.** Every component with styling keeps its `styled-components` definitions in `<Name>.styles.ts` beside `<Name>.tsx`. The component file contains no `styled.*` calls. This applies to `components/`, `features/<name>/components/`, `features/<name>/pages/` and `layout/`.
- **`Styled` prefix.** Every styled component is named with the prefix `Styled` (for example `StyledCard`, `StyledTitle`). Transient props keep the `$` prefix.
- **Named exports only.** Components, pages, hooks and styled components use named exports (`export const Card`, `export { Card }`). Do not use `export default`. Folder `index.ts` files re-export by name. Config files that a tool requires to be default exports (for example `vite.config.ts`, Storybook `meta`) are the only exception.

```
components/Card/
  Card.tsx            export const Card = ...   (imports StyledCard from ./Card.styles)
  Card.styles.ts      export const StyledCard = styled.div`...`
  Card.stories.tsx, Card.test.tsx
  index.ts            export { Card } from './Card';
```

### Client dependency rules (enforced by ESLint `no-restricted-imports`)
| Folder | May import |
|---|---|
| `features/<name>` | `components`, `layout`, `theme`, itself. Never `app` or other features, except `@/features/auth` (public `index.ts` only) |
| `components` | `theme` and itself |
| `layout` | `theme` and itself |
| `theme` | itself |
| `app` | everything |

## Server dependency rules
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
