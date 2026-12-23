# 08 — Outbox e Worker (G-A6, Frente G)

## 1. Problema reproduzido

- `serve` nunca instanciava o worker de outbox; mensagens ficavam `pending`.
- `worker_heartbeat` era lido pelo diagnóstico, mas **nunca escrito**.
- Não havia comando de operação do worker.

## 2. Finalidade recuperada no P0

NTF-1 (e-mail transacional essencial) e NTF-3 (outbox com retentativas e
diagnóstico) fazem parte de M2; lembrete programado é P1. O outbox garante que a
notificação seja registrada na mesma transação do domínio, com entrega
**at-least-once** fora da transação. Não há envio real nesta operação.

## 3. Comparação

| Opção | Vantagens | Riscos | Veredito |
|---|---|---|---|
| **G1** worker separado | ciclo de vida isolado; não esconde trabalho no processo HTTP; escala/reinicia independente; `once` serve cron | mais um processo para operar | **adotada** |
| G2 integrado ao `serve` | um processo | shutdown acoplado, falhas do worker afetam a API, difícil de testar | rejeitada como default; `worker once` pode ser agendado |
| G3 deixar desativado | nada a operar | outbox cresce; NTF-1/NTF-3 não cumpridos | rejeitada |

## 4. Implementação

Comando `./bin/appointmenthub worker` (loop) e `worker once` (drena e sai).

- Sender `FileSender`: grava JSON Lines em arquivo `0600`; **nunca** envia e-mail,
  SMS ou qualquer notificação externa. `APP_OUTBOX_FILE` é obrigatório.
- Claim por `FOR UPDATE SKIP LOCKED` + lease de 1 minuto; entrega fora da transação;
  finalização condicional ao `lease_owner`.
- Retry com backoff exponencial (`2^(attempts+1)` s), máximo 5 tentativas → `dead`.
- Mensagem com versão de reserva desatualizada → `superseded` (não envia).
- Leases expirados voltam a `pending`.
- Heartbeat (`worker_heartbeat`) a cada ciclo.
- Shutdown gracioso por SIGINT/SIGTERM (contexto cancelado).
- Drena todas as organizações em ordem de id.
- Indisponibilidade do banco: loga, mantém o loop; não perde o lease (expira).

## 5. Testes

| Item | Resultado |
|---|---|
| Claim + entrega simulada | **PASS** |
| Concorrência: 5 workers, 10 mensagens | **PASS**: 10 entregas, 10 `sent`, 10 no log, sem duplicata |
| Retry/backoff/estado `pending` | **PASS** (`attempts` incrementa, `next_attempt_at` futuro) |
| Máximo de tentativas → `dead` | **PASS** na 5ª |
| Interrupção/lease expirado → recuperação | **PASS** (`leased` vencido → `pending` → `sent`) |
| Reinicialização | lease e fila vivem no banco; recuperação testada |
| Versão obsoleta | **PASS** (`superseded`, nada enviado) |
| Heartbeat (insert e update) | **PASS** |
| Heartbeat desatualizado | visível como timestamp antigo no diagnóstico; sem alerta |
| Evento inválido | apenas `superseded`; payload é opaco e não é interpretado |
| Retenção | comando `retention` remove sent/dead após 30 dias |
| Cancelamento | evento de cancelamento é enfileirado; entrega não testada com cancelamento real após envio |
| Duplicidade | janela pós-envio/pré-finalização existe → at-least-once |
| Indisponibilidade do banco durante o worker | **NÃO EXECUTADO** diretamente (queda do banco coberta na R2 para a API) |
| Shutdown gracioso | código com signal context; **não automatizado** |

## 6. Semântica real

- **At-least-once**, nunca exactly-once: se o processo morre depois de entregar e antes de marcar `sent`, a mensagem é reenviada.
- A dedupe key evita duplicação na origem, não na entrega.
- O destinatário pode receber e-mail duplicado; não há Message-ID estável nem dedupe no destinatário.
- Nenhuma notificação real foi enviada; o arquivo local é a única “entrega”.

## 7. Operação

```bash
APP_OUTBOX_FILE=/var/lib/entretempo/outbox.jsonl \
DATABASE_URL='postgres://ah_app:...@127.0.0.1:5432/appointmenthub?sslmode=disable' \
  ./bin/appointmenthub worker
```

Encerrar: `Ctrl-C`. Para cron: `worker once`.

## 8. Limitações

- O sender de arquivo não é um provedor de e-mail; um adapter real exigirá nova governança.
- Sem métricas de fila além do endpoint de diagnóstico.
- Sem teste de dois processos worker reais (a concorrência foi testada em um processo com 5 workers).
- Sem exactly-once.

## 9. Parecer

**PASS com ressalvas**: worker operacional com sender sintético, heartbeat escrito,
concorrência e retry testados, sem promessa de exactly-once.
