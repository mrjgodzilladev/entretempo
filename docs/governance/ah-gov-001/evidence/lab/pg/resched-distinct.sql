\set bid :client_id + 1
SELECT lab.reschedule_same(:scenario, 1, :bid,
  TIMESTAMP '2026-07-01 08:00' + (:bid * INTERVAL '30 minutes'),
  TIMESTAMP '2026-07-01 08:30' + (:bid * INTERVAL '30 minutes'));
