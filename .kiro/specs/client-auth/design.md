# Design Document: Client Authentication

## Overview

Two changes ship together:

1. **Server**: the existing `auth` feature starts setting, reading and clearing an `HttpOnly` cookie named `access_token` alongside its existing JSON-body tokens and `Authorization: Bearer` support. A new `COOKIE_SECURE` setting controls the `Secure` attribute, and `ACCESS_TOKEN_TTL` now defaults to 30 days. A new content-type check protects cookie-authenticated writes.
2. **Client**: a new `features/auth` folder holds an API client, Zod schemas, a React Query–backed `useAuth` hook with an in-memory refresh-token store and silent refresh, a sign-in page, a sign-up page, route guards, and a logout button wired into the dashboard.

Key decisions:

- **Cookie carries the access token only.** The refresh token never touches any browser storage; it lives in a JS module-level variable (`Session_Store`) that is cleared on reload. This satisfies Requirement 9 while keeping the 30-day cookie as the thing that survives a reload (via `GET /auth/me`).
- **No new server session storage.** The cookie wraps the same JWT already returned in the body. No schema change, no new table.
- **Silent refresh is a `fetch` wrapper concern**, not something duplicated in every call site. All Auth_Api functions go through one `request()` helper that handles the single-flight 401-refresh-retry logic.
- **React Query owns the `me` query** and all cache invalidation. `useAuth` is a thin wrapper that composes `useQuery`, `useMutation` and the Session_Store.

## Architecture

```mermaid
flowchart TD
    subgraph Client
        Pages[SignInPage / SignUpPage / DashboardPage]
        Guard[RouteGuard]
        Hook[useAuth]
        RQ[React Query Cache]
        Api[Auth_Api request()]
        Store[Session_Store memory]
        Pages --> Hook
        Guard --> Hook
        Hook --> RQ
        Hook --> Api
        Api --> Store
    end
    Api -- fetch credentials include --> Server

    subgraph Server [apps/server features/auth]
        Mw[Authenticate middleware]
        Ctrl[AuthController]
        Svc[AuthService]
        Mw --> Ctrl --> Svc
    end
    Server -- Set-Cookie access_token --> Browser[(Browser cookie jar)]
    Browser -- Cookie header --> Server
```

### Request flow with silent refresh

```mermaid
sequenceDiagram
    participant C as Component
    participant H as useAuth / React Query
    participant A as Auth_Api.request
    participant S as Server

    C->>H: useQuery(['auth','me'])
    H->>A: getMe()
    A->>S: GET /api/v1/auth/me (cookie)
    S-->>A: 401 Unauthorized
    A->>A: Session_Store has refresh token?
    alt has refresh token
        A->>S: POST /api/v1/auth/refresh {refresh_token}
        S-->>A: 200 {user, refresh_token, ...} + Set-Cookie
        A->>A: store new refresh token
        A->>S: GET /api/v1/auth/me (retry, cookie)
        S-->>A: 200 {user}
        A-->>H: user
    else no refresh token
        A-->>H: throws ApiError(401)
        H->>H: state = unauthenticated
    end
```

## Components and Interfaces

### Server (`apps/server/features/auth`)

**`app/config/config.go`**
- `Auth` gains `CookieSecure bool // COOKIE_SECURE, default false`.
- `loadAuth` reads `COOKIE_SECURE` with `strconv.ParseBool`, same pattern as `TRUST_PROXY`.
- Default for `ACCESS_TOKEN_TTL` changes from `15*time.Minute` to `30*24*time.Hour`.

**`features/auth/auth.go`**
- `Config` gains `CookieSecure bool`.
- `RegisterRoutes` passes `CookieSecure` into a new `cookie.Codec{Secure: d.Config.CookieSecure, MaxAge: d.Config.AccessTokenTTL}` used by the controller.

