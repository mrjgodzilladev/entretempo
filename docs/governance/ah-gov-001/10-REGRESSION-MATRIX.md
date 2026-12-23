# 10 — Regression Matrix (G7)

**Regra**: nenhum item não executado é marcado como PASS. `M1` = entregue nesta operação; `M2–M4` = milestones futuras; `P1` = adiado por decisão D4.

## 1. Lista P0 integral reconciliada (D4)

37 requisitos funcionais P0 + 13 NFR.

| ID | Capacidade | Milestone | Estado em AH-GOV-001 |
|---|---|---|---|
| ORG-1 | Setup da organização | M3 | Pendente |
| ORG-2 | Uma organização por instalação | M2 | Pendente |
| AUTH-1 | Login/sessão revogável | M2 | Pendente |
| AUTH-2 | Papéis admin/professional/reception | M2 | Pendente |
| AUTH-3 | Recuperação de senha | M4 | Pendente |
| PRO-1 | CRUD de profissionais | M2/M3 | Pendente |
| PRO-2 | Desativar preservando histórico | M2 | Pendente |
| SVC-1 | CRUD de serviços | M2/M3 | Pendente |
| SVC-2 | Associação serviço↔profissional | M2 | Pendente |
| AVL-1 | Regras semanais multi-janela | M2 | Pendente |
| AVL-2 | Pausas | M2 | Pendente |
| AVL-3 | Exceções/feriados | M2 | Pendente |
| AVL-4 | Antecedência mín/máx | M2 | Pendente |
| AVL-5 | Bloqueios administrativos | M2 | Pendente |
| BKG-1 | Página pública | M3 | Pendente |
| BKG-2 | Criação transacional | M2 | Mecanismo provado no laboratório; produto pendente |
| BKG-3 | Estados | M2 | Pendente |
| BKG-4 | Cancelar/reagendar por token | M2/M3 | Mecanismo de token provado (RLS/token rerun) |
| BKG-5 | Idempotência | M2 | Mecanismo provado no laboratório |
| BKG-6 | Agenda admin | M3 | Pendente |
| CST-1 | Cliente mínimo | M2 | Pendente |
| CST-2 | Busca de clientes | M3 | Pendente |
| NTF-1 | E-mail de confirmação/cancelamento/reagendamento | M4 | Pendente |
| NTF-3 | Outbox + retentativas | M4 | Mecanismo provado no laboratório |
| AUD-1 | Auditoria de transições | M2 | Pendente |
| AUD-2 | Auditoria de ações admin | M2/M3 | Pendente |
| OPS-1 | Diagnóstico | **M1 parcial** / M4 completo | `/healthz` e `/readyz` implementados; fila/worker pendentes |
| OPS-2 | Backup/restauração | **M1 documentado/testado** | Checksum idêntico; sem UI |
| OPS-3 | Migrações versionadas | **M1** | Up/down/status verificados |
| UIX-1 | Página pública responsiva | M3 | Pendente (UI mínima da fundação existe) |
| UIX-2 | Agenda admin | M3 | Pendente |
| UIX-3 | Sem cadastro do cliente | M3 | Pendente |
| SEC-1 | Rate limit público/login | M2 | Pendente |
| SEC-2 | CSRF | M2 | Pendente |
| SEC-3 | Tokens de reserva | M2 | Mecanismo provado (hash/escopo/expiração/revogação) |
| SEC-4 | Headers/CSP | **M1** | Implementado; CSP com `style-src 'unsafe-inline'` (S2) |
| SEC-5 | Testes de autorização/IDOR | M2 | RLS reexecutada no laboratório (8/8) |
| NFR-1 | Sem sobreposição ativa | M2 | **Provado no laboratório** |
| NFR-2 | Frontend informativo | M2 | **Cenário stale provado** |
| NFR-3 | Buffers | M2 | **Provado** |
| NFR-4 | Idempotência | M2 | **Provado** |
| NFR-5 | SMTP não invalida reserva | M4 | **Provado** |
| NFR-6 | Fuso não altera instantes | M2 | **Provado** |
| NFR-7 | Política DST | M2 | **Especificada e testada parcialmente** |
| NFR-8 | Autorização por operação | M2 | Desenhada; não implementada |
| NFR-9 | Tokens | M2 | **Provado no laboratório** |
| NFR-10 | Logs sem segredos | **M1** | Redaction testada |
| NFR-11 | Execução local / Compose | **M1 parcial** | Execução local validada; Compose não executado (daemon Docker) |
| NFR-12 | WCAG 2.2 AA | M3 | Alvo; não auditado |
| NFR-13 | Migrações e backup | **M1** | Executado |

Cortes P1 (D4): lembrete agendado (NTF-2), tela dedicada de recepção, visualizador avançado de auditoria.

## 2. Matriz de testes de AH-GOV-001

