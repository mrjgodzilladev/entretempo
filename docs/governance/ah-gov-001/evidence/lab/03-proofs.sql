-- AH-GOV-001 sequential proofs (SQL layer only)
\set ON_ERROR_STOP off
TRUNCATE lab.results RESTART IDENTITY;

\echo '=== P1: unified ledger vs independent constraints ==='
TRUNCATE lab.occupancy, lab.booking, lab.block_separate RESTART IDENTITY;
SELECT lab.book('proof-ledger', 1, 1, TIMESTAMPTZ '2026-05-04 09:00-03', TIMESTAMPTZ '2026-05-04 10:00-03');
SELECT lab.block('proof-ledger', 1, 1, TIMESTAMPTZ '2026-05-04 09:30-03', TIMESTAMPTZ '2026-05-04 10:30-03');
SELECT lab.check('proof-ledger', 'unified-ledger-blocks-overlap',
  (SELECT outcome FROM lab.results WHERE scenario='block' ORDER BY id DESC LIMIT 1) IN ('conflict','conflict_constraint'));

-- Counterexample: a block in an independent table with its own exclusion constraint.
INSERT INTO lab.block_separate(organization_id, provider_id, during)
VALUES (1, 1, tstzrange(TIMESTAMPTZ '2026-05-04 09:30-03', TIMESTAMPTZ '2026-05-04 10:30-03', '[)'));
SELECT lab.check('proof-ledger', 'independent-constraints-allow-overlap',
  (SELECT count(*) FROM lab.block_separate) = 1
  AND EXISTS (
    SELECT 1 FROM lab.occupancy o
    JOIN lab.block_separate b
      ON b.organization_id = o.organization_id
     AND b.provider_id = o.provider_id
     AND b.during && o.during
  ),
  'block_separate rows: ' || (SELECT count(*)::text FROM lab.block_separate));

\echo '=== P2: adjacent half-open intervals ==='
TRUNCATE lab.occupancy, lab.booking RESTART IDENTITY;
SELECT lab.book('proof-adj', 1, 1, TIMESTAMPTZ '2026-05-05 09:00-03', TIMESTAMPTZ '2026-05-05 10:00-03');
SELECT lab.book('proof-adj', 1, 1, TIMESTAMPTZ '2026-05-05 10:00-03', TIMESTAMPTZ '2026-05-05 11:00-03');
SELECT lab.check('proof-adj', 'adjacent-both-accepted',
  (SELECT count(*) FROM lab.results WHERE run='proof-adj' AND outcome='accepted') = 2);

\echo '=== P3: buffer already inside the occupied range ==='
TRUNCATE lab.occupancy, lab.booking RESTART IDENTITY;
-- appointment 09:00-10:00 with 15 min after-buffer -> occupancy 09:00-10:15
SELECT lab.book('proof-buffer', 1, 1, TIMESTAMPTZ '2026-05-06 09:00-03', TIMESTAMPTZ '2026-05-06 10:15-03');
SELECT lab.book('proof-buffer', 1, 1, TIMESTAMPTZ '2026-05-06 10:00-03', TIMESTAMPTZ '2026-05-06 11:00-03');
SELECT lab.check('proof-buffer', 'buffer-overlap-rejected',
  (SELECT outcome FROM lab.results WHERE run='proof-buffer' ORDER BY id DESC LIMIT 1) IN ('conflict','conflict_constraint'));

\echo '=== P4: cancellation releases capacity ==='
TRUNCATE lab.occupancy, lab.booking RESTART IDENTITY;
SELECT lab.book('proof-cancel', 1, 1, TIMESTAMPTZ '2026-05-07 09:00-03', TIMESTAMPTZ '2026-05-07 10:00-03');
SELECT lab.cancel('proof-cancel', 1, 1);
SELECT lab.book('proof-cancel', 1, 1, TIMESTAMPTZ '2026-05-07 09:00-03', TIMESTAMPTZ '2026-05-07 10:00-03');
SELECT lab.check('proof-cancel', 'cancel-frees-slot',
  (SELECT outcome FROM lab.results WHERE run='proof-cancel' ORDER BY id DESC LIMIT 1) = 'accepted');

