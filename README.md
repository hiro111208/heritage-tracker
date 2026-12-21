# Heritage Tracker

Heritage Tracker is a web app for searching UNESCO World Heritage properties and recording a personal visited history.

Unauthenticated users can list, search, filter, and open property details. Signed-in users can mark properties as visited and view their visited list.

## Stack

- Frontend: React, TypeScript, Vite, MUI
- Backend: Go `net/http` REST API
- Database: PostgreSQL
- Auth: Supabase Auth with Google sign-in
- Local runtime: Docker Compose

## Prerequisites

- Docker Desktop
- Go (version in `backend/go.mod`)
- Node.js 22 and npm
- `golang-migrate` CLI
- A Supabase project for Google sign-in

Install the migrate CLI:

```bash
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1
```

## Quick start

1. Copy the environment file and fill in your Supabase values:

```bash
cp .env.example .env
```

2. Start PostgreSQL, the API, the frontend, and Swagger UI:

```bash
docker compose up --build -d
```

3. Apply local migrations from the host. Use `localhost` in the database URL:

```bash
export DATABASE_URL='postgres://heritage:heritage@localhost:5432/heritage?sslmode=disable'
migrate -path backend/migrations/local -database "$DATABASE_URL&x-migrations-table=local_schema_migrations" up
migrate -path backend/migrations -database "$DATABASE_URL" up
```

Do not apply `backend/migrations/local` to hosted Supabase.

4. Import the UNESCO catalogue. The full CSV is not committed:

```bash
cd backend
go run ./cmd/import-catalogue -csv ../whc001.csv -database-url "$DATABASE_URL"
```

5. Open the app:

- Frontend: http://localhost:5173
- API health: http://localhost:8080/healthz
- Swagger UI: http://localhost:8081

Catalogue browsing works without signing in. Google sign-in needs real `SUPABASE_*` and `VITE_SUPABASE_*` values in `.env`.

## Local development without Compose app containers

Start only the database, then run the API and frontend on the host:

```bash
docker compose up -d db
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

## Tests

Run the full local check from the repository root. Backend tests need PostgreSQL on `localhost:5432`.

```bash
./scripts/verify.sh
```

That command runs `gofmt`, `go vet`, `go test`, frontend lint, Vitest, and the frontend build.

Playwright E2E needs fixture data, the API, and the frontend. See `.github/workflows/ci.yml` for the CI setup.

```bash
./scripts/verify.sh --e2e
```

Backend tests truncate catalogue tables. If the local `heritage` database holds imported data, point `TEST_DATABASE_URL` at a disposable database.

## Docs

- [Product requirements](docs/product-requirements.md)
- [Architecture](docs/architecture.md)
- [Database](docs/database.md)
- [Development guide](docs/development-guide.md)
- [OpenAPI](docs/openapi.yaml)
- [Testing strategy](docs/testing-strategy.md)
