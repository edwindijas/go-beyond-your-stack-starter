# Work log

Record the decisions that shaped your solution, and why you made them. Pick real choices you had to weigh, not every small step. Judges and reviewers read this alongside your code, demo and agent files.

Keep it short: a few lines per field is enough. Don't put your name or other personal details in this file.

## Linking decisions to your git history

Every decision must be traceable in your commits. Follow these three rules:

1. **Give each decision an ID**: `D1`, `D2`, `D3`, and so on, in the order you make them.
2. **Log it when you make it.** Add the entry to this file in the same commit as the first code that carries the decision out, or in an earlier commit. Don't write the log at the end.
3. **Tag every commit that carries the decision out** with a trailer on the last line of the commit message:

   ```
   Add retry wrapper for outbound HTTP calls

   Decision: D4
   ```

   A commit that carries out more than one decision gets one trailer line per decision.

Don't squash, rebase or force-push your history, because that removes the link between this log and your code.

Check your links before you submit:

```
git log --grep="Decision: D4" --oneline
git log --oneline -- .worklog/README.md
```

The first command should list the commits for that decision. The second should show this file growing over the five days, not appearing in one commit at the end.

## About your build

| | |
|---|---|
| Stack you built in | |
| Interface (API, CLI, UI, other) | HTTP API (Go) and a web UI (React, `apps/client`) |
| Coding agent(s) and model(s) | |
| LLM used in the agent feature | |
| Extensions built, if any | |

## Decisions

### D1. Project initialisation and first status check endpoint

- **When:** day 1
- **Area:** Add go and it's barebones dependencies
- **Context:** How to setup a structure that would be modular and easy to work with.
- **Options considered:** Feature based design | simple routes | Testing
- **Choice:** Feature based design, ignore testing. Won't allow
- **Why:** Modular setup allows me to read smaller chunks of code, allow me to absorb a new language quickly
- **Agent's role:** I asked it to generate a spec, design and run tasks. It didn't run first time. So I worked with it, to make it work
- **Looking back:** Ignoring test is a huge shortcoming as dependency changes. 

---

### D2. Add Postgres and skills table

- **When:** day 2
- **Area:** Architecture, Data, Tooling
- **Context:** Needed a reliable and maintainable way to manage application data in the Go backend, including database connections, schema changes, query execution and initial data. The solution needed to fit the feature-based architecture while keeping database operations organised and testable.
Options considered:

- **Choice:** GORM ORM for managing database models, relationships and queries. Raw SQL with pgx for database operations.
- **Options considered:** Feature based design | simple routes | Testing
- **Choice:** Feature based design, ignore testing. Won't allow
- **Why:** PostgreSQL as the database, pgx/pgxpool for connections, sqlc for generating type-safe Go query code, and golang-migrate for version-controlled schema migrations. Seeds are organised within their respective feature folders, with a central seeder responsible for executing them.
- **Agent's role:** Asked the coding agent to initialise the PostgreSQL integration, configure database connectivity, migrations and seeding. Reviewed the proposed database tooling, chose sqlc over GORM, and directed the agent to organise seeds within individual feature folders rather than maintaining a central seed-data directory.
- **Looking back:** I would keep the same approach. It provides a good balance between explicit database control and maintainable Go code.



### D3. Seed skills from skills.json with globally unique names

- **When:** day 2
- **Area:** Data, Tooling
- **Context:** Needed initial skills data from the root `skills.json` (100 entries, children sometimes listed before parents) without running the SQL generated ids into conflict.
- **Options considered:** Insert the file ids | let SQL generate ids and resolve parents by name | per-parent unique names with a lookup by name and parent
- **Choice:** SQL-generated ids, parent resolved by name through the repository, skill names globally unique (migration 000002), inserts use `ON CONFLICT (name) DO NOTHING`, one transaction, run by `make seed` (`cmd/seed`) which calls each feature's seeder.
- **Why:** A global unique name makes the parent lookup unambiguous and the seed safe to re-run.
- **Agent's role:** Planning | Spec | Coding
- **Looking back:** Making names global changes API behavior

---

### D4. Add catalogue and programm 

- **When:** day 3
- **Area:** Data, Tooling
- **Context:** Adds Programming concepts into data for language similarity score.
- **Options considered:** Each language have it's own concept | global concept store
- **Choice:** Global concept store
- **Why:** Easier to maintain
- **Agent's role:** Planning | Spec | Coding
- **Looking back:** 
---


### D5. Add steering files

- **When:** day 4
- **Area:** Tooling
- **Agent's role:** Planning 
- **Looking back:** 
---

### D6. Concepts feature and sqlc layout

