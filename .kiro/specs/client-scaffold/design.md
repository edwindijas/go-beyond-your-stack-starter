# Design Document
## Overview
The Client_App is a Vite + React + TypeScript single-page app. Structure mirrors the backend: `app/` composes features, `features/<name>` holds one area, and shared UI lives in `components`, `layout` and `theme`. Routing uses react-router's data router. The Dev_Proxy forwards `/api` to the Go server, so the server needs no CORS code.
## Architecture
```mermaid
graph TD
  main.tsx --> App
  App --> ThemeProvider
  App --> RouterProvider
  RouterProvider --> Shell
  Shell --> Outlet
  Outlet --> DashboardPage
  DashboardPage --> Text
  DashboardPage --> Card
  Shell --> theme
  Text --> theme
  Card --> theme
```
## Layout
```
apps/client/
├── package.json, tsconfig*.json, vite.config.ts, eslint.config.js, .prettierrc, index.html, .env.example, README.md, .gitignore
├── .storybook/{main.ts,preview.tsx}
└── src/
    ├── main.tsx
    ├── app/{App.tsx, router.tsx}
    ├── theme/{tokens.ts, theme.ts, GlobalStyle.ts, styled.d.ts, index.ts}
    ├── layout/shell/{Shell.tsx, Shell.stories.tsx, Shell.test.tsx, index.ts}
    ├── components/{Text,Card}/{X.tsx, X.stories.tsx, X.test.tsx, index.ts}
    ├── features/dashboard/{pages/DashboardPage.tsx, DashboardPage.test.tsx, dashboard.routes.tsx, index.ts}
    └── test/setup.ts
```
## Components and interfaces
- `theme/tokens.ts` exports the color, spacing and font tokens. `theme/theme.ts` exports `theme` built from them. `styled.d.ts` declares `DefaultTheme extends typeof theme`.
- `components/Text` takes `variant` (`heading | body | muted`) and an `as` prop. `components/Card` is a bordered surface.
- `layout/shell/Shell` renders a header with the app name and a `main` with `<Outlet />`.
- `features/dashboard/dashboard.routes.tsx` exports `dashboardRoutes: RouteObject[]` with an index route for `DashboardPage`.
- `app/router.tsx` exports `routes` (Shell element, dashboard routes as children, `*` not-found) and `createAppRouter()`, which wraps `createBrowserRouter(routes)`. Tests call `createMemoryRouter(routes, { initialEntries })`.
## Dependency rules (enforced by Boundary_Rule)
| Folder | May import |
|---|---|
| `features/<name>` | `components`, `theme`, `layout`, itself |
| `components` | `theme`, itself |
| `layout` | `theme`, itself |
| `theme` | itself |
| `app` | everything |
## Configuration
- Vite: `@vitejs/plugin-react`, alias `@` to `src`, `server.proxy['/api']` to `http://localhost:8080`, Vitest config with `jsdom` and `src/test/setup.ts`.
- Storybook: `@storybook/react-vite`, `preview.tsx` decorator wraps stories in `ThemeProvider` and `GlobalStyle`, and in a `MemoryRouter` for stories that need routing.
## Testing strategy
Vitest and Testing Library render tests for the theme, `Text`, `Card`, `Shell` and the router (`/` and an unknown path). A one-off check shows the Boundary_Rule rejecting a cross-feature import.
## Error handling
Unknown routes render a not-found page. There is no API usage yet.
