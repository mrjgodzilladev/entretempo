# 05 — Integridade e Concorrência Após as Correções (G-A4, Frente D)

As exclusion constraints existentes foram **mantidas sem alteração**. Nenhum
defeito justificou removê-las.

## 1. Cenários R2 reexecutados (PostgreSQL real)

Log: `evidence/10-integrity-concurrency.log`.

| Cenário | Resultado |
|---|---|
| 10 clientes no mesmo slot | 1 aceita, 9 conflitos |
| 50 clientes | 1 / 49 |
| 100 clientes | 1 / 99 |
| 50 clientes, mesma chave de idempotência | 1 criada + 49 replays |
| Sobreposição parcial / adjacência | rejeitada / aceita |
| Cancelamento × reserva (ambas as ordens) | sem sobreposição; 1 nova quando o cancelamento vence |
| Reagendamento A→B e B→A | ambos conflitam; originais preservadas |
| Bloqueio global × reserva (ambas as ordens) | exatamente um lado vence |
| Alteração de disponibilidade (profissional inativo) | 409, sem reserva |
| Solicitações concorrentes | cobertas pelos itens acima |

Invariantes consultados diretamente no banco: pares de ocupação ativa
sobrepostos, reserva confirmada sem ocupação, `during` ≠ `occupied`, ocupação
ativa de reserva não confirmada, ocupação liberada de reserva confirmada,
ocupações duplicadas. **0 violações em todas as execuções.**

## 2. Evidência da constraint (23P01)

`evidence/11-exclusion-direct-proof.log`: duas sessões inserem intervalos
sobrepostos sem checar disponibilidade; a primeira commita, a segunda recebe

```
ERROR: conflicting key value violates exclusion constraint "occupancy_no_overlap"
```

Isso demonstra a garantia final independente do código de aplicação.

## 3. Duas instâncias HTTP

`evidence/04-multi-instance-booking.log`, 3 rodadas de 50+50 no mesmo slot:

```
200=1 201=1 409=98  ·  overlap_pairs=0  ·  confirmed=1
```

Idempotência HTTP: 200 requisições → **1×201 + 199×200**, 0 sobreposições
(`evidence/http/idem-100x2.json`).

## 4. Conflito de negócio ≠ falha de infraestrutura

- Reserva conflitante: 409 `conflict` (esperado).
- Limite de reagendamento: 409 `conflict` (política).
- Token inválido/expirado: 404 (não revela existência).
- Chave reutilizada com outro payload: 422.
- Falha de conexão/serialização/timeout: 503 `unavailable`.
- Nenhum 409 foi contado como falha de infraestrutura, e nenhum 503 apareceu
  nos cenários de concorrência normais.

## 5. Desempenho observado (uma máquina)

- Reserva no mesmo slot, 100 clientes (limitador em memória, R2): p95 ~215 ms.
- Idempotência, 200 requisições (limitador compartilhado em PostgreSQL,
  pool 20, 002A): p95 ~1,1 s, p50 ~650 ms.
  A diferença é explicada pela idempotência de cada requisição consultar o
  limitador compartilhado na **mesma chave** (um único IP), serializando no
  bucket; não é regressão da reserva nem do ledger.
- `book_same` em duas instâncias: sem 503, sem deadlock.

## 6. O que não se afirma

Não se declara ausência universal de deadlocks. A observação é de cenários
finitos, em uma máquina, com pool limitado. Advisory locks não são replicados;
após failover a transação aborta e o cliente decide o retry.

## 7. Parecer

**PASS**: nenhuma reserva incompatível confirmada; constraint preservada;
invariantes 0 violações; conflitos respondem de forma coerente.
