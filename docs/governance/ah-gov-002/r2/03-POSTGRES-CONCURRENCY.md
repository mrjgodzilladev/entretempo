# 03 — Integridade PostgreSQL e Concorrência (G3, Frente C)

**Prioridade desta operação.** Todo experimento R2 usou PostgreSQL 18.7 real
(contêiner próprio, porta 55451). SQLite e mocks não foram usados. A verificação
não se limita à resposta da API: cada cenário consultou o banco com o papel
`ah_owner` para contar ocupações ativas, sobreposições, reservas confirmadas e
divergências entre `booking.occupied` e `occupancy.during`.

## 1. Comparação das estratégias

| Estratégia | Correção | Simplicidade | Contenção | Deadlocks | Retry | Desempenho | Manutenção | Veredito |
|---|---|---|---|---|---|---|---|---|
| **C1** `EXCLUDE` com `tstzrange` + GiST + `btree_gist` | garantida pelo banco | média (DDL pequena) | insert conflitante espera o índice | não gera ciclo sozinho | nenhum | adequado | baixa | **adotada como garantia final** |
| **C2** advisory locks explícitos (S/X por organização, X por profissional) | garante serialização e ordem | média | alta no mesmo profissional | evitados por ordem total e proibição de upgrade | nenhum | p95 215 ms com 100 clientes no mesmo slot | exige disciplina de helper | **adotada como serialização** |
| C3 SERIALIZABLE | correta com retry | alta complexidade de retry | conflitos de serialização sob carga | possível | obrigatório | pior sob alta contenção | alta | não adotada: sem necessidade demonstrada |
| C4 slots predefinidos | rígida | baixa, mas só para grade fixa | linha por slot | baixa | nenhum | boa | baixa, porém limita duração variável, buffers e overrides | não se adequa ao domínio atual |
| C5 só checagem aplicacional antes do insert | **incorreta** | baixa | baixa | baixa | nenhum | boa | baixa | **rejeitada**: janela de corrida |

### Por que C1 + C2

- A checagem de disponibilidade seguida de INSERT é um *check-then-act*: duas transações podem ver o slot livre. Sem serialização, ambas inserem. **Não presumo isso: a prova direta abaixo mostra a constraint rejeitando a segunda.**
- C2 reduz conflito e mantém ordem total de aquisição; C1 garante a integridade mesmo se um caminho futuro esquecer o lock.
- C3 resolveria sem locks, mas exige retry de toda a transação e aumenta falhas sob contenção; o protocolo S/X já demonstrou 0 deadlocks nos cenários testados.
- C4 não modela buffers nem serviços de duração variável sem slots por combinação.

## 2. Estrutura real

```sql
CREATE TABLE occupancy (
  organization_id bigint ...,
  provider_id     bigint ...,
  during          tstzrange NOT NULL,
  kind            text CHECK (kind IN ('booking','block','hold')),
  booking_id      bigint REFERENCES booking(id),
  block_id        bigint REFERENCES block(id),
  released_at     timestamptz,
  CONSTRAINT occupancy_no_overlap EXCLUDE USING gist (
    organization_id WITH =, provider_id WITH =, during WITH &&
  ) WHERE (released_at IS NULL)
);
CREATE INDEX occupancy_lookup ON occupancy USING gist (organization_id, provider_id, during)
  WHERE released_at IS NULL;
```

- `tstzrange` com limite **`[)`** (inclusive no início, exclusivo no fim): adjacência não conflita.
- `btree_gist` permite `=` em `bigint` junto com `&&` no mesmo índice GiST.
- `WHERE released_at IS NULL`: cancelar é `UPDATE released_at`, liberando a vaga sem apagar histórico.
- Uma única tabela de ocupação: reserva e bloqueio competem pela mesma constraint.
- `isempty` é proibido por `CHECK`; não há intervalo negativo.

## 3. Prova direta da constraint

Log: `evidence/12-exclusion-direct-proof.log`.

Duas sessões concorrentes inseriram sem consultar disponibilidade:

```
A: INSERT [09:00,10:00)  → sucesso; pg_sleep(2); COMMIT
B: INSERT [09:30,10:30)  → espera A; ERROR: conflicting key value violates
   exclusion constraint "occupancy_no_overlap" (23P01)
```

Isso demonstra o que a comparação C5 não garante: a segunda transação é
rejeitada mesmo tendo "decidido" inserir sem checagem prévia.

## 4. Cenários concorrentes exigidos

Legenda: **R2** = reexecutado nesta rodada com verificação no banco; **ANTERIOR**
= evidência registrada em AH-GOV-001/AH-GOV-002 anterior, não reexecutada;
**PARCIAL** = coberto só em parte; **NÃO** = não executado.

