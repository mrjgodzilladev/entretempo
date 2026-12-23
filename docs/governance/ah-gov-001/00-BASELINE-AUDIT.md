# 00 — Baseline Audit (G0)

**Operação**: AH-GOV-001 / M1 Foundation & Architecture Validation
**Data**: 2026-12-22
**Proprietário**: MRJGodzilla
**Executor**: agente SubQ Savant

## 1. Estado inicial do workspace

```
~/Documentos/Github/appointmenthub/
└── docs/
    └── governance/
        └── phase-zero/        (72 arquivos, 290.710 bytes)
```

- Nenhum código de produto preexistente.
- Nenhum repositório Git (`fatal: não é um repositório git`).
- Nenhum projeto vizinho modificado.
- Nenhum recurso experimental tratado como código aprovado.

## 2. Inventário com hashes

Manifesto SHA-256 de todos os 72 arquivos da Phase Zero:

`evidence/00-phase-zero-sha256.txt`
SHA-256 do manifesto: `b213e2e9df6466baa5b78cc7be0982eeb3eed4d11f3aa2518bf244339075b365`

Distribuição: 35 `.md`, 18 `.log`, 15 `.sql`, 2 `.sh`, 1 `.py`, 1 `.go`.

Recomendação: este manifesto é a referência de “nada da Phase Zero foi alterado sem registro”. Qualquer edição posterior deve ser listada em `14-CHANGE-INVENTORY.md`.

## 3. Documentos lidos integralmente

- `README.md`, `01-inventory.md` … `24-master-report.md`, `25-g7-decision-package.md`.
- `adr/README.md`, `ADR-0001` … `ADR-0008`.
- `evidence/sql/*.sql`, `evidence/run-all.sh`, `evidence/run-extra.sh`, `evidence/logs/*` (resultados e limitações).
- Especificações de concorrência e temporalidade (`13`, `14`), matriz de testes (`17`), evidências (`18`).

## 4. Ambiente real

| Item | Valor |
|---|---|
| SO | CachyOS Linux, kernel 7.3.7-2-cachyos, x86_64 |
| CPUs | 16 |
| Go | 1.27.4 |
| Node | 26.13.1 |
| npm | 12.2.3 |
| Python | 3.14.10 |
| Podman | 6.2.1 rootless |
| Docker CLI | 29.10.1 (daemon parado) |
| PostgreSQL de laboratório | 18.7 via `postgres:18-alpine` (digest `sha256:e36f9d…af79`), porta **55440**, banco `ahgov`, `max_connections=250` |
| Porta 55432 | **ocupada por outro projeto (`commission-desk`)**; não foi tocada |

## 5. Inconsistências reconciliadas (sem apagar histórico)

| # | Achado | Resolução |
|---|---|---|
| 1 | Phase Zero recomendava “Entretempo” como preferência preliminar de naming. | O proprietário informou (AH-GOV-001) que Entretempo e Hoursmith possuem produtos existentes e Agendário tem concorrência direta. A recomendação preliminar fica **superada**; nenhum nome comercial foi homologado. O histórico permanece em `04-naming-report.md`. |
| 2 | ADR-0003 (stack) estava como “Proposta”. | O proprietário decidiu: Go + PostgreSQL + Svelte/TypeScript estrito, monólito modular (D3). Status reconciliado neste pacote; a ADR recebe nota de aceitação. |
| 3 | ADR-0004 (licença) estava “Pendente”. | Apache-2.0 aprovada como **pretendida**, condicionada à auditoria de dependências (D2). Não é homologação jurídica. |
| 4 | `13-concurrency-spec.md` dizia “nunca adquirir advisory de dois profissionais” e “se um dia envolver dois, ordenar”. | A operação AH-GOV-001 exige operações multi-profissional. O protocolo é revisado em `03-LOCK-PROTOCOL.md`; a regra passa a ser ordem total de locks, não proibição. |
| 5 | Protocolo anterior usava lock organizacional apenas em operações globais; operações comuns não tomavam lock da organização. | O proprietário apontou corretamente que `provider_id = 0` não conflita automaticamente com outros profissionais. A solução proposta é lock compartilhado (comum) vs. exclusivo (global) sobre a chave da organização. Validado em `04-CONCURRENCY-REPORT.md`. |
| 6 | Evidências da Phase Zero são de nível de banco (PL/pgSQL/pgbench), não HTTP. | Mantidas separadas por camada em toda esta operação. Nenhum resultado SQL é apresentado como teste HTTP. |
| 7 | README e master report tinham numeração levemente inconsistente. | Corrigidos na Phase Zero; não afetam conteúdo. |

## 6. Limitações herdadas

- Benchmarks anteriores sem percentis (apenas médias).
- Deadlocks não determinísticos.
- Sem SMTP real, navegador, acessibilidade ou usuários reais.
- tzdata dependente do ambiente.
- Nenhuma verificação jurídica de marca, domínio ou licença.

## 7. Conclusão G0

**Baseline recuperado e registrado.** Hashes preservados, ambiente inspecionado, inconsistências reconciliadas sem remoção de histórico. Autorizado prosseguir para a revisão arquitetural (G1/G2).
