# 07 — Shared resources

## 1. Model (migration 0010)

| Table | Purpose |
|---|---|
| `resource` | one bookable unit (a room, a projector); `UNIQUE (org, name)` |
| `service_resource` | a service requires a resource; composite FKs to service and resource |
| `resource_occupancy` | resource-side ledger: `during tstzrange`, `booking_id` XOR `block_id`, `released_at` |

`resource_occupancy` has:

```sql
EXCLUDE USING gist (organization_id WITH =, resource_id WITH =, during WITH &&)
  WHERE (released_at IS NULL)
```

plus a partial unique index on active `(booking_id, resource_id)`, RLS by
organization, and composite tenant foreign keys.

## 2. Booking integration

- Create: provider lock, then resource advisory locks in ascending resource
  order (separate lock namespace), then availability validation, booking,
  provider occupancy and resource occupancy in the same transaction.
- Reschedule: same locks; active resource rows are replaced with the new
  interval; a conflict rolls back the whole move (the original is preserved).
- Cancel: resource rows are released together with provider occupancy.
- Complete/no-show: rows are kept (the time was consumed).
- Transfer: the service and time do not change, so the resource rows do too.

Availability subtracts resource occupancy for every resource required by the
service, excluding the booking being rescheduled.

## 3. Verified

- Two providers offering the same service at the same time: exactly one books,
  the other gets `ErrConflict`; exactly one resource occupancy row.
- Availability of the losing provider no longer offers the start.
- Cancel releases the resource; reschedule into a busy resource fails and
  preserves the original.
- Cross-organization assignment is rejected by the service and by the database.
- Direct overlapping resource occupancy is rejected with `23P01`.
- Invariants R1–R7: 0 violations (`../../ah-gov-004/evidence/03-invariants.log`).

## 4. Limits

- One unit per resource: two identical rooms are two rows. Capacity > 1 is not
  modeled.
- No resource-side blocks yet (the ledger has `block_id`, but no API creates
  them).
- No resource-specific working hours; resources are available whenever not
  occupied.
- No UI for resource blocks or per-resource calendars.
- Recurring series will need to reserve resources per occurrence.
