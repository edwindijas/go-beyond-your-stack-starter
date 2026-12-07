# Implementation Plan: Client Authentication

## Overview

Work proceeds server-first (cookie support, config, content-type check) then client-first (schemas, API client, hook, pages, guards, dashboard wiring), then steering docs. Server commands run from `apps/server/`; client commands run from `apps/client/`. Server property tests use `pgregory.net/rapid`; client property tests use `fast-check`, both at a minimum of 100 iterations. Decisions are logged in `.worklog/README.md` with a `Decision: Dn` trailer on the commit that introduces them.

## Notes

- Run `gofmt`/`go vet` and `make lint`/`make test` in `apps/server/` before finishing server tasks.
- Run `npm run lint`, `npm run typecheck` and `npm test` in `apps/client/` before finishing client tasks.
- Do not hand-edit generated SQLC code; this feature does not touch it.
- Do not commit `testdata/rapid/*.fail` files.

## Tasks

- [x] 1. Server: cookie configuration
  - [x] 1.1 Add `CookieSecure` to `app/config.Auth` and `loadAuth`, reading `COOKIE_SECURE` with `strconv.ParseBool`
    - Change the `ACCESS_TOKEN_TTL` default in `loadAuth` from 15 minutes to 720 hours (30 days)
    - Update `authConfig` in `app/app.go` and `features/auth/auth.go`'s `Config` to carry `CookieSecure`
    - _Requirements: 1.4, 1.5, 1.6_
  - [x] 1.2 Update `.env.example` with `COOKIE_SECURE=false` and the new `ACCESS_TOKEN_TTL=720h` default
    - _Requirements: 1.7_
  - [x] 1.3 Write property test for COOKIE_SECURE validation
    - **Property 2: Invalid COOKIE_SECURE always fails config load**
    - **Validates: Requirements 1.5**

- [x] 2. Server: set and clear the access cookie
  - [x] 2.1 Add `AccessCookieName` constant to `app/middleware/auth.go`
    - _Requirements: 2.1, 3.1_
  - [x] 2.2 Add `features/auth/controllers/cookie.go` with `setAccessCookie` and `clearAccessCookie`
    - Use `middleware.AccessCookieName`, `Path=/`, `HttpOnly`, `SameSite=Lax`, `Secure` from config
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 3.1_
  - [x] 2.3 Wire cookie settings into `AuthController` and call `setAccessCookie`/`clearAccessCookie`
    - `NewAuthController` takes `cookieSecure bool` and `accessTokenTTL time.Duration`; `SignUp`, `SignIn`, `Refresh` set the cookie before writing the response; `SignOut` clears it
    - Update `features/auth/auth.go` to pass the new controller arguments
    - _Requirements: 1.1, 3.1, 3.3_
  - [x] 2.4 Write property test for cookie Max-Age
    - **Property 1: Cookie Max-Age matches configured TTL**
    - **Validates: Requirements 1.3**
  - [x] 2.5 Write example tests for cookie attributes and signout clearing
    - Cover Requirement 1.2, 1.4 (both `COOKIE_SECURE` values) and 3.1 directly on `setAccessCookie`/`clearAccessCookie`
    - _Requirements: 1.2, 1.4, 3.1_

- [x] 3. Server: accept the cookie in Authenticate
  - [x] 3.1 Update `app/middleware/auth.go`'s `Authenticate` to fall back to the `access_token` cookie when the `Authorization` header is missing or malformed, and to prefer the header when both are present
    - Record on the request context whether the cookie path was used, for task 4
    - _Requirements: 2.1, 2.2, 2.4_
  - [x] 3.2 Write property test for Bearer-over-cookie precedence
    - **Property 3: Bearer always wins over cookie**
    - **Validates: Requirements 2.2**
  - [x] 3.3 Write property test for invalid cookie tokens
    - **Property 4: Invalid cookie token always yields 401**
    - **Validates: Requirements 2.3**
  - [x] 3.4 Write example/integration tests for cookie-only authentication and `me`/`signout` via cookie
    - Cover Requirements 2.1, 3.2, 3.3 using the existing fake repository and token issuer
    - _Requirements: 2.1, 3.2, 3.3_