- **When:** day 4
- **Area:** Architecture, Data, Tooling
- **Context:** The programming concepts catalogue needs database tables and queries next to the existing `skills` feature.
- **Options considered:** Put queries in `features/skills` | second sqlc config file | new feature with its own `db/` and `queries/` and a second `sql` entry in the existing `sqlc.yaml`
- **Choice:** New feature `features/concepts` with its own generated `db/`, and a second `sql` entry in `sqlc.yaml`.
- **Why:** Matches one folder per feature, features do not import each other, and keeps one sqlc config.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D7. Directional similarity mappings

- **When:** day 4
- **Area:** Data
- **Context:** `comparison.json` maps a source construct to a target construct, and 6,808 reverse pairs have different scores each way. 16,296 entries have `target: null`.
- **Options considered:** One row per unordered pair | nullable `target` column | one row per (skill, source, target) and no row when there is no target
- **Choice:** One directional row per (skill, source, target). Entries with a null target are not stored, and a missing mapping means "no equivalent, learn new".
- **Why:** Keeps the data as it is, lookups by source or target need no `OR`, and the unique key stays meaningful because NULLs never collide.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D8. Score column type

- **When:** day 4
- **Area:** Data
- **Context:** Similarity scores are in [0,1] with at most two decimals.
- **Options considered:** `REAL` | `DOUBLE PRECISION` | `NUMERIC` as `pgtype.Numeric` | `NUMERIC(4,3)` with a range check, mapped to `float64` by a sqlc override
- **Choice:** `NUMERIC(4,3)` with `CHECK BETWEEN 0 AND 1`, mapped to `float64`.
- **Why:** Exact decimals in storage and plain floats in Go. Rounding error is below 0.0005.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D9. Numeric concept key with a unique `code`

- **When:** day 4
- **Area:** Data
- **Context:** Concepts are identified by `prog.*` strings in the catalogue, but the brief asked for a numeric key.
- **Options considered:** Keep the string as primary key | numeric key and drop the string | numeric `BIGINT` identity key plus the string kept as `code`
- **Choice:** `programming_concepts.id` is a `BIGINT` identity and the `prog.*` string is stored as `code` (`NOT NULL UNIQUE`).
- **Why:** Numeric foreign keys are smaller and match `skills`. The string stays the identifier in catalogue files and any API.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D10. Concepts seeder matches by natural key with set-based upserts

- **When:** day 4
- **Area:** Data, Tooling
- **Context:** The catalogue seed must be re-runnable, keep IDs of unchanged rows stable, and remove rows that left the catalogue. The catalogue has tens of thousands of mapping rows.
- **Options considered:** Truncate and reload | row-by-row upsert | match on natural keys, set-based upserts with `unnest` arrays, then delete stale rows, all in one transaction
- **Choice:** Natural-key matching, set-based upserts guarded by `IS DISTINCT FROM`, and stale-row deletes, all in a single transaction.
- **Why:** Unchanged rows are not rewritten and keep their IDs, batches keep round trips low, and a failure rolls everything back.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D11. Mapping table uses construct foreign keys and a null target for Empty_Mapping

- **When:** day 4
- **Area:** Data
- **Context:** D7 stored mappings by name and skipped entries with no target. The seeder needs those entries stored and linked to real construct rows.
- **Options considered:** Keep names and skip empty targets | store names and a nullable target name | reshape to construct foreign keys and store `Empty_Mapping` as a null target
- **Choice:** Mapping rows reference constructs by foreign key. An `Empty_Mapping` is stored with a null target construct.
- **Why:** Foreign keys keep the data consistent, and keeping empty mappings preserves the "no equivalent" fact. This replaces the "not stored" part of D7.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D12. Objectives use update then insert, not ON CONFLICT

- **When:** day 4
- **Area:** Data
- **Context:** The unique constraint on objectives is deferrable, and PostgreSQL does not allow a deferrable constraint as an `ON CONFLICT` arbiter.
- **Options considered:** Make the constraint non-deferrable | delete and re-insert all objectives | update matching rows, then insert missing ones
- **Choice:** Update existing rows by natural key, then insert the missing ones, in the same transaction.
- **Why:** Keeps the deferrable constraint and stable IDs, and avoids the `ON CONFLICT` restriction.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D13. React frontend scaffold with feature-based structure

- **When:** day 4
- **Area:** Architecture, Tooling
- **Context:** The demo needs a UI. The backend is feature-based, and the client should be as easy to navigate.
- **Options considered:** Layer mirror of the backend (routes, controllers, services) | feature-sliced folders (`app`, `features`, `layout`, `components`, `theme`) | CORS middleware in Go vs a Vite dev proxy
- **Choice:** Feature-sliced folders with import boundaries enforced by ESLint, Vite + React + TypeScript + styled-components + react-router + Storybook, and a Vite proxy for `/api`.
- **Why:** Feature slices fit React better than backend layer names, lint rules keep the boundaries from drifting, and the proxy leaves the Go server unchanged.
- **Agent's role:** Planning | Spec | Coding
- **Looking back:**
---

### D14. Password hashing with bcrypt

