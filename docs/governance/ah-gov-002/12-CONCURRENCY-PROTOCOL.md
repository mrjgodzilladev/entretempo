# 12 — Concurrency Protocol (M2)

Atualiza e substitui, onde divergir, `ah-gov-001/03-LOCK-PROTOCOL.md`.

## 1. A condição do proprietário

> Um lock reservado para `provider_id = 0` não conflita automaticamente com locks de outros profissionais.

Confirmado. Locks advisory só conflitam na mesma chave. A versão anterior usava `(org, 0)` apenas em operações globais; operações comuns não tomavam a chave 0. A correção é usar **lock compartilhado** nas comuns e **exclusivo** nas globais, na mesma chave da organização:

- Comum: `pg_advisory_xact_lock_shared(org, 0)` + `pg_advisory_xact_lock(org, provider)`.
- Global/multi-profissional: `pg_advisory_xact_lock(org, 0)` antes de qualquer provider.

Isso é um leitor-escritor clássico: várias operações comuns em paralelo; globais excluem todas.

## 2. Espaço de chaves

`pg_advisory_xact_lock[_shared](int4 organization_id, int4 resource_id)`

- `resource_id = 0`: organização (S para comum, X para global).
- `resource_id = 1..N`: profissional (sempre X).
- Uma única forma (dois inteiros); nunca misturar com a forma `bigint`.
- Locks sempre transacionais (`_xact_`), nunca de sessão.

## 3. Hierarquia

```
L0 organização (S comum | X global/multi)
L1 profissional(is) (X, crescente)
L2 reserva(s) (FOR UPDATE, booking.id crescente)
L3 gravações (occupancy, idempotency, outbox, audit)
L4 locks implícitos (row locks, FK KEY SHARE, speculative insertion)
```

## 4. Invariantes

- **LK-1** chaves incluem organização.
- **LK-2** uma única forma de advisory lock.
- **LK-3** comum adquire S(org) antes de qualquer provider.
- **LK-4** global/multi adquire X(org) antes de qualquer provider.
- **LK-5** providers em ordem crescente.
- **LK-6** reservas após todos os providers, em ordem crescente.
- **LK-7** nunca upgrade S→X na mesma transação.
- **LK-8** nunca esperar advisory segurando row lock.
- **LK-9** só locks `_xact_`.
- **LK-10** sem unlock manual.
- **LK-11** retry recomeça a transação inteira, com idempotência.
- **LK-12** todo escritor usa o mesmo helper; constraint é defesa final.
- **LK-13** `resource_id = 0` reservado; providers começam em 1.

## 5. Matriz de operações

| Operação | L0 | L1 | L2 |
|---|---|---|---|
| Criar reserva | S | X(provider) | — |
| Criar bloqueio | S | X(provider) | — |
| Cancelar | S | X(provider) | X(booking) |
| Reagendar mesmo profissional | S | X(provider) | X(booking) |
| Transferir A→B | X | X(min), X(max) | X(booking) |
| Bloqueio global | X | X(1..N asc) | — |
| Concluir/no-show | S | X(provider) | X(booking) |
| Worker de outbox | lease da linha | — | — |

## 6. Por que não há deadlock (esboço)

Ordem total de aquisição + proibição de upgrade ⇒ sem ciclo de espera.

- Duas transferências opostas: ambas tomam X(org) primeiro; serializam.
- Global vs. comum: comum segura S(org); global espera X(org) até todas liberarem; novas comuns enfileiram atrás. Global nunca segura provider antes de X(org).
- Cancelar vs. transferir: S vs X na organização serializam antes dos providers.
- Cancelar vs. reagendar: mesmo S(org), mesmo X(provider), depois X(booking); a segunda relê o estado.
- Reserva vs. bloqueio: mesmo L1 e mesmo ledger.

## 7. Upgrade inseguro: prova

Duas sessões fizeram `S(org)` e depois tentaram `X(org)`:

```
B: ERROR: deadlock detected
DETAIL: Process ... waits for ExclusiveLock on advisory lock ... blocked by ...
```

Uma abortou. Regra LK-7 confirmada. A versão correta (X desde o início) completou as duas em sequência.

## 8. Escopo transacional, múltiplas instâncias e recuperação

- O lock pertence à transação/backend; a mesma conexão executa lock e trabalho.
- Advisory locks são visíveis a todas as instâncias no mesmo banco: coordenação entre instâncias comprovada pelos múltiplos clientes do pgbench.
- Failover: a conexão cai, a transação aborta; retry com idempotência. Locks não são replicados.
- `lock_timeout` de 3 s (proposto) evita espera infinita; timeout retornou 55P03 no experimento e o retry após liberação funcionou.
- Rollback automático em erro; nenhuma linha parcial.

## 9. Locks implícitos

- `INSERT` em `occupancy` toma speculative insertion lock e `KEY SHARE` em FKs.
- `UPDATE booking` toma row lock exclusivo.
- Regra: advisory antes de row locks e FKs. Nunca pedir novo advisory depois de row lock.

## 10. Caminhos que podem burlar

SQL manual, scripts de migração, jobs futuros, módulos novos, restore. Controles: helper único, revisão de código, checagem de fronteiras, documentação e a exclusion constraint (integridade sempre; latência não).

## 11. Reservas vs. bloqueios

Prova em `03-proofs.sql`:
- Ledger único: bloqueio sobre reserva → rejeitado.
- Constraints independentes: bloqueio em outra tabela com sua própria EXCLUDE → aceito, coexistindo. **Constraints em tabelas diferentes não são suficientes sem demonstração.**

## 12. Evidência HTTP (M2)

Resumo de `15-HTTP-BENCHMARKS.md`:

- 0 sobreposições ativas após a matriz.
- 0 deadlocks (pg_stat_database).
- 0 lock/statement timeouts, 0 panics no log do servidor.
- Reservas vs. bloqueios: 1 vencedor por repetição.
- Global vs. comum: global aceita; 200 reservas conflitadas; p95 137–148 ms.
- Transferências 50: 600/600 respostas 200, p95 588 ms.
- Cancelamento: 1 cancelado + 49 terminais por repetição.
- Reagendamento: 1 movido + conflitos preservados.

## 13. Limitações

- Benchmarks HTTP em uma máquina, 50 conexões de pool, dados sintéticos.
- Percentis medidos pelo cliente; sem p99.9.
- Sem injeção de latência de rede ou failover.
- Teste de abuso não executado.

## 14. Veredito

**Protocolo aprovado para M2** com S/X organizacional, ordem total e worker por lease. A exclusion constraint permanece a garantia final. Não se declara ausência universal de deadlocks; declara-se ausência observada nas execuções registradas.
