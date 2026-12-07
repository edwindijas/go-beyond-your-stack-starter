# Requirements Document

## Introduction

This feature adds authentication to the React client in `apps/client/src/features/auth`: an auth hook, the API calls it needs, a sign-in page, a sign-up page, route guards, and a logout button on the dashboard. It also makes a small backend change so the access token travels in an HTTP-only cookie instead of being stored by the client.

Facts taken from the existing code base:

- The Go backend already serves `POST /api/v1/auth/signup`, `signin`, `refresh`, `signout`, `forgot-password`, `reset-password` and `GET /api/v1/auth/me`. Every response uses the Envelope (`success`, `message`, `data`).
- Signup, signin and refresh currently return `user`, `access_token`, `refresh_token` and their expiry times in `data`. Protected routes read `Authorization: Bearer <token>`.
- Signup accepts `first_name`, `last_name`, optional `username`, `email`, `password`. Signin accepts `email`, `password`. Signout accepts `refresh_token` or `all`.
- The client has no data-fetching library and no validation library. Dev requests to `/api` are proxied by Vite to `http://localhost:8080`, so the browser sees one origin.
- The client router has one `Shell` route at `/` with the dashboard as a child. The `features/auth` folder exists and is empty.

Decisions from the user, plus assumptions that need review:

- The client stores no token in `localStorage`, `sessionStorage` or cookies it can read. The access token lives in an HTTP-only cookie set by the Server. The Access_Token lifetime defaults to 30 days for now.
- The Refresh_Token is held in client memory only. It is lost on page reload. A reload still works while the Auth_Cookie is valid, because `GET /auth/me` authenticates with the cookie.
- Assumption: the Server keeps returning `access_token` and `refresh_token` in the response body (existing tests and Bearer clients keep working). The Client ignores `access_token`.
- Assumption: the Server keeps accepting `Authorization: Bearer` as well as the cookie.
- Assumption: the cookie uses `HttpOnly`, `SameSite=Lax`, `Path=/`, and `Secure` controlled by an environment setting that defaults to off for local HTTP development.
- Out of scope: forgot-password and reset-password pages, email verification, per-route flags that hide the header or footer (planned later), and profile editing.

## Glossary

- **Server**: The Go HTTP application in `apps/server`.
- **Auth_Cookie**: The HTTP-only cookie named `access_token` that carries the Access_Token.
- **Access_Token**: The signed JWT that identifies a user on authenticated requests.
- **Refresh_Token**: The opaque token returned by signup, signin and refresh, used to obtain a new Access_Token.
- **Envelope**: The JSON response format `{ success, message, data }` written by the Server.
- **Client**: The React application in `apps/client`.
- **Auth_Feature**: The folder `apps/client/src/features/auth` and everything inside it.
- **Auth_Api**: The functions in the Auth_Feature that call the Server auth endpoints.
- **Api_Error**: The error type thrown by the Auth_Api that carries the HTTP status, the Envelope message and a network-failure flag.
- **Auth_Schemas**: The Zod schemas in the Auth_Feature that validate sign-in and sign-up form input.
- **Session_Store**: The in-memory holder of the Refresh_Token. It never writes to browser storage.
- **Auth_Hook**: The hook `useAuth` exported by the Auth_Feature.
- **Auth_State**: The status exposed by the Auth_Hook: `loading`, `authenticated` or `unauthenticated`.
- **Current_User**: The Safe_User_Profile returned by `GET /api/v1/auth/me`.
- **Sign_In_Page**: The page at `/signin`.
- **Sign_Up_Page**: The page at `/signup`.
- **Dashboard_Page**: The existing page at `/`.
- **Protected_Route**: A route that requires Auth_State `authenticated`.
- **Guest_Route**: A route that is only for Auth_State `unauthenticated`.
- **Route_Guard**: The route-level logic that redirects based on Auth_State.
- **Shell**: The existing app frame in `layout/shell` that renders the header and an outlet.
- **Query_Client**: The React Query `QueryClient` shared by the Client.

## Requirements

### Requirement 1: Server sets the Auth_Cookie

**User Story:** As a user, I want my session token kept in an HTTP-only cookie, so that page scripts cannot read it.

