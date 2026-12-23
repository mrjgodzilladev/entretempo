# 03 — Lock Protocol (G2)

**Operação**: AH-GOV-001 · **Status**: proposto e provado em laboratório; não promovido a código de produto nesta operação.

## 1. Problema

O protocolo anterior da Phase Zero usava um advisory lock por profissional, mas não definia o comportamento de operações organizacionais e multi-profissional. O proprietário apontou a condição decisiva:

> Um lock reservado para `provider_id = 0` não conflita automaticamente com locks de outros profissionais.

**Isso está correto.** Advisory locks com chaves diferentes não se bloqueiam. Se uma operação global tomar `(org, 0)` e uma reserva tomar `(org, 5)`, elas correm em paralelo. A chave `0` só serializa operações globais **entre si**. Para excluir operações comuns durante uma operação global, é preciso um lock **compartilhado** nas comuns e **exclusivo** nas globais, na mesma chave da organização.

## 2. Espaço de chaves

Forma única: `pg_advisory_xact_lock[_shared](int4 organization_id, int4 resource_id)`.

| Componente | Valor | Regra |
|---|---|---|
| `organization_id` | id da organização | nunca 0 em produção; no laboratório 1 e 2 |
| `resource_id = 0` | organização | reservado ao lock organizacional (S ou X) |
| `resource_id = 1..N` | profissional | sempre exclusivo |

Regras:
- Uma só forma de advisory lock no código (dois inteiros). Nunca misturar com a forma `bigint`.
- O lock é **transaction-scoped** (`_xact_`), liberado no commit/rollback. Nunca usar a variante de sessão em request.
- Chaves incluem a organização: duas organizações no mesmo banco não se bloqueiam.

## 3. Modos

| Operação | Lock organizacional | Locks de profissional |
|---|---|---|
| Comum (reserva, bloqueio, cancelamento, reagendamento no mesmo profissional) | **S** (compartilhado) | X do profissional envolvido |
| Global (bloqueio de todos os profissionais, feriado materializado) | **X** (exclusivo) | X de todos, em ordem crescente |
| Multi-profissional (transferência A→B, série) | **X** (exclusivo) | X dos envolvidos, em ordem crescente |
| Worker de outbox | nenhum | nenhum (lease da linha) |

Por que X nas multi-profissional: o conjunto de profissionais envolvidos é descoberto dentro da transação (ex.: a reserva pode ter mudado de dono). Com X organizacional, nenhuma operação comum roda ao mesmo tempo, então o conjunto é estável. Alternativa otimista (S + lock set e abortar se mudar) fica para P1 se houver volume.

## 4. Hierarquia de locks

```
L0  organização (S ou X)                      -- sempre o primeiro
L1  profissional(is) (X)                      -- ordem crescente de provider_id
L2  reserva(s) (FOR UPDATE)                   -- ordem crescente de booking_id
L3  gravações: occupancy, idempotency, outbox, audit
L4  locks implícitos: row locks, FK KEY SHARE, speculative insertion
```

## 5. Invariantes

- **LK-1** Toda chave inclui `organization_id`.
- **LK-2** Uma única forma de advisory lock no código.
- **LK-3** Operação comum adquire S(org) **antes** de qualquer lock de profissional.
- **LK-4** Operação global/multi-profissional adquire X(org) **antes** de qualquer lock de profissional.
- **LK-5** Locks de profissional em ordem crescente.
- **LK-6** Locks de reserva somente depois de todos os L1, em ordem crescente.
- **LK-7** Nunca fazer upgrade S→X na mesma chave dentro da transação.
- **LK-8** Nunca esperar por advisory lock segurando row lock.
- **LK-9** Só locks `_xact_`; nenhum lock de sessão em request.
- **LK-10** Nenhum unlock manual; commit/rollback libera.
- **LK-11** Retry recomeça a transação inteira, com idempotência.
- **LK-12** Todo escritor (app, scripts, jobs, módulos futuros) usa o helper `withProviderLock`; a constraint protege integridade, não latência.
- **LK-13** `resource_id = 0` é reservado; IDs de profissional começam em 1.

