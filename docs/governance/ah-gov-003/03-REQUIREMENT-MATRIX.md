# 03 — Requirement matrix

Legend: **VERIFIED** (executed and checked in this operation) ·
**IMPLEMENTED** (code exists, not fully verified) · **PARTIAL** ·
**BLOCKED** (requires a human/owner) · **DEFERRED** (consciously not done) ·
**NOT STARTED**.

## Summary

| Status | Count |
|---|---|
| VERIFIED | 93 |
| IMPLEMENTED | 2 |
| PARTIAL | 2 |
| BLOCKED | 2 |
| DEFERRED | 4 |
| NOT STARTED | 0 |

Percentage of rows verified: **93/103 ≈ 90%**. "Verified" means tested in this
operation, not production-ready. Deferred and blocked rows are listed in
`11-BACKLOG.md`.

## Matrix

### Context and audit

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| C1 | Recover Phase Zero, ADRs, D1–D10, M0–M2 state | VERIFIED | `00-BASELINE.md` |
| C2 | Preserve prior decisions until evidence justifies revision | VERIFIED | no ADR or owner decision rewritten |
| C3 | Confirm the real stack before changes | VERIFIED | Go 1.27.4, Node 26, PostgreSQL 18 |
| C4 | Inspect structure, modules, migrations, constraints, transactions, secrets | VERIFIED | `02-ARCHITECTURE.md`, baseline tests |
| C5 | Run existing tests, build and lint | VERIFIED | `evidence/06-go-test.log`, `04-static.log`, `05-frontend.log` |
| C6 | Do not initialize Git inside another repository | VERIFIED | no parent repo; root confirmed |

### P0 — consistency

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| P0-1 | Organization and professional model | VERIFIED | composite tenant FKs (0008), test `TestAH3CrossTenantReferencesRejected` |
| P0-2 | Services | VERIFIED | existing + validation, `TestAH3Settings`/integration |
| P0-3 | Shared resources (rooms, equipment) | DEFERRED | not modeled; needs a product decision |
| P0-4 | Availability | VERIFIED | integration tests, DST test 25 |
| P0-5 | Exceptions and holidays | VERIFIED | test 8, `TestAH3AvailabilityExceptionPreventsBooking` |
| P0-6 | Bookings | VERIFIED | full scheduling suite |
| P0-7 | Integrity constraints in PostgreSQL | VERIFIED | migration 0008, `TestAH3OccupancyReferenceAndUniqueness` |
| P0-8 | Overlap prevention | VERIFIED | exclusion constraint, `TestR2SameSlot`, 100-client HTTP run |
| P0-9 | Transactions | VERIFIED | failure rollback test 19 |
| P0-10 | Idempotency | VERIFIED | tests 17-18, 100×2 HTTP run |
| P0-11 | Concurrency control | VERIFIED | locks + constraint, race detector |
| P0-12 | Reproducible migrations | VERIFIED | `TestUpDownIntegration` on disposable DB |
| P0-13 | Error handling | VERIFIED | stable codes, 503 outage mapping test |

### P1 — lifecycle

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| P1-1 | Create | VERIFIED | API + UI smoke |
| P1-2 | Confirm | VERIFIED | created `confirmed`; no pending state exists (documented) |
| P1-3 | Cancel | VERIFIED | public window + staff, concurrent cancel test |
| P1-4 | Reschedule | VERIFIED | idempotency, limit, token rotation, concurrent tests |
| P1-5 | Expire | DEFERRED | no pending/hold state to expire |
| P1-6 | Complete | VERIFIED | new `Complete` + trigger; `TestAH3BookingLifecycle` |
| P1-7 | No-show | VERIFIED | new `NoShow`; same test |
| P1-8 | History | VERIFIED | admin and manage-token history |
| P1-9 | Change reasons | VERIFIED | cancel/reschedule reason stored/audited |
| P1-10 | Transition validation | VERIFIED | Go checks + `booking_status_transition` |
| P1-11 | Advance/notice rules | VERIFIED | min notice, past booking test |
| P1-12 | Cancellation policy | VERIFIED | 24 h default preserved; final policy still owner's |

### P2 — availability

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| P2-1 | Weekly hours | VERIFIED | engine + rules API |
| P2-2 | Unavailable days | VERIFIED | exception test |
| P2-3 | Specific exceptions | VERIFIED | `extra`/`unavailable` |
| P2-4 | Intervals and merging | VERIFIED | `TestSubtractAndAdjacency`, properties |
| P2-5 | Service duration | VERIFIED | booking end computed from service |
| P2-6 | Buffers | VERIFIED | occupancy includes before/after |
| P2-7 | Minimum notice | VERIFIED | engine `earliest` |
| P2-8 | Maximum horizon | VERIFIED | calendar-day horizon, test 25 |
| P2-9 | IANA timezones | VERIFIED | provider zone + embedded tzdata |
| P2-10 | DST changes | VERIFIED | test 25 (gap hour absent, both fold instants) |
| P2-11 | Resource conflicts | DEFERRED | no shared resources |

### P3 — API and interface

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| P3-1 | Documented API | IMPLEMENTED | `docs/API.md`, `docs/api/openapi.yaml` (39 paths, YAML validated) |
| P3-2 | Input validation | VERIFIED | length/range checks, invalid timezone test |
| P3-3 | Stable error codes | VERIFIED | code table + smoke assertions |
| P3-4 | Authorization | VERIFIED | permission middleware + provider scope tests |
| P3-5 | Pagination | VERIFIED | limit/offset on agenda and customers |
| P3-6 | Filters | VERIFIED | provider, status, date range |
| P3-7 | Administration | VERIFIED | admin routes + UI |
| P3-8 | Functional calendar | PARTIAL | agenda list with detail/history; no visual month/week grid |
| P3-9 | Service management | VERIFIED | API + UI creation |
| P3-10 | Availability management | VERIFIED | rules/exceptions/blocks API + UI |
| P3-11 | Booking flow | VERIFIED | public UI + smoke |
| P3-12 | History | VERIFIED | API + UI |
| P3-13 | Settings | VERIFIED | GET/PATCH + UI |
| P3-14 | Frontend validates the backend | VERIFIED | Playwright: login, agenda, detail, settings, diagnostics, service creation |
| P3-15 | No redesign/animation investment | VERIFIED | plain console, existing styles |

