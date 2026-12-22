# Heritage Tracker

Web app for searching UNESCO World Heritage properties and recording a personal visited history.

Unauthenticated users can list, search, filter, and open property details. Signed-in users can mark properties as visited and view their visited list.

## Technology Stack

- Frontend: React, TypeScript, Vite, MUI
- Backend: Go `net/http` REST API
- Database: PostgreSQL
- Auth: Supabase Auth with Google sign-in
- Local runtime: Supabase CLI for Auth and Postgres, Docker Compose for the API, frontend, and Swagger UI
- CI: GitHub Actions

## Directory Structure

- `backend/` – Go API, migrations, importer, and backend tests
- `frontend/` – React app, unit tests, and Playwright E2E
- `docs/` – product requirements, architecture, database, OpenAPI, testing, and development guide
- `intent/` – per-change folders with `intent.md`, `spec.md`, and `plan.md`; start here before planning a change
- `agents/rules/` – agent rules
- `.cursor/rules` – symlink to `agents/rules/`; Cursor loads these files
- `agents/plans/` – historical implementation plans; new plans live in `intent/<slug>/plan.md`
- `agents/skills/` – reusable agent workflows
- `.cursor/skills` – symlink to `agents/skills/`
- `.cursor/agents/` – review and requirement subagents
- `REVIEW.md` – pull request review policy
- `scripts/verify.sh` – one-command local verification

## Key Commands

- `./scripts/verify.sh` – format check, vet, backend tests, frontend lint, unit tests, and build
- `./scripts/verify.sh --e2e` – the same checks, then Playwright E2E against a running API and frontend
- `supabase start` – start local Supabase Auth and PostgreSQL
- `./scripts/migrate-local-supabase.sh` – apply application migrations to local Supabase
- `docker compose up --build -d api frontend api-docs` – start the API, frontend, and Swagger UI
- `docker compose up -d db` – start disposable PostgreSQL for backend tests
- Backend checks, from `backend/`: `gofmt -w .`, `go vet ./...`, `go test ./...`
- Frontend checks, from `frontend/`: `npm run lint`, `npm run test`, `npm run build`

Backend tests need disposable PostgreSQL at `localhost:5432`, or `TEST_DATABASE_URL`. Those tests truncate catalogue tables. Do not point `TEST_DATABASE_URL` at local Supabase. Playwright needs fixture data from `backend/tests/fixtures/e2e.sql`, the API, and the frontend. See `README.md` and `.github/workflows/ci.yml`.

Run `./scripts/verify.sh` before claiming work is done. Run `./scripts/verify.sh --e2e` when a change affects UI journeys, API behaviour used by the UI, fixtures, or CI.

Start a product or process change from an accepted `intent/<slug>/intent.md`. Follow `agents/skills/capture-intent.md`, then `agents/skills/write-spec.md`. Do not plan or implement unless the intent and spec `Status` are both `accepted`. Do not plan from a spec written for an earlier intent. Write the plan as `intent/<slug>/plan.md` and name that folder's `intent.md` and `spec.md`. If the intent or spec conflicts with a `docs/` baseline, stop. The baselines win.

Do not commit, push, or merge directly to `main`. Put the change on a branch, run `./scripts/verify.sh` and `./scripts/verify.sh --e2e` when required above, review the change with `REVIEW.md` and the `design-reviewer`, `edge-case-reviewer`, and `security-reviewer` agents, then open a pull request. Review again after the pull request is opened. A human merges to `main` after the post-pull-request review gate passes on the latest pull request head, `git fetch origin main` succeeds at merge time, the branch is up to date with current `main`, and CI is green on the latest pull request commit. A skipped, missing, cancelled, timed-out, or failed CI run is not green.

## Application of Development Rules

When reading, modifying, or reviewing files, first consult the rules that match the target path.
If multiple rules match, apply all of them.

Rules live in `agents/rules/`. `.cursor/rules` is a symlink to that directory. Edit the files in `agents/rules/`.

| Target | Rules to Consult |
| ------ | ---------------- |
| `.` | `agents/rules/architecture.md`, `testing.md`, `review.md`, `logging.md`, `commit-message.md`, `database.md`, `docker.md` |
| `backend/**` | `agents/rules/backend.md` |
| `frontend/**` | `agents/rules/frontend.md` |
| `docs/**` | `agents/rules/architecture.md`, `testing.md` |
| `intent/**` | `agents/rules/architecture.md`, `review.md` |
| `.github/**`, `scripts/**`, `docker-compose.yaml` | `agents/rules/testing.md`, `docker.md` |
| `REVIEW.md` | `agents/rules/review.md` |

- If a rule conflicts with the specifications, do not proceed based on assumptions; instead, stop work and report the conflict.
- Product and design source of truth: `docs/product-requirements.md`, `docs/architecture.md`, `docs/database.md`, `docs/openapi.yaml`, `docs/testing-strategy.md`.
