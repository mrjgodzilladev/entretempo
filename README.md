# Entretempo

Self-hostable appointment scheduling for solo professionals and small teams.

> **Name decided 2026-12-23:** *Entretempo*. The project was previously
> codenamed *AppointmentHub*. The Go module path and the binary name still use
> the old codename and will be renamed in a dedicated change.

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
- Experimental TOTP MFA with hashed one-time recovery codes, replay protection
  and reauthentication for sensitive changes. **Not independently reviewed.**
- Explicit trusted-proxy policy: forwarded headers are honored only from
  configured proxies, never from arbitrary clients.
- Row Level Security as defense in depth, plus cross-tenant foreign keys.
- Weekly availability rules, date exceptions, holidays, buffers, minimum
  notice, maximum horizon and IANA timezones (including DST gaps and folds).
- Transactional booking with an occupancy ledger and a PostgreSQL exclusion
  constraint: overlapping active bookings are impossible at the storage layer.
- Shared rooms/equipment: a service can require resources, and bookings compete
  for them in a second exclusion-constrained ledger across providers.
- Idempotent creation and rescheduling, cancellation windows, reschedule limits,
  transfer between professionals, completion and no-show.
- MFA encryption-key rotation (multi-key configuration, opportunistic
  re-encryption, `mfa rotate`).
- Operator privacy commands: customer export, anonymization and controlled
  deletion (dry run by default, never exposed over HTTP).
- Bounded RFC 5545 recurrence preview (strict subset, 366 occurrences, 2-year
  horizon, DST gap/fold policy). Series are not persisted yet.
- A functional web console (public booking, manage link, admin agenda in list/
  week/month views, catalog, resources, availability, recurrence preview,
  settings, diagnostics and MFA management). It is intentionally plain.
- Transactional outbox with a local synthetic sender (never real e-mail), an
  experimental signed webhook sender with SSRF-safe dialing, a worker command,
  retention tooling, health checks, structured logs and optional Prometheus
  metrics behind a bearer token.
- One-way `.ics` export of a booking (no recurrence).

## What does not exist yet

- Real outbound e-mail/SMS/push and two-way calendar sync.
- Payments, persisted recurring booking series, seats and resource capacity > 1.
- Independently reviewed MFA and a manual accessibility audit.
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

Browser E2E (Playwright) runs against a real server and disposable database:

```bash
cd web && npm run test:e2e:install   # once
ADMIN_DATABASE_URL=... E2E_DATABASE_URL=... E2E_MIGRATION_URL=... ./scripts/e2e.sh
```

CI runs the same suite with a PostgreSQL service container.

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

Apache-2.0 for the code authored in this repository (owner decision
2026-12-23, after a technical compatibility review documented in
`docs/governance/ah-gov-003b/01-LICENSE-REVIEW.md`). Third-party attributions
are in [NOTICE](NOTICE). This is not legal advice; a legal audit is still
pending. See [LICENSE](LICENSE).
