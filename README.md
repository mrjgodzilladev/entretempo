# Entretempo

Self-hostable appointment scheduling for solo professionals and small teams.

> **Naming is not homologated.** *Entretempo* is the working name; the project
> was previously codenamed *AppointmentHub*. The Go module path and the binary
> name still use the old codename and will be renamed in a dedicated change.

> **Maturity: pre-alpha (M2, private homologation with caveats).** Identity,
> authorization, organization isolation, availability, bookings, blocks,
> cancellation, rescheduling, idempotency, a transactional outbox and an audit
> trail exist at the API level. There is **no** MFA, external calendar sync,
> payments, recurring bookings, shared physical resources, production
> hardening, or public service. **Do not use it with real customer data yet.**

## What works today

- Organizations, team users, roles (`admin`, `professional`, `reception`) and
  server-side authorization.
- Session login with hashed sessions, CSRF protection, lockout and rate limits.
- Row Level Security as defense in depth, plus cross-tenant foreign keys.
- Weekly availability rules, date exceptions, holidays, buffers, minimum
  notice, maximum horizon and IANA timezones (including DST gaps and folds).
- Transactional booking with an occupancy ledger and a PostgreSQL exclusion
  constraint: overlapping active bookings are impossible at the storage layer.
- Idempotent creation and rescheduling, cancellation windows, reschedule limits,
  transfer between professionals, completion and no-show.
- A functional web console (public booking, manage link, admin agenda, catalog,
  availability, settings and diagnostics). It is intentionally plain.
- Transactional outbox with a local synthetic sender (never real e-mail), a
  worker command, retention tooling, health checks and structured logs.

## What does not exist yet

- Real notification delivery (SMTP, SMS, push) and calendar sync.
- Payments, recurring bookings, seats, shared rooms/equipment, webhooks.
- MFA, a trusted-proxy policy, manual accessibility audit, browser E2E suite in CI.
- Any legal, privacy or security certification. See [SECURITY.md](SECURITY.md).

## Stack

- **Go 1.27** modular monolith.
- **PostgreSQL 15+** as the only database (the lab used 18.x; no SQLite fallback).
- **Svelte 5 + strict TypeScript**, built with Vite and embedded in the Go binary.

## Quick start

Requirements: Go 1.27+, Node 20+ and npm, PostgreSQL 15+.

```bash
# 1. PostgreSQL (Podman; an equivalent Compose file is in deploy/)
podman run -d --rm --name et-dev-pg \
  -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=entretempo \
  -p 127.0.0.1:5432:5432 docker.io/library/postgres:18-alpine

# 2. Configuration
cp .env.example .env
export DATABASE_URL='postgres://ah_app:app@127.0.0.1:5432/entretempo?sslmode=disable'
export MIGRATION_DATABASE_URL='postgres://ah_owner:owner@127.0.0.1:5432/entretempo?sslmode=disable'

# 3. Frontend dependencies and build
make web-install
make build

# 4. Roles and migrations (the runtime role is not a superuser)
ADMIN_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5432/entretempo?sslmode=disable' \
OWNER_PASSWORD=owner APP_PASSWORD=app ./scripts/bootstrap-db.sh
./bin/appointmenthub migrate up

# 5. First admin (once), then run
BOOTSTRAP_ORG_NAME='Minha Org' BOOTSTRAP_ORG_SLUG='minha-org' \
BOOTSTRAP_ADMIN_EMAIL='admin@example.test' BOOTSTRAP_ADMIN_PASSWORD='troque-esta-senha' \
  ./bin/appointmenthub bootstrap
./bin/appointmenthub serve
# http://127.0.0.1:8080
```

More detail in [docs/INSTALL.md](docs/INSTALL.md).

## Testing

```bash
make test          # unit tests
make integration   # requires TEST_DATABASE_URL (real PostgreSQL)
make lint
make ci            # reports skips, never hides them
```

Integration tests require both `TEST_DATABASE_URL` (runtime role) and
`TEST_MIGRATION_URL` (schema owner). **SQLite is not a substitute.** The
migration test creates and drops schemas in that disposable database.

## Repository layout

```
cmd/appointmenthub/     application entry point (serve, migrate, bootstrap, worker, retention)
internal/config/        validated environment configuration
internal/apperr/        stable, safe client error envelope
internal/logging/       JSON logs with secret redaction
internal/i18n/          pt-BR/en catalogs
internal/health/        liveness and readiness
internal/database/      PostgreSQL pool and tenant context
internal/migrate/       transactional migration runner with advisory lock
internal/identity/      authentication, sessions, rate limits
internal/scheduling/    availability engine, bookings, occupancy, admin services
internal/notifications/ transactional outbox and synthetic sender
internal/retention/     operator-run purge of expired operational data
internal/httpserver/    routes, middleware and handlers
migrations/             versioned SQL (up/down)
web/                    Svelte + strict TypeScript console
docs/                   architecture, API, install and governance evidence
deploy/compose.dev.yml  development PostgreSQL
scripts/                local CI and boundary checks
```

## Documentation

- [docs/INSTALL.md](docs/INSTALL.md) — installation and operations.
- [docs/API.md](docs/API.md) and [docs/api/openapi.yaml](docs/api/openapi.yaml) — HTTP API.
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) and [docs/architecture/modules.md](docs/architecture/modules.md).
- [ROADMAP.md](ROADMAP.md), [CHANGELOG.md](CHANGELOG.md), [CONTRIBUTING.md](CONTRIBUTING.md).
- `docs/governance/` — Phase Zero, AH-GOV-001, AH-GOV-002, AH-GOV-002A and AH-GOV-003 reports and evidence.

## Security

Read [SECURITY.md](SECURITY.md). There is no declared LGPD, GDPR, HIPAA or any
other legal compliance, and no external security audit.

## License

Apache-2.0 is the intended license, subject to the owner's legal audit. See
[LICENSE](LICENSE).
