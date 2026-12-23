# 18 — Reproducibility

## 1. Ambiente

| Item | Valor |
|---|---|
| SO | CachyOS, kernel 7.3.7-2-cachyos, 16 CPUs |
| Go | 1.27.4 |
| Node / npm | 26.13.1 / 12.2.3 |
| Python | 3.14.10 |
| Podman | 6.2.1 rootless |
| PostgreSQL | 18.7 (`postgres:18-alpine`, digest `sha256:e36f9d…af79`) |
| Docker | CLI 29.10.1, **daemon parado** |

## 2. Banco de laboratório

```bash
podman run -d --rm --name ah-gov002-pg \
  -e POSTGRES_PASSWORD=gov -e POSTGRES_DB=ahgov2 \
  -p 127.0.0.1:55450:5432 docker.io/library/postgres:18-alpine \
  -c max_connections=300

# papéis (uma vez)
podman exec -i ah-gov002-pg psql -U postgres -d ahgov2 <<'SQL'
CREATE ROLE ah_owner LOGIN PASSWORD 'owner';
CREATE ROLE ah_app LOGIN PASSWORD 'app' NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE;
SQL

# bancos descartáveis
for db in ahdev ahtest ahbench; do podman exec ah-gov002-pg createdb -U postgres -O ah_owner "$db"; done

# migrações (owner) + bootstrap + seed
export DATABASE_URL='postgres://ah_app:app@127.0.0.1:55450/ahbench'
export MIGRATION_DATABASE_URL='postgres://ah_owner:owner@127.0.0.1:55450/ahbench'
go run ./cmd/appointmenthub migrate up
BOOTSTRAP_ORG_NAME='Bench A' BOOTSTRAP_ORG_SLUG='bench-a' \
BOOTSTRAP_ADMIN_EMAIL='admin@bench.test' BOOTSTRAP_ADMIN_PASSWORD='Bench-Password-123' \
  go run ./cmd/appointmenthub bootstrap
podman exec -i ah-gov002-pg psql -U ah_owner -d ahbench -X -q -v ON_ERROR_STOP=1 \
  < docs/governance/ah-gov-002/evidence/bench/seed.sql
```

## 3. Testes

```bash
export TEST_DATABASE_URL='postgres://ah_app:app@127.0.0.1:55450/ahtest'
export TEST_MIGRATION_URL='postgres://ah_owner:owner@127.0.0.1:55450/ahtest'

go test -p 1 ./...
go test -race -p 1 ./internal/...
./scripts/ci.sh
./scripts/check-boundaries.sh
```

`-p 1` é obrigatório: os pacotes compartilham um único banco descartável.

## 4. Frontend

```bash
cd web
npm ci        # ou npm install no primeiro setup
npm run check
npm run build
```

## 5. Servidor HTTP e benchmarks

```bash
go build -o bin/appointmenthub ./cmd/appointmenthub
go build -o bin/loadgen ./tools/loadgen

DATABASE_URL='postgres://ah_app:app@127.0.0.1:55450/ahbench' \
APP_COOKIE_SECURE=false DB_MAX_CONNS=50 \
RATE_LIMIT_LOGIN=100000 RATE_LIMIT_PUBLIC=100000 RATE_LIMIT_AVAILABILITY=100000 \
  ./bin/appointmenthub serve &

curl -c /tmp/bench-jar -X POST -H 'Content-Type: application/json' \
  -d '{"email":"admin@bench.test","password":"Bench-Password-123"}' \
  http://127.0.0.1:8080/api/v1/auth/login
# extrair ah_session e ah_csrf do jar

REPS=3 bash docs/governance/ah-gov-002/evidence/bench/run-http-bench.sh
```

Smoke: `docs/governance/ah-gov-002/evidence/http-smoke.sh`.

## 6. Hashes

- Baseline de entrada: `evidence/00-baseline-sha256.txt` (178 arquivos; SHA-256 do manifesto `db8d0d91…`).
- Manifesto final desta operação: `evidence/99-operation-sha256.txt` (gerado no encerramento; exclui `node_modules`, `bin`, `dist` e ele próprio).

## 7. Determinismo

Reproduzível: build, typecheck, testes, migrações, backup/restore, provas sequenciais.
Não determinístico: latências, deadlocks, resultados que dependem de `now()`.
Deadlocks não foram observados nesta operação com o protocolo; isso não prova ausência universal.

## 8. Bloqueios e não-execuções

| Item | Estado | Motivo |
|---|---|---|
| `docker compose` | NÃO EXECUTADO | daemon Docker parado; caminho Podman equivalente usado |
| E2E de navegador | NÃO EXECUTADO | fora do escopo M2; build/typecheck apenas |
| Acessibilidade automatizada | NÃO EXECUTADO | sem auditoria de navegador |
| SMTP real | NÃO EXECUTADO | proibido; sender falso |
| p99.9 / carga de produção | NÃO EXECUTADO | metodologia limitada |

Nenhum item não executado é declarado PASS.
