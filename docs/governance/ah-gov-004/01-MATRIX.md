# 01 — Requirement matrices

The original **103**-row matrix (`../ah-gov-003/03-REQUIREMENT-MATRIX.md`) and
the **32**-row AH-GOV-003A matrix (`../ah-gov-003a/01-RESIDUAL-MATRIX.md`) are
preserved unchanged. AH-GOV-004 rows are recorded separately below.

## 1. Prior matrices

| Matrix | Total | VERIFIED | IMPLEMENTED | PARTIAL | BLOCKED | DEFERRED |
|---|---|---|---|---|---|---|
| Original (AH-GOV-003) | 103 | 96 | 1 | 0 | 2 | 4 |
| AH-GOV-003A | 32 | 24 | 1 | 0 | 1 | 6 |

No prior row was reclassified in this operation: new work is recorded as new
rows, and partially completed deferred items stay deferred in the historical
denominator.

## 2. AH-GOV-004 matrix

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| R1 | Playwright E2E integrated in CI | VERIFIED | PR #12, run `51425477269` |
| R2 | Shared resources slice (rooms/equipment) | VERIFIED | PR #13, migration 0010 |
| R3 | Resource conflict concurrency tests | VERIFIED | `TestAH4SharedResourceConcurrency` |
| R4 | Resource blocks | DEFERRED | no API; occupancy supports `block_id` only |
| R5 | Resource capacity greater than one | DEFERRED | model one row per unit |
| R6 | Bounded RFC 5545 expansion | VERIFIED | `recurrence.go`, `TestRecurrence*` |
| R7 | DST gap/fold policy for recurrence | VERIFIED | `TestRecurrenceDSTGap...`, `...Fold...` |
| R8 | Recurrence preview API and UI | VERIFIED | PR #15, E2E assertion |
| R9 | Persisted recurring booking series | DEFERRED | no series table yet |
| R10 | Occurrence exceptions and individual edits | DEFERRED | requires series linkage |
| R11 | RRULE/EXDATE calendar export | DEFERRED | single-event `.ics` only |
| R12 | Customer data export | VERIFIED | `privacy export`, `TestPrivacyIntegration` |
| R13 | Customer anonymization | VERIFIED | `privacy anonymize`, same test |
| R14 | Controlled customer deletion | VERIFIED | `privacy delete`, refuses with bookings |
| R15 | Customer-facing export/delete | DEFERRED | needs product and legal policy |
| R16 | MFA encryption key rotation | VERIFIED | PR #16, rotation tests |
| R17 | Independent MFA review | BLOCKED | requires an external reviewer |
| R18 | Credential RLS experiment | VERIFIED | `evidence/02-rls-experiment.log` |
| R19 | Credential RLS implementation | DEFERRED | needs an auth service boundary |
| R20 | TypeScript 7 hold | VERIFIED | failing PR closed, Dependabot ignore |
| R21 | Manual accessibility audit | DEFERRED | issue #4 |
| R22 | Public repo, issues and milestones | VERIFIED | 10 issues, 4 milestones, 5 PRs |
| R23 | Green GitHub Actions on `main` | VERIFIED | run `51432718066` |
| R24 | Legal retention decision | BLOCKED | owner/legal |

Counts (24 rows): **VERIFIED 14 · BLOCKED 2 · DEFERRED 8 · IMPLEMENTED 0 ·
PARTIAL 0** → 14/24 ≈ 58% verified.

The lower percentage reflects deliberate breadth: several slices were started
but are not complete, and they remain deferred instead of being declared done.
