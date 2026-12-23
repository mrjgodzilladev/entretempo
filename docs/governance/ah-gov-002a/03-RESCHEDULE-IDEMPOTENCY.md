# 03 — Reagendamento Idempotente e Recuperável (G-A2, Frente B)

**Prioridade crítica resolvida.** O defeito R2 foi reproduzido como teste
vermelho antes da correção e o mesmo teste passa depois.

## 1. Contrato real dos tokens de gestão (recuperado do código)

| Propriedade | Realidade em M2 |
|---|---|
| Emissão | na criação da reserva; novo token a cada reagendamento por token |
| Escopo | `manage` (ver, cancelar, reagendar); `cancel`/`reschedule` legados aceitos por `validateBookingToken` |
| Validade | `expires_at` (30 dias), `revoked_at`, `used_at` |
| Revogação | cancelamento: revoga todos e marca `used_at`; reagendamento: revoga todos e cria um novo |
| Associação | `booking_id` + `organization_id`; hash SHA-256 único |
| Ownership | posse do token; não é vinculado a usuário |
| Uso único | não estritamente: serve para leituras e uma mutação; a mutação seguinte revoga |
| Persistência | apenas hash; nunca o valor bruto |
| Resposta de confirmação | reserva + token bruto (uma única vez) |
| Após perda de resposta | **antes:** token antigo revogado, novo token perdido → 404 e cliente sem acesso |

## 2. Alternativas comparadas

| Opção | Integridade | Recuperação | Autorização | Complexidade | Veredito |
|---|---|---|---|---|---|
| **B1** registro de idempotência devolvendo a resposta memorizada | alta | parcial: a resposta guardaria o token bruto (proibido) ou não o devolveria (cliente segue sem acesso) | preservada | baixa | sozinha não resolve |
| **B2** recuperação segura da operação confirmada | alta | **sim**: prova o token original e emite credencial nova | preservada: exige a chave e o hash do token que executou | média | **adotada em conjunto com B1** |
| **B3** redesenho do ciclo do token (não rotacionar) | alta | sim | enfraquece a rotação | baixa | rejeitada: reutilizaria token indefinidamente |
| B4 devolver o mesmo token na repetição | alta | parcial | enfraquece | mínima | rejeitada pelo mesmo motivo |

**Escolha: B1 + B2.** Registro transacional escopado, com hash do intento
calculado no servidor e hash do token que executou a operação. Na repetição
legítima, emite-se um token **novo**; o antigo nunca é reativado.

## 3. Desenho implementado

- `POST /manage/{token}/reschedule` exige `Idempotency-Key` (400 sem ela).
- Chave em `idempotency_key(organization_id, 'booking:reschedule', key)`.
- `request_hash = sha256(org | booking_id | start UTC RFC3339Nano)`.
- Colunas novas: `actor_token_hash bytea`, `completed_at timestamptz`
  (migração 0006), `response_body = {"rotated": bool, "start_at": ...}`.
- A inserção da chave ocorre **na mesma transação** do reagendamento; qualquer
  falha (validação, limite, conflito) desfaz o registro.
- Repetição válida: mesma chave, mesmo hash, mesma reserva, e hash do token
  apresentado igual ao registrado. Além disso, a linha do token precisa existir
  para aquela reserva (mesmo revogada). Só então a recuperação acontece.
- Chave diferente com token revogado → 404. Chave igual com payload diferente
  → 422. Outra reserva/organização → 404/422.
- A recuperação revoga os tokens correntes e emite um novo, com auditoria
  `booking.reschedule_recovered`.
- Admin/recepção/profissional dono usam o mesmo mecanismo quando mandam a chave,
  mas não consomem o limite do cliente.

## 4. Cenários obrigatórios

| # | Cenário | Estado | Evidência |
|---|---|---|---|
| 1 | Reagendamento válido | **PASS** | `TestRescheduleLostResponseRecovery`, smoke |
| 2 | Solicitação duplicada | **PASS** | replay retorna `replayed=true` |
| 3 | Resposta perdida após commit | **PASS** | token descartado; retry recupera |
| 4 | Conexão interrompida antes do commit | **PARCIAL** | conflito e rollback cobertos; corte real de TCP não injetado |
| 5 | Retry legítimo | **PASS** | mesmo token + chave |
| 6 | Retry concorrente | **PASS** | 20 goroutines, `reschedule_count=1` |
| 7 | Mesma chave, payload diferente | **PASS** | 422 |
| 8 | Token inválido | **PASS** | 404 |
| 9 | Token expirado | **PASS** | 404 |
| 10 | Token de outro agendamento | **PASS** | rejeitado |
| 11 | Token de outra organização | **PASS** | 404 |
| 12 | Repetição após revogação | **PASS** | recuperação com a mesma chave; chave nova → 404 |
| 13 | Falha de PostgreSQL | **PARCIAL/ANTERIOR** | mapeamento 503 testado; queda real coberta na R2 |
| 14 | Reinicialização do servidor | **PASS** | recuperação com `Service` novo (sem estado em memória) |
| 15 | Duas instâncias HTTP equivalentes | **PARCIAL** | concorrência entre conexões/pool provada; retry HTTP em dois processos não executado |

## 5. Por que isso não enfraquece autorização

A recuperação exige simultaneamente: a chave de idempotência escolhida pelo
cliente, o token que executou a operação (comparado por hash) e a existência da
linha do token para aquela reserva naquela organização. Não basta adivinhar a
chave, e o token antigo não concede novas ações: ele só recupera **a operação já
feita** e recebe uma credencial nova, com rotação. A janela prática é limitada
pela vida do registro de idempotência (24 h nominais; o expurgo ainda não roda
automaticamente, mas o comando `retention` o remove após expirar).

## 6. Limitações

- O token bruto nunca é armazenado; por isso a resposta recuperada não é byte a
  byte idêntica, mas é semanticamente equivalente (reserva + credencial nova).
- Sem job automático de expurgo das chaves expiradas (há comando operacional).
- Sem retry automático no servidor: o cliente decide repetir.
- A recuperação para admin não emite token (não havia rotação).
