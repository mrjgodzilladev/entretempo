#!/usr/bin/env bash
# Local, verifiable CI. No network access is required once dependencies exist.
set -euo pipefail
cd "$(dirname "$0")/.."

echo '== gofmt =='
files=$(gofmt -l cmd internal migrations web/embed.go)
if [ -n "$files" ]; then
  echo "unformatted files: $files" >&2
  exit 1
fi

echo '== go vet =='
go vet ./...

echo '== go test (unit + PostgreSQL integration when configured) =='
if [ -z "${TEST_DATABASE_URL:-}" ] || [ -z "${TEST_MIGRATION_URL:-}" ]; then
  echo 'SKIP integration: TEST_DATABASE_URL and TEST_MIGRATION_URL are required. PostgreSQL is mandatory; SQLite is not a substitute.'
fi
go test -p 1 ./...

echo '== frontend typecheck and build =='
if [ -d web/node_modules ]; then
  (cd web && npm run check && npm run build)
else
  echo 'SKIP: web/node_modules missing. Run: cd web && npm ci'
fi

echo '== go build =='
go build ./...

echo 'CI OK (skips are reported above, never silently passed)'
