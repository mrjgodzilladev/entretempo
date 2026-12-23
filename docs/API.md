# HTTP API (draft)

Base path: `/api/v1`. The machine-readable draft is
[`api/openapi.yaml`](api/openapi.yaml). This document describes the behavior
implemented in M2/AH-GOV-003.

## Conventions

- **Instants** are RFC 3339 with an offset (for example
  `2027-01-05T12:00:00-03:00`); responses use UTC (`Z`). Availability also
  returns the provider's IANA timezone, which is what recurring local rules are
  interpreted in.
- **Dates** are `YYYY-MM-DD` and interpreted in the provider's timezone where a
  provider is involved.
- **Staff authentication** uses the `ah_session` cookie (HttpOnly). Unsafe
  methods also require `X-CSRF-Token` matching the `ah_csrf` cookie.
- **Manage links** are bearer tokens in the path; they are hashed at rest,
  rotate on reschedule and are revoked on cancellation.
- **Idempotency**: `Idempotency-Key` is required on booking creation and
  reschedule. Repeating the same key and payload returns the original result
  (`replayed: true`; creation replays do not return the manage token).
  Reusing a key with a different payload returns `422 idempotency_key_reuse`.
- **Errors** always use:
  ```json
  {"error":{"code":"booking_conflict","message":"time slot no longer available","request_id":"..."}}
  ```
- **Rate limiting** returns `429 rate_limited`.

### Stable error codes

| Code | HTTP | Meaning |
|---|---|---|
| `invalid_input` | 400 | malformed or out-of-range input |
| `unauthorized` | 401 | missing/invalid session or credentials |
| `forbidden` | 403 | authenticated but not allowed |
| `not_found` | 404 | unknown resource **or invalid manage token** (no token oracle) |
| `booking_conflict` | 409 | slot unavailable or outside availability |
| `cancellation_window_passed` | 409 | customer cancellation window closed |
| `reschedule_limit_reached` | 409 | customer reschedule allowance exhausted |
| `invalid_transition` | 409 | terminal booking state |
| `idempotency_key_reuse` | 422 | same key, different payload |
| `unavailable` | 503 | database temporarily unavailable; retry |
| `rate_limited` | 429 | too many requests |
| `internal` | 500 | unexpected failure (details only in logs) |