## 6. Matriz de operações

| Operação | L0 | L1 | L2 | Observações |
|---|---|---|---|---|
| Criar reserva (pública/admin/recepção) | S | X(provider) | — | idempotência na mesma transação |
| Criar bloqueio de 1 profissional | S | X(provider) | — | mesmo ledger da reserva |
| Cancelar | S | X(provider) | X(booking) | relê estado após lock |
| Reagendar mesmo profissional | S | X(provider) | X(booking) | novo intervalo antes de liberar o antigo |
| Transferir A→B | X | X(min), X(max) | X(booking) | conjunto estável sob X |
| Bloqueio organizacional | X | X(1..N asc) | — | all-or-nothing |
| Feriado materializado | X | X(1..N asc) | — | idem |
| Concluir / no-show | S | X(provider) | X(booking) | mantém ocupação |
| Ajustar duração | S | X(provider) | X(booking) | revalida conflito |
| Desativar profissional | S | X(provider) | — | não apaga histórico |
| Alterar serviço/buffers | S ou X | X(afetados asc) | — | decidir na implementação; se afetar N, X(org) |
| Worker de outbox | — | — | lease da linha | sem SMTP dentro de transação |
| Replay idempotente | S* | X(provider)* | — | *só se precisar revalidar; leitura da chave pode bastar |
| Série recorrente (P1) | X | X(1..N asc) | X(bookings asc) | ordem total |

## 7. Por que não há deadlock (esboço)

Hipótese: se todas as transações adquirem locks em uma ordem total consistente, não existe ciclo de espera.

1. L0 vem antes de L1; L1 em ordem crescente; L2 depois; L4 implícitos depois.
2. Upgrades S→X são proibidos (LK-7).
3. Nenhuma transação espera por um lock de nível menor segurando um de nível maior (LK-6/LK-8).

Casos:
- **Duas transferências opostas A→B e B→A**: ambas tomam X(org) primeiro; serializam em L0. Sem ciclo.
- **Global vs. reserva**: reserva segura S(org) e X(provider). Global espera X(org) até todas as S liberarem. Enquanto global espera, novas reservas enfileiram atrás do pedido X (observado: 200 reservas conflitaram após o global). Global nunca segura provider antes de X(org). Sem ciclo.
- **Cancelamento vs. transferência**: transferência precisa X(org); cancelamento precisa S(org). Serializam em L0 antes de qualquer provider.
- **Cancelamento vs. reagendamento no mesmo profissional**: ambos S(org) e X(provider); serializam em L1 e depois em L2. A segunda relê o estado.
- **Duas reservas no mesmo profissional**: serializam em L1; a segunda vê a ocupação.
- **Reserva vs. bloqueio**: mesmo L1 e mesmo ledger.
- **Worker vs. cancelamento**: worker não toma L1/L2; usa lease. A janela residual está em `05-OUTBOX-VALIDATION.md`.

O argumento cobre o protocolo. **Não** cobre escritores que o ignorem (ver §11).

## 8. Upgrade inseguro: prova

Experimento `04-lock-edge-cases.sh` (L1), duas sessões:

```
A: BEGIN; pg_advisory_xact_lock_shared(1,0); pg_sleep(1); pg_advisory_xact_lock(1,0); ...
B: BEGIN; pg_advisory_xact_lock_shared(1,0); pg_sleep(1); pg_advisory_xact_lock(1,0); ...
```

Resultado real:

```
B: ERROR:  deadlock detected
DETAIL: Process ... waits for ExclusiveLock on advisory lock [16384,1,0,2]; blocked by process ...
```

Uma sessão abortou. O protocolo proíbe o upgrade; uma operação global deve pedir X desde o início. O experimento L2 (X desde o início) completou as duas sem deadlock.

## 9. Escopo de transação, pool e múltiplas instâncias