- **When:** day 4
- **Area:** Security
- **Context:** The auth feature stores user passwords and must resist offline cracking if the database leaks.
- **Options considered:** SHA-256 with a salt | argon2id | bcrypt (`golang.org/x/crypto/bcrypt`)
- **Choice:** bcrypt with a per-password salt and a configurable cost, and a constant-time compare on login.
- **Why:** bcrypt is slow by design, well reviewed and needs no hand-written salt handling. argon2id is stronger but needs tuning of memory and parallelism that this scope does not justify.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D15. Access tokens as standard-library HS256 JWTs

- **When:** day 4
- **Area:** Security, Architecture
- **Context:** The API needs stateless access tokens that middleware can verify without a database call.
- **Options considered:** Third-party JWT library | opaque access tokens looked up in the database | HS256 JWT built with `crypto/hmac`, `crypto/sha256` and `encoding/base64`
- **Choice:** A small in-repo JWT implementation using only the standard library, HS256 only, short expiry, signature compared in constant time, and the `alg` header checked against HS256 before any claim is trusted.
- **Why:** Avoids a dependency for a small, fixed format, and pinning the algorithm removes the `alg: none` and algorithm-confusion cases. The signing secret comes from the environment.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D16. Refresh token families with reuse detection

- **When:** day 4
- **Area:** Security, Data
- **Context:** Short-lived access tokens need a way to renew a session, and a stolen refresh token should not stay useful.
- **Options considered:** Long-lived access token | single refresh token per user without rotation | rotating refresh tokens grouped in a family, with reuse detection
- **Choice:** Refresh tokens are random opaque values and only their SHA-256 hash is stored. Each refresh rotates the token inside its family. Presenting an already-rotated token revokes the whole family. Rotation runs in one transaction.
- **Why:** A database leak does not expose usable tokens, and reuse of an old token signals theft, so the session ends for both the thief and the owner. SHA-256 is enough because the tokens are high-entropy random values.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D17. In-memory per-IP token-bucket rate limiting

- **When:** day 4
- **Area:** Security, Architecture
- **Context:** Login, registration and password recovery endpoints can be brute-forced or abused.
- **Options considered:** No limit | limit stored in PostgreSQL | external store such as Redis | in-memory token bucket per client IP in middleware
- **Choice:** An in-memory token bucket per client IP in a middleware, returning 429 in the standard envelope, with idle buckets removed.
- **Why:** Needs no new infrastructure and fits the single-instance demo. Limits are lost on restart and not shared between instances, which is acceptable here.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D18. Cookie-based client auth with in-memory refresh token

- **When:** day 4
- **Area:** Security, Architecture
- **Context:** The web client must stay signed in and recover from an expired access token without JavaScript being able to read or persist either token, which `localStorage` or `sessionStorage` would allow after an XSS bug.
- **Options considered:** Both tokens in browser storage | access token in memory only | refresh token in a second HttpOnly cookie | access token in an HttpOnly cookie with the refresh token held in memory, and `Authorization: Bearer` still accepted for non-browser callers
- **Choice:** Sign-up, sign-in and refresh set the `access_token` cookie (`HttpOnly`, `SameSite=Lax`, `Path=/`, `Secure` from `COOKIE_SECURE`, `Max-Age` equal to the access token TTL, default 30 days). Sign-out clears it. `Authenticate` reads the Bearer header first and falls back to the cookie. Cookie-authenticated POST/PUT/DELETE requests must send `Content-Type: application/json`, otherwise the server returns 415. On the client the refresh token lives in a module-level session store and is lost on reload. On a 401 from a non-auth route, the API client makes one refresh call shared by all concurrent requests (single-flight), then retries the original request once. It skips the refresh when no token is stored, when the retry also returns 401, and for the auth routes.
- **Why:** `HttpOnly` keeps the access token out of reach of scripts, and nothing is written to browser storage. `SameSite=Lax` blocks cross-site POSTs, and the content-type check adds a second CSRF defence because a cross-site HTML form cannot send `application/json`. Single-flight refresh avoids rotating the token several times at once, which the server's reuse detection (D16) would treat as theft and revoke the family. Keeping Bearer support leaves existing API clients and tests unchanged. The 30-day TTL and sign-in after reload keep the demo simple, at the cost of a longer window if the cookie is stolen.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D19. Authenticated sidebar shell with a mobile drawer

