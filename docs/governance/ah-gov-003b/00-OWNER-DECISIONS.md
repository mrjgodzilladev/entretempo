# 00 — Owner decisions · AH-GOV-003B

Received 2026-12-23. None of these were invented by the agent.

## Authorized

| Decision | Effect |
|---|---|
| Homologate AH-GOV-003A **with caveats** | the 003A results are accepted as the current baseline; caveats remain in its master report |
| Execute AH-GOV-003B | this operation |
| Keep the name **Entretempo** | D1 is now decided; AppointmentHub stays as the legacy codename |
| Adopt **Apache-2.0** for owner-authored code, conditioned on compatibility review and attributions | D2 moves from "intended" to "adopted" once the technical review is done; legal review is still not a lawyer's opinion |
| Create `mrjgodzilladev/entretempo` as **private** | remote creation authorized |
| Push the audited history | no force push, no rewrite |
| Run GitHub Actions without unapproved paid usage | free minutes only |
| Fix CI failures | new forward commits only |
| Create legitimate issues and milestones | no fabricated activity |
| Publish the repository after final audit, confirmed licensing, green CI and confirmed absence of sensitive history content | public flip only if every condition holds |
| Continue development in the public repository | after publication |

## Not authorized

Deploy; public service; real customer data; exposing private information;
publishing material without proven license; force push or history rewrite;
automatic promotion to M3; declaring production readiness.

## Rule on failure

If any publication condition fails: keep the repository **private**, preserve
progress, and report the blocker. This is recorded before any remote action.

## Effect on prior decisions

- **D1**: Entretempo is now the decided project name.
- **D2**: Apache-2.0 is adopted for owner-authored code after the technical
  review in `01-LICENSE-REVIEW.md`; a legal audit is still pending.
- **G9 / M3**: unchanged. M3 is not authorized by this operation.
- All other D3–D10 decisions and restrictions remain.
