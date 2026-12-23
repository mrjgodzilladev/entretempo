#!/usr/bin/env bash
# AH-GOV-001 concurrency benchmark driver (SQL layer, PostgreSQL real).
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LOGS="$HERE/../logs"
RAW="$LOGS/raw"
mkdir -p "$RAW"
C="${POC_CONTAINER:-ah-gov001-pg}"
DB="ahgov"
PSQL=(podman exec -i "$C" psql -U postgres -d "$DB" -X -q)
PGB=(podman exec "$C" pgbench -U postgres -d "$DB" -n)
REPS="${REPS:-3}"
SAMPLES="${SAMPLES:-300}"
SUM="$LOGS/bench-summary.tsv"
SAMPLER_PID=""

reset_all() {
  "${PSQL[@]}" -c "TRUNCATE lab.occupancy, lab.booking, lab.idem, lab.outbox, lab.send_log, lab.results RESTART IDENTITY;" >/dev/null
}

dbstat() {
  "${PSQL[@]}" -Atc "SELECT xact_commit||' '||xact_rollback||' '||deadlocks||' '||blks_read||' '||blks_hit||' '||temp_bytes FROM pg_stat_database WHERE datname='$DB';" | tr -d '\n'
}
logcount() { podman logs "$C" 2>&1 | grep -c "$1" || true; }

jget() { python3 -c "import json,sys; d=json.loads(sys.argv[1]).get('all',{}); v=d.get(sys.argv[2]); print('' if v is None else v)" "$1" "$2"; }

start_sampler() {
  local name="$1" flag="$RAW/$1.sampling"
  : > "$RAW/$name.stats.txt"
  touch "$flag"
  ( while [ -f "$flag" ]; do podman stats --no-stream --format '{{.CPUPerc}} {{.MemUsage}}' "$C" >> "$RAW/$name.stats.txt" 2>/dev/null; sleep 0.5; done ) &
  SAMPLER_PID=$!
}
stop_sampler() {
  local name="$1"
  rm -f "$RAW/$name.sampling"
  wait "$SAMPLER_PID" 2>/dev/null || true
}

# run_one <name> <clients> <jobs> <txs> <sample 0|1> [pgbench args...]
run_one() {
  local name="$1" clients="$2" jobs="$3" txs="$4" sample="$5"; shift 5
  local b a
  b="$(dbstat)"
  local b_lt b_st; b_lt=$(logcount 'lock timeout'); b_st=$(logcount 'statement timeout')
  podman exec "$C" sh -c "rm -rf /tmp/pglog/$name; mkdir -p /tmp/pglog/$name"
  [ "$sample" = 1 ] && start_sampler "$name"
  "${PGB[@]}" -c "$clients" -j "$jobs" -t "$txs" -l --log-prefix="/tmp/pglog/$name/x" "$@" > "$RAW/$name.pgbench.txt" 2>&1
  [ "$sample" = 1 ] && stop_sampler "$name"
  a="$(dbstat)"
  local a_lt a_st; a_lt=$(logcount 'lock timeout'); a_st=$(logcount 'statement timeout')
  podman exec "$C" sh -c "cat /tmp/pglog/$name/x.* 2>/dev/null" > "$RAW/$name.pgbench.log"
  local stats; stats=$(python3 "$HERE/parse_pgbench.py" "$RAW/$name.pgbench.log")
  echo "$stats" > "$RAW/$name.stats.json"

  local completed failed tps
  completed=$(sed -n 's/^number of transactions actually processed: \([0-9]*\).*/\1/p' "$RAW/$name.pgbench.txt" | head -1)
  failed=$(sed -n 's/^number of failed transactions: \([0-9]*\).*/\1/p' "$RAW/$name.pgbench.txt" | head -1)
  tps=$(sed -n 's/^tps = \([0-9.]*\).*/\1/p' "$RAW/$name.pgbench.txt" | head -1)
  local outcomes
  outcomes=$("${PSQL[@]}" -Atc "SELECT outcome||'='||count(*) FROM lab.results WHERE run='$name' GROUP BY outcome ORDER BY outcome;" | paste -sd, -)

  read -r a_commit a_roll a_dead a_br a_bh a_tb <<< "$a"
  read -r b_commit b_roll b_dead b_br b_bh b_tb <<< "$b"

  printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n' \
    "$name" "$clients" "${completed:-0}" "${failed:-0}" "${tps:-}" \
    "$(jget "$stats" p50_ms)" "$(jget "$stats" p95_ms)" "$(jget "$stats" p99_ms)" "$(jget "$stats" max_ms)" \
    "${outcomes:-none}" "$((a_dead - b_dead))" "$((a_lt - b_lt))" "$((a_st - b_st))" \
    "$((a_commit - b_commit))" "$((a_roll - b_roll))" "$((a_bh - b_bh))" "$((a_br - b_br))" "$((a_tb - b_tb))" >> "$SUM"
}

