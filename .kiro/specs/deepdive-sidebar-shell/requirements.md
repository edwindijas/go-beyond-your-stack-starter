# Requirements Document

## Introduction

DeepDive is the product name for the learning application in `apps/client`. This feature replaces the current header-only Shell with a two-pane application layout: a persistent Sidebar on the left and the Content_Area on the right. The Sidebar holds the DeepDive brand mark, five navigation items and a User_Menu at the bottom. Eight pages are scaffolded, each showing a heading and `Hello World!`. No learning functionality is built.

The client already has React 19, `react-router` (data router), `styled-components`, an auth feature (`useAuth`, `RequireAuth`, `LogoutButton`) and no icon library. This feature reuses them. Icons are small inline SVG components, so no dependency is added.

Constraints taken from the project rules:

- Layout code in `src/layout` may import only `theme` and itself. It therefore receives the user and the logout action through props, and `src/app` composes it with `@/features/auth`.
- Styled components live in `*.styles.ts` with a `Styled` prefix. Exports are named.
- Tests live in `__tests__/` folders. Stories stay beside the component.

## Glossary

- **App_Shell**: The layout component that renders the Sidebar and the Content_Area side by side and renders the matched child route in the Content_Area.
- **Sidebar**: The left pane containing the Brand_Mark, the Nav_Items and the User_Menu.
- **Content_Area**: The right pane that renders the matched page.
- **Brand_Mark**: The text "DeepDive" shown at the top of the Sidebar.
- **Nav_Item**: A link in the Sidebar's main navigation, made of an icon and a label.
- **User_Menu**: The profile trigger at the bottom of the Sidebar and the dropdown that it opens.
- **Menu_Trigger**: The button inside the User_Menu that shows the avatar, name and dropdown indicator.
- **Menu_Popover**: The dropdown panel opened by the Menu_Trigger.
- **Current_User**: The authenticated user returned by `useAuth`.
- **Page_Scaffold**: A page component that renders a heading and the text `Hello World!` and nothing else.
- **Nav_Drawer**: The Sidebar presented as an overlay panel that can be opened and closed on narrow viewports.
- **Desktop_Viewport**: A viewport at least 1024px wide.
- **Tablet_Viewport**: A viewport from 768px up to 1023px wide.
- **Mobile_Viewport**: A viewport narrower than 768px.
- **Client**: The React application in `apps/client`.

## Requirements

### Requirement 1: Two-pane application layout

**User Story:** As a signed-in user, I want a persistent sidebar next to the page content, so that I can move between pages without the layout changing.

#### Acceptance Criteria

1. WHILE the viewport is a Desktop_Viewport, THE App_Shell SHALL render the Sidebar and the Content_Area side by side.
2. WHILE the viewport is a Desktop_Viewport, THE Sidebar SHALL have a fixed width of 248px.
3. WHILE the viewport is a Desktop_Viewport, THE Content_Area SHALL occupy all width not used by the Sidebar.
4. THE App_Shell SHALL render every matched page inside the Content_Area and nowhere else.
5. WHEN the user navigates between two pages that use the App_Shell, THE Client SHALL keep the same Sidebar element mounted.
6. THE Sidebar SHALL contain only the Brand_Mark, the Nav_Items and the User_Menu.
7. WHEN the Content_Area content is taller than the viewport, THE Content_Area SHALL scroll while the Sidebar stays in view.

### Requirement 2: Brand mark

**User Story:** As a user, I want to see the DeepDive name at the top of the sidebar, so that I know which product I am using.

#### Acceptance Criteria

1. THE Sidebar SHALL display the Brand_Mark at its top, above the Nav_Items.
2. WHEN the user activates the Brand_Mark, THE Client SHALL navigate to `/dashboard`.

### Requirement 3: Main navigation

**User Story:** As a user, I want links to the main areas of the app, so that I can reach each one with one click.

#### Acceptance Criteria

1. THE Sidebar SHALL display exactly five Nav_Items in this order: Overview, My Skills, Learning Paths, Assessments, Progress.
2. THE Sidebar SHALL link the Nav_Items to `/dashboard`, `/skills`, `/learning-paths`, `/assessments` and `/progress` respectively.
3. THE Sidebar SHALL display an icon before the label of each Nav_Item.
4. THE Sidebar SHALL draw all Nav_Item icons from one set of inline SVG components that share size and stroke style.
5. THE Sidebar SHALL mark each Nav_Item icon as decorative to assistive technology.
6. WHEN the user activates a Nav_Item, THE Client SHALL render the matching page in the Content_Area without a full page reload.

