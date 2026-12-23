# 04 — Session Security (M2A)

## 1. Propriedades implementadas

| Propriedade | Implementação | Verificação |
|---|---|---|
| Token imprevisível | 32 bytes de `crypto/rand`, base64url | revisão + teste de fluxo |
| Armazenamento | SHA-256 em `session.token_hash` (UNIQUE) | schema |
| Cookie | `HttpOnly`, `SameSite=Lax`, `Secure` configurável | smoke HTTP (dev sem Secure) |
| Expiração absoluta | `absolute_expires_at` (12 h default) | validação SQL |
| Inatividade | `idle_expires_at` (30 min default), renovada na validação | validação SQL |
| Rotação | nova sessão a cada login | teste |
| Revogação | logout, senha, papel, desativação | testes de integração |
| Fixação | token novo no login, nunca aceito do cliente | desenho |
| Replay | token válido até revogação; uso repetido não cria nova sessão | teste |
| CSRF | token sincronizador: cookie `ah_csrf` + header + hash na sessão | smoke 403 sem token |
| Rate limit | token bucket em memória (login IP+email, público, disponibilidade) | teste unitário |
| Payload | `MaxBytesReader` 1 MiB | código |
| Enumeração | respostas genéricas em login/reset | testes |
| Erros | envelope com code/message/request id; sem SQL | teste de handler |
| Timeout | contexto de 10 s no middleware; timeouts do servidor | código |
| Logs | JSON estruturado com redaction | teste |
| Auditoria | `audit_log` para transições e ações admin | schema + código |

## 2. Fluxo de cookie

```
POST /api/v1/auth/login
  → Set-Cookie ah_session (HttpOnly) + ah_csrf (legível por JS)
  → sessão no banco com hashes
POST /admin/* (unsafe)
  → Cookie: ah_session, ah_csrf
  → X-CSRF-Token == cookie ah_csrf == hash(app_user csrf) na sessão
```

`Secure=true` é o default. O laboratório HTTP usa `APP_COOKIE_SECURE=false` porque roda em `http://127.0.0.1`. Produção exige TLS e `Secure=true`.

## 3. Limites e comportamento multi-instância

- O rate limiter é **por processo** (memória). Com N instâncias, o limite efetivo é N× o configurado. **Não é proteção distribuída.**
- Sessões são centralizadas no PostgreSQL; revogação vale para todas as instâncias.
- Locks de sessão não são usados; a validação é uma CTE atômica.

## 4. Política de proxies

`clientIP()` usa apenas `RemoteAddr`. Cabeçalhos `X-Forwarded-For` são **ignorados** até existir uma política explícita de proxies confiáveis. Sem isso, um cliente poderia forjar IP para burlar rate limit.

## 5. Testes executados

- `TestLoginSessionCSRFAndLogout` — PASS.
- `TestLoginFailuresAndLockout` — PASS.
- `TestRateLimit` — PASS.
- `TestRoleChangeRevokesSessionsAndIsOrgScoped` — PASS.
- `TestChangePasswordRevokesOtherSessions` — PASS.
- `TestPasswordResetFlow` — PASS.
- HTTP smoke: login 200, me 200, CSRF 201, sem CSRF 403, replay idempotente 200, token forjado 404.

## 6. Achados e riscos residuais

| ID | Risco | Residual |
|---|---|---|
| S1 | Sem MFA | Médio (P1) |
| S2 | Rate limit local, não distribuído | Médio se múltiplas instâncias |
| S3 | CSP permite `style-src 'unsafe-inline'` | Baixo |
| S4 | `Secure=false` no laboratório HTTP | Baixo (ambiente local) |
| S5 | Sem teste de CSRF em navegador real | Médio (smoke cobre 403) |
| S6 | Reuso de link de gerenciamento até expirar | Médio (rotação/revogação) |
| S7 | Sem verificação de e-mail | Baixo |
| S8 | Sem IP confiável atrás de proxy | Médio (documentado) |

Nenhuma conformidade legal é declarada.
