# ADR-0005 — Idempotência de criação de reserva

Status: **Proposta**

## Contexto

Clientes móveis reenviam requisições após timeout; recepção clica duas vezes; retry automático pode duplicar reservas. É preciso que uma repetição não crie outra reserva e que a reutilização da chave com payload diferente seja rejeitada.

## Decisão proposta

- Toda criação pública/recepção aceita `Idempotency-Key` (UUID opaco do cliente) ou a gera no servidor para formulários sem chave.
- Tabela `idempotency_key(scope, key, request_hash, booking_id, response_status, response_body, expires_at)` com PK `(scope, key)`.
- Na mesma transação da reserva:
  1. `INSERT ... ON CONFLICT DO NOTHING`.
  2. Se já existia: comparar `request_hash` (canonicalização do payload relevante).
     - Hash igual → devolver a resposta original armazenada (replay).
     - Hash diferente → rejeitar com 409/422 sem criar reserva.
  3. Se inseriu: criar reserva/ocupação/outbox/auditoria e atualizar a chave com a resposta.
- Se a transação falhar, a chave não é persistida (retry é uma tentativa nova). Documentar essa semântica: só respostas de sucesso são memorizadas no MVP.
- Expiração configurável (ex.: 24 h) e limpeza periódica.

## Alternativas

- Chave natural (provider + horário + cliente): impede reintenção legítima após cancelamento.
- Deduplicação só por janela de tempo: heurística, não contrato.
- Sem idempotência: rejeitado (invariante 4 do briefing).

## Consequências

- Requer canonicalização estável do payload (JSON ordenado, campos normalizados).
- Requer resposta armazenada suficiente para replay (status + corpo).
- A chave deve ser escopada por operação (criar, reagendar, cancelar) e por organização.
- Segurança: chave não pode ser adivinhável e não autentica ninguém por si só.

## Evidência

POC: 32 chamadas concorrentes com a mesma chave = 1 criada + 31 replays com o mesmo `booking_id`; chave reutilizada com hash diferente = rejeitada. Ver `07-experiment-evidence` (`18-experiment-evidence.md`).
