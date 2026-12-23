# 04 — Limite de Reagendamentos (G-A3, Frente C)

## 1. Decisão recuperada

- A Phase Zero (D4 / domínio) registra a política preliminar de **1 reagendamento**, e o schema já tinha `organization.reschedule_limit int NOT NULL DEFAULT 1 CHECK (>= 0)`.
- A R2 confirmou que o campo **não era aplicado** em código.
- A política de 24 h/1 reagendamento **continua preliminar e não homologada**. Esta operação não escolheu nova política comercial: aplicou o valor configurado existente, com default 1.

## 2. Semântica implementada

- Contador persistido `booking.reschedule_count` (migração 0006), começando em 0.
- O limite é lido da organização **no momento da operação** (mudança de configuração vale para tentativas futuras).
- Aplica-se a fluxos por token (cliente público). Staff (admin/recepção/profissional dono) é autorizado, auditado e **não consome** o limite do cliente.
- `reschedule_limit = 0` proíbe qualquer reagendamento.
- O incremento só ocorre no `UPDATE` da reserva que commitou com sucesso. Repetição idempotente, no-op, conflito, limite excedido, token inválido ou rollback **não** incrementam.
- A checagem e o incremento acontecem sob o lock do profissional + `FOR UPDATE` da reserva, portanto reagendamentos simultâneos da mesma reserva serializam.
- Cancelamento não zera o contador; reserva cancelada não pode ser reagendada.

## 3. Testes

`internal/scheduling/reschedule_hardening_test.go` (PostgreSQL real, verificação direta de `reschedule_count`).

| Caso | Resultado |
|---|---|
| Primeiro reagendamento permitido | **PASS** |
| Acima do limite (default 1) → `ErrRescheduleLimit` | **PASS** |
| `limit = 0` → nenhum permitido | **PASS** |
| Alteração de configuração (1 → 2) passa a permitir | **PASS** |
| Repetição idempotente não conta de novo | **PASS** (`count = 1` após recuperação) |
| Reagendamentos simultâneos com chaves distintas e limite 1 | **PASS** (1 sucesso, 9 rejeições, `count = 1`) |
| Reagendamento inválido (fora do expediente) não consome | **PASS** (`count` permanece) |
| Falha de persistência / rollback | **PASS** por consequência: nada commitou |
| Cancelamento não zera e bloqueia novo reagendamento | **PASS** |
| Contagem após perda de resposta | **PASS** (`count = 1`) |

## 4. Lacunas

- O limite e o contador não aparecem na resposta HTTP; o cliente não sabe quantos reagendamentos restam.
- A janela de 24 h não é aplicada ao reagendamento (política não homologada).
- Sem UI para o admin alterar `reschedule_limit`.
- O valor é por organização, não por serviço ou profissional.
- Staff bypass é desenho desta rodada; se o proprietário quiser outro comportamento, é uma linha de decisão.

## 5. Parecer

**APLICADO E TESTADO** o valor configurado existente. **PENDENTE DE HOMOLOGAÇÃO HUMANA** a política final (1 reagendamento, janela, exceções).