init_summary() {
  printf 'run\tclients\tcompleted\tfailed\ttps\tp50_ms\tp95_ms\tp99_ms\tmax_ms\toutcomes\tdeadlocks\tlock_timeouts\tstmt_timeouts\txact_commit\txact_rollback\tblks_hit\tblks_read\ttemp_bytes\n' > "$SUM"
}

# ---------------------------------------------------------------- scenarios
bench_same() {
  local load t r name
  for load in 1 10 25 50 100; do
    t=$(( (SAMPLES + load - 1) / load ))
    for r in $(seq 1 "$REPS"); do
      reset_all
      name="same-${load}-r${r}"
      local jobs=$(( load < 8 ? load : 8 ))
      run_one "$name" "$load" "$jobs" "$t" "$([ "$name" = "same-100-r1" ] && echo 1 || echo 0)" \
        -D "scenario='$name'" -f /tmp/pg/book-same.sql
    done
  done
}

bench_providers() {
  local r name
  for r in $(seq 1 "$REPS"); do
    reset_all
    name="providers-100-r${r}"
    run_one "$name" 100 8 3 0 -D "scenario='$name'" -f /tmp/pg/book-providers.sql
  done
}

bench_org() {
  local r name
  for r in $(seq 1 "$REPS"); do
    reset_all
    name="orgs-100-r${r}"
    run_one "$name" 100 8 3 0 -D "scenario='$name'" -f /tmp/pg/book-org.sql
  done
}

seed_transfer() {
  reset_all
  "${PSQL[@]}" -c "
    INSERT INTO lab.booking(organization_id, provider_id, during)
    SELECT 1,
           CASE WHEN g <= 25 THEN 1 ELSE 2 END,
           tstzrange(
             (TIMESTAMP '2026-08-01 09:00' + ((g-1) || ' days')::interval
               + CASE WHEN g <= 25 THEN interval '0' ELSE interval '6 hours' END) AT TIME ZONE 'America/Sao_Paulo',
             (TIMESTAMP '2026-08-01 10:00' + ((g-1) || ' days')::interval
               + CASE WHEN g <= 25 THEN interval '0' ELSE interval '6 hours' END) AT TIME ZONE 'America/Sao_Paulo',
             '[)')
    FROM generate_series(1,50) g;
    INSERT INTO lab.occupancy(organization_id, provider_id, during, kind, booking_id)
    SELECT organization_id, provider_id, during, 'booking', id FROM lab.booking;" >/dev/null
}

bench_transfer() {
  local r name
  for r in $(seq 1 "$REPS"); do
    seed_transfer
    name="transfer-50-r${r}"
    run_one "$name" 50 8 1 0 -D "scenario='$name'" -f /tmp/pg/transfer.sql
  done
}

bench_book_block() {
  local r name
  for r in $(seq 1 "$REPS"); do
    reset_all
    name="book-block-50-r${r}"
    run_one "$name" 50 8 1 0 -D "scenario='$name'" \
      -f /tmp/pg/book-same.sql@25 -f /tmp/pg/block-same.sql@25
  done
}

seed_single() {
  reset_all
  "${PSQL[@]}" -c "
    INSERT INTO lab.booking(organization_id, provider_id, during)
    VALUES (1, 1, tstzrange(TIMESTAMPTZ '2026-09-02 09:00-03', TIMESTAMPTZ '2026-09-02 10:00-03', '[)'));
    INSERT INTO lab.occupancy(organization_id, provider_id, during, kind, booking_id)
    SELECT 1, 1, during, 'booking', id FROM lab.booking;" >/dev/null
}

seed_many() {
  reset_all
  "${PSQL[@]}" -c "
    INSERT INTO lab.booking(organization_id, provider_id, during)
    SELECT 1, 1, tstzrange(
      (TIMESTAMP '2026-09-03 08:00' + ((g-1) * interval '30 minutes')) AT TIME ZONE 'America/Sao_Paulo',
      (TIMESTAMP '2026-09-03 08:30' + ((g-1) * interval '30 minutes')) AT TIME ZONE 'America/Sao_Paulo', '[)')
    FROM generate_series(1,50) g;
    INSERT INTO lab.occupancy(organization_id, provider_id, during, kind, booking_id)
    SELECT organization_id, provider_id, during, 'booking', id FROM lab.booking;" >/dev/null
}

bench_cancel() {
  local r name
  for r in $(seq 1 "$REPS"); do
    seed_single
    name="cancel-same-50-r${r}"
    run_one "$name" 50 8 1 0 -D "scenario='$name'" -f /tmp/pg/cancel-same.sql
  done
  for r in $(seq 1 "$REPS"); do
    seed_many
    name="cancel-distinct-50-r${r}"
    run_one "$name" 50 8 1 0 -D "scenario='$name'" -f /tmp/pg/cancel-distinct.sql
  done
}

