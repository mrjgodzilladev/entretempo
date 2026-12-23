# 16 — Índice de Evidências AH-GOV-002A

Caminhos relativos a `docs/governance/ah-gov-002a/`.

## Baseline

| Arquivo | Prova |
|---|---|
| `evidence/00-baseline-sha256.txt` | 564 arquivos antes de alterações |
| `evidence/00-baseline-hashes.txt` | SHA-256 do manifesto (`44d3a68d…`) e do snapshot (`447d9b8f…`) |
| `snapshot/ah-gov-002a-baseline.tar.gz` | snapshot do estado inicial |

## Testes e qualidade

| Arquivo | Prova |
|---|---|
| `evidence/final/01-static.log` | gofmt, vet, build, fronteiras, govulncheck |
| `evidence/final/02-frontend.log` | svelte-check, build, npm audit |
| `evidence/final/03-go-test.log` | suíte completa com PostgreSQL real |
| `evidence/final/04-race.log` | detector de corrida |
| `evidence/01-go-test-after-reschedule.log` | suíte após a primeira implementação do reagendamento |

## Reagendamento e limite

| Arquivo | Prova |
|---|---|
| `internal/scheduling/reschedule_hardening_test.go` | recuperação, limite, escopo, concorrência, admin |
| `evidence/02-http-smoke.log` | smoke HTTP 39/39 (na versão inicial) |
| `evidence/final/05-http-smoke.log` | smoke HTTP 39/39 na versão final |

## Integridade e concorrência

| Arquivo | Prova |
|---|---|
| `evidence/10-integrity-concurrency.log` | R2 reexecutado após as mudanças |
| `evidence/11-exclusion-direct-proof.log` | sobreposição concorrente rejeitada pela constraint |
| `evidence/04-multi-instance-booking.log` | 3 rodadas em duas instâncias, 0 sobreposições |
| `evidence/final/06-multi-instance.log` | rodada final |
| `evidence/http/idem-100x2.json` | 200 requisições → 1×201 + 199×200 |

## Rate limiting

| Arquivo | Prova |
|---|---|
| `evidence/03-shared-rate-limit.log` | 5×200 + 5×429 alternando duas instâncias; chave hasheada |

## Outbox e operação

| Arquivo | Prova |
|---|---|
| `evidence/05-worker-once.log` | worker processa 1 mensagem, arquivo 0600, heartbeat, status `sent` |
| `evidence/outbox-sent.jsonl` | entrega sintética em arquivo local (nenhum envio real) |
| `evidence/06-restart-session.log` | sessão sobrevive à reinicialização |
| `evidence/07-retention-command.log` | dry-run, apply e idempotência do expurgo |
| `evidence/08-isolation-and-admin.log` | org2 isolada (404), profissional inativo (409), bloqueio (201/409) |
| `evidence/09-log-redaction.log` | token de 43 caracteres ausente do log; path `[REDACTED]` |

## Experiência

| Arquivo | Prova |
|---|---|
| `preview/states.html` | sete estados experimentais de M2 |
| `evidence/lighthouse-states/report.*` | acessibilidade 100, best practices 100, SEO 100 |

## Documentos

`00`–`15` deste diretório, cada um referenciando as evidências que usa.
