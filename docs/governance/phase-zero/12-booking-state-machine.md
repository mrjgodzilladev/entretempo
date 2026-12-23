# 12 — Máquina de estados de reservas (G3)

## Estados

| Estado | Significado | Ocupa capacidade? | Terminal |
|---|---|---|---|
| `confirmed` | Reserva válida e confirmada | Sim | Não |
| `cancelled` | Cancelada pelo cliente/equipe | Não (liberada) | Sim |
| `completed` | Atendimento realizado | Sim (histórico) | Sim |
| `no_show` | Cliente não compareceu | Sim (histórico) | Sim |
| `rescheduled` | Substituída por outra reserva | Não (liberada) | Sim (registro antigo) |

`hold`/`pending` **não** existem no MVP: a reserva é confirmada na criação; e-mail é notificação, não condição.

## Transições

| De | Para | Ator permitido | Guardas | Efeitos |
|---|---|---|---|---|
| confirmed | cancelled | cliente com token `cancel`; admin; reception no escopo | política de antecedência configurável; token válido ou autorização | libera occupancy (`released_at`); outbox `cancelled`; auditoria |
| confirmed | completed | admin; professional dono | `now() >= end_at` (ou após início, com aviso) | mantém occupancy; outbox opcional; auditoria |
| confirmed | no_show | admin; professional dono | `now() >= start_at` | mantém occupancy; outbox opcional; auditoria |
| confirmed | rescheduled | cliente com token `reschedule`; admin; reception | novo alvo disponível e autorizado | na mesma transação: cria nova reserva `confirmed`, marca antiga `rescheduled` + `superseded_by_id`, libera occupancy antiga, ocupa nova, outbox `rescheduled` para ambas, auditoria |
| cancelled/completed/no_show/rescheduled | qualquer | — | transição inválida | 409 com estado atual |
| confirmed | confirmed | repetição idempotente | mesmo comando/chave | devolve estado atual, sem efeito colateral |

## Regras obrigatórias

1. **Autorização antes da transição** (token ou sessão + papel + escopo do recurso).
2. **Validação antes da mutação** (estado atual, política, alvo).
3. **Atomicidade**: occupancy, booking, outbox e auditoria na mesma transação.
4. **Ordem de locks**: advisory do profissional → linha da reserva (`FOR UPDATE`) → gravações.
5. **Idempotência de transição**: repetir cancelar não gera segundo e-mail nem segundo evento.
6. **Auditoria**: `before`/`after`, ator, origem, request id.
7. **Nunca hard delete**; retenção/anonimização é política separada.

## Reagendamento: regra de ouro

```
BEGIN
  advisory_lock(provider)
  SELECT booking FOR UPDATE
  verificar estado == confirmed
  calcular/validar novo intervalo (disponibilidade + exclusion)
  INSERT nova occupancy/nova booking
  UPDATE antiga SET status='rescheduled', superseded_by_id=<nova>, released_at=now()
  INSERT outbox/audit
COMMIT
```

Se qualquer passo falhar (conflito, validação), a transação inteira é desfeita e a reserva original permanece. **Nunca** cancelar a antiga antes de garantir a nova.

## Política de cancelamento (proposta)

- Cliente: permitido até `N` horas antes do início (configurável, default 24 h).
- Equipe: sempre, com motivo opcional.
- Após o prazo: cliente vê mensagem para contatar a organização; admin decide.
- Link de gestão expira em `M` dias (configurável; default 30) e é revogado no cancelamento.
- Reagendamento pelo cliente: uma vez por reserva no MVP (rotaciona token).

## Eventos de saída (outbox)

`booking.confirmed`, `booking.cancelled`, `booking.rescheduled`, `booking.completed`, `booking.no_show`.
Cada um com `dedupe_key = booking:{id}:{event}:v{n}`.

## Critérios de aceitação

- CA-SM1: cancelar duas vezes não duplica e-mail nem evento; segunda chamada retorna 200 idempotente.
- CA-SM2: reagendar para horário ocupado retorna 409 e a reserva antiga continua `confirmed` e ocupando o mesmo intervalo.
- CA-SM3: `professional` não conclui reserva de outro profissional.
- CA-SM4: token expirado não muda estado.
- CA-SM5: reserva `completed` não pode ser cancelada sem ação administrativa explícita de correção.
