SELECT poc.try_occupy(
  'race-block',
  1,
  TIMESTAMP '2026-03-11 09:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-03-11 12:00' AT TIME ZONE 'America/Sao_Paulo',
  'block'
);
