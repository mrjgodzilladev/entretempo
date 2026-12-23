# 02 — Modelo de Domínio e Invariantes (G2, Frente B)

**Base**: schema real (`migrations/0002`–`0005`), código de `internal/scheduling`
e documentos `phase-zero/09-domain-model.md`, `12-booking-state-machine.md`,
`ah-gov-002/09-BOOKING-DOMAIN.md` e `10-BOOKING-STATE-MACHINE.md`.
O que está abaixo descreve **o que existe**, não o que seria desejável.

## 1. Entidades efetivamente presentes no P0

| Entidade | Tabela | Identidade | Ownership | Ciclo de vida |
|---|---|---|---|---|
| Organização | `organization` | `id`; `slug` único | instalação | criada por `bootstrap` |
| Conta de equipe | `app_user` | `id`; `email` único global | organização | ativa/desativada; sessões revogadas |
| Profissional | `professional` | `id`; `user_id` único opcional | organização | `active`; histórico preservado |
| Serviço | `service` | `id` | organização | `active`; sem delete físico no fluxo |
| Oferta serviço↔profissional | `service_provider` | PK composta | organização implícita | linha removível (hoje sem endpoint) |
| Regra semanal | `availability_rule` | `id` | profissional | `active`, vigência opcional |
| Exceção | `availability_exception` | `id` | profissional | por data; `unavailable`/`extra` |
| Feriado | `holiday` | `id`; único por org/data | organização | permanente até remoção |
| Bloqueio | `block` | `id` | profissional | `cancelled_at` (não usado no fluxo) |
| Cliente | `customer` | `id`; único por org+e-mail | organização | `anonymized_at` previsto |
| Reserva | `booking` | `id` | organização + profissional | estados abaixo |
| Ocupação | `occupancy` | `id` | profissional | ativa até `released_at` |
| Token de gestão | `booking_token` | `id`; hash único | reserva | expira/revoga/usa |
| Chave de idempotência | `idempotency_key` | (org, escopo, chave) | organização | expira em 24 h (sem job) |
| Outbox | `outbox_message` | `id`; `dedupe_key` único | organização | pending→leased→sent/failed/dead/superseded |
| Auditoria | `audit_log` | `id` | organização | append-only por convenção |

Não existem nesta entrega: recurso físico, capacidade > 1, série recorrente,
hold/pending, pagamento, integração externa.

## 2. Estados e transições da reserva

Estados no `CHECK`: `confirmed`, `cancelled`, `completed`, `no_show`,
`rescheduled`.

| De | Para | Quem | Implementado por HTTP? | Efeito |
|---|---|---|---|---|
| confirmed | cancelled | token, admin, recepção, profissional dono | sim | `released_at` na ocupação; tokens revogados; evento; auditoria |
| confirmed | confirmed (mesmo horário) | autorizado | sim | no-op sem evento |
| confirmed | confirmed (novo horário) | token, admin, recepção, profissional dono | sim | move a **mesma** reserva e a ocupação; `version+1`; evento; auditoria |
| confirmed | completed | admin, profissional | **não** (sem endpoint) | mantém ocupação |
| confirmed | no_show | admin, profissional | **não** (sem endpoint) | mantém ocupação |
| confirmed | rescheduled | — | **não** | coluna `superseded_by` existe e nunca é escrita |
| terminais | qualquer | — | proibido | erro de estado |

**Divergência material documentada**: `10-BOOKING-STATE-MACHINE.md` descreve
`confirmed → rescheduled` com criação/movimento de nova reserva e uso de
`superseded_by`. O código faz update da mesma linha e mantém `confirmed`; o
estado `rescheduled` e `superseded_by` são código morto. O comportamento atual
preserva o id e evita perda da original, mas perde o histórico do horário
anterior fora do `audit_log` (que também não grava `before` no reagendamento).
Isso é uma divergência entre requisito documentado e implementação, não um
teste PASS.

## 3. Invariantes

Verificados por teste direto no banco quando indicado.

