#!/usr/bin/env bash
# AH-GOV-002 HTTP benchmark harness (real Go server + PostgreSQL).
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT="$(cd "$HERE/../../../../.." && pwd)"
OUT="$HERE/../logs/http"
RAW="$OUT/raw"
mkdir -p "$RAW"
C=ah-gov002-pg
DB=ahbench
COOKIE="$(cat /tmp/bench-session)"
CSRF="$(cat /tmp/bench-csrf)"
REPS="${REPS:-3}"
LOADGEN="$ROOT/bin/loadgen"
PSQL=(podman exec -i "$C" psql -U ah_owner -d "$DB" -X -q)
SEED="$HERE/seed-bookings.sql"

reset_bookings() { "${PSQL[@]}" -v ON_ERROR_STOP=1 < "$SEED"; }

reqs_for() { local load=$1; local r=$(( 200 / load )); [ "$r" -lt 1 ] && r=1; echo "$r"; }

# run_case <scenario> <load> <extra loadgen args...>
run_case() {
  local scenario="$1" load="$2"; shift 2
  local reps="$REPS" reqs
  reqs=$(reqs_for "$load")
  for r in $(seq 1 "$reps"); do
    case "$scenario" in
      availability) : ;;
      *) reset_bookings ;;
    esac
    "$LOADGEN" -scenario "$scenario" -clients "$load" -requests "$reqs" \
      -org bench-a -org2 bench-b -provider 1 -provider2 6 -service 1 -service2 4 \
      -date 2027-01-05 -start 2027-01-05T12:00:00Z \
      -cookie "$COOKIE" -csrf "$CSRF" \
      -out "$RAW/${scenario}-${load}-r${r}.json" "$@"
  done
}

run_case availability 1
run_case availability 10
run_case availability 25
run_case availability 50
run_case availability 100
run_case book_same 1
run_case book_same 10
run_case book_same 25
run_case book_same 50
run_case book_same 100
run_case book_providers 100
run_case book_orgs 100
run_case book_vs_block 50 -end 2027-05-01T13:00:00Z
run_case cancel 50 -booking 1
run_case reschedule 50 -start 2027-03-01T17:00:00Z
run_case transfer 50
run_case idem 100 -start 2027-01-06T12:00:00Z

python3 "$HERE/aggregate_http.py" "$RAW" "$OUT/http-summary.tsv"
echo "HTTP summary: $OUT/http-summary.tsv"
