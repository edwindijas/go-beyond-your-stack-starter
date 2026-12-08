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

## Skill Gap page

Route `/skill-gap` (sidebar item "Skill Gap", signed-in users only). The feature is `src/features/skill-gap`.

- Pick a target skill in the selector. The choice is stored in the URL as `?target=<skill id>`, so a link or reload keeps it. Without a target, the page asks you to choose one.
- It calls `GET /api/v1/learning-paths/gap-analysis?target_skill_id=<id>` and validates the response with Zod. The query always refetches on mount, so changes made on the skills pages show up.
- Summary cards show the total and the New, Adapt and fill gaps and Applicable knowledge counts, plus the New count per level.
- Concepts are grouped in Basic, Intermediate and Advanced sections. Each section is a button that expands and collapses on its own. Only the first level that has something to learn or adapt starts open.
- Inside a section, concepts that are not Applicable knowledge come first. The server order is kept inside each group.
- Each concept shows its name, description, a status badge (label and glyph, not colour alone), the explanation, the source skill with its similarity, and the parent concept's name.
- The page has loading, error (with retry), empty and no-target states.

Import rules (checked by `npm run lint`): features import `components`, `layout` and `theme`, never `app` or other features. `components` and `layout` import only `theme`. Use the `@/` alias across folders and relative paths inside a folder.
