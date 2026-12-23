# 09 — Booking Domain (M2B)

## 1. Agregados e tabelas

- `organization` (1), `app_user` (equipe), `professional`, `service`, `service_provider`.
- `availability_rule`, `availability_exception`, `holiday`.
- `block` (indisponibilidade administrativa).
- `customer` (mínimo).
- `booking` (agregado raiz) e `occupancy` (ledger de concorrência).
- `booking_token`, `idempotency_key`, `outbox_message`, `audit_log`.

## 2. Invariantes

1. Nenhuma ocupação ativa sobrepõe outra do mesmo profissional/organização.
2. Buffers fazem parte do intervalo ocupado.
3. Disponibilidade exibida não autoriza; o commit revalida.
4. Repetição idempotente não cria nova reserva; payload diferente é rejeitado.
5. Cancelamento libera a ocupação; conclusão/no-show a mantêm.
6. Reagendamento conflitante preserva a reserva original.
7. Bloqueio e reserva respeitam o mesmo ledger.
8. Estados só transitam pela máquina definida.
9. Toda mutação gera auditoria e evento de outbox na mesma transação.
10. Instantes são absolutos; mudança de fuso não os move.

## 3. Operações, pré e pós-condições

### Criar reserva
- **Pré**: profissional ativo, serviço ativo e ofertado, slot disponível nas regras e sem ocupação, ator autorizado (público/recepção/admin/profissional com escopo).
- **Pós**: `booking.status=confirmed`, `occupancy` ativa, token `manage`, evento `booking.confirmed`, auditoria, chave de idempotência com `booking_id`.
- **Falha**: conflito → 409; nada persistido.

### Cancelar
- **Pré**: autorização (papel ou token), estado `confirmed`, dentro da janela (cliente) ou exceção admin auditada.
- **Pós**: `cancelled`, `version+1`, ocupação liberada, tokens revogados, evento `booking.cancelled`, auditoria.
- **Idempotência**: repetição retorna o estado terminal sem novo evento.

### Reagendar (mesmo profissional)
- **Pré**: autorização, estado `confirmed`, novo slot livre (excluindo a própria reserva).
- **Pós**: ocupação movida, reserva atualizada, `version+1`, evento `booking.rescheduled`, auditoria; no-op se o horário é o mesmo.
- **Falha**: conflito → rollback; original intacta.

### Transferir (A→B)
- **Pré**: admin/recepção, alvo ativo e ofertando o serviço, slot livre no alvo.
- **Pós**: ocupação e reserva no novo profissional, `version+1`, evento, auditoria; no-op se mesmo profissional.
- **Falha**: conflito → rollback; original intacta.

### Bloquear
- **Pré**: permissão e escopo; profissional da organização.
- **Pós**: `block` + `occupancy(kind=block)` + auditoria.
- **Global**: X(org) + todos os profissionais; all-or-nothing.

## 4. Cenários mínimos e resultados

| # | Cenário | Resultado |
|---|---|---|
| 1 | Reserva válida | PASS |
| 2 | Fora do expediente | PASS |
| 3 | Serviço indisponível | PASS |
| 4 | Intervalo parcialmente ocupado | PASS |
| 5 | Intervalos adjacentes | PASS |
| 6 | Buffer antes/depois | PASS |
| 7 | Bloqueio de agenda | PASS |
| 8 | Feriado/exceção | PASS |
| 9 | Cancelamento válido | PASS |
| 10 | Cancelamento fora do limite | PASS |
| 11 | Cancelamento duplicado | PASS |
| 12 | Reagendamento válido | PASS |
| 13 | Reagendamento conflitante | PASS |
| 14 | Transferência entre profissionais | PASS |
| 15 | Transferências simultâneas opostas | PASS |
| 16 | Reserva durante bloqueio global | PASS |
| 17 | Requisição idempotente | PASS |
| 18 | Chave reutilizada com payload diferente | PASS |
| 19 | Falha antes do commit | PASS (rollback) |
| 20 | Falha depois do commit e perda da resposta | PASS (replay) |
| 21 | Acesso de outra organização | PASS (not found) |
| 22 | Manipulação de privilégios | PASS (RLS) |
| 23 | Concorrência em profissionais distintos | PASS |
| 24 | Mudança de fuso | PASS |
| 25 | Transições DST | PASS |

Execução: `internal/scheduling/booking_integration_test.go`, 25 subtestes + `TestRLSCrossOrganization`, todos verdes.

## 5. Eventos de domínio

`booking.confirmed`, `booking.cancelled`, `booking.rescheduled`, `booking.transferred`, `block.created`, `block.global_created` (na outbox/auditoria).

## 6. Limitações

- Sem conclusão/no-show via HTTP neste lote (funções de estado existem no modelo; endpoint pendente).
- Sem recursos físicos nem capacidade > 1.
- Sem série recorrente (P1).
- Sem teste HTTP de transferência/cancelamento em todas as cargas (benchmarks cobrem parcialmente).
