SELECT poc.try_occupy(
  'race-block',
  1,
  TIMESTAMP '2026-03-11 10:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-03-11 11:00' AT TIME ZONE 'America/Sao_Paulo',
  'booking'
);
