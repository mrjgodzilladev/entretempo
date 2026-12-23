-- AH-GOV-001 outbox validation proofs (SQL layer)
\set ON_ERROR_STOP off
TRUNCATE lab.outbox, lab.send_log, lab.occupancy, lab.booking, lab.results RESTART IDENTITY;

INSERT INTO lab.booking(organization_id, provider_id, during)
VALUES (1, 1, tstzrange(TIMESTAMPTZ '2026-11-01 09:00-03', TIMESTAMPTZ '2026-11-01 10:00-03', '[)')),
       (1, 1, tstzrange(TIMESTAMPTZ '2026-11-02 09:00-03', TIMESTAMPTZ '2026-11-02 10:00-03', '[)'));

\echo '=== O1: 50 workers, 50 messages, exactly-once logical send ==='
INSERT INTO lab.outbox(dedupe_key, booking_id, booking_version, kind, recipient, payload)
SELECT 'bulk-' || g, 1, 1, 'confirmation', 'cliente' || g || '@example.test', '{}'
FROM generate_series(1, 50) g;
DO $$
DECLARE i int; v_id bigint;
BEGIN
  FOR i IN 1..50 LOOP
    v_id := lab.claim_outbox('w' || i);
    PERFORM lab.finish_outbox('w' || i, v_id, true);
  END LOOP;
END $$;
SELECT lab.check('outbox', 'exactly-once-50',
  (SELECT count(*) FROM lab.outbox WHERE status='sent') = 50
  AND (SELECT count(*) FROM lab.send_log) = 50,
  'sent=' || (SELECT count(*) FROM lab.outbox WHERE status='sent')
  || ' send_log=' || (SELECT count(*) FROM lab.send_log));

\echo '=== O2: lease expiry, recovery and stale worker ==='
INSERT INTO lab.outbox(dedupe_key, booking_id, booking_version, kind, recipient, payload)
VALUES ('lease-1', 2, 1, 'confirmation', 'lease@example.test', '{}');
SELECT lab.claim_outbox('wA') AS lease_id \gset
UPDATE lab.outbox SET lease_expires_at = now() - interval '1 minute' WHERE id = :lease_id;
SELECT lab.recover_expired_leases() AS recovered;
SELECT lab.claim_outbox('wB') AS lease_id_b \gset
SELECT lab.finish_outbox('wB', :lease_id_b, true) AS finish_by_owner;
SELECT lab.finish_outbox('wA', :lease_id, true) AS finish_by_stale_worker;
SELECT lab.check('outbox', 'lease-recovery-and-stale-worker',
  (SELECT status FROM lab.outbox WHERE id = :lease_id) = 'sent'
  AND (SELECT count(*) FROM lab.send_log WHERE outbox_id = :lease_id) = 1);

\echo '=== O3: duplicate finalization ==='
SELECT lab.finish_outbox('wB', :lease_id_b, true) AS duplicate_finish;
SELECT lab.check('outbox', 'duplicate-finalization-no-second-send',
  (SELECT count(*) FROM lab.send_log WHERE outbox_id = :lease_id) = 1);

\echo '=== O4: booking changed between validation and finalization ==='
INSERT INTO lab.outbox(dedupe_key, booking_id, booking_version, kind, recipient, payload)
VALUES ('version-1', 2, 1, 'confirmation', 'version@example.test', '{}');
SELECT lab.send_with_version_check('wC', id) AS _from_outbox, id AS version_outbox
  FROM lab.outbox WHERE dedupe_key = 'version-1' \gset
UPDATE lab.booking SET version = 2, status = 'cancelled' WHERE id = 2;
SELECT lab.finish_outbox('wC', :version_outbox, true) AS finish_after_cancel;
SELECT lab.check('outbox', 'stale-message-superseded',
  (SELECT status FROM lab.outbox WHERE id = :version_outbox) = 'superseded'
  AND (SELECT count(*) FROM lab.send_log WHERE outbox_id = :version_outbox) = 0);

\echo '=== O5: claim-time version check ==='
INSERT INTO lab.outbox(dedupe_key, booking_id, booking_version, kind, recipient, payload)
VALUES ('version-2', 1, 1, 'confirmation', 'stale@example.test', '{}');
UPDATE lab.booking SET version = 9 WHERE id = 1;
SELECT lab.send_with_version_check('wD', id) AS claim_stale
  FROM lab.outbox WHERE dedupe_key = 'version-2';
SELECT lab.check('outbox', 'claim-time-stale-superseded',
  (SELECT status FROM lab.outbox WHERE dedupe_key = 'version-2') = 'superseded');

\echo '=== O6: SMTP failure, backoff and recovery ==='
INSERT INTO lab.outbox(dedupe_key, booking_id, booking_version, kind, recipient, payload)
VALUES ('smtp-1', 1, 9, 'confirmation', 'smtp@example.test', '{}');
SELECT lab.claim_outbox('wE') AS smtp_id \gset
SELECT lab.finish_outbox('wE', :smtp_id, false) AS first_failure;
SELECT lab.finish_outbox('wE', :smtp_id, false) AS second_failure_without_lease;
UPDATE lab.outbox SET next_attempt_at = now() WHERE id = :smtp_id;
SELECT lab.claim_outbox('wE') AS smtp_id2 \gset
SELECT lab.finish_outbox('wE', :smtp_id2, true) AS recovery_send;
SELECT lab.check('outbox', 'smtp-failure-then-recovery',
  (SELECT status FROM lab.outbox WHERE id = :smtp_id) = 'sent'
  AND (SELECT attempts FROM lab.outbox WHERE id = :smtp_id) = 2
  AND (SELECT count(*) FROM lab.send_log WHERE outbox_id = :smtp_id) = 1);

\echo '=== O7: dedupe key uniqueness ==='
DO $$
BEGIN
  BEGIN
    INSERT INTO lab.outbox(dedupe_key, booking_id, booking_version, kind, recipient, payload)
    VALUES ('smtp-1', 1, 9, 'confirmation', 'dup@example.test', '{}');
    INSERT INTO lab.results(run, scenario, outcome) VALUES ('outbox', 'dedupe-not-enforced', 'fail');
  EXCEPTION WHEN unique_violation THEN
    INSERT INTO lab.results(run, scenario, outcome) VALUES ('outbox', 'dedupe-enforced', 'pass');
  END;
END $$;

\echo '=== Summary ==='
SELECT scenario, outcome, count(*) FROM lab.results GROUP BY 1,2 ORDER BY 1,2;
SELECT count(*) FILTER (WHERE outcome = 'fail') AS failures FROM lab.results;
