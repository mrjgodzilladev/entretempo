# 15 — Master Report (G8)

**Operação**: AH-GOV-001 · M1 Foundation & Architecture Validation
**Data**: 2026-12-22 · **Proprietário**: MRJGodzilla · **Executor**: agente SubQ Savant
**Classificação**: **PRONTO COM RESSALVAS** · **G9 (homologação humana): PENDENTE**

> Nenhuma aprovação de produção, estabilidade ou segurança integral é declarada. Nenhum commit, repositório remoto, deploy ou e-mail real foi executado.

## 1. Estado inicial e final

**Inicial**: diretório com apenas `docs/governance/phase-zero/` (72 arquivos, 290.710 bytes), sem Git, sem código de produto, Docker daemon parado, PostgreSQL não instalado no host, Podman rootless com imagem `postgres:18-alpine`.

**Final**:
- Fundação M1 em Go + Svelte/TS estrito + PostgreSQL, compilando e testada.
- 16 documentos de governança em `docs/governance/ah-gov-001/`.
- Evidências de concorrência, outbox, temporalidade, licenças e segredos.
- Nenhum arquivo da Phase Zero alterado (72/72 hashes conferidos).
- Nenhum repositório Git, commit, push, tag, deploy ou serviço externo.
- M2 **não** iniciado.

## 2. Gates

| Gate | Tema | Estado |
|---|---|---|
| G0 | Contexto e baseline | **PASS** (72 hashes; ambiente registrado) |
| G1 | Decisões e escopo reconciliados | **PASS** (D1–D10 em `01-OWNER-DECISIONS.md`) |
| G2 | Protocolo de concorrência revisado | **PASS** (S/X organizacional + ordem total; `03-LOCK-PROTOCOL.md`) |
| G3 | Experimentos reproduzidos | **PASS** (12/12 experimentos na camada SQL; `04-CONCURRENCY-REPORT.md`) |
| G4 | Estrutura arquitetural implementada | **PASS** (Go/Svelte/módulos/fronteiras) |
| G5 | Migrações e PostgreSQL verificados | **PASS** (up/down/status; backup/restore) |
| G6 | Segurança e qualidade | **PASS COM RESSALVAS** (S1 ausente por escopo M1; sem auditoria externa) |
| G7 | Parecer das quatro lentes | **PASS** (interno; `13-COUNCIL-REVIEW.md`) |
| G8 | Relatório consolidado | **PASS** (este documento) |
| G9 | Homologação humana | **PENDENTE** |

Nenhum gate é declarado aprovado pelo proprietário.

## 3. Arquivos produzidos e modificados

