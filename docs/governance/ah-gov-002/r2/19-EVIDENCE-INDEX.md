# 19 — Índice de Evidências (G10)

Caminhos relativos a `docs/governance/ah-gov-002/r2/`. Todos os logs são desta
sessão; nenhum foi editado manualmente, exceto quando a própria saída mostra a
interação (o log de indisponibilidade registra o ciclo completo).

## Baseline e integridade

| Arquivo | O que prova |
|---|---|
| `evidence/00-baseline-sha256.txt` | 479 arquivos antes de qualquer alteração |
| `evidence/00-baseline-manifest-hashes.txt` | SHA-256 do manifesto (`9383441f…`) e do snapshot (`840a39eb…`) |
| `snapshot/ah-gov-002-r2-baseline.tar.gz` | snapshot restaurável do estado inicial (468 KB) |
| `evidence/99-operation-sha256.txt` | manifesto de encerramento desta rodada |

## Testes e qualidade

| Arquivo | O que prova |
|---|---|
| `evidence/final/01-static.log` | gofmt vazio, vet, build, fronteiras OK |
| `evidence/final/02-go-test.log` | suíte completa com PostgreSQL real |
| `evidence/final/06-race.log` | detector de corrida |
| `evidence/final/05-govulncheck.log` | nenhuma vulnerabilidade conhecida |
| `evidence/final/04-frontend.log` | svelte-check 0/0 e build Vite |
| `evidence/04-boundaries.log` | **falha** original da fronteira (httpserver→database) |
| `evidence/08-go-test-after-fixes.log` | suíte após as correções |
| `evidence/09-go-test-race-after-fixes.log` | race após as correções |

## Concorrência e invariantes

| Arquivo | O que prova |
|---|---|
| `evidence/final/03-r2-concurrency.log` | 10/50/100 no mesmo slot, idempotência, adjacência, cancelamento, reagendamento, bloqueio |
| `evidence/06-r2-concurrency.log`, `evidence/10-…` | versões da mesma matriz antes/depois das correções |
| `evidence/12-exclusion-direct-proof.log` | EXCLUDE rejeita insert concorrente sobreposto (23P01) |
| `evidence/final/08-multi-instance-http.log` | duas instâncias da API, 1 vencedora, 0 sobreposições |
| `evidence/http/book_same-100.json` | 100 reservas HTTP: 1×201 + 99×409 |
| `evidence/http/idem-100x2-clean.json` | 200 requisições idempotentes: 1×201 + 199×200 |
| `evidence/http/multi-instance-*.json` | resultados das duas instâncias |

## HTTP e fatia vertical

| Arquivo | O que prova |
|---|---|
| `evidence/http-smoke-r2.sh` | script reproduzível do smoke |
| `evidence/final/07-http-smoke.log` | 33/33 PASS ponta a ponta |

## Temporalidade

| Arquivo | O que prova |
|---|---|
| `evidence/13-timezone-roundtrip.log` | round-trip de 2026 em 8 fusos; divergência só no fold |

## Persistência e recuperação

| Arquivo | O que prova |
|---|---|
| `evidence/backup/ahr2app.dump` | dump real (dados sintéticos) |
| `evidence/11-db-outage-recovery.log` | 503 seguro durante queda; 200 e dados intactos após reinício |

## Segurança

| Arquivo | O que prova |
|---|---|
| `evidence/final/09-secret-scan.log` | nenhuma chave privada/de nuvem; DSNs de laboratório históricos identificados |

## Experiência visual e acessibilidade

| Arquivo | O que prova |
|---|---|
| `preview/public.html`, `preview/admin.html` | protótipos navegáveis autocontidos |
| `preview/screenshots/*.png` | capturas mobile e desktop |
| `evidence/lighthouse-public/report.*` | a11y 100, BP 100, SEO 100 |
| `evidence/lighthouse-admin/report.*` | a11y 100, BP 100, SEO 100 |
| `evidence/lighthouse-product/report.*` | console do produto: a11y 100 |

## Documentos de governança

`00` a `18` e `20` deste diretório. Cada um referencia as evidências que usa.
