\set provider_id :client_id + 1
SELECT poc.try_occupy(
  'race-providers',
  :provider_id,
  TIMESTAMP '2026-03-10 09:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-03-10 10:00' AT TIME ZONE 'America/Sao_Paulo'
);
