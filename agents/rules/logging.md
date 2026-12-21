---
paths:
  - .
---

# Logging

## Backend

- Log with Go `log/slog` and the JSON handler configured in `backend/cmd/api/main.go`.
- Log unexpected errors. Do not log successful routine requests at info unless they are operationally important.
- Include a stable event name such as `handler.internal` or `auth.jwks`.
- Log identifiers and summaries. Do not log whole request bodies or tokens.

## Frontend

- Do not log access tokens, refresh tokens, or Authorization headers.
- Surface user-facing errors through existing UI state. Do not dump API payloads to the console in production paths.

## Secrets

Never write authentication tokens, password reset links, API keys, database URLs with credentials, or raw personal data to logs.