- **When:** day 5
- **Area:** Architecture, UI
- **Context:** After sign-in the user needs one frame for the product pages, with navigation, a user menu and logout. The old shell only had a header and a logout button on the dashboard.
- **Options considered:** Keep the header shell and add links | one shell for every route | a separate frame for signed-in routes (sidebar plus content) behind `RequireAuth`, with the header shell kept for sign-in, sign-up and not-found
- **Choice:** `AuthenticatedLayout` renders `AppShell` (sidebar, and below 1024px a top bar with a drawer) under `RequireAuth`. Eight scaffold pages (Overview, My Skills, Learning Paths, Assessments, Progress, Edit Profile, Edit Skills, Account Settings) show a heading and "Hello World!". `/` redirects to `/dashboard`, and `RequireGuest` sends signed-in users to `/dashboard`. Active navigation uses `NavLink` with `end`. The drawer state is derived from the pathname it was opened on, so a route change closes it without an effect. Escape closes the user menu first, then the drawer. Logout always ends on `/signin`, even if the sign-out request fails. No new dependencies.
- **Why:** Mounting the sidebar once above the routes keeps it in place across navigation. Deriving the drawer state avoids a setState-in-effect, and the menu-first Escape matches how people expect nested popovers to close. Inline SVG icons and theme tokens keep the bundle and the styling rules unchanged.
- **Agent's role:** Spec | Coding

---

### D20. Evolve the existing `user_skills` table instead of recreating it

- **When:** day 4
- **Area:** Data, Architecture
- **Context:** The profile page needs each user skill to hold a level (`basic`, `intermediate`, `advanced`) and a `locked` flag. Migration 000011 already created `user_skills` with UUID keys, a `proficiency_level` enum and `years_of_experience`, and a feature and tests already use it.
- **Options considered:** `CREATE TABLE` a new `user_skills` as the brief describes (fails, the table exists) | drop the old table and create a new one (loses rows, rewrites the feature and its tests) | a second table beside it (two sources of truth) | evolve the table with a new migration (000012) that adds `skill_level` and `locked`, maps old levels, and drops the old columns and enum type
- **Choice:** Evolve the existing table in migration 000012. `skill_level` is `VARCHAR(20)` with a CHECK, not an enum. Old levels map `beginner` to `basic`, `intermediate` stays, and `advanced` and `expert` become `advanced`. `locked` defaults to `FALSE`. `proficiency_level`, `years_of_experience` and the enum type are dropped. The down migration restores them and maps `basic` back to `beginner`.
- **Why:** Existing rows, keys, constraints, trigger, feature code and tests are kept, and no data is lost on up. The old fields have no client consumer. The down migration cannot recover years of experience, so that column returns as NULL.
- **Agent's role:** Spec | Coding
- **Looking back:**

---

### D21. Learning path tables follow the existing key types and enforce ownership in SQL
- **When:** day 4
- **Area:** Data, Architecture
- **Context:** The brief proposes `user_path` and `user_path_tasks` with `BIGSERIAL` keys and `user_id BIGINT`. In this schema `users.id` is `UUID`, and the other tables use `BIGINT GENERATED ALWAYS AS IDENTITY` and a `set_updated_at` trigger. The concepts table is `programming_concepts`.
- **Options considered:** Copy the brief literally (the `user_id` foreign key fails on a UUID target) | match the existing types and conventions | check ownership in a service layer only | check ownership inside each SQL statement
- **Choice:** Migrations 000013 and 000014 use `user_id UUID`, identity keys, `skill_id` and `concept_id` as `BIGINT`, and the `updated_at` trigger. Every task query joins `user_path` and filters on `user_id`, so a non-owner gets no row. `UpdateUserPath` sets `completed = true` only when the path has no incomplete task, in the same statement. Nothing completes a path automatically. Queries live in `features/learning_paths/queries`, and the five `testdb` helpers and two down-migration lists in tests drop the new tables first.
- **Why:** The foreign key types must match their targets. Ownership in the statement removes a check-then-write race and keeps the rule in one place. A manual completion that ignores open tasks would leave a path and its tasks disagreeing.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D22. Two read-only learning path endpoints, and the listing filter on the client
- **When:** day 5
- **Area:** Architecture, API, UI
- **Context:** The Learning Paths page needs the skills with `can_tutor`, the user's `user_path` rows and the user's `user_skills`. Only the last had an HTTP route. `/api/skills` has no auth and does not expose `can_tutor`, and `user_path` had only SQL queries.
- **Options considered:** Add a `can_tutor` filter to `/api/skills` | filter in the browser from all skills (the field is not exposed) | a new authenticated `learning_paths` feature with read-only routes
- **Choice:** `GET /api/v1/learning-paths/skills` and `GET /api/v1/users/me/paths` in the `learning_paths` feature, following the `user_skills` layout. The user comes from the token, never from a parameter. The client reads `user_skills` from the existing route. The client removes started and held skills from Explore Skills in `splitSkills`, so no skill shows in both sections. The detail routes `/learning-path/path/:pathId` (a `skills.id`) and `/learning-path/user/:userPathId` (a `user_path.id`) look the item up in the list responses, and progress on the detail page is a fixed placeholder.
- **Why:** The skills feature stays public and unchanged. Deriving the user from the token avoids reading another user's paths. Separate route parameters keep `skill_id` and `user_path_id` from being confused. No detail endpoint is needed until tasks and real progress exist.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D23. Nullable `skills.language_slug` links a skill to the mapping data

