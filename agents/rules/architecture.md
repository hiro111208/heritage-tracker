---
paths:
  - .
---

# Architecture

Follow `docs/architecture.md`. This repo is a Go API plus a React frontend.

## Backend

Place code by layer under `backend/internal/`:

- `domain/` – entities and value types
- `repository/` – data-access contracts
- `postgres/` – PostgreSQL adapters
- `service/` – use cases and business rules
- `handler/` – HTTP parsing and DTO mapping
- `middleware/` – auth and cross-cutting HTTP concerns
- `router/` – route registration
- `config/` – environment loading

Dependency direction: `handler -> service -> repository interface <- postgres`.

`cmd/api/main.go` is the composition root. Do not put SQL in handlers or business logic in repositories beyond persistence.

## Frontend

Place UI by feature under `frontend/src/features/`:

- `catalogue/`, `visited/`, `site-detail/`, `auth/`
- Shared UI in `frontend/src/components/`
- HTTP clients in `frontend/src/api/`

The frontend talks to the Go API. It does not query PostgreSQL.

## Shared rules

- One file, one responsibility.
- Keep business decisions in pure functions where practical.
- Push DB I/O, HTTP, time, and environment access to a thin outer layer.
- Do not accept a client-supplied user ID for personal operations. Scope visited data by the verified JWT subject.
