\set p :client_id % 10 + 1
SELECT lab.book(:scenario, 1, :p,
  TIMESTAMP '2026-06-02 12:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-06-02 13:00' AT TIME ZONE 'America/Sao_Paulo');