- **When:** day 5
- **Area:** Data
- **Context:** The similarity mapping table names languages as text (`javascript`, `python`). Nothing connected a `skills` row to that text, so the gap analysis could not tell which skill is "JavaScript".
- **Options considered:** Match on `skills.name` | a separate lookup table | a nullable column on `skills`
- **Choice:** Migration 000015 adds `language_slug TEXT NULL` with a format CHECK (`^[a-z0-9+#_-]+$`) and a partial unique index, so two skills never share a slug and many skills may have none. The seed file carries the slug, and a re-seed updates existing rows. Only the 12 languages in the mapping data get a slug.
- **Why:** Names can change or collide with display text, while a slug is a stable key. A column avoids a join table for a one-to-one fact, and a skill without a slug is simply not a language.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D24. Skill gap analysis as its own `skill_gap` feature

- **When:** day 5
- **Area:** Architecture
- **Context:** The analysis reads skills, user skills, concepts and mappings and writes nothing. `learning_paths` already owns path execution and its tables.
- **Options considered:** Extend `features/learning_paths` | one shared analysis package | a new read-only feature with its own sqlc entry and one route
- **Choice:** `features/skill_gap` with `GET /api/v1/learning-paths/gap-analysis`, its own queries in `queries/skill_gap.sql`, and a matching client feature `skill-gap`. A test fails if its SQL contains `INSERT`, `UPDATE`, `DELETE`, `user_path` or `user_path_tasks`. The result is computed per request and not stored.
- **Why:** Features may not import each other, so a separate feature cannot grow ties to path code. A computed result cannot go stale when the user edits skills. The URL stays under `learning-paths` because the analysis feeds a learning path.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D25. Candidate selection in SQL, own target skill decided in Go

- **When:** day 5
- **Area:** Architecture, Data
- **Context:** For each of about 340 concepts, the best mapping row must be chosen among the user's source languages. The mapping table holds up to 87,000 rows. A language has no mapping row to itself, so a user who already knows the target language has no row to match.
- **Options considered:** Load all mapping rows and choose in Go | one query per concept | one query with `LEFT JOIN LATERAL ... ORDER BY ... LIMIT 1` per concept
- **Choice:** One query returns one row per concept with its best candidate or none. The candidate is the highest `overall_similarity`, then the highest source level, then the lowest source skill id, restricted to sources whose level is at or above the concept level and to rows with a target construct. Source resolution (highest level per language) and classification stay in Go. Before using a mapping row, the service checks the user's own target skill: if its level is at or above the concept level, the concept is `ignore` with the own skill as source.
- **Why:** The database returns about 340 rows instead of tens of thousands, and the ordering rule sits in one query that a property test compares with a Go reference. Precedence of the own skill is a rule about the user, not about a mapping row, so it belongs in the service where it is easy to test.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D26. Skill catalogues use the concept schema, and `supported` holds skill slugs

- **When:** day 5
- **Area:** Data, Architecture
- **Context:** React.js and SQL need concepts that do not belong in the language-independent programming catalogue, and the brief asks for consistent structures.
- **Options considered:** A different schema per skill | a `skill` field holding one slug | the same schema plus `supported` (a list of slugs from `skills.json`, `"*"` for universal) and `learning_order`
- **Choice:** One schema with two new fields. `supported` uses `language_slug` values and `"*"`. The loader accepts files without the fields during the transition, with defaults and warnings, and `Entry.Catalogue` records the source root.
- **Why:** The parser, validators and seeder work on both catalogues without branches. An explicit `"*"` cannot be confused with a forgotten value.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D27. The database stays the runtime source, and the seeder loads all catalogue roots

- **When:** day 5
- **Area:** Architecture, Data
- **Context:** The skill gap feature already reads concepts from `programming_concepts`. Skill catalogues must reach it.
- **Options considered:** Read catalogue files in the service | a second table for skill concepts | the same table with a `catalogue` column, filled by a seeder that validates every root first
- **Choice:** One table with `catalogue`, `supported` and `learning_order` columns. The seeder discovers and validates all roots before it writes anything.
- **Why:** The service keeps working on database rows, and an invalid catalogue never reaches the database.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D28. Learning order is computed, with `learning_order` as the tie-break

- **When:** day 5
- **Area:** Architecture
- **Context:** Concepts from two catalogues need one sequence, and a hand-numbered global order cannot stay correct across both.
- **Options considered:** One global number per concept | sort by level and name | topological sort over prerequisites and parents, ready concepts picked by `(level, catalogue rank, learning_order, id)`
- **Choice:** The service computes the order. A dependency cycle returns all concepts by key and logs a warning.
- **Why:** Dependencies are already in the data, and values in different catalogues need no coordination.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D29. `target_skill_id` is optional, and the concept set follows the target's chain

