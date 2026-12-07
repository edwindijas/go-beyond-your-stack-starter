# Implementation Plan: DeepDive Sidebar Shell

## Overview

Work in `apps/client`. Build the layout pieces first (icons, user-menu helpers, NavItem, UserMenu, Sidebar, AppShell), then the page scaffolds, then wire routes and the auth adapter. Tests go in `__tests__/` folders, and stories sit beside components. Run `npm run lint`, `typecheck` and `test` at each checkpoint.

## Tasks

- [x] 1. Add icons and user-menu helpers
  - [x] 1.1 Create inline SVG icons in `src/layout/icons`
    - Add OverviewIcon, SkillsIcon, PathsIcon, AssessmentsIcon, ProgressIcon, ChevronIcon and MenuIcon with one shared size and stroke style, each with `aria-hidden="true"`
    - Keep styles in `Icon.styles.ts` and export by name from `index.ts`
    - _Requirements: 3.3, 3.4, 3.5, 5.4, 11.5_
  - [x] 1.2 Implement `displayName` and `initialsOf` in `src/layout/user-menu/initials.ts`
    - Trim names, fall back to the email when both are empty, take the first code point with `Array.from`, uppercase
    - _Requirements: 5.2, 5.3, 5.5_
  - [x] 1.3 Write property test for name and initials
    - **Property 3: Name and initials derive from the user**
    - **Validates: Requirements 5.2, 5.3**
  - [x] 1.4 Add unit tests for the email fallback and surrogate-pair names
    - _Requirements: 5.5_

- [x] 2. Build NavItem and navigation data
  - [x] 2.1 Create `navigation.ts` with the five typed `navEntries`
    - _Requirements: 3.1, 3.2, 11.4_
  - [x] 2.2 Create `NavItem` with `NavLink` (`end`), `NavItem.styles.ts` and a story
    - Active style from the `isActive` render prop, `aria-current` from `NavLink`, hover and focus-visible styles, theme tokens only
    - _Requirements: 3.3, 3.6, 4.1, 4.2, 4.4, 10.1, 11.6_

- [x] 3. Build UserMenu
  - [x] 3.1 Implement `useDismiss` (outside `pointerdown`, listeners only while open)
    - _Requirements: 6.5_
  - [x] 3.2 Implement `UserMenu`, `UserMenu.styles.ts`, `menuItems.ts` and a story
    - Trigger with avatar, name and chevron, `aria-haspopup`, `aria-expanded`, `aria-controls`
    - Popover above the trigger, `left: 0; right: 0`, `role="menu"` and `role="menuitem"` items
    - Escape closes, refocuses the trigger and stops propagation
    - Item selection closes the popover and calls `onNavigate`
    - Logout item calls `onLogout` and is disabled while `logoutPending`
    - _Requirements: 5.1, 5.4, 5.6, 6.1, 6.2, 6.3, 6.4, 6.6, 6.7, 6.8, 6.9, 6.10, 7.1, 7.5, 10.1_
  - [x] 3.3 Write property test for menu toggle state
    - **Property 4: Menu open state follows trigger activations**
    - **Validates: Requirements 5.6, 6.1, 6.2**
  - [x] 3.4 Write example tests for UserMenu
    - Four items in order and their hrefs, outside press closes, Escape closes and refocuses, each item closes the menu, Logout calls the handler once, Logout disabled while pending
    - _Requirements: 6.3, 6.4, 6.5, 6.6, 6.7, 6.10, 7.1, 7.5_

- [x] 4. Checkpoint: layout building blocks
  - Run `npm run lint`, `npm run typecheck` and `npm test` in `apps/client`. Fix failures or ask the user.

- [x] 5. Build Sidebar and AppShell
  - [x] 5.1 Implement `Sidebar`, `Sidebar.styles.ts` and a story
    - `aside` with Brand_Mark link to `/dashboard`, `nav aria-label="Main"` with five NavItems, UserMenu pinned with `margin-top: auto`, `onNavigate` passed through
    - Surface background, 1px right border, fixed 248px width on desktop
    - _Requirements: 1.2, 1.6, 2.1, 2.2, 3.1, 3.2, 5.1, 10.1, 10.2, 10.3, 10.4_
  - [x] 5.2 Write example tests for Sidebar
    - Brand first, five items in order with hrefs, icons decorative, user menu last, brand link target
    - _Requirements: 2.1, 2.2, 3.1, 3.2, 3.3, 3.5, 5.1_
  - [x] 5.3 Write property test for active navigation
    - **Property 1: Active navigation matches the location exactly**
    - **Validates: Requirements 4.1, 4.2, 4.3**
  - [x] 5.4 Implement `AppShell`, `AppShell.styles.ts` and a story
    - Grid frame, narrow-only top bar and toggle, backdrop when open, Sidebar drawer with transform and `visibility`, `<main><Outlet /></main>` with `min-width: 0` and its own scroll, breakpoint at 1024px, reduced-motion override
    - Drawer open state tied to the pathname, Escape handler at frame level, `aria-expanded` and `aria-controls` on the toggle
    - Export from `src/layout/shell/index.ts` alongside the existing `Shell`
    - _Requirements: 1.1, 1.3, 1.4, 1.7, 9.1, 9.2, 9.3, 9.4, 9.5, 9.6, 9.7, 9.8, 9.9, 9.10, 9.11, 9.12, 10.5, 11.1, 11.2, 11.6_
  - [x] 5.5 Write example tests for AppShell
    - Toggle opens and closes, backdrop only when open and closes on click, Escape closes drawer and refocuses toggle, Escape with menu open closes only the menu, item selection closes drawer, toggle ARIA
    - _Requirements: 9.5, 9.6, 9.7, 9.8, 9.9, 9.11_
  - [x] 5.6 Write property test for drawer closing on navigation
    - **Property 6: Location change closes the drawer**
    - **Validates: Requirements 9.10**
  - [x] 5.7 Add a test that scans the new `*.styles.ts` files for hex color literals
    - _Requirements: 10.1_