- [x] 4. Server: content-type check for cookie-authenticated writes
  - [x] 4.1 Add `app/middleware/contenttype.go` with `RequireJSONContentType()` reading the cookie-path flag from context
    - Reject POST/PUT/DELETE whose `Content-Type` (stripped of `; charset=...`) is not `application/json` with 415, only when authenticated via the cookie
    - _Requirements: 17.1_
  - [x] 4.2 Add the middleware to the protected chains in `features/auth/auth.go` and `features/user_skills`'s registrar
    - _Requirements: 17.1_
  - [x] 4.3 Write property test for the 415 content-type check
    - **Property 5: Non-JSON content type on a cookie-authenticated write always yields 415**
    - **Validates: Requirements 17.1**

- [x] 5. Checkpoint: server cookie support
  - Run `make lint` and `make test` in `apps/server/`; confirm existing Bearer-only tests still pass unchanged
  - Manually verify `go build ./...` compiles

- [x] 6. Client: dependencies
  - [x] 6.1 Add `@tanstack/react-query`, `zod` and `fast-check` to `apps/client/package.json`, run install
    - _Requirements: 7.4_

- [x] 7. Client: Zod schemas
  - [x] 7.1 Write `features/auth/schemas/authSchemas.ts` with `signInSchema`, `signUpSchema`, `userSchema`, `authDataSchema`, `envelopeSchema` and the exported input types
    - Trim/lower-case per design, byte-length password check via `TextEncoder`, username empty-after-trim treated as absent
    - _Requirements: 5.1, 5.2, 5.3, 5.4, 5.5, 5.6, 5.7, 5.8, 5.9, 5.10_
  - [x] 7.2 Write property test for name/email normalization
    - **Property 8: Name and email normalization is idempotent and total**
    - **Validates: Requirements 5.3**
  - [x] 7.3 Write property test for first/last name length boundary
    - **Property 9: First/last name length boundary**
    - **Validates: Requirements 5.4**
  - [x] 7.4 Write property test for email validity and length boundary
    - **Property 10: Email validity and length boundary**
    - **Validates: Requirements 5.5**
  - [x] 7.5 Write property test for username character-class and length boundary
    - **Property 11: Username character-class and length boundary**
    - **Validates: Requirements 5.6, 5.7**
  - [x] 7.6 Write property test for password byte-length boundary
    - **Property 12: Password byte-length boundary**
    - **Validates: Requirements 5.8**
  - [x] 7.7 Write example tests for sign-in schema required fields and per-field error messages
    - _Requirements: 5.1, 5.10_

- [x] 8. Client: session store and API client
  - [x] 8.1 Write `features/auth/session/sessionStore.ts` (module-level variable, `get`/`set`/`clear`)
    - _Requirements: 9.2_
  - [x] 8.2 Write `features/auth/api/authApi.ts` with `ApiError`, `raw`, `request`, `doRefresh`, and `signUp`/`signIn`/`signOut`/`refresh`/`getMe`
    - `credentials: 'include'`, JSON `Content-Type`, no `Authorization` header, `VITE_API_BASE_URL` prefix, response validated with the Requirement 5 schemas, single-flight refresh-and-retry-once
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 4.7, 4.8, 4.9, 4.10, 8.1, 8.2, 8.5, 8.6, 8.7, 9.1, 9.3, 9.4, 17.3_
  - [x] 8.3 Write property test for non-2xx responses
    - **Property 6: Non-2xx responses always surface as a matching ApiError**
    - **Validates: Requirements 4.7**
  - [x] 8.4 Write property test for malformed envelopes
    - **Property 7: Malformed envelopes always throw a generic ApiError, never a parsed value**
    - **Validates: Requirements 4.9**
  - [x] 8.5 Write property test for concurrent 401s triggering one refresh
    - **Property 13: Concurrent 401s trigger exactly one refresh**
    - **Validates: Requirements 8.3**
  - [x] 8.6 Write example tests for each Auth_Api function's URL, method, headers and credentials
    - Cover Requirements 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 4.8, 9.1, 9.3, 9.4
    - _Requirements: 4.1, 4.2, 4.3, 4.4, 4.5, 4.6, 4.8, 9.1, 9.3, 9.4_
  - [x] 8.7 Write example tests for silent refresh edge cases: no stored token skips refresh, retried-request-still-401 does not refresh again, auth routes never trigger refresh
    - _Requirements: 8.5, 8.6, 8.7_

