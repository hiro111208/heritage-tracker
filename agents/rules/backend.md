---
paths:
  - backend/**
---

# Backend Rules

## General Rules

- Use the Go standard library (`net/http`). Do not add a web framework or a third-party router.
- Keep module code under `backend/`. Run Go commands from `backend/` so `go.mod` is found.

## Architecture

``` text
backend/
├── cmd/api/
├── cmd/import-catalogue/
├── cmd/mint-test-jwt/
├── internal/config/
├── internal/domain/
├── internal/repository/
├── internal/postgres/
├── internal/service/
├── internal/handler/
├── internal/middleware/
├── internal/router/
├── internal/importer/
├── migrations/
├── tests/
├── Dockerfile
└── go.mod
```

Follow `docs/architecture.md` for layering, JWT verification, and authorization.

## Tests

- Unit-test services with fake repositories.
- Run repository and HTTP tests against local PostgreSQL.
- Never use hosted Supabase or production tokens in tests.
- Mint CI/local JWTs with `cmd/mint-test-jwt`. Production must not accept those test keys.