- **Modificados**: nenhum arquivo preexistente. A Phase Zero foi verificada por hash (72/72 iguais).
- **Criados**:
  - Produto: `cmd/`, `internal/` (9 pacotes), `migrations/`, `web/` (Svelte), `scripts/`, `deploy/`, `Makefile`, `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `LICENSE` (Apache-2.0), `.env.example`, `.gitignore`.
  - Governança: `docs/governance/ah-gov-001/00…15` + `evidence/`.
- Inventário detalhado e hashes: `14-CHANGE-INVENTORY.md` e `evidence/06-operation-sha256.txt`.

## 4. Resultados reais dos testes

| Área | Resultado |
|---|---|
| Go: build, vet, gofmt | **PASS** |
| Go: unit tests (8 pacotes) | **PASS** |
| Go: integração PostgreSQL (`database`, `migrate`) | **PASS** |
| Svelte/TS: `svelte-check` | **PASS** (0 erros, 0 warnings) |
| Svelte/TS: build Vite | **PASS** |
| CI local (`scripts/ci.sh`) | **PASS** (sem skips nesta execução) |
| Fronteiras de módulos | **PASS** |
| Migração up/down/status em banco vazio | **PASS** |
| Backup/restore da fundação | **PASS** (checksum idêntico) |
| Provas sequenciais de reserva | **10/10 PASS** |
| Outbox | **7/7 PASS** |
| RLS/IDOR/tokens (reexecução) | **8/8 PASS** |
| Concorrência 1/10/25/50/100 | **PASS** (0 sobreposições; 0 deadlocks observados no protocolo) |
| Global vs. comum (3 reps) | **PASS** (global aceita, 200 conflitos, p95 137–148 ms) |
| Transferências A↔B | **PASS** (50/50 movidas por rep) |
| Reserva vs. bloqueio | **PASS** (1 aceita + 49 conflitos por rep) |
| Idempotência sob carga | **PASS** (1 criada + 299 replays por rep) |
| Falha no meio + recuperação | **PASS** (0 linhas parciais; 100 recuperadas) |
| Interrupção de conexão | **PASS** (0 parcial; retry 1 reserva) |
| Upgrade inseguro S→X | **FALHA ESPERADA** (deadlock) → upgrade proibido |
| Timeout de lock + retry | **PASS** |
| Gap/fold/offsets | **PASS com achado**: round-trip UTC→local→UTC falha 1× por fuso com DST (hora repetida) |
| Concorrência HTTP ponta a ponta | **NÃO EXECUTADO** (sem endpoint de reserva em M1) |
| E2E de navegador / acessibilidade | **NÃO EXECUTADO** (fora do escopo M1) |
| `docker compose` | **BLOQUEADO** (daemon Docker parado) |

## 5. Evidências reproduzíveis

Ver `09-REPRODUCIBILITY.md`. Scripts SQL, logs e ambiente em `evidence/`; dependências travadas por `go.sum` e `package-lock.json`.

## 6. Riscos residuais

| Risco | Nível | Observação |
|---|---|---|
| Auth/CSRF/rate limit/authorization ausentes (S1) | **Alto** | Bloqueia qualquer interface administrativa; M2 |
| Abuso da página pública | Médio | Rate limit é M2 |
| Link de gestão exposto (Referer/histórico) | Médio | `Referrer-Policy: no-referrer` + expiração/rotação |
| Duplicata de e-mail na janela pós-SMTP | Médio | At-least-once declarado |
| PII/retenção e backups | Médio | D9 provisória; parecer jurídico pendente |
| Disciplina do protocolo de locks | Médio | Helper obrigatório e revisão |
| Nome/identidade | Alto | Não homologados |
| Adoção/mercado | Alto | Sem entrevistas |
| Cal.diy (MIT, 51k estrelas) | Alto | Diferenciação precisa ser sentida |
| Acessibilidade | Médio | Não testada |
| Compose não executado | Baixo | Caminho Podman equivalente validado |
| Evidência limitada ao banco | Médio | E2E em M3 |

## 7. Pareceres V1–V4 (simulados)

- **V1 produto/mercado**: GO CONDICIONAL. Espaço real; faltam entrevistas e posicionamento.
- **V2 UX/design**: GO CONDICIONAL. Duas direções boas; nada testado com pessoas.
- **V3 engenharia**: GO. Fundação sólida, testada e documentada.
- **V4 adversarial**: GO CONDICIONAL. Bloqueia exposição pública até S1; alerta contra excesso de confiança.

Consolidado: **GO CONDICIONAL**, com divergências registradas em `13-COUNCIL-REVIEW.md`.

## 8. Decisões que ainda dependem do proprietário

1. Nome comercial (D1) e domínio.
2. Identidade visual (D8).
3. Revisão jurídica de licença, marca e retenção (D2/D9).
4. Homologação de M1 (G9) e autorização de M2.
5. Confirmação final do P0 (D4 condicional).
6. Política comercial (SaaS próprio, serviços ou comunidade) que afeta a licença.

## 9. Recomendação para M2

Após G9:

1. Identidade, sessão, CSRF, rate limit e autorização com testes negativos (fechar S1).
2. Modelo de domínio e ocupação, com testes de propriedade da disponibilidade.
3. API de reserva com testes HTTP concorrentes.
4. Nenhuma integração externa (calendário, pagamento, mensageria).
5. Manter SQLite fora, Redis fora e a constraint como defesa final.

## 10. O que não é afirmado

- Não é production-ready.
- Não há segurança integral.
- Não há conformidade LGPD/GDPR/HIPAA.
- Não há ausência universal de deadlocks.
- Não há validação de usuário real.
- Não há nome ou marca aprovados.

## 11. Classificação

**PRONTO COM RESSALVAS** para homologação de M1. As ressalvas são as não-execuções registradas, S1 (M2) e as decisões abertas do proprietário.

**G9 permanece pendente. Aguardo homologação humana e autorização para M2.**
