# Design Document

## Overview

This feature gives the signed-in part of the Client a two-pane layout. A fixed-width Sidebar (brand, five navigation links, user menu) sits on the left. The matched page renders in the Content_Area on the right. Below 1024px the Sidebar becomes a drawer opened from a top bar. Eight pages are scaffolded with a heading and `Hello World!`.

Key decisions:

| Decision | Choice | Reason |
|---|---|---|
| Where the sidebar applies | A new `AppShell` for authenticated routes. The existing header `Shell` stays for `/signin`, `/signup` and not-found. | Requirement 8.10. Auth pages keep their current look and tests. |
| Where auth is read | `src/app/AuthenticatedLayout.tsx` calls `useAuth` and `useNavigate`, then passes plain props to `AppShell`. | `src/layout` may only import `theme` and itself (Requirement 11.2). |
| Route guard | One `RequireAuth` route wraps all `AppShell` pages in `app/router.tsx`. `dashboardRoutes` no longer wraps itself. | One guard instead of eight (Requirement 8.8). |
| Responsive behaviour | CSS media queries decide drawer or fixed. React state only stores `drawerOpen`. | No `matchMedia` code, and it works in SSR-free Vite and Storybook. |
| Hiding a closed drawer | `visibility: hidden` on narrow viewports when closed. | Removes the content from the tab order and the accessibility tree (Requirement 9.12) and still allows a slide transition. |
| Icons | Inline SVG components in `src/layout/icons`. | The project has no icon library, and no dependency may be added (Requirement 11.5). |
| Popover position | `position: absolute; bottom: calc(100% + gap); left: 0; right: 0` inside the Sidebar. | Its width equals the trigger width, which is inside the Sidebar, so it cannot overflow the viewport (Requirements 6.8, 6.9). |
| Active state | `NavLink` with `end`, which compares the full pathname. | `/settings/skills` must not activate `/skills`, and `end` also prevents prefix matches (Requirements 4.1 to 4.3). |
| Popover library | Hand-written hook `useDismiss`. | Needs only outside press and Escape. |

## Architecture

```mermaid
flowchart TD
  Router["app/router.tsx"] --> Guest["Shell (header)<br/>/signin /signup *"]
  Router --> Guard["RequireAuth"]
  Guard --> AL["app/AuthenticatedLayout<br/>useAuth, useNavigate"]
  AL --> AS["layout/shell AppShell"]
  AS --> SB["layout/sidebar Sidebar"]
  AS --> TB["TopBar + toggle"]
  AS --> OUT["Outlet (Content_Area)"]
  SB --> BR["Brand_Mark"]
  SB --> NI["NavItem x5"]
  SB --> UM["layout/user-menu UserMenu"]
  OUT --> P["Feature pages: dashboard, skills,<br/>learning-paths, assessments, progress, settings"]
```

Route tree:

```text
/                      index  -> <Navigate to="/dashboard" replace />
/ (Shell, header)      signin, signup (RequireGuest), *  (NotFoundPage)
(RequireAuth)
  AuthenticatedLayout
    /dashboard, /skills, /learning-paths, /assessments, /progress
    /settings/profile, /settings/skills, /settings/account
```

Route order matters: the `*` route lives under the header `Shell`, and the specific authenticated paths are matched first because React Router ranks static paths above splats. An unauthenticated user on an unknown path sees the not-found page, as today.

`RequireGuest` currently redirects to `/`. It will redirect to `/dashboard` directly to avoid a double redirect (Requirement 8.9).

### Folder layout

