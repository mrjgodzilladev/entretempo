# 05 — Privacy and retention

Technical inventory only. **This is not a legal opinion and does not declare
LGPD/GDPR compliance.**

## 1. Data inventory

| Data | Where | Purpose | Sensitivity | Retention today |
|---|---|---|---|---|
| Organization name, slug, timezone, locale, booking policy | `organization` | service configuration | low | until deleted |
| Team account e-mail, role, status, password hash | `app_user` | authentication/authorization | high (credential) | account lifetime |
| TOTP secret (AES-GCM), recovery hashes, MFA counter | `app_user`, `mfa_recovery_code` | second factor | high | until MFA disabled |
| MFA challenges (hashed, 5 min) | `mfa_challenge` | login | medium | expires; no scheduled purge yet |
| Sessions (token hash, CSRF hash, IP, user agent) | `session` | authentication | medium | `retention` after expiry (1 h grace) |
| Reset tokens (hashed) | `password_reset_token` | recovery | medium | `retention` after use/expiry |
| Professional name, timezone, user link | `professional` | agenda | low/medium | until deleted |
| Customer name, e-mail, phone, notes | `customer` | booking | **personal data** | retained; D9 proposal 24 m (not homologated) |
| Booking times, status, notes, reasons, customer link | `booking` | service history | **personal data** | retained |
| Manage/cancel tokens (hash only) | `booking_token` | customer self-service | high if raw | `retention` 30 days after expiry |
| Idempotency keys, request hash, cached response | `idempotency_key` | safe retries | medium | `retention` after 24 h expiry |
| Outbox recipient + payload | `outbox_message` | notifications | personal data | `retention` 30 days after terminal state |
| Audit trail (actor, action, before/after, IP, request id) | `audit_log` | accountability | **personal data** | retained; D9 proposal 24 m |
| HTTP logs | stdout | operations | low (path redacted, no body) | infrastructure-dependent |
| Backups | operator | recovery | complete copy | operator-defined |

## 2. Technical controls present

- `retention` operator command (dry run by default) purges expired sessions,
  reset tokens, idempotency keys, terminal outbox rows/logs, expired booking
  tokens, old heartbeats and rate buckets.
- Customer, booking and audit rows are intentionally **not** auto-deleted: no
  legal deadline has been homologated.
- Manage tokens are hashed; reschedule rotates them; cancellation revokes them.
- MFA secrets are encrypted; recovery codes are hashed.
- Logs never contain request bodies or raw tokens (redaction tested).
- `.ics` export gives the customer a copy of one booking.

## 3. Not implemented (needs policy)

- Customer-facing export or deletion request.
- Anonymization of customers/bookings.
- Backup retention and encryption policy.
- Data-processing agreements, subprocessors, cross-border transfer analysis.

## 4. Pending legal decisions

1. D9 retention periods (proposed 24 months for PII/audit, 30 days outbox).
2. Legal basis and consent wording.
3. Deletion/anonymization procedure and backups.
4. Whether audit IP addresses are necessary.
5. LGPD/GDPR roles (controller/processor) and incident response.

Until these are decided, use synthetic or controlled data only.
