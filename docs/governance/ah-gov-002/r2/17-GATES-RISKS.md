# 17 — Gates, Riscos e Decisões Humanas

## 1. Gates da operação

| Gate | Tema | Estado | Base |
|---|---|---|---|
| G0 | Baseline e decisões reconciliadas | **PASS** | manifestos verificados; M0/M1/M2 reconciliados em `00-BASELINE-RECONCILIATION.md` |
| G1 | Auditoria de fundação e arquitetura | **PASS com ressalvas** | `01-ARCHITECTURE-AUDIT.md`; fronteira corrigida; contrato de M2 não declarado |
| G2 | Modelo de domínio e disponibilidade | **PASS com ressalvas** | `02-DOMAIN-AND-INVARIANTS.md`, `04-AVAILABILITY-ENGINE.md`; divergência `rescheduled`/`superseded_by` |
| G3 | Integridade PostgreSQL e concorrência | **PASS com ressalvas** | `03-POSTGRES-CONCURRENCY.md`; 0 sobreposições; cenários 12/14 não reexecutados |
| G4 | Datas, fusos, cancelamento e reagendamento | **PASS com ressalvas** | `05-TIMEZONE-POLICY.md`, `06-CANCELLATION-RESCHEDULING.md`; política não homologada; idempotência do reagendamento ausente |
| G5 | Segurança, API e idempotência | **PASS com ressalvas** | `07-API-IDEMPOTENCY-ERRORS.md`, `08-SECURITY-ISOLATION.md`; MFA ausente, RLS de credenciais |
| G6 | Fatia vertical e persistência | **PASS com ressalvas** | `13-VERTICAL-SLICE.md`; API comprovada, UI admin pendente |
| G7 | Pesquisa de produto, identidade e experiência | **PARCIAL** | `10-MARKET-RESEARCH.md`, `11-UX-PUBLIC.md`, `12-UX-ADMIN.md`; pesquisa humana **NÃO EXECUTADA** |
| G8 | Conselhos V1–V4 e decisão consolidada | **PASS** (simulado) | `16-COUNCIL-V1-V4.md` |
| G9 | Homologação humana | **PENDENTE** | não delegável; o agente não aprova |
| G10 | Evidências e encerramento operacional | **PASS** para o pacote R2 | `19-EVIDENCE-INDEX.md`; pacotes e manifesto ao final |

Nenhum gate foi declarado homologado pelo proprietário. G9 não é aprovado pelo
agente. Falha crítica em G3 não foi observada; falha crítica em G5 que impeça
promoção a uso real **existe como risco** (MFA, RLS de credenciais).

## 2. Registro de riscos

Severidade = impacto; P = probabilidade. Status: aberto, mitigado, aceito,
aguardando decisão.

| ID | Risco | Sev. | P | Evidência | Mitigação | Status | Dono |
|---|---|---|---|---|---|---|---|
| R1 | Adoção não validada | Alta | Alta | nenhuma entrevista | protocolo de pesquisa | **aguardando autorização** | proprietário |
| R2 | Concorrência forte (Cal.diy MIT, Cal.com grátis) | Alta | Alta | docs de mercado | posicionamento operacional/self-host | aberto | proprietário |
| R3 | Nome/marca não homologados | Alta | Alta | D1 pendente | busca de marca antes de lançar | aberto | proprietário |
| R4 | Reagendamento por token sem idempotência; resposta perdida bloqueia acesso | Alta | Média | código e teste | idempotency key no reagendamento | **aberto** | engenharia/proprietário |
| R5 | MFA ausente | Alta | Média | matriz de authz | TOTP/passkey antes de público | aberto | proprietário |
| R6 | `app_user`/`session` sem RLS; runtime pode criar contas | Média | Média | policies | políticas específicas/funções estreitas | aberto | engenharia |
| R7 | Retenção de PII sem expurgo | Média | Alta | D9 provisória | parecer jurídico + job | aberto | proprietário |
| R8 | Worker de outbox não conectado ao serve; heartbeat sem escritor | Média | Alta | grep | comando worker + heartbeat | aberto | engenharia |
| R9 | Rate limit em memória, não distribuído | Média | Média | `ratelimit.go` | tabela no Postgres ou proxy | mitigado parcial | engenharia |
| R10 | Sem política de proxy confiável | Média | Média | `clientIP` | documentar proxy/confiança | aberto | operação |
| R11 | Token de gestão é portador e trafega na URL | Média | Média | rotas `manage` | no-referrer + expiração + redaction; avaliar header | mitigado parcial | engenharia |
| R12 | `reschedule_limit` morto; janela não aplicada ao reagendamento | Média | Certa | grep | decisão de política + implementação | aberto | proprietário |
| R13 | Histórico de reagendamento incompleto (`before` ausente, `superseded_by` morto) | Média | Certa | código | estratégia A ou B | aberto | proprietário |
| R14 | Sem teste HTTP cross-org autenticado | Média | Média | testes | teste com duas orgs | aberto | engenharia |
| R15 | Evidência de uma máquina; sem p99.9/failover | Média | Certa | benchmarks | limitar promessas; M3 | aceito | proprietário |
| R16 | Acessibilidade só automatizada | Média | Média | Lighthouse | auditoria manual | aberto | V2/engenharia |
| R17 | P0 incompleto (UIX-2, BKG-1, conclusão/no-show, CRUDs) | Alta | Certa | `02-P0-SCOPE.md` | roadmap M3 | aberto | proprietário |
| R18 | E-mail duplicado possível (at-least-once) | Média | Média | outbox | Message-ID/dedupe futuros | aceito | engenharia |
| R19 | Compose não executado | Baixa | Baixa | Docker parado | validar com Podman equivalente | aceito | operação |
| R20 | Disciplina de locks pode ser burlada por código futuro | Média | Média | protocolo | helper único + revisão + constraint | mitigado parcial | engenharia |
| R21 | Insider/operador com acesso ao servidor | Alta | Baixa | modelo self-hosted | fora do modelo | aceito | proprietário |
| R22 | Sem HSTS/CSP `unsafe-inline` | Baixa | Média | headers | ajustar no deploy TLS | aberto | operação |

## 3. Decisões humanas necessárias

1. **D1** Nome comercial e domínio (Entretempo é preliminar).
2. **D2/D9** Licença, marca e retenção de PII: parecer jurídico.
3. **D4** Fechamento do P0 e prioridade UIX-2/BKG-1.
4. **D8** Identidade visual e direção (Sinal/Papel & Tinta) após teste com pessoas.
5. **G9** Homologação dos resultados desta rodada.
6. **Política de reagendamento**: idempotência, limite, janela e histórico (A ou B).
7. **MFA e rate limit distribuído** antes de qualquer exposição pública.
8. **Modelo de recursos**: capacidade > 1 ou recursos físicos entram no MVP?
9. **Autorização de M3** (explicitamente não iniciado).

## 4. Classificação da operação

**PRONTO COM RESSALVAS** para homologação de M2 em regime pré-alpha privado.
**NO-GO para exposição pública** até MFA, rate limit adequado, retenção e
auditoria de acessibilidade. **G9 PENDENTE.**
