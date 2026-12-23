# 11 — Master report · AH-GOV-003A

**Operation**: AH-GOV-003A · **Date**: 2026-12-23 · **Owner**: MRJGodzilla ·
**Executor**: SubQ Savant 1.4 (agent) · **Project**: Entretempo

## 1. Final classification

**CONCLUÍDO COM RESSALVAS.**

- Transactional core and functional product: advanced and verified.
- Security: materially stronger (MFA, proxy policy, metrics auth, SSRF-safe
  webhooks), but **not** production-ready.
- Public **service**: **NO-GO**, unchanged.
- Public **source publication**: prepared and audited, **awaiting the owner's
  final confirmation** of name, license and exposure report.
- G9/M3: still the owner's decision; M3 not started.

## 2. Initial and final baseline

| | Initial | Final |
|---|---|---|
| Commit | `4a208df` | `f2a108e` + docs commit |
| Commits | 8 | 15 code commits + docs commit |
| Remotes | 0 | 0 |
| Tests | PASS baseline | PASS, race PASS, 68 scheduling tests |
| Migrations | 0001–0008 | 0001–0009 |
| MFA | absent | experimental, tested |
| Proxy | headers ignored | explicit trusted-proxy policy |
| Metrics | absent | bearer-protected Prometheus |
| Calendar | agenda list | list + week + month |
| RLS credentials | documented residual | analyzed, still deferred |

## 3. Original requirements promoted to VERIFIED

- **P3-1** Documented API → OpenAPI check (54 operations match Go routes).
- **P3-8** Functional calendar → week/month views verified in a browser.
- **Test 8** Booking during availability change → deterministic lock proof.

Original denominator preserved: **96/103 VERIFIED ≈ 93%** (1 IMPLEMENTED,
0 PARTIAL, 2 BLOCKED, 4 DEFERRED). This is not product completeness.

## 4. New requirements

32 new rows: **24 VERIFIED, 1 IMPLEMENTED, 1 BLOCKED, 6 DEFERRED**
(75% of the new scope). Details in `01-RESIDUAL-MATRIX.md`.

## 5. Features implemented

- TOTP MFA: enrollment, activation, login challenge, verification, recovery
  codes, replay counter, attempt limit, rate limit, reauthentication, audit,
  revocation, UI.
- Trusted-proxy client IP resolution with spoofing tests.
- Prometheus metrics behind a bearer token with bounded labels.
- Week/month calendar views, period navigation and `.ics` export.
- Service/professional updates serialized with bookings.
- SSRF-safe HMAC webhook sender.
- Fuzz targets, OpenAPI consistency check, secret scan, CI dependency audits.
- Empty list JSON contract fixed (`[]`, not `null`), found by browser testing.

## 6. Tests executed

Full suite PASS with real PostgreSQL; race detector PASS; 68 scheduling tests;
fuzzing 769,426 + 600,468 executions; 47/47 HTTP smoke; frontend 0 errors/0
warnings; `govulncheck` clean; `npm audit` 0; OpenAPI 54/54; secret scan clean;
migration up/down/up PASS. Evidence in `docs/governance/ah-gov-003a/evidence/`.

## 7. Verified invariants

I1–I15 re-queried on the AH-GOV-003A smoke database: **0 violations** each
(`evidence/12-invariants.log`). New database checks from 0008 remain active;
0009 adds MFA integrity constraints.

## 8. Concurrency results

- 100 concurrent same-slot requests: 1×201 + 99×409, one booking.
- 200 idempotent requests: 1×201 + 199×200, one booking.
- Concurrent cancel: one transition, one audit, released occupancy.
- Availability change vs booking, professional update vs provider lock,
  service update vs organization lock: deterministic waiter-based proofs.
- Reschedules, transfers and global-block races from the suite: PASS.
- No deadlock or timeout failure in this run.

## 9. MFA, RLS and proxy state

- **MFA**: implemented and tested; **not independently reviewed**. AES-GCM
  secret storage, hashed recovery codes, replay protection, audit.
- **RLS**: domain tables verified with the real role; credentials remain
  unprotected by design constraint (auth happens before tenant context). See
  `03-RLS-CREDENTIALS.md`. No false claim of credential RLS.
- **Proxy**: explicit allowlist; forwarded headers are never trusted from
  arbitrary clients; malformed chains fall back to the peer.

## 10. Privacy state

Inventory and retention map in `05-PRIVACY.md`. No legal deadline was decided.
No LGPD/GDPR compliance is claimed. Customer export/deletion tooling is not
implemented. Only synthetic data was used.

## 11. Blockers resolved

- Trusted-proxy policy (was a recorded risk).
- Experimental MFA (was absent).
- Observability metrics (was deferred).
- Functional calendar and API documentation (were partial/implemented).
- Deterministic availability-change race (was partial).

## 12. Remaining blockers

- Owner approval for the public source push; remote not created.
- Independent MFA/security review and external pentest.
- Retention/legal policy, customer export/deletion.
- Credential-table RLS needs an auth service boundary.
- Recurrence engine, shared resources, browser E2E in CI, module rename.
- Public service exposure remains NO-GO.

## 13. Files changed

35 files (+3117/−59) before the docs commit, plus documentation:
`migrations/0009_mfa.*`, `internal/identity/*`, `internal/httpserver/*`,
`internal/scheduling/*`, `internal/metrics/*`, `internal/notifications/*`,
`internal/config/*`, `cmd/appointmenthub/main.go`, `web/src/*`,
`scripts/check-openapi.py`, `scripts/check-secrets.sh`, `.github/workflows/ci.yml`,
`.env.example`, README/CHANGELOG/ROADMAP/SECURITY/INSTALL/API/ARCHITECTURE and
`docs/governance/ah-gov-003a/`.

## 14. Commits

Baseline `4a208df`, then `864f41e`, `97ff38b`, `9d0a839`, `6037517`, `5107c07`,
`4fa53b8`, `f2a108e`, plus the docs commit. Full SHAs in `09-COMMITS.md`.
No amend, rebase or force push.

## 15. Local Git state

Branch `main`, clean working tree after the docs commit, 16 commits, author
`MRJGodzilla <mrjgodzilladev@users.noreply.github.com>`.

## 16. Remote state

**None.** `mrjgodzilladev/entretempo` is free; `gh` is authenticated as the
owner account. No repository was created, nothing was pushed, no issue or
milestone was created.

## 17. CI state

Workflow updated and all its steps were executed locally. It has **not** run on
GitHub Actions (no remote). Status: IMPLEMENTED.

## 18. Publication readiness

Source: **READY PENDING OWNER APPROVAL** after the exposure audit (no real
credential or personal data found; only local example DSNs).
Service: **NOT READY / NO-GO**.
These are separate decisions.

## 19. Verified percentage over the original 103

**96/103 ≈ 93% VERIFIED** (plus the separate new-scope matrix at 24/32).
Neither number means production readiness or security certification.

## 20. Next recommended operation

Owner review of `08-PUBLICATION-AUDIT.md` and this report, then either:

1. approve the source push (confirm D1/D2) and create the GitHub remote; or
2. **AH-GOV-004**: independent MFA/security review, retention decision,
   credential-RLS boundary design, recurrence/shared-resource product decision.

M3 and any public service exposure must not start automatically.
