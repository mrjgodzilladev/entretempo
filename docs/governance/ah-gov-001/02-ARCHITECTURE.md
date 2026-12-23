# 02 — Architecture (M1)

**Operação**: AH-GOV-001 · **Data**: 2026-12-22 · **Status**: fundação implementada e validada; homologação humana pendente.

## 1. Contexto e restrições

Decisões do proprietário: Go + PostgreSQL + Svelte/TypeScript estrito (D3), monólito modular, sem microsserviços, Redis obrigatório, Kubernetes ou dependências prematuras. Uma organização por instalação. Pequenas equipes como público principal (D10). Apache-2.0 pretendida (D2).

## 2. Visão geral

```
┌───────────────────────────────────────────────────────────────┐
│                        Navegador                              │
│  Svelte 5 + TS estrito (build estático embutido no binário)    │
└──────────────────────────────┬────────────────────────────────┘
                               │ HTTP (JSON + assets)
┌──────────────────────────────▼────────────────────────────────┐
│                   Binário Go (monólito modular)               │
│  httpserver: rotas, request id, logs, recover, headers, timeout│
│  health: /healthz e /readyz (interfaces)                       │
│  i18n: catálogos pt-BR/en                                     │
│  apperr: envelope de erro seguro                              │
│  config: ambiente validado                                   │
│  logging: slog JSON com redaction                            │
│  database: pool pgx                                          │
│  migrate: runner transacional com advisory lock              │
└──────────────────────────────┬────────────────────────────────┘
                               │ SQL parametrizado
┌──────────────────────────────▼────────────────────────────────┐
│                     PostgreSQL (único banco)                   │
│  schema_migrations · app_meta (M1)                            │
│  M2+: occupancy (tstzrange + GiST EXCLUDE), booking, outbox…   │
└───────────────────────────────────────────────────────────────┘
```

Um deployable. PostgreSQL é o único serviço obrigatório. Worker de outbox previsto para rodar in-process (M4).

## 3. Módulos

### Implementados em M1

| Módulo | Responsabilidade | Depende de |
|---|---|---|
| `config` | ler e validar ambiente | stdlib |
| `apperr` | erros estáveis e seguros | stdlib |
| `logging` | slog JSON + redaction | stdlib |
| `i18n` | catálogos embutidos, fallback, match de locale | stdlib |
| `health` | liveness/readiness por interfaces | stdlib |
| `database` | pool pgx, ping, close | pgxpool |
| `migrate` | up/down/status transacional, advisory lock | pgxpool |
| `httpserver` | rotas e middleware | config, health, i18n, apperr |
| `cmd` | composição e ciclo de vida | todos |

### Planejados (M2+, não implementados)

`organization`, `identity`, `providers`, `services`, `availability`, `booking`, `customers`, `notifications`, `audit`.

## 4. Regras de dependência

Documentadas em `docs/architecture/modules.md` e verificadas por `scripts/check-boundaries.sh`:

- Domínio não importa infraestrutura.
- `health` define interfaces; não importa `database`, `migrate` ou `httpserver`.
- `httpserver` recebe dependências; não constrói banco.
- `database` e `migrate` não conhecem HTTP.
- `config`, `apperr`, `logging`, `i18n` não importam nenhum pacote internal.

## 5. Runtime e configuração

- `serve` (default): HTTP com graceful shutdown (SIGINT/SIGTERM), timeouts de servidor (read header 5 s, read 15 s, write 30 s, idle 60 s).
- `migrate up|down|status`: runner com lock de migração.
- `version`.
- Configuração por ambiente (`DATABASE_URL`, `APP_ADDR`, `APP_ENV`, `APP_DEFAULT_LOCALE`, `LOG_LEVEL`, `APP_VERSION`). Nenhum segredo em código.
- Frontend servido do `web/dist` embutido; fallback de SPA para rotas não-API; `/api/*` desconhecida retorna JSON 404.

## 6. Dados

- PostgreSQL único; nenhuma abstração que permita trocar por SQLite.
- Migrações versionadas `NNNN_name.up/down.sql`, checksum SHA-256, aplicadas em transação, com advisory lock.
- Pool pgx com limite de conexões, lifetime e health check.
- O modelo de ocupação (M2) usará `tstzrange`, `EXCLUDE USING gist` e `btree_gist`; ver `03-LOCK-PROTOCOL.md`.

## 7. Segurança (M1)

- Sem segredos no repositório; `.env` ignorado.
- Logs com redaction de senha/token/secret/cookie e máscara de e-mail.
- Erros internos não vazam para o cliente; request id correlaciona.
- Headers de segurança + CSP.
- Health/readiness não expõem detalhes sensíveis.
- Dependências: 0 vulnerabilidades conhecidas reportadas por `npm audit`; módulos Go permissivos (MIT/BSD/Apache/ISC).
- Ainda **não** há autenticação, sessão, CSRF ou autorização implementados (M2+), portanto não há validação desses controles.

## 8. Observabilidade e operação

- Logs JSON estruturados, request id por requisição.
- `/readyz` verifica banco e migrações.
- Harness de concorrência executável em `docs/governance/ah-gov-001/evidence/lab/` (schema de laboratório, funções, pgbench, parser de percentis); será promovido a `tests/concurrency/` em M2, quando o domínio de reservas existir.
- Diagnóstico completo, worker e fila: M4.
- Backup/restore documentado e testado (checksum idêntico).

## 9. Dependências

| Camada | Dependência | Licença |
|---|---|---|
| Go | `github.com/jackc/pgx/v5` + `puddle`, `pgpassfile`, `pgservicefile`, `golang.org/x/text`, `x/sync` | MIT/BSD-3 |
| Frontend | Svelte, Vite, TypeScript, svelte-check | MIT/Apache-2.0 |
| Banco | PostgreSQL | PostgreSQL License |
| Dev | Podman + imagem oficial PostgreSQL | Apache-2.0 (Podman) |

Sem Redis, sem Kubernetes, sem biblioteca de UI.

## 10. Alternativas rejeitadas

| Alternativa | Motivo |
|---|---|
| Microserviços | Sem escala/times independentes; operação distribuída injustificada (ADR-0001) |
| Redis como fila obrigatória | Postgres `SKIP LOCKED` atende; uma dependência a menos |
| SQLite | Não suporta o modelo de concorrência/constraints alvo; proibido como substituto |
| Multi-tenant no MVP | Isolamento, billing e operação complexos; fora de escopo |
| SSR Node em produção | Node extra no deploy; SPA estática + Go é mais simples |
| ORM pesado no motor | SQL explícito para invariantes de ocupação |

## 11. Não-objetivos de M1

Motor de reservas, autenticação de usuários, notificações, pagamentos, CRM, integrações de calendário, multi-tenancy, API pública.

## 12. Riscos e pontos abertos

1. Autorização/CSRF ainda não implementados (M2).
2. Percentis e carga HTTP do produto ainda não medidos.
3. Nome comercial e identidade visual não homologados.
4. A versão mínima suportada do PostgreSQL será fixada após a matriz de CI.
5. O frontend não foi testado em navegador real nesta operação (build e typecheck apenas).
