-- Sequential business scenarios. Distinct provider/day per scenario so results accumulate.

TRUNCATE poc.occupancy, poc.results RESTART IDENTITY;

\echo '=== S1: adjacent intervals must both be accepted (half-open) ==='
SELECT poc.try_occupy('adjacent-first',  1, TIMESTAMPTZ '2026-05-04 09:00-03', TIMESTAMPTZ '2026-05-04 10:00-03');
SELECT poc.try_occupy('adjacent-second', 1, TIMESTAMPTZ '2026-05-04 10:00-03', TIMESTAMPTZ '2026-05-04 11:00-03');
SELECT poc.check('adjacent-both-accepted',
  (SELECT count(*) FROM poc.results WHERE scenario IN ('adjacent-first','adjacent-second') AND outcome='accepted') = 2);

\echo '=== S2: after-buffer expands the occupied interval ==='
-- appointment 09:00-10:00 with 15 min after-buffer -> occupied 09:00-10:15
SELECT poc.try_occupy('buffer-booking', 1, TIMESTAMPTZ '2026-05-05 09:00-03', TIMESTAMPTZ '2026-05-05 10:15-03');
SELECT poc.try_occupy('buffer-next',    1, TIMESTAMPTZ '2026-05-05 10:00-03', TIMESTAMPTZ '2026-05-05 11:00-03');
SELECT poc.check('buffer-blocks-overlap',
  (SELECT outcome FROM poc.results WHERE scenario='buffer-next') = 'conflict');

\echo '=== S3: cancellation releases capacity ==='
SELECT poc.try_occupy('cancel-first', 1, TIMESTAMPTZ '2026-05-06 09:00-03', TIMESTAMPTZ '2026-05-06 10:00-03');
UPDATE poc.occupancy SET released_at = now()
 WHERE during = tstzrange(TIMESTAMPTZ '2026-05-06 09:00-03', TIMESTAMPTZ '2026-05-06 10:00-03', '[)');
SELECT poc.try_occupy('cancel-second', 1, TIMESTAMPTZ '2026-05-06 09:00-03', TIMESTAMPTZ '2026-05-06 10:00-03');
SELECT poc.check('cancel-frees-slot',
  (SELECT outcome FROM poc.results WHERE scenario='cancel-second') = 'accepted');

\echo '=== S4: valid reschedule moves the occupancy ==='
SELECT poc.try_occupy('resched-valid-original', 1, TIMESTAMPTZ '2026-05-07 09:00-03', TIMESTAMPTZ '2026-05-07 10:00-03');
UPDATE poc.occupancy
   SET during = tstzrange(TIMESTAMPTZ '2026-05-07 14:00-03', TIMESTAMPTZ '2026-05-07 15:00-03', '[)')
 WHERE during = tstzrange(TIMESTAMPTZ '2026-05-07 09:00-03', TIMESTAMPTZ '2026-05-07 10:00-03', '[)');
SELECT poc.check('reschedule-valid-moved',
  EXISTS (SELECT 1 FROM poc.occupancy
           WHERE during = tstzrange(TIMESTAMPTZ '2026-05-07 14:00-03', TIMESTAMPTZ '2026-05-07 15:00-03', '[)')));

\echo '=== S5: conflicting reschedule must preserve the original booking ==='
SELECT poc.try_occupy('resched-invalid-base',  1, TIMESTAMPTZ '2026-05-08 09:00-03', TIMESTAMPTZ '2026-05-08 10:00-03');
SELECT poc.try_occupy('resched-invalid-other', 1, TIMESTAMPTZ '2026-05-08 10:30-03', TIMESTAMPTZ '2026-05-08 11:30-03');
DO $$
DECLARE
  v_id bigint;
  v_original tstzrange;
BEGIN
  SELECT id, during INTO v_id, v_original
    FROM poc.occupancy
   WHERE during = tstzrange(TIMESTAMPTZ '2026-05-08 09:00-03', TIMESTAMPTZ '2026-05-08 10:00-03', '[)');
  BEGIN
    UPDATE poc.occupancy
       SET during = tstzrange(TIMESTAMPTZ '2026-05-08 10:00-03', TIMESTAMPTZ '2026-05-08 11:00-03', '[)')
     WHERE id = v_id;
    INSERT INTO poc.results(scenario, outcome) VALUES ('reschedule-invalid', 'unexpected_success');
  EXCEPTION WHEN exclusion_violation THEN
    INSERT INTO poc.results(scenario, outcome) VALUES ('reschedule-invalid', 'conflict');
  END;
  PERFORM poc.check('reschedule-invalid-preserves-original',
    (SELECT during FROM poc.occupancy WHERE id = v_id) = v_original);
END $$;

\echo '=== S6: invalid durations ==='
SELECT poc.try_occupy('invalid-negative', 1, TIMESTAMPTZ '2026-05-09 10:00-03', TIMESTAMPTZ '2026-05-09 09:00-03');
SELECT poc.try_occupy('invalid-zero',     1, TIMESTAMPTZ '2026-05-09 10:00-03', TIMESTAMPTZ '2026-05-09 10:00-03');
SELECT poc.check('invalid-durations-rejected',
  (SELECT count(*) FROM poc.results WHERE scenario LIKE 'invalid-%' AND outcome='invalid') = 2);

\echo '=== S7: stale availability shown to the customer is rejected at commit ==='
SELECT poc.try_occupy('stale-competitor', 1, TIMESTAMPTZ '2026-05-10 09:00-03', TIMESTAMPTZ '2026-05-10 10:00-03');
SELECT poc.try_occupy('stale-customer',   1, TIMESTAMPTZ '2026-05-10 09:00-03', TIMESTAMPTZ '2026-05-10 10:00-03');
SELECT poc.check('stale-availability-rejected',
  (SELECT outcome FROM poc.results WHERE scenario='stale-customer') = 'conflict');

\echo '=== S8: results ==='
SELECT scenario, outcome, detail FROM poc.results ORDER BY id;
SELECT count(*) FILTER (WHERE outcome = 'fail') AS failures,
       count(*) FILTER (WHERE outcome = 'unexpected_success') AS unexpected
  FROM poc.results;