### Requirement 4: Active navigation state

**User Story:** As a user, I want the current section highlighted, so that I know where I am.

#### Acceptance Criteria

1. WHILE the current location equals a Nav_Item route, THE Sidebar SHALL show that Nav_Item in an active style and set `aria-current="page"` on it.
2. WHILE the current location equals a Nav_Item route, THE Sidebar SHALL show every other Nav_Item without the active style and without `aria-current`.
3. WHILE the current location is outside the five Nav_Item routes, THE Sidebar SHALL show no Nav_Item as active.
4. WHEN the pointer hovers over a Nav_Item or the Nav_Item receives keyboard focus, THE Sidebar SHALL show a visible hover or focus style on it.

### Requirement 5: User profile trigger

**User Story:** As a user, I want my name and avatar at the bottom of the sidebar, so that I can see who is signed in and open account actions.

#### Acceptance Criteria

1. THE User_Menu SHALL render the Menu_Trigger at the bottom of the Sidebar.
2. WHEN the Current_User is available, THE Menu_Trigger SHALL display the Current_User's first name and last name joined by a space.
3. WHEN the Current_User is available, THE Menu_Trigger SHALL display the uppercase first letter of the first name followed by the uppercase first letter of the last name as the avatar initials.
4. THE Menu_Trigger SHALL display a dropdown indicator.
5. IF the Current_User first name and last name are both empty, THEN THE Menu_Trigger SHALL display the Current_User's email as the name and the uppercase first letter of the email as the initials.
6. THE Menu_Trigger SHALL be a `button` element with `aria-haspopup="menu"` and an `aria-expanded` value that matches whether the Menu_Popover is open.

### Requirement 6: User menu dropdown

**User Story:** As a user, I want a menu under my profile, so that I can edit my profile, skills and account, or log out.

#### Acceptance Criteria

1. WHEN the user activates the Menu_Trigger while the Menu_Popover is closed, THE User_Menu SHALL open the Menu_Popover.
2. WHEN the user activates the Menu_Trigger while the Menu_Popover is open, THE User_Menu SHALL close the Menu_Popover.
3. THE Menu_Popover SHALL contain four items in this order: Edit Profile, Edit Skills, Account Settings, Logout.
4. THE Menu_Popover SHALL link Edit Profile, Edit Skills and Account Settings to `/settings/profile`, `/settings/skills` and `/settings/account` respectively.
5. WHEN the user presses a pointer button outside the User_Menu, THE User_Menu SHALL close the Menu_Popover.
6. WHEN the user presses the Escape key while the Menu_Popover is open, THE User_Menu SHALL close the Menu_Popover and return focus to the Menu_Trigger.
7. WHEN the user selects a Menu_Popover item, THE User_Menu SHALL close the Menu_Popover.
8. WHEN the Menu_Popover opens, THE User_Menu SHALL place it above the Menu_Trigger, aligned to the Menu_Trigger's left edge and no wider than the Sidebar.
9. WHILE the Menu_Popover is open, THE User_Menu SHALL keep the Menu_Popover fully inside the viewport on every viewport width.
10. THE Menu_Popover SHALL use `role="menu"` and its items SHALL use `role="menuitem"`.

### Requirement 7: Logout

**User Story:** As a user, I want to log out from the profile menu, so that I can end my session.

#### Acceptance Criteria

1. WHEN the user selects Logout, THE User_Menu SHALL call the logout action that the App_Shell composition passes to it.
2. THE Client SHALL pass the existing `useAuth().signOut` function as the logout action.
3. WHEN the logout action finishes, THE Client SHALL navigate to `/signin` with history replacement.
4. IF the logout action rejects, THEN THE Client SHALL still navigate to `/signin` with history replacement.
5. WHILE a logout is in progress, THE User_Menu SHALL disable the Logout item.
6. THE Client SHALL NOT add a new authentication flow, token storage or API call for logout.

### Requirement 8: Page scaffolds and routes

**User Story:** As a user, I want every sidebar and menu destination to exist, so that no link leads to a missing page.

#### Acceptance Criteria