**New file `features/auth/controllers/cookie.go`**
```go
package controllers

const accessCookieName = "access_token"

// setAccessCookie writes the access token as an HttpOnly cookie.
func setAccessCookie(w http.ResponseWriter, token string, ttl time.Duration, secure bool) {
    http.SetCookie(w, &http.Cookie{
        Name:     accessCookieName,
        Value:    token,
        Path:     "/",
        HttpOnly: true,
        Secure:   secure,
        SameSite: http.SameSiteLaxMode,
        MaxAge:   int(ttl.Seconds()),
    })
}

// clearAccessCookie expires the cookie with matching attributes.
func clearAccessCookie(w http.ResponseWriter, secure bool) {
    http.SetCookie(w, &http.Cookie{
        Name:     accessCookieName,
        Value:    "",
        Path:     "/",
        HttpOnly: true,
        Secure:   secure,
        SameSite: http.SameSiteLaxMode,
        MaxAge:   -1,
    })
}
```
`AuthController` gains `cookieSecure bool` and `accessTokenTTL time.Duration` fields, set by `NewAuthController`. `SignUp`, `SignIn` and `Refresh` call `setAccessCookie` after `response.Write`'s header is prepared (cookie must be set before `WriteHeader`, so it is set before calling `response.Write`). `SignOut` calls `clearAccessCookie`.

**`app/middleware/auth.go`**
- `Authenticate` first tries the `Authorization` header; if absent or malformed, it falls back to reading the `access_token` cookie via `r.Cookie(accessCookieNameConst)`. Both paths feed the same token into `v.VerifyAccessToken`. Cookie name constant is duplicated as an unexported literal in middleware (no import of `controllers`, respecting the dependency rule) or hoisted to a tiny shared `app/middleware` constant — chosen: define `const AccessCookieName = "access_token"` in `app/middleware/auth.go` and have the controller reference `middleware.AccessCookieName` to avoid duplication, since the controller already imports `app/middleware`.

**New file `app/middleware/contenttype.go`**
- `RequireJSONContentType() Middleware`: for `POST`/`PUT`/`DELETE` requests that were authenticated via the cookie (checked via a request-scoped flag set by `Authenticate` when it used the cookie path, e.g. `context` key `authViaCookie`), reject any request whose `Content-Type` is not `application/json` (ignoring `; charset=` suffix) with 415. Bearer-authenticated and unauthenticated requests are unaffected, so this does not change existing Bearer-only tests. Applied in the `protected` middleware chain in `auth.go` and in `userskills.RegisterRoutes`'s protected chain.

**`.env.example`**
```
ACCESS_TOKEN_TTL=720h
COOKIE_SECURE=false
```

### Client (`apps/client/src/features/auth`)

```
features/auth/
  api/
    authApi.ts          request() wrapper, signUp/signIn/signOut/refresh/getMe, ApiError
    authApi.test.tsx
    authApi.prop.test.tsx
  schemas/
    authSchemas.ts       signInSchema, signUpSchema, envelopeSchema, userSchema, authDataSchema
    authSchemas.test.tsx
    authSchemas.prop.test.tsx
  session/
    sessionStore.ts       get/set/clear refresh token (module-level variable)
  hooks/
    useAuth.ts            AuthProvider, useAuth, query keys
    useAuth.test.tsx
  components/
    RouteGuard.tsx / RouteGuard.styles.ts / RouteGuard.test.tsx
    LogoutButton.tsx / LogoutButton.styles.ts / LogoutButton.test.tsx
  pages/
    SignInPage.tsx / SignInPage.styles.ts / SignInPage.test.tsx
    SignUpPage.tsx / SignUpPage.styles.ts / SignUpPage.test.tsx
  auth.routes.tsx
  index.ts
```

