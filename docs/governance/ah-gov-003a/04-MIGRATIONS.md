# 04 — Migrations

## 1. Review of 0008

`0008_integrity` was not modified: no historical migration was rewritten. Its
mechanisms were re-reviewed and exercised by the full suite:

- composite tenant foreign keys (booking, professional, service, customer,
  user, block, occupancy, tokens, outbox, audit);
- `occupancy_reference_chk` and partial unique indexes;
- `booking_occupied_contains_chk`, `booking_cancelled_at_chk`;
- `service_provider_same_org` and `booking_status_transition` triggers;
- exclusion constraint untouched.

Additional concurrent scenarios are now covered by deterministic tests (see
`06-SECURITY.md` and `02-TESTS.md`).

## 2. New migration 0009

`migrations/0009_mfa.up.sql`:

- `app_user.mfa_enabled`, `mfa_secret_enc` (AES-GCM ciphertext),
  `mfa_last_counter`, `mfa_activated_at` and a check that enabled MFA always
  has a secret;
- `mfa_recovery_code` (hashes only, `used_at`, cascade on user delete);
- `mfa_challenge` (hashed short-lived challenge, attempt counter, expiry).

`0009_mfa.down.sql` drops both tables, the check and the columns. **Downgrading
destroys all MFA enrollments and recovery codes**; operators must warn users
and re-enroll. This is the only data-lossy migration, and only on downgrade.

## 3. Reproducibility

- Every migration has up and down SQL.
- `TestUpDownIntegration` cleans a disposable database, applies all 9
  migrations, verifies idempotent `Up`, then reverts all of them and verifies an
  empty migration table: **PASS**.
- The checksum of each up file is stored in `schema_migrations`; editing an
  applied file is refused.
- Migrations were applied only to disposable databases owned by `ah_owner`;
  no production database exists.
