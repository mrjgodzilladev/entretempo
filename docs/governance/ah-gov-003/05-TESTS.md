# 05 — Tests

Environment: Linux, Go 1.27.4, Node 26.13.1, PostgreSQL 18-alpine in a local
Podman container. Runtime role `ah_app` (no superuser, no `BYPASSRLS`), owner
`ah_owner`. All integration tests ran against the real database; no test was
skipped in the final run (`TEST_DATABASE_URL` and `TEST_MIGRATION_URL` set).

## Commands and results

| Check | Command | Result | Evidence |
|---|---|---|---|
| Static | `gofmt -l`, `go vet ./...`, `go build ./...` | PASS | `04-static.log` |
| Boundaries | `./scripts/check-boundaries.sh` | PASS | `04-static.log` |
| Frontend | `npm run check && npm run build` | 0 errors, 0 warnings, build PASS | `05-frontend.log` |
| Go suite | `go test -p 1 -count=1 ./...` | PASS, no skips | `06-go-test.log` |
| Race | `go test -race -p 1 ...` | PASS | `07-race.log` |
| Scheduling verbose | `go test -count=1 -v ./internal/scheduling` | 54 PASS, 0 FAIL | `08-scheduling-verbose.log` |
| Vulnerabilities | `govulncheck ./...` | no vulnerabilities | `09-govulncheck.log` |
| npm audit | `npm audit` | 0 vulnerabilities | reported in `07-SECURITY.md` |
| Migration | `TestUpDownIntegration` | up → down → up PASS | `10-migrations.log` |
| HTTP smoke | 39 assertions | 39 PASS, 0 FAIL | `01-http-smoke.log` |
| Backup/restore | pg_dump → pg_restore → checks | PASS | `03-backup-restore.log` |
| Invariants | `evidence/invariants.sql` | 0 violations | `12-invariants.log` |

Package durations from the final `go test` run: identity 1.24 s, notifications
0.78 s, migrate 0.58 s, scheduling 2.39 s, retention 0.14 s; all others under
0.03 s. Race run: scheduling 4.39 s, identity 3.64 s, notifications 1.79 s,
database 1.02 s, httpserver 1.09 s.

## New tests in AH-GOV-003

`internal/scheduling/ah_gov_003_test.go`:

- `TestAH3CrossTenantReferencesRejected` — cross-org user link, service
  offering and booking are rejected with SQLSTATE 23503/23514.
- `TestAH3OccupancyReferenceAndUniqueness` — kind/reference check and one
  active occupancy per booking.
- `TestAH3BookingStatusMachine` — invalid transitions, `cancelled_at`
  consistency, occupied-range containment.
- `TestAH3BookingLifecycle` — complete before start, complete, idempotent
  repeat, no-show after complete, history, cross-org and cross-provider access.
- `TestAH3PublicProviderDoesNotLeakUserID` — public DTO redaction while admins
  still see account links.
- `TestAH3PublicHistoryAndTokenRotation` — history, rotation, old token
  invalid, cancellation revocation.
- `TestAH3ConcurrentCancel` — two simultaneous cancels: one transition, one
  audit row, released occupancy.
- `TestAH3Settings` — defaults, role check, invalid timezone, partial update.
- `TestAH3AvailabilityExceptionPreventsBooking` — a full-day exception blocks
  the slot.
- `TestAH3RejectsPastBooking` — past starts are not bookable.

`internal/httpserver/api_helpers_test.go::TestToHTTPMapsDatabaseOutage` opens a
real pool to a closed port and proves the failure becomes HTTP 503.
`internal/notifications/outbox_test.go::TestEnqueueDeduplicates` proves one row
per dedupe key with the first payload winning.

## Historical tests

All tests from AH-GOV-002/R2/002A were re-executed against the current baseline
and passed. Historical evidence files are references, not the result of this
run.

## Limitations

- One machine; loopback HTTP; no network latency, proxy or TLS.
- No browser E2E suite in CI (the console was exercised once with Playwright
  during this operation; see `07-SECURITY.md`/`10-PUBLICATION.md`).
- No `go test -fuzz` run. Property tests (`TestIntervalProperties`) exist.
- No external security test or manual accessibility audit.
