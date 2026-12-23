# 16 — Regression Matrix

**Regra**: nenhum item não executado é PASS.

## 1. Qualidade e build

| Item | Comando | Status | Evidência |
|---|---|---|---|
| gofmt | `gofmt -l` | **PASS** | CI local |
| go vet | `go vet ./...` | **PASS** | CI local |
| Go build | `go build ./...` | **PASS** | CI local |
| Go test (unit) | `go test ./...` | **PASS** | CI |
| Go test (integração PostgreSQL) | `go test -p 1 ./...` com `TEST_DATABASE_URL`/`TEST_MIGRATION_URL` | **PASS** | CI |
| Race detector | `go test -race -p 1 ./internal/...` | **PASS** | log da operação |
| Fronteiras de módulos | `scripts/check-boundaries.sh` | **PASS** | log |
| svelte-check | `npm run check` | **PASS** (0 erros, 0 warnings) | log |
| Frontend build | `npm run build` | **PASS** | `web/dist` |
| CI local | `scripts/ci.sh` | **PASS** | log |
| Migrações up/down/status | teste de integração + CLI | **PASS** | `internal/migrate` |
| Backup/restore | `pg_dump`/`pg_restore` + checksum | **PASS** (md5 idêntico) | `logs/backup-restore.log` |
| HTTP smoke | 11 passos | **PASS** | `logs/http-smoke.log` |
| HTTP benchmarks | 17 configurações × 3 reps | **PASS COM RESSALVAS** | `15-HTTP-BENCHMARKS.md` |
| E2E de navegador | — | **NÃO EXECUTADO** | sem teste de navegador |
| Acessibilidade automatizada | — | **NÃO EXECUTADO** | `17-ACCESSIBILITY-REPORT.md` |
| `docker compose` | — | **BLOQUEADO** | daemon Docker parado |
| SMTP real | — | **NÃO EXECUTADO** | proibido nesta operação |

## 2. Experimentos SQL/Go

| Grupo | Status |
|---|---|
| 10 provas sequenciais (ledger, adjacência, buffer, cancelamento, reagendamento, org, duração, idempotência) | **PASS 10/10** |
| 7 provas de outbox (AH-GOV-001) | **PASS 7/7** |
| 8 provas RLS/IDOR/token | **PASS 8/8** |
| 25 cenários de domínio | **PASS 25/25** |
| Isolamento RLS (select/insert/update/delete, sem vazamento de GUC) | **PASS** |
| Upgrade inseguro de lock | **FALHA ESPERADA** (deadlock) → regra confirmada |
| Timeout + rollback + retry | **PASS** |
| Interrupção de conexão + recuperação | **PASS** |
| Concorrência 1/10/25/50/100 | **PASS** (0 sobreposições, 0 deadlocks) |

## 3. P0

A situação item a item está em `02-P0-SCOPE.md`: há itens IMPL, PARCIAL, PEND e P1. **O P0 não está fechado.**

## 4. Regressão do histórico

- Phase Zero: 72/72 hashes inalterados.
- AH-GOV-001: 106/106 hashes inalterados.
- Nenhum teste histórico foi apagado; nenhum resultado antigo foi reescrito.

## 5. Veredito

- Fundação, identidade, isolamento, domínio, concorrência e outbox: **verdes** nas camadas testadas.
- Experiência completa do P0: **incompleta**.
- Navegador/acessibilidade/Compose: **não executados**.
