# 03 — Identity Architecture (M2A)

## 1. Modelo

```
organization 1 ─── N app_user 1 ─── N session
                        │
                        └── N password_reset_token
professional.user_id ───┘ (opcional, 1:1)
```

- **Uma associação usuário→organização** no MVP (`app_user.organization_id`). Sem membership N:N.
- `professional.user_id` liga um profissional a uma conta de login (opcional).
- E-mail é único globalmente (`citext`), evitando ambiguidade no login.
- Papéis fixos: `admin`, `professional`, `reception`.

## 2. Decisões justificadas

| Decisão | Alternativa | Motivo |
|---|---|---|
| Usuário pertence a 1 organização | membership N:N | uma organização por instalação no produto; N:N é complexidade de SaaS |
| E-mail único global | único por organização | login sem seletor de organização |
| Papéis fixos | RBAC customizável | P0 exige 3 papéis; custom é P2 |
| Sessão opaca no servidor | JWT stateless | revogação central e rotação são requisitos |
| Token de sessão só como hash | armazenar token | vazamento do banco não vira sequestro de sessão |
| Argon2id | bcrypt/scrypt | recomendação atual OWASP; parâmetros no próprio hash |

## 3. Ciclo de vida da conta

Criação por admin (`POST /api/v1/admin/users`), ativação imediata, status `active|disabled`.
Desativação revoga todas as sessões. Mudança de papel revoga todas as sessões do alvo. Exclusão física não é exposta no MVP (histórico de reservas e auditoria).

## 4. Credenciais

- Argon2id (`m=19 MiB, t=2, p=1`, 16 bytes de salt, 32 de chave), PHC string.
- Política mínima: 12 caracteres.
- Verificação em tempo constante (`subtle.ConstantTimeCompare`).
- Hash “dummy” verificado quando o e-mail não existe, para reduzir sinal de timing.
- Após 5 falhas: bloqueio de 15 minutos (`locked_until`).
- Nenhuma criptografia própria: apenas a composição padrão do KDF da `x/crypto`.

## 5. Sessões

Detalhes em `04-SESSION-SECURITY.md`. Resumo:

- 256 bits aleatórios; SHA-256 no banco.
- Cookie `HttpOnly`, `SameSite=Lax`, `Secure` (obrigatório fora de HTTP local).
- Expiração absoluta (12 h default) + inatividade (30 min).
- Validação e “touch” atômicos em uma CTE.
- Rotação no login; revogação por logout, mudança de senha, mudança de papel e desativação.

## 6. Recuperação de acesso

- Token de 256 bits, hash SHA-256, validade de 30 minutos, uso único.
- Resposta sempre genérica (sem enumeração).
- Entrega por `ResetNotifier`: no servidor, arquivo local 0600 (`APP_DEV_RESET_FILE`); em testes, memória. Nunca SMTP real.
- Consumo revoga todas as sessões.

## 7. Segurança de implementação

- Nenhum token de sessão/reset é retornado em corpo de resposta, URL ou log.
- `password_hash` e tokens nunca aparecem em JSON.
- Logs redigem `password`, `token`, `secret`, `authorization`, `cookie` e mascaram e-mail.
- Dependência criptográfica: `golang.org/x/crypto` (Argon2id) e stdlib (`crypto/rand`, `crypto/sha256`, `crypto/subtle`).

## 8. Limitações

- Sem MFA/TOTP (P1).
- Sem verificação de e-mail.
- Sem SSO/OIDC.
- Sem exclusão de conta.
- Sem rate limit distribuído.
- Nenhuma auditoria externa de criptografia.