#### Acceptance Criteria

1. WHEN signup, signin or refresh succeeds, THE Server SHALL set the Auth_Cookie to the new Access_Token in a `Set-Cookie` header.
2. THE Server SHALL set the Auth_Cookie with the attributes `HttpOnly`, `SameSite=Lax` and `Path=/`.
3. THE Server SHALL set the Auth_Cookie `Max-Age` to the configured Access_Token lifetime in seconds.
4. WHERE the environment setting `COOKIE_SECURE` is true, THE Server SHALL add the `Secure` attribute to the Auth_Cookie.
5. IF `COOKIE_SECURE` is present and is not a valid boolean, THEN THE Server SHALL fail at startup with an error that names `COOKIE_SECURE`.
6. THE Server SHALL default the Access_Token lifetime to 30 days when `ACCESS_TOKEN_TTL` is unset.
7. THE `.env.example` file SHALL list `COOKIE_SECURE` and the new `ACCESS_TOKEN_TTL` default.

### Requirement 2: Server accepts the Auth_Cookie

**User Story:** As a user, I want protected requests to work with only my cookie, so that the client does not have to attach a token.

#### Acceptance Criteria

1. WHEN a request to a protected route has no `Authorization` header and carries a valid Auth_Cookie, THE Server SHALL authenticate the request as the user in the Access_Token.
2. WHEN a request carries both a valid `Authorization: Bearer` header and an Auth_Cookie, THE Server SHALL use the Bearer token.
3. IF the Auth_Cookie is expired, malformed or signed with another key, THEN THE Server SHALL respond 401 with an Envelope and a generic message.
4. THE Server SHALL keep the existing 401 behavior for a missing, malformed or invalid `Authorization` header.

### Requirement 3: Server clears the Auth_Cookie on signout

**User Story:** As a user, I want logout to remove my session cookie, so that the browser no longer sends it.

#### Acceptance Criteria

1. WHEN signout succeeds, THE Server SHALL send a `Set-Cookie` header that expires the Auth_Cookie with the same `Path`, `HttpOnly` and `SameSite` attributes.
2. WHEN a request to `signout` carries only an Auth_Cookie and no `Authorization` header, THE Server SHALL authenticate it and revoke the Refresh_Token family of the given Refresh_Token.
3. WHEN a request to `signout` carries an Auth_Cookie and no `refresh_token` in the body, THE Server SHALL expire the Auth_Cookie and respond 200.

### Requirement 4: Auth_Api

**User Story:** As a developer, I want typed functions for each auth endpoint, so that components never build requests by hand.

#### Acceptance Criteria

1. THE Auth_Api SHALL provide `signUp`, `signIn`, `signOut`, `refresh` and `getMe` functions that call `/api/v1/auth/signup`, `signin`, `signout`, `refresh` and `me`.
2. WHERE `VITE_API_BASE_URL` is set, THE Auth_Api SHALL prefix every path with that value.
3. THE Auth_Api SHALL send requests with `credentials: 'include'` so the Auth_Cookie is sent and stored.
4. THE Auth_Api SHALL send JSON bodies with the header `Content-Type: application/json`.
5. THE Auth_Api SHALL NOT set an `Authorization` header.
6. WHEN the Server responds with a success Envelope, THE Auth_Api SHALL return the typed `data` value.
7. IF the Server responds with a non-2xx status, THEN THE Auth_Api SHALL throw an Api_Error that carries the status and the Envelope `message`.
8. IF the request fails before a response arrives, THEN THE Auth_Api SHALL throw an Api_Error flagged as a network failure.
9. IF the response body is not a valid Envelope, THEN THE Auth_Api SHALL throw an Api_Error with a generic message.
10. THE Auth_Api SHALL validate each response `data` shape with a Zod schema before returning it.

### Requirement 5: Validation schemas

**User Story:** As a user, I want form errors before I submit, so that I can fix mistakes without waiting for the Server.

#### Acceptance Criteria

