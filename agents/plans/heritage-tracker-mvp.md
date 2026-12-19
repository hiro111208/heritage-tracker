# Heritage Tracker MVP Implementation Plan

**Status:** Draft  
**Date:** 2026-12-20  
**Source requirements:** `docs/product-requirements.md`  
**Related baselines:** `docs/architecture.md`, `docs/database.md`, `docs/openapi.yaml`, `docs/testing-strategy.md`, `docs/development-guide.md`

This plan covers the first complete product release. Implementation must not start until this plan is accepted.

## 1. Overview

Heritage Tracker is an English-only web application for browsing UNESCO World Heritage properties and recording a personal visited history.

Unauthenticated users can list, search, filter, and open property details. Authenticated users sign in with Google through Supabase Auth, mark properties visited, remove that status, and view their visited list. The visited count UI is deferred; the statistics API is still implemented.

The release includes:

- React + TypeScript + Vite frontend with MUI
- Go `net/http` REST API
- PostgreSQL schema, migrations, and catalogue import
- JWT verification, user-data isolation, and baseline security headers
- Unit, integration, HTTP, frontend, and Playwright tests
- Docker Compose for local run
- GitHub Actions CI, including E2E on every pull request
- A first public deploy on free-tier hosting candidates, after current plan limits are rechecked

The repository currently contains documentation, OpenAPI, a Swagger Compose service, and a Go module stub. There is no application source yet.

## 2. Background

### 2.1 Product intent

Users need a simple catalogue of World Heritage properties and a private record of which properties they have visited. The MVP stores only visited state. It does not store visit dates, memos, photos, comments, or social features.

### 2.2 Current repository state

| Area | Current state |
| ---- | ------------- |
| Product requirements | Draft v0.6 |
| Architecture, database, OpenAPI, testing strategy | Accepted baselines |
| Backend | `go.mod` / `go.sum` only; `pgx` is present as an indirect dependency |
| Frontend | Not created |
| Docker Compose | Swagger UI only |
| CI | Not created |
| Application data | Not loaded |

### 2.3 Confirmed interview decisions

These decisions override or complete the written baselines where the baselines were silent or incomplete.

