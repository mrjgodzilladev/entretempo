# 16 — Estratégia de notificações (G6)

## Princípio

**A reserva é a fonte da verdade; o e-mail é um efeito colateral persistente.** A confirmação no banco nunca depende do SMTP (invariante 11).

## Eventos e mensagens

| Evento | Destinatário | Conteúdo mínimo |
|---|---|---|
| `booking.confirmed` | cliente | serviço, profissional, instante, fuso do profissional e do cliente, endereço/local, link de gestão |
| `booking.confirmed` | profissional | cliente, serviço, horário, contato |
| `booking.cancelled` | cliente + profissional | quem cancelou, quando, política |
| `booking.rescheduled` | cliente + profissional | horário antigo e novo, links |
| `booking.reminder` (24 h) | cliente | horário, link, instruções |
| `booking.completed` / `no_show` | equipe (opcional) | registro interno |
| `auth.password_reset` | usuário | link de uso único e curta expiração |

Lembretes são linhas de outbox agendadas no momento da reserva (`next_attempt_at = start_at − 24h`), recalculadas em reagendamento/cancelamento (dedupe key inclui versão).

## Modelo de dados

```
outbox_message(
  id, organization_id, dedupe_key UNIQUE, kind, booking_id?, recipient,
  payload jsonb, status pending|sent|failed|dead, attempts,
  next_attempt_at, last_error, sent_at, created_at)
outbox_send_log(outbox_id PRIMARY KEY, sent_at)
```

## Worker

1. Claim: `FOR UPDATE SKIP LOCKED` da próxima mensagem elegível.
2. Renderizar template com dados mínimos e fuso correto.
3. Enviar via SMTP do operador.
4. Sucesso: `sent` + `outbox_send_log` (PK impede segundo envio lógico).
5. Falha: `attempts+1`, backoff exponencial com jitter, `last_error` sanitizado; após `N` tentativas → `dead`.
6. Heartbeat do worker em tabela `worker_heartbeat` para diagnóstico.
7. Reprocessamento manual de `dead` pelo admin (re-renderiza e reenvia com novo dedupe versionado).

## Deduplicação e semântica

- `dedupe_key = {entity}:{id}:{event}:v{n}`.
- Entrega **at-least-once**: SMTP pode duplicar. Mitigação: `Message-ID` determinístico, corpo com identificador e `outbox_send_log`.
- **Não prometemos exactly-once por SMTP.** Documentado no README e na UI de diagnóstico.

## Retentativas e reconciliação

| Situação | Ação |
|---|---|
| SMTP indisponível | backoff exponencial (ex.: 1 min, 5 min, 30 min, 2 h, 6 h) |
| Erro permanente (5xx, destinatário inválido) | `dead` imediatamente |
| Erro temporário (4xx, timeout) | retry |
| Mensagem pendente > 1 h | alerta no diagnóstico |
| Fila `dead` > 0 | alerta no diagnóstico |

Valores exatos serão configuráveis e validados na implementação.

## Entrega e reputação

O produto documenta (não implementa) o que o operador precisa: SPF, DKIM, DMARC, domínio remetente, IP com reputação, opt-out. Sem isso, a entrega é responsabilidade do operador.

## Privacidade e segurança

- Sem PII em assunto além do necessário; links tokenizados.
- Templates escapam HTML; nenhum campo do usuário vira cabeçalho.
- Credenciais SMTP fora do banco em claro; logs redigidos.
- Retenção da outbox configurável (ex.: 30 dias após envio).
- Nenhum e-mail real em testes.

## Testes

- Servidor SMTP fictício local (ex.: Mailpit) no docker-compose de desenvolvimento.
- Casos: sucesso, falha temporária, falha permanente, recuperação, dois workers, dedupe, lembrete reagendado, template em dois fusos, HTML escaping.
- POC já provou: 32 workers/32 mensagens → 32 envios e 32 registros exactly-once; 3 falhas → `failed`; recuperação → enviada; `dedupe_key` duplicada rejeitada; reserva permaneceu confirmada.

## Diagnóstico exposto ao admin

- Mensagens pendentes, mortas e mais antigas.
- Último envio bem-sucedido.
- Heartbeat do worker.
- Botão “tentar novamente” para `dead` (auditado).
