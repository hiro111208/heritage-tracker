---
paths:
  - backend/**
---

# Backend Rules

## General Rules

- Use the Go standard library (net/http, etc.). Do not add a web framework or a third-party router.

## Architecture

``` text
backend/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── domain/
│   │   ├── site.go
│   │   ├── country.go
│   │   └── visited_site.go
│   ├── repository/
│   │   ├── site_repository.go
│   │   ├── country_repository.go
│   │   └── visited_repository.go
│   ├── postgres/
│   │   ├── site_repository.go
│   │   ├── country_repository.go
│   │   └── visited_repository.go
│   ├── service/
│   │   ├── site_service.go
│   │   └── visited_service.go
│   ├── handler/
│   │   ├── site_handler.go
│   │   ├── country_handler.go
│   │   └── visited_handler.go
│   ├── middleware/
│   │   └── auth.go
│   └── router/
│       └── router.go
├── migrations/
│   └── 001_initial_schema.sql
├── tests/
├── Dockerfile
├── go.mod
└── env.example
```

## Tests