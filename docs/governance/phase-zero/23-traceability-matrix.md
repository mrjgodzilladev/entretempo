# 23 — Matriz de rastreabilidade (G7)

Requisito do briefing → onde está tratado → prova/status.

| # | Requisito do briefing | Documentos | Prova / status |
|---|---|---|---|
| 1 | Instalação simples, auto-hospedável | 02, 05, 08, ADR-0001/0003, 21 | Proposta; não implementado |
| 2 | Excelente experiência pública | 05, 06, 19, 20 | Wireframes; testes de UX planejados |
| 3 | Agenda administrativa eficiente | 05, 06, 19, 21 | Wireframes; protótipo planejado |
| 4 | Controle de disponibilidade | 09, 11, 14 | Algoritmo especificado; núcleo de interseção provado |
| 5 | Integridade transacional | ADR-0002, 10, 13 | Executado em PostgreSQL 18.7 |
| 6 | Privacidade | 15, 16, ADR-0008 | Modelo e mitigação; sem auditoria jurídica |
| 7 | Confiabilidade operacional | 10, 16, 18 | Outbox, backup, migração executados |
| 8 | Naming sem colisão | 04 | Triagem; decisão pendente |
| 9 | Escopo de MVP classificado | 07, 08 | P0/P1/P2/FORA; homologação pendente |
| 10 | Arquitetura comparada (A/B/C) | ADR-0003 | Comparação qualitativa; decisão pendente |
| 11 | Invariante 1: sem sobreposição ativa | ADR-0002, 13 | A01–A16; `active_overlaps = 0` |
| 12 | Invariante 2: frontend é informativo | 11, 13 | A13 (stale availability) |
| 13 | Invariante 3: buffers | 09, 11, 13 | A08 |
| 14 | Invariante 4: sem duplicação em repetição | ADR-0005 | B01–B03 |
| 15 | Invariante 5: chave + payload diferente | ADR-0005 | B03 |
| 16 | Invariante 6: cancelamento libera | 12, 13 | A09 |
| 17 | Invariante 7: reagendamento conflitante preserva | 12, 13 | A11, A14, A15 |
| 18 | Invariante 8: bloqueio e reserva juntos | ADR-0002, 13 | A06 |
| 19 | Invariante 9: intervalos bem definidos | 14 | A07, T10 (adjacência semiaberta) |
| 20 | Invariante 10: fuso não altera instantes | 14, ADR-0007 | C06, C07 |
| 21 | Invariante 11: SMTP não bloqueia | ADR-0006, 16 | D02 |
| 22 | Invariante 12: transição com autorização/validação/auditoria | 12, ADR-0008 | Modelo; E2E planejado |
| 23 | Concorrência: 32 solicitações | 13, 18 | A01 |
| 24 | Concorrência: 10/50/100 | 13, 18 | A02–A04 |
| 25 | Reserva vs. bloqueio | 13, 18 | A06 |
| 26 | Cancelamento vs. reagendamento | 13, 18 | A14, A15 |
| 27 | Falha no banco durante confirmação | 13, 18 | B04 |
| 28 | Repetição após timeout | 13, 18 | B05 |
| 29 | Falha/recuperação do worker | 16, 18 | D01–D04 |
| 30 | SMTP indisponível | 16, 18 | D02 |
| 31 | Expiração de links | ADR-0008, 18 | E04–E08 |
| 32 | Permissões entre profissionais | 15, ADR-0008 | E01–E03 |
| 33 | Acesso a reservas de terceiros | 15 | E02 |
| 34 | Backup e restauração | 10, 18 | F01 |
| 35 | Migração e rollback | 10, 18 | F02, F03 |
| 36 | Horário de verão / conversões | 14, 18 | C01–C08, C13 |
| 37 | Carga de leitura | 11, 18 | H01 (0,393 ms / 73 mil linhas) |
| 38 | Provas em PostgreSQL real (não SQLite) | 18 | Executado; resultado SQLite explicitamente descartado |
| 39 | Três direções visuais | 19 | Propostas; sem protótipo clicável |
| 40 | Avaliação V1–V4 | 20 | Simulação interna declarada |
| 41 | Documentação obrigatória | README + 01–24 + ADRs | Completa como proposta |
| 42 | Gates G0–G7 | README | G7 pendente |
| 43 | Classificação final | 24 | GO CONDICIONAL |

## Cobertura por gate

| Gate | Entregáveis | Estado |
|---|---|---|
| G0 | 01, README, evidência de diretório preservado | Concluído |
| G1 | 02, 03 | Concluído com fontes públicas |
| G2 | 04, 05, 06, 07, 08 | Submetido; aguarda decisão |
| G3 | 09, 10, ADRs, 11, 12, 14 | Submetido; aguarda decisão |
| G4 | 13, 17, 18, evidências | Executado |
| G5 | 19, 20 (UX), 17 (UX) | Propostas; validação com usuários não executada |
| G6 | 15, 16, 20, 22 | Concluído como parecer interno |
| G7 | 23, 24 + decisão humana | **Aguardando** |