| Grupo | Item | Camada | Status | Evidência |
|---|---|---|---|---|
| Go | Testes unitários de todos os pacotes | unit | **PASS** | `go test ./...` |
| Go | Integração database/migrate em PostgreSQL | integração | **PASS** | `TEST_DATABASE_URL` |
| Web | `svelte-check` | typecheck | **PASS** (0 erros, 0 warnings) | `npm run check` |
| Web | `vite build` | build | **PASS** | `dist/` |
| Go | `go vet`, `gofmt` | lint | **PASS** | `scripts/ci.sh` |
| Go | Fronteiras de módulos | contrato | **PASS** | `scripts/check-boundaries.sh` |
| Go | Backup/restore da fundação | integração | **PASS** | `02-backup-restore.log` |
| SQL | 10 provas sequenciais (ledger, adjacência, buffer, cancelamento, reagendamento, org, duração, idempotência) | SQL | **PASS** (10/10) | `logs/03-proofs.log` |
| SQL | Outbox (7 provas) | SQL | **PASS** (7/7) | `logs/05-outbox-proofs.log` |
| SQL | RLS/IDOR/tokens (reexecução) | SQL | **PASS** (8/8) | `logs/10-rls-tokens-rerun.log` |
| SQL | Gap/fold/offsets/adjacência/duração | SQL | **PASS com achado** (roundtrip falha no fold) | `logs/06-temporal.log` |
| Lock | Upgrade inseguro S→X | SQL 2 sessões | **FALHA ESPERADA** (deadlock) → regra confirmada | `logs/04-lock-edge-cases.log` |
| Lock | Timeout + rollback + retry | SQL | **PASS** | idem |
| Lock | Interrupção de conexão + recuperação | SQL | **PASS** (0 parcial; retry 1) | idem |
| Conc. | Mesmo profissional 1/10/25/50/100 × 3 | SQL | **PASS** (0 sobreposições; 0 deadlocks observados) | `bench-summary.tsv` |
| Conc. | Profissionais diferentes 100 × 3 | SQL | **PASS** (10 aceitas/rep) | idem |
| Conc. | Duas organizações 100 × 3 | SQL | **PASS** (1 aceita por org/rep) | idem |
| Conc. | Global vs. comum × 3 | SQL | **PASS** (global aceita; 200 conflitos; p95 137–148 ms) | `global-race.log` |
| Conc. | Transferências A↔B 50 × 3 | SQL | **PASS** (50 movidas/rep) | `bench-summary.tsv` |
| Conc. | Reserva vs. bloqueio 50 × 3 | SQL | **PASS** (1 aceita + 49 conflitos) | idem |
| Conc. | Cancelamento (mesma e distintas) × 3 | SQL | **PASS** | idem |
| Conc. | Reagendamento (mesmo alvo e distintos) × 3 | SQL | **PASS** | idem |
| Conc. | Idempotência sob carga 100 × 3 | SQL | **PASS** (1 criada + 299 replays) | idem |
| Conc. | Falha no meio 100 × 3 | SQL | **PASS** (100 rollbacks; 0 linhas) | idem |
| Conc. | Recuperação 100 × 3 | SQL | **PASS** (100 aceitas) | idem |
| Conc. | Baseline ingênuo 100 × 3 | SQL | **PASS COM CAVEAT** (3 execuções limpas; Phase Zero já observou 99 deadlocks/97 s) | `bench-summary.tsv`, Phase Zero |
| HTTP | Concorrência HTTP ponta a ponta | HTTP | **NÃO EXECUTADO** | sem endpoint de reserva em M1 |
| Browser | E2E/acessibilidade | navegador | **NÃO EXECUTADO** | fora do escopo M1 |
| Dev | `docker compose` | infra | **BLOQUEADO** | daemon Docker parado |
| E-mail | SMTP real | externo | **NÃO EXECUTADO** | proibido |

## 3. Experimentos pedidos × executados

| # | Experimento | Executado | Onde |
|---|---|---|---|
| 1 | Concorrência no mesmo profissional | Sim | same-1/10/25/50/100 |
| 2 | Concorrência em profissionais diferentes | Sim | providers-100 |
| 3 | Operação global simultânea | Sim | global-race |
| 4 | Transferências multidirecionais | Sim | transfer-50 |
| 5 | Reservas contra bloqueios | Sim | book-block + prova sequencial |
| 6 | Cancelamento concorrente | Sim | cancel-same/distinct |
| 7 | Reagendamento concorrente | Sim | resched-same-target/distinct |
| 8 | Isolamento entre organizações | Sim | orgs-100 + prova sequencial |
| 9 | Idempotência sob carga | Sim | idem-100 |
| 10 | Falhas/rollback no meio | Sim | fail-mid-100 |
| 11 | Interrupção da conexão | Sim | 04-lock-edge-cases L4 |
| 12 | Recuperação após falhas | Sim | recover-100 |

Todos os 12 foram executados na camada SQL.

## 4. Regressão de produto

Não há produto anterior para regredir: a Phase Zero produziu documentação e experimentos, não aplicação. A fundação M1 foi adicionada sem alterar nenhum arquivo da Phase Zero (verificado pelo manifesto de hashes). Nenhum teste de funcionalidade de reserva pode passar ou falhar porque essa funcionalidade ainda não existe.

## 5. Veredito da matriz

- Executados e aprovados: fundação Go/Web, migrações, integração PostgreSQL, backup/restore, 10 provas sequenciais, 7 de outbox, 8 de RLS/token, 12 grupos de concorrência, 12 experimentos pedidos (camada SQL).
- Achados abertos: round-trip no fold; `style-src 'unsafe-inline'`; autorização/CSRF/rate limit ainda em M2.
- Não executados: HTTP concorrente, E2E de navegador, acessibilidade, Compose, SMTP real.
