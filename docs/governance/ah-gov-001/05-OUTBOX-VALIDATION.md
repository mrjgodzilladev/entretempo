# 05 — Outbox Validation (G4)

**Script**: `evidence/lab/05-outbox-proofs.sql` · **Log**: `evidence/logs/05-outbox-proofs.log` · **Resultado**: 7/7 provas `pass`, 0 falhas.

## 1. Modelo

```
outbox (id, dedupe_key UNIQUE, booking_id, booking_version, kind, recipient,
        payload, status, attempts, lease_owner, lease_expires_at,
        next_attempt_at, last_error, sent_at)
send_log (outbox_id PRIMARY KEY, sent_at)
```

Estados: `pending → leased → sent | failed | dead | superseded`.

Fluxo em duas fases:

```
FASE 1 (transação curta):
  claim: SELECT ... FOR UPDATE SKIP LOCKED
         UPDATE status='leased', lease_owner=:w, lease_expires_at=now()+5min
  COMMIT
FASE 2 (fora da transação): envio SMTP
FASE 3 (transação curta):
  finalize condicional: só marca sent se o lease ainda é do worker E
  booking.version == outbox.booking_version
  INSERT send_log(outbox_id)  -- PK garante um envio lógico
```

## 2. Garantias reais

| Garantia | Declaração |
|---|---|
| Reserva não depende do e-mail | **Garantida** (outbox na mesma transação; falha de SMTP não altera a reserva) |
| Nenhuma mensagem perdida por falha do worker | **Enquanto o banco retiver a linha**; lease expirado volta a `pending` |
| Exactly-once de envio lógico | **Garantida por linha** via `send_log` PK e finalização condicional |
| Exactly-once de entrega SMTP | **Não garantida** (impossível sem coordenação transacional com o provedor) |
| Mensagem obsoleta não enviada | **Mitigada**: versão verificada no claim e no finalize; janela residual entre o finalize e a entrega |
| Ordenação | **Não garantida** globalmente; dedupe e versão tornam a ordem irrelevante para a correção |

## 3. Matriz de falhas

| Falha | Comportamento | Janela residual |
|---|---|---|
| Lease expirado | `recover_expired_leases` devolve a `pending`; outro worker processa | mensagem pode ser reenviada se o worker antigo ainda estiver vivo (ele perde o lease na finalização) |
| Processo morre **antes** do SMTP | lease expira; retry envia | nenhuma perda; possível atraso |
| Processo morre **depois** do SMTP e **antes** do finalize | lease expira; retry reenvia | **duplicata possível**; mitigada por Message-ID determinístico e conteúdo idempotente |
| Duas finalizações | a segunda retorna `lease_lost`; `send_log` continua 1 | nenhuma |
| Cancelamento entre validação e envio | finalize detecta `booking.version` diferente → `superseded`, sem envio | se o SMTP já ocorreu, o e-mail saiu; janela inevitável |
| Mensagem obsoleta no claim | `send_with_version_check` marca `superseded` | nenhuma |
| SMTP temporário | backoff exponencial com jitter; até 3 tentativas; depois `failed` | mensagem não entregue; diagnóstico e retry manual |
| SMTP permanente | `dead`; sem retry infinito | nenhuma |
| Dedupe key repetida | `unique_violation` | nenhuma |

## 4. Provas executadas

| Prova | Resultado |
|---|---|
| 50 workers / 50 mensagens | 50 `sent`, 50 linhas em `send_log` |
| Lease expirado → recuperação → worker 2 finaliza | `sent`; worker antigo recebe `lease_lost`; 1 log |
| Finalização duplicada | `lease_lost`; 1 log |
| Reserva alterada entre validação e finalização | `superseded`; 0 envios |
| Versão obsoleta no claim | `superseded` |
| SMTP falha, backoff, recuperação | `sent` após retry; 1 log |
| Dedupe key duplicada | rejeitada; 1 linha |

## 5. Recomendações para M4

1. Implementar `booking_version` em toda reserva e incluir no payload da outbox.
2. Finalização condicional obrigatória.
3. `Message-ID` determinístico e corpo com identificador da reserva.
4. Diagnóstico: pendentes, mais antiga, mortas, último envio, heartbeat do worker.
5. Retenção: 30 dias enviadas; 90 dias falhas.
6. Nunca fazer I/O de rede dentro da transação.
7. Testar crash após SMTP em ambiente controlado com SMTP fictício (Mailpit), aceitando a duplicata e verificando a deduplicação do conteúdo.

## 6. Veredito

O desenho é sólido para o MVP e a garantia é honestamente **at-least-once**. A janela residual com o SMTP é declarada e não pode ser eliminada sem um provedor com idempotência transacional.
