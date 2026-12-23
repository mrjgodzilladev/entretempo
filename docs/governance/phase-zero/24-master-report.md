# 24 — Relatório mestre consolidado (G7)

**Projeto**: AppointmentHub (codinome provisório)
**Fase**: Zero — governança, discovery, research, arquitetura e validação
**Data**: 2026-12-22
**Ambiente**: CachyOS Linux, KDE Plasma/Wayland, Fish; PostgreSQL 18.7 descartável via Podman rootless
**Classificação final**: **GO CONDICIONAL** para iniciar a implementação, após homologação humana.

> Nenhuma aprovação de produção, estabilidade ou segurança integral é declarada. Nenhum código de produto foi implementado. Nenhum commit, repositório remoto, deploy ou e-mail real foi executado.

## 1. Estado real da operação

- Diretório `~/Documentos/Github/appointmenthub/` estava vazio e foi preservado; somente `docs/governance/phase-zero/` foi criado.
- Gates G0–G6 trabalhados; **G7 aguarda decisão humana**.
- Documentação: 26 documentos numerados + 8 ADRs + evidências reproduzíveis.
- Provas executadas em PostgreSQL 18.7 real (não SQLite). O resultado anterior em SQLite foi explicitamente descartado como evidência.

## 2. Arquitetura recomendada e comparativo

**Proposta**: monólito modular; Go + PostgreSQL + Svelte/TypeScript; um deployable; worker de outbox in-process; PostgreSQL como único serviço obrigatório; Docker Compose para distribuição futura.

| Alternativa | Forças | Fraquezas | Quando escolher |
|---|---|---|---|
| **A. Go + Postgres + Svelte** | distribuição mínima (binário), concorrência, SQL explícito | duas linguagens; mais lento para CRUD | **recomendada** se instalação simples é valor central |
| B. Node/TS + Postgres | uma linguagem; velocidade de MVP; pg-boss | runtime maior; churn npm | se a equipe é full-stack TS |
| C. Django + Postgres | auth/admin/migrações prontos; i18n maduro | Python + worker; UX rica exige mais trabalho | se tempo até MVP domina |

Decisão final do proprietário (ADR-0003, status Proposta).

Camadas de dados propostas: ledger `occupancy` com `tstzrange`, `EXCLUDE USING gist`, `btree_gist` e índice parcial; advisory lock por profissional; idempotência por chave; outbox transacional. ADR-0002.

## 3. Escopo de MVP

P0: organização única; serviços; profissionais; papéis admin/profissional/recepção; disponibilidade semanal com pausas; exceções/feriados; duração e buffers; antecedência mínima/máxima; agenda diária/semanal; página pública; reserva, cancelamento e reagendamento; estados; cliente mínimo; e-mail de confirmação/lembrete; auditoria; diagnóstico; backup/restore.

P1: recorrência, ICS, campos personalizados, TOTP, branding, i18n, lista de espera, fusão de clientes.
P2: reservas coletivas, recursos físicos, API pública, SSO.
FORA: multi-tenant SaaS, Google/Outlook/CalDAV, pagamentos/PIX, WhatsApp/SMS, marketplace, IA, prontuários, app nativo, Redis obrigatório, Kubernetes.

## 4. Resultados das provas efetivamente executadas

| Prova | Resultado |
|---|---|
| 32/50/100 concorrentes no mesmo horário | nunca mais de 1 reserva ativa; 0 sobreposições |
| Estratégia ingênua sob contenção | **99 deadlocks e 97 s** com 100 clientes; **9 deadlocks e 9 s** com 10; bloqueio vs. reserva: 31 deadlocks |
| Estratégia serializada | 0 deadlocks; 1 aceita + N−1 conflitos; 621 ms médios com 100 |
| 32 profissionais diferentes | 32 reservas aceitas |
| Adjacência [09,10)+[10,11) | ambas aceitas |
| Buffer de 15 min | sobreposição rejeitada |
| Cancelamento | libera o horário |
| Reagendamento válido / inválido | move / preserva a original |
| Durações inválidas | rejeitadas |
| Disponibilidade desatualizada | rejeitada no commit |
| Idempotência 32× | 1 criada + 31 replays com o mesmo ID |
| Chave + payload diferente | rejeitada |
| Conexão morta na confirmação | 0 reserva parcial; retry → 1 reserva |
| Cancelamento vs. reagendamento | os dois interleavings preservam o estado (sem lost update) |
| Outbox: 32 workers / 32 mensagens | 32 envios, 32 registros exactly-once |
| SMTP indisponível | reserva intacta; mensagem em retry/failed; recuperação enviou |
| RLS/IDOR | profissional vê apenas o próprio; acesso a terceiro = 0 linhas |
| Tokens | válido aceito; expirado/revogado/escopo errado/forjado rejeitados |
| Backup/restore | 73.000 linhas; md5 idêntico |
| Migração up/down | revertida sem resíduo |
| DST gap/fold e offsets fracionários | conversões registradas; bibliotecas divergem |
| Carga de leitura | 0,393 ms para 1 dia com 73.000 ocupações e índice GiST |