```text
src/
  app/
    router.tsx                    composes routes
    AuthenticatedLayout.tsx       adapter: auth -> AppShell props
    __tests__/ router.test.tsx, AuthenticatedLayout.test.tsx, router.prop.test.tsx
  layout/
    icons/                        OverviewIcon, SkillsIcon, PathsIcon, AssessmentsIcon,
                                  ProgressIcon, ChevronIcon, MenuIcon  (+ Icon.styles.ts, index.ts)
    shell/                        Shell (existing), AppShell.tsx, AppShell.styles.ts,
                                  AppShell.stories.tsx, index.ts, __tests__/
    sidebar/                      Sidebar.tsx, Sidebar.styles.ts, NavItem.tsx, NavItem.styles.ts,
                                  navigation.ts, stories, index.ts, __tests__/
    user-menu/                    UserMenu.tsx, UserMenu.styles.ts, useDismiss.ts, initials.ts,
                                  menuItems.ts, stories, index.ts, __tests__/
  features/
    dashboard/   pages/DashboardPage.tsx            (Overview scaffold, replaces Hello world card)
    skills/      pages/SkillsPage.tsx, skills.routes.tsx, index.ts
    learning-paths/ pages/LearningPathsPage.tsx, learning-paths.routes.tsx, index.ts
    assessments/ pages/AssessmentsPage.tsx, assessments.routes.tsx, index.ts
    progress/    pages/ProgressPage.tsx, progress.routes.tsx, index.ts
    settings/    pages/EditProfilePage.tsx, EditSkillsPage.tsx, AccountSettingsPage.tsx,
                 settings.routes.tsx, index.ts
```

Each feature exports a `RouteObject[]` from `index.ts`. `app/router.tsx` composes them. Each page has a `*.styles.ts` only if it needs styling; scaffolds reuse `Text` and `Card` from `components`, so most need none.

The existing `DashboardPage.test.tsx` and `router.test.tsx` sit beside their code. They are updated and moved into `__tests__/` as part of this work, as the frontend-tests rule requires for changed code.

## Components and Interfaces

### Navigation data (`layout/sidebar/navigation.ts`)

```ts
import type { ComponentType } from 'react';

export interface NavEntry {
  label: string;
  to: string;
  Icon: ComponentType;
}

export const navEntries: readonly NavEntry[] = [
  { label: 'Overview', to: '/dashboard', Icon: OverviewIcon },
  { label: 'My Skills', to: '/skills', Icon: SkillsIcon },
  { label: 'Learning Paths', to: '/learning-paths', Icon: PathsIcon },
  { label: 'Assessments', to: '/assessments', Icon: AssessmentsIcon },
  { label: 'Progress', to: '/progress', Icon: ProgressIcon },
];
```

### `NavItem`

```ts
interface NavItemProps { label: string; to: string; Icon: ComponentType; onNavigate?: () => void }
```

Renders `<StyledNavLink to end>` containing `<Icon />` (SVG with `aria-hidden="true"`) and a label span. `NavLink` sets `aria-current="page"` and the active class. Styling reads the active state through the render-prop `className`/`$active` pattern: the component uses `NavLink`'s `children` function (`({ isActive }) => ...`) to pass a transient `$active` prop to a styled inner element, so styled-components does not receive the `NavLink` class API directly.

### `Sidebar`

```ts
interface SidebarProps {
  user: { name: string; initials: string };
  onLogout: () => void;
  logoutPending?: boolean;
  onNavigate?: () => void;   // called after any link is selected
}
```

Renders an `<aside>` with: the Brand_Mark as a `Link` to `/dashboard`, a `<nav aria-label="Main">` with a `<ul>` of `NavItem`s, and `UserMenu` pinned to the bottom with `margin-top: auto`.

### `UserMenu`

```ts
interface UserMenuProps {
  name: string;
  initials: string;
  onLogout: () => void;
  logoutPending?: boolean;
  onNavigate?: () => void;
}
```

Behaviour:

- Local state `open: boolean`. The trigger toggles it.
- `useDismiss(ref, open, close)` registers a `pointerdown` listener on `document` that closes when the target is outside `ref.current`, and an `Escape` handler (see below). Listeners are registered only while `open` is true and removed on cleanup.
- The container `onKeyDown` handles `Escape`: close, focus the trigger, and call `event.stopPropagation()` so the AppShell does not also close the drawer (Requirement 9.8).
- Link items (`menuItems.ts`: Edit Profile, Edit Skills, Account Settings) are `Link`s with `role="menuitem"`. Selecting one calls `close()` and `onNavigate?.()`.
- The Logout item is a `button role="menuitem"` with `disabled={logoutPending}`. Selecting it calls `close()`, `onNavigate?.()` and `onLogout()`.
- Arrow-key movement between items is not in scope. All items are reachable with Tab.

The trigger has `aria-haspopup="menu"`, `aria-expanded={open}` and `aria-controls` pointing at the popover id (from `useId`).

### `initials.ts`

```ts
export function displayName(first: string, last: string, email: string): string;
export function initialsOf(first: string, last: string, email: string): string;
```

