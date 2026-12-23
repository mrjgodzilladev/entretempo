# 00 — Baseline AH-GOV-002A

**Operação**: AH-GOV-002A · correções direcionadas de M2
**Data**: 2026-12-22 · **Proprietário**: MRJGodzilla · **Executora**: agente SubQ Savant
**Regime**: pré-alpha privado · **G9**: reservado ao proprietário

> Nenhuma publicação, deploy, commit, Git, dado real, notificação real ou M3.
> Nenhum ZIP foi criado nesta operação; os pacotes R2 existentes não foram tocados.

## 1. Valores reais confirmados no início

| Item | Valor verificado |
|---|---|
| Git | **não é repositório** (`fatal: não é um repositório git`) |
| Phase Zero | **72/72** hashes SUCESSO |
| Manifesto R2 | **560/560** SUCESSO |
| Snapshot R2 (referência histórica) | 479 arquivos no início da R2 |
| Arquivos alterados na R2 | 11 no manifesto anterior, conferidos |
| Correções R2 | 9 reportadas (documentadas em `ah-gov-002/r2/`) |
| Porta 55450 | **ocupada** por outro projeto |
| Porta 55451 | **livre** na abertura desta operação → escolhida |
| PostgreSQL | 18.7, imagem `postgres:18-alpine`, contêiner `ah-gov002a-pg` |
| Go / Node / npm | 1.27.4 / 26.13.1 / 12.2.3 |
| Podman | 6.2.1 rootless |
| Docker daemon | não usado |
| CPUs / RAM | 16 / 30 GiB |

A porta não foi presumida livre: foi checada com `ss -ltn` antes de subir o banco.

## 2. Baseline própria desta operação (antes de alterar arquivos)

Criada antes de qualquer mudança de código:

| Artefato | Valor |
|---|---|
| `evidence/00-baseline-sha256.txt` | **564 arquivos**; SHA-256 do manifesto `44d3a68d9a7bc51ba0f325268fc5499003274cd1c0f65b0a5fbc1e755a55ae4e` |
| `snapshot/ah-gov-002a-baseline.tar.gz` | SHA-256 `447d9b8f490a069a4dcbdb8fd283175d8f4228498499a4ff532b65796138e1fb` (2,9 MB) |

O manifesto exclui apenas artefatos efêmeros (`web/node_modules`, `bin`,
`web/dist`) e o próprio diretório `ah-gov-002a`.

## 3. Preservação das evidências anteriores

- `docs/governance/phase-zero/`, `ah-gov-001/`, `ah-gov-002/` não foram reescritos.
- Um arquivo R2 chegou a ser editado por engano durante esta operação (script de smoke); a alteração foi **revertida** e o hash conferido contra o manifesto R2: SUCESSO.
- Nenhum relatório histórico foi substituído.
- Os ZIPs R2 existentes permanecem como estavam.

## 4. Escopo interpretado

Corrigir defeitos direcionados de M2: idempotência/recuperação do reagendamento,
limite de reagendamentos, análise de RLS de identidade, rate limiting
compartilhado, worker de outbox/heartbeat, retenção, MFA como proposta,
regressões, simulações e prontidão. **M3 não é iniciado.**

## 5. Ambiente experimental

- Contêiner `ah-gov002a-pg`, porta 127.0.0.1:55451, bancos descartáveis
  `ahgov2a` (testes) e `ahapp2a` (HTTP).
- Papéis `ah_owner` (DDL/migração) e `ah_app` (runtime, `NOBYPASSRLS`).
- Dados exclusivamente sintéticos (`Cliente Fictício`, `example.test`).
- Portas HTTP usadas na operação: 18080, 18081, 18090; encerradas ao final.

## 6. Divergência em relação ao manifesto R2 (esperada)

O manifesto final da R2 continua registrando o estado daquela rodada; ele não foi
reescrito. Contra ele, 14 arquivos de produto/configuração/teste divergem porque
foram corrigidos nesta operação:

```
cmd/appointmenthub/main.go
.env.example
internal/config/config.go
internal/httpserver/api_admin.go
internal/httpserver/api_helpers.go
internal/httpserver/api_public.go
internal/httpserver/server.go
internal/identity/auth.go
internal/identity/ratelimit.go
internal/identity/ratelimit_test.go
internal/notifications/outbox.go
internal/notifications/outbox_test.go
internal/scheduling/booking.go
web/src/api.ts
```

Arquivos novos incluem as migrações `0006_reschedule_hardening` e
`0007_rate_limit`, os pacotes `internal/retention`, testes de reagendamento,
RLS de identidade e limitador compartilhado, o preview `states.html` e a
documentação `ah-gov-002a/`. Nenhum arquivo da Phase Zero, AH-GOV-001 ou
documento de governança da R2 foi alterado.
