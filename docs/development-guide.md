# Heritage Tracker --- Development Guide

**Version:** 1.0\
**Status:** Initial guide; update commands as implementation lands\
**Last updated:** 2026-12-22

## 1. Prerequisites

-   macOS on Apple Silicon is supported.
-   Git
-   Go (use the version pinned by `go.mod` / CI)
-   Node.js LTS and npm
-   Docker Desktop
-   Supabase CLI for local Auth and PostgreSQL
-   A Google OAuth web client for local Google sign-in
-   Disposable PostgreSQL for automated tests
-   `golang-migrate` CLI for applying SQL migrations

Use versions pinned by project configuration rather than relying on
globally installed latest versions.

## 2. Repository layout

``` text
heritage-tracker/
  backend/
  frontend/
  docs/
  intent/
  supabase/
  AGENTS.md
  REVIEW.md
  docker-compose.yaml
```

The backend layout is expected to grow into:

``` text
backend/
  cmd/api/main.go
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
```

## 3. Environment configuration

Create local environment files from documented examples. Never commit `.env` files.

Backend configuration will include values such as:

``` dotenv
APP_ENV=development
HTTP_ADDR=:8080
DATABASE_URL=postgres://postgres:postgres@127.0.0.1:54322/postgres?sslmode=disable
SUPABASE_URL=http://127.0.0.1:54321
SUPABASE_JWT_ISSUER=http://127.0.0.1:54321/auth/v1
SUPABASE_JWKS_URL=http://127.0.0.1:54321/auth/v1/.well-known/jwks.json
SUPABASE_JWT_AUDIENCE=authenticated
CORS_ALLOWED_ORIGINS=http://localhost:5173
```

When the API runs in Docker Compose, use `host.docker.internal` for the database and JWKS URLs. Keep the JWT issuer as `http://127.0.0.1:54321/auth/v1`, because that is the issuer written into local access tokens. Production uses the hosted Supabase project URLs. Do not put service-role credentials in frontend variables.

Frontend public configuration may include:

``` dotenv
VITE_API_BASE_URL=http://localhost:8080
VITE_SUPABASE_URL=http://127.0.0.1:54321
VITE_SUPABASE_ANON_KEY=LOCAL_ANON_OR_PUBLISHABLE_KEY
```

Only public client-side Supabase configuration belongs in `VITE_*` variables. Never expose database passwords, signing secrets, or service-role keys through Vite variables.

## 4. Backend setup

From `backend/`:

``` bash
go mod download
go test ./...
go run ./cmd/api
```

The exact run command becomes valid once `cmd/api/main.go` is implemented.

## 5. Frontend setup

From `frontend/`:

``` bash
npm ci
npm run dev
npm run test
npm run build
```

Ensure the scripts exist in `package.json`; update this guide if their names differ.

## 6. Database migrations

Store schema changes as ordered, versioned SQL files under `backend/migrations/` and apply them with `golang-migrate`. The agreed initial schema is documented in `database.md`. Automated tests also apply a separate migration that creates a minimal `auth.users` stub. Local and hosted Supabase use real `auth.users` and do not apply the stub.

Rules:
- Apply migrations to a disposable local/test database first.
- Do not edit an already-applied migration in shared environments; add a new migration.
- Review destructive operations carefully.
- Keep migration state and schema changes in version control.

Example:

Local Supabase:

``` bash
./scripts/migrate-local-supabase.sh
```

Test databases:

``` bash
migrate -path backend/migrations/local -database "$DATABASE_URL&x-migrations-table=local_schema_migrations" up
migrate -path backend/migrations -database "$DATABASE_URL" up
```

Apply the `auth.users` stub only to test databases. Local and hosted Supabase apply only `backend/migrations`. Do not apply the stub to Supabase.

## 7. CSV import

The UNESCO source CSV is imported by `backend/cmd/import-catalogue`, not by the API server at startup.

```bash
go run ./cmd/import-catalogue -csv /path/to/whc001.csv -database-url "$DATABASE_URL"
```

Before importing:
- Inspect the real CSV header and data.
- Parse using a standards-compliant CSV parser.
- Verify multi-country field delimiters and alignment between States Parties and ISO codes.
- Import properties that have no ISO codes without country links.
- Normalize empty values and booleans.
- Validate categories and year values.
- Make imports repeatable using the unique UNESCO identifier.
- Run against a disposable database first and compare inserted counts/errors.

## 8. Local runtime

Start local Supabase first, then use Docker Compose for the Go API, frontend, and Swagger UI:

``` bash
supabase start
./scripts/migrate-local-supabase.sh
docker compose up --build -d api frontend api-docs
```

Configure Google sign-in in `supabase/config.jsonc` with a Google OAuth web client. The local callback URL is `http://127.0.0.1:54321/auth/v1/callback`.

Automated tests use disposable PostgreSQL on port `5432` and test JWTs. Start that database with `docker compose up -d db`.

Do not assume the production Supabase database is available from the local Compose network. Configure connection URLs separately for local and hosted environments.

## 9. Tests and quality checks

From the repository root:

``` bash
./scripts/verify.sh
./scripts/verify.sh --e2e
```

`./scripts/verify.sh` runs backend format, vet, and tests, plus frontend lint, unit tests, and build. `--e2e` also runs Playwright and needs fixture data plus a running API and frontend.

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

Run integration tests against a disposable PostgreSQL database. Never run destructive test setup against production.

## 9.1 Intent

Start a product or process change by writing `intent/<slug>/intent.md` from `intent/TEMPLATE.md`. A human accepts the intent, then write `intent/<slug>/spec.md` from `intent/SPEC_TEMPLATE.md`. A human accepts the spec before planning or implementation. The plan is `intent/<slug>/plan.md` and names that folder's `intent.md` and `spec.md`. If the intent or spec conflicts with a `docs/` baseline, stop. The baselines win.

## 9.2 Pull requests

Do not commit, push, or merge directly to `main`. Work on a branch, run `./scripts/verify.sh` and `./scripts/verify.sh --e2e` when the change needs it, review the change with `REVIEW.md` and the reviewer agents, then open a pull request. Review again after the pull request is opened. Wait for a passing post-pull-request review gate on the latest pull request head, a successful merge-time `git fetch origin main`, an up-to-date branch against current `main`, and green CI on the latest pull request commit before asking for a human merge. A skipped, missing, cancelled, timed-out, or failed CI run is not green.

Recommended GitHub settings: require a pull request before merging to `main`, require approving reviews, dismiss stale approvals when new commits are pushed, require the `backend`, `frontend`, and `e2e` CI checks to pass, require the branch to be up to date with `main`, and do not allow bypassing those protections.

## 10. Secrets and Git hygiene

-   Commit `.env.example`, not `.env`.
-   Keep database credentials and service-role keys in local secret storage or CI secret settings.
-   Rotate any credential accidentally committed.
-   Do not log access tokens.
-   Keep generated build artifacts and local data out of Git unless intentionally required.

## 11. Apple Silicon notes

-   Prefer official multi-architecture Docker images or images supporting `linux/arm64`.
-   Avoid hardcoding `amd64` unless an image requires emulation.
-   Use the same major database version locally and in CI where practical.
