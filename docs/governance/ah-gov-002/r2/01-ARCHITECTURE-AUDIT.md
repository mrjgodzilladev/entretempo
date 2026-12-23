# 01 — Auditoria Arquitetural (G1, Frente A)

**Método**: leitura integral de `cmd/` e `internal/`, execução do CI local, do
detector de corrida e de `scripts/check-boundaries.sh`, além de experimentos
HTTP. Nenhuma biblioteca nova foi adicionada.

## 1. Inventário

| Área | Arquivos | Linhas aprox. |
|---|---|---|
| `internal/scheduling` | 6 + 4 testes | ~2.100 |
| `internal/httpserver` | 5 + 1 teste | ~1.100 |
| `internal/identity` | 4 + 3 testes | ~900 |
| `internal/notifications` | 1 + 1 teste | ~260 |
| `internal/migrate`, `database`, `authz`, `audit`, `config`, `health`, `i18n`, `logging`, `apperr` | 15 + testes | ~800 |
| `cmd/appointmenthub` | 1 | 247 |
| `migrations` | 5 pares up/down | ~300 |
| `web/src` | 5 | ~650 |

Monólito modular, um binário, um PostgreSQL, frontend embutido por `go:embed`.
Sem Redis, sem fila externa, sem microsserviço.

## 2. Camadas

```
cmd ──► httpserver ──► scheduling ──► database (pool + RLS)
 │         │            │
 │         └──► identity ──► pgxpool
 └──► migrate, health, i18n, logging, config
```

- **Domínio + aplicação + persistência** convivem em `scheduling` (`booking.go`, `availability.go`, `admin.go`, `locks.go`, `temporal.go`, `tokens.go`). Para o tamanho atual (um agregado de reserva), é aceitável; separar repositório/use case agora criaria interfaces cerimoniais. O ponto de atenção é que SQL e regra de negócio estão na mesma função, o que dificulta teste unitário puro.
- `httpserver` é fino: decodifica, autoriza, chama serviço, escreve envelope. Correto.
- `identity` conhece `pgxpool` diretamente; `scheduling` usa `database.Querier`. Assimetria aceitável, mas não há contrato único de acesso a dados.

## 3. Fronteiras de módulos

O contrato documentado em `docs/architecture/modules.md` (M1) dizia que
`httpserver` não pode importar `database` nem `migrate`.

**Achado real**: `internal/httpserver/server.go` importava `internal/database`
apenas para guardar um campo `db` nunca usado. `check-boundaries.sh` falhava,
contrariando o relatório anterior que declarava PASS.

**Correção**: campo `db`, dependência `Deps.DB` e a passagem em `main.go` foram
removidos; `check-boundaries.sh` passa a retornar `boundary check OK`.

**Ressalva**: o contrato cobre apenas os pacotes de M1. Os pacotes de M2
(`identity`, `scheduling`, `notifications`, `audit`, `authz`) não têm regras de
fronteira declaradas. Não foi inventado um novo contrato nesta rodada; a
lacuna está registrada.

## 4. Contexto, timeouts e cancelamento

- `httpserver.timeout`: `context.WithTimeout(10s)` por requisição (o `WriteTimeout` do `http.Server` é 30 s; `ReadHeaderTimeout` 5 s).
- `health.Ready`: 2 s.
- `migrate`: 60 s no CLI; 5 s para liberar o advisory lock.
- pgx respeita o contexto em queries e aquisição de pool; rollback é deferido em `InTx`.
- **Não há** `lock_timeout`, `statement_timeout` ou `idle_in_transaction_session_timeout` configurados no pool. Uma espera de advisory lock é limitada pelo timeout HTTP de 10 s (cancelamento de query), não pelo banco. Documentado como ressalva operacional.

## 5. Pool e conexões

`database.Open`: `MaxConns` configurável (default 10), `MaxConnLifetime` 1 h,
`MaxConnIdleTime` 30 min, `HealthCheckPeriod` 1 min, `Ping` na abertura.

Observação medida: com **duas instâncias** e `DB_MAX_CONNS=50`, o PostgreSQL
(default `max_connections=100`) esgotou slots (`53300`). O erro agora vira 503,
mas o dimensionamento é responsabilidade operacional: `instâncias × pool +
migração + reserva < max_connections`.

