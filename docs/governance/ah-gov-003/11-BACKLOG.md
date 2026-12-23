# 11 — Residual backlog

Ordered by what unblocks the most. Nothing here is silently done.

## Owner decisions (BLOCKED on the human)

| ID | Decision | Why it matters |
|---|---|---|
| D1 | Final commercial name/brand | remote name, README, UI, module rename |
| D2 | License after legal audit | public distribution |
| D9 | Retention policy for PII/audit | real customer data |
| D8 | Visual direction | M3 |
| G9 | Homologate M2 (or accept the caveats) | starts M3 |
| G6 | Approve the public source push | publication |

## Engineering backlog

| ID | Item | Status | Notes |
|---|---|---|---|
| B1 | MFA for admin accounts | DEFERRED | required before public |
| B2 | RLS on credentials (`app_user`, `session`, reset tokens) | DEFERRED | needs a `SECURITY DEFINER` design for login |
| B3 | Trusted proxy policy | DEFERRED | deployment decision |
| B4 | Real notification sender (SMTP/SMS) | DEFERRED | outbox is ready |
| B5 | Metrics endpoint | DEFERRED | diagnostics exist |
| B6 | Shared resources (rooms/equipment) | DEFERRED | product model decision |
| B7 | Recurring bookings and `.ics` export | DEFERRED | evaluate `rrule-go` (MIT) |
| B8 | Webhooks | DEFERRED | outbox can feed them |
| B9 | Visual admin calendar (month/week grid) | PARTIAL | agenda list exists |
| B10 | Deterministic booking-vs-availability race test | PARTIAL | provider lock added; test not deterministic |
| B11 | Browser E2E suite in CI | DEFERRED | console checked manually with Playwright |
| B12 | Manual accessibility audit | DEFERRED | Lighthouse 100 is historical/automated only |
| B13 | Module/binary rename to `entretempo` | DEFERRED | naming not homologated |
| B14 | Fuzzing run (`go test -fuzz`) | DEFERRED | property tests exist |
| B15 | Zero-downtime migration procedure | DEFERRED | current dataset is tiny |
| B16 | External security audit / pentest | BLOCKED | before public service |
| B17 | E-mail verification enforcement | DEFERRED | column exists |
| B18 | Outbox payload retention and dead-letter tooling | PARTIAL | retention command exists |

## Next recommended operation

**AH-GOV-004 / owner decision round**, or **M3-A** only after G9:

1. the owner reads this report and decides D1/D2/D9/G9 and the source push;
2. a short operation closes MFA, credentials RLS and the trusted-proxy policy;
3. then M3 product surface (public page + admin agenda) with a browser test
   suite and manual accessibility review.

Do not start M3 automatically.
