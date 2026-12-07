# Client

React frontend for "Go beyond your stack". Stack: Vite, React, TypeScript, styled-components, react-router, Storybook, Vitest, ESLint, Prettier.

## Setup

```
cd apps/client
npm install
npm run dev
```

The dev server runs on http://localhost:5173 and proxies `/api` to the Go server at `http://localhost:8080` (`make run` in `apps/server`). To use another API URL, set `VITE_API_BASE_URL` (see `.env.example`). Do not put secrets in client env files.

## Commands

| Command                   | Purpose                                                 |
| ------------------------- | ------------------------------------------------------- |
| `npm run dev`             | Dev server                                              |
| `npm run build`           | Typecheck and build to `dist/`                          |
| `npm run lint`            | ESLint (including import boundaries) and Prettier check |
| `npm run typecheck`       | TypeScript check                                        |
| `npm test`                | Vitest, single run                                      |
| `npm run storybook`       | Storybook on http://localhost:6006                      |
| `npm run build-storybook` | Static Storybook build                                  |

## Structure

```
src/
  app/          Providers and router. Composes feature routes
  features/     One folder per feature (dashboard)
  layout/shell/ App frame
  components/   Reusable UI with stories
  theme/        Tokens, theme, global style
```

Import rules (checked by `npm run lint`): features import `components`, `layout` and `theme`, never `app` or other features. `components` and `layout` import only `theme`. Use the `@/` alias across folders and relative paths inside a folder.
