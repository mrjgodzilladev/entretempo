# 04 — Invariants

Verified on a disposable PostgreSQL database after real HTTP bookings.
Query: `evidence/invariants.sql`; output: `evidence/12-invariants.log`.
All counters returned **0 violations** (3 bookings, 3 occupancy rows, 5 outbox
messages at check time).

| ID | Invariant | Enforced by | Verified |
|---|---|---|---|
| I1 | No two active occupancy rows overlap for one provider | `occupancy_no_overlap` EXCLUDE (org, provider, during) WHERE released_at IS NULL | 0 violations; `TestR2SameSlot` |
| I2 | A confirmed booking has exactly one active occupancy | booking transaction + `occupancy_active_booking_uq` | 0 violations |
| I2b | A closed booking has no active occupancy | `Cancel` releases it; other terminal states keep a past row (documented) | 0 violations for cancelled rows |
| I3 | Buffers are part of occupancy | `Create`/`Reschedule` build `tstzrange(start-buffer, end+buffer)` | integration tests |
| I4 | Idempotency returns the same result | PK `(org, scope, key)` + request hash | tests 17-18, 100×2 HTTP |
| I5 | A conflicting reschedule preserves the original | transaction rollback | integration test 12-13 |
| I6 | Occupancy references match its kind | `occupancy_reference_chk` (0008) | 0 violations |
| I7 | Booking status transitions are legal | `booking_status_transition` trigger (0008) | `TestAH3BookingStatusMachine` |
| I8 | Outbox/audit commit with the domain change | same transaction | failure rollback test |
| I9 | Instants are absolute; rules keep IANA zones | `timestamptz` + zone resolution | DST test 25 |
| I10 | References never cross organizations | composite tenant FKs (0008) | 0 violations; `TestAH3CrossTenantReferencesRejected` |
| I11 | One active occupancy per booking/block | partial unique indexes (0008) | `TestAH3OccupancyReferenceAndUniqueness` |
| I12 | Occupancy contains the service interval | `booking_occupied_contains_chk` (0008) | 0 violations |
| I13 | `cancelled` status and `cancelled_at` agree | `booking_cancelled_at_chk` (0008) | 0 violations |
| I14 | No duplicate active occupancy per booking | same as I11 | 0 violations |
| I15 | No duplicate outbox delivery log | PK `outbox_send_log.outbox_id` + `ON CONFLICT` | 0 violations |

## Notes and limits

- I1 and I10 are enforced by PostgreSQL itself; I2, I3, I5 and I8 depend on
  application code paths and are tested, not proven for every possible code
  path.
- Terminal bookings (`completed`, `no_show`) intentionally keep their
  occupancy row: the time was consumed. Only cancellation releases it.
- `released_at` is never cleared; occupancy rows are historical evidence.
- The check was run on one synthetic dataset, not a formal TLA+ model.
