\set p :client_id % 10 + 1
SELECT lab.book(:scenario, 1, :p,
  TIMESTAMP '2026-06-01 09:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-06-01 10:00' AT TIME ZONE 'America/Sao_Paulo');
