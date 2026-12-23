# 18 — Evidências dos experimentos (G4)

Todos os dados são fictícios. Ambiente descartável. Nenhum e-mail, serviço externo ou banco de produção foi usado.
**O resultado anterior em SQLite (32 requisições → 1 aceita, 31 conflitos) não é usado como evidência desta fase.** As provas abaixo são independentes, em PostgreSQL real.

## Ambiente

| Item | Valor |
|---|---|
| Data | 2026-12-22 |
| Host | CachyOS, kernel 7.3.7-2-cachyos, x86_64, 16 CPUs |
| Container | Podman 6.2.1 rootless |
| Imagem | `docker.io/library/postgres:18-alpine`, digest `sha256:e36f9d7e8a6e720033ec2c0e2592d0bcbdd805a9dc76f03345ff107388c4af79` |
| PostgreSQL | 18.7, `max_connections=200`, TimeZone UTC |
| Ferramenta de concorrência | `pgbench` 18.7 |
| Banco | `ah` (descartável, sem volume persistente) |

## Reprodução

```bash
podman run -d --rm --name ah-poc-pg \
  -e POSTGRES_PASSWORD=poc -e POSTGRES_DB=ah -p 127.0.0.1:55432:5432 \
  docker.io/library/postgres:18-alpine -c max_connections=200
cd docs/governance/phase-zero/evidence
./run-all.sh
./run-extra.sh
```

Arquivos: `evidence/sql/*.sql`, `evidence/logs/*.log`, `evidence/scripts/*`.

## 1. Concorrência

### Estratégia ingênua (apenas exclusion constraint)

| Corrida | Clientes | Deadlocks no servidor | Transações falhas | Aceitas | Conflitos | Latência média | Log |
|---|---:|---:|---:|---:|---:|---:|---|
| race-32 | 32 | 0 | 0 | 1 | 31 | 58 ms | `races.log` |
| race-50 | 50 | 0 | 0 | 1 | 49 | 27 ms | `races.log` |
| race-100 | 100 | **99** | **99** | 1 | 0 | **97 s** | `races.log` |
| race-10 | 10 | **9** | **9** | 1 | 0 | **9 s** | `races-extra.log` |
| race-block | 32 | **31** | **31** | 1 | 0 | **31 s** | `races.log` |
| race-providers | 32 | 0 | 0 | 32 | 0 | ~19 ms | `races.log` |

`active_overlaps = 0` em todas. O invariante de integridade nunca foi violado. O problema é o **convoy de deadlocks**: o detector do PostgreSQL aborta um processo por segundo (`deadlock_timeout = 1s`), daí 31 s com 31 clientes e 99 s com 99.

### Estratégia serializada (advisory lock por profissional + checagem + constraint)

| Corrida | Clientes | Deadlocks | Falhas | Aceitas | Conflitos | Latência média |
|---|---:|---:|---:|---:|---:|---:|
| serialized-10 | 10 | 0 | 0 | 1 | 9 | 58 ms |
| serialized-32 | 32 | 0 | 0 | 1 | 31 | 177 ms |
| serialized-50 | 50 | 0 | 0 | 1 | 49 | 277 ms |
| serialized-100 | 100 | 0 | 0 | 1 | 99 | 621 ms |

**Conclusão:** a constraint garante o invariante; o advisory lock garante previsibilidade. As duas camadas são necessárias. A latência cresce linearmente com os concorrentes do mesmo profissional, o que é aceitável no porte alvo.

## 2. Idempotência

| Teste | Resultado |
|---|---|
| 32 repetições, mesma chave, após reserva existente | 32 `replayed`, todas com o mesmo `booking_id = 1` |
| 32 concorrentes com chave nova | 1 `created` + 31 `replayed`, mesmo `booking_id = 1` |
| Mesma chave com payload diferente | `rejected_key_reuse` |

Log: `idempotency.log`.

## 3. Reserva vs. falha de banco e retry

- Transação de reserva aberta, conexão terminada por `pg_terminate_backend`: **0 linhas parciais** de ocupação.
- Retry com a mesma chave de idempotência: `created:2` (1 reserva final).
- Repetição seguinte: `replayed:2`.
- Total final: 1 reserva.

Log: `db-failure.log`.

## 4. Cancelamento vs. reagendamento (duas sessões reais)

