# 06 — Security · AH-GOV-003A

Internal review. No penetration test or external certification. Nothing here
is a claim of production readiness.

## 1. MFA (experimental)

### Design

- TOTP, RFC 6238: HMAC-SHA1, 6 digits, 30 s step, ±1 step skew. Implemented
  with the Go standard library (no new dependency).
- Enrollment creates a 20-byte secret, stored **AES-256-GCM encrypted** with
  `MFA_ENCRYPTION_KEY` (32 bytes from the environment). The secret and otpauth
  URI are returned once.
- Activation requires a valid first code; the counter is stored.
- **Replay prevention**: a code whose counter is ≤ the stored counter is
  rejected, including the activation code reused at login.
- **Recovery codes**: 10 codes of 80 bits, shown once, stored only as SHA-256
  hashes, one-time use.
- Login with MFA returns a 5-minute challenge (hashed in the database) instead
  of a session. Five failed attempts invalidate it; the endpoint is rate
  limited by IP.
- Disable and recovery-code regeneration require password **plus** TOTP or
  recovery code; other sessions are revoked on disable.
- Audit: `mfa.activated`, `mfa.verified`, `mfa.recovery_used`, `mfa.disabled`,
  `mfa.recovery_regenerated`.
- Missing encryption key fails closed: MFA endpoints 503 and MFA users cannot
  log in.

### Verified

- RFC 6238 test vectors for all six official SHA-1 timestamps.
- Full enrollment → login challenge → replay rejection → recovery code →
  reuse rejection → next TOTP → regeneration → disable integration test.
- Attempt limit and missing-key behavior.
- Browser flow on a real server (Playwright).

### Limitations (do not ignore)

- **Not independently reviewed.** No WebAuthn/passkeys, no SMS.
- The encryption key is an operator secret; rotation/re-encryption is not
  implemented.
- A recovery code used for login is consumed; the UI shows remaining count.
- Phishing of a TOTP code remains possible.

## 2. Trusted proxy

`X-Forwarded-For` is honored only when the immediate peer is in
`TRUSTED_PROXIES`; the chain is walked right-to-left and the first untrusted hop
is used. Malformed chains fall back to the peer. Tested: direct spoofing,
trusted single hop, trusted chain, left-side spoofing, malformed values,
over-specific address, empty configuration. `X-Forwarded-Proto` is **not**
trusted; cookie security is explicit configuration.

## 3. RLS and credentials

Analysis and decision: `03-RLS-CREDENTIALS.md`. Summary: domain tables are
RLS-protected with the real runtime role; credential tables (users, sessions,
reset tokens, MFA challenge) cannot be protected meaningfully without an auth
service boundary, because authentication needs them before an organization is
known. This is documented, **not** claimed as protected.

Real-role evidence (`TestIdentityRLSSurface`): `ah_app` is NOSUPERUSER,
NOBYPASSRLS, not a member of `ah_owner`, cannot `SET ROLE ah_owner` (42501),
cannot create in `public` (42501), sees no domain rows without tenant context,
and sees only the current organization with it. The residual: `ah_app` can read
`app_user`/`session` across organizations.

## 4. Webhooks and SSRF

The experimental sender:

- validates `http(s)` and a host;
- resolves at dial time and dials only an allowed IP, defeating DNS rebinding;
- blocks loopback/private ranges unless `APP_WEBHOOK_ALLOW_LOCAL=true`;
- **always** blocks link-local (cloud metadata), unspecified and multicast;
- does not follow redirects; non-2xx is a delivery failure;
- HMAC-SHA256 signs `timestamp.payload` (`X-Entretempo-Timestamp`,
  `X-Entretempo-Signature`).

Tests: signature verified by the receiver, private destination refused,
`169.254.169.254` refused even with local allowed, redirect and non-2xx
rejected, invalid URLs refused.

## 5. Metrics

`/metrics` exists only when `METRICS_TOKEN` is set, requires a bearer token
(constant-time compare), and exposes only method/status labels, latency
buckets, booking/conflict/database counters and worker age. No paths, user IDs
or e-mails. Tested for 401/404/200 and output content.

## 6. Dependencies and secrets

- `govulncheck ./...`: no vulnerabilities.
- `npm audit`: 0 vulnerabilities.
- Secret scan of tracked files: no credential pattern. Local example DSNs in
  docs are disposable and redacted in the scan.
- No new third-party Go or npm dependency was added in this operation.

## 7. Residual risks

| Risk | Status |
|---|---|
| Credential tables without RLS | accepted and documented; needs auth boundary |
| MFA not independently reviewed | open |
| No external pentest | open |
| Retention/legal policy | open (owner) |
| Reset notifier is a local file | dev only |
| E-mail verification not enforced | open (product decision) |
| Trusted proxy misconfiguration | operator responsibility; tests cover behavior |
| Metrics token is static | rotate via env; no built-in rotation |

## 8. Conclusion

The attack surface is smaller and better tested than the AH-GOV-003 baseline,
but the security posture remains **pre-alpha / private use only**. Public
service stays NO-GO until an independent review and the owner decisions.