1. THE Auth_Schemas SHALL define a sign-in schema that requires a non-empty email and a non-empty password.
2. THE Auth_Schemas SHALL define a sign-up schema with `first_name`, `last_name`, optional `username`, `email` and `password`.
3. THE Auth_Schemas SHALL trim `first_name`, `last_name` and `username` and lower-case `email` before validation.
4. IF `first_name` or `last_name` is empty or longer than 100 characters after trimming, THEN THE Auth_Schemas SHALL report a field error.
5. IF `email` is not a valid address or is longer than 255 characters, THEN THE Auth_Schemas SHALL report a field error.
6. IF `username` is provided and is not 3 to 100 characters of letters, digits, underscore, dot or hyphen, THEN THE Auth_Schemas SHALL report a field error.
7. WHEN `username` is an empty string after trimming, THE Auth_Schemas SHALL treat it as not provided.
8. IF `password` is shorter than 8 characters or longer than 72 bytes in UTF-8, THEN THE Auth_Schemas SHALL report a field error.
9. THE Auth_Schemas SHALL export the inferred TypeScript input types for use by the Auth_Api and the forms.
10. THE Auth_Schemas SHALL provide a plain-language message for every field error.

### Requirement 6: Session state and the Auth_Hook

**User Story:** As a developer, I want one hook for session state and actions, so that pages stay free of request logic.

#### Acceptance Criteria

1. THE Auth_Hook SHALL expose Auth_State, the Current_User, and the actions `signIn`, `signUp` and `signOut`.
2. THE Auth_Hook SHALL expose a pending flag and the last error for each action.
3. WHEN the Client starts, THE Auth_Hook SHALL load the Current_User with a React Query query that calls `getMe`.
4. WHILE the Current_User query is in flight for the first time, THE Auth_Hook SHALL report Auth_State `loading`.
5. WHEN `getMe` succeeds, THE Auth_Hook SHALL report Auth_State `authenticated` and expose the Current_User.
6. IF `getMe` responds 401 and no silent refresh is possible, THEN THE Auth_Hook SHALL report Auth_State `unauthenticated`.
7. IF `getMe` fails with a network failure or a 5xx status, THEN THE Auth_Hook SHALL keep the previous Auth_State when one exists and expose the error.
8. WHEN `signIn` or `signUp` succeeds, THE Auth_Hook SHALL store the Refresh_Token in the Session_Store and set the Current_User query data to the returned user.
9. WHEN `signOut` finishes, THE Auth_Hook SHALL clear the Session_Store and every cached query in the Query_Client, whether or not the Server call succeeded.
10. THE Auth_Hook SHALL be usable only inside the auth provider and SHALL throw a descriptive error when used outside it.

### Requirement 7: React Query setup

**User Story:** As a developer, I want server state handled by React Query, so that caching and request state follow one pattern.

#### Acceptance Criteria

1. THE Client SHALL provide one Query_Client to the component tree through a `QueryClientProvider` in `app/App.tsx`.
2. THE Query_Client SHALL not retry requests that fail with a 4xx status.
3. THE Auth_Feature SHALL define query keys in one place and use `useQuery` for reads and `useMutation` for writes.
4. THE Client SHALL list `@tanstack/react-query` and `zod` in `apps/client/package.json` dependencies.

### Requirement 8: Silent refresh

**User Story:** As a signed-in user, I want an expired session renewed automatically, so that I am not sent to sign in while my Refresh_Token is still valid.

#### Acceptance Criteria

1. WHEN an authenticated request responds 401 and the Session_Store holds a Refresh_Token, THE Auth_Api SHALL call `refresh` once and retry the original request once.
2. WHEN `refresh` succeeds, THE Auth_Api SHALL replace the Refresh_Token in the Session_Store with the returned one.
3. WHEN several requests respond 401 at the same time, THE Auth_Api SHALL send one `refresh` call and let all of them wait for its result.
4. IF `refresh` fails with 401, THEN THE Auth_Hook SHALL clear the Session_Store, clear cached queries and report Auth_State `unauthenticated`.
5. IF the retried request still responds 401, THEN THE Auth_Api SHALL NOT call `refresh` again for that request.
6. WHEN the Session_Store is empty and a request responds 401, THE Auth_Api SHALL NOT call `refresh`.
7. THE Auth_Api SHALL NOT trigger silent refresh for responses from `signin`, `signup` or `refresh`.

