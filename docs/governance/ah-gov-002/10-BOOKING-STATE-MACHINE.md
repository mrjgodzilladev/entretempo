# 10 — Booking State Machine

## 1. Estados

| Estado | Ocupa capacidade | Terminal |
|---|---|---|
| `confirmed` | sim | não |
| `cancelled` | não (liberada) | sim |
| `completed` | sim (histórico) | sim |
| `no_show` | sim (histórico) | sim |
| `rescheduled` | não (substituída) | sim (registro antigo) |

`hold`/`pending` não existem no MVP: a reserva confirma na criação; e-mail é notificação.

## 2. Transições permitidas

| De | Para | Ator | Guarda | Efeitos |
|---|---|---|---|---|
| confirmed | cancelled | cliente (token), admin, recepção, profissional dono | janela (cliente) ou exceção admin auditada | libera occupancy; revoga tokens; evento; auditoria |
| confirmed | completed | admin, profissional dono | após início | mantém occupancy; auditoria |
| confirmed | no_show | admin, profissional dono | após início | mantém occupancy; auditoria |
| confirmed | rescheduled | cliente (token), admin, recepção | novo slot válido | cria/move nova reserva na mesma transação; antiga `rescheduled`; evento; auditoria |
| confirmed | confirmed | qualquer autorizado | no-op (mesmo horário/profissional) | sem evento |
| cancelled/completed/no_show/rescheduled | qualquer | — | proibido | 409/erro de estado |

## 3. Proibições

- Cancelar uma reserva já concluída ou no-show sem correção administrativa explícita.
- Reagendar uma reserva cancelada.
- Transferir uma reserva terminal.
- Reutilizar token revogado para nova ação (exceto leitura idempotente de estado terminal).
- Alterar `start_at` sem passar por reagendamento auditado.

## 4. Implementação

- `Reschedule` faz update atômico da ocupação e da reserva; conflito faz rollback.
- `Cancel` usa `SELECT ... FOR UPDATE` na reserva após o lock do profissional.
- `Transfer` usa X(org) e revalida o alvo.
- `version` incrementa a cada mutação; eventos usam `booking_version` na dedupe key.

## 5. Testes

- Cancelamento duplicado: PASS (retorna estado terminal).
- Reagendamento conflitante preserva original: PASS.
- Transferência: PASS.
- Cancelamento fora da janela: PASS.
- Token expirado/revogado/escopo errado: PASS.
- Concorrência de cancelamento: 1 cancelada + 49 já terminais (benchmark).
- Concorrência de reagendamento: 1 movida + conflitos preservados (benchmark).
- Transição proibida: coberta por checagem de estado (não há endpoint para forçar).

## 6. Limitações

- Sem UI de mudança de estado.
- Sem histórico visual da máquina de estados (auditoria existe).
- Sem reserva `pending`/hold.
