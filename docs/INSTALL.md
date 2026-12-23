# Installation and operations

Entretempo is pre-alpha. This guide is for local development and private
homologation only. **Do not expose it to the internet.**

## Requirements

- Go 1.27+
- Node 20+ and npm
- PostgreSQL 15+ (the lab used 18.x)
- Optional: Podman or Docker for the development database

## 1. Database

The application uses two PostgreSQL roles:

| Role | Use | Requirements |
|---|---|---|
| `ah_owner` | owns the schema and runs migrations | login, owns the database |
| `ah_app` | runtime | login, **no** superuser, **no** `BYPASSRLS` |

A development database with Podman:

```bash
podman run -d --rm --name et-dev-pg \
  -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=entretempo \
  -p 127.0.0.1:5432:5432 docker.io/library/postgres:18-alpine
```

Then create the roles (or use `scripts/bootstrap-db.sh` with `psql` available):

```bash
ADMIN_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5432/entretempo?sslmode=disable' \
OWNER_PASSWORD=owner APP_PASSWORD=app ./scripts/bootstrap-db.sh
```

## 2. Configuration

```bash
cp .env.example .env
export DATABASE_URL='postgres://ah_app:app@127.0.0.1:5432/entretempo?sslmode=disable'
export MIGRATION_DATABASE_URL='postgres://ah_owner:owner@127.0.0.1:5432/entretempo?sslmode=disable'
```

`APP_COOKIE_SECURE=false` is acceptable only for local HTTP. Keep it `true`
anywhere a reverse proxy terminates TLS.

### Reverse proxy and client IP

Forwarded headers (`X-Forwarded-For`) are **ignored** unless the immediate peer
is listed in `TRUSTED_PROXIES` (IPs or CIDRs). When it is, the chain is walked
right to left and the first untrusted hop is used as the client address. A
malformed chain falls back to the peer address. Never list a range you do not
control.

### MFA

Experimental TOTP MFA is enabled by setting `MFA_ENCRYPTION_KEY` (or
`MFA_ENCRYPTION_KEYS`, current key first) to the base64 of exactly 32 random
bytes (`openssl rand -base64 32`). TOTP secrets are stored encrypted with
AES-GCM; recovery codes are stored only as SHA-256 hashes and shown once.
Without a key, MFA endpoints return 503 and users with MFA enabled cannot log
in (fail closed). MFA has not been independently reviewed. Rotate keys with:

```bash
MIGRATION_DATABASE_URL='...' MFA_ENCRYPTION_KEYS='new,old' ./bin/appointmenthub mfa rotate
```

### Metrics

`METRICS_TOKEN` enables `GET /metrics` (Prometheus text). The endpoint requires
`Authorization: Bearer <token>` and is a 404 when unconfigured. It carries only
method/status labels, no paths or personal data.

## 3. Build and migrate

```bash
make web-install
make build
./bin/appointmenthub migrate up
./bin/appointmenthub migrate status
```

`make build` compiles the Svelte console and embeds `web/dist` in the Go binary.

## 4. First administrator

```bash
BOOTSTRAP_ORG_NAME='Minha Org' BOOTSTRAP_ORG_SLUG='minha-org' \
BOOTSTRAP_ADMIN_EMAIL='admin@example.test' \
BOOTSTRAP_ADMIN_PASSWORD='uma-senha-longa' \
  ./bin/appointmenthub bootstrap
```

The command is idempotent for an existing organization/admin e-mail. Use a
strong password and unset the variables afterwards.

## 5. Run

```bash
./bin/appointmenthub serve
# http://127.0.0.1:8080
```

Health endpoints: `GET /healthz` (process), `GET /readyz` (database and
migrations, 503 when not ready).

## 6. Outbox worker and retention

Real notifications are not implemented. The worker uses a local JSON-lines
sender and never contacts an external service:

```bash
APP_OUTBOX_FILE=./outbox.jsonl ./bin/appointmenthub worker
APP_OUTBOX_FILE=./outbox.jsonl ./bin/appointmenthub worker once
```

Retention is an operator command. Without `apply` it is a dry run; it requires
the migration/owner DSN because it purges across organizations:

```bash
MIGRATION_DATABASE_URL='postgres://ah_owner:owner@127.0.0.1:5432/entretempo?sslmode=disable' \
  ./bin/appointmenthub retention
MIGRATION_DATABASE_URL='...' ./bin/appointmenthub retention apply
```

Customer-scoped privacy operations are operator commands (dry run by default;
`export` writes JSON, use `--out` with 0600 permissions):

```bash
MIGRATION_DATABASE_URL='...' ./bin/appointmenthub privacy export --org 1 --customer 3 --out cliente.json
MIGRATION_DATABASE_URL='...' ./bin/appointmenthub privacy anonymize --org 1 --customer 3
MIGRATION_DATABASE_URL='...' ./bin/appointmenthub privacy anonymize --org 1 --customer 3 --apply
MIGRATION_DATABASE_URL='...' ./bin/appointmenthub privacy delete --org 1 --customer 4 --apply
```

Deletion is refused when the customer has bookings; anonymize instead. Legal
retention periods are still an owner/legal decision.

An experimental signed webhook sender can replace the file sender:

```bash
APP_WEBHOOK_URL='http://127.0.0.1:9099/hook' APP_WEBHOOK_SECRET='local-test' \
APP_WEBHOOK_ALLOW_LOCAL=true ./bin/appointmenthub worker
```

Private/loopback destinations are refused unless `APP_WEBHOOK_ALLOW_LOCAL` is
explicitly `true` (local testing). Link-local metadata addresses are always
refused, redirects are not followed and each delivery is HMAC-signed with
`X-Entretempo-Timestamp` / `X-Entretempo-Signature`.

Customer identities, bookings and audit rows are **not** purged automatically;
they need a homologated policy.

## 7. Backup and restore

Use `pg_dump`/`pg_restore` with the owner role. Example:

```bash
pg_dump -Fc "$MIGRATION_DATABASE_URL" > entretempo.dump
createdb -O ah_owner entretempo_restore
pg_restore --no-owner -d "$RESTORE_URL" entretempo.dump
```

Verify counts and `readyz` against the restored database before trusting it.

## 8. Upgrade

1. Back up.
2. Read `CHANGELOG.md`.
3. Run `./bin/appointmenthub migrate up` (every migration has a `down`).
4. Restart the server and check `/readyz`.

## Troubleshooting

| Symptom | Cause / fix |
|---|---|
| `DATABASE_URL is required` | `migrate` still loads the full config; set it even when using `MIGRATION_DATABASE_URL`. |
| `permission denied for table ...` | Migrations did not run as owner, or `ah_app` lacks grants. |
| `/readyz` returns 503 | Database unreachable or pending migrations. |
| Integration tests skipped | Set both `TEST_DATABASE_URL` and `TEST_MIGRATION_URL`. |
| Booking conflict | The slot is occupied or outside availability; query availability again. |
| `cancellation window passed` | The organization's `cancel_window_hours` was exceeded. |
