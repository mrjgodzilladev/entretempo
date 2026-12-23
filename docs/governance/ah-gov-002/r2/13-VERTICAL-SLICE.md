# 13 — Fatia Vertical Experimental (G6, Frente M)

**Ambiente**: local, `127.0.0.1`, PostgreSQL 18.7 descartável (porta 55451),
dados 100% sintéticos, sem pagamento, sem notificação real, sem serviço externo.
É um ambiente de teste, não um produto publicado.

## 1. O que foi comprovado ponta a ponta

| # | Capacidade exigida | Estado | Evidência |
|---|---|---|---|
| 1 | Configuração sintética de serviço | **EXECUTADO** | `POST /admin/services` 201 no smoke |
| 2 | Disponibilidade sintética | **EXECUTADO** | regra semanal criada; `GET /public/{slug}/availability` 200 |
| 3 | Consulta de horários | **EXECUTADO** | slots reais retornados |
| 4 | Solicitação de reserva | **EXECUTADO** | `POST /public/{slug}/bookings` 201 |
| 5 | Validação server-side | **EXECUTADO** | campo desconhecido 400, e-mail 400, conflito 409, sem chave 400 |
| 6 | Persistência PostgreSQL real | **EXECUTADO** | consultas diretas no banco |
| 7 | Retorno de confirmação | **EXECUTADO** | reserva + token de gestão |
| 8 | Visualização administrativa | **PARCIAL** | API `GET /admin/bookings` funciona; **UI de agenda não existe no produto** (protótipo em `preview/admin.html`) |
| 9 | Cancelamento experimental | **EXECUTADO** | `POST …/manage/{token}/cancel` 200, repetição 200 |
| 10 | Reagendamento experimental | **EXECUTADO** | `POST …/manage/{token}/reschedule` 200, token rotacionado |

## 2. Resultado do smoke HTTP

`evidence/final/07-http-smoke.log`: **33 PASS, 0 FAIL**.

Cobre fundação (`healthz`, `readyz`, `meta`), login, CSRF, criação de
profissional/serviço/vínculo/regra, catálogo público, disponibilidade, reserva,
replay idempotente, reutilização de chave (422), conflito (409), leitura por
token, reagendamento, rotação de token, token antigo (404), cancelamento,
cancelamento repetido, POST admin sem CSRF (403), rota admin sem sessão (401),
JSON inválido, campo desconhecido, e-mail inválido, chave ausente e envelope de
erro seguro.

## 3. Concorrência na fatia

- 100 reservas HTTP no mesmo slot: 1×201 + 99×409; banco com 1 ocupação ativa, 0 sobreposições.
- 200 requisições idempotentes: 1×201 + 199×200; mesmo `booking_id`.
- Duas instâncias da API: 1×201 + 1×200 + 98×409 por rodada; 0 sobreposições.

Detalhes em `03-POSTGRES-CONCURRENCY.md`.

## 4. Reprodução

Pré-requisitos: Go 1.27+, Node 20+, Podman (ou PostgreSQL local), `jq`, `curl`.

```bash
# banco descartável (porta livre escolhida após checar ocupação)
podman run -d --rm --name ah-gov002-r2-pg \
  -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=postgres \
  -p 127.0.0.1:55451:5432 docker.io/library/postgres:18-alpine
podman exec ah-gov002-r2-pg psql -U postgres -c \
  "CREATE ROLE ah_owner LOGIN PASSWORD 'owner' CREATEDB" -c \
  "CREATE ROLE ah_app LOGIN PASSWORD 'app' NOSUPERUSER NOBYPASSRLS NOCREATEDB NOCREATEROLE" -c \
  "CREATE DATABASE ahr2app OWNER ah_owner"
podman exec ah-gov002-r2-pg psql -U postgres -d ahr2app -c "GRANT CREATE ON SCHEMA public TO ah_owner"

# migração e bootstrap
export MIGRATION_DATABASE_URL='postgres://ah_owner:owner@127.0.0.1:55451/ahr2app?sslmode=disable'
export DATABASE_URL='postgres://ah_app:app@127.0.0.1:55451/ahr2app?sslmode=disable'
go build -o bin/appointmenthub ./cmd/appointmenthub
./bin/appointmenthub migrate up
BOOTSTRAP_ORG_NAME='Entretempo Lab' BOOTSTRAP_ORG_SLUG='lab' \
BOOTSTRAP_ADMIN_EMAIL='admin@lab.test' BOOTSTRAP_ADMIN_PASSWORD='correct-horse-battery' \
  ./bin/appointmenthub bootstrap

# servidor
APP_ADDR=127.0.0.1:18080 APP_COOKIE_SECURE=false RATE_LIMIT_PUBLIC=10000 \
  ./bin/appointmenthub serve
# em outro terminal:
BASE=http://127.0.0.1:18080 docs/governance/ah-gov-002/r2/evidence/http-smoke-r2.sh

# encerramento
# Ctrl-C no servidor; podman stop ah-gov002-r2-pg
```

O script de smoke assume banco sintético vazio (só organização/admin do
bootstrap). Para repetir, truncar as tabelas de domínio antes.

## 5. Prova de persistência

Consultas diretas com `ah_owner` após as cargas:

```sql
SELECT count(*) FROM occupancy WHERE released_at IS NULL;                -- ocupações ativas
SELECT count(*) FROM occupancy a JOIN occupancy b ON a.id<b.id
 WHERE a.released_at IS NULL AND b.released_at IS NULL
   AND a.provider_id=b.provider_id AND a.during && b.during;              -- 0
SELECT count(*) FROM booking WHERE status='confirmed';
```

Resultado em todas as rodadas: 0 sobreposições e ocupação ativa coerente com as
reservas confirmadas.

## 6. O que a fatia não é

- Não é a página pública final nem a agenda administrativa final.
- Não tem pagamento, e-mail real, integração externa, MFA ou multi-tenancy SaaS.
- Não foi publicada nem conectada à internet.
- A UI administrativa do produto permanece **PENDENTE**; o protótipo visual não
  conta como implementação.

## 7. Conclusão G6

A fatia vertical está **comprovada na API e na persistência**: configurar,
consultar, reservar, validar, cancelar e reagendar, com concorrência correta.
A lacuna é a interface administrativa do produto. **PASS com ressalvas.**
