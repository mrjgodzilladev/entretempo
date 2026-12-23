# 15 — Testes, Benchmarks e Operação (G8, Frente O)

## 1. Ferramentas e versões

Go 1.27.4 · Node 26.13.1 · npm 12.2.3 · Podman 6.2.1 · PostgreSQL 18.7 ·
Chromium via Playwright MCP e Chrome DevTools MCP · `govulncheck` (instalado).
16 CPUs, 30 GiB de RAM, uma máquina.

## 2. Suíte executada nesta rodada

| Comando | Resultado | Log |
|---|---|---|
| `gofmt -l` | vazio (PASS) | `evidence/final/01-static.log` |
| `go vet ./...` | PASS | idem |
| `go build ./...` | PASS | idem |
| `scripts/check-boundaries.sh` | **FAIL antes; PASS depois da correção** | `evidence/04-boundaries.log` |
| `go test -p 1 ./...` com PostgreSQL real | PASS (todos os pacotes) | `evidence/final/02-go-test.log` |
| `go test -race -p 1 ./internal/...` | PASS | `evidence/final/06-race.log` |
| `go test -run TestR2` com `R2_CONCURRENCY=1` | PASS | `evidence/final/03-r2-concurrency.log` |
| `govulncheck ./...` | **No vulnerabilities found** | `evidence/final/05-govulncheck.log` |
| `npm run check` (svelte-check) | 0 erros, 0 warnings | `evidence/final/04-frontend.log` |
| `npm run build` (Vite) | PASS | idem |
| `npm audit --omit=dev` | 0 vulnerabilidades | saída da sessão |
| Migrações up/down/status | PASS | `internal/migrate` |
| Backup/restore | PASS (contagens e md5 iguais) | §09 |
| Indisponibilidade/recovery | PASS (503 → 200, dados intactos) | `evidence/11-db-outage-recovery.log` |
| Smoke HTTP (33 passos) | **33/33 PASS** | `evidence/final/07-http-smoke.log` |
| Duas instâncias HTTP | PASS (3 rodadas) | `evidence/final/08-multi-instance-http.log` |
| Lighthouse do produto | Acessibilidade 100 | `evidence/lighthouse-product/` |
| Lighthouse dos previews | Acessibilidade 100, BP 100, SEO 100 | `evidence/lighthouse-public/`, `lighthouse-admin/` |

Nenhum teste histórico foi apagado. Testes de integração são pulados com
mensagem explícita quando `TEST_DATABASE_URL`/`TEST_MIGRATION_URL` não existem
(SQLite não é substituto).

## 3. Benchmarks HTTP desta rodada (uma máquina, pool 50)

| Carga | Requisições | p50 | p95 | p99 | Desfecho |
|---|---:|---:|---:|---:|---|
| Reservar mesmo slot | 100 | 160 ms | 215 ms | 218 ms | 1×201 + 99×409 |
| Idempotência 100×2 | 200 | 93 ms | 138 ms | 145 ms | 1×201 + 199×200 |
| Duas instâncias | 100 | — | — | — | 1×201 + 1×200 + 98×409 |

Evidência: `evidence/http/book_same-100.json`, `idem-100x2-clean.json`,
`multi-instance-50a/b.json`.

Os percentis descrevem **estas execuções**, não uma distribuição universal.
Amostra de 100–200 requisições permite p50/p95/p99 descritivos; **p99.9 não é
defensável** e não foi reportado. Referências anteriores (3 repetições por
configuração) mediram disponibilidade de 1,3 ms a 23,4 ms p95 e reserva de
1,9 ms a 164 ms p95 conforme concorrência; não foram re-medidas todas aqui.

## 4. Contenção, deadlocks e pool

- 0 deadlocks, 0 timeouts, 0 panics observados nos logs desta rodada.
- Protocolo S/X por organização e X por profissional serializa o mesmo profissional e paraleliza profissionais distintos.
- `max_connections=100` foi esgotado com duas instâncias × pool 50 (`53300`); com pool 20 as rodadas ficaram limpas. Dimensionar `instâncias × pool + reserva < max_connections`.
- Consumo de memória e uso de pool não foram perfilados.

## 5. Não executado (declarado, nunca PASS)

| Item | Motivo |
|---|---|
| E2E de navegador do produto | não há teste automatizado no repositório |
| Leitor de tela, zoom 200%, teclado manual | exige auditoria humana |
| Teste de abuso/carga maliciosa | fora do escopo desta rodada |
| `docker compose` | daemon Docker indisponível; Podman equivalente foi usado |
| SMTP real | proibido |
| p99.9, failover, latência de rede, múltiplas máquinas | sem infraestrutura |
| Pesquisa humana | requer autorização e pessoas |

## 6. Conclusão

Build verificável, testes reproduzíveis com PostgreSQL real, nenhuma
vulnerabilidade conhecida nas dependências, benchmarks descritivos e limites
declarados. **PASS com ressalvas** de amostra, uma máquina e não-execuções.
