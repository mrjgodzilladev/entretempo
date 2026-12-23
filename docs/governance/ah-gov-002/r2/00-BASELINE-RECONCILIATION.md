# 00 — Baseline, Manifesto e Reconciliação (G0)

**Operação**: AH-GOV-002 · rodada R2 (reverificação independente sobre a entrega M2 existente)
**Data**: 2026-12-22 · **Proprietário**: MRJGodzilla · **Executora**: agente SubQ Savant
**Classificação desta rodada**: PRONTO COM RESSALVAS · **G9: PENDENTE DE HOMOLOGAÇÃO HUMANA**

> Esta rodada não aprova produção, segurança integral, licença ou marca. Nenhum
> commit, repositório remoto, deploy, e-mail real ou dado pessoal real foi usado.

## 1. O que já existia e o que esta rodada fez

O diretório de trabalho **não está vazio**. Ele contém:

| Camada | Conteúdo | Origem |
|---|---|---|
| Pesquisa e ADRs | `docs/governance/phase-zero/` — 72 arquivos, 8 ADRs | M0 (Phase Zero) |
| Fundação | Go + Svelte/TS + PostgreSQL, pacotes base, migrações 0001 | M1 (AH-GOV-001) |
| Identidade e reservas | M2A/M2B, migrações 0002–0005, 22 documentos, evidências | AH-GOV-002 anterior |

Esta rodada (R2) **não descartou nada**: produziu manifesto e snapshot
próprios antes de tocar qualquer arquivo, reverificou os manifestos
anteriores, reexecutou testes e experimentos, corrigiu defeitos
reversíveis e documentou o restante.

## 2. Ambiente verificado

| Item | Valor |
|---|---|
| Go | 1.27.4 linux/amd64 |
| Node / npm | 26.13.1 / 12.2.3 |
| Podman | 6.2.1 rootless |
| PostgreSQL | 18.7 (`postgres:18-alpine`), contêiner próprio `ah-gov002-r2-pg` |
| Porta do banco | **55451** (55450 estava ocupada por outro projeto) |
| psql no host | ausente; todo acesso via `podman exec` |
| Git | **não é repositório**; nenhum `git init` foi executado |
| CPUs / memória | 16 / 30 GiB |
| Docker daemon | não usado |

Nenhum contêiner de outro projeto foi tocado. O contêiner experimental foi
criado por esta operação e encerrado ao final.

## 3. Manifestos e integridade do histórico

| Manifesto | Resultado | Interpretação |
|---|---|---|
| `phase-zero` (72 arquivos) | **72/72 SUCESSO** | histórico intacto |
| AH-GOV-001 (106 arquivos) | 91 SUCESSO, 15 FALHOU | as 15 divergências são todas arquivos de produto/configuração alterados pela operação M2 seguinte (`go.mod`, `go.sum`, `main.go`, `server.go`, `App.svelte`, etc.); nenhum documento de governança foi alterado |
| AH-GOV-002 anterior — baseline (178) | 161 SUCESSO, 17 FALHOU | esperado: a baseline era anterior ao trabalho M2 |
| AH-GOV-002 anterior — operação (117) | 106 SUCESSO, **11 FALHOU** | as 11 são exatamente os arquivos alterados por esta rodada R2 (ver `20-CHANGE-INVENTORY-R2.md`) |
| Baseline desta rodada (479 arquivos) | criado | `r2/evidence/00-baseline-sha256.txt`, SHA-256 `9383441f…` |
| Snapshot desta rodada | criado | `r2/snapshot/ah-gov-002-r2-baseline.tar.gz`, SHA-256 `840a39eb…` |

Conclusão: os 11 únicos desvios do último manifesto aprovado correspondem às
minhas próprias correções; nenhum trabalho anterior foi apagado ou reescrito.

## 4. Reconciliação da nomenclatura M0/M1/M2

O pedido fala em "M0/M1 da fundação entregue". Os documentos locais dizem:

