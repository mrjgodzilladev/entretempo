# ADR-0008 — Sessões, tokens públicos e autorização

Status: **Proposta**

## Contexto

Há dois públicos de segurança distintos: a equipe autenticada (admin/profissional/recepção) e o cliente final sem conta, que acessa a reserva por link. O sistema lida com dados pessoais de clientes e precisa resistir a IDOR, CSRF, XSS, abuso e vazamento de links.

## Decisão proposta

### Sessões da equipe
- Sessão opaca no servidor: token aleatório de 256 bits, armazenado apenas como SHA-256 no banco.
- Cookie `HttpOnly`, `Secure`, `SameSite=Lax` (Strict onde não quebrar links), `Path=/`.
- Expiração absoluta + inatividade; rotação no login; revogação por dispositivo.
- Senha com **Argon2id**; política de senha mínima; rate limit de login.
- CSRF: token sincronizador (ou double-submit) em toda operação de estado; nunca confiar só em `SameSite`.
- Logout invalida no servidor.

### Tokens públicos de reserva
- Token aleatório de 256 bits, armazenado como SHA-256.
- Escopo explícito (`manage`, `cancel`, `reschedule`), expiração, revogação e uso auditado.
- Rotação após uso sensível (ex.: reagendar); link antigo revogado.
- Nunca conter e-mail/nome/ID em claro; a página busca pelo hash.
- Comparação em tempo constante no servidor.
- Rate limit por token/IP e respostas genéricas para token inválido/expirado.

### Autorização
- Toda operação verifica **recurso + ação + escopo** no servidor (nunca no frontend).
- Papéis fixos:
  - `admin`: configurações, equipe, todos os profissionais.
  - `professional`: própria agenda e próprios bloqueios; não altera configurações.
  - `reception`: criar/reagendar/cancelar em nome de clientes conforme escopo; não altera serviços/equipe.
- Objetos acessados por ID sempre filtram por escopo autorizado (evitar IDOR); retorno 404 quando negar para não vazar existência.
- RLS como defesa em profundidade nas tabelas de reserva/cliente.

### Abuso da página pública
- Rate limit por IP + token + profissional; idempotência; validação de entrada; honeypot/CAPTCHA opcional configurável (P1); limites de criação por janela.
- Sem revelar se um e-mail já é cliente.

### Entrada/saída
- Queries parametrizadas; ORM com bind.
- Escape contextual de saída; CSP restritiva; sem HTML cru de usuário.
- Validação de e-mail e sanitização de cabeçalhos.
- Uploads fora do MVP.

### Logs e segredos
- Sem senha, token, cookie, corpo de e-mail ou PII desnecessária.
- Redaction de campos sensíveis; request id em vez de payload.
- Segredos por ambiente/variável, nunca no banco em claro.

## Alternativas

- JWT stateless: mais difícil revogar e carrega claims; rejeitado para sessão de equipe, aceitável para token público de curta duração (não escolhido).
- Cookie de sessão sem CSRF token: rejeitado.
- Autorização só via RLS: insuficiente para regras de negócio; RLS é defesa extra.
- Link público previsível (ID): rejeitado (IDOR/enumeração).

## Consequências

- Rotação e revogação exigem armazenamento de sessões/tokens.
- Testes de segurança precisam cobrir acesso horizontal entre profissionais (POC já demonstrou RLS bloqueando IDOR; ver `18-experiment-evidence.md`).
- Nenhuma declaração de conformidade LGPD/GDPR é feita; avaliação jurídica é etapa separada.
