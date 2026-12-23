SELECT poc.try_occupy(
  :scenario,
  1,
  TIMESTAMP '2026-03-10 09:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-03-10 10:00' AT TIME ZONE 'America/Sao_Paulo'
);