1. THE Client SHALL provide one Page_Scaffold for each route in this list: `/dashboard` (Overview), `/skills` (My Skills), `/learning-paths` (Learning Paths), `/assessments` (Assessments), `/progress` (Progress), `/settings/profile` (Edit Profile), `/settings/skills` (Edit Skills), `/settings/account` (Account Settings).
2. WHEN a Page_Scaffold renders, THE Page_Scaffold SHALL show the page title from the list in Requirement 8.1 as a level-one heading.
3. WHEN a Page_Scaffold renders, THE Page_Scaffold SHALL show the text `Hello World!`.
4. THE Page_Scaffold SHALL NOT contain forms, data fetching or business logic.
5. THE Client SHALL render each Page_Scaffold as a child route of the App_Shell.
6. WHEN the user navigates to a path that matches no route, THE Client SHALL render the existing not-found page.
7. WHEN the user navigates to `/`, THE Client SHALL redirect to `/dashboard` with history replacement.
8. WHEN a user without a session navigates to any of the eight Page_Scaffold routes, THE Client SHALL redirect to `/signin`.
9. WHEN a user with a session navigates to `/signin` or `/signup`, THE Client SHALL redirect to `/dashboard`.
10. THE Client SHALL NOT render the Sidebar on `/signin` or `/signup`.

### Requirement 9: Responsive behaviour

**User Story:** As a user on a smaller screen, I want the navigation to stay reachable without taking over the page, so that I can use DeepDive on any device.

#### Acceptance Criteria

1. WHILE the viewport is a Tablet_Viewport, THE Sidebar SHALL be presented as a Nav_Drawer that is closed by default.
2. WHILE the viewport is a Mobile_Viewport, THE Sidebar SHALL be presented as a Nav_Drawer that is closed by default.
3. WHILE the viewport is a Tablet_Viewport or a Mobile_Viewport, THE App_Shell SHALL display a top bar with a toggle button and the Brand_Mark.
4. WHILE the viewport is a Desktop_Viewport, THE App_Shell SHALL NOT display the toggle button.
5. WHEN the user activates the toggle button while the Nav_Drawer is closed, THE App_Shell SHALL open the Nav_Drawer.
6. WHILE the Nav_Drawer is open, THE App_Shell SHALL display a backdrop over the Content_Area.
7. WHEN the user activates the backdrop, THE App_Shell SHALL close the Nav_Drawer.
8. WHEN the user presses the Escape key while the Nav_Drawer is open and the Menu_Popover is closed, THE App_Shell SHALL close the Nav_Drawer and return focus to the toggle button.
9. WHEN the user selects a Nav_Item or a Menu_Popover item while the Nav_Drawer is open, THE App_Shell SHALL close the Nav_Drawer.
10. WHEN the location changes, THE App_Shell SHALL close the Nav_Drawer.
11. THE toggle button SHALL have an accessible name and an `aria-expanded` value that matches whether the Nav_Drawer is open.
12. WHILE the Nav_Drawer is closed, THE App_Shell SHALL hide the Sidebar content from assistive technology and keyboard focus.
13. THE User_Menu SHALL open, close and navigate as specified in Requirement 6 on Desktop_Viewport, Tablet_Viewport and Mobile_Viewport.

### Requirement 10: Visual design

**User Story:** As a user, I want a clean, quiet sidebar, so that my attention stays on the page content.

#### Acceptance Criteria

1. THE Sidebar SHALL use only colors, spacing and fonts from the theme tokens.
2. THE Sidebar SHALL separate itself from the Content_Area with a 1px border using the theme border color.
3. THE Sidebar SHALL use the theme `surface` color as its background and the theme `background` color for the Content_Area.
4. THE Sidebar SHALL NOT display dashboard widgets, page-specific content or navigation groups.
5. WHERE the user has enabled reduced motion, THE Sidebar SHALL NOT animate the Nav_Drawer transition.

### Requirement 11: Architecture and conventions

**User Story:** As a maintainer, I want the shell to follow the project's structure rules, so that the codebase stays consistent.

#### Acceptance Criteria

1. THE Client SHALL implement the App_Shell, Sidebar, Nav_Item and User_Menu as separate reusable components under `src/layout`.
2. THE Client SHALL keep `src/layout` free of imports from `@/features` and `@/app`.
3. THE Client SHALL compose the Current_User and the logout action into the App_Shell in `src/app`, using only the public `@/features/auth` API.
4. THE Client SHALL define the navigation items and menu items as typed data lists that components render by mapping.
5. THE Client SHALL NOT add a runtime dependency.
6. THE Client SHALL keep each component's styled definitions in a `<Name>.styles.ts` file with `Styled`-prefixed names.
7. THE Client SHALL provide a story for each reusable layout component and a test in the matching `__tests__/` folder for each new or changed component, hook, page and route.
8. WHEN the implementation is complete, THE Client SHALL pass `npm run lint`, `npm run typecheck` and `npm test`.
