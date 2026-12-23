# 01 — Fontes Técnicas Consultadas

**Data**: 2026-12-22. Versões instaladas: Go 1.27.4, PostgreSQL 18.7,
Svelte 5 / TypeScript 5.9 / Vite 8 (frontend), Node 26.13.1.

| Fonte | Versão | URL | Consultada nesta sessão | Conclusão | Aplicabilidade |
|---|---|---|---|---|---|
| PostgreSQL Docs — Row Security Policies (§5.9) | 18.7 | https://www.postgresql.org/docs/18/ddl-rowsecurity.html | **sim (webfetch)** | Dono da tabela normalmente ignora RLS; superusuário/`BYPASSRLS` ignoram; sem política é default-deny; políticas rodam com privilégios de quem consulta (funções `SECURITY DEFINER` podem ampliar); integridade referencial ignora RLS (cuidado com canal encoberto); `row_security=off` gera erro em vez de filtrar silenciosamente; subconsultas de política podem ter corrida em READ COMMITTED. | Confirma que os testes de RLS devem usar `ah_app`, nunca o dono/superusuário; orienta a análise de `app_user`/`session`; justifica manter a retenção como comando do dono. |
| AWS Builders' Library — Making retries safe with idempotent APIs | página de 2026-12-22 | https://aws.amazon.com/builders-library/making-retries-safe-with-idempotent-APIs/ | **sim (webfetch)** | Identificador único fornecido pelo chamador; registro da sessão idempotente na mesma operação ACID das mutações; resposta semanticamente equivalente em repetição; mesma chave com intenção diferente → erro de validação; retenção do identificador é finita; requisições atrasadas devem receber o contrato original. | Desenho do reagendamento idempotente: chave do cliente, hash do intento, registro transacional, replay sem nova mutação e recuperação com token novo. |
| PostgreSQL Docs — Range Types | 18 | https://www.postgresql.org/docs/18/rangetypes.html | não (referência conceitual) | `tstzrange` com limites inclusivo/exclusivo representa intervalos de instantes sem ambiguidade. | Modelo `[)` da ocupação; comportamento verificado empiricamente contra 18.7. |
| PostgreSQL Docs — Constraints (EXCLUDE) | 18 | https://www.postgresql.org/docs/18/ddl-constraints.html | não (referência conceitual) | Exclusion constraints generalizam unicidade para operadores como `&&`, com predicado parcial. | `occupancy_no_overlap`; rejeição 23P01 provada em experimento. |
| PostgreSQL Docs — Transaction Isolation | 18 | https://www.postgresql.org/docs/18/transaction-iso.html | não (referência conceitual) | READ COMMITTED é o default; SERIALIZABLE exige retry. | Escolha C1+C2; não foi adotado SERIALIZABLE. |
| Go Documentation / Effective Go | 1.27 | https://go.dev/doc/ | não (referência conceitual) | `context` propaga cancelamento; `time.Time` carrega localização; `encoding/json` escapa. | Timeout HTTP, injeção de relógio nos testes, serialização. |
| OWASP ASVS / Authentication / Session Management / Authorization Cheat Sheets | vigente em 2026-12-22 | https://owasp.org/www-project-application-security-verification-standard/ · https://cheatsheetseries.owasp.org/ | não (referência conceitual) | Senhas com hash forte, respostas genéricas, sessão opaca com flags, CSRF, autorização server-side, menor privilégio. | Checklist da auditoria de identidade e segurança; nenhuma conformidade formal é declarada. |

Nenhum padrão arquitetural foi adotado por popularidade: a escolha de cada
mecanismo está justificada em seus documentos próprios por experimento ou
necessidade demonstrada.