| Topic | Decision |
| ----- | -------- |
| Architecture layout | Follow `docs/architecture.md` and `agents/rules/backend.md`. Treat the TypeScript `src/features/` layout in `agents/rules/architecture.md` as non-applicable to this Go/React repo. |
| Detail visited state | `GET /sites/{siteID}` uses optional auth and returns `visited`. |
| Invalid token on detail | If a Bearer token is present but invalid, return `401`. |
| Mark / unmark surfaces | Catalogue cards and the detail modal. |
| Detail display | Property details open in a modal on the catalogue or visited list. Opening the modal does not change the URL. |
| Legacy detail links | `/sites/:siteID` redirects to the catalogue and opens that property's modal. |
| Visited count UI | Deferred. `GET /me/statistics` is implemented and tested. |
| Search wildcards | Escape `%` and `_` so they match literally. |
| Keyword validation | Trim whitespace. Empty after trim means no filter. Reject length > 100 with `400`. |
| Unknown country code | Well-formed unknown code such as `ZZ` returns `200` with an empty list. |
| Country code case | Accept `jp` or `JP`; normalize to uppercase. |
| Page past the end | `200` with empty `data` and real pagination totals. |
| Invalid numeric params | `page=abc`, `limit=0`, `siteID=-1` return `400 VALIDATION_ERROR`. |
| JWT verification | Supabase JWKS, asymmetric keys, cache keys, validate signature, `exp`, `iss`, and `aud=authenticated`. |
| JWKS unavailable | Fail closed: protected requests return `401`. Public catalogue reads without a token remain available. |
| RLS | Not the MVP security boundary. Every visited query is scoped by the verified JWT user id. |
| Rate limiting | Out of scope. Rely on host defaults, pagination caps, and keyword length. |
| Session storage | Official Supabase JS client defaults. Never put tokens in logs or URLs. |
| Local database | PostgreSQL in Docker Compose. Tests never use hosted Supabase. |
| Local `auth.users` | Minimal stub table in local/test migrations only. |
| Migrations | Plain SQL applied with `golang-migrate`. |
| Catalogue data | Repeatable CSV importer plus a small test fixture. Full CSV is not committed. CSV will be provided before importer work. |
| Search UX | Search runs on button click, not as the user types. Later answers override the earlier live-search choice. |
| URL state | `keyword`, `country`, and `page` live in the URL query string. |
| Search history | Push a history entry when Search is submitted and when the page changes. |
| Country filter timing | The Search button applies the current keyword and selected country together. |
| Unauthenticated visited page | Show a sign-in prompt. Do not call visited APIs. |
| After sign-in | Return to the previous page, including catalogue filters. |
| UI kit | MUI. |
| Data fetching | Plain `fetch` and React state/effects. No TanStack Query. |
| Visited toggle UI | Wait for the API. On failure, keep the previous state and show an error. |
| Pagination UI | Previous/Next plus `Page X of Y`. Disable buttons at the ends. |
| Empty / error UI | Explicit loading, empty, and retryable error states. |
| Country display order | English country name ascending. |
| PUT/DELETE body | Ignore any request body. |
| XSS | Render catalogue fields as React text. Never use `dangerouslySetInnerHTML`. |
| Security headers | Baseline: `X-Content-Type-Options: nosniff`, frame denial, referrer policy. No custom CSP in this release. |
| Test auth | CI/local tests mint JWTs with a test key pair. Production verifies only Supabase JWKS and has no test login route. |
| E2E in CI | Playwright runs on every pull request. |
| Compose | PostgreSQL, Go API, frontend, and Swagger UI. |
| Health | Public `GET /healthz` pings PostgreSQL. `200` if healthy, `503` if the DB ping fails. No internal details. |
| Observability | Structured `slog` only. |
| Deploy | Include a first public deploy. Create or confirm hosting accounts during deploy. Apply migrations and import as documented manual release steps. |
| OpenAPI | Update `docs/openapi.yaml` before or with the implementation. |
| Supabase project | Create during implementation, using documented environment variables. |

### 2.4 Baseline conflicts resolved for this plan

- `agents/rules/architecture.md` describes a TypeScript feature-folder backend. This plan follows the accepted Go layered architecture instead.
- `agents/rules/logging.md` refers to `src/lib/logging/`. This plan uses Go `log/slog` as specified in `docs/architecture.md`.
- `agents/rules/testing.md` has empty command tables. This plan follows `docs/testing-strategy.md`.
- FR-009 remains a Should requirement. The statistics API is in scope; the count UI is out of scope for this release.

## 3. Detailed Design

### 3.1 System context

``` text
Browser
  |
  | HTTPS / JSON + optional or required Supabase access token
  v
React + TypeScript + Vite + MUI
  |
  | REST /api/v1
  v
Go API (net/http)
  |-- JWT middleware (JWKS)
  |-- handlers / services / repositories
  v
PostgreSQL
  |-- world_heritage_sites
  |-- countries
  |-- site_countries
  |-- visited_sites

Supabase Auth <--- Google OAuth
```

Production candidates, to be revalidated against current free-tier limits:

- Frontend: Cloudflare Pages
- API: Render
- Database and Auth: Supabase

### 3.2 Repository layout

``` text
heritage-tracker/
  backend/
    cmd/api/main.go
    cmd/import-catalogue/main.go
    internal/
      config/
      domain/
      repository/
      postgres/
      service/
      handler/
      middleware/
      router/
    migrations/
    tests/
    Dockerfile
    go.mod
  frontend/
    src/
      app/
      features/auth/
      features/catalogue/
      features/site-detail/
      features/visited/
      components/
      api/
    Dockerfile
  docs/
  agents/plans/
  docker-compose.yaml
  .github/workflows/ci.yml
```

