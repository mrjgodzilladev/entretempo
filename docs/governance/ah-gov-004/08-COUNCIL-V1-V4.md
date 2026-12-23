# 08 — Council V1–V4 (SIMULATED)

Agent-produced lenses, not real people. Public frameworks are named for
traceability; verdicts are bound to this operation's evidence.

## V1 — Strategy and utility

**Verdict: GO CONDITIONAL for continued pre-alpha development.**

- E2E in CI turns "the console worked once" into a repeatable guard.
- Shared resources unlock real small-team use (rooms, equipment).
- Recurrence is only a preview; the product still cannot create a recurring
  series or export one.
- Conditional on a user-research round before investing further in M3.

## V2 — Engineering quality

**Verdict: GO CONDITIONAL.**

- Strong: five small PRs, each with tests and green CI; the public engineering
  loop (branch → PR → CI → merge) is now real.
- The resource ledger duplicates the provider-ledger pattern cleanly and
  preserves the exclusion-constraint principle.
- Concerns: `scheduling` keeps growing; recurrence is not persisted;
  resource blocks/capacity are absent.

## V3 — Security and privacy

**Verdict: NO-GO for public service; GO CONDITIONAL for private use.**

- MFA key rotation and retention improve the lifecycle.
- The credential-RLS experiment is decisive: RLS alone is not a boundary while
  the same role authenticates.
- Privacy tooling is real but needs legal authorization.
- Blocking for a service: independent MFA review, retention decision, external
  audit.

## V4 — Sustainability and public contributions

**Verdict: GO.**

- Five merged PRs, one closed issue, four issues with evidence-backed
  progress, no fabricated activity.
- Single maintainer; no release process yet (issue #10).
- Conditional on keeping the backlog honest and not merging failing
  Dependabot PRs.

## Combined recommendation

Continue pre-alpha development in public, keep the service private, and close
the M2 hardening issues before any M3 promotion. Public source ≠ public
service.
