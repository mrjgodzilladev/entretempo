# 09 — Privacidade, Retenção e Expurgo (G-A7, Frente H)

Dados exclusivamente sintéticos. **Nenhuma afirmação de conformidade LGPD/GDPR**
é feita; não houve avaliação jurídica competente. Prazos legais **não foram
inventados**.

## 1. Inventário de dados pessoais no sistema

| Categoria | Onde | Exemplo | Sensibilidade |
|---|---|---|---|
| Identificação de cliente | `customer`, `booking` | nome, e-mail, telefone, notas | pessoal |
| Identificação de equipe | `app_user` | e-mail, hash de senha | credencial |
| Sessão | `session` | token hasheado, IP, user agent, expiração | operacional sensível |
| Tokens de gestão | `booking_token` | hash, validade, revogação | credencial |
| Reset de senha | `password_reset_token` | hash, expiração, uso | credencial |
| Histórico | `booking`, `audit_log` | reservas, transições, ator, IP | pessoal/auditável |
| Notificações | `outbox_message`, `outbox_send_log` | destinatário, payload da reserva | pessoal |
| Idempotência | `idempotency_key` | hash do intento, reserva, resposta resumida | operacional |
| Rate limit | `app.rate_limit_bucket` | **hash SHA-256** da chave | pseudonimizado |
| Logs da aplicação | stdout | e-mails mascarados, tokens redigidos | reduzida |
| Backups | dump | cópia de tudo | pessoal |

## 2. Distinções de retenção

| Classe | O que é | Prazo atual | Ação |
|---|---|---|---|
| Operacional efêmero | sessões, reset tokens, chaves de idempotência, buckets, heartbeats, outbox terminal | curto (horas a 30 dias) | **expurgo implementado** |
| Histórico de domínio | reservas, clientes, ocupações | indefinido | **decisão humana** |
| Auditável | `audit_log` | provisório 24 meses (D9) | **decisão humana/jurídica** |
| Credenciais | tokens de gestão | expiração 30 dias + tolerância 30 | expurgo implementado |
| Backup | dumps | não definido | decisão + criptografia |
| Logs | stdout | não definido | política de log |

D9 é provisória: 24 meses para PII/auditoria e 30 dias para outbox. Ela **não** é
um prazo legal verificado.

## 3. Mecanismo implementado (experimental)

`./bin/appointmenthub retention` (dry-run) e `retention apply`.

- Roda como comando de operador com `MIGRATION_DATABASE_URL` (dono). Não é
  exposto por HTTP. Justificativa: o runtime `ah_app` está sujeito a RLS e não
  deve apagar dados globais de todas as organizações.
- Alvos: sessões expiradas/revogadas, reset tokens usados/expirados, chaves de
  idempotência expiradas, outbox terminal após 30 dias (+ send log), tokens de gestão
  expirados há 30 dias, heartbeats antigos (7 dias), buckets de rate limit ociosos (24 h).
- **Não apaga** clientes, reservas ou auditoria; reporta contagens que exigem política humana.
- Execução transacional; segunda execução não apaga nada.

Evidência: `evidence/07-retention-command.log` (dry-run apontou 1 sessão e 1 reset
token; apply removeu exatamente 1 e 1; segunda execução removeu 0) e
`internal/retention/retention_test.go` (PASS: linhas antigas removidas, recentes mantidas).

## 4. Proposta de política configurável (não implementada)

- Cada categoria com override por ambiente/flag, não prazos mágicos no código.
- Anonimização de cliente e notas após o histórico mínimo necessário, preservando reservas sem PII.
- Expurgo de outbox terminal e payloads após entrega.
- Rotação/expiração de backups com criptografia; expurgo dentro do dump exige re-gerar o backup.
- Auditoria com ator pseudonimizado e IP opcional.
- Aprovação jurídica antes de qualquer operação com dados reais.

## 5. Riscos residuais

| Risco | Nível | Observação |
|---|---|---|
| Histórico de clientes sem prazo | Médio | D9 provisória, sem parecer jurídico |
| Backups fora da política | Médio | não há gestão de backup implementada |
| Logs sem retenção configurada | Baixo/Médio | stdout; depende do operador |
| Outbox com payload de reserva | Médio | expurgo após terminal ajuda |
| Rate limit pseudonimizado | Baixo | hash não reversível trivial, mas IP tem entropia baixa |
| Audit log com IP | Médio | finalidade e prazo pendentes |
| Sem anonimização | Médio | comando não implementa; precisa de decisão |

## 6. Parecer

**Parcialmente resolvido**: o expurgo do operacional é real, testado e conservador;
a retenção de PII/histórico/auditoria/backups permanece **PENDENTE DE
HOMOLOGAÇÃO HUMANA E JURÍDICA**.