### Requirement 9: No client-side token storage

**User Story:** As a security reviewer, I want tokens kept out of browser storage, so that script injection cannot read them.

#### Acceptance Criteria

1. THE Client SHALL NOT write an Access_Token or Refresh_Token to `localStorage`, `sessionStorage`, `document.cookie` or IndexedDB.
2. THE Session_Store SHALL keep the Refresh_Token in a module-level variable only.
3. THE Client SHALL NOT log an Access_Token or Refresh_Token.
4. THE Client SHALL NOT read the `access_token` field of auth responses.

### Requirement 10: Sign-in page

**User Story:** As a registered user, I want a sign-in form, so that I can reach my dashboard.

#### Acceptance Criteria

1. THE Sign_In_Page SHALL render at `/signin` with labelled email and password fields, a submit button and a link to `/signup`.
2. WHEN the user submits the form, THE Sign_In_Page SHALL validate it with the sign-in schema and show field errors without calling the Server when it is invalid.
3. WHEN the form is valid, THE Sign_In_Page SHALL call `signIn` from the Auth_Hook.
4. WHILE the `signIn` action is pending, THE Sign_In_Page SHALL disable the submit button and show a pending label.
5. IF the Server responds 401, THEN THE Sign_In_Page SHALL show the Envelope message as a form-level error and keep the typed email.
6. IF the Server responds 422 with a message, THEN THE Sign_In_Page SHALL show that message as a form-level error.
7. IF the request fails with a network failure or a 5xx status, THEN THE Sign_In_Page SHALL show a generic retry message.
8. THE Sign_In_Page SHALL associate each error message with its field through `aria-describedby` and announce the form-level error in an element with `role="alert"`.
9. THE Sign_In_Page SHALL set `type="password"` and `autocomplete="current-password"` on the password field.

### Requirement 11: Sign-up page

**User Story:** As a new user, I want a sign-up form, so that I can create an account and start using the app.

#### Acceptance Criteria

1. THE Sign_Up_Page SHALL render at `/signup` with labelled fields for first name, last name, optional username, email and password, a submit button and a link to `/signin`.
2. WHEN the user submits the form, THE Sign_Up_Page SHALL validate it with the sign-up schema and show field errors without calling the Server when it is invalid.
3. WHEN the form is valid, THE Sign_Up_Page SHALL call `signUp` from the Auth_Hook.
4. WHILE the `signUp` action is pending, THE Sign_Up_Page SHALL disable the submit button and show a pending label.
5. IF the Server responds 409, THEN THE Sign_Up_Page SHALL show the Envelope message as a form-level error.
6. IF the Server responds 422 with a message, THEN THE Sign_Up_Page SHALL show that message as a form-level error.
7. IF the request fails with a network failure or a 5xx status, THEN THE Sign_Up_Page SHALL show a generic retry message.
8. THE Sign_Up_Page SHALL set `autocomplete="new-password"` on the password field and apply the same accessibility rules as the Sign_In_Page.

### Requirement 12: Redirects and route guards

**User Story:** As a user, I want to land on the right page for my session state, so that I never see a page I cannot use.

#### Acceptance Criteria

1. WHEN `signIn` or `signUp` succeeds, THE Client SHALL navigate to `/` and replace the history entry.
2. WHILE Auth_State is `loading`, THE Route_Guard SHALL render a loading indicator and SHALL NOT redirect.
3. WHILE Auth_State is `unauthenticated`, WHEN a user opens a Protected_Route, THE Route_Guard SHALL redirect to `/signin` and replace the history entry.
4. WHILE Auth_State is `authenticated`, WHEN a user opens a Guest_Route, THE Route_Guard SHALL redirect to `/` and replace the history entry.
5. THE Client SHALL mark `/` as a Protected_Route and `/signin` and `/signup` as Guest_Routes.
6. THE Auth_Feature SHALL export its routes as a `RouteObject[]` from `index.ts` and `app/router.tsx` SHALL compose them without importing Auth_Feature internals.
7. THE Route_Guard SHALL leave the NotFound route reachable in every Auth_State.