- O lock pertence à transação/backend. A mesma conexão deve executar lock e trabalho; pool em modo transação é compatível; pool em modo statement não.
- Múltiplas instâncias da aplicação coordenam pelo banco: os advisory locks são visíveis a todas. O laboratório usa dezenas de conexões independentes, o que equivale a múltiplos clientes.
- Failover: locks não são replicados. A conexão cai, a transação aborta, o cliente repete com idempotência. A exclusion constraint no novo primário continua valendo.
- Não há lock distribuído fora do PostgreSQL (sem Redis/ZooKeeper) no MVP.

## 10. Timeout, rollback e recuperação

| Parâmetro | Valor proposto |
|---|---|
| `lock_timeout` | 3 s |
| `statement_timeout` | 10 s |
| `idle_in_transaction_session_timeout` | 15 s |
| Retry | 3 tentativas com jitter para 40001/40P01 |
| Timeout de lock (55P03) | 503 com `Retry-After`, sem retry cego |

Prova (L3): uma sessão segurou X(1,5); a segunda com `lock_timeout=500ms` recebeu `canceling statement due to lock timeout`; após a liberação, o retry adquiriu o lock. Rollback é automático no erro.

## 11. Locks implícitos do PostgreSQL

- `INSERT` em `occupancy` toma lock de inserção especulativa no índice de exclusão e `KEY SHARE` nas linhas referenciadas por FK (`booking`, `professional`).
- `UPDATE booking` toma lock exclusivo da linha.
- Regra: **advisory locks sempre antes de row locks e FKs** (LK-6/LK-8). Nunca pedir um novo advisory depois de um row lock.
- A constraint sozinha pode deadlockar entre inserções concorrentes (observado na Phase Zero: 99 deadlocks; o detector aborta 1/s). O advisory lock evita o convoy.
- Motivo: speculative insertion waits formam cadeias; o deadlock detector as resolve lentamente.

## 12. Caminhos de escrita que podem burlar o protocolo

1. `psql` manual em produção.
2. Scripts de migração/administração.
3. Jobs futuros (limpeza, importação).
4. Módulos novos que acessem `occupancy` diretamente.
5. Restore de backup durante operação.

Controles propostos: helper único no repositório, revisão de código, checagem de fronteiras, permissões de banco que neguem escrita direta ao papel da aplicação fora do helper (idealmente função `SECURITY DEFINER` ou repositório único), documentação de operação, e a constraint como última defesa (integridade sempre; latência não).

## 13. Reservas vs. bloqueios: prova

A POC (`03-proofs.sql`) mostrou:

- **Ledger único**: reserva 09:00–10:00 e bloqueio 09:30–10:30 no mesmo profissional → bloqueio rejeitado (`unified-ledger-blocks-overlap = pass`).
- **Constraint independente**: o mesmo bloqueio inserido em `block_separate` (com sua própria EXCLUDE) foi aceito, coexistindo com a reserva (`independent-constraints-allow-overlap = pass`).

**Conclusão**: constraints em tabelas diferentes não se veem. É obrigatório um ledger único (ou mecanismo equivalente que force a interseção sob a mesma constraint).

## 14. Riscos residuais

| Risco | Residual | Mitigação |
|---|---|---|
| Escritor fora do protocolo | Médio | revisão, permissões, helper, constraint |
| Latência sob alta contenção no mesmo profissional | Médio | serialização é o preço da previsibilidade; 621 ms médios com 100 clientes |
| Operação global bloqueia o profissional por 400 ms–1 s | Baixo | rara; hold só no teste |
| Upgrade acidental no futuro | Baixo | teste de revisão + proibição documentada |
| Erro na ordem de locks em módulo novo | Médio | testes de interleaving no CI |
| Failover com lock perdido | Baixo | retry + idempotência |

## 15. Veredito

O protocolo, **com S/X organizacional e ordem total**, protege as operações conflitantes conhecidas do MVP, incluindo reservas, bloqueios, cancelamentos, reagendamentos e transferências entre profissionais. A versão anterior estava incompleta para multi-profissional e para o worker. A exclusion constraint permanece a última linha de defesa.

Promoção a código de produto: **autorizada apenas dentro de M1 como helper/contrato, não como motor de reservas** (M2). Nenhuma implementação de booking foi feita nesta operação.