bench_resched() {
  local r name
  for r in $(seq 1 "$REPS"); do
    seed_many
    name="resched-same-target-50-r${r}"
    run_one "$name" 50 8 1 0 -D "scenario='$name'" -f /tmp/pg/resched-same-target.sql
  done
  for r in $(seq 1 "$REPS"); do
    seed_many
    name="resched-distinct-50-r${r}"
    run_one "$name" 50 8 1 0 -D "scenario='$name'" -f /tmp/pg/resched-distinct.sql
  done
}

bench_idem() {
  local r name
  for r in $(seq 1 "$REPS"); do
    reset_all
    name="idem-100-r${r}"
    run_one "$name" 100 8 3 0 -D "scenario='$name'" -f /tmp/pg/idem-load.sql
  done
}

bench_fail_recover() {
  local r name
  for r in $(seq 1 "$REPS"); do
    reset_all
    name="fail-mid-100-r${r}"
    run_one "$name" 100 8 1 0 -D "scenario='$name'" -f /tmp/pg/fail-mid.sql
    "${PSQL[@]}" -c "SELECT lab.check('$name','no-partial-rows', (SELECT count(*) FROM lab.occupancy)=0, (SELECT count(*)::text FROM lab.occupancy));" >/dev/null
    name="recover-100-r${r}"
    run_one "$name" 100 8 1 0 -D "scenario='$name'" -f /tmp/pg/recover.sql
  done
}

bench_naive() {
  reset_all
  run_one "naive-100-r1" 100 8 1 0 -D "scenario='naive-100-r1'" -f /tmp/pg/book-naive.sql
}

# global op racing common bookings: global process starts first
collect_log() {
  local name="$1"
  podman exec "$C" sh -c "cat /tmp/pglog/$name/x.* 2>/dev/null" > "$RAW/$name.pgbench.log"
  python3 "$HERE/parse_pgbench.py" "$RAW/$name.pgbench.log" > "$RAW/$name.stats.json"
  local outcomes
  outcomes=$("${PSQL[@]}" -Atc "SELECT outcome||'='||count(*) FROM lab.results WHERE run='$name' GROUP BY outcome ORDER BY outcome;" | paste -sd, -)
  echo "$outcomes" > "$RAW/$name.outcomes.txt"
}

bench_global() {
  local r name
  for r in $(seq 1 "$REPS"); do
    reset_all
    name="global-race-$r"
    podman exec "$C" sh -c "rm -rf /tmp/pglog/${name}-global /tmp/pglog/${name}-book; mkdir -p /tmp/pglog/${name}-global /tmp/pglog/${name}-book"
    "${PGB[@]}" -c 1 -j 1 -t 1 -l --log-prefix="/tmp/pglog/${name}-global/x" \
      -D "scenario='${name}-global'" -f /tmp/pg/global-block.sql > "$RAW/${name}-global.pgbench.txt" 2>&1 &
    local gp=$!
    sleep 0.3
    "${PGB[@]}" -c 50 -j 8 -t 4 -l --log-prefix="/tmp/pglog/${name}-book/x" \
      -D "scenario='${name}-book'" -f /tmp/pg/book-global.sql > "$RAW/${name}-book.pgbench.txt" 2>&1
    wait "$gp"
    collect_log "${name}-global"
    collect_log "${name}-book"
    {
      echo "--- $name ---"
      echo "global: $(cat "$RAW/${name}-global.outcomes.txt")"
      echo "book:   $(cat "$RAW/${name}-book.outcomes.txt")"
      echo "global stats: $(cat "$RAW/${name}-global.stats.json")"
      echo "book stats:   $(cat "$RAW/${name}-book.stats.json")"
    } | tee -a "$LOGS/global-race.log" >/dev/null
  done
}

case "${1:-main}" in
  init) init_summary ;;
  same) bench_same ;;
  providers) bench_providers ;;
  org) bench_org ;;
  transfer) bench_transfer ;;
  book-block) bench_book_block ;;
  cancel) bench_cancel ;;
  resched) bench_resched ;;
  idem) bench_idem ;;
  fail) bench_fail_recover ;;
  global) bench_global ;;
  naive) bench_naive ;;
  main)
    init_summary
    bench_same
    bench_providers
    bench_org
    bench_transfer
    bench_book_block
    bench_cancel
    bench_resched
    bench_idem
    bench_fail_recover
    ;;
  *) echo "usage: $0 [init|same|providers|org|transfer|book-block|cancel|resched|idem|fail|global|naive|main]" >&2; exit 2 ;;
esac