Logs e SQL: `evidence/`. Limitações: provas no nível do banco, uma máquina, sem HTTP, sem navegador, sem SMTP real, sem 1 milhão de linhas.

## 5. Simulações conceituais

Avaliações V1–V4 (internas, não um conselho real):

- **V1 produto/mercado**: GO CONDICIONAL. Espaço real em “equipe pequena auto-hospedada”, mas falta validação com usuários e diferenciação percebida.
- **V2 UX/design**: GO CONDICIONAL. Princípios e três direções prontos; nada testado com pessoas.
- **V3 engenharia**: GO. Motor, concorrência, idempotência, outbox e tempo têm base sólida e evidência.
- **V4 adversarial**: GO CONDICIONAL. Rate limit, CSRF/XSS, retenção, exposição de links e escopo ainda abertos.

Direções de produto: A (individual) como cunha, **B (pequena equipe) como produto**, D (headless) como opção futura, C (SaaS multi-tenant) adiada.

## 6. Limitações dos experimentos

1. Nível de banco (`psql`/`pgbench`), não aplicação HTTP.
2. Funções PL/pgSQL simulam a seção crítica.
3. Uma máquina, 16 CPUs, sem latência de rede.
4. Deadlocks não determinísticos.
5. Sem SMTP real, navegador, acessibilidade ou teste móvel.
6. Sem Docker Compose do produto.
7. Sem teste em 1M de linhas, réplica ou failover.
8. Base tzdata pode mudar.
9. Nenhuma verificação jurídica de marca, domínio ou licença.
10. Personas e jornadas são simulações, não entrevistas.

## 7. Riscos abertos (top)

1. **Nome** colide com Appointment Hub LLC (`appointmenthub.com`).
2. **Licença** não decidida.
3. **Stack** não decidida.
4. **Escopo** do MVP pode crescer demais.
5. **Fuso/DST** é fábrica de bugs silenciosos.
6. **Abuso** da página pública.
7. **PII/retenção** sem política final.
8. **Adoção** não validada com usuários reais.
9. **Concorrência** Cal.diy (MIT, 51k estrelas).
10. **Acessibilidade** não testada.

Registro completo: `22-risk-register.md`.

## 8. Decisões pendentes do proprietário

| # | Decisão | Opções | Documento |
|---|---|---|---|
| D1 | Nome definitivo | Entretempo / Hoursmith / Agendário / outro | 04 |
| D2 | Licença | Apache-2.0 / MIT / AGPL-3.0 | ADR-0004 |
| D3 | Stack | A / B / C | ADR-0003 |
| D4 | Escopo P0 | homologar ou cortar | 07, 08 |
| D5 | Papel de recepção no MVP | P0 ou P1 | 07 |
| D6 | Política de cancelamento | prazo e regras | 12 |
| D7 | Idioma inicial | PT-BR / EN / ambos | 05 |
| D8 | Direção visual | Papel & Tinta / Sinal / Janela | 19 |
| D9 | Retenção/anonimização | prazos | 10, 15 |
| D10 | Direção de produto | A / B / C / D | 20 |

## 9. Documentação produzida

`docs/governance/phase-zero/`: README, 01 inventário, 02 pesquisa competitiva, 03 reclamações, 04 naming, 05 PRD, 06 personas/jornadas, 07 matriz de funcionalidades, 08 escopo/exclusões, 09 modelo de domínio, 10 modelo de banco, 11 motor de disponibilidade, 12 máquina de estados, 13 concorrência, 14 temporal, 15 threat model, 16 notificações, 17 matriz de testes, 18 evidências, 19 propostas visuais, 20 avaliação V1–V4, 21 roadmap, 22 riscos, 23 rastreabilidade, 24 este relatório; `adr/` com 8 ADRs; `evidence/` com SQL, scripts e logs.

## 10. Próxima etapa recomendada

1. Proprietário decide D1–D10 (G7).
2. Se aprovado: iniciar **M1 (Fundação)** somente com as decisões registradas.
3. Antes de qualquer código: confirmar nome/licença e criar o repositório local com a licença escolhida.
4. Manter a fase de implementação separada desta documentação e não alterar decisões homologadas sem nova ADR.

## 11. Classificação

**GO CONDICIONAL** para iniciar a implementação do MVP após G7, com as condições:

1. Nome e licença decididos e registrados.
2. Stack escolhida.
3. Escopo P0 homologado (com cortes, se necessário).
4. Rate limit e testes de segurança desde o primeiro ciclo.
5. Motor de disponibilidade com testes de propriedade.
6. Nenhuma integração externa (calendário, pagamento, mensageria) antes de nova governança.

**Aguardo homologação humana. Não inicio a implementação sem autorização.**
