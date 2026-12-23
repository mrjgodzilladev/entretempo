# 03 — Tests

Final run on `main` (`ae83bbe`) with a disposable PostgreSQL 18.7 container,
runtime role `ah_app` (no superuser, no `BYPASSRLS`).

| Check | Result | Evidence |
|---|---|---|
| `go test -p 1 ./...` | PASS, all packages | `evidence/05-go-test.log` |
| `go test -race` (7 packages) | PASS | `evidence/06-race.log` |
| `gofmt`, `go vet`, build, boundaries | PASS | `evidence/07-static-audits.log` |
| OpenAPI vs Go routes | PASS, 59 operations | `evidence/07-static-audits.log` |
| Secret scan | PASS | `evidence/07-static-audits.log` |
| `govulncheck` | no vulnerabilities | `evidence/07-static-audits.log` |
| Frontend check/build | 0 errors/0 warnings, PASS | `evidence/08-frontend.log` |
| `npm audit` | 0 vulnerabilities | `evidence/08-frontend.log` |
| Playwright E2E | 3/3 PASS | `evidence/09-e2e.log` |
| Fuzz recurrence (10 s) | PASS, 314,710 executions | `evidence/01-fuzz-recurrence.log` |
| Invariants I1–I15 + R1–R7 | 0 violations | `evidence/03-invariants.log` |
| Migration up → down → up | PASS (10 migrations) | full suite `TestUpDownIntegration` |

## Per-PR CI (GitHub Actions)

All five pull requests passed before merge; the merge commits passed again on
`main`. Runs are listed in `02-PULL-REQUESTS.md`; the last is
[51432718066](https://github.com/mrjgodzilladev/entretempo/actions/runs/51432718066).

## New tests

- E2E: login + week/month navigation + recurrence preview; public booking →
  manage → cancel; MFA enrollment → logout → challenge → verify.
- Resources: cross-provider concurrent bookings on one room (exactly one
  wins), cancel releases, reschedule conflict preserves the original,
  cross-organization assignment rejected, direct overlap rejected (23P01).
- Recurrence: strict parsing, weekly/monthly expansion, DST gap skipped and not
  counted, fold uses the earliest instant, UNTIL, hard cap, fuzz target.
- Privacy: export, dry run vs apply, anonymization of customer/bookings/outbox,
  audit, deletion refusal and success, tenant scoping.
- MFA: multi-key decrypt, opportunistic rotation, operator rotation,
  wrong-key failure, challenge retention.

## Limits

One machine; no network latency; no manual accessibility audit; fuzz campaigns
are short; the E2E suite is three flows, not a full product matrix.
