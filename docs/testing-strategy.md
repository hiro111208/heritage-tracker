# Heritage Tracker --- Testing Strategy

**Version:** 1.1\
**Status:** Accepted baseline\
**Last updated:** 2026-12-20

## 1. Goals

Tests must protect the API contract, database behaviour, and user-data isolation while remaining practical for a small MVP.

## 2. Test layers

  -----------------------------------------------------------------------
  Layer                   Target                  Tooling
  ----------------------- ----------------------- -----------------------
  Unit                    Service and pure domain Go `testing`
                          logic

  Repository integration  PostgreSQL queries,     Go `testing` +
                          constraints, mappings   PostgreSQL

  HTTP                    Handler status codes,   `net/http/httptest`
                          parsing, JSON,
                          middleware behavior

  Frontend unit/component React components and    Vitest + React Testing
                          client logic            Library

  E2E                     Critical user journeys  Playwright
  -----------------------------------------------------------------------

## 3. Unit tests

Use fake or mock repository implementations to test services without a database.

Minimum service cases:

-   Reject page less than 1.
-   Apply default page and limit.
-   Reject limit outside 1..100.
-   Reject invalid country-code format.
-   Pass the authenticated user ID through to personal repository operations.
-   Propagate repository errors appropriately.
-   Ensure add/remove use cases do not accept a client-supplied user ID.

Avoid mocking every trivial method. Focus on behaviour and business rules.

## 4. Repository integration tests

Run against a real PostgreSQL instance matching the supported PostgreSQL major version. Do not use the production Supabase database for automated tests.

Test:

- Insert and retrieve a property.
- Case-insensitive partial name search.
- Combined name and country filtering.
- Multi-country property appears once for a selected matching country.
- Country list ordering.
- Nullable descriptions and inscription year map correctly.
- Visited insert succeeds.
- Duplicate visited insert is idempotent.
- Visited delete is idempotent.
- User A cannot retrieve or mutate User B's visited records when repository methods are called with User A's ID.
- Foreign-key and check constraints reject invalid data.
- Pagination ordering is deterministic.

Test setup must create the required schema and, where needed, a minimal `auth.users` table shape or a test schema that reproduces the foreign-key dependency. Keep test migrations isolated from production.

## 5. HTTP handler tests

Use `httptest` and fake services to test:

- Valid and invalid path parameters.
- Query parsing and defaults.
- Malformed JSON where request bodies exist.
- Correct status codes.
- Correct response envelopes and JSON field names.
- No-content responses have no body.
- Error responses do not leak internal error details.

## 6. Authentication middleware tests

Test:

- Missing token on protected route returns 401.
- Malformed token returns 401.
- Invalid signature returns 401.
- Expired token returns 401.
- Wrong issuer or audience returns 401.
- Valid token creates a principal with the expected UUID.
- A supplied client `user_id` cannot override the verified principal.
- Public endpoints work without a token.
- An invalid explicitly supplied Bearer token on an optional-auth endpoint returns 401.

Use locally generated test signing keys or a controlled JWKS test server. Never use production user tokens in tests.

## 7. E2E scenarios

Minimum Playwright journeys:

1. Anonymous user opens the catalogue.
2. Anonymous user searches by a partial property name.
3. Anonymous user filters by country.
4. Anonymous user opens a property detail modal from the catalogue. The URL stays on the catalogue.
5. User signs in through a CI/local test authentication mechanism that mints JWTs with a test key pair. Real Google sign-in is a manual check, not a CI requirement.
6. Authenticated user marks a property visited.
7. Visited state appears in the catalogue and personal list.
8. User removes the visited status.
9. User A cannot see User B's visited records.

`GET /me/statistics` is covered by API tests. The visited-count UI is deferred and is not an E2E requirement for this release.

CI and local tests mint JWTs with a test key pair. Production and local development verify Supabase JWKS and have no test login route. Do not automate against personal production accounts. Local Google sign-in against the Supabase CLI stack is a manual check.

## 8. CI requirements

Every pull request should run:

- Formatting check (`gofmt`).
- Go static checks / `go vet`.
- Go unit tests.
- PostgreSQL integration tests.
- Frontend lint and unit tests. - Frontend build.
- Playwright E2E tests on every pull request, against Compose services and fixture data.

Use a PostgreSQL service container for integration tests. Keep secrets out of repository and logs.

## 9. Test data

-   Use small deterministic fixtures.
-   Include at least one property associated with multiple countries.
-   Include records with nullable descriptive fields.
-   Use separate user UUIDs for isolation tests.
-   Do not depend on the full UNESCO dataset for ordinary unit tests.

## 10. Definition of Done

A feature is complete when:

- Its behaviour matches the product requirements and API contract.
- Relevant tests are added and pass.
- Errors are mapped consistently.
- No secrets or personal tokens are committed.
- Documentation is updated if a contract or design decision changed.
