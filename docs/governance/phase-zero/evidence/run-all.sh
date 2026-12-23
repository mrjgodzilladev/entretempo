#!/usr/bin/env bash
# AppointmentHub Phase Zero - reproducible POC runner.
# Requires: podman + local postgres:18-alpine image + running container named ah-poc-pg.
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SQL="$HERE/sql"
LOGS="$HERE/logs"
mkdir -p "$LOGS"
: > "$LOGS/summary.log"
for f in races idempotency outbox db-failure backup-restore; do : > "$LOGS/$f.log"; done

C="${POC_CONTAINER:-ah-poc-pg}"
DB="ah"
PSQL=(podman exec -i "$C" psql -U postgres -d "$DB" -X -q)
PGB=(podman exec "$C" pgbench -U postgres -d "$DB" -n)

say() { echo "$@" | tee -a "$LOGS/summary.log"; }
sql_cmd() { "${PSQL[@]}" -c "$1"; }
sql_run() {
  local f="$1"
  "${PSQL[@]}" < "$SQL/$f" > "$LOGS/${f%.sql}.log" 2>&1
  say "sql $f -> exit $?"
}

# --- environment record -----------------------------------------------------
{
  echo "# Environment record"
  date -u
  uname -a
  podman --version
  podman image inspect docker.io/library/postgres:18-alpine --format 'image digest: {{.Digest}} created: {{.Created}}' 2>/dev/null
  podman exec "$C" psql -U postgres -d "$DB" -Atc "select version(); show max_connections; select current_setting('TimeZone');"
  echo "host cpus: $(nproc)"
} > "$LOGS/environment.log" 2>&1
say "environment recorded -> $LOGS/environment.log"

# --- SQL files available inside the container -------------------------------
podman exec "$C" mkdir -p /tmp/poc-sql
podman cp "$SQL/." "$C:/tmp/poc-sql" >/dev/null

# --- schema and feature tables ---------------------------------------------
sql_run 01-schema.sql
sql_run 02-idem-outbox.sql
sql_run 03-rls-tokens.sql
sql_run 04-temporal.sql
sql_run 05-ops.sql

# --- concurrency races (pgbench) -------------------------------------------
race() {
  local label="$1" clients="$2" jobs="$3"; shift 3
  sql_cmd "TRUNCATE poc.occupancy, poc.results RESTART IDENTITY;" >/dev/null
  local before after
  before=$(podman logs "$C" 2>&1 | grep -c 'deadlock detected' || true)
  "${PGB[@]}" -c "$clients" -j "$jobs" -t 1 "$@" >> "$LOGS/races.log" 2>&1
  after=$(podman logs "$C" 2>&1 | grep -c 'deadlock detected' || true)
  {
    echo "--- $label (clients=$clients) ---"
    echo "server-side deadlocks during run: $((after - before))"
    sql_cmd "SELECT scenario, outcome, count(*) FROM poc.results GROUP BY 1,2 ORDER BY 1,2;"
    sql_cmd "SELECT count(*) AS active_overlaps FROM poc.occupancy a JOIN poc.occupancy b ON a.id < b.id AND a.provider_id = b.provider_id AND a.during && b.during AND a.released_at IS NULL AND b.released_at IS NULL;"
  } | tee -a "$LOGS/races.log" >> /dev/null
}
race race-32        32  8  -D "scenario='race-32'"  -f /tmp/poc-sql/pg-race.sql
race race-50        50 10  -D "scenario='race-50'"  -f /tmp/poc-sql/pg-race.sql
race race-100      100 10  -D "scenario='race-100'" -f /tmp/poc-sql/pg-race.sql
race race-providers 32  8  -f /tmp/poc-sql/pg-providers.sql
race race-block     32  8  -f /tmp/poc-sql/pg-book.sql -f /tmp/poc-sql/pg-block.sql
race serialized-32  32  8  -D "scenario='serialized-32'"  -f /tmp/poc-sql/pg-race-serialized.sql
race serialized-50  50 10  -D "scenario='serialized-50'"  -f /tmp/poc-sql/pg-race-serialized.sql
race serialized-100 100 10 -D "scenario='serialized-100'" -f /tmp/poc-sql/pg-race-serialized.sql
say "races done -> $LOGS/races.log"

