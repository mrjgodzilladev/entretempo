# 01 — Residual and new requirement matrix

The original denominator of **103** requirements is preserved. The full
original table is `../ah-gov-003/03-REQUIREMENT-MATRIX.md`; only promotions are
listed here. New AH-GOV-003A requirements are in a separate matrix.

## 1. Original 103 (same denominator)

| ID | Requirement | Was | Now | Evidence |
|---|---|---|---|---|
| P3-1 | Documented API | IMPLEMENTED | **VERIFIED** | `scripts/check-openapi.py`: 54 operations match the Go routes; admin operations carry security |
| P3-8 | Functional calendar | PARTIAL | **VERIFIED** | week/month views with navigation, verified in a real browser (`evidence/03-ui-week-view.png`) |
| 8 | Booking during availability change | PARTIAL | **VERIFIED** | `TestAH3AAvailabilityChangeVersusBooking`: deterministic advisory-lock waiter proof |

Updated counts (103 total): **VERIFIED 96 · IMPLEMENTED 1 · PARTIAL 0 ·
BLOCKED 2 · DEFERRED 4**. That is 96/103 ≈ 93% of the original rows.

The remaining IMPLEMENTED is G2 (issues/milestones) because the remote does not
exist yet; G6 (public push) and G7 (deploy) remain BLOCKED by the owner/service
decision; P0-3, P1-5, P2-11 and P4-10 are the four DEFERRED (shared resources,
expiry/hold state, resource conflicts, metrics). **P4-10 (metrics) is now
actually implemented** in the new matrix, but the original row is kept as
DEFERRED to preserve the historical denominator and classification; see N17/N18.

## 2. New AH-GOV-003A matrix

Legend as before: VERIFIED · IMPLEMENTED · PARTIAL · BLOCKED · DEFERRED.

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| N1 | TOTP enrollment and activation | VERIFIED | `mfa.go`, `TestMFAEnrollmentLoginRecoveryAndDisable` |
| N2 | Recovery codes hashed and one-time | VERIFIED | same test + `TestRecoveryCodes` |
| N3 | Login MFA challenge | VERIFIED | integration test + browser flow |
| N4 | Replay prevention | VERIFIED | counter test + integration test |
| N5 | Attempt limit and rate limiting | VERIFIED | `TestMFAUnavailableWithoutKeyAndAttemptLimit` |
| N6 | Reauthentication for disable/regenerate | VERIFIED | integration test |
| N7 | MFA audit events | VERIFIED | `mfa.activated`, `mfa.verified`, `mfa.recovery_used`, `mfa.disabled` rows in audit |
| N8 | MFA UI | VERIFIED | Playwright: enroll → activate → logout → challenge → session |
| N9 | Independent MFA review | BLOCKED | requires an external reviewer |
| N10 | Trusted proxy policy | VERIFIED | `proxy_test.go`, config tests |
| N11 | Forwarded-header spoofing tests | VERIFIED | untrusted peer, malformed chain, trusted chain |
| N12 | Credential RLS analysis | VERIFIED | `03-RLS-CREDENTIALS.md` |
| N13 | Credential-table RLS implementation | DEFERRED | needs an auth service boundary; documented |
| N14 | Real-role isolation and no escalation | VERIFIED | `TestIdentityRLSSurface`: RLS flags, no `SET ROLE`, no DDL, no membership |
| N15 | Service/professional updates under locks | VERIFIED | `TestAH3AUpdateServiceAndProfessional`, serialize tests |
| N16 | Deterministic availability-change race | VERIFIED | `TestAH3AAvailabilityChangeVersusBooking` |
| N17 | Metrics endpoint | VERIFIED | `internal/metrics`, `/metrics` |
| N18 | Metrics access control and bounded labels | VERIFIED | bearer token test; method/status only |
| N19 | `.ics` export | VERIFIED | `TestAH3AICSExport`, `TestFoldICSObeysOctetLimit`, smoke |
| N20 | Recurrence rules | DEFERRED | no RRULE engine; needs a product decision |
| N21 | Shared resources | DEFERRED | needs a domain decision |
| N22 | Signed webhook sender | VERIFIED | `webhook_test.go` HMAC test |
| N23 | SSRF protection | VERIFIED | private blocked, metadata always blocked, no redirects |
| N24 | Fuzzing | VERIFIED | 769,426 + 600,468 executions, no crash |
| N25 | OpenAPI consistency | VERIFIED | `check-openapi.py` |
| N26 | CI workflow hardening | IMPLEMENTED | workflow updated with audits; not executed on GitHub Actions |
| N27 | Privacy data inventory | VERIFIED | `05-PRIVACY.md` |
| N28 | Customer export/delete tooling | DEFERRED | needs a homologated privacy policy |
| N29 | Playwright E2E in CI | DEFERRED | no committed E2E harness/dependency |
| N30 | Module/binary rename to Entretempo | DEFERRED | naming not homologated |
| N31 | Week/month calendar views | VERIFIED | browser evidence |
| N32 | Empty-list JSON contract (`[]`, not `null`) | VERIFIED | `TestAH3AListResponsesAreArrays` + browser regression found |

New-matrix counts (32 rows): **VERIFIED 24 · IMPLEMENTED 1 · PARTIAL 0 ·
BLOCKED 1 · DEFERRED 6** → 24/32 = 75% verified.

## 3. Combined view

- Original scope: 96/103 VERIFIED (≈93%).
- New scope: 24/32 VERIFIED (75%).
- Neither number is product completeness or production readiness. Public
  service remains NO-GO; MFA lacks independent review; recurrence and shared
  resources are not implemented.