| Interleaving | Resultado | Estado da reserva | Ocupação |
|---|---|---|---|
| Cancelar começa primeiro | reagendamento rejeitado (`cancelled`) | `cancelled` | liberada |
| Reagendar começa primeiro | cancelamento rejeitado (`rescheduled`) | `rescheduled` | preservada no novo horário |

Log: `races-extra.log`. Demonstra que o `FOR UPDATE` + rechecagem de estado evita lost update.

## 5. Notificações (outbox)

| Teste | Resultado |
|---|---|
| 32 workers vs. 32 mensagens pendentes | 32 enviadas; 32 registros no log exactly-once (PK) |
| SMTP indisponível 3× | `failed`, `attempts=3`, backoff, `sent_at` nulo |
| Reserva durante a falha | permaneceu confirmada |
| Recuperação | mensagem enviada na tentativa seguinte |
| `dedupe_key` duplicada | rejeitada; 1 linha |

Log: `outbox.log`.

## 6. Autorização, IDOR e tokens

| Teste | Resultado |
|---|---|
| RLS: profissional 1 lista reservas | 2 próprias |
| IDOR: profissional 1 busca reserva do profissional 2 | 0 linhas |
| Sem contexto de autorização | 0 linhas |
| Token válido de cancelamento | aceito |
| Token expirado / revogado / escopo errado / forjado | rejeitados |

Log: `03-rls-tokens.log`.

## 7. Tempo e DST

Conversões verificadas em `04-temporal.log`:

| Caso | PostgreSQL |
|---|---|
| `2026-07-15T12:00Z` | SP 09:00 · Lisboa 13:00 · NY 08:00 |
| NY gap `2026-03-08 02:30` | `07:30Z` (roundtrip 03:30) |
| NY fold `2026-11-01 01:30` | `06:30Z` (EST) |
| Lisboa gap `2026-03-29 01:30` | `01:30Z` |
| Lisboa fold `2026-10-25 01:30` | `01:30Z` (WET) |
| Kathmandu / Eucla / St. John's | +05:45 / +08:45 / −02:30 |
| `2026-01-01T02:30Z` em SP | `2025-12-31 23:30` (vira o ano) |
| Reserva 00:30−04 → 03:30−05 | 4 h absolutas, 3 h de parede |
| [10,11) vs [11,12) | não sobrepõe; adjacentes |

Divergência entre bibliotecas (`temporal-python.log`, `temporal-go.log`):

| Caso | PostgreSQL | Python fold=0 / fold=1 | Go |
|---|---|---|---|
| NY gap 02:30 | 07:30Z | 07:30Z / 06:30Z | 06:30Z (normaliza para 01:30) |
| NY fold 01:30 | 06:30Z | 05:30Z / 06:30Z | 05:30Z |
| Lisboa gap 01:30 | 01:30Z | 01:30Z / 00:30Z | 01:30Z |

## 8. Operação

| Teste | Resultado |
|---|---|
| Backup/restore | 73.000 linhas; md5 `087d2bffe61ad96e62dbf3f5c0ed1024` idêntico em origem e restauração |
| Migração up/down | coluna e versão aplicadas e removidas |
| Migração revertida | nada deixado para trás (DDL transacional) |

Logs: `backup-restore.log`, `05-ops.log`.

## 9. Carga de leitura

- 73.000 ocupações fictícias (50 profissionais × 365 dias × 4 reservas/dia).
- Consulta de lacunas livres de um dia para um profissional:
  - `Bitmap Index Scan on occupancy_provider_during_idx`
  - Buffers: `shared hit=48`
  - **Execution Time: 0,393 ms**
- Log: `06-read-load.log`.

## 10. Limitações

1. Provas no nível do banco (`psql`/`pgbench`/PLpgSQL), não HTTP ponta a ponta.
2. Funções PL/pgSQL simulam a seção crítica; não são a aplicação real.
3. Uma única máquina, 16 CPUs, sem latência de rede ou disco lento.
4. Deadlocks são não determinísticos; execuções variam.
5. Sem servidor SMTP real; a outbox foi exercitada com falha simulada.
6. Sem navegador, acessibilidade ou teste móvel.
7. Sem Docker Compose do produto (não há produto).
8. Sem teste em 1 milhão de linhas.
9. Sem multi-tenant, sem réplica, sem failover.
10. A base tzdata do host e do container pode mudar com o tempo.