- [x] 6. Scaffold pages and feature routes
  - [x] 6.1 Replace `DashboardPage` with the Overview scaffold and update `dashboard.routes.tsx`
    - Remove `LogoutButton` and `RequireAuth` from the dashboard feature, route path `dashboard`, move `DashboardPage.test.tsx` into `pages/__tests__/` and update it
    - _Requirements: 8.1, 8.2, 8.3, 8.4_
  - [x] 6.2 Create the `skills`, `learning-paths`, `assessments` and `progress` features
    - Each has `pages/<Name>Page.tsx`, `<name>.routes.tsx` and `index.ts` exporting `RouteObject[]`, using `Card` and `Text`
    - _Requirements: 8.1, 8.2, 8.3, 8.4_
  - [x] 6.3 Create the `settings` feature with Edit Profile, Edit Skills and Account Settings pages
    - Paths `settings/profile`, `settings/skills`, `settings/account`
    - _Requirements: 8.1, 8.2, 8.3, 8.4_
  - [x] 6.4 Write a table-driven test per feature that renders each page and checks the `h1` and `Hello World!`
    - _Requirements: 8.1, 8.2, 8.3_

- [x] 7. Wire routing and auth
  - [x] 7.1 Create `src/app/AuthenticatedLayout.tsx`
    - Read `useAuth`, build `displayName` and `initialsOf`, render `AppShell`, log out with `signOut` in try/catch then `navigate('/signin', { replace: true })`, render `null` when `user` is null
    - _Requirements: 7.1, 7.2, 7.3, 7.4, 7.6, 11.3_
  - [x] 7.2 Update `src/app/router.tsx`
    - Header `Shell` for `authRoutes` and `*`, index redirect to `/dashboard`, `RequireAuth` wrapping `AuthenticatedLayout` with all eight page routes as children
    - _Requirements: 1.4, 8.5, 8.6, 8.7, 8.8, 8.10_
  - [x] 7.3 Change `RequireGuest` to redirect to `/dashboard` and update its test
    - _Requirements: 8.9_
  - [x] 7.4 Update `router.test.tsx` and move it to `src/app/__tests__/`
    - Cover root redirect, unauthenticated redirect for each of the eight routes, authenticated redirect from `/signin`, no Sidebar on `/signin` and `/signup`, pages render inside `main`
    - _Requirements: 1.4, 8.5, 8.7, 8.8, 8.9, 8.10_
  - [x] 7.5 Write `AuthenticatedLayout` integration tests
    - Logout calls the sign-out request and lands on `/signin`, and still lands on `/signin` when the request fails
    - _Requirements: 7.2, 7.3, 7.4_
  - [x] 7.6 Write property test for sidebar persistence
    - **Property 2: Sidebar stays mounted across navigation**
    - **Validates: Requirements 1.5, 3.6**
  - [x] 7.7 Write property test for unknown paths
    - **Property 5: Unknown paths render not-found**
    - **Validates: Requirements 8.6**

- [x] 8. Final checkpoint
  - Run `npm run lint`, `npm run typecheck` and `npm test`. Confirm `package.json` has no new dependency. Check the shell in Storybook at 375px, 800px and 1280px, including the open menu at 375px.
  - _Requirements: 6.8, 6.9, 9.13, 11.5, 11.8_

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2", "3.1", "6.1", "6.2", "6.3"] },
    { "id": 1, "tasks": ["1.3", "1.4", "2.1", "3.2", "6.4"] },
    { "id": 2, "tasks": ["2.2", "3.3", "3.4"] },
    { "id": 3, "tasks": ["4"] },
    { "id": 4, "tasks": ["5.1"] },
    { "id": 5, "tasks": ["5.2", "5.3", "5.4", "5.7"] },
    { "id": 6, "tasks": ["5.5", "5.6", "7.1", "7.3"] },
    { "id": 7, "tasks": ["7.2"] },
    { "id": 8, "tasks": ["7.4", "7.5", "7.6", "7.7"] },
    { "id": 9, "tasks": ["8"] }
  ]
}
```
