# 09 — Persistência, Migrações, Backup e Recuperação (G5, Frente I)

**Ambiente**: PostgreSQL 18.7 em contêiner Podman próprio (`ah-gov002-r2-pg`),
porta **55451** escolhida após verificar que 55450 estava ocupada por outro
projeto. Nenhum cluster de outro projeto foi reutilizado.

## 1. Criação limpa e migrações

Banco `ahr2app` criado do zero; papéis `ah_owner` (schema/migração) e `ah_app`
(runtime, `NOBYPASSRLS`). `./bin/appointmenthub migrate up` aplicou
`0001`→`0005`; `migrate status` mostrou `applied=[0001..0005] pending=[]`.

O teste de integração `TestUpDownIntegration` (executado na R2) faz, em banco
descartável: `DROP SCHEMA`, `up`, `up` de novo (idempotente), `status`, `down`
de todas, verifica `schema_migrations` vazio, e o próximo teste reaplica.

| Verificação | Resultado |
|---|---|
| Criação limpa | PASS |
| Ordem das migrações | PASS (checksum e versão) |
| Up idempotente | PASS |
| Down completo e re-Up | PASS |
| Constraints (EXCLUDE, CHECK, FKs, uniques) | PASS |
| Índices (GiST parcial, provider, booking, outbox) | PASS |
| Integridade referencial | PASS (FKs + testes de truncamento em cascata) |
| Migrações repetíveis | up verifica checksum do up; não reaplica |

Ressalvas: o checksum cobre apenas o SQL `up`; `down` usa o arquivo local mesmo
que ele tenha mudado; não há teste de migração com dados de produção.

## 2. Backup e restauração

Com o banco sintético em uso:

1. `pg_dump -Fc` → `evidence/backup/ahr2app.dump`.
2. Banco novo `ahr2_restore`; `pg_restore`.
3. Comparação de contagens por tabela e checksum do conteúdo de `occupancy`.

| Tabela | Original | Restaurado |
|---|---|---|
| organization | 1 | 1 |
| app_user | 1 | 1 |
| professional | 1 | 1 |
| service | 1 | 1 |
| booking | 1 | 1 |
| occupancy | 1 | 1 |
| booking_token / idempotency_key / outbox_message / audit_log | 1 | 1 |
| schema_migrations | 5 | 5 |

MD5 da ocupação: `7f86458ae252bd265b41305979c8ebe1` nos dois lados.

**Restauração em cluster novo**: após uma parada do PostgreSQL, o dump foi
restaurado em um contêiner recém-criado e a aplicação voltou a responder
`readyz=200` e `public_org=200` sem reiniciar o processo da API. Um backup
gerado foi de fato restaurado e validado; não se presume que gerar equivale a
restaurar.

## 3. Indisponibilidade do banco

Log: `evidence/11-db-outage-recovery.log`.

| Momento | `/readyz` | Rota pública |
|---|---|---|
| antes | 200 | 200 |
| PostgreSQL parado | **503** `degraded`, `database.unreachable`, `migrations.status unavailable` | **503** `{"error":{"code":"unavailable","message":"temporarily unavailable; retry"}}` |
| após reinício do contêiner | 200 | 200; 1 reserva preservada |

Nenhum detalhe interno (DSN, SQL) foi exposto. O pool recuperou sozinho.

## 4. Rollback e indisponibilidade

- Rollback transacional: `InTx` faz rollback deferido em erro.
- Migração `down` existe para todas as versões.
- Em queda do banco, a transação aborta; o cliente recebe 503 e pode tentar de novo (com idempotência na criação).
- Não há retry automático no servidor.

## 5. Operação e limpeza

- Processos iniciados pela operação: contêiner PG, API A (18080), API B (18081), preview (18090). Todos encerrados ao final.
- O contêiner não é `--rm`; será removido ao final da operação.
- Nenhum serviço de outro projeto foi parado, reiniciado ou alterado.

## 6. Limitações

- Sem PITR/WAL archiving, backup incremental, criptografia do dump ou agenda de backups.
- O dump de evidência contém apenas dados sintéticos.
- Não foi testada restauração parcial por tabela nem upgrade de versão do PostgreSQL.
- A recuperação é do pool; não há lógica de retry de negócio.

## 7. Conclusão G5

**PASS**: migrações up/down, constraints, backup restaurável verificado, recuperação após indisponibilidade e integridade dos dados. As limitações são operacionais, não falhas observadas.
