# 09 — Migrations

## 1. Inventory

| Version | Purpose |
|---|---|
| 0001 | schema metadata |
| 0002 | organization, users, sessions, reset tokens |
| 0003 | professionals, services, availability, blocks, customers, bookings, occupancy, tokens, idempotency |
| 0004 | outbox, send log, worker heartbeat, audit |
| 0005 | RLS policies, tenant functions, runtime grants |
| 0006 | reschedule metadata and counter |
| 0007 | optional PostgreSQL-backed rate limit |
| **0008** | **AH-GOV-003 tenant integrity, occupancy checks and booking state machine** |

All eight were applied to a disposable PostgreSQL 18 database in this
operation (`evidence/10-migrations.log`).

## 2. Migration 0008

Up (`migrations/0008_integrity.up.sql`):

- composite `UNIQUE (id, organization_id)` keys on `app_user`, `professional`,
  `service`, `customer`, `booking`, `block`;
- composite tenant foreign keys for every cross-entity reference;
- `occupancy_reference_chk` (kind ↔ reference);
- partial unique indexes `occupancy_active_booking_uq` and
  `occupancy_active_block_uq`;
- `booking_occupied_contains_chk`;
- `booking_cancelled_at_chk`;
- `service_provider_same_org` trigger;
- `booking_status_transition` trigger.

Down (`0008_integrity.down.sql`): drops triggers, functions, indexes, checks,
foreign keys and the composite uniques, in dependency order. It changes no
data and drops no table or column.

## 3. Reproducibility and reversibility

- The runner applies each migration in a transaction and records a SHA-256
  checksum; a changed file is refused (`checksum mismatch`).
- `go test ./internal/migrate` starts from empty schemas, applies all
  migrations, verifies idempotent `Up`, then reverts **all** of them and
  verifies the schema is gone: **PASS**.
- Explicit down/up of 0008 on a database with data (3 bookings, 3 occupancy
  rows): down removed the trigger, counts unchanged; up restored it, counts
  unchanged. Recorded in `evidence/10-migrations.log`.
  An earlier attempt on the backup-drill database failed because that database
  had been restored with `--no-owner` (objects owned by `postgres`); it changed
  nothing and was discarded, as noted in the log.

## 4. Operational notes

- Migrations run as the schema owner (`MIGRATION_DATABASE_URL`), never as the
  HTTP runtime role.
- The app refuses readiness while migrations are pending.
- Adding validating foreign keys and `UNIQUE` constraints takes locks and scans
  tables. On the current pre-alpha dataset this is negligible. For a large
  production dataset, the future procedure should be `NOT VALID` + concurrent
  validation and an explicit maintenance window. **No zero-downtime claim is
  made.**
- Down migrations exist for every version, but production rollback remains an
  owner decision with a backup.
- No production database exists, so nothing was migrated in production.

## 5. Compatibility

PostgreSQL 15+ (the lab used 18.7) with `btree_gist` and `citext`. The runtime
role must not be a superuser and must not have `BYPASSRLS`.
