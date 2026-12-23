# 02 — Architecture

## 1. Shape

Modular monolith: one Go binary, one PostgreSQL database, one embedded Svelte
console. No microservices, no external queue, no event sourcing.

```
cmd/appointmenthub
  └── internal/httpserver ──► config, health, i18n, apperr, identity, scheduling
          │
          ├── internal/identity ─────► database
          ├── internal/scheduling ───► database, notifications, audit, authz
          ├── internal/notifications ► database
          └── internal/health ──────► interfaces (Pinger, MigrationStatus)
internal/database ──► pgxpool
internal/migrate  ──► pgxpool
```

Boundaries are verified by `scripts/check-boundaries.sh` (PASS in
`evidence/04-static.log`). The public overview is `docs/ARCHITECTURE.md`.

## 2. Data model (M2 + AH-GOV-003)

- Tenancy: `organization`, `app_user`.
- Scheduling actors: `professional`, `service`, `service_provider`.
- Availability: `availability_rule`, `availability_exception`, `holiday`.
- Commitments: `block`, `booking`, `occupancy` (single ledger),
  `booking_token`, `idempotency_key`.
- Operations: `outbox_message`, `outbox_send_log`, `worker_heartbeat`,
  `audit_log`.

Capacity is one booking per provider at a time. There are no shared physical
resources, holds or recurrence rows.

## 3. Critical invariants

| # | Invariant | Enforced by |
|---|---|---|
| I1 | No overlapping active occupancy for a provider | `occupancy_no_overlap` exclusion constraint |
| I2 | A confirmed booking has exactly one active occupancy | application + `occupancy_active_booking_uq` |
| I3 | Buffers are part of occupancy | booking transaction |
| I4 | Idempotent creation/rescheduling | PK `(org, scope, key)` + stored request hash |
| I5 | Original preserved on reschedule conflict | transaction rollback |
| I6 | Blocks and bookings share one ledger | same `occupancy` table/constraint |
| I7 | Booking status is a guarded state machine | `booking_status_transition` trigger |
| I8 | Audit/outbox commit with the domain change | same transaction |
| I9 | Instants are absolute; rules store IANA zones | `timestamptz` + zone resolution |
| I10 | References never cross organizations | composite tenant FKs (0008) |
| I11 | Occupancy references match their kind | `occupancy_reference_chk` |
| I12 | Occupancy contains the service interval | `booking_occupied_contains_chk` |
| I13 | Cancelled status and timestamp agree | `booking_cancelled_at_chk` |

I10–I13 are new in AH-GOV-003 (migration `0008`).

## 4. Write paths

- **Create**: org shared lock → provider lock → load/validate → idempotency →
  availability → booking + occupancy + token + outbox + audit → commit.
- **Reschedule**: same locks → idempotency record → token/authz → limit →
  availability excluding itself → move occupancy + booking → rotate token →
  outbox + audit.
- **Cancel**: org shared → provider lock → token/authz → window → status +
  release occupancy + revoke token → outbox + audit.
- **Complete/No-show**: org shared → provider lock → authz → started check →
  guarded status update → outbox + audit. New in AH-GOV-003.
- **Block / global block**: provider lock(s), or exclusive org lock for all
  providers.
- **Availability rule/exception**: now takes the provider lock, so it cannot
  commit in the middle of a booking validation.

## 5. Read paths

Availability recomputes from rules, exceptions, holidays and occupancy. It
never trusts cached slots. Admin listings are RLS-scoped and paginated.
Public provider DTOs no longer expose `user_id`.

## 6. Time model

- Persist `timestamptz`; return UTC.
- Rules are wall-clock + IANA zone.
- DST gap: clip; fold: enumerate both instants.
- `time/tzdata` is embedded so zones resolve on minimal images.
- Horizon uses calendar days; notice uses absolute duration.

## 7. Security architecture

- Server-side authorization matrix + provider scope.
- RLS transaction context per request; runtime role not superuser and no
  `BYPASSRLS`.
- Session/CSRF cookies; hashed tokens at rest.
- Tenant composite FKs as a second line.
- No forwarded-header trust.

## 8. Gaps and risks

| Gap | Impact | Status |
|---|---|---|
| No MFA | public/admin accounts | deferred (owner decision) |
| Credential tables (`app_user`, `session`) have no RLS | defense in depth | documented risk, deferred |
| No shared resources/rooms | team scheduling | deferred |
| No recurrence / `.ics` | product surface | deferred |
| No external notification sender | reminders | outbox ready, sender deferred |
| No metrics endpoint | observability | deferred |
| Module path/binary still `appointmenthub` | naming | deferred rename |
| `scheduling` mixes domain and SQL | maintainability | accepted for M2 |

None of these is claimed as solved.