- **When:** day 5
- **Area:** API, Architecture
- **Context:** The brief describes a user-based path with no target. With a target, filtering by the user's skills would hide Go concepts from a Python developer who wants to learn Go.
- **Options considered:** Keep the target required | filter by the user's skills in every case | optional target, where a target selects its own slug chain and no target uses the user's skills
- **Choice:** Optional target. A user with no skills gets every concept, and a user whose skills have no slug gets universal concepts only.
- **Why:** It serves both flows and keeps the mapping-based status when a target is given.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D30. Tasks are seeded into `concept_tasks`, and path rows reference them by `task_id`
- **When:** day 5
- **Area:** Data, Architecture
- **Context:** Each concept has a `task.json`. A user's path must point at the seeded task and track completion per task, without copying task content into user rows.
- **Options considered:** Copy task fields into `user_path_tasks` | replace `concept_id` with `task_id` | add a nullable `task_id` beside `concept_id`, with a composite foreign key `(task_id, concept_id)`
- **Choice:** New `concept_tasks` table keyed by a stable `code` (`<concept id>.task`), upserted by the seeder. `user_path_tasks` keeps `concept_id` and gains a nullable `task_id` and a `sequence`. A removed task sets `task_id` to NULL and keeps the row and its completed flag. One `task.json` holds one task, and the schema allows several per concept.
- **Why:** Upserting by code keeps task ids stable across repeated seeding. The composite key stops a row from pointing at another concept's task. Nullable `task_id` keeps rows created before the table existed.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D31. Record task completion time in a nullable `completed_at`, with a check constraint

- **When:** day 5
- **Area:** Data
- **Context:** The learning path overview shows when each task was completed and the last activity on a path. `user_path_tasks` only had a `completed` flag and `updated_at`, which changes on any edit.
- **Options considered:** Use `updated_at` as the completion time | a separate completion events table | a nullable `completed_at` column on `user_path_tasks`
- **Choice:** Migration 000018 adds `completed_at TIMESTAMPTZ NULL`, backfills it from `updated_at` for completed rows with the `updated_at` trigger paused so the backfill does not rewrite `updated_at`, and adds the check `completed OR completed_at IS NULL`. The down migration drops the constraint and the column.
- **Why:** `updated_at` also moves when a task is reopened or reordered, so it cannot answer "when was this completed". One column keeps the data next to the flag, and the check stops an open task from holding a completion time. The backfill is an approximation for rows completed before the column existed.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D32. Dashboard streak counts `completed_at` days in the user's time zone, aggregated on the server
- **When:** day 5
- **Area:** API, Data, Architecture
- **Context:** The dashboard needs statistics, a learning streak and a weekly activity view. The brief suggested `updated_at` of completed tasks as the activity signal. `updated_at` also changes when a task is reopened, so it would count unrelated updates. The "local calendar day" depends on the user's time zone.
- **Options considered:** Use `updated_at` | use `completed_at` (D31) | return raw timestamps and compute the streak in the browser | return aggregates from one endpoint
- **Choice:** `GET /api/v1/users/me/dashboard?tz=<IANA name>` in the `learning_paths` feature. It runs two queries: per-path task counts with last completion and next task, and the distinct local days of `completed_at` (`AT TIME ZONE`). The service computes the stats, the current and longest streak and the Monday to Sunday week. An unknown zone gives 422. A streak stays alive until the end of the day after the last learning day. No new tables or columns.
- **Why:** `completed_at` is set only on completion and cleared on reopen, so only real completions count. The server sends a few counters instead of every task, and every query filters by the caller's user id.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D33. Snippets table seeded from `snippets.json`

- **When:** day 5
- **Area:** Data
- **Context:** Quiz options point at code examples in `snippets.json`. The seeder skipped these files, so the server could not show code or build explanations.
- **Options considered:** Read the files at request time | embed the code in each task's `multiple_choice` | a `concept_snippets` table filled by the seeder
- **Choice:** Migration 000019 adds `concept_snippets`, unique per concept and language, with not-blank checks, a foreign key to the concept and the `updated_at` trigger. The seeder upserts rows in batches and deletes stale ones, and a blank `code` or `description` fails the plan with the concept code. Options reference snippets by concept and language.
- **Why:** The service keeps reading only database rows (D27), re-seeding is idempotent, and one stored snippet serves every option that points at it.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D34. Verification endpoints replace the PUT completion endpoint

- **When:** day 5
- **Area:** API, Architecture
- **Context:** `PUT .../tasks/{taskId}` let a client mark a task done without showing any understanding, and a progress check should prove it.
- **Options considered:** Keep `PUT` beside a quiz | verify on the client and keep `PUT` | add `GET .../question` and `POST .../answer` and retire `PUT`
- **Choice:** `GET /api/v1/users/me/paths/{pathId}/tasks/{taskId}/question` returns the question and options. `POST .../answer` takes `{option_id}`, returns the verdict and explanation, and only a correct answer completes the task, in one transaction with the path sync. Completion keeps the first `completed_at`, and a wrong answer changes nothing. `PUT` on the task route now answers 405. A path or task the user does not own returns the same 404. An unknown option id returns 422. The task overview gains a `detail` object.
- **Why:** The server holds the verdict, so progress cannot be set by a request that skipped the check. Retiring `PUT` closes the bypass, and the shared 404 does not reveal other users' ids.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D35. Question selection by language, and the answer never leaves the server

