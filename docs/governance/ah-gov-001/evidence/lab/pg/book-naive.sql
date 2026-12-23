SELECT lab.book_naive(
  :scenario, 1, 1,
  TIMESTAMP '2026-06-01 09:00' AT TIME ZONE 'America/Sao_Paulo',
  TIMESTAMP '2026-06-01 10:00' AT TIME ZONE 'America/Sao_Paulo'
);
