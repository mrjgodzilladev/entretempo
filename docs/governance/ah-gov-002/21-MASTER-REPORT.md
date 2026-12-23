# 21 — Master Report (G8)

**Operação**: AH-GOV-002 · M2 Security Foundation & Booking Engine
**Data**: 2026-12-22 · **Proprietário**: MRJGodzilla · **Regime**: pré-alpha privado
**Classificação**: **PRONTO COM RESSALVAS** · **G9 (homologação humana): PENDENTE**

> Não há aprovação de produção, segurança integral ou conformidade legal. Nenhum commit, repositório remoto ou deploy foi feito. Nenhum dado pessoal real foi usado.

## 1. Estado inicial e final

**Inicial**: M1 homologado condicionalmente; fundação Go/Svelte/PostgreSQL; nenhum domínio de reservas; Phase Zero e AH-GOV-001 com 72 e 106 arquivos verificados por hash.

**Final**:
- M2A: identidade, sessões, CSRF, rate limit, autorização, RLS e isolamento por organização implementados e testados.
- M2B: disponibilidade, reservas, bloqueios, cancelamento, reagendamento, transferência, idempotência, outbox e auditoria implementados e testados.
- Protocolo S/X organizacional revisado e provado.
- 22 documentos em `docs/governance/ah-gov-002/` e evidências.
- Nenhum M3 iniciado.

## 2. Arquivos

Detalhe em `20-CHANGE-INVENTORY.md`: 44 arquivos Go no módulo, 10 migrações SQL, frontend Svelte/TS, loadgen, scripts, 22 documentos de governança e evidências. Phase Zero e AH-GOV-001 permanecem intactos por hash.

## 3. Resultado M2A

**APROVADO COM RESSALVAS** (`08-M2A-GATE.md`).

- Login/logout, sessão opaca hasheada, TTL absoluto + inatividade, rotação, revogação.
- CSRF sincronizador validado (HTTP 403 sem token; 201 com).
- Argon2id, lockout, rate limit local, reset de senha com token hasheado.
- Papéis admin/profissional/recepção; autorização no servidor; RLS com papel real sem `BYPASSRLS`.
- Isolamento entre organizações provado em SELECT/INSERT/UPDATE/DELETE e sem vazamento de GUC entre requisições no mesmo pool.
- Ressalvas: sem MFA, rate limit não distribuído, matriz não exaustiva, sem teste de CSRF/XSS em navegador.

## 4. Resultado M2B

**IMPLEMENTADO E TESTADO NO NÚCLEO, P0 INCOMPLETO** (`09-BOOKING-DOMAIN.md`, `02-P0-SCOPE.md`).

- 25/25 cenários de domínio PASS; RLS PASS.
- Ledger único de ocupação; buffers; bloqueios individuais e globais.
- Cancelamento com janela, reagendamento preservando original, transferência multi-profissional.
- Idempotência (1 criada + N−1 replays; chave com payload diferente rejeitada).
- Outbox em duas fases com versão e finalização condicional.
- Pendências: agenda administrativa visual (UIX-2), página pública final, conclusão/no-show via HTTP, CRUD completo de profissionais/serviços/regras/feriados, tela de recepção.

## 5. Gates

| Gate | Estado |
|---|---|
| G0 Contexto/baseline | **PASS** (72 + 106 hashes) |
| G1 P0 reconciliado | **PASS** (lista integral, status honesto) |
| G2 Protocolo de locks | **PASS** (S/X + ordem total; upgrade inseguro demonstrado) |
| G3 Experimentos | **PASS** (SQL + integração Go + HTTP) |
| G4 Estrutura arquitetural | **PASS** |
| G5 Migrações/PostgreSQL | **PASS** (up/down; backup/restore md5 idêntico) |
| G6 Segurança/qualidade | **PASS COM RESSALVAS** (S1–S8) |
| G7 Conselhos V1–V4 | **PASS** (simulados) |
| G8 Relatório | **PASS** (este) |
| G9 Homologação humana | **PENDENTE** |

## 6. Testes reais e simulados

**Reais**: CI local (gofmt, vet, testes, integração PostgreSQL, frontend check/build, build), race detector, 10 provas sequenciais, 7 de outbox, 8 de RLS/token, 25 de domínio, isolamento RLS, upgrade/timeout/conexão, benchmarks HTTP (17 configurações × 3 repetições), smoke HTTP de 11 passos, backup/restore.