- **When:** day 5
- **Area:** API, Security
- **Context:** A task can carry questions in several languages, and the response must not reveal which option is right.
- **Options considered:** Return every question | choose on the client | choose on the server by language with a fallback | send the correct option and trust the client
- **Choice:** `selectQuestion` picks the question in the skill's language, then in the task's reference language, otherwise `ErrQuestionNotFound` (404). Options go out as `id` and `code` only. `answer` and `multiple_choice` are never selected into response types. The explanation comes from the snippet of the option the user chose, and the correct option is compared in the service.
- **Why:** The target skill's language is the one the user is learning, and the reference language is a defined second choice. Keeping the answer in the database row and out of response types means no response can leak it, which property tests check.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D36. Task order is enforced on the server with 403 and `current_task_id`
- **When:** day 5
- **Area:** API, Security
- **Context:** The workspace opens one task per page. A learner could type the URL of a later task, and a client-only lock would not stop a direct API call.
- **Options considered:** Hide locked tasks in the client only | respond 404 for locked tasks | respond 403 with the id of the current task
- **Choice:** The server computes the access of each task (`locked`, `current`, `completed`) from the existing order. The task overview, question, answer and submission endpoints answer 403 "Complete your current task first" for a locked task, with `current_task_id` in `data`. The response carries no task content, and nothing is changed.
- **Why:** The rule holds for every caller. 403 tells the client the task exists and lets it send the learner to the task to finish first, which 404 would hide.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D37. Code submissions are stored as `pending` and never complete a task
- **When:** day 5
- **Area:** Data, API
- **Context:** Code-writing tasks need a place to send source code, but no verification of that code exists yet.
- **Options considered:** Mark the task complete on submit | do not store code until verification exists | store each submission as `pending` and leave completion alone
- **Choice:** A new `task_submissions` table (migration only adds the table) stores the code, language and a status limited to `pending`, `verified` and `rejected`. This feature creates only `pending`, and `completed` and `completed_at` stay unchanged.
- **Why:** Completing on submit would let anyone skip a task by sending any text. Storing the code now means a later verification step can read it and set the status without a data change.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D38. Multiple choice is the interim verification rule for code-writing tasks
- **When:** day 5
- **Area:** Product, API
- **Context:** Every task in the catalogue has a multiple-choice question per language, and code verification is out of scope. A code-writing task with no way to finish would block the learner at the current task, because of D36.
- **Options considered:** Leave code-writing tasks uncompletable | complete on submission | keep the correct multiple-choice answer as the only verification rule and show it beside the editor
- **Choice:** A correct multiple-choice answer remains the only way to set Verified_Completion, including for code-writing tasks. The workspace shows the question next to the editor.
- **Why:** The learner can always progress, and the server still decides completion. The rule is replaced when code verification exists.
- **Agent's role:** Spec | Coding
- **Looking back:**
---

