#!/usr/bin/env bash
# AH-GOV-002A end-to-end HTTP smoke against a local, synthetic installation.
# Requires the server on $BASE with an empty synthetic organization seeded by
# bootstrap (admin@lab.test). No real data, no external service.
set -uo pipefail

BASE="${BASE:-http://127.0.0.1:18080}"
JAR="$(mktemp)"
trap 'rm -f "$JAR"' EXIT
pass=0; fail=0
ok()   { pass=$((pass+1)); echo "PASS: $1"; }
bad()  { fail=$((fail+1)); echo "FAIL: $1"; }
check(){ if [ "$2" = "$3" ]; then ok "$1 ($2)"; else bad "$1 (expected $3, got $2)"; fi; }

code() { curl -sS -o /tmp/ah-r2-body.json -w '%{http_code}' "$@"; }

# --- foundation -------------------------------------------------------------
check 'healthz'      "$(code "$BASE/healthz")" 200
check 'readyz'       "$(code "$BASE/readyz")" 200
check 'meta'         "$(code "$BASE/api/v1/meta")" 200

# --- login ------------------------------------------------------------------
check 'login' "$(code -c "$JAR" -H 'Content-Type: application/json' \
  -d '{"email":"admin@lab.test","password":"correct-horse-battery"}' \
  "$BASE/api/v1/auth/login")" 200
CSRF=$(awk '$6=="ah_csrf" {print $7}' "$JAR")
[ -n "$CSRF" ] && ok 'csrf cookie present' || bad 'csrf cookie missing'
check 'me' "$(code -b "$JAR" "$BASE/api/v1/auth/me")" 200

# --- admin setup ------------------------------------------------------------
check 'create professional' "$(code -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"display_name":"Ana Fictícia","timezone":"America/Sao_Paulo"}' \
  "$BASE/api/v1/admin/professionals")" 201
check 'create service' "$(code -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"name":"Consultoria 60","duration_minutes":60,"buffer_after_minutes":15}' \
  "$BASE/api/v1/admin/services")" 201
check 'assign service' "$(code -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"service_id":1,"provider_id":1}' \
  "$BASE/api/v1/admin/service-providers")" 204
check 'create rule' "$(code -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"provider_id":1,"weekday":1,"start_local":"08:00","end_local":"18:00"}' \
  "$BASE/api/v1/admin/availability-rules")" 201

# --- public catalog ---------------------------------------------------------
check 'public org'       "$(code "$BASE/api/v1/public/lab")" 200
check 'public services'  "$(code "$BASE/api/v1/public/lab/services")" 200
check 'public providers' "$(code "$BASE/api/v1/public/lab/providers?service_id=1")" 200
check 'public availability' "$(code "$BASE/api/v1/public/lab/availability?service_id=1&provider_id=1&from=2027-01-04&to=2027-01-04")" 200
SLOT1=$(jq -r '.slots[0].start' /tmp/ah-r2-body.json)
SLOT2=$(jq -r '.slots[1].start' /tmp/ah-r2-body.json)
SLOT3=$(jq -r '.slots[2].start' /tmp/ah-r2-body.json)
[ "$SLOT1" != null ] && ok "slot returned: $SLOT1" || bad 'no slot returned'
TZ_RESP=$(jq -r '.timezone' /tmp/ah-r2-body.json)

# --- booking + idempotency --------------------------------------------------
BOOK_BODY=$(printf '{"service_id":1,"provider_id":1,"start":"%s","customer_name":"Cliente Fictício","customer_email":"cliente@example.test","notes":""}' "$SLOT1")
check 'create booking' "$(code -H 'Idempotency-Key: smoke-key-1' -H 'Content-Type: application/json' \
  -d "$BOOK_BODY" "$BASE/api/v1/public/lab/bookings")" 201
BOOKING=$(jq -r '.booking.id' /tmp/ah-r2-body.json)
TOKEN=$(jq -r '.manage_token' /tmp/ah-r2-body.json)
[ "$TOKEN" != null ] && ok "manage token issued (booking $BOOKING)" || bad 'manage token missing'
check 'idempotent replay' "$(code -H 'Idempotency-Key: smoke-key-1' -H 'Content-Type: application/json' \
  -d "$BOOK_BODY" "$BASE/api/v1/public/lab/bookings")" 200
check 'replay same booking' "$(jq -r '.booking.id' /tmp/ah-r2-body.json)" "$BOOKING"
BOOK_BODY2=$(printf '{"service_id":1,"provider_id":1,"start":"%s","customer_name":"Outro Nome","customer_email":"outro@example.test","notes":""}' "$SLOT2")
check 'same key different payload' "$(code -H 'Idempotency-Key: smoke-key-1' -H 'Content-Type: application/json' \
  -d "$BOOK_BODY2" "$BASE/api/v1/public/lab/bookings")" 422
