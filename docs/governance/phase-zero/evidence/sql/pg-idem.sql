SELECT poc.book_idempotent(
  :scenario,
  :key,
  :hash,
  1,
  TIMESTAMP '2026-03-12 09:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-03-12 10:00' AT TIME ZONE 'America/Sao_Paulo'
);
