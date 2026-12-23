# 13 — Master report · AH-GOV-003

**Operation**: AH-GOV-003 · **Date**: 2026-12-23 · **Owner**: MRJGodzilla ·
**Executor**: SubQ Savant 1.4 (agent) · **Project**: Entretempo (working name)

## 1. Final classification

**CONCLUÍDO COM RESSALVAS** for the scope of this operation.

- Scheduling core and transactional integrity: advanced and verified.
- M2 private-homologation posture: preserved; **no production/public claim**.
- Source publication: **prepared and audited, awaiting the owner's approval**.
- Service publication / deploy: **NO-GO, not done**.
- G9 / M3: **still the owner's decision**; M3 was not started.

## 2. Initial and final state

| | Initial | Final |
|---|---|---|
| Git | none | local `main`, 4+ commits, no remote |
| Tests | PASS baseline | PASS, no skips, race PASS |
| DB invariants | application-level + exclusion | + tenant FKs, occupancy checks, state trigger |
| Lifecycle | create/cancel/reschedule/transfer | + complete/no-show/history/detail |
| API docs | none | `docs/API.md` + OpenAPI draft (39 paths) |
| Admin UI | API only | functional console verified in a browser |
| Public repo files | partial | README, ROADMAP, CHANGELOG, CONTRIBUTING, SECURITY, CI, install/API/architecture |
| Publication | none | audited; **not pushed** |

## 3. What was fabricated

- Migration `0008`: composite tenant foreign keys, occupancy kind/reference
  check, one active occupancy per booking/block, occupied-range containment,
  `cancelled_at` consistency, same-organization `service_provider` trigger and
  booking status transition trigger.
- Booking lifecycle: `Complete`, `NoShow`, `GetBooking`, audit `History` for
  staff, `HistoryByToken` for customers; optional cancel/reschedule reasons.
- Organization settings API with validated partial updates.
- Agenda pagination, status filter and range caps; customer pagination.
- Stable error codes and 503 mapping for database outages.
- Provider locks for availability rule/exception mutations.
- Public provider DTO no longer leaks `user_id`.
- Admin console (Svelte) for agenda, detail/history, terminal actions,
  catalog, availability, blocks, settings, diagnostics and customer search.
- Embedded IANA timezone database.
- Public development foundation and this governance record.

## 4. Verified invariants

I1–I15 as listed in `04-INVARIANTS.md`; the verification query returned
**0 violations** for every invariant on the smoke database. The most important
ones are database-enforced: no overlapping active occupancy, no cross-tenant
reference, no duplicate active occupancy, no illegal booking transition.

## 5. Test results

- `go test -p 1 ./...`: **PASS**, no skips (real PostgreSQL).
- `go test -race` on scheduling, identity, notifications, database,
  httpserver: **PASS**.
- Scheduling verbose: **54 PASS, 0 FAIL**.
- `go vet`, `gofmt`, `go build`, boundaries: **PASS**.
- Frontend `svelte-check`: **0 errors, 0 warnings**; Vite build **PASS**.
- `govulncheck`: **no vulnerabilities**; `npm audit`: **0**.
- HTTP smoke: **39/39 PASS**.
- Migration up → down → up: **PASS**; explicit 0008 down/up with data:
  counts preserved.
- Backup → restore: **PASS** (counts and constraints checked).
- Playwright console check: login, agenda, booking detail/history, settings,
  diagnostics and service creation all worked.

## 6. Concurrency evidence

Final binary, real HTTP, 100 concurrent clients:

- same slot: **1×201 + 99×409**, exactly one booking, p95 124.8 ms;
- idempotent retries: **1×201 + 199×200**, exactly one booking, p95 76.2 ms;
- availability: 100×200, p95 21.6 ms;
- concurrent cancel, reschedules, global block vs booking: all covered by
  passing tests.

One machine, loopback, shared host. **No scalability claim.**

## 7. Blockers

- Owner approval for the public source push (`10-PUBLICATION.md`).
- Name/brand (D1), license legal audit (D2), retention (D9), MFA, external
  security review before any public service.
- G9 homologation before M3.

## 8. Files changed (main groups)

- `migrations/0008_integrity.{up,down}.sql`
- `internal/scheduling/{booking,admin,availability}.go`,
  `internal/scheduling/ah_gov_003_test.go`
- `internal/httpserver/{api_admin,api_public,api_helpers}.go`,
  `internal/httpserver/api_helpers_test.go`
- `internal/apperr/apperr.go`, `internal/notifications/outbox_test.go`,
  `cmd/appointmenthub/main.go`
- `web/src/{App.svelte,api.ts,messages.ts,app.css}`
- `README.md`, `ROADMAP.md`, `CHANGELOG.md`, `CONTRIBUTING.md`, `SECURITY.md`,
  `.env.example`, `.gitignore`, `.github/`, `docs/{INSTALL,API,ARCHITECTURE}.md`,
  `docs/api/openapi.yaml`
- `docs/governance/ah-gov-003/` (this record)

## 9. Commits

Local only, branch `main`:

- `9f95fdd` `chore: import M2 baseline before AH-GOV-003`
- `8bac65f` `feat(scheduling): enforce tenant integrity and booking lifecycle guards`
- `b89d3a4` `feat(web): add functional admin console`
- `fa94e74` `test(scheduling): reject bookings in the past`
- `4f973e1` `docs(governance): record AH-GOV-003 research, tests and publication audit`
- `4f680e6` `docs: prepare the public development foundation`
- plus the follow-up commit that refreshes the publication audit.

## 10. GitHub state

Account `mrjgodzilladev` exists and is authenticated locally. The candidate
repository `mrjgodzilladev/entretempo` was free at audit time. **No remote was
created, nothing was pushed, no issue/milestone was created, no deploy was
done.** The exposure audit found no real credential or personal data in
history.

## 11. Real percentage

Requirement matrix: **93 of 103 rows VERIFIED ≈ 90%**; the rest are
IMPLEMENTED (2), PARTIAL (2), BLOCKED (2, by policy) and DEFERRED (4).

This percentage is **not** product completeness, not production readiness and
not security certification. M2 remains private-homologation material; public
service remains NO-GO.

## 12. Next recommended operation

**Owner review of this report and `10-PUBLICATION.md`**, then either:

- approve the source push and confirm name/license → create the GitHub
  repository; or
- open **AH-GOV-004** to close MFA, credentials RLS, trusted proxy and the
  retention decision before M3.

M3 must not start automatically.
