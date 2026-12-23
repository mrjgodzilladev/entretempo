# 11 — Simulações de Situações Reais (Frente J)

Todas as fixtures são sintéticas. **EXECUTADO** = rodou nesta operação;
**SIMULADO** = o cenário foi representado por um teste controlado, não pelo
evento físico; **ANTERIOR** = evidência de operação anterior; **PARCIAL** = só
parte coberta.

| # | Situação | Contexto / fixture | Invariante | Procedimento | Esperado | Observado | Estado do banco | Evidência | Limitações | Status |
|---|---|---|---|---|---|---|---|---|---|---|
| 1 | Barbearia com múltiplos profissionais | org 1, profissionais 1–3, serviços 30/45/60 | sem sobreposição por profissional; paralelo entre profissionais | suíte de domínio + concorrência R2 + transferência | conflito só no mesmo profissional | PASS | 0 sobreposições | `10-integrity-concurrency.log` | sem UI de barbearia | **PARCIAL** |
| 2 | Serviço com duração variável | serviços 30/45/60 + buffers | slot respeita duração e buffer | testes de disponibilidade e reserva | durações diferentes ocupam intervalos diferentes | PASS | ocupações coerentes | suíte `go test` | sem matriz visual | **EXECUTADO** |
| 3 | Cliente cancelando | reserva confirmada + token/admin | cancelamento libera ocupação; idempotente | `Cancel` concorrente com reserva; smoke | 1 terminal, vaga liberada | PASS | ocupação com `released_at` | `10-…`, smoke | sem navegador | **EXECUTADO** |
| 4 | Cliente solicitando reagendamento | reserva + token | conflito preserva original; limite 1 | testes de reagendamento | move ou falha sem perder original | PASS | `reschedule_count=1` | `reschedule_hardening_test.go` | sem UI | **EXECUTADO** |
| 5 | Cliente perdendo conexão após confirmação | resposta com token descartada | retry com mesma chave recupera; sem segunda mutação | `TestRescheduleLostResponseRecovery`, smoke | recuperação com token novo | PASS | 1 reagendamento | `03-RESCHEDULE-IDEMPOTENCY.md` | corte real de TCP não injetado | **SIMULADO** |
| 6 | Agendamento simultâneo por dois dispositivos | 2 instâncias HTTP, 100 requisições | 1 vencedora | loadgen 50+50 | 1×201 + 1×200 + 98×409 | PASS | 0 sobreposições | `final/06-multi-instance.log` | uma máquina | **EXECUTADO** |
| 7 | Profissional tornando-se indisponível | `professional.active=false` | não reservar inativo | requisição de disponibilidade | 409 | 409 `provider or service inactive` | nada criado | `08-isolation-and-admin.log` | sem endpoint de desativação | **EXECUTADO** |
| 8 | Administrador bloqueando período | admin + `POST /admin/blocks` | bloqueio e reserva no mesmo ledger | criar bloqueio; tentar reservar dentro | bloqueio 201; reserva 409 | 201; 409 | 1 ocupação `block` | `08-…` | sem UI | **EXECUTADO** |
| 9 | Cliente usando token inválido | token aleatório | não revelar reserva | `GET`/`reschedule` | 404 | 404 | nada alterado | smoke, `TestRescheduleTokenScoping` | — | **EXECUTADO** |
| 10 | Organização acessando dados de outra | org 2 autenticada | isolamento | login org2; listar; cancelar reserva da org1 | 0 listas; 404 no cancelamento | 0 serviços/profissionais/reservas; 404 | nada alterado | `08-…` | 2 orgs no mesmo cluster, sem multi-tenancy de produto | **EXECUTADO** |
| 11 | Banco indisponível | PostgreSQL parado | erro seguro; recuperação | parar, requisitar, reiniciar | 503 sem detalhe; 200 depois | 503 `unavailable`; 200 depois | dados intactos | R2 `11-db-outage-recovery.log` | **não reexecutado em 002A** | **ANTERIOR** |
| 12 | Reinicialização da aplicação | servidor morto e reiniciado | sessão persiste | login, kill, start, `/me` | 200 | 200 | sessão no banco | `06-restart-session.log` | sem reinício durante transação | **EXECUTADO** |
| 13 | Worker interrompido durante processamento | lease vencido | mensagem não se perde | recuperar lease e reprocessar | `pending` → `sent` | PASS | 1 envio | `TestWorkerLeaseRecoveryAndGracefulClaim` | sem kill real no meio do envio | **PARCIAL** |
| 14 | Solicitações repetidas após falha | mesma chave de idempotência | 1 efeito | 50–200 requisições | 1 criada + N−1 replays | PASS | 1 reserva | `idem-100x2.json` | sem receiver externo | **EXECUTADO** |

## Análise hipotética (não testada)

- **Exactly-once de e-mail** é impossível sem um receptor idempotente; a janela pós-envio/pré-finalização produz duplicata. É hipótese fundamentada no desenho, não medida com SMTP real.
- **Failover** de PostgreSQL não foi testado; advisory locks não são replicados, então a transação em andamento aborta e o cliente precisa repetir.
- **Ataque distribuído** com muitos IPs não é contido por um limitador por chave.

Nenhum cenário acima usa dados reais. O que não foi executado permanece
NÃO EXECUTADO ou ANTERIOR, nunca PASS.
