SELECT lab.book(:scenario, 1, 1,
  TIMESTAMP '2026-06-04 08:00' + (:client_id * INTERVAL '30 minutes'),
  TIMESTAMP '2026-06-04 08:30' + (:client_id * INTERVAL '30 minutes'));
