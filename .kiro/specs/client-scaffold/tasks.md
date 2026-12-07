# Implementation Plan: Client Scaffold
## Overview
Scaffold `apps/client` in five steps: toolchain, theme, Storybook and components, shell with router and dashboard, then steering, worklog and docs.
## Tasks
- [x] 1. Scaffold Vite, React and TypeScript
  - Create `apps/client` with strict TypeScript, the `@/` alias, the `/api` Dev_Proxy, `.env.example`, ESLint, Prettier, `.gitignore` and the scripts `dev`, `build`, `lint`, `typecheck`, `test`
  - Configure Vitest and Testing Library with one smoke test
  - _Requirements: 1.1, 1.2, 1.3, 1.4, 3.1, 3.2, 3.3, 7.4_
- [x] 2. Theme and app providers
  - Add tokens, `theme.ts`, `GlobalStyle`, the typed `DefaultTheme` and `App.tsx` with the providers
  - Test that the theme exposes the tokens and that a rendered component receives them
  - _Requirements: 4.1, 4.2, 4.3_
- [x] 3. Storybook and first components
  - Add Storybook with a global theme decorator
  - Build `Text` and `Card`, each with a story and a render test
  - _Requirements: 1.5, 5.1, 5.3_
- [x] 4. Shell, router and dashboard
  - Add `layout/shell` with a story, `features/dashboard`, and `app/router.tsx` with a not-found route
  - Test `/` shows "Hello world" inside the Shell and an unknown path shows not-found
  - _Requirements: 2.1, 2.4, 5.2, 6.1, 6.2, 6.3_
- [x] 5. Steering, worklog and docs
  - Add the Boundary_Rule and verify once that a cross-feature import fails lint, then remove it
  - Update `tech.md`, `structure.md` and `product.md`, add D13 and the "Interface" row to `.worklog/README.md`, and add `apps/client/README.md`
  - _Requirements: 2.2, 2.3, 7.1, 7.2, 7.3, 7.5_