\echo '=== P5: conflicting reschedule preserves the original ==='
TRUNCATE lab.occupancy, lab.booking RESTART IDENTITY;
SELECT lab.book('proof-resched', 1, 1, TIMESTAMPTZ '2026-05-08 09:00-03', TIMESTAMPTZ '2026-05-08 10:00-03');
SELECT lab.book('proof-resched', 1, 1, TIMESTAMPTZ '2026-05-08 11:00-03', TIMESTAMPTZ '2026-05-08 12:00-03');
SELECT lab.reschedule_same('proof-resched', 1, 1, TIMESTAMPTZ '2026-05-08 11:00-03', TIMESTAMPTZ '2026-05-08 12:00-03');
SELECT lab.check('proof-resched', 'invalid-reschedule-preserves-original',
  (SELECT outcome FROM lab.results WHERE scenario='reschedule_same' ORDER BY id DESC LIMIT 1) = 'conflict_preserved'
  AND EXISTS (SELECT 1 FROM lab.occupancy WHERE booking_id=1 AND during = tstzrange(TIMESTAMPTZ '2026-05-08 09:00-03', TIMESTAMPTZ '2026-05-08 10:00-03', '[)')));
SELECT lab.reschedule_same('proof-resched', 1, 1, TIMESTAMPTZ '2026-05-08 14:00-03', TIMESTAMPTZ '2026-05-08 15:00-03');
SELECT lab.check('proof-resched', 'valid-reschedule-moves',
  (SELECT outcome FROM lab.results WHERE scenario='reschedule_same' ORDER BY id DESC LIMIT 1) = 'moved'
  AND EXISTS (SELECT 1 FROM lab.occupancy WHERE booking_id=1 AND during = tstzrange(TIMESTAMPTZ '2026-05-08 14:00-03', TIMESTAMPTZ '2026-05-08 15:00-03', '[)')));

\echo '=== P6: organization isolation (same provider id, same instant) ==='
TRUNCATE lab.occupancy, lab.booking RESTART IDENTITY;
SELECT lab.book('proof-org', 1, 1, TIMESTAMPTZ '2026-05-09 09:00-03', TIMESTAMPTZ '2026-05-09 10:00-03');
SELECT lab.book('proof-org', 2, 1, TIMESTAMPTZ '2026-05-09 09:00-03', TIMESTAMPTZ '2026-05-09 10:00-03');
SELECT lab.check('proof-org', 'same-provider-same-time-different-orgs-both-accepted',
  (SELECT count(*) FROM lab.results WHERE run='proof-org' AND outcome='accepted') = 2);

\echo '=== P7: invalid durations ==='
TRUNCATE lab.occupancy, lab.booking RESTART IDENTITY;
SELECT lab.book('proof-invalid', 1, 1, TIMESTAMPTZ '2026-05-10 10:00-03', TIMESTAMPTZ '2026-05-10 09:00-03');
SELECT lab.book('proof-invalid', 1, 1, TIMESTAMPTZ '2026-05-10 10:00-03', TIMESTAMPTZ '2026-05-10 10:00-03');
SELECT lab.check('proof-invalid', 'invalid-durations-rejected',
  (SELECT count(*) FROM lab.results WHERE run='proof-invalid' AND outcome='invalid') = 2);

\echo '=== P8: idempotency (sequential) ==='
TRUNCATE lab.occupancy, lab.booking, lab.idem RESTART IDENTITY;
SELECT lab.book_idem('proof-idem', 'K1', 'h1', 1, 1, TIMESTAMPTZ '2026-05-11 09:00-03', TIMESTAMPTZ '2026-05-11 10:00-03');
SELECT lab.book_idem('proof-idem', 'K1', 'h1', 1, 1, TIMESTAMPTZ '2026-05-11 09:00-03', TIMESTAMPTZ '2026-05-11 10:00-03');
SELECT lab.book_idem('proof-idem', 'K1', 'h2', 1, 1, TIMESTAMPTZ '2026-05-11 09:00-03', TIMESTAMPTZ '2026-05-11 10:00-03');
SELECT lab.check('proof-idem', 'one-booking-and-reuse-rejected',
  (SELECT count(*) FROM lab.booking) = 1
  AND EXISTS (SELECT 1 FROM lab.results WHERE scenario='idem' AND outcome='rejected_key_reuse')
  AND EXISTS (SELECT 1 FROM lab.results WHERE scenario='idem' AND outcome='replayed'));

\echo '=== Summary ==='
SELECT scenario, outcome, count(*) FROM lab.results
 WHERE outcome IN ('pass','fail') GROUP BY 1,2 ORDER BY 1,2;
SELECT count(*) FILTER (WHERE outcome='fail') AS failures FROM lab.results;
