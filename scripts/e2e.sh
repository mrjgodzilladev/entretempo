#!/usr/bin/env bash
# Reproducible Playwright E2E: disposable database, migrations, bootstrap,
# seed, real server, browser tests. Requires PostgreSQL roles ah_owner/ah_app.
#
#   ADMIN_DATABASE_URL=postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable \
#   E2E_DATABASE_URL=postgres://ah_app:app@127.0.0.1:5432/entretempo_e2e?sslmode=disable \
#   E2E_MIGRATION_URL=postgres://ah_owner:owner@127.0.0.1:5432/entretempo_e2e?sslmode=disable \
#     ./scripts/e2e.sh
set -euo pipefail
cd "$(dirname "$0")/.."

: "${ADMIN_DATABASE_URL:?set ADMIN_DATABASE_URL (superuser)}"
: "${E2E_DATABASE_URL:?set E2E_DATABASE_URL (runtime role)}"
: "${E2E_MIGRATION_URL:?set E2E_MIGRATION_URL (owner role)}"
DB_NAME="${E2E_DB_NAME:-entretempo_e2e}"
ADMIN_EMAIL="${E2E_ADMIN_EMAIL:-admin@example.test}"
ADMIN_PASSWORD="${E2E_ADMIN_PASSWORD:-E2E-senha-longa-123}"
MFA_KEY="${E2E_MFA_KEY:-MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=}"
PORT="${E2E_PORT:-18080}"

echo "== reset $DB_NAME =="
psql "$ADMIN_DATABASE_URL" -v ON_ERROR_STOP=1 \
  -c "DROP DATABASE IF EXISTS $DB_NAME" \
  -c "CREATE DATABASE $DB_NAME OWNER ah_owner" >/dev/null

export DATABASE_URL="$E2E_DATABASE_URL"
export MIGRATION_DATABASE_URL="$E2E_MIGRATION_URL"

echo "== frontend + binary =="
(cd web && npm run build >/dev/null)
go build -o bin/appointmenthub ./cmd/appointmenthub

echo "== migrate, bootstrap, seed =="
./bin/appointmenthub migrate up >/dev/null
BOOTSTRAP_ORG_NAME='Entretempo Demo' BOOTSTRAP_ORG_SLUG='demo' \
BOOTSTRAP_ADMIN_EMAIL="$ADMIN_EMAIL" BOOTSTRAP_ADMIN_PASSWORD="$ADMIN_PASSWORD" \
  ./bin/appointmenthub bootstrap >/dev/null
psql "$E2E_MIGRATION_URL" -v ON_ERROR_STOP=1 >/dev/null <<'SQL'
INSERT INTO professional(organization_id, display_name, timezone) VALUES (1,'E2E Profissional','America/Sao_Paulo');
INSERT INTO service(organization_id, name, duration_minutes) VALUES (1,'E2E Consulta',30);
INSERT INTO service_provider(service_id, provider_id) VALUES (1,1);
INSERT INTO availability_rule(organization_id, provider_id, weekday, start_local, end_local)
  SELECT 1,1,w,'09:00','18:00' FROM generate_series(0,6) w;
SQL

echo "== server on 127.0.0.1:$PORT =="
DATABASE_URL="$E2E_DATABASE_URL" MIGRATION_DATABASE_URL="$E2E_MIGRATION_URL" \
APP_ADDR="127.0.0.1:$PORT" APP_COOKIE_SECURE=false \
RATE_LIMIT_PUBLIC=1000 RATE_LIMIT_AVAILABILITY=1000 \
APP_DEV_RESET_FILE=/tmp/entretempo-e2e-reset.txt APP_OUTBOX_FILE=/tmp/entretempo-e2e-outbox.jsonl \
MFA_ENCRYPTION_KEY="$MFA_KEY" \
  ./bin/appointmenthub serve >/tmp/entretempo-e2e-server.log 2>&1 &
SERVER_PID=$!
trap 'kill "$SERVER_PID" 2>/dev/null || true' EXIT

for _ in $(seq 1 40); do
  if curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null; then break; fi
  sleep 0.25
done
curl -sf "http://127.0.0.1:$PORT/healthz" >/dev/null || { echo "server did not start"; cat /tmp/entretempo-e2e-server.log; exit 1; }

echo "== playwright =="
cd web
E2E_BASE_URL="http://127.0.0.1:$PORT" E2E_ADMIN_EMAIL="$ADMIN_EMAIL" E2E_ADMIN_PASSWORD="$ADMIN_PASSWORD" \
  npx playwright test
