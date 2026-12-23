\set bid :client_id + 1
SELECT lab.reschedule_same(:scenario, 1, :bid,
  TIMESTAMP '2026-07-01 14:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-07-01 15:00' AT TIME ZONE 'America/Sao_Paulo');
