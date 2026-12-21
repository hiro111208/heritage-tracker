# Heritage Tracker --- Architecture

**Version:** 1.0\
**Status:** Accepted baseline\
**Last updated:** 2026-12-21

## 1. System overview

The application consists of a React frontend, a Go REST API, Supabase Auth, and Supabase PostgreSQL.

``` text
Browser
  |
  | HTTPS / JSON + optional or required Supabase access token
  v
React + TypeScript + Vite
  |
  | REST API
  v
Go API (net/http)
  |-- Middleware: JWT verification
  |-- Handler: HTTP parsing and response mapping
  |-- Service: use cases and business rules
  |-- Repository interfaces
  |-- PostgreSQL adapters (pgx)
  |
  v
Supabase PostgreSQL
  |-- world_heritage_sites
  |-- countries
  |-- site_countries
  |-- visited_sites

Supabase Auth <--- Google OAuth
```

## 2. Technology choices

  Area                      Choice
  ------------------------- -----------------------------------------
  Backend language          Go
  HTTP server and routing   Standard-library `net/http`
  PostgreSQL driver/pool    `github.com/jackc/pgx/v5` and `pgxpool`
  Frontend                  React + TypeScript + Vite + MUI
  Database                  Supabase PostgreSQL
  Authentication            Supabase Auth + Google OAuth
  API                       REST / JSON
  Local runtime             Supabase CLI + Docker Compose
  CI                        GitHub Actions
  Unit tests                Go `testing`, Vitest
  Integration tests         Go `testing` + PostgreSQL test database
  E2E tests                 Playwright
  API contract              OpenAPI 3.1

Hosting candidates are Cloudflare Pages for the frontend, Render for the Go API, and Supabase for PostgreSQL/Auth. These are candidates, not a guarantee of permanent free hosting. Check current plan limits before deployment.

## 3. Backend layering

``` text
internal/
  domain/       Core application entities and value types
  repository/   Repository interfaces and repository-level errors
  postgres/     PostgreSQL implementations of repository interfaces
  service/      Use cases and business rules
  handler/      HTTP handlers and DTO mapping
  middleware/   Authentication and cross-cutting HTTP concerns
  config/       Environment/configuration loading
  router/       Route registration
```

### Domain

Contains application-level types such as `Site`, `Country`, and visited-list representations. It should not depend on HTTP, pgx, or database-specific packages.

### Repository

Defines the data-access contracts needed by the application. It should not expose `pgx.Rows`, `pgxpool.Pool`, SQL strings, or HTTP types.

### PostgreSQL adapter

Implements repository interfaces using `pgx`/`pgxpool`. SQL statements, row scanning, PostgreSQL error translation, and database-specific details belong here.

### Service

Implements application use cases, input constraints, and business rules. It receives repository interfaces through dependency injection and should not depend on HTTP request/response types.

### Handler

Parses path/query parameters, validates transport-level syntax, calls services, and maps outcomes to HTTP responses. It should not contain SQL.

### Middleware

Validates access tokens and places a verified principal in the request context. It must not trust user identity supplied in request bodies or query parameters.

## 4. Dependency direction

The intended dependency flow is:

``` text
handler -> service -> repository interface
                         ^
                         |
                  postgres adapter
```

The composition root (`cmd/api/main.go`) constructs the PostgreSQL adapter and injects it into services and handlers.

Keep interfaces close to their consumers where that improves clarity. The current project convention places repository contracts in `internal/repository/` and implementations in `internal/postgres/`.

## 5. Authentication flow

1.  The frontend completes Google OAuth through Supabase Auth.
2.  Supabase returns an access token.
3.  The frontend sends it as `Authorization: Bearer <access_token>` when calling protected endpoints.
4.  Go middleware verifies the JWT cryptographically and validates required claims.
5.  The middleware extracts the user UUID from `sub`.
6.  The verified principal is stored in request context.
7.  Handlers obtain the user UUID from context and pass it to the service.
8.  Repository queries always constrain personal data by that UUID.

JWT validation must use the configured Supabase issuer and trusted signing keys/JWKS. Accept asymmetric `ES256` and `RS256` signatures. Validate signature, expiry, issuer, audience (`authenticated`), and a UUID `sub`. Do not merely decode the JWT.

`GET /sites` and `GET /sites/{siteID}` use optional authentication:

- No `Authorization` header: treat the caller as anonymous and return `visited: false`.
- Valid Bearer token: personalize `visited` for the verified user.
- Present but invalid Bearer token: return `401`.

JWKS keys are cached in memory and refreshed on an unknown `kid` or a bounded TTL. If keys cannot be fetched and no usable cached key exists, protected requests fail closed with `401`. Public catalogue reads without a token remain available.

Production and local development verify Supabase JWKS. CI and automated tests may mint JWTs with a dedicated test key pair when `APP_ENV` is `development` or `test`. Production must not accept those test keys, and there is no production test-login route.

## 6. Database access and authorization

-   Use `pgxpool` for pooled database access.
-   Pass `context.Context` to every query.
-   Use parameterized SQL.
-   Never accept `user_id` from the client for personal operations.
-   Every visited-record read, insert, and delete must be scoped to the verified user UUID.
-   If the Go API connects with a Supabase service-role credential, that credential bypasses RLS. Backend authorization remains mandatory. Do not claim RLS provides isolation unless the connection role and request-scoped identity are configured to enforce it.
-   Keep database credentials and service-role keys on the server only.

## 7. Error handling and observability

-   Use a consistent JSON error envelope as defined in `docs/openapi.yaml`.
-   Do not expose SQL, stack traces, credentials, or internal database details to clients.
-   Log unexpected errors with `log/slog`, while avoiding access tokens and sensitive personal data.
-   Distinguish not-found, validation, authentication, and unexpected internal errors.
-   Support graceful HTTP server shutdown and close the database pool.
-   Expose public `GET /healthz`, which pings PostgreSQL and returns `200` or `503` with a generic JSON body.
-   Apply baseline security headers: `X-Content-Type-Options: nosniff`, frame denial, and a referrer policy.

## 8. Runtime and deployment

Local development uses the Supabase CLI for Auth and PostgreSQL, and Docker Compose for the Go API, frontend, and Swagger UI. Automated tests keep a disposable PostgreSQL instance and test JWTs. The production candidate architecture is:

- Static frontend hosting (candidate: Cloudflare Pages).
- Go API hosting (candidate: Render).
- Supabase PostgreSQL and Supabase Auth.

Use environment-specific configuration. Do not commit `.env` files or secrets. Production deployment choices must be revalidated against current provider limits.

## 9. Architectural constraints

-   English-only initial release.
-   No translation tables or locale parameters.
-   No image/media pipeline.
-   No admin CMS.
-   No business logic in SQL repositories beyond persistence mechanics.
-   No direct database access from the frontend.
