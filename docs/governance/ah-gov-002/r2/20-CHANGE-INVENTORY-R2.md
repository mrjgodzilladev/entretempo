# 20 — Inventário de Mudanças da Rodada R2

## 1. Preservação

| Item | Resultado |
|---|---|
| Phase Zero (72) | 72/72 hashes intactos |
| AH-GOV-001 | documentos intactos; 15 arquivos de produto divergem por causa da operação M2 anterior |
| AH-GOV-002 anterior (117 no manifesto) | 106 intactos; **11 divergentes = exatamente os arquivos alterados por mim** |
| Projetos vizinhos | não tocados |
| Git | nenhum repositório, commit, tag, staging ou push |

Os 11 arquivos do manifesto anterior que mudaram:

```
cmd/appointmenthub/main.go
internal/httpserver/api_helpers.go
internal/httpserver/api_public.go
internal/httpserver/server.go
internal/logging/logging.go
internal/logging/logging_test.go
internal/scheduling/admin.go
internal/scheduling/booking.go
internal/scheduling/booking_integration_test.go
internal/scheduling/temporal_test.go
web/src/api.ts
```

## 2. Arquivos novos de produto/teste

| Arquivo | Papel |
|---|---|
| `internal/scheduling/admin_test.go` | teste de `validClockWindow` e `MapPGError` |
| `internal/scheduling/r2_concurrency_test.go` | experimentos de concorrência e invariantes (opt-in por `R2_CONCURRENCY=1`; dois testes correm quando há banco) |
| `internal/scheduling/temporal_test.go` (propriedades) | `TestIntervalProperties` acrescentado ao arquivo existente |

## 3. Correções

| # | Arquivo | Correção |
|---|---|---|
| 1 | `httpserver/server.go`, `cmd/main.go` | remove dependência não usada de `database` (fronteira) |
| 2 | `scheduling/booking.go` | só `pgx.ErrNoRows` vira erro de domínio em loaders/lookups |
| 3 | `scheduling/booking.go`, `httpserver/api_helpers.go` | `ErrUnavailable` para falhas de conexão → 503 |
| 4 | `logging/logging.go` + teste, `httpserver/server.go` | redige token em `/manage/<token>` |
| 5 | `scheduling/admin.go`, `httpserver/api_public.go`, `web/src/api.ts` | disponibilidade devolve fuso do profissional + organização |
| 6 | `scheduling/admin.go` | disponibilidade pública exige par ofertado |
| 7 | `scheduling/admin.go` | valida janelas `HH:MM`; 400 em vez de 500 |
| 8 | `scheduling/admin.go` | `CreateProfessional` valida `user_id` da organização |
| 9 | `scheduling/admin.go` | `CountActiveBookings` usa contexto RLS |

## 4. Governança e experiência

Criados nesta rodada:

- `docs/governance/ah-gov-002/r2/00…20` (documentos) e `evidence/`.
- `preview/public.html`, `preview/admin.html` e capturas.
- Relatórios Lighthouse em `evidence/lighthouse-*`.
- Pacotes `delivery/AH-GOV-002-EVIDENCE.zip` e `AH-GOV-002-VISUAL-PREVIEWS.zip`.

## 5. Efeitos no ambiente

| Recurso | Estado final |
|---|---|
| Contêiner `ah-gov002-r2-pg` (porta 55451) | criado e encerrado nesta operação |
| Bancos (`ahgov2`, `ahr2app`, `ahr2_restore`) | dentro do contêiner descartável |
| Servidores 18080/18081/18090 | encerrados |
| `bin/*`, `web/dist`, `web/node_modules` | artefatos locais |

Nenhum `.env`, segredo real ou dado pessoal foi criado.
