# 17 — Matriz de testes (G4/G5)

Níveis: **U** unitário · **I** integração (PostgreSQL real) · **E** E2E navegador · **M** manual.
Status: **EXEC** = executado nesta Phase Zero (POC em banco descartável) · **PLAN** = planejado para a implementação · **BLOQ** = bloqueado · **FORA** = deliberadamente fora.

## A. Motor de reservas e concorrência

| ID | Cenário | Nível | Status | Evidência / critério |
|---|---|---|---|---|
| A01 | 32 requisições concorrentes, mesmo profissional/horário | I | EXEC | 1 aceita; N−1 conflitos ou deadlocks resolvidos; 0 sobreposições (`races.log`) |
| A02 | 50 concorrentes | I | EXEC | idem |
| A03 | 100 concorrentes | I | EXEC | idem; estratégia serializada 1+99 sem deadlock |
| A04 | 10 concorrentes | I | EXEC | ingênua: 9 deadlocks; serializada: 1+9 (`races-extra.log`) |
| A05 | Profissionais diferentes em paralelo | I | EXEC | 32 aceitas, 32 profissionais distintos |
| A06 | Reserva vs. bloqueio administrativo | I | EXEC | exatamente 1 vence (`races.log`) |
| A07 | Intervalos adjacentes [09,10)+[10,11) | I | EXEC | ambos aceitos |
| A08 | Buffers: reserva 10:00 invade buffer de 09:00–10:00+15 | I | EXEC | rejeitada |
| A09 | Cancelamento libera o horário | I | EXEC | nova reserva aceita |
| A10 | Reagendamento válido move a ocupação | I | EXEC | occupancy no novo intervalo |
| A11 | Reagendamento conflitante preserva a original | I | EXEC | conflito; original intacta |
| A12 | Duração zero/negativa | I | EXEC | rejeitadas |
| A13 | Disponibilidade desatualizada na tela | I | EXEC | segunda reserva rejeitada no commit |
| A14 | Cancelamento vs. reagendamento (cancelar primeiro) | I | EXEC | reagendamento rejeitado como `cancelled`; ocupação liberada |
| A15 | Cancelamento vs. reagendamento (reagendar primeiro) | I | EXEC | cancelamento rejeitado; ocupação nova preservada |
| A16 | Propriedade: nenhum par de ocupações ativas se sobrepõe | I | EXEC | `active_overlaps = 0` em todas as corridas |
| A17 | 100 concorrentes via HTTP ponta a ponta | E | PLAN | exige aplicação implementada |
| A18 | Latência p95 por endpoint | I | PLAN | orçamento a definir |

## B. Idempotência e falhas

| ID | Cenário | Nível | Status | Evidência |
|---|---|---|---|---|
| B01 | 32 repetições com a mesma chave | I | EXEC | 1 criada + 31 replays, mesmo booking id |
| B02 | 32 concorrentes com chave nova | I | EXEC | 1 criada + 31 replays |
| B03 | Mesma chave, payload diferente | I | EXEC | rejeitada |
| B04 | Falha do banco durante a confirmação | I | EXEC | 0 reserva parcial após `pg_terminate_backend` |
| B05 | Repetição após timeout, mesma chave | I | EXEC | 1 reserva final; replay retorna a mesma |
| B06 | Worker de e-mail falha e recupera | I | EXEC | ver D01–D04 |
| B07 | Expiração da chave de idempotência | I | PLAN | TTL a definir |

## C. Tempo

