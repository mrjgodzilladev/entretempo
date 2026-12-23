# 08 — Segurança e Isolamento (G5/G6, Frente H)

**Modelo recuperado**: uma organização por instalação; papéis `admin`,
`professional` e `reception`; sessão opaca; autorização no servidor; RLS como
defesa em profundidade. Não há multi-tenancy SaaS, cobrança ou onboarding de
terceiros. Nenhuma afirmação de conformidade LGPD/GDPR/HIPAA é feita; não houve
avaliação jurídica competente. Todos os dados usados são sintéticos.

## 1. Autenticação e sessão

| Controle | Implementação | Estado |
|---|---|---|
| Senha | Argon2id, m=19 MiB, t=2, p=1, salt 16 B, PHC | OK; mínimo 12 caracteres |
| Comparação | constante (`subtle`) | OK |
| Lockout | 5 falhas → 15 min | OK; contador só zera no sucesso |
| Enumeração no login | resposta genérica + hash dummy | OK |
| Sessão | token 256 bits, hash SHA-256 no banco | OK |
| Cookie | `HttpOnly`, `SameSite=Lax`, `Secure` configurável | OK em HTTPS; `false` só em HTTP local |
| TTL | absoluto 12 h + inatividade 30 min, renovada por request | OK |
| Fixação | token novo a cada login | OK |
| Revogação | logout, troca de senha, papel, status | OK |
| CSRF | token sincronizador: header = cookie e hash na sessão | OK (403 provado) |
| MFA | **ausente** | bloqueia exposição pública |
| Reset de senha | token 30 min, hash, uso único, resposta genérica | OK; notificador é arquivo local de dev |

## 2. Autorização

- Matriz por papel em `authz.go`; `CanAccessProvider` restringe profissional ao próprio `provider_id`.
- Toda rota administrativa passa por `requireSession` + `requirePermission` + `csrf` (mutações).
- Rotas públicas não aceitam identidade do payload; escopo vem do slug.
- Profissional não pode transferir reserva (regra explícita); admin/recepção podem.

## 3. Isolamento por organização (RLS)

Papéis de banco: `ah_owner` (migrações/DDL) e `ah_app` (runtime, `NOSUPERUSER
NOBYPASSRLS`). Contexto por transação via `set_config(..., true)`, sem vazamento
entre requisições no mesmo pool (testado 3× intercalado).

| Tabela | RLS | Política |
|---|---|---|
| professional, service, availability_rule, availability_exception, holiday, block, customer, occupancy, booking_token, idempotency_key, outbox_message, audit_log | **sim** | `organization_id = app.current_organization_id()` |
| booking | **sim** | organização **e** (`role != professional` ou `provider_id = app.current_provider_id()`) |
| organization | **não** | necessária para resolver slug público e login |
| app_user | **não** | login por e-mail antes de existir contexto |
| session | **não** | validação por hash de token antes do contexto |
| password_reset_token | **não** | confirmação por hash antes do contexto |
| outbox_send_log, worker_heartbeat, schema_migrations | **não** | operacionais; sem coluna de organização (send_log referencia outbox) |

**Risco residual**: `ah_app` consegue ler todas as linhas de `app_user`
(inclusive hashes de senha) e `session`. Se houver SQL injection no runtime,
o dano potencial inclui credenciais de equipe de qualquer organização no mesmo
cluster. Em instalação de uma organização o impacto é menor, mas não é nulo.
Mitigação futura: políticas específicas para as consultas de login/sessão ou
funções `SECURITY DEFINER` estreitas. Também não há proteção contra o runtime
criar `app_user` arbitrário: o comando `bootstrap` usa `ah_app`, e o papel tem
INSERT/UPDATE/DELETE nessas tabelas.

## 4. IDOR / BOLA

- Reservas são acessadas por id com RLS de organização e profissional; recurso de outra organização responde 404.
- Tokens de gestão são hasheados, escopados à reserva e à organização; não autenticam outra reserva.
- `GetByToken` exige token não usado/revogado/não expirado.
- Teste de integração `TestRLSCrossOrganization` cobre SELECT/INSERT/UPDATE/DELETE entre organizações.
- **Lacuna**: não há teste HTTP ponta a ponta com duas organizações autenticadas.

