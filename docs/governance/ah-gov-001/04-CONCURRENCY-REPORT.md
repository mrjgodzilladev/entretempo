# 04 — Concurrency Report (G3)

**Operação**: AH-GOV-001 · **Camada**: SQL/PostgreSQL (pgbench + PL/pgSQL). **Não é** teste HTTP.
**Ambiente**: PostgreSQL 18.7, Podman rootless, 16 CPUs, `max_connections=250`, banco descartável `ahgov`.
**Scripts**: `evidence/lab/{01-schema.sql,02-ops.sql,run-bench.sh,parse_pgbench.py,analyze_bench.py}`.
**Dados brutos**: `evidence/logs/bench-summary.tsv`, `evidence/logs/raw/*`, `evidence/logs/global-race.log`.

## 1. Separação de camadas

| Camada | Executado? | O que foi feito |
|---|---|---|
| SQL / banco | **Sim** | pgbench, PL/pgSQL, advisory locks, exclusion constraint |
| Integração Go + PostgreSQL | **Sim** | testes de `database` e `migrate` contra PostgreSQL real |
| HTTP concorrente | **Não** | M1 não tem endpoint de reservas; seria inventar resultado |

Nenhum número desta camada é apresentado como latência HTTP.

## 2. Metodologia

- Ferramenta: `pgbench` 18.7, um processo, conexões independentes (equivalente a múltiplas instâncias de aplicação para efeito de advisory locks).
- Funções PL/pgSQL encapsulam a seção crítica (S(org) → X(provider) → X(booking)).
- Cargas: 1, 10, 25, 50 e 100 clientes.
- Repetições: **3** por configuração (execuções baratas). Para a mesma agenda, `t` foi ajustado para ~300 transações por repetição; para os demais, 1 transação por cliente.
- Percentis calculados sobre o log por transação (`pgbench -l`), não sobre a média. p50/p95/p99/máx em ms.
- Deadlocks: delta de `pg_stat_database.deadlocks`; falhas de cliente: resumo do pgbench e `xact_rollback`; timeouts: delta do log do servidor.
- Recursos: delta de `blks_hit`, `blks_read`, `temp_bytes`; amostragem de CPU/memória do contêiner a cada 0,5 s em uma execução de 100 clientes.
- Justificativa das repetições: a variância observada entre execuções (especialmente deadlocks) é alta; 3 repetições permitem mediana e faixa. O baseline ingênuo custa até ~97 s por execução patológica, por isso 3 execuções + histórico da Phase Zero.

Caveat: `pgbench` reporta **média**; os percentis vêm do log. Em execuções abortadas, o log contém apenas transações concluídas e o resumo pode subcontar falhas; `xact_rollback` é a fonte autoritativa de abortos.

## 3. Resultados por cenário (mediana das 3 repetições)

Fonte: `evidence/logs/bench-analysis.md`.

| Cenário | Clientes | p50 | p95 | p99 | máx | Deadlocks | Resultados |
|---|---:|---:|---:|---:|---:|---:|---|
| mesma agenda | 1 | 3,3 | 4,1 | 6,4 | 241,5* | 0 | 1 aceita, 299 conflitos |
| mesma agenda | 10 | 29,9 | 39,1 | 53,8 | 64,3 | 0 | 1 aceita, 299 conflitos |
| mesma agenda | 25 | 78,9 | 119,1 | 140,2 | 151,4 | 0 | 1 aceita, 299 conflitos |
| mesma agenda | 50 | 161,8 | 283,0 | 287,3 | 299,8 | 0 | 1 aceita, 299 conflitos |
| mesma agenda | 100 | 350,2 | 610,5 | 634,3 | 651,4 | 0 | 1 aceita, 299 conflitos |
| profissionais distintos | 100 | 65,5 | 106,4 | 119,8 | 130,8 | 0 | 10 aceitas, 290 conflitos por rep |
| organizações distintas | 100 | 329,1 | 549,2 | 550,7 | 551,8 | 0 | 2 aceitas, 298 conflitos por rep |
| transferência A↔B | 50 | 192,8 | 400,3 | 412,5 | 416,4 | 0 | 50 movidas por rep |
| reserva vs. bloqueio | 50 | 180,2 | 360,0 | 372,9 | 376,6 | 0 | 1 aceita, 49 conflitos por rep |
| cancelamento da mesma reserva | 50 | 119,5 | 213,6 | 222,3 | 224,0 | 0 | 1 cancelada, 49 já terminais |
| cancelamento de reservas distintas | 50 | 175,3 | 294,7 | 305,2 | 309,4 | 0 | 50 canceladas por rep |
| reagendamento para o mesmo alvo | 50 | 146,1 | 270,0 | 280,5 | 282,7 | 0 | 1 movida, 49 preservadas |
| reagendamento para alvos distintos | 50 | 147,7 | 275,8 | 286,7 | 289,1 | 0 | 50 movidas por rep |
| idempotência (mesma chave) | 100 | 341,4 | 559,4 | 572,0 | 587,3 | 0 | 1 criada, 299 replays por rep |
| recuperação após falhas | 100 | 385,0 | 755,3 | 792,2 | 802,7 | 0 | 100 aceitas por rep |
| ingênua (sem advisory lock) | 100 | 40,7 | 64,4 | 64,9 | 65,0 | 0 | 1 aceita, 99 conflitos por rep |

