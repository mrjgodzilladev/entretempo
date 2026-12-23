# 14 — Change Inventory

**Operação**: AH-GOV-001 · **Data**: 2026-12-22

## 1. Baseline

- Manifesto SHA-256 da Phase Zero: `evidence/00-phase-zero-sha256.txt` (72 arquivos).
- Verificação ao final da operação: **72/72 arquivos inalterados** (`sha256sum -c`).
- Nenhum documento histórico foi apagado ou reescrito. Reconciliações ficam em `01-OWNER-DECISIONS.md`.

## 2. Arquivos modificados

**Nenhum arquivo preexistente foi modificado.**

## 3. Arquivos criados

### Produto (fundação M1)

| Área | Arquivos | Observação |
|---|---|---|
| Go de produção | 10 | `cmd/appointmenthub`, `config`, `apperr`, `logging`, `i18n`, `health`, `database`, `migrate`, `httpserver`, `web/embed.go` + `migrations/embed.go` |
| Go de teste | 8 | unitários + integração |
| Migração SQL | 2 | `0001_init.up/down.sql` |
| Frontend | 10 fontes + lockfile | Svelte 5, Vite 8, TS 5.9 estrito; `dist/` gerado (build) |
| Configuração/scripts | `Makefile`, `.env.example`, `.gitignore`, `scripts/ci.sh`, `scripts/check-boundaries.sh`, `deploy/compose.dev.yml` | |
| Documentos do produto | `README.md`, `CONTRIBUTING.md`, `SECURITY.md`, `LICENSE` (Apache-2.0), `docs/architecture/modules.md` | |

### Governança desta operação

`00-BASELINE-AUDIT.md` … `15-MASTER-REPORT.md` (16 documentos, incluindo este).

### Evidências

`evidence/` com 213 arquivos, incluindo:
- 25 arquivos de laboratório (`lab/*.sql`, `lab/pg/*.sql`, `run-bench.sh`, `run-extra.sh`, `04-lock-edge-cases.sh`, `parse_pgbench.py`, `analyze_bench.py`, `temporal_cases.py`);
- 182 logs (incluindo logs brutos por transação do pgbench);
- inventários de ambiente, dependências, licenças e segredos;
- manifesto de hashes da operação (`06-operation-sha256.txt`).

## 4. Efeitos no ambiente

| Efeito | Estado |
|---|---|
| Contêiner descartável `ah-gov001-pg` (PostgreSQL 18.7, porta 55440) | criado durante a operação; encerrado ao final |
| Bancos descartáveis `ahgov`, `ahgov_test`, `ahdev`, `ahdev_restore` | dentro do contêiner descartável |
| `bin/appointmenthub` (build) | gerado localmente |
| `web/node_modules/` e `web/dist/` | gerados localmente (ignorados por `.gitignore`) |
| Outro projeto do proprietário | **não tocado** (porta 55432 pertence ao `commission-desk` e não foi usada) |

## 5. Controles de escopo

- Nenhum repositório remoto criado.
- Nenhum `git init`, staging, commit, push, tag ou deploy.
- Nenhum serviço externo contratado.
- Nenhum dado pessoal real.
- Nenhum e-mail enviado.
- M2 não iniciado.

## 6. Verificação de hashes

O manifesto `evidence/06-operation-sha256.txt` cobre os arquivos-fonte e documentos produzidos nesta operação (exclui `node_modules`, `bin`, `dist` gerado e ele próprio).
