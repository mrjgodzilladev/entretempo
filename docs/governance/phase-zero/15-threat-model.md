# 15 — Threat model (G6)

Modelo: STRIDE por fronteira de confiança. Não é uma auditoria de segurança nem declara conformidade.

## Ativos

| Ativo | Sensibilidade |
|---|---|
| Dados de clientes (nome, e-mail, telefone, notas) | PII |
| Reservas e histórico | Integridade + PII |
| Credenciais de equipe e sessões | Crítico |
| Tokens de gestão de reserva | Crítico |
| Credenciais SMTP | Crítico |
| Trilha de auditoria | Integridade |
| Backups | Crítico |
| Configurações da organização | Integridade |

## Atores

Anônimo na internet; cliente abusivo/script; profissional autenticado de baixo privilégio; recepção; admin; insider malicioso; atacante com link vazado; provedor de e-mail comprometido (parcial); operador do servidor (confiável no MVP).

## Fronteiras de confiança

```
Internet → Interface pública → Aplicação → PostgreSQL
Internet → Interface admin → Sessão/CSRF → Aplicação → PostgreSQL
Aplicação → SMTP externo
Operador → servidor/backup
```

## Ameaças

| ID | Categoria | Ameaça | Impacto | Prob. | Mitigações | Residual |
|---|---|---|---|---|---|---|
| T01 | Spoofing | Força bruta de senha de admin | Alto | Média | Argon2id, rate limit, lockout progressivo, TOTP (P1), logs | Médio |
| T02 | Spoofing | Fixação/roubo de sessão | Alto | Média | token 256-bit hasheado, rotação, HttpOnly/Secure/SameSite, revogação | Baixo |
| T03 | Tampering | IDOR: profissional lê/edita reserva de outro | Alto | Média | autorização por recurso, filtro por escopo, 404, RLS | Baixo (POC provou RLS) |
| T04 | Tampering | CSRF em ação administrativa | Alto | Média | token CSRF, SameSite, verificação de Origin | Baixo |
| T05 | Tampering | XSS em nome/nota de cliente ou serviço | Alto | Média | escape contextual, CSP, sem HTML cru | Baixo |
| T06 | Tampering | SQL injection | Alto | Baixa | queries parametrizadas, sem concatenação | Baixo |
| T07 | Tampering | Reserva duplicada por corrida | Médio | Alta | exclusion constraint + advisory lock + idempotência | Baixo |
| T08 | Tampering | Reagendamento destrói reserva original | Médio | Média | transação única, rollback, teste | Baixo |
| T09 | Tampering | Bloqueio admin não impede reserva | Médio | Média | mesmo ledger de ocupação | Baixo |
| T10 | Repudiation | Admin nega ação | Médio | Média | audit log append-only com ator/antes/depois | Médio (admin é o operador) |
| T11 | Info disclosure | Enumeração de reservas por ID previsível | Alto | Alta | IDs opacos nos links, tokens hasheados, rate limit | Baixo |
| T12 | Info disclosure | Token de reserva vaza em Referer/log/histórico | Alto | Média | `Referrer-Policy: no-referrer`, sem token em query quando possível, expiração, rotação, revogação | Médio |
| T13 | Info disclosure | PII em logs ou mensagens de erro | Alto | Média | redaction, erros genéricos, request id | Baixo |
| T14 | Info disclosure | Backup exposto | Alto | Baixa | permissões, documentação de cifragem em repouso, fora do webroot | Médio |
| T15 | Info disclosure | E-mail de cliente revelado ao profissional errado | Alto | Média | autorização + minimização na listagem | Baixo |
| T16 | DoS | Flood de reservas na página pública | Médio | Alta | rate limit IP+token+profissional, idempotência, honeypot/CAPTCHA opcional, limites por janela | Médio |
| T17 | DoS | Trabalho pesado na disponibilidade | Médio | Média | índice GiST, janela máxima, cache curto, timeouts | Baixo |
| T18 | Elevation | Recepção altera configurações/equipe | Alto | Média | RBAC por operação, testes negativos | Baixo |
| T19 | Elevation | Profissional vê cliente de outro | Alto | Média | escopo por profissional + RLS | Baixo |
| T20 | Elevation | Token de cancelamento usado como reagendamento | Médio | Baixa | escopo no token | Baixo |
| T21 | Supply chain | Dependência npm/Go comprometida | Alto | Baixa | lockfile, auditoria, minimização de dependências, SBOM (P1) | Médio |
| T22 | Injection | Cabeçalhos de e-mail via nome/e-mail | Médio | Média | validação, sanitização, API de template | Baixo |
| T23 | Privacy | Retenção indefinida de PII | Médio | Alta | retenção configurável, anonimização P1, exportação | Médio |
| T24 | Privacy | Link de gestão compartilhado indevidamente | Médio | Média | expiração, escopo, revogação, uso auditado | Médio |
| T25 | Ops | Falha de SMTP derruba reserva | Alto | Alta | outbox transacional (POC) | Baixo |
| T26 | Ops | Restore de backup falha | Alto | Média | teste periódico com checksum (POC) | Baixo |
| T27 | Ops | Migração destrutiva | Alto | Média | expand/contract, rollback testado (POC) | Baixo |
| T28 | Insider | Operador do servidor lê tudo | Alto | Alta | fora do modelo do MVP (self-hosted); documentar | Alto |

## Fora de escopo do threat model

- DDoS volumétrico de rede (responsabilidade da infraestrutura do operador).
- Comprometimento físico do servidor.
- Ataques ao provedor de e-mail fora do escopo da aplicação.
- Multi-tenancy (não existe no MVP).
- Conformidade LGPD/GDPR/HIPAA (avaliação jurídica separada).
- Segurança de dependências de todo o ecossistema.

## Decisões de segurança que o MVP deve implementar

1. Sessões e tokens conforme ADR-0008.
2. CSP restritiva, `Referrer-Policy`, `X-Content-Type-Options`, `X-Frame-Options`/`frame-ancestors`.
3. Rate limit no login, na criação pública e nos endpoints de token.
4. Respostas 404 para recurso não autorizado.
5. Auditoria sem PII desnecessária.
6. Testes negativos de autorização por papel e por profissional.
7. Revisão de dependências antes do primeiro release.

## Parecer

Risco global do MVP: **moderado**, dominado por abuso da página pública, PII e operação. Não há risco crítico conhecido no desenho após as mitigações propostas, mas nenhuma auditoria externa foi feita. T28 (operador) é aceito por definição do modelo self-hosted.
