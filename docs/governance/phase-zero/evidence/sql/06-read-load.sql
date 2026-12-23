-- Availability read-path load test: seed a year of fictional occupancy,
-- then measure a free-gap query for one provider-day.

INSERT INTO poc.occupancy(provider_id, during, kind)
SELECT p, tstzrange(ts, ts + interval '1 hour', '[)'), 'booking'
FROM generate_series(1, 50) AS p
CROSS JOIN generate_series(0, 364) AS d
CROSS JOIN generate_series(0, 3) AS s
CROSS JOIN LATERAL (
  SELECT (TIMESTAMP '2026-01-01 09:00' + (d || ' days')::interval + (s * 2 || ' hours')::interval)
         AT TIME ZONE 'America/Sao_Paulo' AS ts
) x;

SELECT count(*) AS seeded_rows FROM poc.occupancy;

\echo '=== L1: EXPLAIN ANALYZE - free gaps for provider 7 on 2026-06-15 ==='
EXPLAIN (ANALYZE, BUFFERS, TIMING OFF)
WITH day AS (
  SELECT tstzrange(
           TIMESTAMP '2026-06-15 00:00' AT TIME ZONE 'America/Sao_Paulo',
           TIMESTAMP '2026-06-16 00:00' AT TIME ZONE 'America/Sao_Paulo', '[)') AS r
), busy AS (
  SELECT range_agg(during) AS b
    FROM poc.occupancy
   WHERE provider_id = 7
     AND released_at IS NULL
     AND during && (SELECT r FROM day)
)
SELECT unnest(multirange_minus((SELECT r::tstzmultirange FROM day), COALESCE((SELECT b FROM busy), '{}'::tstzmultirange))) AS free_chunk;

\echo '=== L2: same query result rows ==='
WITH day AS (
  SELECT tstzrange(
           TIMESTAMP '2026-06-15 00:00' AT TIME ZONE 'America/Sao_Paulo',
           TIMESTAMP '2026-06-16 00:00' AT TIME ZONE 'America/Sao_Paulo', '[)') AS r
), busy AS (
  SELECT range_agg(during) AS b
    FROM poc.occupancy
   WHERE provider_id = 7
     AND released_at IS NULL
     AND during && (SELECT r FROM day)
)
SELECT unnest(multirange_minus((SELECT r::tstzmultirange FROM day), COALESCE((SELECT b FROM busy), '{}'::tstzmultirange))) AS free_chunk;