| ID | Cenário | Nível | Status | Evidência |
|---|---|---|---|---|
| C01 | Mesmo instante em São Paulo, Lisboa e Nova York | I | EXEC | `04-temporal.log` |
| C02 | DST gap NY e Lisboa | I | EXEC | política explícita necessária |
| C03 | DST fold NY e Lisboa | I | EXEC | idem |
| C04 | Offsets fracionários (Kathmandu, Eucla, St. John's) | I | EXEC | preservados |
| C05 | Virada de dia/mês/ano | I | EXEC | 2026-01-01T02:30Z = 2025-12-31 23:30 em SP |
| C06 | Mudança de fuso do profissional não move instantes | I | EXEC | `04-temporal.log` T7 |
| C07 | Anti-padrão: horário de parede sem fuso gera instante diferente | I | EXEC | T8 |
| C08 | Reserva atravessando fall-back (4 h absolutas vs. 3 h de parede) | I | EXEC | T9 |
| C09 | Reserva atravessando spring-forward | I | PLAN | mesma técnica |
| C10 | Regra semanal atravessando DST | U | PLAN | teste de propriedade do gerador |
| C11 | Exceção em feriado / ordem de aplicação | U | PLAN | |
| C12 | Antecedência mínima/máxima no instante | U | PLAN | relógio injetado |
| C13 | Divergência entre bibliotecas (Postgres/Go/Python) | I | EXEC | `temporal-python.log`, `temporal-go.log` |

## D. Notificações

| ID | Cenário | Nível | Status | Evidência |
|---|---|---|---|---|
| D01 | 32 workers vs. 32 mensagens | I | EXEC | 32 enviadas, 32 registros exactly-once |
| D02 | SMTP indisponível 3× | I | EXEC | `failed`, backoff, reserva intacta |
| D03 | Recuperação após falha | I | EXEC | enviada na retentativa |
| D04 | Dedupe key duplicada | I | EXEC | rejeitada; 1 linha |
| D05 | Lembrete reagendado | I | PLAN | |
| D06 | Template em dois fusos | U | PLAN | |
| D07 | HTML escaping no e-mail | U | PLAN | |
| D08 | Envio real de e-mail | M | FORA | proibido nesta fase |

## E. Autorização e segurança

| ID | Cenário | Nível | Status | Evidência |
|---|---|---|---|---|
| E01 | Profissional vê apenas as próprias reservas (RLS) | I | EXEC | 2 linhas próprias, 0 de outro |
| E02 | IDOR: acesso a reserva de outro profissional | I | EXEC | 0 linhas |
| E03 | Sem contexto de autorização | I | EXEC | 0 linhas |
| E04 | Token válido de cancelamento | I | EXEC | aceito |
| E05 | Token expirado | I | EXEC | rejeitado |
| E06 | Token revogado | I | EXEC | rejeitado |
| E07 | Token com escopo errado | I | EXEC | rejeitado |
| E08 | Token forjado | I | EXEC | rejeitado |
| E09 | CSRF em formulário admin | E | PLAN | |
| E10 | XSS em nome/nota | E | PLAN | |
| E11 | Rate limit da página pública | I | PLAN | |
| E12 | Enumeração de e-mail no login/reset | I | PLAN | |

## F. Operação

| ID | Cenário | Nível | Status | Evidência |
|---|---|---|---|---|
| F01 | Backup e restore com checksum | I | EXEC | 73.000 linhas, md5 idêntico |
| F02 | Migração aplicada e rollback | I | EXEC | coluna/versão ausentes após rollback |
| F03 | Migração falha no meio | I | EXEC | DDL transacional desfaz |
| F04 | Restore em versão anterior da aplicação | I | PLAN | política expand/contract |
| F05 | Worker parado há horas | I | PLAN | diagnóstico |

## G. UX, UI e acessibilidade

| ID | Cenário | Nível | Status |
|---|---|---|---|
| G01 | Fluxo público completo no celular | E | PLAN |
| G02 | Fluxo de reagendamento no celular | E | PLAN |
| G03 | Teclado: foco, ordem, skip link, modal | M | PLAN |
| G04 | Contraste WCAG 2.2 AA | M | PLAN |
| G05 | Zoom 200% / texto grande | M | PLAN |
| G06 | Leitor de tela (NVDA/VoiceOver) | M | PLAN |
| G07 | Agenda admin: dia/semana/profissional | E | PLAN |
| G08 | Criação rápida de reserva | E | PLAN |
| G09 | Gestão de conflito | E | PLAN |
| G10 | Teste de usabilidade com 5 pessoas | M | BLOQ (sem usuários) |

## H. Carga e leitura

| ID | Cenário | Nível | Status | Evidência |
|---|---|---|---|---|
| H01 | 73.000 ocupações, consulta de 1 dia | I | EXEC | 0,393 ms, index scan (`06-read-load.log`) |
| H02 | 1.000.000 de ocupações | I | PLAN | |
| H03 | 100 leitores simultâneos de disponibilidade | I | PLAN | |
| H04 | Inserção sob carga mista leitura/escrita | I | PLAN | |

## Resumo

- Executados nesta fase: **A01–A16, B01–B06, C01–C08, C13, D01–D04, E01–E08, F01–F03, H01**.
- Planejados para a implementação: o restante.
- Bloqueados por ausência de produto/usuários: E2E, acessibilidade manual, usabilidade.
- Fora por restrição: envio real de e-mail.

Nenhum teste planejado foi marcado como executado.
