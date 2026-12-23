#!/usr/bin/env bash
# AH-GOV-003 HTTP smoke test. Requires a running server and a bootstrapped org.
# Usage: BASE=http://127.0.0.1:18080 ADMIN_EMAIL=... ADMIN_PASSWORD=... ./http-smoke-ah3.sh
set -euo pipefail

BASE="${BASE:-http://127.0.0.1:18080}"
ADMIN_EMAIL="${ADMIN_EMAIL:-admin@example.test}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-uma-senha-longa-123}"
SLUG="${SLUG:-demo}"

TMP="$(mktemp -d)"
JAR="$TMP/cookies"
BODY_FILE="$TMP/body"
trap 'rm -rf "$TMP"' EXIT

STATUS=""
BODY=""
PASS=0
FAIL=0

req() { # method path [json] [idempotency-key]
  local method="$1" path="$2" data="${3:-}" idem="${4:-}"
  local args=(-sS -o "$BODY_FILE" -w '%{http_code}' -c "$JAR" -b "$JAR" -X "$method" "$BASE$path")
  if [ -n "$data" ]; then args+=(-H 'Content-Type: application/json' -d "$data"); fi
  if [ -n "$idem" ]; then args+=(-H "Idempotency-Key: $idem"); fi
  if [ "$method" != "GET" ] && [ -n "${CSRF:-}" ]; then args+=(-H "X-CSRF-Token: $CSRF"); fi
  STATUS="$(curl "${args[@]}")"
  BODY="$(cat "$BODY_FILE")"
}

check() { # name expected actual
  local name="$1" want="$2" got="$3"
  if [ "$want" = "$got" ]; then
    echo "PASS $name ($got)"
    PASS=$((PASS + 1))
  else
    echo "FAIL $name expected=$want actual=$got body=$BODY"
    FAIL=$((FAIL + 1))
  fi
}

echo "# AH-GOV-003 HTTP smoke against $BASE"

req POST /api/v1/auth/login "{\"email\":\"$ADMIN_EMAIL\",\"password\":\"$ADMIN_PASSWORD\"}"
check login 200 "$STATUS"
CSRF="$(awk '$6 == "ah_csrf" {print $7}' "$JAR")"
[ -n "$CSRF" ] || { echo "FAIL csrf cookie missing"; exit 1; }

req POST /api/v1/admin/professionals '{"display_name":"Ana Smoke","timezone":"America/Sao_Paulo"}'
check create-professional 201 "$STATUS"
PROVIDER_ID="$(jq -r .id <<<"$BODY")"

req POST /api/v1/admin/services '{"name":"Consulta Smoke","duration_minutes":30,"buffer_before_minutes":0,"buffer_after_minutes":10}'
check create-service 201 "$STATUS"
SERVICE_ID="$(jq -r .id <<<"$BODY")"

req POST /api/v1/admin/service-providers "{\"service_id\":$SERVICE_ID,\"provider_id\":$PROVIDER_ID}"
check assign-service-provider 204 "$STATUS"

# 2027-01-05 is a Tuesday (weekday 2).
req POST /api/v1/admin/availability-rules "{\"provider_id\":$PROVIDER_ID,\"weekday\":2,\"start_local\":\"09:00\",\"end_local\":\"12:00\"}"
check create-rule 201 "$STATUS"

req GET "/api/v1/public/$SLUG/services"
check public-services 200 "$STATUS"

req GET "/api/v1/public/$SLUG/providers?service_id=$SERVICE_ID"
check public-providers 200 "$STATUS"
check public-provider-hides-user-id true "$(jq 'all(.[]; has("user_id") | not)' <<<"$BODY")"

req GET "/api/v1/public/$SLUG/availability?service_id=$SERVICE_ID&provider_id=$PROVIDER_ID&from=2027-01-05&to=2027-01-05"
check public-availability 200 "$STATUS"
SLOT1="$(jq -r '.slots[0].start' <<<"$BODY")"
SLOT2="$(jq -r '.slots[-1].start' <<<"$BODY")"

BOOK="{\"service_id\":$SERVICE_ID,\"provider_id\":$PROVIDER_ID,\"start\":\"$SLOT1\",\"customer_name\":\"Cliente Smoke\",\"customer_email\":\"cliente@example.test\",\"notes\":\"smoke\"}"
req POST "/api/v1/public/$SLUG/bookings" "$BOOK" "smoke-book-1"
check create-booking 201 "$STATUS"
BOOKING_ID="$(jq -r .booking.id <<<"$BODY")"
TOKEN="$(jq -r .manage_token <<<"$BODY")"
[ "$TOKEN" != "null" ] && [ -n "$TOKEN" ] || { echo "FAIL manage token missing"; exit 1; }

req POST "/api/v1/public/$SLUG/bookings" "$BOOK" "smoke-book-1"
check idempotent-replay 200 "$STATUS"
check idempotent-replay-same-id "$BOOKING_ID" "$(jq -r .booking.id <<<"$BODY")"
check idempotent-replay-flag true "$(jq -r .replayed <<<"$BODY")"

