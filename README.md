# AppointmentHub

Codinome interno de uma plataforma auto-hospedável de agendamentos para
autônomos e pequenas equipes. **Nome comercial não homologado.**
`AppointmentHub` é apenas o codinome.

> **Estado: M2 (pré-alpha privado).** Existem identidade de equipe, autorização,
> isolamento por organização, motor de disponibilidade e reservas, bloqueios,
> cancelamento, reagendamento, transferência, idempotência, outbox e auditoria
> em nível de API. **Ainda não há** a agenda administrativa visual completa, a
> página pública final, MFA, integrações externas ou homologação de produção.
> Nome comercial, identidade visual e licença final não estão homologados.

## Stack

- **Go 1.27** no backend (monólito modular).
- **PostgreSQL** como único banco (sem Redis obrigatório).
- **Svelte 5 + TypeScript estrito** no frontend, compilado com Vite e embutido
  no binário Go via `go:embed`.
- **Apache-2.0** como licença pretendida (auditoria de dependências em andamento).

## Estrutura

```
cmd/appointmenthub/     entrada da aplicação (serve, migrate, version)
internal/config/        configuração por ambiente, validada
internal/apperr/        erros de aplicação seguros para o cliente
internal/logging/       logs JSON com redaction de segredos
internal/i18n/          catálogos pt-BR/en e resolução de locale
internal/health/        liveness e readiness
internal/database/      pool PostgreSQL
internal/migrate/       runner de migrações transacional com advisory lock
internal/httpserver/    rotas, middlewares e respostas
migrations/             SQL versionado (up/down)
web/                    Svelte + TypeScript estrito
deploy/compose.dev.yml  PostgreSQL de desenvolvimento
scripts/                CI local e checagem de fronteiras
docs/architecture/      contratos de módulos
```

## Requisitos

- Go 1.27+
- Node 20+ e npm
- PostgreSQL 15+ (a versão mínima oficial será fixada após validação; o
  laboratório usou 18.7)

## Início rápido

```bash
# 1. PostgreSQL local (Podman; Docker Compose equivalente em deploy/)
podman run -d --rm --name ah-dev-pg \
  -e POSTGRES_PASSWORD=appointmenthub -e POSTGRES_DB=appointmenthub \
  -p 127.0.0.1:5432:5432 docker.io/library/postgres:18-alpine

# 2. Configuração
cp .env.example .env
export DATABASE_URL='postgres://appointmenthub:appointmenthub@127.0.0.1:5432/appointmenthub?sslmode=disable'

# 3. Dependências e build
make web-install
make build

# 4. Papéis de banco e migrações
#    Runtime (ah_app) sem superuser/BYPASSRLS; migrações como owner (ah_owner).
./scripts/bootstrap-db.sh   # requer psql e ADMIN_DATABASE_URL
./bin/appointmenthub migrate up

# 5. Primeiro admin (uma vez) e execução
BOOTSTRAP_ORG_NAME='Minha Org' BOOTSTRAP_ORG_SLUG='minha-org' \
BOOTSTRAP_ADMIN_EMAIL='admin@example.test' BOOTSTRAP_ADMIN_PASSWORD='troque-esta-senha' \
  ./bin/appointmenthub bootstrap
./bin/appointmenthub serve
# http://127.0.0.1:8080
```

## Configuração

| Variável | Obrigatória | Default | Descrição |
|---|---|---|---|
| `DATABASE_URL` | sim | — | URL `postgres://` ou `postgresql://` |
| `APP_ADDR` | não | `:8080` | endereço HTTP |
| `APP_ENV` | não | `development` | ambiente lógico |
| `APP_DEFAULT_LOCALE` | não | `pt-BR` | `pt-BR` ou `en` |
| `LOG_LEVEL` | não | `info` | `debug`, `info`, `warn`, `error` |
| `APP_VERSION` | não | `dev` | versão exibida; `-ldflags` tem precedência |
| `TEST_DATABASE_URL` | só em testes | — | PostgreSQL descartável para integração |

Segredos nunca são logados; o logger redige chaves como `password`, `token`,
`secret`, `authorization`, `cookie` e mascara e-mails.

## Comandos

```bash
make build          # frontend + binário
make test           # testes unitários
make integration    # requer TEST_DATABASE_URL (PostgreSQL real)
make lint           # gofmt + go vet
make ci             # CI local (skips são reportados, nunca silenciosos)
make migrate-up
make migrate-down
make migrate-status
```

**SQLite não é suportado.** Os testes de integração são pulados com mensagem
explícita se `TEST_DATABASE_URL` não estiver definido.

## Endpoints da fundação

- `GET /healthz` — processo vivo.
- `GET /readyz` — banco acessível e migrações em dia (503 se não).
- `GET /api/v1/meta` — nome, versão, locale e catálogo de locales.
- `GET /` — interface Svelte mínima.

## Documentação

- `docs/architecture/modules.md` — módulos, fronteiras e regras de dependência.
- `docs/governance/ah-gov-001/` — operação de fundação, relatórios e evidências.
- `docs/governance/phase-zero/` — pesquisa, PRD, ADRs e provas da fase zero.

## Segurança

Ver `SECURITY.md`. Não há declaração de conformidade com LGPD, GDPR ou qualquer
outra legislação.

## Licença

Apache-2.0 (pretendida). Ver `LICENSE`.
