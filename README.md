# Heritage Tracker

Heritage Tracker is a web app for searching UNESCO World Heritage properties and recording a personal visited history.

Unauthenticated users can list, search, filter, and open property details. Signed-in users can mark properties as visited and view their visited list.

## Stack

- Frontend: React, TypeScript, Vite, MUI
- Backend: Go `net/http` REST API
- Database: PostgreSQL
- Auth: Supabase Auth with Google sign-in
- Local runtime: Supabase CLI for Auth and Postgres, Docker Compose for the API, frontend, and Swagger UI

## Prerequisites

- Docker Desktop
- Go (version in `backend/go.mod`)
- Node.js 22 and npm
- [Supabase CLI](https://supabase.com/docs/guides/local-development)
- `golang-migrate` CLI
- A Google OAuth web client for local Google sign-in

Install the migrate CLI:

```bash
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
```

## Quick start

1. Copy the environment file:

```bash
cp .env.example .env
```

2. Create a Google OAuth web client and add these values:

- Authorized JavaScript origins: `http://localhost:5173` and `http://127.0.0.1:5173`
- Authorized redirect URI: `http://127.0.0.1:54321/auth/v1/callback`

Put the client ID and secret in `.env` as `SUPABASE_AUTH_EXTERNAL_GOOGLE_CLIENT_ID` and `SUPABASE_AUTH_EXTERNAL_GOOGLE_SECRET`.

3. Start local Supabase Auth and PostgreSQL:

```bash
supabase start
```

Copy the anon or publishable key from `supabase status` into `VITE_SUPABASE_ANON_KEY` in `.env`.

4. Apply the application schema to local Supabase. Do not apply `backend/migrations/local` here:

```bash
./scripts/migrate-local-supabase.sh
```

5. Import the UNESCO catalogue. The full CSV is not committed:

```bash
export DATABASE_URL='postgres://postgres:postgres@127.0.0.1:54322/postgres?sslmode=disable'
cd backend
go run ./cmd/import-catalogue -csv ../whc001.csv -database-url "$DATABASE_URL"
```

6. Start the API, frontend, and Swagger UI:

```bash
docker compose up --build -d api frontend api-docs
```

7. Open the app:

- Frontend: http://localhost:5173
- API health: http://localhost:8080/healthz
- Swagger UI: http://localhost:8081
- Supabase Studio: http://localhost:54323

Catalogue browsing works without signing in. Google sign-in uses the local Supabase Auth stack.

## Local development without Compose app containers

Start local Supabase, then run the API and frontend on the host:

```bash
supabase start
./scripts/migrate-local-supabase.sh
```

The Go API reads process environment variables. Export them before starting it:

```bash
cd backend
cp .env.example .env
set -a
source .env
set +a
go run ./cmd/api
```

Frontend, from `frontend/`:

```bash
cp .env.example .env
npm ci
npm run dev
```

Set `VITE_SUPABASE_ANON_KEY` from `supabase status`.

## Tests

Backend tests and Playwright still use disposable PostgreSQL on `localhost:5432` and test JWTs. They do not use local or hosted Supabase.

```bash
docker compose up -d db
```

Run the full local check from the repository root:

```bash
./scripts/verify.sh
```

That command runs `gofmt`, `go vet`, `go test`, frontend lint, Vitest, and the frontend build.

Playwright E2E needs fixture data, the API, and the frontend. See `.github/workflows/ci.yml` for the CI setup.

```bash
./scripts/verify.sh --e2e
```

Backend tests truncate catalogue tables. Keep `TEST_DATABASE_URL` pointed at the disposable `heritage` database on port `5432`.

## Intent

Start a change in `intent/<slug>/`. Capture `intent.md` from `intent/TEMPLATE.md`. A human accepts the intent, then a spec is written from `intent/SPEC_TEMPLATE.md`. A human accepts the spec before planning or implementation. See [`intent/README.md`](intent/README.md).

## Pull requests

Do not commit, push, or merge directly to `main`. Use a branch, run `./scripts/verify.sh` and `./scripts/verify.sh --e2e` when the change needs it, review the change with [`REVIEW.md`](REVIEW.md), and open a pull request. Review again after the pull request is opened. CI runs on every pull request. A human merges after the post-pull-request review gate passes on the latest pull request head, `git fetch origin main` succeeds at merge time, the branch is up to date with current `main`, and CI is green on the latest pull request commit. A skipped, missing, cancelled, timed-out, or failed CI run is not green.

Recommended GitHub settings: require a pull request before merging to `main`, require approving reviews, dismiss stale approvals when new commits are pushed, require the `backend`, `frontend`, and `e2e` CI checks to pass, require the branch to be up to date with `main`, and do not allow bypassing those protections.

## Production

Production still uses hosted Supabase Auth and PostgreSQL. Point the same environment variables at the hosted project, and apply only `backend/migrations`.

## Docs

- [Intent home](intent/README.md)
- [Product requirements](docs/product-requirements.md)
- [Architecture](docs/architecture.md)
- [Database](docs/database.md)
- [Development guide](docs/development-guide.md)
- [OpenAPI](docs/openapi.yaml)
- [Testing strategy](docs/testing-strategy.md)
