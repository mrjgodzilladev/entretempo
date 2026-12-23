# 07 — Threat Model (M2)

Atualiza `phase-zero/15-threat-model.md` para a superfície de M2. Não é auditoria externa.

## Ativos

Credenciais de equipe, sessões, tokens de gestão, dados de clientes, reservas, bloqueios, auditoria, outbox, backups.

## Fronteiras

```
Internet → rotas públicas (reserva, gestão, disponibilidade)
Internet → rotas admin (cookie + CSRF)
App → PostgreSQL (ah_app, RLS)
Worker → SMTP externo (falso em M2)
Operador → servidor/backup
```

## Ameaças e mitigações

| ID | Ameaça | Mitigação M2 | Residual |
|---|---|---|---|
| T01 | Força bruta de senha | Argon2id, rate limit, lockout 5/15 min, resposta genérica | Médio (sem MFA) |
| T02 | Sequestro de sessão | token 256-bit hasheado, HttpOnly/SameSite/Secure, rotação, revogação | Baixo |
| T03 | Fixação de sessão | token sempre novo no login | Baixo |
| T04 | CSRF | token sincronizador + cookie + hash na sessão; 403 provado | Baixo |
| T05 | IDOR | escopo por recurso, 404, RLS | Baixo |
| T06 | Escalada horizontal (profissional) | RLS + `CanAccessProvider` | Baixo |
| T07 | Escalada vertical (recepção) | matriz + testes | Baixo |
| T08 | Referência cruzada entre organizações | GUC por transação + RLS + testes de insert/update/delete | Baixo |
| T09 | Manipulação de organização no payload | organização vem da sessão/slug; payload não define escopo | Baixo |
| T10 | Reuso de permissão revogada | sessão revogada em papel/senha/status; validação por request | Baixo |
| T11 | Token de gestão vazado | hash no banco, escopo, expiração, revogação, rotação, `no-referrer` | Médio |
| T12 | Enumeração de contas | respostas genéricas em login/reset | Baixo |
| T13 | Rate limit burlado por XFF | cabeçalhos encaminhados ignorados | Baixo (atrás de proxy vira Médio até política) |
| T14 | XSS | escape do Svelte, CSP, sem HTML cru, JSON | Baixo |
| T15 | SQL injection | pgx parametrizado; sem concatenação de entrada | Baixo |
| T16 | Header injection de e-mail | não há SMTP real; templates futuros devem validar | Baixo |
| T17 | DoS na página pública | rate limit local, idempotência, limites de payload | Médio |
| T18 | Abuso de reservas | rate limit, conflito, token | Médio |
| T19 | Reserva duplicada | advisory lock + exclusion constraint + idempotência | Baixo |
| T20 | Convoy de deadlocks | S/X + ordem total; 0 deadlocks nos benchmarks | Médio se escritor burlar |
| T21 | Transferência destrói reserva | rollback; teste de conflito preserva | Baixo |
| T22 | Cancelamento vs. reagendamento (lost update) | `FOR UPDATE` + rechecagem | Baixo |
| T23 | E-mail duplicado/obsoleto | version check, lease, Message-ID futuro | Médio |
| T24 | PII em logs | redaction + máscara | Baixo |
| T25 | Retenção de PII | política D9; job pendente | Médio |
| T16 | Backup exposto | permissões/documentação; restauração testada | Médio |
| T27 | Dependência comprometida | lockfiles, auditoria, poucas deps | Médio |
| T28 | Insider/operador | fora do modelo self-hosted | Alto (aceito) |

## Novas ameaças específicas de M2

- **Reset de senha**: token de 30 min, hash, uso único, resposta genérica; notificador local. Sem verificação de e-mail.
- **Sessão compartilhada em pool**: `SET LOCAL` + teste de vazamento.
- **Cookie sem Secure em HTTP local**: aceito apenas em desenvolvimento.
- **Lock upgrade**: proibido; deadlock demonstrado.

## Fora de escopo

DDoS de rede, comprometimento físico, provedor de e-mail, multi-tenancy SaaS, conformidade legal, auditoria de código externa.

## Parecer

Risco global residual **moderado**, dominado por ausência de MFA, rate limit distribuído, janela de e-mail e retenção de PII. Nenhum risco crítico novo foi identificado no código de M2, mas não houve pentest.
