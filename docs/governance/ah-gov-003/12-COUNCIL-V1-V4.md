# 12 — Council V1–V4 (SIMULATED)

These are lenses produced by the agent, not real people or an external board.
They are grounded in the public frameworks named below and in the evidence of
this operation.

## V1 — Product lens (jobs, usability, differentiation)

**Verdict: GO CONDITIONAL for private homologation.**

- The functional console now lets a real operator exercise agenda, catalog,
  availability, settings and history. That closes the "backend without a way to
  validate it" gap.
- The product still lacks a visual calendar, recurrence, calendar sync and
  payments. Those are M3, not this operation.
- The `rescheduled` status is reserved but unused; the docs now say so.
- **Condition**: confirm the target user (solo professional vs small team)
  before building shared resources or recurrence.

## V2 — Engineering/database lens (correctness, maintainability)

**Verdict: GO CONDITIONAL.**

- Strong: the exclusion constraint is still the last line of defense; tenant
  composite FKs, occupancy checks and the status trigger move invariants into
  PostgreSQL.
- 100-client HTTP runs: exactly one booking per contested slot; idempotent
  retries: one booking for 200 requests.
- Concerns: `scheduling` mixes domain and SQL; `booking.go` is large; no
  deterministic race test for availability changes; no fuzzing run.
- **Condition**: split the scheduling package when M3 adds more flows, and add
  the deterministic race test.

## V3 — Security/privacy lens (abuse, isolation, data life)

**Verdict: NO-GO for public service; GO CONDITIONAL for private use.**

- Positive: RLS, tenant FKs, hashed tokens, CSRF, lockout, rate limits,
  redaction, no real secrets found, `govulncheck` clean.
- Blocking for public: no MFA, no external audit, no retention/legal policy,
  credentials without RLS, no trusted-proxy policy.
- **Condition**: synthetic or controlled data only until those decisions.

## V4 — Operations/release lens (reproducibility, evidence, ownership)

**Verdict: GO for source-publication preparation; PENDING owner approval.**

- CI workflow, install/API/architecture docs, roadmap, changelog, issue
  templates, local Git history with a secret-audited history.
- Backup/restore drill passed; migrations are reversible with data preserved.
- No remote, no push, no deploy, no running service.
- **Condition**: the owner must approve the audit and confirm the name and
  license before `gh repo create`.

## Disagreements

- V1 would push toward M3 features; V3 insists on MFA/retention first.
  Resolution: owner decision; the evidence does not authorize skipping.
- V2 wants package refactoring now; V4 prefers publishing the current coherent
  state. Resolution: refactor in a follow-up, not mixed with governance.

## Combined recommendation

Continue **private** development, do **not** expose a service, and publish the
source only after the owner's explicit approval of `10-PUBLICATION.md`.
