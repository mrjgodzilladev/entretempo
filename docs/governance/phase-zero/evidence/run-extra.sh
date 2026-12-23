#!/usr/bin/env bash
# Extra evidence: 10-client races and cancel-vs-reschedule interleavings.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LOGS="$HERE/logs"
C="${POC_CONTAINER:-ah-poc-pg}"
DB=ah
PSQL=(podman exec -i "$C" psql -U postgres -d "$DB" -X -q)
PGB=(podman exec "$C" pgbench -U postgres -d "$DB" -n)
: > "$LOGS/races-extra.log"

deadlocks() { podman logs "$C" 2>&1 | grep -c 'deadlock detected' || true; }

race() {
  local label="$1" clients="$2" script="$3" scenario="$4"
  "${PSQL[@]}" -c "TRUNCATE poc.occupancy, poc.results RESTART IDENTITY;" >/dev/null
  local before after
  before=$(deadlocks)
  if [ -n "$scenario" ]; then
    "${PGB[@]}" -c "$clients" -j 5 -t 1 -D "scenario='$scenario'" -f "/tmp/poc-sql/$script" >> "$LOGS/races-extra.log" 2>&1
  else
    "${PGB[@]}" -c "$clients" -j 5 -t 1 -f "/tmp/poc-sql/$script" >> "$LOGS/races-extra.log" 2>&1
  fi
  after=$(deadlocks)
  {
    echo "--- $label (clients=$clients) ---"
    echo "server-side deadlocks during run: $((after - before))"
    "${PSQL[@]}" -c "SELECT scenario, outcome, count(*) FROM poc.results GROUP BY 1,2 ORDER BY 1,2;"
    "${PSQL[@]}" -c "SELECT count(*) AS active_overlaps FROM poc.occupancy a JOIN poc.occupancy b ON a.id < b.id AND a.provider_id = b.provider_id AND a.during && b.during AND a.released_at IS NULL AND b.released_at IS NULL;"
  } | tee -a "$LOGS/races-extra.log" >/dev/null
}

race race-10 10 pg-race.sql race-10
race serialized-10 10 pg-race-serialized.sql serialized-10

# ---- cancel vs reschedule interleaving -------------------------------------
setup_race() {
  "${PSQL[@]}" -c "DROP TABLE IF EXISTS poc.race_booking; CREATE TABLE poc.race_booking(id int primary key, status text not null, occupancy_id bigint);" >/dev/null
  "${PSQL[@]}" -c "TRUNCATE poc.occupancy, poc.results RESTART IDENTITY; INSERT INTO poc.occupancy(provider_id, during, kind) VALUES (1, tstzrange(TIMESTAMPTZ '2026-09-01 09:00-03', TIMESTAMPTZ '2026-09-01 10:00-03'), 'booking'); INSERT INTO poc.race_booking VALUES (1, 'confirmed', 1);" >/dev/null
}

cancel_session() {
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    BEGIN;
    SELECT pg_advisory_xact_lock(4242, 1);
    SELECT id FROM poc.race_booking WHERE id = 1 FOR UPDATE;
    SELECT pg_sleep(3);
    UPDATE poc.race_booking SET status = 'cancelled' WHERE id = 1;
    UPDATE poc.occupancy SET released_at = now() WHERE id = 1;
    COMMIT;" >/dev/null 2>&1
}

reschedule_session() {
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    BEGIN;
    SELECT pg_advisory_xact_lock(4242, 1);
    DO \$\$
    DECLARE v_status text;
    BEGIN
      SELECT status INTO v_status FROM poc.race_booking WHERE id = 1 FOR UPDATE;
      IF v_status <> 'confirmed' THEN
        INSERT INTO poc.results(scenario, outcome) VALUES ('cancel-vs-reschedule', 'reschedule_rejected:' || v_status);
      ELSE
        UPDATE poc.occupancy SET during = tstzrange(TIMESTAMPTZ '2026-09-01 14:00-03', TIMESTAMPTZ '2026-09-01 15:00-03') WHERE id = 1;
        UPDATE poc.race_booking SET status = 'rescheduled' WHERE id = 1;
        INSERT INTO poc.results(scenario, outcome) VALUES ('cancel-vs-reschedule', 'rescheduled');
      END IF;
    END \$\$;
    COMMIT;" >/dev/null 2>&1
}

cancel_session_reverse() {
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    BEGIN;
    SELECT pg_advisory_xact_lock(4242, 1);
    SELECT id FROM poc.race_booking WHERE id = 1 FOR UPDATE;
    SELECT pg_sleep(3);
    DO \$\$
    DECLARE v_status text;
    BEGIN
      SELECT status INTO v_status FROM poc.race_booking WHERE id = 1 FOR UPDATE;
      IF v_status <> 'confirmed' THEN
        INSERT INTO poc.results(scenario, outcome) VALUES ('reschedule-vs-cancel', 'cancel_rejected:' || v_status);
      ELSE
        UPDATE poc.race_booking SET status = 'cancelled' WHERE id = 1;
        UPDATE poc.occupancy SET released_at = now() WHERE id = 1;
        INSERT INTO poc.results(scenario, outcome) VALUES ('reschedule-vs-cancel', 'cancelled');
      END IF;
    END \$\$;
    COMMIT;" >/dev/null 2>&1
}

reschedule_session_reverse() {
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c "
    BEGIN;
    SELECT pg_advisory_xact_lock(4242, 1);
    DO \$\$
    DECLARE v_status text;
    BEGIN
      SELECT status INTO v_status FROM poc.race_booking WHERE id = 1 FOR UPDATE;
      IF v_status <> 'confirmed' THEN
        INSERT INTO poc.results(scenario, outcome) VALUES ('reschedule-vs-cancel', 'reschedule_rejected:' || v_status);
      ELSE
        UPDATE poc.occupancy SET during = tstzrange(TIMESTAMPTZ '2026-09-01 14:00-03', TIMESTAMPTZ '2026-09-01 15:00-03') WHERE id = 1;
        UPDATE poc.race_booking SET status = 'rescheduled' WHERE id = 1;
        INSERT INTO poc.results(scenario, outcome) VALUES ('reschedule-vs-cancel', 'rescheduled');
      END IF;
    END \$\$;
    COMMIT;" >/dev/null 2>&1
}

# cancel holds the locks first
setup_race
cancel_session & sleep 0.5; reschedule_session; wait
{
  echo '--- interleaving 1: cancel starts first ---'
  "${PSQL[@]}" -c "SELECT scenario, outcome FROM poc.results ORDER BY id;"
  "${PSQL[@]}" -c "SELECT status FROM poc.race_booking;"
  "${PSQL[@]}" -c "SELECT released_at IS NOT NULL AS released, during FROM poc.occupancy;"
} | tee -a "$LOGS/races-extra.log" >/dev/null

# reschedule holds the locks first
setup_race
reschedule_session_reverse & sleep 0.5; cancel_session_reverse; wait
{
  echo '--- interleaving 2: reschedule starts first ---'
  "${PSQL[@]}" -c "SELECT scenario, outcome FROM poc.results ORDER BY id;"
  "${PSQL[@]}" -c "SELECT status FROM poc.race_booking;"
  "${PSQL[@]}" -c "SELECT released_at IS NOT NULL AS released, during FROM poc.occupancy;"
} | tee -a "$LOGS/races-extra.log" >/dev/null

echo "extra evidence -> $LOGS/races-extra.log"
