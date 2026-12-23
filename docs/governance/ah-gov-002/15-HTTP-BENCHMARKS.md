# 15 — HTTP Benchmarks

**Camada**: HTTP real contra o servidor Go + PostgreSQL. Separado dos experimentos SQL.

## 1. Método

- Gerador: `tools/loadgen` (Go), clientes concorrentes com barreira de início, latência medida no cliente por requisição.
- Servidor: `ah_app` em `ahbench`, pool de 50 conexões, rate limits altos para não mascarar o benchmark.
- PostgreSQL 18.7, contêiner descartável, 16 CPUs.
- Dados sintéticos: 2 organizações, 6 profissionais, 4 serviços, regras de semana inteira.
- Cargas: 1, 10, 25, 50, 100 clientes.
- Requisições por cliente calibradas para ~200 amostras por execução: `max(1, 200/clientes)`.
- **3 repetições** por configuração (justificativa: variância observada e baixo custo por execução; mediana reportada).
- Percentis p50/p95/p99/máximo calculados sobre todas as requisições concluídas; throughput = requisições/tempo total.

## 2. Resultados (mediana de 3 repetições)

Fonte: `evidence/logs/http/http-summary.tsv`.

| Cenário/carga | p50 ms | p95 ms | p99 ms | máx ms | req/s | Status | Códigos |
|---|---:|---:|---:|---:|---:|---|---|
| availability 1 | 0,8 | 1,3 | 2,2 | 3,1 | 1.116 | 200=600 | — |
| availability 10 | 1,9 | 3,6 | 5,2 | 5,3 | 4.375 | 200=600 | — |
| availability 25 | 4,7 | 7,5 | 8,3 | 9,3 | 4.767 | 200=600 | — |
| availability 50 | 11,0 | 19,5 | 20,5 | 20,9 | 3.834 | 200=600 | — |
| availability 100 | 17,8 | 23,4 | 25,3 | 27,6 | 4.601 | 200=600 | — |
| book_same 1 | 1,3 | 1,9 | 3,6 | 10,8 | 699 | 201=3, 409=597 | conflict |
| book_same 10 | 12,4 | 21,7 | 33,2 | 38,3 | 728 | 201=3, 409=597 | conflict |
| book_same 25 | 30,4 | 57,7 | 69,8 | 73,2 | 693 | 201=3, 409=597 | conflict |
| book_same 50 | 62,6 | 107,4 | 118,6 | 122,5 | 640 | 201=3, 409=597 | conflict |
| book_same 100 | 125,7 | 164,4 | 172,5 | 176,4 | 657 | 201=3, 409=597 | conflict |
| book_providers 100 | 39,2 | 62,0 | 64,6 | 66,1 | 1.970 | 201=15, 409=585 | conflict |
| book_orgs 100 | 78,9 | 109,4 | 115,4 | 118,9 | 965 | 201=6, 409=594 | conflict |
| book_vs_block 50 | 64,4 | 124,6 | 154,0 | 172,7 | 592 | 201=3, 409=597 | conflict |
| cancel 50 | 186,4 | 648,9 | 925,5 | 1.016,5 | 161 | 200=600 | — |
| reschedule 50 | 89,7 | 377,8 | 464,7 | 575,6 | 279 | 200=24, 409=576 | conflict |
| transfer 50 | 357,6 | 587,8 | 730,6 | 851,8 | 132 | 200=600 | — |
| idem 100 | 74,2 | 114,3 | 120,0 | 121,4 | 1.061 | 200=597, 201=3 | — |

Leitura: disponibilidade escala bem; reserva no mesmo profissional enfileira (p95 164 ms com 100); profissionais distintos são muito melhores (p95 62 ms); transferências, que usam X(org), são as mais custosas (p95 588 ms); idempotência faz replay em massa sem erros.

## 3. Integridade e recursos

`evidence/logs/http-integrity.log`:

- Sobreposições ativas no banco: **0**.
- Deadlocks acumulados (`pg_stat_database`): **0**.
- Lock timeouts, statement timeouts, panics no log do servidor: **0**.
- Retentativas: **0** (o servidor e o loadgen não retentam em M2; conflitos são respostas esperadas).
- Snapshot ocioso do contêiner após a matriz: ~1,8% CPU, 282 MB de memória.

## 4. O que é HTTP e o que não é

| Experimento | Camada executada |
|---|---|
| Concorrência no mesmo profissional | **HTTP** + SQL lab |
| Profissionais diferentes | **HTTP** + SQL lab |
| Global simultânea a reserva | SQL lab (AH-GOV-001 e M2) |
| Transferências multidirecionais | **HTTP** (50 clientes) + teste Go de integração |
| Reservas contra bloqueios | **HTTP** + prova SQL |
| Cancelamento concorrente | **HTTP** |
| Reagendamento concorrente | **HTTP** + teste Go |
| Isolamento entre organizações | **HTTP** (2 orgs) + teste RLS Go |
| Idempotência sob carga | **HTTP** + teste Go |
| Falhas/rollback no meio | Teste Go de integração + SQL lab |
| Interrupção de conexão | SQL/psql em AH-GOV-001; não repetida em HTTP |
| Recuperação após falhas | Teste Go (`recover-100`) e SQL lab |

Nenhum resultado SQL é apresentado como HTTP.

## 5. Limitações

1. Uma máquina, 16 CPUs, contêiner descartável; sem latência de rede.
2. p50/p95/p99/máx medidos no cliente; **sem p99.9** e sem intervalos de confiança.
3. 3 repetições; mediana reportada, sem dispersão formal.
4. Pool de 50 conexões pode influenciar a carga de 100 clientes.
5. Dados sintéticos e regras de disponibilidade simples (semana inteira).
6. Sem aquecimento controlado; primeira requisição pode ter custo de conexão.
7. Sem teste de abuso (rate limit normal).
8. Sem failover, disco lento ou rede instável.
9. Os benchmarks HTTP não incluem o worker de e-mail.

## 6. Veredito

**PASS com ressalvas metodológicas.** Para o porte alvo, o servidor sustentou as cargas testadas com integridade preservada e sem deadlocks observados. Não é um parecer de capacidade de produção.
