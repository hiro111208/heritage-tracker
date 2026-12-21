---
paths:
  - .
---

# Testing

Follow `docs/testing-strategy.md`. Prefer `./scripts/verify.sh` as the single local check.

## Types and commands

| Type | Tool | Location | Execution |
| ---- | ---- | -------- | --------- |
| Backend unit | Go `testing` | `backend/internal/**/*_test.go` | `go test ./...` from `backend/` |
| Backend integration / HTTP | Go `testing` + PostgreSQL | `backend/tests/`, handler tests | `go test ./...` from `backend/` |
| Frontend unit | Vitest + Testing Library | `frontend/src/**/*.test.ts(x)` | `npm run test` from `frontend/` |
| E2E | Playwright | `frontend/e2e/` | `npm run test:e2e` from `frontend/` |

Backend tests need PostgreSQL. Frontend unit tests must not call the live API.

## What each layer covers

- Unit: pure logic, validation, service rules, React components.
- Integration / HTTP: SQL, constraints, status codes, auth middleware, user isolation.
- E2E: catalogue browse/search/filter, detail modal, test sign-in, visited mark/unmark, user isolation.

## E2E data

- Seed from `backend/tests/fixtures/e2e.sql`.
- Do not depend on the full UNESCO CSV for ordinary tests.
- Do not mock the app API in Playwright.

## Test quality

- Do not commit `.only` or `.skip`.
- Do not weaken assertions to make a test pass.
- When the user asks for TDD, follow `agents/skills/tdd.md`.
- A change is not done until `./scripts/verify.sh` passes. Add `--e2e` when UI journeys, API behaviour used by the UI, fixtures, or CI change.
