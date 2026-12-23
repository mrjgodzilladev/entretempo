-- AH-GOV-001 temporal policy checks (SQL layer)
\echo '=== T1: seasonal vs non-seasonal zones (January vs July offsets) ==='
SELECT zone AS timezone,
       ((TIMESTAMPTZ '2026-01-15 12:00+00' AT TIME ZONE zone) - (TIMESTAMPTZ '2026-01-15 12:00+00' AT TIME ZONE 'UTC')) AS jan_offset,
       ((TIMESTAMPTZ '2026-07-15 12:00+00' AT TIME ZONE zone) - (TIMESTAMPTZ '2026-07-15 12:00+00' AT TIME ZONE 'UTC')) AS jul_offset,
       ((TIMESTAMPTZ '2026-01-15 12:00+00' AT TIME ZONE zone) - (TIMESTAMPTZ '2026-01-15 12:00+00' AT TIME ZONE 'UTC'))
       <> ((TIMESTAMPTZ '2026-07-15 12:00+00' AT TIME ZONE zone) - (TIMESTAMPTZ '2026-07-15 12:00+00' AT TIME ZONE 'UTC')) AS seasonal
FROM unnest(ARRAY[
  'America/Sao_Paulo', 'Europe/Lisbon', 'America/New_York',
  'Asia/Kathmandu', 'Australia/Eucla', 'America/St_Johns'
]) zone;

\echo '=== T2: gap / fold / fractional-offset wall times ==='
WITH cases(label, wall, zone) AS (VALUES
  ('NY gap (inexistente)',      TIMESTAMP '2026-03-08 02:30', 'America/New_York'),
  ('NY fold (ambíguo)',         TIMESTAMP '2026-11-01 01:30', 'America/New_York'),
  ('Lisboa gap (inexistente)',   TIMESTAMP '2026-03-29 01:30', 'Europe/Lisbon'),
  ('Lisboa fold (ambíguo)',      TIMESTAMP '2026-10-25 01:30', 'Europe/Lisbon'),
  ('São Paulo (sem DST)',       TIMESTAMP '2026-03-08 02:30', 'America/Sao_Paulo'),
  ('Kathmandu +05:45',          TIMESTAMP '2026-03-08 02:30', 'Asia/Kathmandu'),
  ('Eucla +08:45',              TIMESTAMP '2026-03-08 02:30', 'Australia/Eucla'),
  ('St. John''s -02:30/-03:30', TIMESTAMP '2026-03-08 02:30', 'America/St_Johns')
)
SELECT label, zone,
       wall AT TIME ZONE zone AS pg_instant,
       (wall AT TIME ZONE zone) AT TIME ZONE zone AS pg_roundtrip,
       ((wall AT TIME ZONE zone) AT TIME ZONE zone) = wall AS roundtrip_equal
FROM cases;

\echo '=== T3: UTC -> local -> UTC round-trip property (every hour of 2026) ==='
WITH zones(zone) AS (VALUES
  ('America/Sao_Paulo'), ('Europe/Lisbon'), ('America/New_York'),
  ('Asia/Kathmandu'), ('Australia/Eucla'), ('America/St_Johns')
), instants(ts) AS (
  SELECT TIMESTAMPTZ '2026-01-01 00:00:00+00' + (g || ' hours')::interval
  FROM generate_series(0, 365*24 - 1) g
)
SELECT zone, count(*) AS checked,
       count(*) FILTER (WHERE ((ts AT TIME ZONE zone) AT TIME ZONE zone) <> ts) AS mismatches
FROM zones, instants
GROUP BY zone ORDER BY zone;

\echo '=== T4: half-open adjacency ==='
SELECT tstzrange(TIMESTAMPTZ '2026-06-01 09:00-03', TIMESTAMPTZ '2026-06-01 10:00-03', '[)')
       && tstzrange(TIMESTAMPTZ '2026-06-01 10:00-03', TIMESTAMPTZ '2026-06-01 11:00-03', '[)') AS overlaps,
       tstzrange(TIMESTAMPTZ '2026-06-01 09:00-03', TIMESTAMPTZ '2026-06-01 10:00-03', '[)')
       -|- tstzrange(TIMESTAMPTZ '2026-06-01 10:00-03', TIMESTAMPTZ '2026-06-01 11:00-03', '[)') AS adjacent;

\echo '=== T5: booking spanning fall-back (absolute vs wall duration) ==='
WITH r AS (
  SELECT tstzrange(TIMESTAMPTZ '2026-11-01 00:30-04', TIMESTAMPTZ '2026-11-01 03:30-05', '[)') AS during
)
SELECT during,
       upper(during) - lower(during) AS absolute_duration,
       (upper(during) AT TIME ZONE 'America/New_York')
       - (lower(during) AT TIME ZONE 'America/New_York') AS wall_duration
FROM r;

\echo '=== T6: provider timezone change does not move the instant ==='
SELECT TIMESTAMPTZ '2026-07-15 12:00:00+00' AS instant,
       TIMESTAMPTZ '2026-07-15 12:00:00+00' AT TIME ZONE 'America/Sao_Paulo' AS before_change,
       TIMESTAMPTZ '2026-07-15 12:00:00+00' AT TIME ZONE 'Europe/Lisbon' AS after_change,
       TIMESTAMPTZ '2026-07-15 12:00:00+00' = TIMESTAMPTZ '2026-07-15 09:00:00-03' AS same_instant;
