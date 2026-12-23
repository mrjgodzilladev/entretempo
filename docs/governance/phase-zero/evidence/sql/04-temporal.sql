\echo '=== T1: same instant rendered in three professional timezones ==='
SELECT TIMESTAMPTZ '2026-07-15 12:00:00+00' AS instant_utc,
       (TIMESTAMPTZ '2026-07-15 12:00:00+00') AT TIME ZONE 'America/Sao_Paulo' AS sao_paulo,
       (TIMESTAMPTZ '2026-07-15 12:00:00+00') AT TIME ZONE 'Europe/Lisbon'   AS lisbon,
       (TIMESTAMPTZ '2026-07-15 12:00:00+00') AT TIME ZONE 'America/New_York' AS new_york;

\echo '=== T2: DST gap - New York 2026-03-08 02:30 local does not exist ==='
SELECT TIMESTAMP '2026-03-08 02:30:00' AS local_wall,
       TIMESTAMP '2026-03-08 02:30:00' AT TIME ZONE 'America/New_York' AS pg_instant,
       (TIMESTAMP '2026-03-08 02:30:00' AT TIME ZONE 'America/New_York') AT TIME ZONE 'America/New_York' AS pg_roundtrip_local;

\echo '=== T3: DST fold - New York 2026-11-01 01:30 local is ambiguous ==='
SELECT TIMESTAMP '2026-11-01 01:30:00' AS local_wall,
       TIMESTAMP '2026-11-01 01:30:00' AT TIME ZONE 'America/New_York' AS pg_instant,
       (TIMESTAMP '2026-11-01 01:30:00' AT TIME ZONE 'America/New_York') AT TIME ZONE 'America/New_York' AS pg_roundtrip_local;

\echo '=== T4: DST gap/fold - Lisbon 2026-03-29 (gap) and 2026-10-25 (fold) ==='
SELECT TIMESTAMP '2026-03-29 01:30:00' AT TIME ZONE 'Europe/Lisbon' AS gap_instant,
       TIMESTAMP '2026-10-25 01:30:00' AT TIME ZONE 'Europe/Lisbon' AS fold_instant,
       (TIMESTAMP '2026-10-25 01:30:00' AT TIME ZONE 'Europe/Lisbon') AT TIME ZONE 'Europe/Lisbon' AS fold_roundtrip_local;

\echo '=== T5: fractional UTC offsets ==='
SELECT (TIMESTAMPTZ '2026-06-01 00:00:00+00' AT TIME ZONE 'Asia/Kathmandu')   AS kathmandu_0545,
       (TIMESTAMPTZ '2026-06-01 00:00:00+00' AT TIME ZONE 'Australia/Eucla')   AS eucla_0845,
       (TIMESTAMPTZ '2026-06-01 00:00:00+00' AT TIME ZONE 'America/St_Johns')  AS st_johns_0230;

\echo '=== T6: day/month/year rollover ==='
SELECT TIMESTAMPTZ '2026-01-01 02:30:00+00' AT TIME ZONE 'America/Sao_Paulo' AS sao_paulo_local_previous_year;

\echo '=== T7: provider timezone change must not move the stored instant ==='
WITH b AS (
  SELECT TIMESTAMPTZ '2026-07-15 12:00:00+00' AS instant,
         'America/Sao_Paulo'::text AS tz_at_booking
)
SELECT instant,
       instant AT TIME ZONE tz_at_booking        AS shown_at_booking,
       instant AT TIME ZONE 'Europe/Lisbon'      AS shown_after_tz_change,
       instant AT TIME ZONE 'America/Sao_Paulo' = instant AT TIME ZONE 'America/Sao_Paulo' AS instant_unchanged
  FROM b;

\echo '=== T8: anti-pattern - storing wall time only silently moves the instant when the zone changes ==='
SELECT TIMESTAMP '2026-07-15 09:00' AT TIME ZONE 'America/Sao_Paulo' AS sp_instant,
       TIMESTAMP '2026-07-15 09:00' AT TIME ZONE 'Europe/Lisbon'     AS lisbon_instant,
       (TIMESTAMP '2026-07-15 09:00' AT TIME ZONE 'America/Sao_Paulo')
       = (TIMESTAMP '2026-07-15 09:00' AT TIME ZONE 'Europe/Lisbon') AS same_instant;

\echo '=== T9: booking spanning the fall-back transition - absolute vs wall duration ==='
WITH r AS (
  SELECT tstzrange(TIMESTAMPTZ '2026-11-01 00:30:00-04', TIMESTAMPTZ '2026-11-01 03:30:00-05', '[)') AS during
)
SELECT during,
       upper(during) - lower(during) AS absolute_duration,
       (upper(during) AT TIME ZONE 'America/New_York') - (lower(during) AT TIME ZONE 'America/New_York') AS wall_clock_delta
  FROM r;

\echo '=== T10: half-open interval adjacency ==='
SELECT tstzrange('2026-05-01 10:00+00', '2026-05-01 11:00+00') && tstzrange('2026-05-01 11:00+00', '2026-05-01 12:00+00') AS overlaps,
       tstzrange('2026-05-01 10:00+00', '2026-05-01 11:00+00') -|- tstzrange('2026-05-01 11:00+00', '2026-05-01 12:00+00') AS adjacent;
