# 09 — Master report · AH-GOV-004

**Operation**: AH-GOV-004 · **Date**: 2026-12-23 · **Owner**: MRJGodzilla ·
**Executor**: SubQ Savant 1.4 (agent) · **Project**: Entretempo

## 1. Final classification

**CONCLUÍDO COM RESSALVAS.** Public source development continued through real
PRs and CI. M2 remains private-homologation material with caveats; the
**public service is NO-GO**; M3 was not promoted.

## 2. Initial and final baseline

| | Initial | Final |
|---|---|---|
| Commit | `ed2f865` (23) | `ae83bbe` (34) + governance commit |
| Remote | public `origin` | same |
| Issues | 10 open | 9 open, 1 closed |
| Pull requests | 0 open | 5 merged (#12–#16) |
| CI on main | green | green (`51432718066`) |
| Tests | PASS | PASS, race PASS, E2E 3/3 |

## 3. Issues worked

#5 (closed), #6, #7, #3, #1 (progressed), #2 (experiment recorded). #8, #9 and
#10 were not started.

## 4. Issues resolved

**#5** Playwright E2E in CI, closed by PR #12.

## 5. Features implemented

Shared resources with a second exclusion-constrained ledger; bounded recurrence
engine, preview API and UI; privacy export/anonymize/delete operator tools; MFA
key rotation and retention; Playwright E2E in CI; resource admin UI; empty-list
JSON fix.

## 6. Tests executed

Full Go suite PASS, race PASS, E2E 3/3, recurrence fuzz 314,710 executions,
OpenAPI 59/59, secret scan, govulncheck clean, npm audit 0, invariants I1–I15
and R1–R7 with 0 violations, migration up/down/up PASS. Details in `03-TESTS.md`.

## 7. Invariants verified

I1–I15 unchanged and re-queried; new R1–R7 for the resource ledger (overlap,
reference, interval match, duplicates, tenant isolation, required rows).
All zero violations.

## 8. Branches

`feat/playwright-e2e`, `feat/shared-resources`, `feat/privacy-ops`,
`feat/recurrence-preview`, `feat/mfa-key-rotation` — all merged and deleted;
`main` remains the only branch.

## 9. Commits

Merge commits: `88d91f6`, `aaf17f3`, `522a547`, `3c3382e`, `ae83bbe`, plus
their feature commits. No amend, rebase or force push.

## 10. Pull requests

[#12](https://github.com/mrjgodzilladev/entretempo/pull/12),
[#13](https://github.com/mrjgodzilladev/entretempo/pull/13),
[#14](https://github.com/mrjgodzilladev/entretempo/pull/14),
[#15](https://github.com/mrjgodzilladev/entretempo/pull/15),
[#16](https://github.com/mrjgodzilladev/entretempo/pull/16).

## 11. CI

Each PR passed before merge. Runs: `51425477269`, `51426970915`,
`51428608573`, `51429883351`, `51431153595`; post-merge `main`:
`51425791889`, `51428181289`, `51429095928`, `51430433617`, `51432718066`.
All green except the intentionally closed TypeScript 7 Dependabot PR.

## 12. State of the previous matrices

Original 103: **96 VERIFIED / 1 IMPLEMENTED / 0 PARTIAL / 2 BLOCKED /
4 DEFERRED** (≈93%), unchanged.
AH-GOV-003A 32 rows: unchanged (24 VERIFIED, 1 IMPLEMENTED, 1 BLOCKED,
6 DEFERRED).

## 13. New requirements

AH-GOV-004: 24 rows → **14 VERIFIED, 2 BLOCKED, 8 DEFERRED** (≈58%).
The low share is honest: several slices were started and deliberately left
deferred. See `01-MATRIX.md`.

## 14. MFA state

Experimental TOTP with recovery codes, replay protection, attempt limits,
audit and **key rotation**. Independent review is still absent (#1). E2E covers
enrollment and challenge login.

## 15. RLS state

Domain tables verified with the real role. The credential-RLS experiment
proves that RLS breaks pre-auth lookup and that a `SECURITY DEFINER` bridge is
callable for any tenant; no protection is claimed. Issue #2 remains open for an
auth-service boundary.

## 16. Privacy state

Operator export, anonymization and controlled deletion exist. Legal retention,
customer self-service and backup handling remain pending. No LGPD/GDPR
compliance is claimed.

## 17. Remaining blockers

Independent MFA review, retention/legal decision, credential-RLS boundary,
external pentest, manual accessibility audit, persisted recurrence series,
resource blocks/capacity, real notification sender, module rename, M3/G9.

## 18. V1–V4

Strategy GO CONDITIONAL · Engineering GO CONDITIONAL · Security NO-GO for
service / GO CONDITIONAL private · Sustainability GO. See `08-COUNCIL-V1-V4.md`.

## 19. Remote state

`https://github.com/mrjgodzilladev/entretempo` is public, Apache-2.0 adopted,
4 milestones, 10 issues (1 closed), protected `main` (no deletion/force push),
Dependabot and secret scanning enabled, CI green. No deploy and no public
service.

## 20. Next recommended operation

**AH-GOV-005 / issue-driven M2 hardening**: independent MFA review, retention
and customer-data policy, auth-service boundary for credential RLS, manual
accessibility audit. M3 only after the owner's explicit G9 decision.