Backend dependency direction remains:

``` text
handler -> service -> repository interface
                         ^
                         |
                  postgres adapter
```

Frontend uses package-by-feature with MUI. Shared UI belongs in `frontend/src/components/`. API calls belong in `frontend/src/api/`. React components are arrow functions.

### 3.3 API contract changes

Update `docs/openapi.yaml` before coding the affected handlers.

Required contract updates:

1. `GET /sites/{siteID}`
   - Optional auth, same rule as `GET /sites`
   - Response includes `visited`
   - Invalid supplied Bearer token returns `401`
2. Keyword search documents literal matching after escaping `%` and `_`
3. Keyword max length 100 after trim
4. Country codes are case-insensitive and normalized to uppercase
5. Unknown well-formed country codes return an empty list
6. `GET /healthz` is added as a public operation
7. `GET /sites/{siteID}` documents `visited: false` for anonymous callers

Unchanged contract points that implementation must still honor:

- Base path `/api/v1`
- Pagination defaults: `page=1`, `limit=20`, `limit` range `1..100`
- Zero results: `totalPages = 0`
- Error envelope with `VALIDATION_ERROR`, `UNAUTHORIZED`, `NOT_FOUND`, `INTERNAL_SERVER_ERROR`
- User ids never accepted from client input
- `PUT` and `DELETE /me/visited-sites/{siteID}` are idempotent and return `204`
- `DELETE` of a missing property or missing visited row returns `204`
- Visited list sort: `created_at DESC`, then `site_id ASC`
- Catalogue sort: `name ASC`, then `id ASC`
- Countries list sort: English name ascending

### 3.4 Authentication and authorization

1. Frontend completes Google OAuth through the Supabase JS client.
2. Frontend sends `Authorization: Bearer <access_token>` on protected calls and on optional-auth catalogue/detail calls when a session exists.
3. Middleware verifies the JWT with cached Supabase JWKS.
4. Required claims: valid signature, unexpired `exp`, configured issuer, `aud=authenticated`, UUID `sub`.
5. Verified user UUID is stored in request context.
6. Handlers pass that UUID to services. Repositories constrain personal reads and writes by that UUID.
7. Client-supplied `user_id` is ignored if present and is never part of the public contract.

Auth modes:

| Endpoint | Auth |
| -------- | ---- |
| `GET /healthz` | Public |
| `GET /countries` | Public |
| `GET /sites` | Optional |
| `GET /sites/{siteID}` | Optional |
| `GET /me/visited-sites` | Required |
| `PUT /me/visited-sites/{siteID}` | Required |
| `DELETE /me/visited-sites/{siteID}` | Required |
| `GET /me/statistics` | Required |

Optional-auth rules:

- No `Authorization` header: treat as anonymous; `visited=false`
- Valid Bearer token: personalize `visited`
- Present but invalid Bearer token: `401`

JWKS rules:

- Fetch keys from the configured JWKS URL
- Cache keys in memory
- Refresh on unknown `kid` and on a bounded cache TTL
- If keys cannot be fetched and no usable cached key exists, protected requests fail closed with `401`
- Do not log tokens, JWKS payloads, or authorization headers

Production must not accept the CI/local test signing keys. Test keys are enabled only when `APP_ENV` is `development` or `test` and a dedicated test JWKS/config is present.

### 3.5 Database

Use the accepted DDL in `docs/database.md`, applied as versioned `golang-migrate` files.

Local and test databases also create:

``` sql
CREATE SCHEMA IF NOT EXISTS auth;
CREATE TABLE IF NOT EXISTS auth.users (
    id UUID PRIMARY KEY
);
```

Production uses real Supabase `auth.users` and does not apply the stub.

Search SQL:

- Parameterized `ILIKE`
- Escape `\`, `%`, and `_` in the user keyword
- Use `ESCAPE '\'`
- Combine with country filter using `EXISTS` on `site_countries`
- For authenticated catalogue/detail reads, compute `visited` with `EXISTS` on `visited_sites` scoped to the verified user id