### P4 — reliability

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| P4-1 | Transactional outbox | VERIFIED | same-transaction enqueue |
| P4-2 | Retries | VERIFIED | backoff/dead test |
| P4-3 | Consumer idempotency | VERIFIED | dedupe + send log + concurrent claims |
| P4-4 | Experimental notifications | VERIFIED | local file sender only, no third party |
| P4-5 | Structured logs | VERIFIED | JSON, redaction tests |
| P4-6 | Health checks | VERIFIED | `/healthz`, `/readyz` |
| P4-7 | Audit | VERIFIED | booking history + audit table |
| P4-8 | Backup | VERIFIED | `pg_dump -Fc` drill |
| P4-9 | Restore | VERIFIED | restore into a new DB, counts and constraints checked |
| P4-10 | Metrics | DEFERRED | no `/metrics`; diagnostics only |
| P4-11 | Failure recovery | VERIFIED | lease recovery, 503 mapping, retry |

### Mandatory test scenarios

| # | Scenario | Status | Evidence |
|---|---|---|---|
| 1 | 100 concurrent requests for one slot | VERIFIED | `TestR2SameSlot`; HTTP run 1×201 + 99×409 |
| 2 | Repeated idempotency key | VERIFIED | `TestR2SameIdempotencyKey`; HTTP 1×201 + 199×200 |
| 3 | Same key, divergent payload | VERIFIED | integration test 17-18; smoke 422 |
| 4 | Partial overlap | VERIFIED | `TestR2PartialOverlapAndAdjacency` |
| 5 | Total overlap | VERIFIED | same-slot tests |
| 6 | Simultaneous cancel | VERIFIED | `TestAH3ConcurrentCancel` |
| 7 | Concurrent reschedule | VERIFIED | `TestRescheduleConcurrentSameKey/DistinctKeys` |
| 8 | Booking during availability change | PARTIAL | provider lock added; exception test; no deterministic race test |
| 9 | Transaction failure | VERIFIED | integration test 19 |
| 10 | Database temporarily unavailable | VERIFIED | `TestToHTTPMapsDatabaseOutage` (real refused connection → 503) |
| 11 | Duplicated outbox | VERIFIED | `TestEnqueueDeduplicates` + unique key |
| 12 | Interrupted worker | VERIFIED | `TestWorkerLeaseRecoveryAndGracefulClaim` |
| 13 | Booking outside working hours | VERIFIED | integration test 2 |
| 14 | Booking in the past | VERIFIED | `TestAH3RejectsPastBooking` |
| 15 | Nonexistent time during DST | VERIFIED | test 25: gap hour never offered |
| 16 | Ambiguous time during DST | VERIFIED | test 25: both fold instants bookable |
| 17 | Clients in different timezones | VERIFIED | NY provider vs São Paulo org; instants + IANA zone |
| 18 | Cross-organization access | VERIFIED | `TestRLSCrossOrganization`, tenant FK tests |
| 19 | Backup and restore | VERIFIED | `evidence/03-backup-restore.log` |
| 20 | Migration on a disposable DB | VERIFIED | `TestUpDownIntegration` (up → down → up) |

Race detector, fuzzing and benchmarks: **race detector VERIFIED**; fuzzing
**PARTIAL** (property tests exist, no `go test -fuzz` run); benchmarks
**VERIFIED** for availability, same-slot booking and idempotent booking over
real HTTP (`08-BENCHMARKS.md`).

### Security

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| S1 | Review auth, authorization, isolation, IDOR, injection, CSRF, XSS, validation, rate limit, sessions, secrets, PII, logs, export, dependencies | VERIFIED | `07-SECURITY.md` |
| S2 | Fix findings that are safe to fix | VERIFIED | public `user_id` leak, 503 mapping, tenant FKs |
| S3 | No real customer data published | VERIFIED | synthetic fixtures only |
| S4 | Do not expose local services to the internet | VERIFIED | server bound to 127.0.0.1 |

### GitHub and publication

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| G1 | Prepare README, LICENSE, CONTRIBUTING, SECURITY, CHANGELOG, ROADMAP, .gitignore, .env.example, Actions, install/API/architecture docs | VERIFIED | files in the repository |
| G2 | Prepare issues and milestones | IMPLEMENTED | issue templates + `ROADMAP.md`; no remote issues created |
| G3 | Audit exposure before first push | VERIFIED | `10-PUBLICATION.md` |
| G4 | Initialize Git at the confirmed root, preserve baseline | VERIFIED | baseline commit `9f95fdd` |
| G5 | Create real incremental commits | VERIFIED | local commits only |
| G6 | Public push | BLOCKED | requires the owner's final approval after the audit |
| G7 | Deploy | BLOCKED | out of scope, not requested |
| G8 | Do not force push | VERIFIED | nothing pushed |

### Governance

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| V1 | Produce V1–V4 simulated opinions | VERIFIED | `12-COUNCIL-V1-V4.md` |
| V2 | Evidence directory with all requested artifacts | VERIFIED | this directory |
| V3 | Master report with final classification and next operation | VERIFIED | `13-MASTER-REPORT.md` |