| ID | Invariante | Garantia | Evidência R2 |
|---|---|---|---|
| I1 | Nenhuma ocupação ativa sobrepõe outra do mesmo profissional/organização | `EXCLUDE USING gist` no banco | consulta de pares sobrepostos = 0 em todos os cenários |
| I2 | Buffers integram o intervalo ocupado | aplicação | teste de sobreposição parcial e buffer |
| I3 | Disponibilidade exibida não autoriza; o commit revalida | aplicação | 100 clientes no mesmo slot → 1 aceita |
| I4 | Repetição idempotente não cria nova reserva; payload diferente é rejeitado | PK + hash no servidor | 50 clientes mesma chave → 1 criada + 49 replays; HTTP 1×201 + 199×200 |
| I5 | Cancelamento libera a ocupação; estados finais não-terminais a mantêm | aplicação | consultas de consistência |
| I6 | Reagendamento conflitante preserva a original | rollback transacional | 5 rondas de corrida A↔B |
| I7 | Bloqueio e reserva disputam o mesmo ledger | `EXCLUDE` única | bloqueio global × reservas: exatamente um lado vence |
| I8 | Estados só transitam pela máquina | `CHECK` + aplicação | testes de domínio |
| I9 | Toda mutação gera auditoria e outbox na mesma transação | aplicação | testes de domínio |
| I10 | Instantes são absolutos; mudar fuso não move a reserva | `timestamptz` + snapshot | teste de integração |
| I11 | `booking.occupied` = ocupação ativa quando confirmada | aplicação | consulta de divergência = 0 |
| I12 | Reserva confirmada tem exatamente uma ocupação ativa | aplicação | consulta = 0 violações |
| I13 | Reserva não-confirmada não tem ocupação ativa | aplicação | consulta = 0 violações |

O banco garante I1 e I7 estruturalmente. I4 é parcialmente estrutural. As demais
são garantidas pelo código e testadas, não por constraint.

## 4. Quando duas reservas são incompatíveis

Duas reservas (ou reserva e bloqueio) são incompatíveis se, e somente se:

1. pertencem à **mesma organização**; e
2. usam o **mesmo profissional**; e
3. seus intervalos ativos `[início − buffer_antes, fim + buffer_depois)` se
   **sobrepõem** (interseção não vazia).

Consequências deliberadas:

- Intervalos **adjacentes** (`[09:00,10:00)` e `[10:00,11:00)`) são compatíveis.
- Profissionais diferentes nunca conflitam, mesmo na mesma organização.
- Organizações diferentes nunca conflitam (a chave da constraint inclui
  `organization_id`; a chave de advisory lock também).
- Um bloqueio é um intervalo sem buffers próprios e conflita com reservas que
  ocupem qualquer parte dele.
- Não há recurso físico nem capacidade > 1: cada profissional é o recurso.

A disponibilidade **exibida** é uma projeção (regras − ocupação − antecedência −
horizonte). A reserva é garantida apenas pela transação que insere a ocupação sob
lock e constraint. Nunca são a mesma coisa.

## 5. Política de exclusão e histórico

- Cancelamento não apaga: marca estado terminal e libera a ocupação.
- Bloqueio tem `cancelled_at`, mas não há endpoint de cancelamento de bloqueio.
- Cliente tem `anonymized_at`, mas não há rotina de anonimização.
- Auditoria e outbox não têm expurgo implementado.
- Não há delete físico de reservas no código.

## 6. Requisitos de disponibilidade (modelo)

Regras semanais por profissional (`weekday`, janela local, vigência opcional),
subtraídas por exceções `unavailable`, somadas por exceções `extra`, zeradas em
feriados, limitadas por antecedência mínima e horizonte máximo, e subtraídas da
ocupação ativa. A geração ancora incrementos na meia-noite local e usa o fuso
IANA do profissional. Detalhes e matriz em `04-AVAILABILITY-ENGINE.md`.

## 7. Conclusão G2

O modelo é coerente para um produto de uma organização por instalação, com
profissionais como recurso de capacidade 1. As lacunas são de **histórico e
fechamento do ciclo**: conclusão/no-show sem HTTP, `rescheduled` não usado,
limite de reagendamento não aplicado, sem purge/retenção. Nenhuma violação de
invariante foi observada nos cenários testados.

**Parecer**: APROVADO COM RESSALVAS.
