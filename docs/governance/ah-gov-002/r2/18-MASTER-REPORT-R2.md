# 18 — Relatório Final AH-GOV-002 · R2

**Operação**: AH-GOV-002 (rodada R2 de reverificação)
**Data**: 2026-12-22 · **Proprietário**: MRJGodzilla · **Executora**: agente SubQ Savant
**Regime**: pré-alpha privado · **G9**: PENDENTE DE HOMOLOGAÇÃO HUMANA

> Não há aprovação de produção, segurança integral, licença, marca ou
> conformidade legal. Nenhum commit, deploy, repositório remoto, e-mail real ou
> dado pessoal real foi usado.

## Legenda de status

| Rótulo | Significado |
|---|---|
| **EXECUTADO** | comando/experimento rodou nesta sessão |
| **VERIFICADO** | resultado conferido diretamente (banco, hash, saída) |
| **SIMULADO** | lente/persona produzida por mim; não é pessoa real |
| **HIPÓTESE** | afirmação não validada |
| **NÃO EXECUTADO** | não rodou |
| **PENDENTE DE HOMOLOGAÇÃO HUMANA** | decisão do proprietário |

## 1. Classificação

**PRONTO COM RESSALVAS** para homologação de M2 em regime privado.
**NO-GO para exposição pública.** Nenhum gate humano foi aprovado pelo agente.

## 2. Estado da baseline

Diretório sem Git, com Phase Zero (M0), fundação M1 (AH-GOV-001) e uma entrega
M2 anterior (AH-GOV-002). Snapshot e manifesto próprios criados antes de
alterar arquivos: 479 arquivos, SHA-256 do manifesto `9383441f…`, snapshot
`840a39eb…`. Phase Zero 72/72 intactos; dos manifestos anteriores, apenas os 11
arquivos que eu alterei divergem. **EXECUTADO/VERIFICADO.** Detalhe em
`00-BASELINE-RECONCILIATION.md`.

## 3. Reconciliação M0/M1

M0 = Phase Zero (pesquisa, 8 ADRs); M1 = fundação entregue por AH-GOV-001;
M2 = identidade + reservas, já entregue pela rodada anterior de AH-GOV-002.
A árvore real está em **M2**, não M1. M3 (interfaces) **não** foi iniciado.
**VERIFICADO** em `phase-zero/21-roadmap.md`, `ah-gov-001/15-MASTER-REPORT.md`,
`ah-gov-002/21-MASTER-REPORT.md` e `README.md`.

## 4. Decisões recuperadas (D1–D10)

Resumo; detalhe em `ah-gov-001/01-OWNER-DECISIONS.md` e `ah-gov-002/01-OWNER-DECISIONS.md`.

| ID | Decisão recuperada | Estado |
|---|---|---|
| D1 | Nome: Entretempo é preliminar; AppointmentHub é codinome | não homologada |
| D2 | Licença Apache-2.0 pretendida, sujeita a auditoria/jurídico | não homologada |
| D3 | Stack Go + PostgreSQL + Svelte/TS estrito; monólito modular | mantida |
| D4 | P0 com cortes (lembretes, recepção dedicada, auditoria avançada → P1) | parcial |
| D5 | Arquitetura de uma organização por instalação | mantida |
| D6 | PT-BR no MVP, EN estrutural | mantida |
| D7 | Identidade/sessão/tokens | implementada |
| D8 | Sinal no admin, Papel & Tinta no público | não homologada |
| D9 | Retenção provisória (24 m PII/auditoria, 30 d outbox) | pendente jurídico |
| D10 | Concorrência por locks + constraint | implementada |

## 5. Alterações realizadas

Nove correções reversíveis, todas testadas (detalhe e hashes em
`20-CHANGE-INVENTORY-R2.md`):

1. Remoção do import proibido `httpserver → database` (fronteira PASS).
2. Erros de banco não viram mais 404/404 falso.
3. Falha de conexão → 503 `unavailable`.
4. Token de gestão redigido nos logs.
5. Disponibilidade pública devolve o fuso do profissional.
6. Disponibilidade pública rejeita par profissional×serviço não ofertado.
7. Validação de janelas `HH:MM` (400 em vez de 500).
8. `CreateProfessional` rejeita `user_id` de outra organização.
9. `CountActiveBookings` com contexto RLS.

Novos testes: `admin_test.go`, `r2_concurrency_test.go`, propriedades de intervalos, redaction de path. **EXECUTADO.**

## 6. Arquitetura

Monólito modular Go, um binário, PostgreSQL como único banco, Svelte embutido.
Adequada ao tamanho; sem microsserviços, event sourcing ou fila externa.
Ressalvas: contrato de fronteiras só cobre M1; worker de outbox não operacional;
`scheduling` mistura domínio e SQL. **VERIFICADO** em `01-ARCHITECTURE-AUDIT.md`.

## 7. Modelo de domínio