| Documento | Definição |
|---|---|
| `phase-zero/21-roadmap.md` | **M0** = Phase Zero (pesquisa); **M1** = Fundação; **M2** = Motor de reservas; **M3** = Interfaces; … |
| `ah-gov-001/15-MASTER-REPORT.md` | AH-GOV-001 = "M1 Foundation & Architecture Validation" |
| `ah-gov-002/21-MASTER-REPORT.md` | AH-GOV-002 = "M2 Security Foundation & Booking Engine", subdividido M2A/M2B |
| `README.md` | "Estado: **M2** (pré-alpha privado)" |

**Resolução**: M0 é a fase de pesquisa (não código); M1 foi entregue por
AH-GOV-001; M2 já foi entregue pela rodada anterior de AH-GOV-002. O estado
real desta árvore é **M2**, não M1. Nem M0 nem M1 são reabertos. Esta rodada
amadurece M2. **M3 não é iniciado**: a implementação de um milestone não
autoriza o seguinte.

## 5. Escopo desta rodada

Autorizado: recuperação, auditoria, pesquisa, correções reversíveis,
experimentos isolados, testes, documentação, refinamento visual, fatia
vertical experimental.

Executado nesta rodada:

1. Reverificação da baseline e dos manifestos.
2. Auditoria de arquitetura, domínio, segurança, API, persistência.
3. Experimentos de concorrência no serviço e por HTTP, em PostgreSQL real,
   incluindo duas instâncias da API.
4. Correção de nove defeitos de fundação (ver §7).
5. Protótipos navegáveis público e administrativo + auditoria Lighthouse.
6. Testes, benchmarks, backup/restauração, indisponibilidade do banco.
7. Documentação completa em `docs/governance/ah-gov-002/r2/`.

Não executado: pesquisa humana real, SMTP real, deploy, commit, teste com
leitor de tela, Compose com Docker, homologação G9.

## 6. Portas e processos

| Recurso | Porta | Estado ao final |
|---|---|---|
| PostgreSQL experimental | 55451 | contêiner encerrado |
| API instância A | 18080 | processo encerrado |
| API instância B | 18081 | processo encerrado |
| Preview estático | 18090 | processo encerrado |

Nenhum processo desta operação permanece ativo.

## 7. Alterações de código desta rodada (resumo)

Correções reversíveis, todas com teste quando aplicável:

1. `internal/httpserver` importava `internal/database` sem usar — violava o contrato documentado e derrubava `check-boundaries.sh`.
2. Erros de infraestrutura eram mascarados como "não encontrado"/"token inválido" em `loadProvider`, `loadService`, `loadBooking` e consultas de reserva/token.
3. Erro de conexão do PostgreSQL não era mapeado para 503; agora SQLSTATE de classe 08, 53300, 57P03 e `ConnectError` viram `ErrUnavailable`.
4. Token de gestão aparecia no log de requisições dentro do caminho da URL; agora é redigido (`/manage/[REDACTED]`).
5. A disponibilidade pública rotulava os horários com o fuso da **organização**; agora devolve o fuso do **profissional** (e o da organização em campo separado).
6. A disponibilidade pública anunciava pares profissional×serviço não ofertados; agora responde 404.
7. `CreateRule`/`CreateException` aceitavam relógios inválidos e deixavam o banco devolver erro 500; agora validam e devolvem 400.
8. `CreateProfessional` aceitava `user_id` de outra organização; agora rejeita.
9. `CountActiveBookings` sempre retornava 0 por falta de contexto RLS; agora usa transação com escopo.

O restante dos achados foi documentado, não corrigido, porque depende de
decisão humana ou de desenho maior (`17-GATES-RISKS.md`).

## 8. Conclusão G0

Baseline recuperada, histórico preservado, ambiente registrado e escopo
reconciliado com os documentos locais. Autorizado prosseguir para a auditoria
(G1).