**Simulados**: lentes V1–V4, personas. Nenhum teste de navegador, acessibilidade automatizada, SMTP real ou Compose.

## 7. Métricas HTTP (resumo; detalhe em `15-HTTP-BENCHMARKS.md`)

- Disponibilidade: p95 de 1,3 ms (1 cliente) a 23,4 ms (100), ~4,6 mil req/s.
- Reserva no mesmo profissional: p95 de 1,9 ms (1) a 164 ms (100); sempre 1 aceita + N−1 conflitos.
- Profissionais distintos: p95 62 ms com 100.
- Organizações distintas: p95 109 ms; 1 aceita por organização.
- Reserva vs. bloqueio: 1 vencedor; p95 125 ms.
- Cancelamento: p95 649 ms; 1 cancelado + 49 terminais.
- Reagendamento: p95 378 ms; 1 movido + conflitos preservados.
- Transferência: p95 588 ms; 600/600 respostas 200.
- Idempotência: 1 criada + 597 replays; p95 114 ms.
- Integridade: **0 sobreposições, 0 deadlocks, 0 timeouts, 0 panics**; retentativas 0.
- Limitações: uma máquina, sem p99.9, 3 repetições, pool de 50, sem latência de rede.

## 8. Achados de segurança

| ID | Severidade | Achado | Ação |
|---|---|---|---|
| S1 | Alta (M2) | Autenticação/sessão existem, mas sem MFA | P1; bloqueia exposição pública |
| S2 | Média | Rate limit em memória, não distribuído | Documentado; avaliar em M3 |
| S3 | Média | Sem política de proxy confiável | Documentado |
| S4 | Média | Sem teste CSRF/XSS em navegador | M3 |
| S5 | Média | Token de gestão é portador até expirar | Expiração/rotação/revogação |
| S6 | Média | Janela de e-mail duplicado pós-SMTP | At-least-once declarado |
| S7 | Média | Retenção de PII depende de parecer jurídico | D9 provisória |
| S8 | Baixa | CSP com `style-src 'unsafe-inline'` | Revisar |

Nenhum achado crítico no código de M2.

## 9. Riscos residuais

Adoção/mercado; Cal.diy; nome/identidade não homologados; P0 incompleto; acessibilidade não auditada; MFA ausente; rate limit local; duplicata de e-mail; retenção de PII; disciplina do protocolo de locks; evidência de uma máquina; insider/operador.

## 10. Pareceres V1–V4 (simulados)

- **V1 Estratégia**: GO CONDICIONAL — núcleo diferenciável, produto incompleto, sem validação de usuários.
- **V2 UX**: GO CONDICIONAL — console funcional, sem agenda visual, acessibilidade não testada.
- **V3 Engenharia**: GO — arquitetura, testes, RLS, locks e outbox sólidos; ressalvas documentadas.
- **V4 Adversarial**: GO CONDICIONAL — bloquear exposição pública até MFA/rate limit distribuído/auditoria de acessibilidade.

Consolidado: **PRONTO COM RESSALVAS**.

## 11. Decisões humanas pendentes

1. Nome comercial e domínio (D1).
2. Identidade visual/logo (D8).
3. Parecer jurídico de licença, marca e retenção (D2/D9).
4. Homologação de M2 (G9) e autorização de M3.
5. Fechamento do P0 restante (UIX-2, BKG-1 final, etc.).
6. Política de MFA/rate limit distribuído antes de exposição pública.
7. Revisão do protocolo se o proprietário quiser transferências mais concorrentes (hoje X(org)).

## 12. Recomendação para M3

Após G9:

1. Agenda administrativa visual (diária/semanal, por profissional) e página pública final.
2. Auditoria de acessibilidade e teste de navegador.
3. MFA e rate limit resistente a múltiplas instâncias (sem tornar Redis obrigatório: avaliar tabela no Postgres).
4. Teste de abuso da página pública.
5. Completar P0 (conclusão/no-show, CRUD restante, feriados).
6. Não adicionar integrações externas antes de nova governança.

O núcleo de concorrência e isolamento está pronto para ser reutilizado, não reescrito.

## 13. Classificação

**PRONTO COM RESSALVAS** para homologação de M2. As ressalvas são o P0 incompleto, a acessibilidade não auditada, o limite de evidência de uma máquina e os riscos de segurança residuais.

**G9 permanece pendente. Aguardo homologação humana e autorização para M3.**
