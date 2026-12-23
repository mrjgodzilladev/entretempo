# 02 — Tests and fuzzing

Environment: Linux, Go 1.27.4, PostgreSQL 18.7 in a disposable Podman
container, runtime role `ah_app` (no superuser, no `BYPASSRLS`). No test was
skipped in the final run.

## Final results

| Check | Result | Evidence |
|---|---|---|
| `go test -p 1 ./...` | PASS, all packages | `evidence/05-go-test.log` |
| `go test -race` (scheduling, identity, notifications, database, httpserver, metrics) | PASS | `evidence/06-race.log` |
| Scheduling verbose | **68 PASS, 0 FAIL** | `evidence/11-scheduling-verbose.log` |
| Fuzz `FuzzIntervalAlgebra` (20 s, 4 workers) | PASS, **769,426 executions** | `evidence/01-fuzz-interval.log` |
| Fuzz `FuzzResolveWall` (15 s, 4 workers) | PASS, **600,468 executions** | `evidence/02-fuzz-resolvewall.log` |
| Frontend `svelte-check` / Vite build | 0 errors/0 warnings, PASS | `evidence/07-frontend-audit.log` |
| `gofmt`, `go vet`, build, boundaries | PASS | `evidence/04-static.log` |
| OpenAPI vs Go routes | PASS, 54 operations | `evidence/04-static.log` |
| Secret scan | PASS, no credential pattern | `evidence/04-static.log` |
| `govulncheck` | No vulnerabilities | `evidence/08-govulncheck.log` |
| `npm audit` | 0 vulnerabilities | `evidence/07-frontend-audit.log` |
| HTTP smoke | **47/47 PASS** | `evidence/09-http-smoke.log` |
| Metrics endpoint | 401 without token, 200 with token | `evidence/10-metrics.log` |
| Migration up → down → up | PASS (all 9 migrations) | full suite `TestUpDownIntegration` |

Package durations from the final run: identity 1.91 s, notifications 0.79 s,
migrate 0.65 s, scheduling 3.07 s, retention 0.15 s; the rest under 0.03 s.
Race: scheduling 4.35 s, identity 4.33 s, notifications 1.83 s, database
1.02 s, httpserver 1.07 s, metrics 1.01 s.

## New tests in AH-GOV-003A

Identity/MFA: RFC 6238 vectors, skew/replay counters, AES-GCM roundtrip and
tamper, recovery-code properties, enrollment/login/recovery/regeneration/
disable integration, missing-key behavior and the five-attempt limit.

Scheduling: cross-tenant references, occupancy checks, status machine,
lifecycle, public history/rotation, concurrent cancel, settings, past booking,
empty-list JSON contract, ICS export and folding, admin updates, and
deterministic lock-order proofs (availability change vs booking, professional
update vs provider lock, service update vs organization lock).

HTTP/notifications/metrics: database outage → 503, webhook HMAC/SSRF/redirect,
metrics rendering, access control and concurrency.

## Browser validation (Playwright, real server)

- Login, admin console, agenda in list/week/month with period navigation, and
  booking detail/history.
- MFA enrollment → activation (10 recovery codes) → logout → password login →
  MFA challenge → TOTP verification → session.
- This found a real defect: list endpoints returned JSON `null` when empty and
  the UI crashed silently; fixed on both the Go and TypeScript sides and
  regression-tested.

## Reproducible failures and limits

One fuzz failure occurred and was a test-property bug (adjacent windows are
merged by `Subtract`), not a product bug; the property was corrected and the
failing corpus discarded. The fuzz runs are short (15–20 s), not long campaigns.
No browser E2E harness is committed to CI yet.
