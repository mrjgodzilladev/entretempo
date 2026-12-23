# 14 — Gates, Riscos e Decisões Humanas (AH-GOV-002A)

## 1. Gates

| Gate | Tema | Estado | Evidência |
|---|---|---|---|
| A0 | Baseline preservada | **PASS** | 564 arquivos hasheados; Phase Zero 72/72; manifesto R2 560/560 antes das mudanças |
| A1 | Regressões das correções anteriores | **PASS** | `02-R2-REGRESSIONS.md` |
| A2 | Reagendamento idempotente | **PASS com ressalvas** | `03-RESCHEDULE-IDEMPOTENCY.md`; cenários 4, 13 e 15 parciais |
| A3 | Limite de reagendamentos | **PASS** (política final pendente) | `04-RESCHEDULE-LIMIT.md` |
| A4 | Concorrência e integridade | **PASS** | `05-INTEGRITY-CONCURRENCY.md`; 0 sobreposições |
| A5 | Identidade, autorização e rate limiting | **PASS com ressalvas** | `06-IDENTITY-RLS.md`, `07-RATE-LIMITING.md`; RLS de credenciais é risco médio |
| A6 | Outbox e heartbeat | **PASS com ressalvas** | `08-OUTBOX-WORKER.md`; at-least-once, sem exactly-once |
| A7 | Privacidade e riscos operacionais | **PARCIAL** | `09-RETENTION-PRIVACY.md`; expurgo operacional feito, política de PII pendente |
| A8 | Testes, conselhos e recomendações | **PASS** | `12-TESTS-BENCHMARKS.md`, `13-COUNCIL-V1-V4.md` |
| A9 | Encerramento | **PASS** | evidências e manifesto final; nenhum processo ativo ao final |
| G9 (AH-GOV-002) | Homologação humana | **PENDENTE** | reservado ao proprietário |

A aprovação técnica dos gates **não** autoriza exposição pública. Nenhuma falha
de integridade, autorização ou recuperação do reagendamento foi observada nos
cenários testados; as ressalvas de A2 são de cenários não executados
(corte real de TCP, retry HTTP entre dois processos).

## 2. Registro de riscos (atualizado)

| ID | Risco | Sev. | P | Mudança desde a R2 | Estado | Dono |
|---|---|---|---|---|---|---|
| R1 | Adoção não validada | Alta | Alta | sem mudança | aberto | proprietário |
| R2 | Cal.diy/Cal.com fortes | Alta | Alta | sem mudança | aberto | proprietário |
| R3 | Marca não homologada | Alta | Alta | sem mudança | aberto | proprietário |
| R4 | Perda de acesso no reagendamento | Alta | Média | **mitigado** (recuperação idempotente) | residual: janela de 24 h | proprietário |
| R5 | Sem MFA | Alta | Média | proposta registrada | aberto | proprietário |
| R6 | `app_user`/`session` sem RLS | Média | Média | **documentado e testado** | aberto (M3) | engenharia |
| R7 | Retenção de PII | Média | Alta | **expurgo operacional implementado; PII pendente** | parcial | proprietário/jurídico |
| R8 | Outbox sem worker/heartbeat | Média | Alta | **corrigido** | mitigado | engenharia |
| R9 | Rate limit não distribuído | Média | Média | **backend PostgreSQL opcional** | mitigado por configuração | operação |
| R10 | Sem proxy confiável | Média | Média | sem mudança | aberto | operação |
| R11 | Token de gestão na URL | Média | Média | redaction mantida; sem mudança de transporte | aberto | engenharia |
| R12 | Limite de reagendamento morto | Média | Certa | **aplicado** | política final pendente | proprietário |
| R13 | Histórico de reagendamento incompleto | Média | Certa | `before` agora gravado; `superseded_by` continua morto | parcial | proprietário |
| R14 | Sem teste HTTP cross-org | Média | Média | **executado** (org2 → 404) | mitigado | engenharia |
| R15 | Uma máquina, sem p99.9/failover | Média | Certa | sem mudança | aceito | proprietário |
| R16 | Acessibilidade só automatizada | Média | Média | sem mudança | aberto | V2/engenharia |
| R17 | P0 incompleto | Alta | Certa | sem mudança | aberto | proprietário |
| R18 | E-mail duplicado (at-least-once) | Média | Média | documentado | aceito | engenharia |
| R19 | Compose não executado | Baixa | Baixa | sem mudança | aceito | operação |
| R20 | Disciplina de locks | Média | Média | sem mudança | mitigado parcial | engenharia |
| R21 | Insider/operador | Alta | Baixa | sem mudança | aceito | proprietário |
| R22 | CSP `unsafe-inline`, sem HSTS | Baixa | Média | sem mudança | aberto | operação |
| **R23** | Limitador compartilhado adiciona latência e é fail-open | Média | Média | **novo** | documentado; default memória | operação |
| **R24** | Migrações 0006/0007 precisam de down testado | Baixa | Baixa | **testado** na suíte | mitigado | engenharia |
| **R25** | Sem parecer jurídico de retenção | Média | Alta | sem mudança | aberto | proprietário |

## 3. Decisões humanas necessárias

1. **G9**: homologar (ou não) M2 privado.
2. Política final de reagendamento (limite, janela, exceções, staff bypass).
3. Retenção de PII, auditoria e backups (parecer jurídico).
4. MFA: quando e qual fator.
5. Backend de rate limit por endpoint.
6. Futuro do transporte do token de gestão (URL vs header).
7. Prioridades do P0 restante (UIX-2, BKG-1, conclusão/no-show).
8. Autorização explícita de M3.
9. Design E2/E4 de RLS de identidade.

## 4. Classificação

**PRONTO COM RESSALVAS** para homologação privada de M2.
**NO-GO para exposição pública.**
**G9 PENDENTE DE HOMOLOGAÇÃO HUMANA.**
