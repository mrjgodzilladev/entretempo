# 14 — Outbox Validation

## 1. Desenho

```
domínio (mesma transação):
  INSERT booking/occupancy/audit
  INSERT outbox_message (dedupe_key único, booking_version)

worker:
  fase 1 (transação curta): claim FOR UPDATE SKIP LOCKED → status=leased, lease 1 min
  fase 2 (fora da transação): envio pelo Sender
  fase 3 (transação curta): finalize condicional
      se booking.version != outbox.booking_version → superseded
      se lease não é mais do worker → lease_lost
      senão sent + send_log(outbox_id PK)
```

- `Sender` em M2 é um adaptador falso/local; não há SMTP real.
- O worker roda com contexto de organização (RLS).
- Retentativas: backoff exponencial; após 5 → `dead`.
- Diagnóstico: endpoint `GET /api/v1/admin/diagnostics` (pendentes, mortas, mais antiga, heartbeat).

## 2. Garantias reais

| Garantia | Declaração |
|---|---|
| Reserva não depende do e-mail | **Sim**: outbox na mesma transação; falha de envio não altera a reserva |
| Mensagem não perdida por falha do worker | **Se o banco retiver a linha**; lease expirado volta a pendente |
| Um envio lógico por linha | **Sim** via `send_log` PK + finalize condicional |
| Exactly-once de entrega SMTP | **Não**: impossível sem idempotência do provedor |
| Mensagem obsoleta não enviada | **Mitigada**: versão checada no claim e no finalize |
| Ordenação | **Não garantida** |

## 3. Matriz de falhas

| Falha | Comportamento | Residual |
|---|---|---|
| Lease expirado | recuperação → outro worker | atraso |
| Crash antes do SMTP | lease expira; retry envia | nenhum |
| Crash depois do SMTP, antes do finalize | lease expira; retry reenvia | **duplicata possível**; mitigar com Message-ID e conteúdo idempotente |
| Duas finalizações | segunda `lease_lost`; 1 log | nenhum |
| Cancelamento entre validação e envio | finalize detecta versão → `superseded` | se o SMTP já ocorreu, o e-mail saiu |
| Mensagem obsoleta no claim | `superseded` | nenhum |
| SMTP temporário | backoff; `failed`/`dead` | não entregue; retry manual |
| Dedupe repetido | unique violation | nenhum |

## 4. Evidências

- **Go integration (`TestWorkerIntegration`)**: linha pendente → `sent`; `send_log = 1`; PASS.
- **AH-GOV-001 (SQL, 7/7 PASS)**: 32 workers/32 mensagens; lease expirado + worker obsoleto; finalização duplicada; mensagem obsoleta; versão obsoleta no claim; falha SMTP + recuperação; dedupe.
- **HTTP benchmarks**: as operações de reserva/cancelamento/reagendamento geraram eventos na outbox; o worker não foi executado nos benchmarks HTTP (sem SMTP). A integração do worker foi testada separadamente.

## 5. Janela residual

Entre o envio bem-sucedido ao serviço externo e o registro do finalize, o processo pode morrer. Nesse caso, a mensagem é reenviada. A entrega é **at-least-once**; a deduplicação de conteúdo (Message-ID determinístico) é a mitigação, não uma garantia do SMTP.

## 6. Limitações

- Sem teste de crash entre SMTP e finalize em M2 (SMTP real não é permitido).
- Sem bounce handling.
- Sem UI de reprocessamento.
- Worker não iniciado no servidor de produção nesta operação (nenhum SMTP configurado).

## 7. Veredito

**PASS** para o desenho e as provas disponíveis. A garantia declarada é honestamente at-least-once.