Visited writes:

- Insert: `INSERT ... ON CONFLICT (user_id, site_id) DO NOTHING`
- Delete: `DELETE ... WHERE user_id = $1 AND site_id = $2`
- Mark visited for a missing site: `404`
- Unmark is idempotent even if the site id does not exist

The API connects with a server-side database URL. RLS is not relied on. Database credentials stay on the server.

### 3.6 Catalogue import

`backend/cmd/import-catalogue` is a separate CLI, not part of API startup.

Rules:

- Wait until the real UNESCO CSV is provided
- Parse with a CSV parser; do not split on commas
- Inspect multi-country delimiters and confirm States Parties align with ISO codes
- Map columns as documented in `docs/database.md`
- Upsert by `unesco_id` so the import is repeatable
- Load countries before site-country rows
- Fail on unknown categories or misaligned country lists
- Do not commit the full CSV
- Commit a small fixture used by tests and local demo data

Importer work is blocked until the CSV is provided. Fixture-based API and UI work can proceed before that.

### 3.7 Backend behavior details

Validation:

- Trim `keyword`; empty means no name filter
- `keyword` longer than 100 characters: `400`
- `country` omitted or empty: no country filter
- `country` must be two letters after trim; otherwise `400`
- Normalize country code to uppercase
- `page` and `limit` must be integers in range; otherwise `400`
- `siteID` must be a positive integer; otherwise `400`

List responses always include deterministic order and a `pagination` object.

`GET /healthz`:

- No auth
- Ping PostgreSQL with the request context
- Success: `200` and a small JSON body such as `{"status":"ok"}`
- DB failure: `503` and a generic body such as `{"status":"unavailable"}`
- Do not return driver errors

HTTP server:

- Timeouts for read, write, and idle
- Graceful shutdown
- Close the DB pool on shutdown
- CORS allowlist from `CORS_ALLOWED_ORIGINS`
- Baseline security headers on API responses
- JSON error writer that never leaks SQL, stack traces, or credentials

Logging:

- `log/slog`
- Log unexpected errors and auth/config startup failures
- Do not log access tokens, cookies, or raw personal data
- Include request id when practical

### 3.8 Frontend design

Routes:

| Path | Page |
| ---- | ---- |
| `/` | Catalogue |
| `/visited` | Visited list |
| `/sites/:siteID` | Redirect to `/` and open that property's detail modal |

The dedicated property detail page is removed. Catalogue and visited-list selections open a modal on the current page.

Catalogue:

- MUI cards showing name, countries, category, and visited status when signed in
- Keyword field, country dropdown, and Search button
- Search click writes `keyword`, `country`, and `page=1` to the URL and fetches
- Changing page keeps the applied URL filters
- Previous/Next and `Page X of Y`
- 20 items per page
- No images
- URL is the source of truth for `keyword`, `country`, and `page`, so refresh and shared links restore results
- Selecting a card opens the property detail modal and leaves the catalogue URL unchanged

Detail modal:

- Opens from a catalogue card or a visited-list item
- Does not change the current path or query string
- Loads `GET /sites/{siteID}`
- Name, countries, category, inscription year, short description, description, justification
- Nullable fields are omitted or shown as unavailable; they are not rendered as the string `null`
- Signed-in users can mark or unmark visited
- Catalogue text is rendered as plain text
- Shows loading, not-found, and retryable error states inside the modal
- Closes with a close control, Escape, or a backdrop click
- Browser Back does not close the modal, because the URL did not change
- Refresh closes the modal
- After sign-in, return to the previous list URL; do not restore an open modal, because the modal is not part of the URL
- `/sites/:siteID` redirects to `/` and opens that property's modal through in-app navigation state, without keeping the site id in the address bar

Visited list:

- Signed-in users see their visited properties, paginated
- Selecting a visited item opens the same detail modal and leaves the visited-list URL unchanged
- Signed-out users see a sign-in prompt
- Empty list shows an explicit empty state

Auth UI:

- Header sign-in / sign-out
- Google sign-in through Supabase
- After sign-in, return to the previous in-app location
- Session uses the Supabase client default persistence

Visited toggle:

- Disable the control while the request is in flight
- Update UI only after `204`
- On failure, keep the previous state and show an error

Data loading:

- Plain `fetch` wrapper that attaches the access token when present
- Each page owns loading, empty, error, and retry states
- `VITE_API_BASE_URL`, `VITE_SUPABASE_URL`, and `VITE_SUPABASE_ANON_KEY` are the only frontend env vars

### 3.9 Local runtime

`docker-compose.yaml` runs:

- PostgreSQL
- Go API
- Frontend
- Existing Swagger UI

Local API uses the Compose PostgreSQL service. Hosted Supabase Auth may still be used for real Google sign-in. Automated tests use local PostgreSQL and test JWTs, not personal Google accounts.

Provide `.env.example` files. Do not commit `.env`.

### 3.10 CI

GitHub Actions on every pull request:

- `gofmt` check
- `go vet ./...`
- Go unit tests
- PostgreSQL integration tests with a service container
- Frontend lint, unit tests, and build
- Playwright E2E against Compose services and fixture data

CI secrets stay in GitHub settings. Tests must not use production tokens or the production database.

### 3.11 Deployment

First public deploy is in scope.

Manual release steps:

1. Recheck Cloudflare Pages, Render, and Supabase free-tier limits
2. Create or confirm hosting accounts
3. Create the Supabase project and Google OAuth app
4. Apply production migrations with `golang-migrate`
5. Import the provided UNESCO CSV
6. Deploy the API to Render with production env vars
7. Deploy the frontend to Cloudflare Pages with public Vite env vars
8. Set CORS to the deployed frontend origin
9. Confirm `GET /healthz`, catalogue browse, Google sign-in, and visited isolation

Production JWT verification uses only Supabase JWKS. Test signing keys are absent.

### 3.12 Security controls in this release

In scope because they are required for a public app:

- JWKS JWT verification
- Query scoping by verified user id
- Parameterized SQL and ILIKE escaping
- CORS allowlist
- No secrets in frontend env or Git
- Plain-text rendering of catalogue fields
- Baseline security headers
- Fail-closed auth when verification cannot be completed
- No production test-login backdoor

Asked and deferred:

- RLS as a second isolation barrier
- Rate limiting
- Custom Content-Security-Policy

## 4. Test Impact Scope

This is a greenfield implementation. There are no existing automated tests to update. The impact is the full new test suite described in `docs/testing-strategy.md`, extended by the interview decisions.

| Layer | Impact |
| ----- | ------ |
| Go unit tests | New service, validation, and auth-claim tests |
| Repository integration tests | New PostgreSQL tests for schema, search, pagination, and visited isolation |
| HTTP / middleware tests | New handler, CORS, health, and JWT tests |
| Frontend unit tests | New component and URL-state tests |
| E2E | New Playwright journeys, including CI test JWTs |
| Docs / contract | OpenAPI updates become the contract under test |
| CI | New workflow; no existing CI to modify |

Existing Swagger Compose service remains and should continue to serve the updated OpenAPI file.

## 5. New Test Cases

### 5.1 Service unit tests

- Default `page=1` and `limit=20`
- Accept `page=1`, `limit=1`, and `limit=100`
- Reject `page < 1`
- Reject `limit` outside `1..100`
- Trim keyword; omitted, empty, and whitespace-only keyword means no filter
- Accept a keyword of exactly 100 characters
- Reject keyword longer than 100 characters
- Treat omitted or empty country as no filter
- Reject country values that are not two letters after trim
- Normalize `jp` to `JP`
- Reject a non-positive `siteID` for detail and visited operations
- Pass the authenticated user id into visited operations
- Reject visited operations when no principal is present
- Return statistics only for the authenticated user id
- Propagate repository not-found and unexpected errors
- Map unexpected repository failures without converting them into empty success
- Ignore any client-supplied user id