### D39. CodeMirror 6 as the code editor
- **When:** day 5
- **Area:** UI, Tooling
- **Context:** The workspace needs an editor with syntax highlighting, line numbers, a monospaced font and indentation. No editor library is installed in `apps/client`.
- **Options considered:** A plain `textarea` | Monaco editor | CodeMirror 6
- **Choice:** CodeMirror 6 (`@codemirror/*` packages) wrapped in a reusable `CodeEditor` component in `src/components`, with language support loaded per selected language.
- **Why:** It is modular and much smaller than Monaco, works with React 19 and keyboard and screen readers, and a `textarea` has no highlighting.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
Optional: known limitations, shortcuts you took because of the five-day window, or what you'd build next.
### D40. LLM access through goai behind `internal/llm`, chats kept out of the database
- **When:** day 5
- **Area:** Architecture, Agent feature
- **Context:** The learning assistant needs one LLM integration that other AI features can reuse, must work with OpenAI-compatible servers, Anthropic and Gemini, and must not store learner conversations.
- **Options considered:** Call each provider's HTTP API by hand | one SDK with provider packages (`goai`) | persist chats in new tables
- **Choice:** `github.com/zendev-sh/goai` behind `internal/llm` (`NewModel` from env settings, `Service.Generate` with a timeout and mapped errors). The model is built once at startup. An empty `LLM_MODEL` switches the assistant off and its endpoint answers 503, so the rest of the app still runs. The browser holds the conversation and sends it with each request, and the server limits message count and length. `goai` needs Go 1.25, so `go.mod` moves from 1.23 to 1.25.0.
- **Why:** One SDK removes three hand-written clients and gives timeouts and retries. Stateless chats need no tables and hold less learner data. Provider text is logged on the server and never returned, so a failing LLM shows a short retryable error and keeps the task page usable.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D41. The assistant is its own feature, fed by an adapter over the learning_paths service
- **When:** day 5
- **Area:** Architecture, Security
- **Context:** The assistant must know the task, concept and learner level, only for tasks the learner may open, and features must not import each other.
- **Options considered:** Add the endpoint inside `learning_paths` | let the client send the task text | new `learning_assistant` feature with a `TaskSource` interface wired in `app`
- **Choice:** `features/learning_assistant` defines `TaskSource`. `app/assistant_source.go` implements it with `GetTaskOverview` and `GetOverview` of the existing service, so path ownership and task locking come from one place (404 for foreign paths, 403 with `current_task_id` for locked tasks). The request carries only messages, code and language. Task facts come from the server, learner code goes only into the last user message, and the system prompt is built from the prompt files.
- **Why:** A client-supplied description could be forged to steer the model. Reusing the task service avoids a second copy of the access rules.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D42. Skill analysis feeds the path page live, with three classifications and no new tables
- **When:** day 5
- **Area:** Architecture, Product
- **Context:** The path page showed every gap concept as one list. It needed the three classes `no_need`, `adapt` and `new`, personalised task counts and durations, and an analysis that is never mixed up with other learners.
- **Options considered:** Store the analysis in new tables | second classifier in `learning_paths` | fold the existing skill gap statuses (`ignore`, `adapt_and_fill_gaps`, other) and compute the view on each request
- **Choice:** The overview carries an `analysis` section built from the existing skill gap result: `ignore` is `no_need`, `adapt_and_fill_gaps` is `adapt`, anything else is `new`. The skill gap already weighs similarity, the learner's level and the concept level, so a mapping alone never gives `no_need`. Task generation is unchanged and still skips `ignore`. Durations are derived per request: `adapt` tasks count half (rounded up per task), the stored `estimated_minutes` is never changed, and the client only formats numbers.
- **Why:** The analysis is cheap, deterministic and scoped to the signed-in user, so storing it adds staleness (a changed profile) and no benefit. One classifier keeps the skill gap page and the path page consistent. Start stays idempotent, so revisits create no tasks and apply no discount twice.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D43. Path assistant is keyed by skill and builds its context on the server
- **When:** day 5
- **Area:** Agent feature, Security
- **Context:** The path page exists before a path is started (preview by skill id) and after (by path id). The assistant must work on both and must not trust client-sent facts.
- **Options considered:** Send the analysis from the browser | one endpoint per page type | one endpoint by target skill that reads the caller's own overview
- **Choice:** `POST /api/v1/learning-paths/{skillId}/assistant/chat` takes only the messages. The server loads the caller's overview for the skill (started path or preview) through an adapter in `app`, lists at most 25 concepts per class in the prompt plus the full counts, and the prompt forbids inventing skills, numbers or durations. Chats stay in the browser. An LLM failure shows a retryable error and leaves the analysis visible.
- **Why:** Reusing the learning_assistant feature, `internal/llm` and the prompt files avoids a second LLM client. Server-side context cannot be forged, and the preview case needs no path id.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D44. Password change is an auth endpoint that rotates the session
- **When:** day 5
- **Area:** Security, Architecture
- **Context:** The settings page needs a change-password form. Auth only had the email reset flow. A wrong current password must not look like an expired session to the client, which refreshes and retries on 401.
- **Options considered:** Reuse the reset flow with a token | new `PUT /users/me/password` in the profile feature | `POST /api/v1/auth/change-password` in the auth service, which already owns hashing, policy and tokens
- **Choice:** `POST /api/v1/auth/change-password` takes `current_password` and `new_password` for the authenticated user. One transaction verifies the current password, applies the signup policy, stores a new bcrypt hash, revokes every refresh token and issues a new session, which the client keeps. A wrong current password answers 422, not 401. Passwords are never logged or returned.
- **Why:** One place owns password rules and hashing, other devices are signed out after a change, and the current device stays signed in. 422 avoids a pointless refresh-and-retry.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
### D45. Skill picker adds several skills through the one-skill endpoint
- **When:** day 5
- **Area:** Architecture, UX
- **Context:** The new picker selects many skills at once. The server only has `POST /users/me/skills` for a single skill, and the spec asks to reuse existing endpoints.
- **Options considered:** New bulk endpoint with a transaction | one request per skill with the outcome reported per skill
- **Choice:** The client sends one request per selected skill at the basic level and reports which ones failed. Skills that were saved stay saved, failed ones stay selected with the reason. The popular list only orders skills the server's available-skills endpoint returned.
- **Why:** The skills are independent rows, so there is no all-or-nothing rule to protect. This avoids a new endpoint and a second catalogue. A bulk endpoint is the next step if partial failures turn out common.
- **Agent's role:** Spec | Coding
- **Looking back:**
---