## 5. CSRF, CORS e enumeração

- CSRF: POST admin sem token → 403. `SameSite=Lax` complementa.
- CORS: nenhum cabeçalho CORS é emitido; navegador fica restrito à mesma origem.
- Enumeração: login e reset com mensagens genéricas; tokens inválidos → 404.
- `X-Forwarded-For` é ignorado; sem política de proxy confiável, atrás de proxy o
  rate limit por IP vê o IP do proxy.

## 6. Rate limiting

Token bucket em memória por processo: login (IP e e-mail), criação pública,
disponibilidade. **Não é distribuído**; duas instâncias têm limites separados.
Rotas de gestão por token e reset/confirm não são limitadas. O mapa é limitado a
~10 mil chaves com descarte de entradas antigas.

## 7. Validação, SQL injection e XSS

- Todas as consultas usam parâmetros `$n`; não há concatenação de entrada do usuário em SQL (a busca usa `'%'||$2||'%'` como expressão parametrizada).
- JSON estrito; ids positivos; datas/instantes parseados.
- Svelte escapa HTML por padrão; não há `{@html}`; respostas são JSON.
- CSP: `default-src 'self'`, `script-src 'self'`, `style-src 'self' 'unsafe-inline'`, `frame-ancestors 'none'`, `base-uri 'none'`. `unsafe-inline` para estilo é ressalva.
- `X-Frame-Options: DENY`, `nosniff`, `Referrer-Policy: no-referrer`, `Permissions-Policy`. Sem HSTS (depende de TLS/proxy).

## 8. Segredos e logs

- Configuração por ambiente; `.env` ignorado; nenhuma credencial versionada real.
- Varredura heurística (`evidence/final/09-secret-scan.log`): nenhuma chave privada ou de nuvem. Há DSNs de laboratório com senhas triviais em evidências históricas (`postgres:postgres`, `ah_owner:owner`) — credenciais locais descartáveis, não segredos de produção.
- Logger redige chaves sensíveis e mascara e-mails.
- **Corrigido na R2**: token de gestão aparecia no path logado; agora `[REDACTED]`.

## 9. Privacidade e retenção

Dados de clientes (nome, e-mail, telefone, notas) ficam no PostgreSQL. A política
de retenção é provisória (24 meses PII/auditoria; 30 dias outbox, conforme D9) e
**não há job de expurgo nem anonimização** implementados. Backups herdam o
problema. Não há declaração de conformidade legal.

## 10. Achados por severidade

| ID | Sev. | Achado | Ação |
|---|---|---|---|
| S1 | Alta (para público) | Sem MFA | pendente; bloqueia exposição pública |
| S2 | Média | Rate limit não distribuído | documentado |
| S3 | Média | Sem política de proxy confiável | documentado |
| S4 | Média | Sem teste CSRF/XSS em navegador | Lighthouse snapshot feito; falta teste de fluxo |
| S5 | Média | Token de gestão é portador; sem idempotência no reagendamento | documentado |
| S6 | Média | E-mail duplicado possível após SMTP | at-least-once declarado |
| S7 | Média | Retenção de PII sem expurgo | decisão jurídica |
| S8 | Baixa | CSP `style-src 'unsafe-inline'`; sem HSTS | documentado |
| S9 | Média | `app_user`/`session` sem RLS; runtime pode criar contas | documentado |
| S10 | Baixa | Rotas de gestão sem rate limit | documentado |
| S11 | Baixa | `decodeJSON` ignora dados após o primeiro documento | documentado |

Nenhum achado **crítico** no código auditado. Não houve pentest.

## 11. Conclusão

**PASS com ressalvas** para o regime privado. Qualquer promoção a uso real exige
resolver S1 (MFA), S2/S3 (abuso/proxy), S7 (retenção) e S9 (RLS de credenciais),
além de auditoria externa. G9 permanece humano.
