# 20 — Change Inventory

## 1. Baseline e preservação

| Item | Resultado |
|---|---|
| Phase Zero (72 arquivos) | **72/72 hashes inalterados** |
| AH-GOV-001 (106 arquivos no manifesto) | **106/106 hashes inalterados** |
| Projetos vizinhos | não tocados (porta 55432 do `commission-desk` não usada) |
| Git | nenhum repositório, commit, push, tag ou deploy |

Manifesto de entrada: `evidence/00-baseline-sha256.txt` (178 arquivos; SHA-256 `db8d0d91…`).
Manifesto de saída: `evidence/99-operation-sha256.txt`.

## 2. Código de produto

### Novos pacotes Go (M2)

| Área | Arquivos |
|---|---|
| `internal/authz` | `authz.go`, `authz_test.go` |
| `internal/identity` | `password.go`, `session.go`, `auth.go`, `ratelimit.go` + testes (`password_test`, `ratelimit_test`, `auth_integration_test`) |
| `internal/scheduling` | `temporal.go`, `availability.go`, `locks.go`, `tokens.go`, `booking.go`, `admin.go` + `temporal_test`, `booking_integration_test` |
| `internal/notifications` | `outbox.go`, `outbox_test.go` |
| `internal/audit` | `audit.go` |
| `internal/database` | `tenant.go` |
| `internal/httpserver` | `api_helpers.go`, `api_auth.go`, `api_admin.go`, `api_public.go`; `server.go`/`server_test.go` modificados |
| `cmd/appointmenthub` | `main.go` modificado (bootstrap, wiring, rate limits, pool) |
| `internal/config` | `config.go`/`config_test.go` modificados (sessão, cookie, pool, limites) |
| `migrations/` | `0002_identity`, `0003_scheduling`, `0004_outbox_audit`, `0005_rls` (up/down) |
| `tools/loadgen` | gerador de carga HTTP |
| `scripts/` | `bootstrap-db.sh` novo; `ci.sh` modificado |

### Frontend

`web/src/api.ts`, `messages.ts`, `App.svelte`, `app.css` modificados/expandidos; `web/package.json`/lock com Svelte 5.63, Vite 8.4.5, TypeScript 5.9.3, svelte-check 4.8.2.

### Documentação de produto

`README.md` atualizado para M2; `docs/architecture/modules.md` existente.

## 3. Governança e evidências

- 22 documentos: `00-BASELINE-AUDIT.md` … `21-MASTER-REPORT.md` (este pacote).
- `evidence/`: 65+ arquivos, incluindo 51 JSONs brutos de benchmark HTTP, logs de CI, race, backup/restore, dependências, segredos, temporal, e scripts/seeds.

## 4. Arquivos preexistentes modificados

`README.md`, `scripts/ci.sh`, `internal/config/config.go`, `internal/config/config_test.go`, `internal/httpserver/server.go`, `internal/httpserver/server_test.go`, `cmd/appointmenthub/main.go`, `web/src/api.ts`, `web/src/messages.ts`, `web/src/App.svelte`, `web/src/app.css`, `go.mod`, `go.sum`, `web/package.json`, `web/package-lock.json`.

Nenhum arquivo da Phase Zero ou de AH-GOV-001 foi alterado.

## 5. Efeitos no ambiente

| Efeito | Estado |
|---|---|
| Contêiner `ah-gov002-pg` (PostgreSQL 18.7, porta 55450) | criado nesta operação; encerrado no final |
| Bancos `ahgov2`, `ahdev`, `ahtest`, `ahbench`, `ahbench_restore` | dentro do contêiner descartável |
| `bin/appointmenthub`, `bin/loadgen` | builds locais |
| `web/node_modules`, `web/dist` | artefatos locais ignorados |

## 6. Controles de escopo

Sem repositório remoto; sem dados pessoais reais; sem e-mail real; sem serviços contratados; sem M3; sem homologação em nome do proprietário.
