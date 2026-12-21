#!/usr/bin/env bash
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
run_e2e=0

if [[ "${1:-}" == "--e2e" ]]; then
  run_e2e=1
elif [[ "${1:-}" != "" ]]; then
  echo "usage: ./scripts/verify.sh [--e2e]" >&2
  exit 2
fi

echo "==> backend: gofmt"
unformatted="$(gofmt -l "$root/backend")"
if [[ -n "$unformatted" ]]; then
  echo "gofmt needed:" >&2
  echo "$unformatted" >&2
  exit 1
fi

echo "==> backend: go vet"
(cd "$root/backend" && go vet ./...)

echo "==> backend: go test"
(cd "$root/backend" && go test ./...)

echo "==> frontend: lint"
(cd "$root/frontend" && npm run lint)

echo "==> frontend: unit tests"
(cd "$root/frontend" && npm run test)

echo "==> frontend: build"
(cd "$root/frontend" && npm run build)

if [[ "$run_e2e" -eq 1 ]]; then
  echo "==> e2e: Playwright"
  (cd "$root/frontend" && npm run test:e2e)
fi

echo "verify: ok"
