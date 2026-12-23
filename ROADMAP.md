# Roadmap

This is a direction, not a promise of dates. Priorities may change after owner
decisions and user research.

## Where we are (2026-12)

- **M0 Phase Zero** — research, PRD, domain model and 8 ADRs. Done.
- **M1 Foundation** — Go/PostgreSQL/Svelte skeleton, config, logging, health,
  migrations, CI. Done, conditionally homologated.
- **M2 Identity and scheduling core** — auth/session/CSRF/rate limits, RLS,
  availability, bookings, occupancy ledger, idempotency, outbox, audit,
  cancellation/rescheduling, admin API and a functional console. AH-GOV-003A
  adds experimental TOTP MFA, a trusted-proxy policy, metrics, calendar views
  and `.ics` export. AH-GOV-004 adds shared resources, a bounded recurrence
  preview, privacy operator tooling, MFA key rotation and Playwright E2E in CI.
  Technically ready for private homologation **with caveats**. Not public-ready.
- **M3 Product surface** — not started. Requires an explicit owner decision.

## Next (candidate order)

1. Owner decisions still open: final name/brand, license, retention, MFA,
   trusted proxy, reschedule policy, shared-resource model.
2. Close remaining M2 hardening: external notification sender, MFA, browser
   E2E in CI, manual accessibility audit.
3. M3: final public page and administrative agenda, recurring bookings,
   calendar export/sync, webhooks.
4. Only then: public service exposure, with an external security review.

## Non-goals for now

- Payments, marketplace features, native mobile apps.
- Any claim of production stability, scalability or certification.