| # | Cenário | Estado R2 | Evidência |
|---|---|---|---|
| 1 | Dois clientes no mesmo horário | **R2** | `TestR2SameSlot`; HTTP `book_same-100` |
| 2 | Dez solicitações simultâneas | **R2** | 10 clientes → 1 aceita, 9 conflitos |
| 3 | Cinquenta solicitações | **R2** | 50 → 1/49; HTTP 50×2 instâncias |
| 4 | Cem solicitações | **R2** | 100 → 1/99; HTTP 100 → 1×201 + 99×409 |
| 5 | Horários parcialmente sobrepostos | **R2** | offsets 1/15/29 min → conflito |
| 6 | Adjacentes sem sobreposição | **R2** | 09:00–09:30 + 09:30–10:00 aceitos |
| 7 | Serviços de durações distintas | **PARCIAL** | suíte anterior usa 60/45/30 com buffers; R2 usa 30 min |
| 8 | Cancelamento simultâneo com nova reserva | **R2** | 6 rondas alternando ordem |
| 9 | Reagendamento concorrente | **R2** | A↔B, 5 rondas |
| 10 | Bloqueio administrativo concorrente | **R2** | bloqueio global × 10 reservas, 6 rondas |
| 11 | Operações repetidas | **R2** | idempotência 50 e 100×2; cancelamento repetido |
| 12 | Interrupção de conexão após solicitação | **ANTERIOR** | laboratório AH-GOV-001/AH-GOV-002 anterior |
| 13 | Erro antes do commit | **R2** | conflitos com rollback; invariantes 0 violações |
| 14 | Erro após commit antes da resposta | **PARCIAL** | replay Go/HTTP sim; corte real de processo não injetado |
| 15 | Múltiplas instâncias da API | **R2** | 2 processos (18080/18081), mesmo banco, 3 rondas finais |

## 5. Resultados R2 (serviço e banco)

Logs: `evidence/final/03-r2-concurrency.log`, `evidence/10-r2-concurrency-after-fixes.log`.

| Experimento | Resultado | Invariantes no banco |
|---|---|---|
| 10 clientes, mesmo slot | 1 aceita, 9 conflitos, 0 outros erros | 1 ocupação ativa; 0 sobreposições |
| 50 clientes, mesmo slot | 1 / 49 / 0 | idem |
| 100 clientes, mesmo slot | 1 / 99 / 0 | idem |
| 50 clientes, mesma chave de idempotência | 1 criada + 49 replays, mesmo `booking_id` | idem |
| 50 clientes, chaves distintas, mesmo slot | 1 / 49 | idem |
| Cancelamento × 10 reservas, cancelamento primeiro | 1 nova aceita | ocupação ativa = aceitas |
| Cancelamento × 10 reservas, reservas primeiro | 0 novas | ocupação ativa = 0 |
| Reagendamento A↔B | ambos falham por conflito | A e B nos horários originais |
| Bloqueio global primeiro | bloqueio vence (3 profissionais), 0 reservas | sem sobreposição |
| Reserva primeiro | 1 reserva vence, bloqueio falha com 23P01 | sem sobreposição |

Consultas de invariante usadas (todas retornaram 0 violações): pares de ocupação
ativa sobrepostos; reserva confirmada sem ocupação; `during` diferente de
`occupied`; ocupação ativa de reserva não confirmada; ocupação liberada de
reserva confirmada; duas ocupações ativas para a mesma reserva.

## 6. Resultados HTTP (binário real, pool 50, uma máquina)

| Cenário | N | p50 | p95 | p99 | Desfecho |
|---|---|---:|---:|---:|---|
| Reservar o mesmo slot | 100 | 160 ms | 215 ms | 218 ms | 1×201, 99×409 |
| Idempotência (mesma chave, 2 requisições/cliente) | 200 | 93 ms | 138 ms | 145 ms | 1×201, 199×200 |
| Duas instâncias no mesmo slot | 100 | — | — | — | 1×201, 1×200 replay, 98×409; 0 sobreposições |

Sem deadlocks, timeouts, panics ou erros de banco nesses logs. Percentis são do
cliente, com amostra pequena; não são promessa de desempenho universal.

## 7. Tratamento de falhas

| Falha | Mapeamento | Resposta |
|---|---|---|
| 23P01 exclusão | `ErrConflict` | 409 |
| 40001 serialização / 40P01 deadlock | `ErrRetry` | 503 "temporarily unavailable; retry" |
| 55P03 lock timeout | `ErrLockTimeout` | 503 |
| 08*, 53300, 57P03, `ConnectError` | `ErrUnavailable` | 503 |
| timezone/entrada inválida | `ErrInvalidInput` | 400 |

Não há retry automático no servidor. Retry é decisão do cliente, e a criação usa
idempotência para que a repetição não duplique. Retry cego de 23P01 ou de
validação não é feito.

## 8. Desempenho, índices e manutenção

- Índice GiST parcial cobre exatamente a consulta de ocupação ativa por
  organização/profissional/período.
- A contenção no mesmo profissional é serializada por lock; profissionais
  distintos correm em paralelo (evidência anterior: p95 62 ms com 100).
- O custo dominante com 100 clientes é a fila de locks, não o índice.
- Não há particionamento nem necessidade demonstrada com o volume atual.

## 9. Limitações

- Uma máquina, sem latência de rede, sem failover, sem p99.9.
- Isolamento READ COMMITTED; não foi testado SERIALIZABLE em produção.
- Advisory locks não são replicados; após failover a transação aborta e o retry
  é do cliente.
- A amostra R2 é menor que a da operação anterior em cenários HTTP.
- A ausência de sobreposição é garantida pela constraint; a ausência de
  deadlock é **observada**, não provada universalmente.

## 10. Conclusão G3

**PASS** nos cenários testados: nenhuma reserva incompatível confirmada foi
produzida; invariantes 0 violações no banco; conflitos responderam 409/503 de
forma coerente. A garantia estrutural é a exclusion constraint; a serialização
é o protocolo S/X. Falhas críticas não foram observadas nesta rodada. G9 segue
pendente.
