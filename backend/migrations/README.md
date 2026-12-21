# Migrations

Application schema lives in this directory and is applied with `golang-migrate`.

## Local Supabase

Local development uses the real Supabase `auth.users` table. Apply only the application schema:

```bash
./scripts/migrate-local-supabase.sh
```

## Tests

Automated tests use disposable PostgreSQL and must apply the `auth.users` stub first:

```bash
migrate -path backend/migrations/local -database "$DATABASE_URL&x-migrations-table=local_schema_migrations" up
migrate -path backend/migrations -database "$DATABASE_URL" up
```

## Hosted Supabase

Production uses real Supabase `auth.users`. Apply only the application schema:

```bash
migrate -path backend/migrations -database "$DATABASE_URL" up
```

Do not apply `backend/migrations/local` to local or hosted Supabase.
