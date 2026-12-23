# 13 — Especificação de concorrência (G4)

## 1. Cenários de corrida

| # | Corrida | Recurso disputado |
|---|---|---|
| C1 | duas reservas públicas no mesmo horário/profissional | occupancy do profissional |
| C2 | reserva pública vs. criação manual da recepção | occupancy |
| C3 | reserva vs. bloqueio administrativo | occupancy |
| C4 | cancelamento vs. reagendamento da mesma reserva | linha da reserva + occupancy |
| C5 | duas chamadas com a mesma chave de idempotência | `idempotency_key` |
| C6 | duração ajustada pelo admin vs. reserva seguinte | occupancy |
| C7 | dois workers de e-mail na mesma mensagem | linha da outbox |

## 2. Mecanismos (defesa em camadas)

1. **Constraint de exclusão** (`occupancy_no_overlap`): contrato final do banco; nenhum escritor escapa.
2. **Advisory lock transacional por profissional** (`pg_advisory_xact_lock(namespace, provider_id)`): serializa a seção crítica, evita convoy de deadlocks e permite retorno de conflito limpo.
3. **Row lock da reserva** (`SELECT ... FOR UPDATE`) para transições de estado, sempre depois do advisory lock.
4. **Unique key de idempotência** `(scope, key)` + hash do payload.
5. **Retry limitado** apenas para `40001`/`40P01`, com jitter; nunca retry cego após commit ambíguo sem chave de idempotência.

### Ordem de locks (obrigatória)

```
advisory(provider) → booking FOR UPDATE → linhas de occupancy/outbox/audit
```

Nunca adquirir advisory de dois profissionais na mesma transação. Operações que envolvem duas reservas (reagendamento) mantêm o mesmo profissional; se um dia envolverem dois, ordenar por `provider_id` crescente e documentar.

### Isolamento

`READ COMMITTED` (padrão). Justificativa: a constraint + o advisory lock já garantem o invariante; `SERIALIZABLE` adicionaria abortos e retries sem benefício comprovado para o caso unitário. Reavaliar se surgirem operações multi-linha complexas.

## 3. Fluxo transacional de criação

```
BEGIN;
  SELECT pg_advisory_xact_lock(4242, :provider_id);
  -- revalidar serviço/profissional/regras ativos
  -- calcular occupied = [start - buf_before, end + buf_after)
  SELECT 1 FROM occupancy
   WHERE provider_id=:p AND released_at IS NULL AND during && :occupied;  -- fast path
  IF encontrou: ROLLBACK; RETURN 409 + slots alternativos
  INSERT INTO idempotency_key ... ON CONFLICT DO NOTHING;  -- se conflito, comparar hash
  INSERT INTO booking ...;
  INSERT INTO occupancy(provider_id, during, kind, booking_id) VALUES (...);
  INSERT INTO outbox_message(...);
  INSERT INTO audit_log(...);
COMMIT;
-- se exclusion_violation ou deadlock: retry/409 conforme política
```

A checagem `SELECT` é apenas caminho rápido; a garantia é a constraint.

## 4. Evidência experimental (PostgreSQL 18.7, 16 CPUs, pgbench)

### Estratégia ingênua: apenas exclusion constraint

| Cenário | Clientes | Deadlocks no servidor | Transações falhas | Aceitas | Conflitos | Latência média |
|---|---:|---:|---:|---:|---:|---:|
| race-10 (execução extra) | 10 | **9** | **9** | 1 | 0 | **9 s** |
| race-32 (execução final) | 32 | 0 | 0 | 1 | 31 | 58 ms |
| race-50 (execução final) | 50 | 0 | 0 | 1 | 49 | 27 ms |
| race-100 (execução final) | 100 | **99** | **99** | 1 | 0 | **97 s** |
| race-32 (execução anterior) | 32 | **31** | **31** | 1 | 0 | **31 s** |
| race-50 (execução anterior) | 50 | **49** | **49** | 1 | 0 | **47 s** |
| race-providers | 32 | 0 | 0 | 32 | 0 | ~19 ms |
| race-block (16 reservas + 16 bloqueios) | 32 | **31** | **31** | 1 | 0 | **31 s** |

**Interpretação:** o invariante nunca foi violado (`active_overlaps = 0` em todos os casos), mas o detector de deadlock do PostgreSQL aborta um processo por segundo (`deadlock_timeout = 1s`), produzindo convoy e latências de dezenas de segundos. A falha é de experiência/robustez, não de integridade.

### Estratégia serializada: advisory lock + checagem + constraint

| Cenário | Clientes | Deadlocks | Falhas | Aceitas | Conflitos | Latência média |
|---|---:|---:|---:|---:|---:|---:|
| serialized-10 | 10 | 0 | 0 | 1 | 9 | 58 ms |
| serialized-32 | 32 | 0 | 0 | 1 | 31 | 177 ms |
| serialized-50 | 50 | 0 | 0 | 1 | 49 | 277 ms |
| serialized-100 | 100 | 0 | 0 | 1 | 99 | 621 ms |

**Conclusão:** serialização por profissional elimina deadlocks e entrega resultado determinístico (1 vencedor, N−1 conflitos limpos). O custo é latência linear no número de concorrentes do mesmo profissional; aceitável para o porte alvo.

## 5. Outras provas executadas

| Prova | Resultado |
|---|---|
| Intervalos adjacentes [09,10) + [10,11) | ambos aceitos |
| Buffer 15 min após 09:00–10:00 vs. reserva 10:00 | conflito corretamente rejeitado |
| Cancelamento libera horário | nova reserva aceita |
| Reagendamento válido | occupancy movida |
| Reagendamento conflitante | conflito; reserva original preservada |
| Durações inválidas (zero/negativa) | rejeitadas |
| Disponibilidade desatualizada na tela | segunda reserva rejeitada no commit |
| Idempotência 32× mesma chave | 1 criada + 31 replays, mesmo booking id |
| Chave reutilizada com payload diferente | rejeitada |
| Conexão morta durante confirmação (`pg_terminate_backend`) | 0 reserva parcial; retry com mesma chave → 1 reserva |
| Dois workers na outbox | 32 mensagens enviadas, 32 registros exactly-once |

## 6. Política de resposta ao cliente

- Conflito: `409 BOOKING_CONFLICT` com `alternatives: [...]` (consulta após rollback).
- Chave reutilizada: `422 IDEMPOTENCY_KEY_REUSE`.
- Retry interno esgotado: `503` com `Retry-After` e request id.
- Nunca expor SQL, constraint name ou dados de outro cliente.

## 7. Timeouts propostos (validar na implementação)

| Parâmetro | Valor inicial proposto |
|---|---|
| `lock_timeout` | 3 s |
| `statement_timeout` | 10 s |
| `idle_in_transaction_session_timeout` | 15 s |
| Tentativas de retry | 3, com jitter |

## 8. Limitações das provas

- Nível de banco (`psql`/`pgbench`), não HTTP ponta a ponta.
- Uma única máquina, 16 CPUs, container Podman; não representa produção.
- O deadlock é não determinístico; as duas execuções são registradas.
- Não houve teste com latência de rede, disco lento ou failover.
- A POC não implementa a aplicação real; funções PL/pgSQL simulam a seção crítica.
