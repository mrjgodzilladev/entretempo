# 01 — Research

**Date**: 2026-12-23 · **Access**: public web and official documentation.
No code was copied from any researched project. Prices are omitted because
they were not re-verified in this operation.

## 1. Method and limits

Sources were read for concepts only: scheduling models, recurrence, timezones,
concurrency and licensing. Where a source is a vendor blog, it is treated as a
claim, not proof. PostgreSQL and Go behavior was also exercised directly in the
lab (see `09-MIGRATIONS.md` and `06-CONCURRENCY.md`).

## 2. Product landscape

| Product | Model | License / openness | Relevant lesson |
|---|---|---|---|
| **Cal.com** | hosted + self-hostable; event types, team round-robin/collective, availability schedules, buffers, calendar sync | open source; sources disagree between AGPL-3.0 and MIT for the `cal.diy` distribution → **UNVERIFIED**, verify before reuse | one source of truth for availability; re-check at write time |
| **Easy!Appointments** | self-hosted service business booking; providers, services, working plans, customers, Google Calendar sync, webhooks | **GPL-3.0** (reported by multiple sources; verify in its repository) | service + provider + working plan is enough for small businesses |
| **Rallly** | group availability polls (Doodle-like), not appointment slots | **AGPL-3.0** | polls solve a different problem; not a booking engine |
| **Calendly** | proprietary SaaS; event types, availability schedules, integrations | proprietary | customer-facing simplicity; timezone display matters |
| **TidyCal** | proprietary hosted booking pages | proprietary | one-time-payment positioning, not a technical reference |
| **Google Calendar** | proprietary service; RFC 5545 recurrence, free/busy | proprietary | recurrence is defined by `RRULE`/`EXDATE`/`RDATE` + `TZID`, not fixed offsets |

No competitor code was incorporated, so no license obligation was created.
The project remains Apache-2.0-intended (D2, not homologated).

## 3. Availability modeling

Common pattern across Cal.com, Calendly, Easy!Appointments and the project's
own Phase Zero spec:

1. **Weekly wall-clock windows** per provider (e.g. Monday 09:00–18:00).
2. **Date exceptions**: remove a window or add an extra one.
3. **Global closures** (holidays).
4. **Per-service duration and buffers**.
5. **Minimum notice and maximum horizon**.
6. **Busy time** from bookings and blocks.
7. Subtraction of busy time from windows, then candidate starts on a grid.

This is exactly the model implemented (`availability_rule`,
`availability_exception`, `holiday`, `service`, `occupancy`). The research did
not justify replacing it with an `RRULE` engine for the MVP.

## 4. Recurrence and calendar standards

**RFC 5545 (iCalendar)** defines recurrence with `RRULE`, `RDATE`, `EXDATE`,
`DTSTART` and `TZID`. Two rules are decisive:

- recurrence is expanded in the **local timezone** identified by `TZID`,
  not in UTC nor with a frozen offset;
- `UNTIL` in an `RRULE` must be expressed in **UTC** when `DTSTART` is
  timezone-aware.

Consequences adopted here: recurring rules are stored as wall-clock
`time`/`date` plus an IANA zone; instants are resolved through the zone
database; DST gaps and folds are explicit (`ResolveWall`, `WindowInterval`).

Candidate libraries:

| Library | Language | License | Use here |
|---|---|---|---|
| `teambition/rrule-go` | Go | MIT | not added; no recurrence expansion needed yet |
| `python-dateutil` | Python | Apache-2.0/BSD (dual) | research only |
| PHP `rlanvin/php-rrule` | PHP | MIT | research only |
| Rust `rrule` crate | Rust | MIT/Apache-2.0 (per crate metadata) | research only |

MIT/Apache/BSD are compatible with an Apache-2.0 project. No dependency was
added in this operation; a future `.ics` import/export should evaluate one.

## 5. PostgreSQL

Official documentation (Range Types §8.17, current as of 2026-12-23):

