# 08 — Security Review (G6)

**Escopo**: fundação M1 e mecanismos de laboratório. Não é auditoria externa nem declaração de conformidade.

## 1. Método

Revisão de código, testes automatizados, varredura de segredos, inventário de dependências e licenças, provas de isolamento em PostgreSQL, análise do threat model da Phase Zero.

## 2. Verificações

| Controle | Método | Resultado |
|---|---|---|
| Secrets hardcoded | grep de credenciais/chaves em arquivos de produto | **PASS** (nenhum) |
| `.env` commitado | find | **PASS** (nenhum; `.env.example` apenas) |
| Chaves privadas | grep | **PASS** |
| Configuração segura por padrão | validação de `DATABASE_URL`, locale, log level | **PASS** |
| SQL parametrizado | pgx com argumentos; migrações são SQL estático | **PASS** (revisão) |
| Fronteiras de autorização | matriz desenhada (D5); implementação é M2 | **NÃO IMPLEMENTADO** |
| Isolamento entre organizações | prova SQL: mesmo provider/horário em 2 orgs, 1 reserva cada | **PASS** (mecanismo) |
| Validação de entrada | config + Accept-Language; sem formulários em M1 | **PARCIAL** |
| Política de logs | redaction de senha/token/secret/cookie; máscara de e-mail | **PASS** (teste unitário) |
| Erros sem informação sensível | envelope + request id; panic não vaza detalhe | **PASS** (teste) |
| Migração em banco vazio | integração PostgreSQL | **PASS** |
| Reprodutibilidade | `scripts/ci.sh` + lockfiles | **PASS** no ambiente |
| Compatibilidade de licenças | inventário Go/npm | **PASS para uso** (ver §4) |
| Build e typecheck | Go build; svelte-check 0 erros | **PASS** |
| Testes de integração PostgreSQL | banco real | **PASS** |
| Dependências vulneráveis | `npm audit` | 0 reportadas no momento |

## 3. Achados

| ID | Severidade | Achado | Ação |
|---|---|---|---|
| S1 | **Alta (aberta)** | Autenticação, sessão, CSRF, rate limit e autorização não existem em M1 | Implementar em M2 com testes negativos antes de qualquer UI administrativa |
| S2 | Média | CSP permite `style-src 'unsafe-inline'` | Revisar quando o build estabilizar; documentar exceção |
| S3 | Média | Sem `Strict-Transport-Security` (depende de HTTPS no deploy) | Adicionar no deploy TLS |
| S4 | Média | Sem teste de navegador/XSS real | E2E no M3 |
| S5 | Baixa | `X-Frame-Options` e CSP podem ser redundantes | Manter ambos é aceitável |
| S6 | Baixa | Sem SBOM formal | P1 |
| S7 | Informativa | `app_meta` não tem dados sensíveis | — |

Nenhum achado crítico na fundação. O achado S1 é intencionalmente de M2, mas deve ser tratado como bloqueador de qualquer interface administrativa.

## 4. Licenças

- Go: pgx/puddle/pgpassfile/pgservicefile (MIT-like, Jack Christensen), x/text e x/sync (BSD-3), testify (MIT), go-spew (ISC), yaml.v3 (MIT/Apache). Todas permissivas.
- npm: maioria MIT; Apache-2.0 (TypeScript, aria-query, axobject-query, detect-libc); MPL-2.0 (lightningcss, dependência de build do Vite); BSD-3 (source-map-js); ISC.
- Apache-2.0 é compatível com uso dessas dependências. MPL-2.0 exige manter o código-fonte de modificações do próprio lightningcss, se houver; não há modificação.
- PostgreSQL License não é afetada (servidor separado).

## 5. Threat model M1 (resumo)

Não há superfície de autenticação ou dados de clientes em M1. As ameaças relevantes são:
- Exposição de segredos em logs → testado.
- Erro interno vazando SQL/DSN → testado.
- Health/readiness revelando detalhes → retorna apenas estado e versão.
- Dependência comprometida → lockfiles + auditoria.
- Abuso de endpoints → sem estado, sem dados pessoais; rate limit é M2.

## 6. Privacidade

M1 não coleta dados pessoais. A política de retenção D9 (24 m PII/auditoria, 30 d outbox) está registrada no PRD e será implementada nas milestones de domínio. Nenhum dado real foi usado.

## 7. Não afirmado

Não há conformidade com LGPD, GDPR, HIPAA ou ISO 27001. Não há teste de penetração. Não há garantia de segurança integral.
