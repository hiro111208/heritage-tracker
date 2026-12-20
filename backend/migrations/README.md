# Migrations

Application schema lives in this directory and is applied with `golang-migrate`.

Local and test databases must apply the `auth.users` stub first:

```bash
migrate -path backend/migrations/local -database "$DATABASE_URL&x-migrations-table=local_schema_migrations" up
migrate -path backend/migrations -database "$DATABASE_URL" up
```

Production uses real Supabase `auth.users`. Apply only the application schema:

```bash
migrate -path backend/migrations -database "$DATABASE_URL" up
```

Do not apply `backend/migrations/local` to hosted Supabase.
