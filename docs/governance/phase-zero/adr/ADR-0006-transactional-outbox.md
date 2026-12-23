# ADR-0006 — Outbox transacional e entrega at-least-once

Status: **Proposta**

## Contexto

A reserva é confirmada no banco, mas a notificação por e-mail depende de SMTP (rede, credenciais, spam, indisponibilidade). O invariante 11 exige que a confirmação não dependa do SMTP. Também é preciso evitar perda de mensagem e duplicidade silenciosa.

## Decisão proposta

1. Toda mensagem é gravada em `outbox_message` **na mesma transação** da reserva/transição.
2. Um worker interno (mesmo processo ou subcomando) processa:
   - `SELECT ... WHERE status='pending' AND next_attempt_at <= now() ORDER BY id FOR UPDATE SKIP LOCKED LIMIT 1`;
   - envia pelo SMTP configurado;
   - sucesso → `sent` + log de envio;
   - falha → `attempts+1`, backoff exponencial com jitter, `last_error`; após N tentativas → `failed`/`dead`.
3. Deduplicação por `dedupe_key` única (ex.: `booking:{id}:confirmation:v1`).
4. A entrega é **at-least-once**. Não se promete exactly-once por SMTP.
5. Conteúdo idempotente: `Message-ID` determinístico por mensagem e corpo com identificador da reserva.
6. Reconciliação: alerta/diagnóstico para mensagens pendentes antigas e mortas; reprocessamento manual.
7. Nenhum dado sensível no payload além do necessário; links tokenizados em vez de dados pessoais.
8. Testes usam servidor SMTP fictício (ex.: Mailpit) em ambiente local; nenhum e-mail externo.

## Alternativas

- **Enviar e-mail dentro da transação**: rejeitado; falha do SMTP aborta a reserva ou deixa estado ambíguo.
- **Fila externa (Redis/SQS/RabbitMQ)**: rejeitada no MVP; Postgres `SKIP LOCKED` basta e reduz dependências.
- **Cron varrendo a tabela sem lock**: risco de dois workers enviarem a mesma mensagem.
- **Exactly-once**: impossível de garantir sobre SMTP sem coordenação transacional com o provedor; rejeitado como promessa.

## Consequências

- Um worker e uma tabela a mais; nenhuma infraestrutura extra.
- Mensagens podem duplicar em cenários extremos; mitigação por `Message-ID` e conteúdo idempotente.
- Diagnóstico precisa mostrar backlog, idade da mensagem mais antiga e mortas.
- Retenção da outbox configurável (ex.: 30 dias após envio).

## Evidência

POC: 32 workers vs 32 mensagens → 32 enviadas, log de envio exactly-once por PK; SMTP indisponível 3× → `failed` com backoff, reserva permaneceu confirmada; recuperação → enviada. Ver `18-experiment-evidence.md`.
