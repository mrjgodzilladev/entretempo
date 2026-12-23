# 05 — Authorization Matrix (M2A)

## 1. Modelo

- Papéis fixos: `admin`, `professional`, `reception`.
- Autorização verificada **no servidor** por: sessão → CSRF (cookie) → papel → escopo do recurso → regra de negócio → RLS (defesa extra).
- `organization_id` nunca vem do payload do cliente para escopo de dados; vem da sessão (equipe) ou do slug público (reserva).
- Negação de recurso retorna **404**, não 403, para não revelar existência.
- Profissional só acessa o próprio `provider_id`; recepção e admin acessam todos.

## 2. Matriz de ações

| Ação | admin | professional | reception | Público (token) |
|---|---|---|---|---|
| Ler reservas | todas | próprias | todas | da reserva do token |
| Criar reserva | sim | própria agenda | sim | sim (página pública) |
| Reagendar/cancelar | sim | próprias | sim | sim (token, limites) |
| Concluir / no-show | sim | próprias | não | não |
| Criar bloqueio | sim | próprio | não | não |
| Bloqueio global | sim | não | não | não |
| Gerenciar disponibilidade | sim | própria | não | não |
| Gerenciar serviços | sim | não | não | não |
| Gerenciar profissionais | sim | próprio perfil | não | não |
| Gerenciar equipe/papéis | sim | não | não | não |
| Configurações da organização | sim | não | não | não |
| Ler clientes | todos | próprios | das reservas | não |
| Auditoria/exportação | sim | não | não | não |
| Diagnóstico | sim | não | não | não |

Código: `internal/authz/authz.go`; testes `authz_test.go` cobrem a matriz e o escopo por profissional.

## 3. Aplicação

| Ponto | Onde |
|---|---|
| Sessão | middleware `requireSession` |
| CSRF | middleware `csrf` (métodos unsafe com cookie) |
| Papel | middleware `requirePermission(action)` |
| Escopo do recurso | `CanAccessProvider`, filtros `organization_id` e consultas RLS |
| Regra de negócio | serviços (`Cancel`, `Reschedule`, `Transfer`, `CreateBlock`) |
| RLS | políticas por organização e por profissional em `booking` |

## 4. Testes negativos executados

| Teste | Resultado |
|---|---|
| Profissional tenta criar reserva para outro profissional | bloqueado por RLS (`ErrForbidden`) |
| Profissional lê reserva de outro | 0 linhas |
| Admin de outra organização cancela reserva alheia | `ErrNotFound` |
| Recepção tenta criar bloqueio | 403 na matriz |
| Profissional tenta gerenciar configurações | 403 na matriz |
| Sem contexto de autorização | 0 linhas |
| Token forjado/expirado/escopo errado | 404/erro |

## 5. Lacunas

- Sem teste automatizado de todas as combinações papel × ação × recurso (há testes representativos e de RLS).
- Sem interface de recepção dedicada (P1).
- Sem RBAC customizável.
- Sem auditoria de leitura (só de escrita).