- `tstzrange` stores timestamp-with-time-zone ranges and supports `&&`
  overlap and `@>` containment.
- `[)` bounds make adjacent intervals non-overlapping (10:00–11:00 and
  11:00–12:00 do not conflict).
- **Exclusion constraints** express "no two rows overlap" and are enforced
  transactionally: `EXCLUDE USING GIST (room WITH =, during WITH &&)`.
- `btree_gist` is required to combine scalar equality (`provider_id`) with a
  range operator in one GiST exclusion constraint.
- GiST indexes on ranges accelerate `&&`, `@>`, `<@`, `=`.

The project already uses exactly this (`occupancy_no_overlap`, `[)`, partial
predicate `WHERE released_at IS NULL`). Direct proof of a concurrent insert
violation (`23P01`) was recorded in AH-GOV-002/R2 and remains valid; the
constraint is unchanged.

## 6. Go time

Official `time` package documentation:

- `time.Location` represents an IANA zone and its DST history; `LoadLocation`
  reads the zone database (or the embedded `time/tzdata`).
- `time.Date` normalizes skipped/repeated wall times: "the choice of time zone,
  and therefore the time, is not well-defined" during a transition. This is why
  the engine resolves wall times itself while gaps/folds are in play.
- `time.Duration` has no day unit precisely to avoid DST confusion. The project
  therefore uses `AddDate(0,0,n)` for calendar-day horizons and `Add` for
  absolute durations (notice, buffers).
- A `Time` also carries a monotonic reading; persisted timestamps do not. The
  project compares persisted instants with `Equal`, not `==`.

## 7. Scheduling behaviors worth borrowing

| Behavior | Seen in | Status here |
|---|---|---|
| buffers before/after service | Cal.com, Calendly | implemented (occupancy includes them) |
| minimum notice / rolling horizon | Cal.com, Calendly | implemented |
| provider timezone with customer-local display | all | implemented (instants + IANA zone in responses) |
| cancellation window | service businesses | implemented (default 24 h) |
| reschedule allowance | common | implemented (default 1) |
| team / multiple providers | Cal.com, Easy!Appointments | implemented (provider scope + transfer) |
| shared resources (rooms/equipment) | facility tools | **deferred** (needs a product decision) |
| recurring bookings | Cal.com, Calendly | **deferred** (weekly rules only) |
| calendar export / `.ics` | all | **deferred** |
| webhooks / external notifications | Cal.com, Easy!Appointments | **deferred** (outbox ready) |
| payments | Cal.com, Calendly | out of scope |

## 8. Decisions taken from this research

1. Keep weekly wall-clock rules; do not add an RRULE engine yet.
2. Keep the exclusion constraint as the last line of defense; application
   revalidation is not a substitute.
3. Store instants as `timestamptz`, never fixed offsets, for recurring rules.
4. Use `AddDate` for calendar-day horizons.
5. Add no new third-party dependency in this operation.
6. Treat group polls (Rallly) as a different product, not a competitor to copy.

## 9. Sources

- PostgreSQL 19 docs, Range Types: https://www.postgresql.org/docs/current/rangetypes.html
- Go `time` docs: https://pkg.go.dev/time
- RFC 5545: https://www.rfc-editor.org/rfc/rfc5545
- `teambition/rrule-go`: https://github.com/teambition/rrule-go
- Cal.com double-booking material: https://cal.com/blog/double-booking
- Easy!Appointments/Rallly license comparison: https://opensourceprojects.cc/alternatives/calendly
- Self-hosted scheduling comparison: https://www.bigiron.cc/guides/cal-dot-com-vs-easy-appointments-vs-rallly-self-hosted-scheduling
- Nylas scheduling API comparison (revalidation at write time): https://developer.nylas.com/docs/cookbook/scheduler/scheduling-api-alternatives

All URLs accessed 2026-12-23. Vendor claims are marked as claims.
