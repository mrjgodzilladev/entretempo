# 02 — Regressão das Nove Correções R2 (Frente A)

Não foi repetida a operação R2 inteira; foram executadas as regressões
direcionadas de cada correção. Nenhuma garantia existente foi comprometida.

| # | Correção R2 | Verificação em 002A | Resultado |
|---|---|---|---|
| 1 | Fronteira `httpserver → database` removida | `scripts/check-boundaries.sh` | **PASS** (`boundary check OK`) |
| 2 | Erros de banco não mascaram mais 404 | `TestMapPGError` ainda cobre os códigos; loaders revisados e sem regressão | **PASS** (teste) / ressalva: não há teste unitário que force erro de infraestrutura dentro de `loadBooking` |
| 3 | Falha de conexão → 503 | `MapPGError` para 08*, 53300, 57P03 e `ConnectError`; `TestMapPGError` | **PASS**; comportamento HTTP de queda do banco foi provado na R2 (`11-db-outage-recovery.log`) e não reexecutado nesta operação |
| 4 | Token de gestão redigido no log | `TestSanitizePath` + verificação real: token de 43 caracteres, path `/manage/[REDACTED]`, **0** ocorrências do token no log | **PASS** (`evidence/09-log-redaction.log`) |
| 5 | Fuso do profissional na disponibilidade | `TestR2PublicAvailabilityContract` (profissional America/New_York) | **PASS** |
| 6 | Par profissional×serviço incompatível → 404 | mesmo teste | **PASS** |
| 7 | Validação de `HH:MM` | `TestValidClockWindow` | **PASS** |
| 8 | `CreateProfessional` não aceita `user_id` de outra organização | `TestR2CreateProfessionalRejectsForeignUser` | **PASS** |
| 9 | `CountActiveBookings` com contexto RLS | `TestCountActiveBookingsTenantContext` (org 1 = 1; org 2 = 0) | **PASS** (teste novo) |

## Regressões gerais

- Suíte completa com PostgreSQL real: **PASS**.
- `go test -race`: **PASS**.
- Experimento R2 de concorrência (10/50/100, idempotência, cancelamento,
  reagendamento, bloqueio): **PASS**.
- Duas instâncias HTTP: 1 vencedora por rodada, 0 sobreposições.

## Observações

- A correção 2 não tem teste de injeção de falha de infraestrutura no loader;
  a evidência é o teste de mapeamento e a revisão do código. Registrado como
  limitação, não como PASS inventado.
- A correção 3 depende de o driver devolver `*pgconn.PgError`/`ConnectError`;
  os casos de SQLSTATE são testados diretamente.

Nenhuma regressão das nove correções foi encontrada.