**`schemas/authSchemas.ts`**
```ts
export const signInSchema = z.object({
  email: z.string().trim().toLowerCase().min(1, 'Email is required').email('Enter a valid email'),
  password: z.string().min(1, 'Password is required'),
});

const usernameSchema = z
  .string()
  .trim()
  .transform((v) => (v === '' ? undefined : v))
  .optional()
  .refine((v) => v === undefined || /^[A-Za-z0-9_.-]{3,100}$/.test(v), 'Use 3-100 letters, digits, _ . -');

export const signUpSchema = z.object({
  first_name: z.string().trim().min(1, 'First name is required').max(100, 'First name is too long'),
  last_name: z.string().trim().min(1, 'Last name is required').max(100, 'Last name is too long'),
  username: usernameSchema,
  email: z.string().trim().toLowerCase().min(1, 'Email is required').max(255, 'Email is too long').email('Enter a valid email'),
  password: z
    .string()
    .refine((v) => new TextEncoder().encode(v).length >= 8, 'Password must be at least 8 characters')
    .refine((v) => new TextEncoder().encode(v).length <= 72, 'Password must be at most 72 bytes'),
});

export type SignInInput = z.infer<typeof signInSchema>;
export type SignUpInput = z.input<typeof signUpSchema>;

export const userSchema = z.object({
  id: z.string(), first_name: z.string(), last_name: z.string(),
  username: z.string().nullable(), email: z.string(), is_active: z.boolean(),
  email_verified_at: z.string().nullable(), last_login_at: z.string().nullable(),
  created_at: z.string(), updated_at: z.string(),
});
export const authDataSchema = z.object({
  user: userSchema, access_token: z.string(), access_token_expires_at: z.string(),
  refresh_token: z.string(), refresh_token_expires_at: z.string(), token_type: z.string(),
});
export const envelopeSchema = z.object({ success: z.boolean(), message: z.string(), data: z.unknown() });
```
Password byte-length uses `TextEncoder` to match the server's UTF-8 byte rule (Requirement 5.8), since `.length` on a JS string counts UTF-16 code units.

**`session/sessionStore.ts`**
```ts
let refreshToken: string | null = null;
export const sessionStore = {
  get: () => refreshToken,
  set: (token: string) => { refreshToken = token; },
  clear: () => { refreshToken = null; },
};
```

**`api/authApi.ts`**
```ts
export class ApiError extends Error {
  constructor(message: string, public status: number, public isNetworkError = false) { super(message); }
}

const baseUrl = import.meta.env.VITE_API_BASE_URL ?? '';
let refreshPromise: Promise<void> | null = null;

async function raw(path: string, init: RequestInit): Promise<unknown> {
  let res: Response;
  try {
    res = await fetch(`${baseUrl}${path}`, { ...init, credentials: 'include' });
  } catch {
    throw new ApiError('Network error', 0, true);
  }
  const parsed = envelopeSchema.safeParse(await res.json().catch(() => null));
  if (!parsed.success) throw new ApiError('Unexpected response from server', res.status);
  if (!res.ok) throw new ApiError(parsed.data.message, res.status);
  return parsed.data.data;
}

async function request(path: string, init: RequestInit, isAuthRoute = false): Promise<unknown> {
  try {
    return await raw(path, init);
  } catch (err) {
    if (!(err instanceof ApiError) || err.status !== 401 || isAuthRoute) throw err;
    const token = sessionStore.get();
    if (!token) throw err;
    refreshPromise ??= doRefresh().finally(() => { refreshPromise = null; });
    await refreshPromise;
    return raw(path, init); // retry once, no further refresh on repeat 401
  }
}

async function doRefresh(): Promise<void> {
  const data = authDataSchema.parse(
    await raw('/api/v1/auth/refresh', jsonInit('POST', { refresh_token: sessionStore.get() }), true),
  );
  sessionStore.set(data.refresh_token);
}

export const authApi = {
  signUp: (body: SignUpBody) => postAuth('/api/v1/auth/signup', body),
  signIn: (body: SignInBody) => postAuth('/api/v1/auth/signin', body),
  refresh: () => doRefresh(),
  signOut: (refreshToken: string | null) =>
    request('/api/v1/auth/signout', jsonInit('POST', { refresh_token: refreshToken ?? '' })),
  getMe: async () => userSchema.parse(await request('/api/v1/auth/me', { method: 'GET' })),
};
```
`postAuth` runs the raw call with `isAuthRoute = true` (no refresh dance on signup/signin per Requirement 8.7), parses with `authDataSchema`, and calls `sessionStore.set(data.refresh_token)`.

**`hooks/useAuth.ts`**
- `AuthContext` holds `{ state, user, error, signIn, signUp, signOut, signInPending, signUpPending, signOutPending }`.
- `useQuery({ queryKey: authKeys.me, queryFn: authApi.getMe, retry: false })` drives `state`: `loading` while `isLoading` on the first fetch, `authenticated` when `isSuccess`, `unauthenticated` when `isError` and `error.status === 401`; on network/5xx error with existing cached data, keep prior derived state and surface `query.error`.
- `signIn`/`signUp` mutations call `authApi.signIn`/`signUp`, then `queryClient.setQueryData(authKeys.me, result.user)`.
- `signOut` mutation always runs `sessionStore.clear()` and `queryClient.clear()` in `onSettled`, regardless of success or failure.
- `useAuth()` throws `Error('useAuth must be used within an AuthProvider')` when `useContext` returns `undefined`.

