# 06 — Cancelamento e Reagendamento (G4, Frente F)

**Política recuperada (preliminar, NÃO homologada)**: cancelamento pelo cliente
até **24 horas** antes; **1 reagendamento** permitido. A configuração existe
(`organization.cancel_window_hours = 24`, `reschedule_limit = 1`), mas a
homologação final continua pendente (D4).

## 1. O que o código realmente faz

### Cancelamento

- Autorizado por token de gestão, admin, recepção ou profissional dono.
- Para cliente com token: lê `cancel_window_hours` da organização e rejeita se
  `agora > início − janela`. No instante **exatamente igual** ao limite,
  `After` é falso e o cancelamento é **aceito**. Essa semântica de fronteira não
  foi homologada.
- Admin/recepção/profissional não passam pela janela (cancelamento
  administrativo); a exceção é registrada na auditoria.
- Reserva já terminal: devolve o estado atual sem novo evento (idempotente).
- Efeitos: `status=cancelled`, `version+1`, `released_at` na ocupação, tokens
  revogados/marcados usados, evento de outbox, auditoria.

### Reagendamento

- Autorizado por token, admin, recepção ou profissional dono.
- Só a partir de `confirmed`; reserva terminal é erro.
- Mesmo horário: no-op idempotente sem evento.
- Novo horário é revalidado dentro da transação, excluindo a própria ocupação.
- Ocorre update da **mesma** reserva e da ocupação; `version+1`; evento; auditoria.
- Token de gestão é revogado e um **novo** token é emitido na resposta.
- **Janela de cancelamento não é aplicada ao reagendamento.**
- **`reschedule_limit` não é aplicado**: não há contador nem checagem. Um cliente
  pode reagendar repetidamente, recebendo um token novo a cada vez.

## 2. Comparação de estratégias de reagendamento

| Estratégia | Integridade em falha | Histórico | Complexidade | Estado |
|---|---|---|---|---|
| **A. Update transacional da reserva existente** | alta: rollback preserva a original | baixa: mesmo id, sem registro do horário anterior além da auditoria (que hoje não grava `before`) | baixa | **implementada** |
| **B. Nova reserva + antiga `rescheduled`/`superseded_by` na mesma transação** | alta se a transação for única e a constraint cobrir ambas | alta: duas linhas, estado antigo explícito | média: idempotência, tokens e ocupação duplicada exigem cuidado | **documentada, não implementada** |
| C. Cancelar + criar em duas transações | **baixa**: falha no meio perde a original | média | baixa | rejeitada |

O documento `10-BOOKING-STATE-MACHINE.md` descreve a estratégia B, mas o código
executa A. É uma divergência material entre requisito e implementação. A
estratégia A é mais segura contra perda da reserva; a B é melhor para histórico.
A escolha é decisão humana.

## 3. Casos testados

| Caso | Resultado | Onde |
|---|---|---|
| Cancelamento válido | PASS | suíte de integração |
| Cancelamento fora da janela | PASS | suíte de integração |
| Cancelamento duplicado | PASS | suíte + smoke HTTP (200 nas duas) |
| Reagendamento válido | PASS | suíte |
| Reagendamento conflitante preserva original | PASS | suíte + 5 rondas R2 A↔B |
| Reagendamento repetido | **sem limite** (achado) | código |
| Reagendamento para horário indisponível | rollback; original intacta | suíte |
| Concorrência cancelar × reservar | PASS, sem sobreposição | R2 `TestR2CancelVersusBook` |
| Concorrência reagendar | PASS, originais preservadas | R2 `TestR2ReschedulePreservesOriginal` |
| Antes / no limite / depois da janela | fronteira aceita; antes/depois conforme `After` | código + teste de janela |
| Autorização (token escopo errado, expirado, revogado) | PASS | suíte |
| Mudança de política | lê o valor atual da organização; reservas existentes não guardam a janela vigente | achado |

## 4. Achados relevantes

1. **Resposta perdida no reagendamento (alto)**: se o commit acontece e a
   resposta se perde, o token antigo foi revogado e o novo só existia na resposta
   perdida. A repetição com o token antigo retorna 404 e o cliente perde o acesso
   à reserva. Não há chave de idempotência para reagendar. Diferente da criação
   (que tem idempotência) e do cancelamento (que é terminal e tolera repetição).
2. **`reschedule_limit` morto (médio)**: configuração existe, regra não.
3. **Histórico incompleto (médio)**: reagendamento não grava `before` na
   auditoria; `superseded_by` e o estado `rescheduled` nunca são usados.
4. **Janela não aplicada ao reagendamento (médio)**: política a definir.
5. **Fronteira da janela (baixo)**: aceita exatamente no limite; documentar e
   homologar ou mudar para `>=`.

Nenhum desses achados produziu perda da reserva original nos testes: o rollback
preserva. O risco 1 é de acesso do cliente, não de integridade do banco.

## 5. Recomendações (não executadas)

- Idempotency key também para reagendamento e cancelamento por token, com
  resposta memorizada por 24 h.
- Não revogar o token antigo antes de garantir recuperação; ou manter uma janela
  de leitura idempotente.
- Aplicar (ou remover) `reschedule_limit` com decisão humana.
- Definir se a janela vale para reagendamento.
- Decidir entre A e B e alinhar documentação e código.

## 6. Conclusão G4 (parte)

**PASS no que foi testado** (conflito preserva original; cancelamento concorrente
correto), **com ressalvas abertas** de política e de recuperação de resposta
perdida. Nada aqui foi homologado pelo proprietário.
