# AppointmentHub — Phase Zero (pré-desenvolvimento)

Status: **GO CONDICIONAL** para iniciar implementação **somente após homologação humana em G7**.
Nenhum código de produto foi criado. Nenhum repositório remoto, commit, deploy ou serviço externo foi configurado.

`AppointmentHub` é **codinome provisório**. Ver `04-naming-report.md`.

## Documentos

| # | Documento | Gate |
|---|---|---|
| 00 | `README.md` (este índice) | G0 |
| 01 | `01-inventory.md` | G0 |
| 02 | `02-competitive-research.md` | G1 |
| 03 | `03-complaints-report.md` | G1 |
| 04 | `04-naming-report.md` | G2 |
| 05 | `05-prd.md` | G2 |
| 06 | `06-personas-journeys.md` | G2 |
| 07 | `07-feature-matrix.md` | G2 |
| 08 | `08-scope-and-exclusions.md` | G2 |
| 09 | `09-domain-model.md` | G3 |
| 10 | `10-database-model.md` | G3 |
| A | `adr/` (ADR-0001 … ADR-0008) | G3 |
| 12 | `11-availability-engine-spec.md` | G3 |
| 13 | `12-booking-state-machine.md` | G3 |
| 14 | `13-concurrency-spec.md` | G4 |
| 15 | `14-temporal-spec.md` | G3 |
| 16 | `15-threat-model.md` | G6 |
| 17 | `16-notification-strategy.md` | G6 |
| 18 | `17-test-matrix.md` | G4/G5 |
| 19 | `18-experiment-evidence.md` | G4 |
| 20 | `19-visual-proposals.md` | G5 |
| 21 | `20-v1-v4-evaluation.md` | G6 |
| 22 | `21-roadmap.md` | G7 |
| 23 | `22-risk-register.md` | G6 |
| 24 | `23-traceability-matrix.md` | G7 |
| 25 | `24-master-report.md` | G7 |
| 26 | `25-g7-decision-package.md` (pacote de decisão D1–D10) | G7 |

Evidências brutas: `evidence/` (SQL reproduzível, logs, ambiente).

## Estado dos gates

| Gate | Tema | Estado |
|---|---|---|
| G0 | Inventário e preservação | Concluído — diretório estava vazio |
| G1 | Pesquisa de mercado e discovery | Concluído com fontes públicas |
| G2 | Naming, produto e escopo | Propostas submetidas; decisão pendente |
| G3 | Modelo temporal e arquitetura | Propostas + ADRs submetidos; decisão pendente |
| G4 | Provas de conceito e concorrência | Executado em PostgreSQL 18.7 descartável |
| G5 | Design, jornadas e acessibilidade | Propostas visuais; validação com usuários não executada |
| G6 | Segurança, contrapontos e pareceres | Threat model + simulações V1–V4 internas |
| G7 | Revisão humana obrigatória | **Aguardando** |

## O que não foi feito (limitações)

- Nenhuma prova de HTTP concorrente ponta a ponta (as provas são no nível do banco, com `pgbench`/`psql`).
- Nenhum teste de usabilidade com pessoas reais.
- Nenhum envio real de e-mail; nenhum SMTP externo.
- Nenhum teste em Docker Compose do produto (não há produto).
- Nenhuma verificação jurídica de marca, domínio ou licença.
- Nenhuma conformidade com LGPD/GDPR declarada.

## Convenções

- Instantes em UTC; fusos IANA sempre nomeados (`America/Sao_Paulo`, `Europe/Lisbon`, `America/New_York`), nunca offset fixo.
- Intervalos são semiabertos `[início, fim)`.
- "Profissional" = `provider`; "recepção" = `reception`; "reserva" = `booking`.