**`components/RouteGuard.tsx`**
- `<RequireAuth>` and `<RequireGuest>` wrapper components, each rendering `<Outlet/>`, a loading `<Spinner/>`, or `<Navigate to=... replace/>` based on `useAuth().state`.

**`auth.routes.tsx`**
```ts
export const authRoutes: RouteObject[] = [
  { element: <RequireGuest />, children: [
      { path: 'signin', element: <SignInPage /> },
      { path: 'signup', element: <SignUpPage /> },
  ]},
];
```
`dashboard.routes.tsx` is updated to wrap its existing route with `<RequireAuth>` (owned by the dashboard feature, since Requirement 12.5 assigns `/` as protected and the dashboard feature already owns that route; `RequireAuth` is imported from `@/features/auth`, which `dashboard` may do per the public-export rule).

**`app/App.tsx`** gains `QueryClientProvider` (new `QueryClient` with `defaultOptions.queries.retry` false for 4xx, created once at module scope in a new `app/queryClient.ts`) and `AuthProvider` wrapping `RouterProvider`.

**`DashboardPage.tsx`** adds `<LogoutButton/>` which calls `useAuth().signOut(sessionStore.get())` conceptually — in practice `LogoutButton` only calls `useAuth().signOut()` with no args; `useAuth`'s `signOut` reads the Session_Store internally so the component never imports `session/sessionStore` directly (keeps `pages`/`components` free of session internals). After `onSettled`, `LogoutButton` navigates to `/signin` with `replace`.

## Data Models

No new persisted data models. Two new wire-level shapes on the client side, both derived from existing server JSON:

| Type | Fields |
|---|---|
| `SafeUser` (TS) | mirrors `userResource` in `auth_types.go`: id, first_name, last_name, username\|null, email, is_active, email_verified_at\|null, last_login_at\|null, created_at, updated_at |
| `AuthData` (TS) | mirrors `authResource`: user, access_token, access_token_expires_at, refresh_token, refresh_token_expires_at, token_type |

Server-side: no new table or column. `Auth.CookieSecure bool` is a new config field only.

## Error Handling

- **Server**: cookie read/parse failures funnel into the same `errUnauthorized` → 401 path `Authenticate` already uses. The new 415 check returns a `response`-enveloped error via `apperrors.New(http.StatusUnsupportedMediaType, "Unsupported content type", nil)`, consistent with existing `mapError` conventions. `COOKIE_SECURE` parse failure returns an error from `loadAuth` naming the variable, matching `TRUST_PROXY`'s pattern.
- **Client**: every Auth_Api function throws `ApiError` (never a raw `Error` or rejected non-Error value) so UI code has one shape to branch on (`status`, `message`, `isNetworkError`). Pages map `ApiError` to a field or form-level message; anything unexpected (a thrown non-`ApiError`) is caught by the mutation's `onError` and shown as the generic retry message from Requirement 10.7/11.7.
- Silent refresh failure is swallowed inside `request()` only up to rethrowing the original 401; the hook layer is what actually clears session/cache, keeping `authApi` free of React Query knowledge.

## Testing Strategy