- [x] 9. Checkpoint: client data layer
  - Run `npm run typecheck` and `npm test` in `apps/client/`; confirm schema and API tests pass before building the hook and UI

- [x] 10. Client: React Query setup and useAuth hook
  - [x] 10.1 Write `features/auth/hooks/useAuth.ts`: `AuthProvider`, `useAuth`, `authKeys`, the `me` query and the `signIn`/`signUp`/`signOut` mutations
    - State derivation (`loading`/`authenticated`/`unauthenticated`), pending flags, last error, Session_Store updates on sign in/up success, clear-on-signout regardless of outcome, throw when used outside provider
    - _Requirements: 6.1, 6.2, 6.3, 6.4, 6.5, 6.6, 6.7, 6.8, 6.9, 6.10_
  - [x] 10.2 Add `app/queryClient.ts` and wire `QueryClientProvider` + `AuthProvider` into `app/App.tsx`
    - `retry: false` for queries; this satisfies "no retry on 4xx" because `getMe`'s only failure mode handled here is 401
    - _Requirements: 7.1, 7.2, 7.3_
  - [x] 10.3 Write example tests for `useAuth`'s state transitions, pending flags, error exposure and the outside-provider error
    - Cover Requirements 6.3, 6.4, 6.5, 6.6, 6.7, 6.8, 6.9, 6.10
    - _Requirements: 6.3, 6.4, 6.5, 6.6, 6.7, 6.8, 6.9, 6.10_

- [x] 11. Client: route guards
  - [x] 11.1 Write `features/auth/components/RouteGuard.tsx` (and `.styles.ts`) exporting `RequireAuth` and `RequireGuest`
    - Loading indicator with no redirect; `replace` navigation for both redirect directions
    - _Requirements: 12.2, 12.3, 12.4, 12.7_
  - [x] 11.2 Write `RouteGuard.stories.tsx` and `RouteGuard.test.tsx`
    - Cover loading/authenticated/unauthenticated cases and the three Auth_State cases for the NotFound route
    - _Requirements: 12.2, 12.3, 12.4, 12.7_

- [x] 12. Client: sign-in and sign-up pages
  - [x] 12.1 Write `features/auth/pages/SignInPage.tsx` (+ `.styles.ts`) using `signInSchema`, `useAuth().signIn`
    - Labelled fields, link to `/signup`, disabled/pending submit, `aria-describedby` field errors, `role="alert"` form error, `autocomplete="current-password"`
    - _Requirements: 10.1, 10.2, 10.3, 10.4, 10.5, 10.6, 10.7, 10.8, 10.9_
  - [x] 12.2 Write `SignInPage.test.tsx`
    - Cover validation-blocks-submit, successful submit calls `signIn`, pending disables button, 401/422/network error messages, accessibility attributes
    - _Requirements: 10.2, 10.3, 10.4, 10.5, 10.6, 10.7, 10.8_
  - [x] 12.3 Write `features/auth/pages/SignUpPage.tsx` (+ `.styles.ts`) using `signUpSchema`, `useAuth().signUp`
    - Labelled fields including optional username, link to `/signin`, disabled/pending submit, `autocomplete="new-password"`, same accessibility rules as sign-in
    - _Requirements: 11.1, 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_
  - [x] 12.4 Write `SignUpPage.test.tsx`
    - Cover validation-blocks-submit, successful submit calls `signUp`, pending disables button, 409/422/network error messages, accessibility attributes
    - _Requirements: 11.2, 11.3, 11.4, 11.5, 11.6, 11.7, 11.8_
  - [x] 12.5 Write `features/auth/auth.routes.tsx` and `features/auth/index.ts` exporting `authRoutes`, `RequireAuth`, `RequireGuest` and `useAuth`
    - `/signin` and `/signup` under `RequireGuest`, as children of the Shell route per the layout decision
    - _Requirements: 12.1, 12.5, 12.6, 14.1, 14.2_