Rules: trim both names. If both are empty, the name is the email and the initials are the email's first character. Otherwise the name is `first + ' ' + last` with empty parts omitted, and the initials are the first code point of each non-empty part. All initials are uppercased with `toUpperCase()`. The first code point is taken with `Array.from(s)[0]` so surrogate pairs are not split.

### `AppShell`

```ts
interface AppShellProps {
  user: { name: string; initials: string };
  onLogout: () => void;
  logoutPending?: boolean;
}
```

Renders `StyledFrame` (grid: `248px 1fr` on desktop), the `Sidebar`, a narrow-only `StyledTopBar` with the toggle button and Brand_Mark, a `StyledBackdrop` rendered only when `drawerOpen`, and `<StyledContent as="main"><Outlet /></StyledContent>`.

State and effects:

- `drawerOpen` (boolean, default false).
- `useLocation()` pathname change closes the drawer. This is done by storing the pathname when the drawer opened and deriving `open = drawerOpen && openedAt === pathname`, which avoids an effect that sets state.
- Frame-level `onKeyDown`: on `Escape` while `drawerOpen`, close and focus the toggle button. The UserMenu stops propagation of its own Escape, so this only runs when the menu is closed.
- `Sidebar` gets `onNavigate={closeDrawer}`.
- The toggle has `aria-label="Open navigation"` (or `"Close navigation"` when open), `aria-expanded={drawerOpen}` and `aria-controls` for the Sidebar id.

CSS breakpoints (media queries in `AppShell.styles.ts`):

| Viewport | Sidebar | Top bar | Backdrop |
|---|---|---|---|
| ≥ 1024px | static, 248px | `display: none` | never shown |
| < 1024px | `position: fixed`, width `min(248px, 85vw)`, `transform: translateX(-100%)` and `visibility: hidden` when closed | visible | shown when open |

The 768px boundary between tablet and mobile does not change behaviour. Both use the drawer, so one media query at 1024px satisfies Requirements 9.1 and 9.2. Transitions are removed under `@media (prefers-reduced-motion: reduce)`.

The Content_Area uses `min-width: 0` so wide children cannot push the grid, and `overflow-y: auto` with the frame at `height: 100dvh`, so the Sidebar stays in view while content scrolls.

### `AuthenticatedLayout` (`src/app`)

```tsx
export function AuthenticatedLayout() {
  const { user, signOut, signOutPending } = useAuth();
  const navigate = useNavigate();
  const onLogout = async () => {
    try { await signOut(); } catch { /* session is cleared locally either way */ }
    void navigate('/signin', { replace: true });
  };
  return (
    <AppShell
      user={{ name: displayName(...), initials: initialsOf(...) }}
      onLogout={() => void onLogout()}
      logoutPending={signOutPending}
    />
  );
}
```

`displayName` and `initialsOf` are exported from `@/layout/user-menu`. `RequireAuth` guarantees `user` is non-null before this renders. If `user` is `null` for a render (for example right after sign-out clears the cache), the component renders `null`.

The existing `LogoutButton` logic is the model for the logout flow. It is not reused directly because it renders its own button.

### Page scaffolds

```tsx
export function SkillsPage() {
  return (
    <Card>
      <Text variant="heading" as="h1">My Skills</Text>
      <Text as="p">Hello World!</Text>
    </Card>
  );
}
```

Each of the eight pages follows this shape with its own title. `DashboardPage` drops `LogoutButton` and its `StyledActions`, since logout now lives in the User_Menu.

## Data Models

No server or storage changes. In-memory types only:

```ts
type NavEntry = { label: string; to: string; Icon: ComponentType };
type MenuLink = { label: string; to: string };           // Edit Profile, Edit Skills, Account Settings
type ShellUser = { name: string; initials: string };
```

`SafeUser` fields used: `first_name`, `last_name`, `email`.

## Error Handling

| Situation | Behaviour |
|---|---|
| `signOut` rejects | Caught. The Client still navigates to `/signin` (Requirement 7.4). `useAuth` already clears the session in `onSettled`. |
| User has empty first and last name | Email is shown with its first character as initials (Requirement 5.5). |
| Unknown path | Existing `NotFoundPage`. |
| Session ends while on a shell page | `RequireAuth` redirects to `/signin`. |
| Logout pending | Logout item disabled, which prevents double submission. |

