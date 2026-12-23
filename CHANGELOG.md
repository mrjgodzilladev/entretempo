# Changelog

All notable changes are documented here. Format based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versioning follows
[Semantic Versioning](https://semver.org/) once releases exist. Nothing has
been released publicly yet.

## [Unreleased]

### Added

- AH-GOV-003B: owner homologated AH-GOV-003A with caveats, decided the name
  **Entretempo** and adopted Apache-2.0 after a license compatibility review.
- `NOTICE` with third-party attributions.
- AH-GOV-004: shared rooms/equipment with a resource occupancy ledger,
  organization-scoped composite FKs, RLS and cross-provider exclusion tests.
- Bounded RFC 5545 recurrence preview (strict subset, 366-occurrence and
  2-year caps, DST gap/fold policy) with an admin endpoint and console UI.
- Operator privacy tooling: customer export, anonymization, controlled
  deletion, dry run and audit (`privacy export|anonymize|delete`).
- MFA encryption-key rotation (`MFA_ENCRYPTION_KEYS`, opportunistic
  re-encryption, `mfa rotate`) and retention of expired challenges/used
  recovery codes.
- Playwright browser E2E in GitHub Actions against a disposable PostgreSQL,
  covering login/calendar, public booking/manage/cancel and the MFA challenge.

- AH-GOV-003A: experimental TOTP MFA (RFC 6238) with AES-GCM secret storage,
  hashed one-time recovery codes, replay counter, attempt limit, rate limiting,
  audit and reauthentication; migration `0009`.
- Explicit trusted-proxy policy: `X-Forwarded-For` is honored only behind
  configured `TRUSTED_PROXIES`, walked right to left, with a peer fallback.
- Prometheus metrics behind `METRICS_TOKEN`: bounded method/status labels,
  latency histogram, booking/conflict/database counters and worker age.
- Week and month calendar views in the admin console with period navigation.
- One-way `.ics` export of a booking (no recurrence).
- Partial updates for services and professionals, serialized with bookings by
  advisory locks.
- Experimental HMAC-signed webhook sender for the outbox worker with
  SSRF-safe dialing (private/link-local blocked by default, no redirects).
- Fuzz targets for interval algebra and wall-time resolution.
- OpenAPI consistency check against the Go routes, secret-scan script,
  govulncheck and npm audit in CI.

### Changed

- List endpoints return `[]` instead of `null` when empty.
- CI additionally runs OpenAPI consistency, secret scan and dependency audits.

- AH-GOV-003: PostgreSQL-enforced cross-tenant foreign keys, occupancy
  reference checks, one active occupancy per booking/block, booking interval
  containment and a guarded booking status machine (migration `0008`).
- Booking lifecycle: completion and no-show with idempotent terminal states,
  booking detail and audit history for staff, and history for manage-token
  holders.
- Organization settings API (`GET`/`PATCH /api/v1/admin/settings`) with
  validated operational policy.
- Pagination, status filtering and range limits for the administrative agenda;
  pagination for customer search.
- Stable error codes for booking conflict, cancellation window, reschedule
  limit, idempotency reuse and invalid transition.
- Functional admin console in the web UI: agenda, booking actions and history,
  catalog, availability, blocks, settings, diagnostics and customer search.
- Embedded IANA timezone database in the binary.
- AH-GOV-003 research, architecture, tests, concurrency, security, benchmark,
  migration and publication evidence in `docs/governance/ah-gov-003/`.
- Public development foundation: README, roadmap, changelog, install/API docs,
  OpenAPI draft, issue templates and a GitHub Actions CI workflow.

### Changed

- Public provider listings no longer expose internal `user_id`.
- Maximum advance horizon is computed in calendar days, not fixed 24-hour days.
- Availability rule/exception changes take the provider lock, serializing them
  with bookings.
- Raw database connection failures now map to HTTP 503 instead of 500.
- Customer e-mails are normalized to the parsed address; names, notes, phone,
  buffers and durations have explicit length/range limits.

### Fixed

- Idempotency request hashes use nanosecond RFC3339 timestamps, so distinct
  starts inside the same second cannot collide.

## [0.1.0] - internal, not released

M1 foundation and M2 scheduling core delivered under AH-GOV-001, AH-GOV-002
and AH-GOV-002A. See `docs/governance/` for the reports.
