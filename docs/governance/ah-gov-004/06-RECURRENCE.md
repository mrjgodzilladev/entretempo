# 06 — Recurrence

## 1. What is implemented

`internal/scheduling/recurrence.go`:

- Strict RFC 5545 **subset** parser: `FREQ=DAILY|WEEKLY|MONTHLY`,
  `INTERVAL` 1–52, exactly one of `COUNT` (1–366) or `UNTIL`, `BYDAY` for
  weekly and `BYMONTHDAY` (1–31) for monthly. Unknown keys are rejected instead
  of ignored.
- Bounded expansion: at most **366 occurrences** and a **two-year** wall-clock
  horizon. Infinite rules are rejected at parse time.
- IANA timezone resolution through the existing `ResolveWall`:
  - **DST gap** (nonexistent wall time): the occurrence is **skipped** and does
    not consume `COUNT` (matches the RFC's "invalid instances are ignored");
  - **DST fold** (ambiguous wall time): the **earliest** instant is chosen.
- Read-only `POST /api/v1/admin/recurrence/preview` (permission
  `booking:read`, CSRF) and a console preview.
- Tests: parsing/rejection, weekly BYDAY, monthly day-31 skips, UNTIL, hard
  cap/truncation, gap, fold, plus `FuzzRecurrenceExpand` (314,710 executions).

## 2. What is NOT implemented

- Persisted recurring booking series and series-level tokens.
- Series conflict policy at creation (fail/skip), occurrence exceptions,
  individual edits, series cancellation.
- `RRULE`/`EXDATE` in `.ics` export (the export remains a single VEVENT).
- Full RFC 5545 support (`SECONDLY`, `MINUTELY`, `HOURLY`, `YEARLY`, `BYSETPOS`,
  `WKST`, negative month days, `RDATE`).

No claim of full RFC 5545 support is made.

## 3. Design notes for the next increment

A series should be a `booking_series` row plus one normal booking per
occurrence (keeping the existing occupancy, idempotency and resource ledger).
Expansion is bounded before insert; each occurrence is created inside a
savepoint so a conflict can roll back one occurrence without aborting the
series when the policy is "skip". A series token could authorize listing and
cancelling future occurrences, while each occurrence keeps its own manage
token. Conflict policy must be explicit and tested: `fail` (all-or-nothing,
default) or `skip` (report skipped occurrences).