Organização, equipe, profissional, serviço, oferta, regra, exceção, feriado,
bloqueio, cliente, reserva, ocupação, token, idempotência, outbox, auditoria.
Capacidade = 1 por profissional; sem recurso físico, hold ou recorrência.
Estados: `confirmed`, `cancelled`, `completed`, `no_show`, `rescheduled`.
Divergência: `rescheduled`/`superseded_by` são código morto; reagendamento move a
mesma linha. **VERIFICADO** em `02-DOMAIN-AND-INVARIANTS.md`.

## 8. Invariantes

I1–I13 (nenhuma sobreposição ativa; reserva confirmada tem exatamente uma
ocupação; buffers integram a ocupação; idempotência; original preservada em
conflito; bloqueio e reserva no mesmo ledger; estados válidos; auditoria/outbox
na transação; instantes absolutos). Todas as consultas de verificação
retornaram **0 violações** nos cenários R2. O banco garante I1/I7; as demais são
garantidas por código e testadas. **EXECUTADO/VERIFICADO.**

## 9. Estratégia PostgreSQL escolhida

**C1 + C2**: `EXCLUDE USING gist (organization_id WITH =, provider_id WITH =,
during WITH &&) WHERE (released_at IS NULL)` sobre `tstzrange '[)'`, com
`btree_gist`, **mais** advisory locks S/X por organização e X por profissional,
com revalidação no commit. C3 (SERIALIZABLE), C4 (slots fixos) e C5 (só checagem)
não foram adotadas. Prova direta: insert concorrente sobreposto sem checagem →
23P01. **EXECUTADO/VERIFICADO** em `03-POSTGRES-CONCURRENCY.md`.

## 10. Comparação de concorrência

| Cenário | Resultado |
|---|---|
| 10/50/100 clientes no mesmo slot (serviço) | 1 aceita, N−1 conflito, 0 outros erros |
| 100 clientes no mesmo slot (HTTP) | 1×201 + 99×409; p95 215 ms |
| 100×2 idempotentes (HTTP) | 1×201 + 199×200; p95 138 ms |
| Duas instâncias | 1×201 + 1×200 + 98×409 por rodada |
| Cancelamento × reserva (ambas as ordens) | sem sobreposição; 1 nova quando cancelamento vence |
| Reagendamento A↔B | ambos falham; originais preservadas |
| Bloqueio global × reserva (ambas as ordens) | exatamente um lado vence |

0 deadlocks, 0 timeouts, 0 panics observados. **EXECUTADO/VERIFICADO.**
Cenários 12 e 14 do charter são **PARCIAL/ANTERIOR** (ver §03).

## 11. Resultados de timezone

América/São_Paulo, UTC, Kathmandu e Eucla: 0 divergências de round-trip em 8.760 h de 2026. NY, Lisboa, St_Johns e Auckland: **1** divergência cada, sempre na hora repetida do fall-back. Gap normaliza; fold tem duas ocorrências. Nenhum offset fixo é persistido. **EXECUTADO/VERIFICADO** em `05-TIMEZONE-POLICY.md`.

## 12. Cancelamentos e reagendamentos

Cancelamento: janela de 24 h aplicada a cliente com token (fronteira aceita exatamente no limite), idempotente em estado terminal, libera a ocupação. Reagendamento: conflito preserva a original; mas **não há idempotência**, o token é rotacionado e uma resposta perdida pode bloquear o acesso do cliente; `reschedule_limit` **não é aplicado**. Política final **PENDENTE DE HOMOLOGAÇÃO HUMANA**. **EXECUTADO** com achados em `06-CANCELLATION-RESCHEDULING.md`.

## 13. Segurança

Argon2id, sessão hasheada com TTL absoluto/inatividade, CSRF 403 provado,
lockout, rate limit local, autorização server-side, RLS em 13 tabelas,
`X-Forwarded-For` ignorado, CSP e headers, sem segredos em log após correção.
Riscos: **sem MFA**; rate limit não distribuído; `app_user`/`session` sem RLS;
retenção sem expurgo; sem política de proxy. Nenhum achado crítico no código
auditado; **não houve pentest**. **VERIFICADO** em `08-SECURITY-ISOLATION.md`.
Nenhuma conformidade LGPD/GDPR/HIPAA é declarada.

## 14. Idempotência

`booking:create` com PK composta, hash calculado no servidor e resposta memorizada: repetição devolve a mesma reserva; payload diferente → 422; concorrência → 1 criada + N−1 replays. Erros não são memorizados; não há job de expurgo; replay não devolve token. Cancelamento é tolerante a repetição; reagendamento **não** tem idempotência. **EXECUTADO/VERIFICADO** em `07-API-IDEMPOTENCY-ERRORS.md`.

## 15. Testes