### 5.2 Repository integration tests

- Insert and retrieve a property, including nullable description and year
- Case-insensitive partial name search
- Empty keyword plus no country returns the full fixture catalogue
- A keyword of 100 characters still searches
- `%`, `_`, and `\` in the keyword match literally
- Injection-like keyword text is bound as data and does not change SQL shape
- Combined keyword and country filter
- Multi-country property appears once for a matching country
- Unknown country code returns no rows
- Country list ordered by English name
- Countries on a site ordered by English name
- Deterministic catalogue pagination order
- Page size 20: 21 matching rows yield 20 on page 1 and 1 on page 2
- Page past the end returns no rows and the correct total
- Zero matches return total `0`
- Visited insert succeeds
- Duplicate visited insert is idempotent
- Visited delete is idempotent
- Visited list is ordered by `created_at DESC`, then `site_id ASC`
- User A cannot read or mutate User B's visited rows when queries are scoped to User A
- Statistics count is `0` for a user with no visits, then matches that user's rows only
- Foreign-key and check constraints reject invalid data
- Authenticated list/detail `visited` flag is true only for the current user

### 5.3 HTTP and middleware tests

- Public catalogue works without a token
- `GET /countries` returns `200` without a token, with English names ascending
- `GET /sites` defaults to `page=1` and `limit=20`
- `limit=1` and `limit=100` succeed
- Optional-auth list/detail with a valid token returns personalized `visited`
- Anonymous `GET /sites` and `GET /sites/{siteID}` return `visited: false`
- Optional-auth list/detail with an invalid token returns `401`
- Protected routes with missing, malformed, expired, wrong-issuer, wrong-audience, or invalid-signature tokens return `401`
- `GET /me/visited-sites`, `PUT`/`DELETE /me/visited-sites/{siteID}`, and `GET /me/statistics` return `401` without a valid token
- Valid token places the expected UUID in context
- JWT with missing or non-UUID `sub` returns `401`
- `Authorization` present but not a Bearer token returns `401` on protected and optional-auth routes
- JWKS unavailable with no usable cache: protected routes return `401`; `GET /sites` without a token still returns `200`
- `page=abc`, `page=0`, `limit=abc`, `limit=0`, `limit=101`, `siteID=abc`, `siteID=0`, and `siteID=-1` return `400`
- Keyword length 100 succeeds; keyword length 101 returns `400 VALIDATION_ERROR`
- `country=J` and `country=JPN` return `400 VALIDATION_ERROR`
- `country=jp` is accepted and filtered as `JP`
- Unknown well-formed country `ZZ` returns `200` with empty `data`
- Page past the end returns `200`, empty `data`, and real pagination totals
- Zero results return `totalPages = 0`
- Unknown site detail returns `404`
- Mark visited for unknown site returns `404`
- `PUT` and `DELETE` with a valid token return `204` and an empty body, including duplicate `PUT`
- Unmark unknown or already-absent site returns `204` with empty body
- PUT/DELETE succeed when a body is present
- User A cannot delete User B's visited row; B's row remains
- A client-supplied `user_id` cannot change the authenticated principal
- `GET /me/statistics` returns `0`, then updates after mark and unmark, and ignores the other user's visits
- Error JSON uses the documented envelope and does not leak internals
- Unexpected handler/service failure returns `500 INTERNAL_SERVER_ERROR` with no internals
- `GET /healthz` returns `200` when the DB ping succeeds and `503` when it fails
- CORS allows configured origins and rejects others
- API responses include `X-Content-Type-Options: nosniff`, frame denial, and the referrer policy
- Test signing keys work only in `development`/`test`
- Production config refuses test signing keys

### 5.4 Frontend unit tests

- Catalogue renders cards from API data
- Cards show name, countries, and category; visited status appears only when signed in
- Catalogue requests `limit=20`
- Country dropdown options come from the countries API, English names ascending
- Typing in the keyword field does not search until Search is clicked
- Search button writes keyword and country into the URL and requests page 1
- Changing page keeps the applied URL `keyword` and `country`
- Pagination controls request the next/previous page and disable at the ends
- Selecting a catalogue card opens the detail modal and leaves the catalogue URL unchanged
- Selecting a visited-list item opens the detail modal and leaves the visited-list URL unchanged
- Detail modal renders name, countries, category, year, short description, description, and justification
- Detail modal renders nullable fields safely as text
- Detail modal closes with the close control, Escape, and backdrop click
- `/sites/:siteID` redirects to the catalogue and opens that property's modal
- Catalogue text, including a script-like name, is rendered as text
- Header shows sign-in when signed out and sign-out when signed in
- After sign-in, navigation returns to the previous in-app URL, including filters
- Signed-out visited page shows a sign-in prompt and does not call visited APIs
- Signed-in empty visited list shows the empty state
- Visited list pagination uses the same Previous/Next rules
- Visited toggle updates only after a successful response
- Failed toggle keeps the previous state and shows an error
- Loading indicators appear while requests are in flight
- Catalogue, detail-modal, and visited-list load failures show retry
- Unknown detail shows a not-found state in the modal
- Empty and error states render explicit messages

### 5.5 E2E tests

Use fixture data, including one multi-country property and records with null descriptive fields.

1. Anonymous user opens the catalogue
2. Anonymous user searches by partial name with the Search button
3. Empty keyword Search restores the full catalogue
4. Anonymous user filters by country
5. Keyword and country filter work together
6. Combined filters can be cleared back to the unfiltered list
7. Catalogue pagination shows 20 cards on page 1 when fixtures exceed 20
8. Anonymous user opens a property detail modal from the catalogue; the URL stays on the catalogue
9. Search, country, and page survive refresh through the URL
10. Browser back/forward restores `keyword`, `country`, and `page`
11. CI test sign-in creates an authenticated session without Google UI
12. After sign-in from `/visited` or a filtered catalogue URL, the user returns to that page
13. Authenticated user marks a property visited from a card and from the detail modal
14. Visited state appears in the catalogue, detail modal, and visited list
15. Authenticated user opens a property detail modal from the visited list; the URL stays on `/visited`
16. Opening `/sites/:siteID` redirects to the catalogue and opens that property's modal
17. User removes visited status
18. User A cannot see User B's visited records
19. User A cannot change User B's visited state through the UI
20. Signed-out user cannot mark a property visited
21. Signed-out user opening `/visited` sees a sign-in prompt
22. Sign-out clears the session; `/visited` then shows the sign-in prompt

Manual check, not CI: real Google sign-in and sign-out against the Supabase project.

`GET /me/statistics` is covered by API tests. The deferred count UI is not an E2E requirement for this release.

### 5.6 Importer tests

- Quoted CSV fields parse correctly
- Repeat import upserts by `unesco_id` without duplicating rows
- Unknown category or misaligned States Parties / ISO lists fail the import
- Fixture import loads at least one multi-country property and nullable descriptive fields

## 6. Implementation Order

Work proceeds in the order below. Each step includes the model or sub-agent assignment. Implementation and review must use different AI instances, per `agents/rules/review.md`.

| Step | Task | Assigned to |
| ---- | ---- | ----------- |
| 1 | Update `docs/openapi.yaml` and any affected baseline docs for the interview decisions | Implementation: `grok-4.7-high` |
| 2 | Scaffold backend module layout, config loading, Dockerfiles, Compose services, and `.env.example` files | Implementation: `grok-4.7-high` |
| 3 | Add SQL migrations, local `auth.users` stub, and `golang-migrate` workflow | Implementation: `grok-4.7-high` |
| 4 | Write failing tests for health, countries, and catalogue list/detail, then implement those read APIs | Implementation: `grok-4.7-high` using `agents/skills/tdd.md` |
| 5 | Write failing JWT middleware tests, then implement JWKS verification, optional auth, and fail-closed behavior | Implementation: `grok-4.7-high`; security review: `security-reviewer` |
| 6 | Write failing visited and statistics tests, then implement authenticated visited APIs scoped by JWT `sub` | Implementation: `grok-4.7-high`; security review: `security-reviewer` |
| 7 | Scaffold the Vite + React + TypeScript + MUI app, routing, API client, and auth session handling | Implementation: `grok-4.7-medium` |
| 8 | Implement catalogue, detail modal, visited pages, Search-button URL state, and visited toggles | Implementation: `grok-4.7-medium` |
| 9 | Add frontend unit tests and Playwright journeys with CI test JWTs | Implementation: `grok-4.7-high` |
| 10 | Inspect the provided UNESCO CSV, then implement the repeatable importer | Implementation: `grok-4.7-high` after the CSV is provided |
| 11 | Add GitHub Actions for format, vet, unit, integration, frontend, and E2E | Implementation: `grok-4.7-medium` |
| 12 | Review the implementation diff against this plan | Review: `design-reviewer` |
| 13 | Review boundary values, empty states, and failure paths | Review: `edge-case-reviewer` |
| 14 | Review auth, injection, isolation, secret handling, and test-key lockdown | Review: `security-reviewer` |
| 15 | Independent mutual review of the full diff by a model that did not implement the change | Review: `claude-sonnet-5-5-high` |
| 16 | Create the Supabase project, Google OAuth app, and hosting accounts; deploy with manual migrate/import | Implementation: `grok-4.7-high`; human performs account and secret entry |
| 17 | Run the manual Google sign-in check and public-environment acceptance checks | Human, with support from `grok-4.7-medium` |

TDD applies to steps 4, 5, 6, and 9: write the failing test for one behavior, implement the minimum to pass, then refactor.

If importer work is blocked because the CSV has not been provided, steps 1–9 and 11 can continue with fixture data. Step 10 and the production import wait for the file.

## 7. Pre-commit Tests

Run these locally before every commit. They are the fast checks; full E2E remains a CI requirement and should also be run locally before opening a pull request.

Backend, from `backend/`:

``` bash
gofmt -w .
go vet ./...
go test ./...
```

Frontend, from `frontend/`:

``` bash
npm run lint
npm run test
npm run build
```

Also required before commit when the change touches Compose, migrations, or E2E fixtures:

``` bash
docker compose up --build -d
```

Then confirm the API health endpoint and the frontend catalogue page load against fixture or imported local data.

Do not commit:

- `.env` files
- access tokens or service-role keys
- the full UNESCO CSV
- tests marked `.only` or `.skip`

Before a pull request, also run Playwright E2E and the independent reviews listed in Implementation Order.

## 8. Out of Scope

Product exclusions from the requirements:

- SNS and following
- Comments and reviews
- Photo uploads
- Visit dates and memos
- Admin CMS
- Map display
- Editing World Heritage records
- UI localization and multilingual catalogue data
- Locale query parameters, language selection, and translation fallback
- Full-text search
- Password authentication

Deferred by interview decision:

- Visited count UI (FR-009 display). The statistics API remains in scope.
- Live search-as-you-type and debounce
- TanStack Query or other server-state libraries
- RLS policies and request-scoped database identity
- Rate limiting
- Custom Content-Security-Policy
- Sentry or a metrics stack
- Automated production migrations and import in GitHub Actions
- Committing the full UNESCO CSV
- Real Google OAuth automation in CI
- Custom domains, preview-deploy policy, and paid hosting

Also out of scope for an entry-level first release unless a later security review requires them:

- Multi-region deploy
- Advanced WAF configuration
- Automated key-rotation runbooks beyond JWKS cache refresh
