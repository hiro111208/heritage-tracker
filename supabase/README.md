# Local Supabase

This directory configures the local Supabase Auth and PostgreSQL stack used during development.

The Go API still owns application queries. The frontend uses Supabase only for Google sign-in and session tokens.

Application schema stays in `backend/migrations/` and is applied with `golang-migrate`. Do not apply `backend/migrations/local` to this database: local Supabase already provides `auth.users`.

See the root `README.md` for start, migrate, and environment steps.
