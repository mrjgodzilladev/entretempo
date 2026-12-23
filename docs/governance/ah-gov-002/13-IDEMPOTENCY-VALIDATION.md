# 13 — Idempotency Validation

## 1. Escopo

`idempotency_key(organization_id, scope, key)` com PK composta. Escopos: `booking:create`; o desenho permite `booking:reschedule`/`booking:cancel` no futuro.

- `key`: UUID opaco do cliente (header `Idempotency-Key`), obrigatório na criação.
- `request_hash`: calculado **no servidor** a partir dos campos canônicos (organização, profissional, serviço, instante, e-mail, nome, notas). O cliente nunca fornece o hash.
- Resposta armazenada: `response_status`, `response_body` (resumo), `booking_id`.
- TTL: 24 h (`expires_at`). Job de limpeza: pendente.

## 2. Semântica

| Situação | Comportamento |
|---|---|
| Primeira requisição, sucesso | cria e grava a resposta |
| Repetição, mesma chave e hash | devolve a mesma reserva (`replayed=true`), sem efeitos |
| Mesma chave, payload diferente | `IDEMPOTENCY_KEY_REUSE` (422), sem efeitos |
| Concorrência com a mesma chave | a segunda espera o índice único e faz replay |
| Primeira falha (validação/conflito) | chave **não** persiste; retry é nova tentativa |
| Timeout após commit | retry com a mesma chave → replay |
| Chave expirada | tratada como nova (job de limpeza pendente) |

Ordem implementada: locks → validação de profissional/serviço → **idempotência** → disponibilidade → criação. A idempotência vem antes da disponibilidade porque o replay de uma reserva já criada encontraria a própria ocupação.

## 3. Evidências

| Teste | Resultado |
|---|---|
| Go: criação, depois replay | PASS — mesmo `booking_id` |
| Go: chave com hash diferente | PASS — `ErrIdempotencyReuse` |
| Go: resposta perdida após commit | PASS — replay recupera a mesma reserva |
| HTTP `idem-100`: 100 clientes × 2 requisições, 3 repetições | **3 criadas + 597 replays**, 0 conflitos, 0 erros |
| HTTP `book_same`: 100 clientes × 2 requisições, 3 repetições | **3 aceitas + 597 conflitos** (chaves distintas, sem duplicação) |

Logs: `evidence/logs/http/http-summary.tsv`; testes Go em `internal/scheduling/booking_integration_test.go`.

## 4. Janelas residuais

- Repetição com a mesma chave **não devolve** o token de gerenciamento: ele só aparece na primeira resposta (não é armazenado em claro). O cliente deve guardar o link original ou solicitar novo link por fluxo próprio (P1).
- Respostas de erro não são memorizadas no MVP: um retry após conflito pode ter resultado diferente se o horário liberar.
- Se o processo cair entre o commit e a resposta, o replay resolve; se cair antes do commit, a chave não existe.
- Sem expiração efetiva enquanto o job de limpeza não existir.

## 5. Segurança

- A chave não autentica; não concede acesso a outra reserva.
- O replay só ocorre dentro da mesma organização e do mesmo escopo.
- O hash impede que uma chave reutilizada com outro payload recupere dados de outra operação.

## 6. Veredito

**PASS** nos cenários testados, com as janelas documentadas. Não se declara idempotência universal.