req POST "/api/v1/public/$SLUG/bookings" "{\"service_id\":$SERVICE_ID,\"provider_id\":$PROVIDER_ID,\"start\":\"$SLOT1\",\"customer_name\":\"Outro Nome\",\"customer_email\":\"cliente@example.test\"}" "smoke-book-1"
check idempotency-divergent-payload 422 "$STATUS"
check idempotency-divergent-code idempotency_key_reuse "$(jq -r .error.code <<<"$BODY")"

req POST "/api/v1/public/$SLUG/bookings" "$BOOK" "smoke-book-2"
check double-booking-rejected 409 "$STATUS"
check double-booking-code booking_conflict "$(jq -r .error.code <<<"$BODY")"

req GET "/api/v1/public/$SLUG/manage/$TOKEN"
check manage-get 200 "$STATUS"
req GET "/api/v1/public/$SLUG/manage/$TOKEN/history"
check manage-history 200 "$STATUS"
check manage-history-has-confirmed true "$(jq 'any(.[]; .action == "booking.confirmed")' <<<"$BODY")"

req POST "/api/v1/public/$SLUG/manage/$TOKEN/reschedule" "{\"start\":\"$SLOT2\",\"reason\":\"smoke reschedule\"}" "smoke-resched-1"
check manage-reschedule 200 "$STATUS"
NEW_TOKEN="$(jq -r .manage_token <<<"$BODY")"
[ "$NEW_TOKEN" != "null" ] && [ -n "$NEW_TOKEN" ] || { echo "FAIL rotated token missing"; exit 1; }

req GET "/api/v1/public/$SLUG/manage/$TOKEN/history"
check old-token-invalid 404 "$STATUS"
req GET "/api/v1/public/$SLUG/manage/$NEW_TOKEN/history"
check new-token-history 200 "$STATUS"
check new-token-history-rescheduled true "$(jq 'any(.[]; .action == "booking.rescheduled")' <<<"$BODY")"

req GET "/api/v1/admin/bookings?from=2027-01-01T00:00:00Z&to=2027-02-01T00:00:00Z"
check admin-list-bookings 200 "$STATUS"
check admin-list-finds-booking "$BOOKING_ID" "$(jq -r --argjson id "$BOOKING_ID" '.[] | select(.id == $id) | .id' <<<"$BODY")"

req GET "/api/v1/admin/bookings/$BOOKING_ID"
check admin-get-booking 200 "$STATUS"
check admin-get-provider "$PROVIDER_ID" "$(jq -r .provider_id <<<"$BODY")"
req GET "/api/v1/admin/bookings/$BOOKING_ID/history"
check admin-history 200 "$STATUS"

req PATCH "/api/v1/admin/services/$SERVICE_ID" '{"duration_minutes":45}'
check update-service 200 "$STATUS"
check update-service-duration 45 "$(jq -r .duration_minutes <<<"$BODY")"
req PATCH "/api/v1/admin/professionals/$PROVIDER_ID" '{"timezone":"America/Sao_Paulo"}'
check update-professional 200 "$STATUS"
req GET /api/v1/auth/mfa
check mfa-status 200 "$STATUS"

req GET "/api/v1/public/$SLUG/manage/$NEW_TOKEN/booking.ics"
check manage-ics 200 "$STATUS"
check manage-ics-event true "$(grep -q 'BEGIN:VEVENT' <<<"$BODY" && echo true || echo false)"
check manage-ics-no-rrule false "$(grep -q 'RRULE' <<<"$BODY" && echo true || echo false)"

req GET /api/v1/admin/settings
check settings-get 200 "$STATUS"
req PATCH /api/v1/admin/settings '{"min_notice_minutes":60,"reschedule_limit":1}'
check settings-patch 200 "$STATUS"
check settings-min-notice 60 "$(jq -r .min_notice_minutes <<<"$BODY")"

req GET /api/v1/admin/diagnostics
check diagnostics 200 "$STATUS"

req GET "/api/v1/admin/customers?q=Cliente"
check customers-search 200 "$STATUS"
check customers-found true "$(jq 'length > 0' <<<"$BODY")"

req POST "/api/v1/public/$SLUG/manage/$NEW_TOKEN/cancel" '{"reason":"smoke cancel"}'
check manage-cancel 200 "$STATUS"
check manage-cancel-status cancelled "$(jq -r .status <<<"$BODY")"

req GET "/api/v1/public/$SLUG/manage/$NEW_TOKEN/booking.ics"
check ics-after-cancel 404 "$STATUS"

req POST "/api/v1/admin/bookings/$BOOKING_ID/complete" '{"reason":"smoke"}'
check complete-terminal-guard 409 "$STATUS"
check complete-terminal-code invalid_transition "$(jq -r .error.code <<<"$BODY")"

echo "# summary pass=$PASS fail=$FAIL"
[ "$FAIL" -eq 0 ]
