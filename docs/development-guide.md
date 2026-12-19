# Heritage Tracker --- Development Guide

**Version:** 1.0\
**Status:** Initial guide; update commands as implementation lands\
**Last updated:** 2026-12-19

## 1. Prerequisites

-   macOS on Apple Silicon is supported.
-   Git
-   Go (use the version pinned by `go.mod` / CI)
-   Node.js LTS and npm
-   Docker Desktop
-   Supabase project for Auth and hosted PostgreSQL, or a local PostgreSQL instance for development/tests
-   Supabase CLI for database migrations, if selected for the migration workflow

Use versions pinned by project configuration rather than relying on
globally installed latest versions.

## 2. Repository layout

``` text
heritage-tracker/
  backend/
  frontend/
  docs/
  AGENTS.md
  docker-compose.yml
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
DATABASE_URL=postgres://USER:PASSWORD@HOST:5432/DBNAME?sslmode=require
SUPABASE_URL=https://YOUR_PROJECT.supabase.co
SUPABASE_JWT_ISSUER=https://YOUR_PROJECT.supabase.co/auth/v1
SUPABASE_JWKS_URL=https://YOUR_PROJECT.supabase.co/auth/v1/.well-known/jwks.json
```

Exact JWT audience and database connection settings must be confirmed against the Supabase project configuration. Do not put service-role credentials in frontend variables.

Frontend public configuration may include:

``` dotenv
VITE_API_BASE_URL=http://localhost:8080
VITE_SUPABASE_URL=https://YOUR_PROJECT.supabase.co
VITE_SUPABASE_ANON_KEY=YOUR_PUBLIC_ANON_KEY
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

Store schema changes as ordered, versioned migration files under the chosen migration tool's convention. The agreed initial schema is documented in `database.md`.

Rules:
- Apply migrations to a disposable local/test database first.
- Do not edit an already-applied migration in shared environments; add a new migration.
- Review destructive operations carefully.
- Keep migration state and schema changes in version control.

If using Supabase CLI, initialize/configure it for the repository and use its migration workflow. Exact commands should be added after the CLI workflow is selected and tested.

## 7. CSV import

The UNESCO source CSV is imported by a separate repeatable script/tool, not by the API server at startup.

Before importing:
- Inspect the real CSV header and data.
- Parse using a standards-compliant CSV parser.
- Verify multi-country field delimiters and alignment between States Parties and ISO codes.
- Normalize empty values and booleans.
- Validate categories and year values.
- Make imports repeatable using the unique UNESCO identifier.
- Run against a disposable database first and compare inserted counts/errors.

## 8. Docker Compose

The intended local workflow uses Docker Compose to run the Go API, frontend if useful, and a local PostgreSQL test/development database. Supabase Auth can remain a hosted dependency initially, or be run through the Supabase local development stack if that is later configured.

Do not assume the production Supabase database is available from the local Compose network. Configure connection URLs separately for local and hosted environments.

## 9. Tests and quality checks

Backend:

``` bash
gofmt -w .
go vet ./...
go test ./...
```

Frontend:

``` bash
npm run lint
npm run test
npm run build
```

Run integration tests against a disposable PostgreSQL database. Never run destructive test setup against production.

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
