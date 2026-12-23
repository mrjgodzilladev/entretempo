# 04 — Security

Internal review; no penetration test or certification. Not a claim of
production readiness.

## 1. MFA review package (prepared, review NOT done)

Independent review is still required (issue #1). This package is what a
reviewer needs.

### Artifacts

- `internal/identity/mfa.go` (TOTP, AES-GCM, rotation, challenge, recovery).
- `internal/identity/auth.go` (login flow, options).
- `migrations/0009_mfa.{up,down}.sql`.
- `internal/httpserver/api_auth.go` (endpoints).
- Tests: `mfa_test.go`, `mfa_integration_test.go`.

### Threat model

| Threat | Control |
|---|---|
| Stolen password | second factor required; no session before verification |
| Replay of a TOTP code | per-user counter, codes ≤ last counter rejected |
| Brute force | 5 attempts per challenge, IP rate limit, per-user management limit |
| Recovery-code theft | 80-bit codes, SHA-256 hashes at rest, one-time use |
| Database dump | TOTP secrets AES-GCM encrypted; the key is an environment secret outside the DB |
| Key compromise | multi-key rotation (`MFA_ENCRYPTION_KEYS`, `mfa rotate`, re-encrypt on use) |
| Server compromise | out of scope of MFA; the decrypted secret exists in memory |
| Downgrade / fail-open | missing key fails closed (503; MFA users cannot log in) |
| Race | challenge and user rows locked `FOR UPDATE`; recovery code `FOR UPDATE` |
| Session fixation | the session is created only after the factor, with a fresh token |
| Secret leakage in logs | no secret is logged; tests assert output shape |

### Reviewer checklist

1. RFC 6238/4226 correctness and constant-time comparison.
2. Skew window and replay counter semantics (including recovery codes).
3. AES-GCM nonce generation, key handling and rotation.
4. Challenge expiry, attempts, deletion and rate limiting.
5. Recovery-code generation entropy, hashing and one-time use.
6. Reauthentication for disable/regenerate, session revocation.
7. Audit events (no secrets).
8. Error messages (no account enumeration beyond a correct password).
9. Migration reversibility and data-loss warning on downgrade.
10. Concurrency tests under the race detector.

### Known gaps

Not WebAuthn/passkeys; no SMS; no per-account lockout specific to MFA beyond
challenge attempts; the key is a static operator secret with manual rotation;
no hardware-backed key storage.

**Status: no known exploitable vulnerability, but the independent review has
not happened. Do not describe MFA as reviewed or production-ready.**

## 2. Credential RLS experiment

Reproducible experiment in a disposable database (`evidence/02-rls-experiment.log`):

1. With RLS enabled on `app_user` and an organization policy, `ah_app` sees
   **0** rows without context and **1** row with org 1 context.
2. The login lookup by e-mail runs without context and therefore sees **0**
   rows: authentication breaks.
3. A `SECURITY DEFINER` lookup restores login, but the runtime role can call it
   for **any** e-mail, including another tenant's (`b@example.test` while org 1
   is set).
4. Conclusion: RLS on credentials does not create a tenant boundary while the
   same role must authenticate. A separate auth service/role is required
   (issue #2). No protection is claimed today.

## 3. Trusted proxy

`X-Forwarded-For` is honored only when the peer is in `TRUSTED_PROXIES`; the
chain is walked right to left and the first untrusted hop is used. Malformed
chains fall back to the peer. Tested for direct spoofing, trusted single hop,
trusted chain, left-side spoofing, malformed values, specific addresses and
empty configuration. `X-Forwarded-Proto` is not trusted.

## 4. Dependencies

- `govulncheck`: no vulnerabilities.
- `npm audit`: 0.
- No new third-party dependency in AH-GOV-004 except the already-approved
  Playwright dev dependency (introduced in PR #12).
- TypeScript 7 is held until a coordinated toolchain upgrade.

## 5. Residual risks

| Risk | Status |
|---|---|
| MFA not independently reviewed | open (#1) |
| Credential tables without RLS | documented; needs auth boundary (#2) |
| Retention/legal policy | open (#3) |
| No external pentest | open |
| No manual accessibility audit | open (#4) |
| Reset sender is a local file | dev only |

## 6. Conclusion

The transactional and authentication surface improved, but the security
posture remains **pre-alpha, private use**. Public service stays NO-GO.