### Requirement 13: Logout on the dashboard

**User Story:** As a signed-in user, I want a logout button, so that I can end my session.

#### Acceptance Criteria

1. THE Dashboard_Page SHALL render a button labelled "Log out" while Auth_State is `authenticated`.
2. WHEN the user activates the button, THE Dashboard_Page SHALL call `signOut` from the Auth_Hook with the Refresh_Token from the Session_Store when one exists.
3. WHILE the `signOut` action is pending, THE Dashboard_Page SHALL disable the button.
4. WHEN `signOut` finishes, THE Client SHALL redirect to `/signin` whether or not the Server call succeeded.
5. THE Dashboard_Page SHALL access auth state only through the Auth_Hook and the public exports of the Auth_Feature.

### Requirement 14: Layout

**User Story:** As a maintainer, I want the auth pages inside the shared layout for now, so that header and footer flags can be added to routes later.

#### Acceptance Criteria

1. THE Client SHALL render the Sign_In_Page and Sign_Up_Page as children of the Shell route.
2. THE Auth_Feature routes SHALL be plain `RouteObject` entries so route-level flags can be added later without changing the pages.

### Requirement 15: Client conventions

**User Story:** As a maintainer, I want the new code to follow the repository rules, so that lint, types and tests keep passing.

#### Acceptance Criteria

1. THE Auth_Feature SHALL keep `styled-components` definitions in `<Name>.styles.ts` files, prefix every styled component with `Styled`, and use named exports only.
2. THE Auth_Feature SHALL use theme tokens for every color and spacing value.
3. THE Auth_Feature SHALL import only `components`, `layout`, `theme` and itself, and the Dashboard_Feature SHALL import the Auth_Feature only through its `index.ts`.
4. WHERE a reusable component is added under `src/components`, THE Client SHALL provide a `*.stories.tsx` and a `*.test.tsx` beside it.
5. THE Client SHALL include Vitest tests for the Auth_Schemas, the Auth_Api (success, Api_Error, network failure, silent refresh), the Auth_Hook, both pages, the Route_Guard and the logout button.
6. THE Client SHALL include property-based tests for the Auth_Schemas that cover the invariants in Requirements 5.3 to 5.8.
7. WHEN `npm run lint`, `npm run typecheck` and `npm test` run in `apps/client`, THE Client SHALL pass all three.
8. WHEN `make lint` and `make test` run in `apps/server`, THE Server SHALL pass both.

### Requirement 16: Steering documents

**User Story:** As a maintainer, I want the new library rules written down, so that later features follow them.

#### Acceptance Criteria

1. THE `.kiro/steering/tech.md` file SHALL list React Query as the server-state library and state that components call `useQuery` and `useMutation` through feature hooks.
2. THE `.kiro/steering/tech.md` file SHALL list Zod as the validation library and state that form input and API response shapes are validated with Zod schemas kept in the feature folder.
3. THE `.kiro/steering/tech.md` file SHALL state that access tokens live in HTTP-only cookies and that the client never stores tokens in browser storage.
4. THE `.kiro/steering/structure.md` file SHALL describe the `features/auth` layout (`api/`, `hooks/`, `schemas/`, `components/`, `pages/`, `auth.routes.tsx`, `index.ts`).
5. THE `apps/client/.env.example` file SHALL document that cross-origin API use requires `VITE_API_BASE_URL` and a server CORS setup that allows credentials.

### Requirement 17: Cookie and request safety

**User Story:** As a security reviewer, I want cookie auth to resist cross-site requests, so that a third-party page cannot act as the user.

#### Acceptance Criteria

1. THE Server SHALL reject auth-cookie-authenticated `POST`, `PUT` and `DELETE` requests whose `Content-Type` is not `application/json` with 415.
2. THE Server SHALL set `SameSite=Lax` on the Auth_Cookie so cross-site `POST` requests do not carry it.
3. THE Auth_Api SHALL send only JSON bodies with `Content-Type: application/json`.
4. THE Auth_Feature SHALL NOT render any server message with `dangerouslySetInnerHTML`.