- [x] 13. Client: redirect after sign in/up and router composition
  - [x] 13.1 Update `app/router.tsx` to include `authRoutes` under the `Shell` route, importing only from `features/auth`'s `index.ts`
    - _Requirements: 12.6, 14.1_
  - [x] 13.2 Add post-success navigation to `/` with `replace` in `SignInPage`/`SignUpPage` (or inside `useAuth`'s mutation `onSuccess`, chosen consistently)
    - _Requirements: 12.1_
  - [x] 13.3 Write a smoke test that `app/router.tsx` composes `authRoutes` without importing auth internals, and that `/signin`/`/signup` render under the `Shell`
    - _Requirements: 12.6, 14.1, 14.2_

- [x] 14. Client: protect the dashboard and add logout
  - [x] 14.1 Wrap the dashboard's existing route with `RequireAuth` in `dashboard.routes.tsx`, importing it from `features/auth`
    - _Requirements: 12.3, 12.5_
  - [x] 14.2 Write `features/auth/components/LogoutButton.tsx` (+ `.styles.ts`, `.stories.tsx`, `.test.tsx`) calling `useAuth().signOut`, disabling while pending, navigating to `/signin` with `replace` on settle
    - _Requirements: 13.1, 13.2, 13.3, 13.4, 13.5_
  - [x] 14.3 Add `<LogoutButton/>` to `DashboardPage.tsx`
    - _Requirements: 13.1, 13.5_
  - [x] 14.4 Write/extend `DashboardPage.test.tsx` for the logout button's presence, pending state and post-signout redirect on both success and failure
    - _Requirements: 13.1, 13.3, 13.4_

- [x] 15. Checkpoint: client feature complete
  - Run `npm run lint`, `npm run typecheck` and `npm test` in `apps/client/`
  - Manually walk through signup → dashboard → logout → signin in the browser with the dev proxy

- [x] 16. Steering documents
  - [x] 16.1 Update `.kiro/steering/tech.md` with React Query (`useQuery`/`useMutation` through feature hooks), Zod (schemas kept in the feature folder) and `fast-check` for client property tests
    - State that access tokens live in HTTP-only cookies and the client never stores tokens in browser storage
    - _Requirements: 16.1, 16.2, 16.3_
  - [x] 16.2 Update `.kiro/steering/structure.md` with the `features/auth` folder layout (`api/`, `schemas/`, `session/`, `hooks/`, `components/`, `pages/`, `auth.routes.tsx`, `index.ts`)
    - _Requirements: 16.4_
  - [x] 16.3 Update `apps/client/.env.example` documenting `VITE_API_BASE_URL` for cross-origin use and the server CORS/credentials requirement
    - _Requirements: 16.5_

- [x] 17. Final checkpoint
  - Run `make lint` and `make test` in `apps/server/`, and `npm run lint`, `npm run typecheck`, `npm test` in `apps/client/`
  - Log the cookie-auth and silent-refresh decisions in `.worklog/README.md` with `Decision: Dn` trailers on the commits that introduce them

## Task Dependency Graph

```json
{
  "waves": [
    { "id": 0, "tasks": ["1.1", "1.2"] },
    { "id": 1, "tasks": ["1.3", "2.1"] },
    { "id": 2, "tasks": ["2.2"] },
    { "id": 3, "tasks": ["2.3", "3.1"] },
    { "id": 4, "tasks": ["2.4", "2.5", "3.2", "3.3", "3.4", "4.1"] },
    { "id": 5, "tasks": ["4.2"] },
    { "id": 6, "tasks": ["4.3", "5"] },
    { "id": 7, "tasks": ["6.1"] },
    { "id": 8, "tasks": ["7.1", "8.1"] },
    { "id": 9, "tasks": ["7.2", "7.3", "7.4", "7.5", "7.6", "7.7", "8.2"] },
    { "id": 10, "tasks": ["8.3", "8.4", "8.5", "8.6", "8.7", "9"] },
    { "id": 11, "tasks": ["10.1"] },
    { "id": 12, "tasks": ["10.2", "11.1"] },
    { "id": 13, "tasks": ["10.3", "11.2", "12.1", "12.3"] },
    { "id": 14, "tasks": ["12.2", "12.4", "12.5"] },
    { "id": 15, "tasks": ["13.1"] },
    { "id": 16, "tasks": ["13.2"] },
    { "id": 17, "tasks": ["13.3", "14.1"] },
    { "id": 18, "tasks": ["14.2"] },
    { "id": 19, "tasks": ["14.3"] },
    { "id": 20, "tasks": ["14.4", "15"] },
    { "id": 21, "tasks": ["16.1", "16.2", "16.3"] },
    { "id": 22, "tasks": ["17"] }
  ]
}
```
