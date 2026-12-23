# 07 — Security review

Scope: the code and configuration in this repository, as of AH-GOV-003. This is
an internal review, not a penetration test. No external audit was performed
and no compliance is claimed.

## 1. Authentication and sessions

| Control | State |
|---|---|
| Password hashing | Argon2id (`internal/identity/password.go`) |
| Minimum password | 12 characters |
| Login lockout | 5 failures → 15 minutes, plus per-IP and per-email rate limits |
| Session storage | SHA-256 hash of a random token; absolute and idle TTL |
| Session revocation | logout, password change, role change, disable, reset |
| CSRF | double-submit cookie + `X-CSRF-Token`; unsafe routes wrapped |
| Cookies | `HttpOnly` (session), `SameSite=Lax`, `Secure` configurable |
| MFA | **absent** (owner decision pending) |
| E-mail verification | column exists; login does **not** require it |

Reset tokens are hashed, single use and expire in 30 minutes. The development
notifier writes links to a local file; no real e-mail is sent.

## 2. Authorization and isolation

- Central role/action matrix (`internal/authz`), applied per route, plus
  provider scope checks inside the scheduling service.
- PostgreSQL RLS as defense in depth on 13 domain tables, with a
  transaction-local tenant context. The runtime role has no superuser and no
  `BYPASSRLS`.
- New in AH-GOV-003: composite tenant foreign keys make cross-organization
  provider/service/customer/user references fail at the storage layer.
- Manage links are 256-bit random bearer tokens, stored hashed, scoped to one
  booking and one organization, rotated on reschedule and revoked on cancel.
- Invalid tokens and unknown resources share a 404 response (no oracle).

Verified by `TestRLSCrossOrganization`, `TestAH3CrossTenantReferencesRejected`,
the reschedule token-scoping tests and the HTTP smoke test.

## 3. Common vulnerability classes

| Class | Assessment |
|---|---|
| **IDOR** | Admin paths re-query with `organization_id` and provider scope; public manage paths require the token. Cross-org tests pass. |
| **SQL injection** | All values go through pgx parameters. No user string is concatenated into SQL except `ILIKE '%' || $n || '%'`, where the pattern is a parameter. |
| **CSRF** | Enforced on admin/auth unsafe routes; the smoke test uses the header. Public token endpoints are bearer-token based, not cookie based. |
| **XSS** | Svelte escapes by default; no raw HTML injection is used; CSP restricts scripts to self. API responses are JSON. |
| **Mass assignment** | Decoders use explicit structs with `DisallowUnknownFields`. |
| **Input abuse** | Names ≤ 200, e-mail ≤ 254, notes ≤ 2000, phone ≤ 40, reasons ≤ 500, buffers/durations ≤ 1440, agenda ≤ 366 days and ≤ 200 rows, customer pages ≤ 100. |
| **Rate limiting** | Login/reset/public booking/availability and manage endpoints are limited. Backend is per-process memory by default; PostgreSQL-backed shared limiting is optional. This is abuse mitigation, not a guarantee. |
| **Session fixation** | A new random session is created at login; the cookie is set by the server. |
| **Open redirect** | No redirect parameter exists. |
| **XXE / SSRF** | No XML parsing and no user-controlled server-side fetch. |
| **Path traversal** | The SPA handler serves from an embedded `fs.FS` with `path.Clean`. |

## 4. Secrets and logs

- Secrets come from environment variables; `.env` is ignored.
- The logger redacts `password`, `token`, `secret`, `authorization`, `cookie`,
  and path segments such as manage tokens (prior R2 fix, re-tested).
- Secret scan of the tree found only **local, disposable** example credentials
  in documentation (e.g. `ah_app:app@127.0.0.1`) and test fixtures. No private
  key, cloud key, GitHub token or real credential was found.
- Governance evidence from earlier operations contains local DSNs; it is kept
  out of the public Git history by `.gitignore` (see `10-PUBLICATION.md`).

## 5. Personal data

Customer name, e-mail and phone are stored. Retention is **provisional**
(24 months for PII/audit is an owner proposal, not a legal opinion). The
`retention` command purges only ephemeral rows; customer data, bookings and
audit require a homologated policy. No real customer data was used in this
operation.

## 6. Dependencies

- `govulncheck ./...`: **no vulnerabilities found** (`09-govulncheck.log`).
- `npm audit`: **0 vulnerabilities** (dev dependencies included).
- Go dependencies: pgx v5, `golang.org/x/crypto`, indirect x/sync, x/sys, x/text.

## 7. Findings fixed in this operation

1. Public provider listing exposed internal `user_id` → removed from public
   DTO (admins still see links).
2. Raw connection failures could become HTTP 500 → mapped to 503 and tested.
3. Cross-organization references were only checked in application code →
   composite tenant FKs added.
4. Unbounded agenda ranges, pages and reasons → explicit caps.
5. Manage endpoints had no rate limiting → availability limiter applied.
6. Occupancy could reference the wrong entity kind or duplicate a booking →
   check + partial unique indexes.
7. Booking status could be set arbitrarily by any SQL path → guarded trigger.

## 8. Open risks (not fixed)

| Risk | Severity | Owner action |
|---|---|---|
| No MFA | high before public | decide and implement |
| `app_user`, `session`, `password_reset_token` without RLS | medium | design SECURITY DEFINER access first |
| No trusted-proxy policy (`X-Forwarded-For` ignored) | medium | deployment decision |
| No e-mail verification enforcement | medium | product decision |
| No external audit/pentest | high before public | commission before exposure |
| Retention not legally reviewed | high for real data | legal review |
| Rate limit local by default | low/medium | choose shared backend |
| Reset link via local file | low | real sender later |

## 9. Conclusion

No critical vulnerability was found in the reviewed code, but the product is
**not** production-ready or certified. The safe posture remains: local/private
use, synthetic data, no public exposure until the owner decisions and an
external review happen.