check 'booking conflict' "$(code -H 'Idempotency-Key: smoke-key-2' -H 'Content-Type: application/json' \
  -d "$BOOK_BODY" "$BASE/api/v1/public/lab/bookings")" 409

# --- management -------------------------------------------------------------
check 'manage get' "$(code "$BASE/api/v1/public/lab/manage/$TOKEN")" 200
check 'reschedule without idempotency key' "$(code -H 'Content-Type: application/json' \
  -d "{\"start\":\"$SLOT2\"}" "$BASE/api/v1/public/lab/manage/$TOKEN/reschedule")" 400
check 'manage reschedule' "$(code -H 'Idempotency-Key: smoke-resched-1' -H 'Content-Type: application/json' \
  -d "{\"start\":\"$SLOT2\"}" "$BASE/api/v1/public/lab/manage/$TOKEN/reschedule")" 200
TOKEN2=$(jq -r '.manage_token' /tmp/ah-r2-body.json)
[ "$TOKEN2" != null ] && [ "$TOKEN2" != "$TOKEN" ] && ok 'manage token rotated' || bad 'manage token not rotated'
check 'lost-response retry recovers' "$(code -H 'Idempotency-Key: smoke-resched-1' -H 'Content-Type: application/json' \
  -d "{\"start\":\"$SLOT2\"}" "$BASE/api/v1/public/lab/manage/$TOKEN/reschedule")" 200
TOKEN3=$(jq -r '.manage_token' /tmp/ah-r2-body.json)
check 'recovery is marked' "$(jq -r '.replayed' /tmp/ah-r2-body.json)" true
[ "$TOKEN3" != null ] && [ "$TOKEN3" != "$TOKEN2" ] && ok 'recovery issued a fresh token' || bad 'recovery did not issue a fresh token'
check 'old token with a different key' "$(code -H 'Idempotency-Key: smoke-resched-other' -H 'Content-Type: application/json' \
  -d "{\"start\":\"$SLOT3\"}" "$BASE/api/v1/public/lab/manage/$TOKEN/reschedule")" 404
check 'same key different payload' "$(code -H 'Idempotency-Key: smoke-resched-1' -H 'Content-Type: application/json' \
  -d "{\"start\":\"$SLOT3\"}" "$BASE/api/v1/public/lab/manage/$TOKEN/reschedule")" 422
check 'reschedule limit reached' "$(code -H 'Idempotency-Key: smoke-resched-2' -H 'Content-Type: application/json' \
  -d "{\"start\":\"$SLOT3\"}" "$BASE/api/v1/public/lab/manage/$TOKEN3/reschedule")" 409
check 'manage cancel' "$(code -X POST "$BASE/api/v1/public/lab/manage/$TOKEN3/cancel")" 200
check 'cancel is idempotent' "$(code -X POST "$BASE/api/v1/public/lab/manage/$TOKEN3/cancel")" 200

# --- authorization / validation --------------------------------------------
check 'admin POST without CSRF' "$(code -b "$JAR" -H 'Content-Type: application/json' \
  -d '{"name":"Sem CSRF","duration_minutes":30}' "$BASE/api/v1/admin/services")" 403
check 'admin route without session' "$(code "$BASE/api/v1/admin/services")" 401
check 'unknown field rejected' "$(code -H 'Idempotency-Key: smoke-key-3' -H 'Content-Type: application/json' \
  -d '{"service_id":1,"provider_id":1,"start":"2027-01-04T11:00:00Z","customer_name":"X","customer_email":"x@example.test","surprise":1}' \
  "$BASE/api/v1/public/lab/bookings")" 400
check 'invalid email rejected' "$(code -H 'Idempotency-Key: smoke-key-4' -H 'Content-Type: application/json' \
  -d '{"service_id":1,"provider_id":1,"start":"2027-01-04T11:00:00Z","customer_name":"X","customer_email":"not-an-email"}' \
  "$BASE/api/v1/public/lab/bookings")" 400
check 'missing idempotency key' "$(code -H 'Content-Type: application/json' \
  -d '{"service_id":1,"provider_id":1,"start":"2027-01-04T11:00:00Z","customer_name":"X","customer_email":"x@example.test"}' \
  "$BASE/api/v1/public/lab/bookings")" 400

# --- error envelope ---------------------------------------------------------
code -b "$JAR" -H 'Content-Type: application/json' -d '{"name":"Sem CSRF","duration_minutes":30}' "$BASE/api/v1/admin/services" >/dev/null
jq -e '.error.code and .error.message and (.error.message | test("SQL|stack|appointmenthub.local|pgx") | not)' /tmp/ah-r2-body.json >/dev/null \
  && ok 'error envelope is safe' || bad 'error envelope leaks internals'

echo "----"
echo "availability timezone field: $TZ_RESP (provider timezone is America/Sao_Paulo in this fixture)"
echo "RESULT: pass=$pass fail=$fail"
[ "$fail" -eq 0 ]
