# 12 — Testes e Benchmarks (G-A8, Frente L)

## 1. Ambiente

Go 1.27.4 · Node 26.13.1 · npm 12.2.3 · Podman 6.2.1 · PostgreSQL 18.7
(contêiner `ah-gov002a-pg`, porta 55451) · 16 CPUs · 30 GiB · uma máquina ·
sem latência de rede.

## 2. Suíte final

Logs em `evidence/final/`.

| Comando | Resultado |
|---|---|
| `gofmt -l` | vazio |
| `go vet ./...` | PASS |
| `go build ./...` | PASS |
| `scripts/check-boundaries.sh` | PASS |
| `govulncheck ./...` | nenhuma vulnerabilidade |
| `go test -p 1 ./...` (PostgreSQL real) | PASS |
| `go test -race -p 1 ./internal/...` | PASS |
| `npm run check` | 0 erros, 0 warnings |
| `npm run build` | PASS |
| `npm audit --omit=dev` | 0 vulnerabilidades |
| Smoke HTTP (002A) | **39/39 PASS** |
| Duas instâncias HTTP | 1 vencedora, 0 sobreposições |
| Migrações up/down/status | PASS (0001–0007) |
| Backup/restauração | PASS na R2; não afetado pelas mudanças (sem alteração de migração destrutiva) |

## 3. Benchmarks focados nos componentes alterados

| Componente | Carga | Amostras | p50 | p95 | p99 | Throughput | Contenção |
|---|---|---:|---:|---:|---:|---:|---|
| Reserva idempotente (limitador PostgreSQL, pool 20) | 100 clientes × 2 | 200 | 650 ms | 1.109 ms | 1.186 ms | 153 req/s | alta: uma linha de bucket por IP |
| Limitador compartilhado (Go, 2 instâncias) | 20 concorrentes | 20 | — | — | — | — | exatamente 5 permitidas |
| Reserva no mesmo slot (2 instâncias HTTP) | 50+50 | 100 | — | — | — | — | 1 vencedora + 1 replay + 98 conflitos |
| Worker de outbox | 5 workers × 10 mensagens | 10 | — | — | — | — | 10 entregas, 0 duplicata |

O benchmark de reserva no mesmo slot da R2 (p95 ~215 ms) usou limitador em
memória e pool 50; o de agora usou limitador PostgreSQL e pool 20. As condições
**não são equivalentes**, então não se declara regressão de reserva: a diferença é
atribuída à espera no bucket compartilhado. O ledger de reservas não mudou.

Não foi medido consumo de memória; a amostra de 100–200 requisições não sustenta
p99.9.

## 4. Testes direcionados por frente

| Área | Testes |
|---|---|
| Reagendamento | 6 testes: recuperação, limite, escopo, mesma chave concorrente, chaves distintas concorrentes, admin idempotente |
| Retenção | 1 integração: dry-run não apaga, apply apaga só o expirado, segunda execução 0 |
| Outbox | 6 testes: entrega, heartbeat, retry/backoff/dead, lease, versão obsoleta, 5 workers concorrentes, FileSender |
| Rate limit | memória (unitário) + PostgreSQL compartilhado entre 2 instâncias |
| Identidade/RLS | superfície documentada: flags, privilégios, isolamento de sessão, revogação |
| Regressões R2 | 9 correções verificadas |
| Propriedades de intervalos | 500 casos pseudoaleatórios |

## 5. Não executado

- p99.9, failover, latência de rede, múltiplas máquinas.
- Teste de abuso real.
- E2E automatizado do frontend do produto.
- Leitor de tela, zoom 200%, teclado manual.
- `docker compose` (daemon indisponível).
- SMTP real, por proibição.
- Corte real de TCP durante o reagendamento.
- Pesquisa humana.

## 6. Conclusão

Todos os gates automatizados executados passam nas versões finais. As ressalvas
são de amostra, ambiente único e não-execuções declaradas. Nenhum benchmark é
garantia universal de escalabilidade.