## Foundation

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/healthz` | none | process alive |
| GET | `/readyz` | none | database + migrations (503 if not ready) |
| GET | `/api/v1/meta` | none | name, version, locale catalog |
| GET | `/metrics` | `Authorization: Bearer $METRICS_TOKEN` | Prometheus text; 404 when unconfigured |

## Authentication and team

| Method | Path | Auth | Description |
|---|---|---|---|
| POST | `/api/v1/auth/login` | none | email/password; sets session + CSRF cookies, or returns an MFA challenge |
| POST | `/api/v1/auth/mfa/verify` | none | exchange a challenge + TOTP/recovery code for a session |
| GET | `/api/v1/auth/mfa` | session | MFA status and remaining recovery codes |
| POST | `/api/v1/auth/mfa/enroll` | session + CSRF | create a pending TOTP secret (shown once) |
| POST | `/api/v1/auth/mfa/activate` | session + CSRF | confirm the first code; recovery codes shown once |
| POST | `/api/v1/auth/mfa/disable` | session + CSRF | password + factor reauthentication |
| POST | `/api/v1/auth/mfa/recovery-codes` | session + CSRF | regenerate codes after reauthentication |
| POST | `/api/v1/auth/logout` | session + CSRF | clears cookies and revokes the session |
| GET | `/api/v1/auth/me` | session | current user/org/role/provider |
| POST | `/api/v1/auth/password/change` | session + CSRF | current + new password |
| POST | `/api/v1/auth/password/reset/request` | none | always the same response (no enumeration) |
| POST | `/api/v1/auth/password/reset/confirm` | none | token + new password |
| POST | `/api/v1/admin/users` | admin | create team user |
| PATCH | `/api/v1/admin/users/{id}/role` | admin | change role (revokes sessions) |
| PATCH | `/api/v1/admin/users/{id}/status` | admin | enable/disable (revokes sessions) |

## Public booking

| Method | Path | Auth | Description |
|---|---|---|---|
| GET | `/api/v1/public/{slug}` | none | organization identity |
| GET | `/api/v1/public/{slug}/services` | none | active services |
| GET | `/api/v1/public/{slug}/providers?service_id=` | none | active providers of a service (never exposes `user_id`) |
| GET | `/api/v1/public/{slug}/availability?service_id=&provider_id=&from=&to=` | none | slots + IANA timezones; `from`/`to` are dates, max 62 days |
| POST | `/api/v1/public/{slug}/bookings` | none + idempotency | create booking |
| GET | `/api/v1/public/{slug}/manage/{token}` | manage token | booking view |
| GET | `/api/v1/public/{slug}/manage/{token}/history` | manage token | audit history (safe fields) |
| GET | `/api/v1/public/{slug}/manage/{token}/booking.ics` | manage token | iCalendar export (no RRULE) |
| POST | `/api/v1/public/{slug}/manage/{token}/cancel` | manage token | optional `{"reason": "..."}` |
| POST | `/api/v1/public/{slug}/manage/{token}/reschedule` | manage token + idempotency | `{"start":"...","reason":"..."}`; rotates the token |

## Administrative scheduling

All routes require a session; unsafe methods require CSRF.

| Method | Path | Permission | Description |
|---|---|---|---|
| GET | `/api/v1/admin/bookings?from=&to=&provider_id=&status=&limit=&offset=` | booking:read | agenda (max 366 days, limit ≤ 200) |
| POST | `/api/v1/admin/bookings` | booking:create | idempotent creation |
| GET | `/api/v1/admin/bookings/{id}` | booking:read | detail with customer/provider/service labels |
| GET | `/api/v1/admin/bookings/{id}/history` | booking:read | audit trail |
| POST | `/api/v1/admin/bookings/{id}/cancel` | booking:cancel | optional reason |
| POST | `/api/v1/admin/bookings/{id}/reschedule` | booking:reschedule | idempotent |
| POST | `/api/v1/admin/bookings/{id}/transfer` | booking:reschedule | move to another provider |
| POST | `/api/v1/admin/bookings/{id}/complete` | booking:complete | only after start; idempotent |
| POST | `/api/v1/admin/bookings/{id}/no-show` | booking:complete | only after start; idempotent |
| GET | `/api/v1/admin/availability?provider_id=&service_id=&from=&to=` | booking:read | staff slot view |
| GET | `/api/v1/admin/professionals` | booking:read | providers (`user_id` only for admins) |
| POST | `/api/v1/admin/professionals` | provider:manage | create provider |
| PATCH | `/api/v1/admin/professionals/{id}` | provider:manage | update name/timezone/active under the provider lock |
| GET | `/api/v1/admin/services` | booking:read | services |
| POST | `/api/v1/admin/services` | service:manage | create service |
| PATCH | `/api/v1/admin/services/{id}` | service:manage | update duration/buffers/active under the organization lock |
| POST | `/api/v1/admin/service-providers` | service:manage | offer a service by a provider |
| GET | `/api/v1/admin/resources` | booking:read | shared rooms/equipment |
| POST | `/api/v1/admin/resources` | service:manage | create a resource |
| PATCH | `/api/v1/admin/resources/{id}` | service:manage | rename/change kind/disable |
| POST | `/api/v1/admin/service-resources` | service:manage | require a resource by a service |
| POST | `/api/v1/admin/recurrence/preview` | booking:read | bounded RRULE expansion (strict subset) |
| GET | `/api/v1/admin/availability-rules?provider_id=` | availability:manage | weekly windows |
| POST | `/api/v1/admin/availability-rules` | availability:manage | add weekly window |
| POST | `/api/v1/admin/availability-exceptions` | availability:manage | unavailable/extra date window |
| POST | `/api/v1/admin/blocks` | block:create | provider block, or global when `provider_id` is omitted |
| GET | `/api/v1/admin/customers?q=&limit=&offset=` | customer:read | search (professional sees own customers) |
| GET | `/api/v1/admin/diagnostics` | settings:manage | outbox/heartbeat snapshot |
| GET | `/api/v1/admin/settings` | settings:manage | organization policy |
| PATCH | `/api/v1/admin/settings` | settings:manage | partial validated update |

## Lifecycle rules

- A booking is created `confirmed`.
- `confirmed → cancelled | completed | no_show` is the only transition;
  terminal states never return to `confirmed`. The database enforces it.
- Completion/no-show require `now >= start_at` and are idempotent for the same
  target state. The occupancy ledger is kept: the slot was consumed.
- Customer cancellation is blocked inside `cancel_window_hours` (default 24).
- Customer reschedules are limited by `reschedule_limit` (default 1); staff
  moves do not consume it.
- The `rescheduled` status is reserved and unused: a reschedule updates the
  same booking row and increments its version.

## Examples

```bash
# Availability
curl 'http://127.0.0.1:8080/api/v1/public/minha-org/availability?service_id=1&provider_id=1&from=2027-01-05&to=2027-01-05'

# Create (first call 201, replay 200)
curl -X POST 'http://127.0.0.1:8080/api/v1/public/minha-org/bookings' \
  -H 'Content-Type: application/json' -H 'Idempotency-Key: 6f1c...' \
  -d '{"service_id":1,"provider_id":1,"start":"2027-01-05T12:00:00Z",
       "customer_name":"Cliente Fictício","customer_email":"cliente@example.test"}'

# Login and use an admin route (cookie jar + CSRF header)
curl -c jar -X POST 'http://127.0.0.1:8080/api/v1/auth/login' \
  -H 'Content-Type: application/json' \
  -d '{"email":"admin@example.test","password":"..."}'
CSRF=$(awk '$6=="ah_csrf"{print $7}' jar)
curl -b jar -X POST 'http://127.0.0.1:8080/api/v1/admin/bookings/1/complete' \
  -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' -d '{"reason":"atendido"}'
```
