# 09 — Reproducibility (G6)

**Data**: 2026-12-22 · **Host**: CachyOS, kernel 7.3.7-2-cachyos, 16 CPUs.

## 1. Ambiente registrado

`evidence/01-environment.log`:

| Item | Versão |
|---|---|
| Go | 1.27.4 |
| Node | 26.13.1 |
| npm | 12.2.3 |
| Python | 3.14.10 |
| Podman | 6.2.1 (rootless) |
| PostgreSQL | 18.7 |
| Imagem | `docker.io/library/postgres:18-alpine`, digest `sha256:e36f9d7e8a6e720033ec2c0e2592d0bcbdd805a9dc76f03345ff107388c4af79` |
| Docker CLI | 29.10.1 (daemon **parado**) |

## 2. Dependências

**Go** (`go.mod`/`go.sum`): `github.com/jackc/pgx/v5 v5.13.0`, `puddle/v2 v2.2.3`, `pgpassfile v1.0.0`, `pgservicefile v0.0.0-20240606120523-5a60cdf6a761`, `golang.org/x/text v0.41.0`, `golang.org/x/sync v0.22.0`.

**Frontend** (`web/package.json`/`package-lock.json`): `svelte 5.63.0`, `vite 8.4.5`, `typescript 5.9.3`, `svelte-check 4.8.2`, `@sveltejs/vite-plugin-svelte 7.4.0`.

TypeScript 5.9.3 foi escolhido (não o 7.1.2 mais recente) porque o `svelte-check` declara suporte experimental a TS 7 e não checava arquivos `.svelte` sem um content mapper adicional. A decisão está registrada aqui e pode ser revista.

## 3. Comandos executados

### Fundação

```bash
go mod tidy
gofmt -w .
go vet ./...
go test ./...
go build -o bin/appointmenthub ./cmd/appointmenthub

# integração (PostgreSQL real)
TEST_DATABASE_URL='postgres://postgres:gov@127.0.0.1:55440/ahgov_test' \
  go test -count=1 ./internal/database ./internal/migrate

# frontend
cd web && npm install && npm run check && npm run build

# CI local completo
TEST_DATABASE_URL='postgres://postgres:gov@127.0.0.1:55440/ahgov_test' ./scripts/ci.sh
./scripts/check-boundaries.sh

# smoke HTTP
DATABASE_URL='postgres://postgres:gov@127.0.0.1:55440/ahdev' ./bin/appointmenthub migrate up
DATABASE_URL='postgres://postgres:gov@127.0.0.1:55440/ahdev' ./bin/appointmenthub serve
curl http://127.0.0.1:8080/healthz
```

### Laboratório de concorrência

```bash
podman run -d --rm --name ah-gov001-pg \
  -e POSTGRES_PASSWORD=gov -e POSTGRES_DB=ahgov \
  -p 127.0.0.1:55440:5432 \
  docker.io/library/postgres:18-alpine -c max_connections=250

podman exec -i ah-gov001-pg psql -U postgres -d ahgov -X -q < lab/01-schema.sql
podman exec -i ah-gov001-pg psql -U postgres -d ahgov -X -q < lab/02-ops.sql
podman exec -i ah-gov001-pg psql -U postgres -d ahgov -X    < lab/03-proofs.sql
./lab/04-lock-edge-cases.sh
podman exec -i ah-gov001-pg psql -U postgres -d ahgov -X    < lab/05-outbox-proofs.sql
podman exec -i ah-gov001-pg psql -U postgres -d ahgov -X    < lab/06-temporal.sql
python3 lab/temporal_cases.py

REPS=3 SAMPLES=300 ./lab/run-bench.sh main
REPS=1 ./lab/run-bench.sh naive    # 3 execuções
REPS=3 ./lab/run-bench.sh global
./lab/run-extra.sh                # corridas de 10 clientes + cancelamento vs. reagendamento
python3 lab/analyze_bench.py
```

A porta **55440** foi usada. A porta 55432 pertence a outro projeto (`commission-desk`) e não foi tocada.

## 4. Hashes

- Manifesto SHA-256 da Phase Zero: `evidence/00-phase-zero-sha256.txt`
- SHA-256 do manifesto: `b213e2e9df6466baa5b78cc7be0982eeb3eed4d11f3aa2518bf244339075b365`
- Inventário final desta operação: `evidence/06-operation-sha256.txt` (gerado no encerramento)
- Versões de dependências travadas por `go.sum` e `web/package-lock.json`.

## 5. O que é reproduzível

- Build, typecheck, testes unitários, integração PostgreSQL, migração up/down, backup/restore.
- Provas sequenciais, outbox, RLS/tokens, temporal.
- Estrutura de concorrência (scripts e cargas).

## 6. O que não é determinístico

- Deadlocks e suas contagens (variação comprovada entre execuções).
- Latências (máquina, cache, carga do host).
- tzdata (depende do sistema/versão).
- Resultados com horário de `now()`.

## 7. Bloqueios e não-execuções

| Item | Estado | Motivo |
|---|---|---|
| `docker compose` do dev stack | **NÃO EXECUTADO** | daemon Docker parado; caminho equivalente em Podman foi validado |
| Teste HTTP concorrente | **NÃO EXECUTADO** | não há endpoint de reservas em M1 |
| E2E de navegador | **NÃO EXECUTADO** | fora do escopo M1 (build/typecheck executados) |
| SMTP real | **NÃO EXECUTADO** | proibido; outbox validada com falha simulada |
| Auditoria de acessibilidade | **NÃO EXECUTADO** | sem UI de produto; protótipos apenas |
| Teste em Windows/macOS | **NÃO EXECUTADO** | ambiente Linux |
| CI remoto | **NÃO EXECUTADO** | sem repositório remoto; CI local executado |

Nenhum item não executado é declarado PASS.

## 8. Skips

Nesta operação, os testes de integração **foram executados** (TEST_DATABASE_URL definido) e o frontend foi checado. O CI foi desenhado para reportar skips explicitamente quando as dependências faltarem.
