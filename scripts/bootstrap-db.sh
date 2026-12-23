#!/usr/bin/env bash
# Creates the PostgreSQL roles and databases for development/CI.
# Requires psql with a superuser DSN in ADMIN_DATABASE_URL.
# Runtime role: no superuser, no bypassrls. Migration role: owns the schema.
set -euo pipefail

: "${ADMIN_DATABASE_URL:?set ADMIN_DATABASE_URL (superuser)}"
DB_NAME="${DB_NAME:-appointmenthub}"
OWNER_PASSWORD="${OWNER_PASSWORD:?set OWNER_PASSWORD}"
APP_PASSWORD="${APP_PASSWORD:?set APP_PASSWORD}"

psql "$ADMIN_DATABASE_URL" -v ON_ERROR_STOP=1 <<SQL
DO \$\$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'ah_owner') THEN
    CREATE ROLE ah_owner LOGIN PASSWORD '${OWNER_PASSWORD}';
  END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'ah_app') THEN
    CREATE ROLE ah_app LOGIN PASSWORD '${APP_PASSWORD}' NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE;
  END IF;
END
\$\$;
SQL

if ! psql "$ADMIN_DATABASE_URL" -Atc "SELECT 1 FROM pg_database WHERE datname = '${DB_NAME}'" | grep -q 1; then
  psql "$ADMIN_DATABASE_URL" -v ON_ERROR_STOP=1 -c "CREATE DATABASE ${DB_NAME} OWNER ah_owner"
fi

echo "roles ready; database ${DB_NAME} owned by ah_owner"
echo "migration DSN: postgres://ah_owner:...@host/${DB_NAME}"
echo "runtime DSN:   postgres://ah_app:...@host/${DB_NAME}"