# --- idempotency ------------------------------------------------------------
idem_prepare() { sql_cmd "TRUNCATE poc.occupancy, poc.results, poc.idem_keys RESTART IDENTITY;" >/dev/null; }
idem_run() {
  local label="$1" clients="$2" key="$3" hash="$4"
  "${PGB[@]}" -c "$clients" -j 8 -t 1 -D "scenario='$label'" -D "key='$key'" -D "hash='$hash'" \
    -f /tmp/poc-sql/pg-idem.sql >> "$LOGS/idempotency.log" 2>&1
  {
    echo "--- $label ---"
    sql_cmd "SELECT scenario, outcome, count(*), min(detail) AS sample_booking FROM poc.results GROUP BY 1,2 ORDER BY 2;"
  } | tee -a "$LOGS/idempotency.log" >> /dev/null
}
idem_prepare
sql_cmd "SELECT poc.book_idempotent('idem-seed', 'K1', 'h1', 1, TIMESTAMPTZ '2026-03-12 09:00-03', TIMESTAMPTZ '2026-03-12 10:00-03');" >/dev/null
idem_run idem-replay-32 32 K1 h1
idem_prepare
idem_run idem-race-32 32 K2 h1
idem_run idem-reuse-different-payload 1 K2 h2
say "idempotency done -> $LOGS/idempotency.log"

# --- outbox ----------------------------------------------------------------
{
  sql_cmd "TRUNCATE poc.outbox, poc.outbox_send_log RESTART IDENTITY;" >/dev/null
  sql_cmd "INSERT INTO poc.outbox(dedupe_key, booking_ref, kind, payload) SELECT 'k-'||g, g, 'confirmation', jsonb_build_object('n', g) FROM generate_series(1,32) g;" >/dev/null
  "${PGB[@]}" -c 32 -j 8 -t 1 -f /tmp/poc-sql/pg-outbox-send.sql
  echo "--- 32 workers vs 32 pending messages ---"
  sql_cmd "SELECT count(*) AS sent FROM poc.outbox WHERE status='sent';"
  sql_cmd "SELECT count(*) AS exactly_once_send_log FROM poc.outbox_send_log;"

  echo "--- SMTP unavailable: retries with backoff, booking unaffected ---"
  sql_cmd "TRUNCATE poc.outbox, poc.outbox_send_log RESTART IDENTITY;" >/dev/null
  sql_cmd "INSERT INTO poc.occupancy(provider_id, during, kind) VALUES (9, tstzrange(TIMESTAMPTZ '2026-08-01 09:00-03', TIMESTAMPTZ '2026-08-01 10:00-03'), 'booking');" >/dev/null
  sql_cmd "INSERT INTO poc.outbox(dedupe_key, booking_ref, kind, payload) VALUES ('confirm-1', 1, 'confirmation', '{}');" >/dev/null
  for i in 1 2 3; do
    "${PGB[@]}" -c 1 -t 1 -f /tmp/poc-sql/pg-outbox-fail.sql
    # simulate the backoff window elapsing between attempts
    sql_cmd "UPDATE poc.outbox SET next_attempt_at = now();" >/dev/null
  done
  sql_cmd "SELECT status, attempts, last_error, sent_at FROM poc.outbox;"
  sql_cmd "SELECT count(*) AS booking_still_confirmed FROM poc.occupancy WHERE provider_id=9;"

  echo "--- recovery: failed message retried and sent ---"
  sql_cmd "UPDATE poc.outbox SET status='pending', next_attempt_at=now() WHERE status='failed';" >/dev/null
  "${PGB[@]}" -c 1 -t 1 -f /tmp/poc-sql/pg-outbox-send.sql
  sql_cmd "SELECT status, attempts, sent_at IS NOT NULL AS sent FROM poc.outbox;"

  echo "--- dedupe key uniqueness ---"
  sql_cmd "DO \$\$ BEGIN
             BEGIN
               INSERT INTO poc.outbox(dedupe_key, booking_ref, kind, payload) VALUES ('confirm-1', 1, 'confirmation', '{}');
               RAISE NOTICE 'duplicate accepted (BAD)';
             EXCEPTION WHEN unique_violation THEN
               RAISE NOTICE 'duplicate dedupe_key rejected';
             END;
           END \$\$;"
  sql_cmd "SELECT count(*) AS outbox_rows FROM poc.outbox;"
} > "$LOGS/outbox.log" 2>&1
say "outbox done -> $LOGS/outbox.log"