\* O máximo da carga 1 tem outlier de ~241 ms em uma repetição (aquecimento/conexão); p50/p95/p99 não são afetados. É um exemplo de por que máximo não deve ser confundido com percentil.

## 4. Leitura dos resultados

1. **Invariante**: todas as execuções terminaram com `active_overlaps = 0`. Nunca houve duas ocupações ativas sobrepostas.
2. **Determinismo de conflito**: a estratégia serializada produziu sempre 1 vencedora e N−1 respostas limpas de conflito no mesmo recurso.
3. **Escala por profissional**: com 10 profissionais, 100 clientes produziram 10 aceitas (1 por profissional) e p95 de ~106 ms, muito melhor que os ~610 ms da mesma agenda. O lock é por profissional, não global.
4. **Custo da serialização**: no mesmo profissional, p95 cresce de ~4 ms (1 cliente) para ~610 ms (100). É fila, não deadlock; throughput estável (~220–1.240 tps conforme o cenário).
5. **Isolamento entre organizações**: 2 organizações com o mesmo `provider_id` e o mesmo horário aceitaram 1 reserva cada; nenhuma falsa exclusão cruzada.
6. **Transferências**: 50 transferências bidirecionais serializadas por X(org), todas concluídas, p95 ~400 ms.
7. **Reagendamento conflitante**: 1 moveu; 49 mantiveram a reserva original (`conflict_preserved`). Nunca uma reserva foi destruída.
8. **Cancelamento**: idempotente; 1 cancelou e as demais viram estado terminal.
9. **Idempotência**: 1 criação e 299 replays com o mesmo identificador.
10. **Recuperação**: 100 reservas aceitas após falhas.

## 5. Global vs. comum (shared/exclusive)

Execução: 1 cliente global (bloqueio de 10 profissionais, `pg_sleep(400ms)` após X(org)) iniciado 0,3 s antes de 50 clientes de reserva.

| Repetição | Global | Reservas | Latência global | p95 das reservas | Deadlocks |
|---|---|---|---|---|---|
| 1 | aceita | 200 conflitos | 413 ms | 138 ms | 0 |
| 2 | aceita | 200 conflitos | 411 ms | 137 ms | 0 |
| 3 | aceita | 200 conflitos | 413 ms | 148 ms | 0 |

As reservas esperaram o lock exclusivo da organização (p95 inclui a espera) e nenhuma sobrepôs ao bloqueio. O pedido X enfileirou novas S atrás dele (sem starvation observada). Log: `evidence/logs/global-race.log`.

## 6. Reservas vs. bloqueios

- **Ledger único**: bloqueio sobre reserva existente → rejeitado.
- **Constraints independentes**: o mesmo bloqueio em outra tabela com sua própria EXCLUDE → aceito coexistindo com a reserva.
- **Concorrência**: 25 reservas + 25 bloqueios no mesmo slot → 1 aceita, 49 conflitos, 0 deadlocks, 3 repetições.

## 7. Deadlocks, timeouts e falhas

| Experimento | Resultado |
|---|---|
| Estratégia serializada (todas as execuções) | 0 deadlocks observados |
| Estratégia ingênua (AH-GOV-001, 3 execuções) | 0 deadlocks; 1 aceita + 99 conflitos |
| Estratégia ingênua (Phase Zero, mesma técnica) | até 99 deadlocks e 97 s; 1 aceita |
| Upgrade inseguro S→X (duas sessões) | deadlock detectado; 1 sessão abortada |
| `lock_timeout=500ms` com lock retido | erro 55P03; retry após liberação funcionou |
| Conexão terminada no meio da transação | 0 linhas parciais; retry criou 1 reserva |
| Falha simulada no meio (100 clientes × 3) | 100 rollbacks por execução; 0 linhas; recuperação 100/100 |

**Não se declara ausência universal de deadlocks.** A evidência mostra que o protocolo serializado não os produziu nas execuções registradas; a constraint sozinha é imprevisível.

## 8. Consumo de recursos

- Amostragem do contêiner durante `same-100`: **4,4–4,5% de CPU**, memória de **47 MB a 284 MB**.
- `blks_hit`: 50–87 mil por execução de 100 clientes; `blks_read`: 1–6; `temp_bytes`: 0.
- Nenhum timeout de statement nas execuções normais.
- Limitação: amostragem grosseira; não substitui métricas de produção.

## 9. Limitações

1. Nível SQL: funções PL/pgSQL simulam a seção crítica; não há middleware HTTP, autorização real ou pool da aplicação.
2. Uma máquina, 16 CPUs, contêiner; sem latência de rede, disco lento, réplica ou failover.
3. Percentis de transações concluídas; em execuções abortadas, a cauda de falhas é contada separadamente.
4. Três repetições; sem intervalos de confiança formais.
5. Deadlocks são não determinísticos.
6. A carga de leitura de disponibilidade foi medida separadamente (0,393 ms para 73 mil ocupações, Phase Zero; não repetida nesta operação).
7. Nenhum teste de navegador ou de acessibilidade.

## 10. Veredito

O protocolo de locks com S/X organizacional e ordem total **passou** nas cargas de 1 a 100 clientes para os cenários do MVP, sem sobreposição e sem deadlocks observados. O mecanismo anterior (constraint apenas) permanece **reprovado como estratégia de experiência** sob contenção, mas **aprovado como defesa final de integridade**.
