#!/usr/bin/env bash
# AH-GOV-001 lock edge cases: unsafe upgrade, safe exclusive, timeout/rollback/retry,
# connection interruption and recovery.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LOGS="$HERE/../logs"
C=ah-gov001-pg
DB=ahgov
PSQL=(podman exec -i "$C" psql -U postgres -d "$DB" -X -q)
LOG="$LOGS/04-lock-edge-cases.log"
: > "$LOG"

say() { echo "$@" | tee -a "$LOG"; }

say '=== L1: unsafe lock upgrade (shared -> exclusive) from two sessions ==='
{
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    BEGIN;
    SELECT pg_advisory_xact_lock_shared(1,0);
    SELECT pg_sleep(1);
    SELECT pg_advisory_xact_lock(1,0);
    SELECT pg_sleep(1);
    COMMIT;" 2>&1 | sed 's/^/A: /' &
  a=$!
  sleep 0.3
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    BEGIN;
    SELECT pg_advisory_xact_lock_shared(1,0);
    SELECT pg_sleep(1);
    SELECT pg_advisory_xact_lock(1,0);
    SELECT pg_sleep(1);
    COMMIT;" 2>&1 | sed 's/^/B: /'
  wait "$a"
} | tee -a "$LOG"
say 'L1 expected: at least one session aborts with deadlock detected.'
say ''

say '=== L2: safe protocol (exclusive from the start) ==='
{
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    BEGIN; SELECT pg_advisory_xact_lock(1,0); SELECT pg_sleep(0.5); COMMIT;" 2>&1 | sed 's/^/A: /' &
  a=$!
  sleep 0.1
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    BEGIN; SELECT pg_advisory_xact_lock(1,0); SELECT pg_sleep(0.2); COMMIT;" 2>&1 | sed 's/^/B: /'
  wait "$a"
} | tee -a "$LOG"
say 'L2 expected: both complete, serialized, no deadlock.'
say ''

say '=== L3: lock timeout, rollback and retry ==='
podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
  BEGIN; SELECT pg_advisory_xact_lock(1,5); SELECT pg_sleep(3); COMMIT;" >/dev/null 2>&1 &
holder=$!
sleep 0.3
{
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    SET lock_timeout='500ms';
    SELECT pg_advisory_xact_lock(1,5);" 2>&1 | sed 's/^/waiter: /'
} | tee -a "$LOG"
wait "$holder"
{
  podman exec "$C" psql -U postgres -d "$DB" -X -q -v ON_ERROR_STOP=1 -c "
    SET lock_timeout='500ms';
    SELECT pg_advisory_xact_lock(1,5);
    SELECT 'retry_acquired' AS retry;" 2>&1 | sed 's/^/retry: /'
} | tee -a "$LOG"
say ''

say '=== L4: connection interruption during a booking transaction ==='
"${PSQL[@]}" -c "TRUNCATE lab.occupancy, lab.booking, lab.results RESTART IDENTITY;" >/dev/null
podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
  BEGIN;
  SELECT lab.lock_org_shared(1);
  SELECT lab.lock_provider(1,1);
  INSERT INTO lab.occupancy(organization_id, provider_id, during, kind)
  VALUES (1,1,tstzrange(TIMESTAMPTZ '2026-10-05 09:00-03', TIMESTAMPTZ '2026-10-05 10:00-03','[)'),'block');
  SELECT pg_sleep(5);
  COMMIT;" >/dev/null 2>&1 &
victim=$!
sleep 1
{
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    SELECT pg_terminate_backend(pid) AS killed
      FROM pg_stat_activity
     WHERE query LIKE '%pg_sleep(5)%' AND pid <> pg_backend_pid();"
  wait "$victim" 2>/dev/null || true
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    SELECT count(*) AS partial_rows FROM lab.occupancy;
    SELECT lab.book('recovery', 1, 1, TIMESTAMPTZ '2026-10-05 09:00-03', TIMESTAMPTZ '2026-10-05 10:00-03') AS retry;
    SELECT count(*) AS final_rows FROM lab.occupancy;"
} > "$LOGS/l4.tmp" 2>&1
cat "$LOGS/l4.tmp" | tee -a "$LOG"

say ''
say '=== Summary ==='
{
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    SELECT scenario, outcome, count(*) FROM lab.results
     WHERE run IN ('recovery') GROUP BY 1,2 ORDER BY 1,2;"
} | tee -a "$LOG"
