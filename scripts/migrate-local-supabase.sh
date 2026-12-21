#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
database_url="${DATABASE_URL:-postgres://postgres:postgres@127.0.0.1:54322/postgres?sslmode=disable}"

if ! command -v migrate >/dev/null 2>&1; then
  echo "golang-migrate is required. Install it with:" >&2
  echo "  go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@v4.20.1" >&2
  exit 1
fi

migrate -path "$root/backend/migrations" -database "$database_url" up
