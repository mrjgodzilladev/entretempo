# 04 — Issues and milestones

Created on the private repository `mrjgodzilladev/entretempo` (evidence:
`evidence/03-issues-milestones.log`). They are real backlog items derived from
the AH-GOV-003A residual matrix, not fabricated activity.

## Milestones

| # | Title | Purpose |
|---|---|---|
| 1 | M2 homologation and hardening | independent review, retention, credential RLS boundary, accessibility, E2E |
| 2 | M3 product surface | public page, admin agenda, recurrence, calendar sync, shared resources |
| 3 | Operations and reliability | notification sender, observability, backup automation, release process |
| 4 | Public development | process, naming cleanup, docs, community, first release |

## Issues

| # | Title | Milestone | Label |
|---|---|---|---|
| 1 | security: independent review of TOTP MFA | M2 | security |
| 2 | security: auth boundary for credential-table RLS | M2 | security |
| 3 | privacy: homologate retention and customer export/deletion | M2 | privacy |
| 4 | a11y: manual accessibility audit of the console | M2 | accessibility |
| 5 | test: add Playwright E2E to CI | M2 | operations |
| 6 | product: shared resources (rooms/equipment) | M3 | product |
| 7 | product: recurring bookings and RFC 5545 recurrence | M3 | product |
| 8 | release: rename Go module and binary to entretempo | Public development | release |
| 9 | ops: real notification sender and webhook subscriptions | Operations | operations |
| 10 | docs: release and support process | Public development | release |

Labels created: `security`, `privacy`, `product`, `operations`, `accessibility`,
`release`.

M3 remains unauthorized: milestone 2 is a backlog container, not a promotion.