## Testing Strategy

Property-based tests use `fast-check`, with at least 100 runs each (`{ numRuns: 100 }`), in `*.prop.test.tsx` files inside `__tests__/`. Example, integration and smoke tests use Vitest and Testing Library. Each property test carries a comment `Feature: deepdive-sidebar-shell, Property N: <title>`.

| Area | Strategy |
|---|---|
| Layout, widths, colors, scrolling, reduced motion, tablet/mobile visibility (1.1 to 1.3, 1.7, 9.1 to 9.4, 9.12, 10.2, 10.3, 10.5, 6.8, 6.9) | jsdom has no layout engine. Verified in Storybook at 375px, 800px and 1280px, and by a manual browser check. |
| Drawer logic, backdrop, Escape, toggle ARIA (9.5 to 9.11) | Example tests on `AppShell` inside a `MemoryRouter`. |
| Menu behaviour (5.1, 5.4, 5.6, 6.x, 7.x) | Example tests on `UserMenu` with `userEvent`. Logout rejection is an edge case test. |
| Route table and guards (8.x) | Integration tests on `routes` with `createMemoryRouter`, `AuthProvider` and a stubbed `fetch`, as in the existing `router.test.tsx`. |
| Theme-token use (10.1) | ESLint already bans hard-coded colors outside `src/theme`. Add one test that scans the new `*.styles.ts` files for `#` hex literals. |
| Import boundary and dependencies (11.2, 11.5, 11.8) | ESLint `no-restricted-imports`, a `package.json` diff review, and `npm run lint`, `typecheck`, `test`. |
| Reusable components | A `*.stories.tsx` beside `Sidebar`, `UserMenu`, `NavItem` and `AppShell`. |

## Correctness Properties

*A property is a statement that should hold for all valid inputs. Each one below maps to one property-based test.*

### Property 1: Active navigation matches the location exactly

*For any* pathname `p`, rendering the Sidebar at `p` SHALL mark a Nav_Item with `aria-current="page"` if and only if its route equals `p`, so exactly one Nav_Item is active when `p` is one of the five routes and none is active otherwise.

**Validates: Requirements 4.1, 4.2, 4.3**

### Property 2: Sidebar stays mounted across navigation

*For any* two routes `a` and `b` chosen from the eight scaffold routes, navigating from `a` to `b` SHALL keep the same Sidebar DOM node mounted and SHALL show the title of `b` in the Content_Area.

**Validates: Requirements 1.5, 3.6**

### Property 3: Name and initials derive from the user

*For any* first name and last name made of non-empty, non-whitespace text, the displayed name SHALL equal the first name, one space and the last name, and the initials SHALL equal the uppercased first code point of the first name followed by the uppercased first code point of the last name.

**Validates: Requirements 5.2, 5.3**

### Property 4: Menu open state follows trigger activations

*For any* sequence of `n` Menu_Trigger activations starting from a closed Menu_Popover, the Menu_Popover SHALL be open if and only if `n` is odd, and `aria-expanded` on the Menu_Trigger SHALL equal that open state after every activation.

**Validates: Requirements 5.6, 6.1, 6.2**

### Property 5: Unknown paths render not-found

*For any* path whose first segment is not one of the registered route segments, rendering the router at that path SHALL show the not-found page and no Page_Scaffold.

**Validates: Requirements 8.6**

### Property 6: Location change closes the drawer

*For any* scaffold route `r`, after the Nav_Drawer is opened and the location changes to `r`, the Nav_Drawer SHALL be closed and the toggle button's `aria-expanded` SHALL be `false`.

**Validates: Requirements 9.10**

### Criteria without a property

Requirements 1.4, 1.6, 2.x, 3.1 to 3.3, 3.5, 5.1, 5.4, 5.5, 6.3 to 6.7, 6.10, 7.x, 8.1 to 8.5, 8.7 to 8.10, 9.5 to 9.9, 9.11 and 11.x are fixed-input behaviour and are covered by the example, edge-case, integration and smoke tests above. Requirements 1.1 to 1.3, 1.7, 3.4, 4.4, 6.8, 6.9, 9.1 to 9.4, 9.12, 9.13, 10.x are visual or layout rules covered by Storybook and manual checks.
