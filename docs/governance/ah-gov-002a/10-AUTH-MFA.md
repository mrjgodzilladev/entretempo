# 10 — MFA e Requisitos de Autenticação (Frente I)

**Estado: PROPOSTA. NADA FOI IMPLEMENTADO.** Nenhuma dependência foi adicionada.
Não houve criptografia própria.

## 1. Requisitos reais recuperados

- M2 entrega identidade, sessão, CSRF, autorização e RLS; **MFA não estava no escopo** de M2A/M2B.
- A rodada R2 classificou "sem MFA" como risco Alto para exposição pública e recomendou resolvê-lo antes dela.
- O fluxo público de reserva **não cria conta** e não deve receber MFA.
- A recuperação de conta existe por token de reset (em desenvolvimento, notificador local).
- Exposição pública permanece bloqueada nesta operação.

## 2. Superfície de risco

| Ator | Pode | MFA? |
|---|---|---|
| Admin | cancelar/reagendar/transferir, criar usuários, mudar papéis/status, configurar catálogo e disponibilidade | **sim, prioritário** |
| Recepção | ver/criar/cancelar/reagendar reservas de todos | **sim, prioritário** |
| Profissional | própria agenda, disponibilidade, bloqueios | recomendado |
| Cliente público | reservar, gerenciar por token | não se aplica (sem conta) |
| Recuperação de senha | redefinir senha de qualquer conta | precisa de step-up e proteção própria |

## 3. Alternativas

| Opção | Segurança | Recuperação | UX | Complexidade | Offline/self-hosted | Acessibilidade |
|---|---|---|---|---|---|---|
| **TOTP** (RFC 6238) | boa; resiste a senha vazada | códigos de recuperação | digitar 6 dígitos | baixa-média | **sim**, sem serviço externo | boa, mas exige app |
| **WebAuthn/passkeys** | **forte**; resiste a phishing | passkey de backup + código | boa em device moderno | média-alta | sim | varia; autenticador pode ser difícil |
| **E-mail OTP** | média; depende do e-mail | o próprio e-mail | simples | baixa | depende de SMTP real (proibido agora) | boa |
| SMS OTP | fraca (SIM swap) | telefone | simples | depende de provedor | não | não recomendada |

## 4. Recomendação (hipótese, não homologada)

1. Antes de exposição pública: **MFA obrigatório para admin e recepção**, forte recomendação para profissional.
2. Mínimo viável: **TOTP** com códigos de recuperação de uso único, por não depender de e-mail real nem de hardware.
3. Preferível quando houver maturidade: **WebAuthn/passkey** como segundo fator padrão, TOTP como alternativa.
4. Step-up (segundo fator) para: mudar papel/status, resetar senha, criar admin, ver auditoria.
5. Nunca permitir que o MFA do cliente público seja exigido: ele não tem conta.

## 5. Critérios de implementação (antes de codar)

- Sem criptografia própria: TOTP via biblioteca consolidada ou HMAC-SHA1 padrão; WebAuthn via biblioteca consolidada.
- Segredo TOTP armazenado com proteção (não em log; acesso restrito; considerar cifra com chave de ambiente, usando primitiva padrão).
- Comparação em tempo constante; janela de ±1 passo; rate limit de tentativas; lockout.
- Códigos de recuperação hasheados, uso único, exibidos uma vez.
- Reset administrativo de MFA auditado; fluxo de recuperação documentado.
- Testes: enrolar, verificar, errar, expirar, recuperar, revogar, admin resetar, rate limit, sessão após MFA.
- Acessibilidade: alternativa sem app de terceiros e instruções claras.

## 6. Por que não nesta operação

MFA é nova funcionalidade de autenticação, exige dependência e desenho de recovery; a operação 002A é de correções direcionadas de M2. Fica como critério para autorização de M3/exposição. Sem MFA, o projeto **não** está pronto para público, mesmo com identidade, sessões e reservas passando nos testes locais.