# --- sequential scenarios ---------------------------------------------------
sql_run 07-scenarios.sql

# --- database failure during confirmation, then retry after timeout --------
{
  sql_cmd "TRUNCATE poc.occupancy, poc.idem_keys RESTART IDENTITY;" >/dev/null
  podman exec "$C" psql -U postgres -d "$DB" -X -q -c \
    "BEGIN; INSERT INTO poc.occupancy(provider_id, during, kind) VALUES (1, tstzrange(TIMESTAMPTZ '2026-07-01 09:00-03', TIMESTAMPTZ '2026-07-01 10:00-03'), 'booking'); SELECT pg_sleep(5); COMMIT;" \
    > "$LOGS/db-failure-session.log" 2>&1 &
  local_pid=$!
  sleep 1
  sql_cmd "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE query LIKE '%pg_sleep(5)%' AND pid <> pg_backend_pid();"
  wait "$local_pid"
  echo "--- after killed connection ---"
  sql_cmd "SELECT count(*) AS partial_booking_rows FROM poc.occupancy;"
  echo "--- retry after timeout, same idempotency key ---"
  sql_cmd "SELECT poc.book_idempotent('retry-after-timeout', 'K-timeout', 'h1', 1, TIMESTAMPTZ '2026-07-01 09:00-03', TIMESTAMPTZ '2026-07-01 10:00-03');"
  sql_cmd "SELECT poc.book_idempotent('retry-after-timeout-replay', 'K-timeout', 'h1', 1, TIMESTAMPTZ '2026-07-01 09:00-03', TIMESTAMPTZ '2026-07-01 10:00-03');"
  sql_cmd "SELECT count(*) AS final_booking_rows FROM poc.occupancy;"
} > "$LOGS/db-failure.log" 2>&1
say "db failure/retry done -> $LOGS/db-failure.log"

# --- availability read load -------------------------------------------------
sql_cmd "TRUNCATE poc.occupancy RESTART IDENTITY;" >/dev/null
sql_run 06-read-load.sql

# --- backup / restore -------------------------------------------------------
{
  podman exec "$C" pg_dump -U postgres -d "$DB" -Fc -f /tmp/ah-poc.dump
  podman exec "$C" dropdb -U postgres --if-exists ah_restore
  podman exec "$C" createdb -U postgres ah_restore
  podman exec "$C" pg_restore -U postgres -d ah_restore --no-owner /tmp/ah-poc.dump
  Q="SELECT count(*) || ':' || md5(coalesce(string_agg(id || ':' || provider_id || ':' || during::text || ':' || coalesce(released_at::text,''), '|' ORDER BY id), '')) FROM poc.occupancy;"
  echo "source:  $(podman exec "$C" psql -U postgres -d "$DB" -Atc "$Q")"
  echo "restore: $(podman exec "$C" psql -U postgres -d ah_restore -Atc "$Q")"
} > "$LOGS/backup-restore.log" 2>&1
say "backup/restore done -> $LOGS/backup-restore.log"

# --- summary ----------------------------------------------------------------
{
  echo "=== CHECKS IN RESULTS TABLE ==="
  sql_cmd "SELECT scenario, outcome, detail FROM poc.results WHERE outcome IN ('pass','fail','unexpected_success') ORDER BY id;"
  echo "=== FAIL COUNT ==="
  sql_cmd "SELECT count(*) FILTER (WHERE outcome='fail') AS fail, count(*) FILTER (WHERE outcome='unexpected_success') AS unexpected FROM poc.results;"
} | tee -a "$LOGS/summary.log"

echo
echo "All logs under: $LOGS"