## 6. Erros

- `apperr` produz envelope estável `{error:{code,message,request_id}}`, sem SQL, stack ou credencial. Verificado por smoke HTTP.
- `scheduling.MapPGError` traduz exclusão (23P01), permissão (42501), serialização/deadlock (40001/40P01), lock timeout (55P03) e, após esta rodada, indisponibilidade de conexão (08*, 53300, 57P03, `ConnectError`).
- **Achado real corrigido**: `loadProvider`, `loadService`, `loadBooking` e consultas de reserva/token convertiam *qualquer* erro de banco em "não encontrado"/"token inválido". Sob pressão de conexões, requisições legítimas recebiam 404 falso. Agora só `pgx.ErrNoRows` vira erro de domínio; os demais sobem como erro interno/503 e são logados.

## 7. Validação

- `decodeJSON`: limite de 1 MiB, `DisallowUnknownFields`, um único `Decode`.
- **Ressalva**: não há checagem de EOF; um segundo documento JSON após o primeiro é ignorado.
- `Start`, `date` e ids são parseados; `start_local`/`end_local` passaram a ser validados em Go nesta rodada (antes, relógio inválido virava erro 500 do banco).
- Janela de reagendamento e limite de reagendamentos **não** são validados (§06).

## 8. Logging e observabilidade

- `slog` JSON; redaction por chave (`password`, `token`, `authorization`, `cookie`, `csrf`, `dsn`…); e-mails mascarados.
- **Achado real corrigido**: o token de gestão ia no atributo `path` e não era redigido. Agora `logging.SanitizePath` troca `/manage/<token>` por `/manage/[REDACTED]`; há teste unitário e verificação no log do servidor.
- Não há métricas, tracing nem dashboards. Há request ID, `/healthz`, `/readyz` e diagnóstico de outbox.
- **Lacuna**: `worker_heartbeat` é lido mas nunca escrito; nenhum worker de outbox roda em `serve`.

## 9. Configuração

Variáveis validadas em `config.Load`, com defaults: `DATABASE_URL` obrigatória,
`MIGRATION_DATABASE_URL` opcional, TTLs de sessão, pool, limites de taxa,
`APP_COOKIE_SECURE` (default true), locale suportado, nível de log.
Sem `APP_BASE_URL` e sem política de proxy confiável; `X-Forwarded-For` é
deliberadamente ignorado.

## 10. Migrações

Runner próprio: advisory lock de sessão, checksum do SQL `up`, aplicação
transacional, `up` idempotente, `down` em ordem reversa, `status` somente
leitura. O checksum cobre apenas `up`. `down` de todas as migrações foi
executado no teste de integração (`0005`→`0001`) e depois `up` novamente.

## 11. Testabilidade

- Integração real com PostgreSQL, sem SQLite ou mock do banco; testes pulam com mensagem explícita quando `TEST_DATABASE_URL`/`TEST_MIGRATION_URL` não existem.
- `go test -race` limpo.
- Faltam testes unitários de handlers HTTP (há teste do pacote `httpserver`), testes de navegador e testes de abuso.
- O experimento de concorrência R2 (`r2_concurrency_test.go`) é opt-in por `R2_CONCURRENCY=1` e verifica invariantes direto no banco.

## 12. Arquitetura: adequada ao tamanho?

Sim. Um binário Go + PostgreSQL + SPA embutida é a menor arquitetura que cobre o domínio e permite operação self-hosted. Não há justificativa demonstrada para microsserviços, event sourcing, fila distribuída ou Redis. O outbox no próprio PostgreSQL é suficiente para at-least-once. A alternativa "mais simples" (menos pacotes, menos camadas) não mudaria capacidade nem segurança; a alternativa "mais sofisticada" aumentaria operação sem demanda medida.

**Ressalvas arquiteturais**: fronteiras de M2 não contratadas; ausência de
métricas; worker de outbox não operacional; `scheduling` concentra SQL e regra.
Nenhuma bloqueia a operação privada.

**Parecer**: APROVADO COM RESSALVAS para o regime pré-alpha privado.
