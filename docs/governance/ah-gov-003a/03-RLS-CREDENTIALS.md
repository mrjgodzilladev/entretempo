# 03 — RLS and credential tables

## Question

Can `app_user`, `session`, `password_reset_token` and the MFA tables be put
under RLS without breaking authentication, and would that meaningfully improve
security?

## What exists

- `ah_app` (runtime): LOGIN, **NOSUPERUSER, NOBYPASSRLS**, no membership in
  `ah_owner`, cannot create objects in `public` (verified by
  `TestIdentityRLSSurface`).
- `ah_owner` owns the schema and runs migrations.
- RLS is enabled on 13 domain tables with organization (and, for bookings,
  provider) policies. Tenant context is transaction-local via `set_config`.
- `app_user`, `session`, `password_reset_token`, `organization`,
  `mfa_challenge` and `mfa_recovery_code` have **no RLS**.

## Why credentials are different

Authentication happens **before** an organization is known:

1. login looks up a user by e-mail;
2. session validation looks up a user by bearer token;
3. reset request looks up a user by e-mail;
4. MFA challenge lookup is by bearer token.

An RLS policy keyed on `app.current_organization_id()` would return nothing in
those paths. A `SECURITY DEFINER` lookup function could bridge the gap, but the
runtime role would still be allowed to call that function, so a SQL-injection
attacker could use it to enumerate tenants.

More fundamentally, the Go process must receive the Argon2id hash to verify a
password, and must read/write sessions to authenticate. There is no way to
verify Argon2id inside PostgreSQL without an extension. Therefore a role that
runs authentication necessarily has broad access to credential rows; RLS can
constrain *which* rows only after identity is established.

## Options considered

| Option | Benefit | Cost/risk | Verdict |
|---|---|---|---|
| A. RLS on credentials + `SECURITY DEFINER` lookups | partial defense in depth | large auth refactor; functions remain callable; false sense of protection | rejected for now |
| B. Separate auth service with its own role | real least privilege | new service/process, network hop, more failure modes | future architecture decision |
| C. Column revokes for `password_hash` | small | hash must still reach Go for Argon2; function can be called for every id | not meaningful |
| D. Keep the residual explicit, harden domain RLS and injection surface | honest, low risk | credentials remain exposed to a compromised runtime role | **adopted** |

## Decision

Keep D. Document the residual risk; do not claim credential RLS. The existing
domain RLS is verified with the real runtime role, including:

- cross-organization rows hidden;
- no tenant context hides everything;
- transaction-local GUC does not leak through pool reuse;
- `ah_app` cannot become `ah_owner` or create objects.

## Conditions to revisit

Revisit if authentication moves to its own service/role, if PostgreSQL gains a
vetted Argon2 extension used in-database, or if the product stores regulated
health data (then a stronger isolation boundary is required).

## Residual risk

A SQL-injection or RCE in the Go process can read password hashes, session
tokens (hashes), MFA secrets (encrypted with the app key) and recovery hashes.
Mitigations today: parameterized queries, strict decoders, no dynamic SQL from
users, secrets encrypted, MFA encryption key outside the database.
