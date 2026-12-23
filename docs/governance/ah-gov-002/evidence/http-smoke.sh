#!/usr/bin/env bash
# AH-GOV-002 HTTP smoke test (real server + PostgreSQL). Synthetic data only.
# Requires: server on :8080 with bench data, org bench-a, provider 1, service 1.
set -uo pipefail
BASE="${BASE:-http://127.0.0.1:8080}"
JAR="$(mktemp)"
SLOT="2027-05-10T12:00:00Z"
DATE="2027-05-10"
fail=0
step() { printf '%-45s %s\n' "$1" "$2"; }

code=$(curl -s -o /dev/null -w '%{http_code}' -c "$JAR" -X POST -H 'Content-Type: application/json' \
  -d '{"email":"admin@bench.test","password":"Bench-Password-123"}' "$BASE/api/v1/auth/login")
step "login" "$code"; [ "$code" = 200 ] || fail=1
CSRF=$(awk '$6=="ah_csrf"{print $7}' "$JAR")

code=$(curl -s -o /dev/null -w '%{http_code}' -b "$JAR" "$BASE/api/v1/auth/me")
step "me" "$code"; [ "$code" = 200 ] || fail=1

code=$(curl -s -o /dev/null -w '%{http_code}' -b "$JAR" -H "X-CSRF-Token: $CSRF" -H 'Content-Type: application/json' \
  -d '{"provider_id":1,"start":"2027-05-09T12:00:00Z","end":"2027-05-09T13:00:00Z","reason":"smoke"}' "$BASE/api/v1/admin/blocks")
step "admin create block (CSRF)" "$code"; [ "$code" = 201 ] || fail=1

code=$(curl -s -o /dev/null -w '%{http_code}' -b "$JAR" -H 'Content-Type: application/json' \
  -d '{"provider_id":1,"start":"2027-05-09T12:00:00Z","end":"2027-05-09T13:00:00Z","reason":"no-csrf"}' "$BASE/api/v1/admin/blocks")
step "admin block without CSRF (expect 403)" "$code"; [ "$code" = 403 ] || fail=1

code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/v1/public/bench-a/availability?service_id=1&provider_id=1&from=$DATE&to=$DATE")
step "public availability" "$code"; [ "$code" = 200 ] || fail=1

RESP=$(curl -s -w '\n%{http_code}' -X POST -H 'Content-Type: application/json' -H 'Idempotency-Key: smoke-gov002-1' \
  -d "{\"service_id\":1,\"provider_id\":1,\"start\":\"$SLOT\",\"customer_name\":\"Cliente Smoke\",\"customer_email\":\"smoke@example.test\",\"notes\":\"\"}" \
  "$BASE/api/v1/public/bench-a/bookings")
code=$(echo "$RESP" | tail -1); body=$(echo "$RESP" | head -1)
step "public create booking" "$code"; [ "$code" = 201 ] || fail=1
TOKEN=$(echo "$body" | python3 -c 'import json,sys; print(json.load(sys.stdin).get("manage_token",""))' 2>/dev/null)

REPLAY=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Content-Type: application/json' -H 'Idempotency-Key: smoke-gov002-1' \
  -d "{\"service_id\":1,\"provider_id\":1,\"start\":\"$SLOT\",\"customer_name\":\"Cliente Smoke\",\"customer_email\":\"smoke@example.test\",\"notes\":\"\"}" \
  "$BASE/api/v1/public/bench-a/bookings")
step "idempotent replay (expect 200)" "$REPLAY"; [ "$REPLAY" = 200 ] || fail=1

code=$(curl -s -o /dev/null -w '%{http_code}' "$BASE/api/v1/public/bench-a/manage/$TOKEN")
step "manage by token" "$code"; [ "$code" = 200 ] || fail=1

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/api/v1/public/bench-a/manage/$TOKEN/cancel")
step "cancel by token" "$code"; [ "$code" = 200 ] || fail=1

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST "$BASE/api/v1/public/bench-a/manage/$TOKEN/cancel")
step "cancel again (idempotent, expect 200)" "$code"; [ "$code" = 200 ] || fail=1

code=$(curl -s -o /dev/null -w '%{http_code}' -X POST -H 'Content-Type: application/json' -d '{"start":"2027-05-11T12:00:00Z"}' \
  "$BASE/api/v1/public/bench-a/manage/forged-token/reschedule")
step "forged token reschedule (expect 404)" "$code"; [ "$code" = 404 ] || fail=1

rm -f "$JAR"
if [ "$fail" -ne 0 ]; then echo 'SMOKE FAILED'; exit 1; fi
echo 'SMOKE OK'
