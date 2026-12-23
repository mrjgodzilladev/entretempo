# 05 — Privacy

Technical state only; not LGPD/GDPR compliance. The inventory is
`../ah-gov-003a/05-PRIVACY.md`, extended here.

## 1. New technical mechanisms (AH-GOV-004)

- `privacy export --org --customer [--out]`: JSON with the customer, bookings,
  outbox messages and audit events, scoped to one organization.
- `privacy anonymize --org --customer [--apply]`: replaces direct identifiers,
  clears booking notes and cancellation reasons, scrubs outbox recipients and
  payloads, supersedes undelivered messages, and writes an audit event.
- `privacy delete --org --customer [--apply]`: only customers without
  bookings; otherwise refuses and points to anonymization.
- Dry run is the default; the commands require the owner DSN and are never
  HTTP endpoints.
- Retention now also purges expired MFA challenges and old used recovery
  codes (defaults: 1 h and 30 days).

## 2. Still pending (human decision)

- Legal retention periods (D9) for customers, bookings, audit and backups.
- Customer-facing self-service export/deletion.
- Anonymization of the append-only audit trail and backups.
- Legal basis, consent text, controller/processor roles, incident policy.

## 3. What is not claimed

No automated legal deadline was invented. The tools implement a technical
procedure that the owner/legal counsel must authorize and document. No real
customer data was used in tests.
