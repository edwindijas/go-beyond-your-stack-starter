# Requirements Document
## Introduction
`apps/client` is empty. This feature adds a React frontend scaffold that mirrors the backend's feature-based structure: a theme, a shell layout, reusable Storybook components and one `dashboard` feature that shows "Hello world". None of the five product capabilities is implemented here.

The hackathon rule "no client code or client data" concerns data that belongs to clients, not frontend code. The steering documents are reworded to say so.
## Glossary
- **Client_App**: The frontend in `apps/client`.
- **Src_Root**: `apps/client/src`, mapped to the `@/` import alias.
- **Feature**: A folder under `src/features/<name>`.
- **Shell**: The layout component in `src/layout/shell` with a header and a main area that renders the matched child route through `<Outlet />`.
- **Theme**: The styled-components theme built from the Theme_Tokens in `src/theme`.
- **Theme_Tokens**: background `#ffffff`, surface `#f5f5f5`, border `#e5e5e5`, mutedText `#737373`, text `#0a0a0a`, inverse `#000000`, a 4px spacing scale and a system font stack.
- **Dev_Proxy**: The Vite `server.proxy` entry that forwards `/api` to `http://localhost:8080`.
- **Boundary_Rule**: The ESLint `no-restricted-imports` configuration that enforces the dependency rules.
- **Steering_Docs**: `.kiro/steering/tech.md`, `structure.md` and `product.md`.
## Requirements
### Requirement 1: Toolchain
**User Story:** As a developer, I want a typed, linted and tested Vite project, so that I can build features with fast feedback.
#### Acceptance Criteria
1. THE Client_App SHALL use React, TypeScript in strict mode, Vite, styled-components, react-router, Storybook, Vitest, Testing Library, ESLint, Prettier and npm.
2. THE Client_App SHALL define the npm scripts `dev`, `build`, `lint`, `typecheck`, `test`, `storybook` and `build-storybook`.
3. THE Client_App SHALL resolve the `@/` alias to Src_Root in `tsconfig`, Vite and Vitest.
4. WHEN `npm run lint`, `npm run typecheck`, `npm run test` and `npm run build` run in `apps/client`, THEY SHALL all exit with status 0.
5. WHEN `npm run build-storybook` runs in `apps/client`, THE command SHALL exit with status 0.
### Requirement 2: Folder structure and dependency rules
**User Story:** As a developer, I want the client to follow the backend's feature-based layout, so that the codebase is predictable.
#### Acceptance Criteria
1. THE Client_App SHALL contain the folders `app`, `features`, `layout/shell`, `components` and `theme` under Src_Root.
2. THE Boundary_Rule SHALL reject an import in a Feature of another Feature or of `app`.
3. THE Boundary_Rule SHALL reject an import in `components` or `layout` of anything other than `theme` and the same folder tree.
4. THE `app` folder SHALL compose the routes exported by each Feature.
### Requirement 3: API access in development
**User Story:** As a developer, I want the client to reach the Go server without CORS changes, so that the backend stays unchanged.
#### Acceptance Criteria
1. THE Dev_Proxy SHALL forward requests whose path starts with `/api` to `http://localhost:8080`.
2. THE Client_App SHALL document the optional `VITE_API_BASE_URL` variable in `.env.example` and SHALL NOT put secrets in it.
3. THE feature SHALL NOT change any Go code.
### Requirement 4: Theme
**User Story:** As a developer, I want a typed monochrome theme, so that a later design pass changes tokens and not components.
#### Acceptance Criteria
1. THE Theme SHALL expose the Theme_Tokens and be light only.
2. THE Client_App SHALL type styled-components' `DefaultTheme` as the Theme.
3. THE Client_App SHALL apply a `GlobalStyle` that sets the font, text color and background from the Theme.
### Requirement 5: Reusable components and Storybook
**User Story:** As a developer, I want reusable components documented in Storybook, so that I can build screens from them.
#### Acceptance Criteria
1. THE Client_App SHALL provide `Text` (with variants) and `Card` in `src/components`, each with a story and a render test.
2. THE Client_App SHALL provide a story for Shell.
3. THE Storybook configuration SHALL use the Vite builder and wrap every story in the Theme provider and `GlobalStyle`.
### Requirement 6: Routing and dashboard
**User Story:** As a user, I want the root page to show a dashboard, so that I can see the app is running.
#### Acceptance Criteria
1. WHEN a user opens `/`, THE Client_App SHALL render the Shell and, inside it, the dashboard page showing the text "Hello world".
2. WHEN a user opens a path that matches no route, THE Client_App SHALL render a not-found page.
3. THE dashboard Feature SHALL export its routes as a `RouteObject[]`, and `app/router.tsx` SHALL nest them under the Shell route using `createBrowserRouter`.
### Requirement 7: Steering, worklog and repository hygiene
**User Story:** As a maintainer, I want the docs to match the code, so that future work follows the same rules.
#### Acceptance Criteria
1. THE Steering_Docs SHALL describe the client stack, commands, layout and dependency rules.
2. THE `product.md` SHALL no longer say "No client code" or that `apps/client` is empty, and SHALL state the rule as "No client data".
3. THE `.worklog/README.md` SHALL contain decision D13 for the frontend stack and structure, and its "Interface" row SHALL mention the web UI.
4. THE `.gitignore` of the client SHALL list `node_modules`, `dist`, `storybook-static` and `.env`.
5. THE `apps/client/README.md` SHALL describe setup and commands.