`go test -p 1 ./...` com PostgreSQL real: PASS. `-race`: PASS. `go vet`, `gofmt`, build: PASS. Fronteiras: PASS após correção. Frontend: 0 erros/0 warnings, build PASS. `govulncheck`: nenhuma vulnerabilidade. `npm audit`: 0. Smoke HTTP 33/33. Concorrência R2: PASS. Backup/restore: PASS. Indisponibilidade/recovery: PASS. **EXECUTADO.**

## 16. Benchmarks

Uma máquina, pool 50, amostras de 100–200 requisições: reserva no mesmo slot p50 160 / p95 215 / p99 218 ms; idempotência p50 93 / p95 138 / p99 145 ms. Não há p99.9, failover, latência de rede ou múltiplas máquinas. Percentis descrevem estas execuções, não uma promessa. **EXECUTADO**, com **HIPÓTESE** sobre comportamento em produção.

## 17. Pesquisa de produto

Pesquisa primária fresca em 2026-12-22: Calendly (US$ 0/10/16 por assento; enterprise a partir de US$ 15 mil/ano) e Cal.com (grátis; Teams 12/16; Organizations 28/37 por usuário/mês). Cal.diy (MIT, ~51 mil estrelas) é o concorrente mais forte. Fresha, Booksy, Acuity, SimplyBook, Setmore e brasileiras **NÃO PESQUISADAS** nesta rodada; nenhum preço inventado. Três hipóteses de posicionamento: simplicidade (H1), controle operacional (H2), auto-hospedagem (H3), com H4 temporal como secundária. **Product-market fit é HIPÓTESE.**

## 18. Experiência pública

Direção Papel & Tinta refinada em protótipo navegável (`preview/public.html`) com todos os estados mínimos, fluxo completo clicado em navegador real, mobile 390×844, Lighthouse acessibilidade 100. Dados sintéticos, nada real. **EXECUTADO**; teste com pessoas **NÃO EXECUTADO**.

## 19. Experiência administrativa

Direção Sinal em protótipo (`preview/admin.html`): agenda dia/semana, detalhe em drawer com foco e Escape, conflito, bloqueio, serviços, equipe, clientes, configurações; Lighthouse acessibilidade 100. A **agenda administrativa do produto continua PENDENTE** (UIX-2). **EXECUTADO** como protótipo, não produto.

## 20. Pareceres V1–V4 (SIMULADOS)

V1 GO CONDICIONAL · V2 GO CONDICIONAL · V3 GO (escopo testado) · V4 GO CONDICIONAL com **NO-GO para público**. Divergências registradas (MFA, fechar P0, benchmarks, acessibilidade). **SIMULADO**, não é conselho humano.

## 21. Gates

G0 PASS · G1 PASS com ressalvas · G2 PASS com ressalvas · G3 **PASS com ressalvas** · G4 PASS com ressalvas · G5 PASS com ressalvas · G6 PASS com ressalvas · G7 **PARCIAL** · G8 PASS (simulado) · **G9 PENDENTE** · G10 PASS para o pacote R2. Detalhe em `17-GATES-RISKS.md`.

## 22. Riscos

Principais: adoção não validada; concorrência Cal.diy/Cal.com; marca não homologada; reagendamento sem idempotência; MFA ausente; RLS de credenciais; retenção de PII; worker de outbox inoperante; rate limit local; P0 incompleto; acessibilidade manual não auditada; evidência de uma máquina. Lista completa em `17-GATES-RISKS.md`.

## 23. Limitações

Uma máquina; sem p99.9/failover/latência de rede; sem teste de abuso; sem teste de navegador automatizado do produto; sem leitor de tela/zoom; Compose com Docker não executado; SMTP real não executado; pesquisa humana não realizada; nenhuma auditoria jurídica ou de segurança externa; nenhuma entrevista.

## 24. Evidências

Manifesto de abertura: `r2/evidence/00-baseline-sha256.txt`. Manifesto de encerramento: `r2/evidence/99-operation-sha256.txt`. Índice: `19-EVIDENCE-INDEX.md`. Pacotes: `AH-GOV-002-EVIDENCE.zip` e `AH-GOV-002-VISUAL-PREVIEWS.zip` em `r2/delivery/`. **EXECUTADO.**

## 25. Decisões humanas necessárias

Nome/marca (D1), licença e retenção (D2/D9), P0 e prioridades (D4), direção visual (D8), homologação G9, política de reagendamento, MFA/rate limit antes de público, modelo de capacidade/recursos e autorização de M3. **PENDENTE DE HOMOLOGAÇÃO HUMANA.**

## 26. Próximo milestone recomendado

Não iniciar M3 automaticamente. Recomendação: (1) homologar G9 e decidir as
políticas abertas; (2) corrigir idempotência do reagendamento e conectar o
worker de outbox; (3) implementar UIX-2/BKG-1 com teste de navegador e
acessibilidade manual; (4) só então avaliar M3 e qualquer exposição pública,
após MFA e rate limit adequados.

**Aguardo decisão do proprietário. Nenhum milestone seguinte foi iniciado.**
