# 00 — Baseline Audit (G0)

**Operação**: AH-GOV-002 · M2 Security Foundation & Booking Engine
**Data**: 2026-12-22 · **Proprietário**: MRJGodzilla · **Regime**: pré-alpha privado

## 1. Estado inicial

```
cmd/ internal/ migrations/ web/ scripts/ deploy/ docs/ ...
Phase Zero:     72 arquivos
AH-GOV-001:     106 arquivos inventariados
Produto M1:     27 arquivos-fonte (Go/Svelte/SQL)
```

- Nenhum repositório Git (`fatal: não é um repositório git`).
- Nenhum serviço externo, dado pessoal real ou e-mail real.
- Docker daemon parado; Podman rootless disponível com `postgres:18-alpine`.

## 2. Verificação dos manifestos anteriores

| Manifesto | Resultado |
|---|---|
| `ah-gov-001/evidence/00-phase-zero-sha256.txt` | **72/72 SUCESSO** |
| `ah-gov-001/evidence/06-operation-sha256.txt` | **106/106 SUCESSO** |

Nenhum arquivo histórico foi alterado nesta operação.

## 3. Baseline desta operação

`evidence/00-baseline-sha256.txt` (178 arquivos: Phase Zero + AH-GOV-001 + produto M1 + configuração).
SHA-256 do manifesto: `db8d0d91e81f3d8ef5838706504af8f26fa4ead0fd063e82e51424ff8f9ecc48`.

## 4. Ambiente

| Item | Valor |
|---|---|
| Go | 1.27.4 |
| Node | 26.13.1 |
| npm | 12.2.3 |
| Podman | 6.2.1 rootless |
| PostgreSQL de laboratório | 18.7, contêiner `ah-gov002-pg`, porta **55450**, `max_connections=300` |
| CPUs | 16 |
| Porta 55432 | pertence ao projeto `commission-desk`; **não tocada** |

## 5. Documentos e código lidos

- `docs/governance/phase-zero/` (PRD, escopo, domínio, banco, disponibilidade, estados, concorrência, temporal, threat model, notificações, testes, evidências, G7).
- `docs/governance/ah-gov-001/` (baseline, decisões, arquitetura, lock protocol, concorrência, outbox, temporal, banco, segurança, reprodutibilidade, regressão, naming, design, conselho, inventário, relatório mestre).
- ADRs 0001–0008.
- Código Go (`cmd/`, `internal/`), frontend Svelte, migrações e scripts.

## 6. Reconciliações

| Achado | Resolução |
|---|---|
| M1 homologado apenas condicionalmente | M2 autorizado com escopo M2A/M2B; G9 desta operação continua pendente. |
| Mecanismos provados no laboratório não estão no produto | Todo mecanismo de M2 será reimplementado no código real com testes; nenhum resultado de laboratório é tratado como integração pronta. |
| Product model “uma organização por instalação” vs. testes de isolamento entre organizações | O schema suporta múltiplas organizações (necessário para provar isolamento); a operação do produto continua uma organização por instalação, sem multi-tenancy SaaS. |
| Naming | `AppointmentHub` permanece codinome; nenhum nome comercial homologado. |
| Visual | Nenhuma identidade homologada; UI mínima. |

## 7. Conclusão G0

Baseline recuperado e verificado; histórico preservado; ambiente registrado. Autorizado prosseguir para a reconciliação do P0 (G1).