- **Server**: Go table-driven tests for `setAccessCookie`/`clearAccessCookie`, an HTTP-level test per route asserting `Set-Cookie` presence/attributes, a cookie-only-auth integration test reusing `internal/testdb`-style fakes, an updated `auth_prop_test.go`/new `cookie_prop_test.go` with `pgregory.net/rapid` for the properties below, and a `config` property test for `COOKIE_SECURE` mirroring the existing `TRUST_PROXY` test.
- **Client**: Vitest + Testing Library for every page/component/hook example listed in the prework as EXAMPLE, mocking `fetch` with `vi.fn()`. `fast-check` (the most common property-based library for TypeScript/Vitest) powers the PROPERTY-classified cases below, at a minimum of 100 runs each (`fc.assert(fc.property(...), { numRuns: 100 })`). Smoke tests (`auth.routes.tsx` composing without importing `useAuth`'s file directly, pages rendering under `Shell`) use a minimal render + `screen` query.
- Server and client property tests both need `@fast-check/vitest` (client) / `pgregory.net/rapid` (server, already a dependency) added to `apps/client/package.json` devDependencies.

## Correctness Properties

### Property 1: Cookie Max-Age matches configured TTL

For any positive `time.Duration` D, `setAccessCookie` with `ttl = D` produces a cookie whose `MaxAge` equals `int(D.Seconds())`.
**Validates: Requirements 1.3**

### Property 2: Invalid COOKIE_SECURE always fails config load

For any string S that `strconv.ParseBool` cannot parse, `loadAuth` with `COOKIE_SECURE=S` returns an error whose message contains `"COOKIE_SECURE"`.
**Validates: Requirements 1.5**

### Property 3: Bearer always wins over cookie

For any two distinct valid access tokens A (for user X) and B (for user Y), a request carrying `Authorization: Bearer A` and cookie `access_token=B` authenticates as X.
**Validates: Requirements 2.2**

### Property 4: Invalid cookie token always yields 401

For any string that is not a validly-signed, unexpired access token (covering malformed strings, tokens signed with a different key, and expired tokens), presenting it only as the `access_token` cookie makes `Authenticate` respond 401 and never call the next handler.
**Validates: Requirements 2.3**

### Property 5: Non-JSON content type on a cookie-authenticated write always yields 415

For any method in {POST, PUT, DELETE} and any `Content-Type` header value that, stripped of a `; charset=...` suffix, is not exactly `application/json` (including the empty header), a cookie-authenticated request to a protected route receives 415 and the handler is not called.
**Validates: Requirements 17.1**

### Property 6: Non-2xx responses always surface as a matching ApiError

For any integer status code outside [200,299] and any string message, when `raw()` receives a response with that status and an envelope body `{ success: false, message, data: null }`, it throws an `ApiError` whose `status` equals that code and whose `message` equals that string.
**Validates: Requirements 4.7**

### Property 7: Malformed envelopes always throw a generic ApiError, never a parsed value

For any JSON value that does not satisfy `envelopeSchema` (missing `success`, non-boolean `success`, missing `message`, or non-string `message`), `raw()` throws an `ApiError` and never returns a value.
**Validates: Requirements 4.9**

### Property 8: Name and email normalization is idempotent and total

For any string S and any amount of leading/trailing whitespace padding P, `signUpSchema` parsing `P + S + P` for `first_name`/`last_name` yields the same trimmed value as parsing `S` alone; for any valid email with arbitrary letter casing, parsing yields the same lower-cased value regardless of the input casing.
**Validates: Requirements 5.3**

### Property 9: First/last name length boundary

For any string, `signUpSchema` accepts it as `first_name` (and separately as `last_name`) if and only if its trimmed length is between 1 and 100 inclusive; outside that range it always reports a field error on that field.
**Validates: Requirements 5.4**

### Property 10: Email validity and length boundary

For any string, `signUpSchema` accepts it as `email` if and only if it is a syntactically valid address of at most 255 characters after trimming and lower-casing; otherwise it always reports a field error on `email`.
**Validates: Requirements 5.5**

### Property 11: Username character-class and length boundary

For any string, `signUpSchema` accepts it as a provided `username` if and only if, after trimming, it is non-empty and matches `^[A-Za-z0-9_.-]{3,100}$`; a trimmed-empty string is always treated as absent (no error); any other non-matching non-empty string always reports a field error.
**Validates: Requirements 5.6, 5.7**

### Property 12: Password byte-length boundary

For any string (including multi-byte UTF-8 characters), `signUpSchema` accepts it as `password` if and only if its UTF-8 encoded byte length is between 8 and 72 inclusive; outside that range it always reports a field error on `password`.
**Validates: Requirements 5.8**

### Property 13: Concurrent 401s trigger exactly one refresh

For any number N of simultaneous requests (2 ≤ N ≤ 20) that all receive a 401 while the Session_Store holds a token, exactly one call is made to `/api/v1/auth/refresh`, and all N requests resolve using that single refresh's outcome.
**Validates: Requirements 8.3**
