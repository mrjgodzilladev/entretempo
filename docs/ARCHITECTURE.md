# Architecture

Entretempo is a **modular monolith**: one Go binary, one PostgreSQL database,
one embedded Svelte console. It deliberately avoids microservices, an external
queue and eventual consistency inside a booking transaction.

## Runtime shape

```
browser (Svelte/TS)
   │  HTTP + cookies
   ▼
internal/httpserver ── middleware: request id, logging, recover, security headers, timeout
   │
   ├── internal/identity      auth, sessions, CSRF, rate limits
   ├── internal/scheduling    availability, bookings, occupancy, admin services
   ├── internal/notifications transactional outbox (same DB transaction)
   └── internal/health        liveness/readiness
   │
   ▼
internal/database (pgx pool + tenant context) ──► PostgreSQL
```

Module dependency rules are enforced by `scripts/check-boundaries.sh`; the map
is in [architecture/modules.md](architecture/modules.md).

## Data model

Core tables (migrations `0001`–`0010`):

- `organization`, `app_user`, `session`, `password_reset_token`
- `professional`, `service`, `service_provider`
- `availability_rule`, `availability_exception`, `holiday`, `block`
- `customer`, `booking`, `occupancy`, `booking_token`, `idempotency_key`
- `resource`, `service_resource`, `resource_occupancy`
- `outbox_message`, `outbox_send_log`, `worker_heartbeat`, `audit_log`

`occupancy` is the single ledger for provider time. `resource_occupancy` is
the parallel ledger for shared rooms/equipment, with the same `[)` range and
exclusion approach keyed by resource. Every active row in each ledger
participates in an exclusion constraint, so overlaps are impossible at the
storage layer. The provider ledger uses:

```sql
EXCLUDE USING gist (
  organization_id WITH =,
  provider_id WITH =,
  during WITH &&
) WHERE (released_at IS NULL)
```

on `tstzrange` with `[)` bounds and `btree_gist`. The database, not the
frontend, makes overlapping active occupancy impossible.

## Booking transaction

1. Take an organization shared advisory lock and an exclusive lock for the
   provider (transaction-scoped).
2. Load provider, service and the service/provider offering.
3. Insert the idempotency key (`ON CONFLICT DO NOTHING`) and either replay the
   stored result or continue.
4. Recompute availability inside the transaction (rules, exceptions, holidays,
   buffers, occupancy) and require the requested start to be an exact slot.
5. Insert the booking, its occupancy row, a hashed manage token, an outbox
   message and an audit row.
6. Store the idempotency result and commit.

Any failure rolls back every step. Reschedule/cancel/complete take the same
locks, so they serialize with bookings and blocks on that provider.

## Time

- Instants are stored as `timestamptz` and returned in UTC.
- Recurring local rules are stored as wall-clock `time`/`date` plus an IANA
  timezone on the provider; no fixed offset is persisted for rules.
- Wall time → instant resolution explicitly handles DST gaps (clip) and folds
  (both occurrences). The IANA database is embedded in the binary.
- Maximum advance is calendar-day based; minimum notice is an absolute
  duration.

## Multi-tenancy and authorization

- One organization per installation (D5), with RLS as defense in depth.
- `database.InTx` sets `app.organization_id`, `app.user_role` and
  `app.provider_id` with transaction-local `set_config`.
- Application authorization is server-side (`authz` matrix + provider scope),
  never trusted from the client.
- Migration `0008` adds composite tenant foreign keys so a row cannot
  reference another organization's provider, service, customer or user.

## Reliability

- Transactional outbox: messages are written in the booking transaction and
  delivered by a separate worker with `FOR UPDATE SKIP LOCKED`, leases,
  exponential retry and a dead state. The only sender is a local file adapter.
- Structured JSON logs with redaction; request ids.
- `/healthz` and `/readyz`; migrations are checked at readiness.
- Optional Prometheus `/metrics` behind a bearer token with bounded labels.
- Retention is an explicit operator command, never an HTTP endpoint.

## Security posture

Implemented: Argon2id passwords, hashed session and booking tokens, CSRF,
login lockout and rate limits, CSP/security headers, RLS, tenant FKs, explicit
trusted-proxy policy, experimental TOTP MFA (encrypted secrets, hashed recovery
codes, replay protection), bearer-protected Prometheus metrics, no
forwarded-header trust by default.

Not implemented: independent MFA review, external audit, manual accessibility
audit, final retention policy. See
[SECURITY.md](../SECURITY.md) and the governance reports.

## Deliberate limits

No recurrence engine (weekly rules only), no shared physical resources, no
payments, no two-way calendar sync, no webhook subscriptions, no real
notifications. One-way `.ics` export and an experimental signed webhook sender
exist. These are backlog items, not hidden capabilities.
