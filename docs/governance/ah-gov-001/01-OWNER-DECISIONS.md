# 01 — Owner Decisions (G1)

Decisões recebidas do proprietário na abertura de AH-GOV-001. Nenhuma foi inferida por mim.
Legenda: **Homologada** = decidida pelo proprietário; **Condicional** = decidida com pendência; **Aberta** = ainda depende dele.

| ID | Decisão do proprietário | Posição anterior (Phase Zero) | Reconciliação | Efeito nesta operação |
|---|---|---|---|---|
| D1 | `AppointmentHub` permanece codinome interno; nenhum nome comercial homologado. Entretempo e Hoursmith têm produtos existentes; Agendário tem concorrência direta. | Entretempo era preferência preliminar | Preferência superada por informação do proprietário; histórico mantido | Nova shortlist em `11-NAMING-SHORTLIST.md`; nenhum nome declarado disponível |
| D2 | Apache-2.0 aprovada como licença pretendida, respeitando a auditoria das dependências | ADR-0004 pendente | Intenção registrada; auditoria obrigatória antes de fixar | `LICENSE` Apache-2.0 na fundação + auditoria em `08-SECURITY-REVIEW.md` |
| D3 | Go + PostgreSQL + Svelte com TypeScript estrito; monólito modular; sem microsserviços, Redis obrigatório, Kubernetes ou dependências prematuras | ADR-0003 propunha A | Confirmada | Estrutura Go/Svelte em `cmd/`, `internal/`, `web/` |
| D4 | P0 aprovado **condicionalmente** à recuperação da lista integral. Lembretes agendados, tela dedicada de recepção e visualizador avançado de auditoria → P1. Eventos de auditoria e notificações transacionais essenciais permanecem P0 | Pacote G7 recomendava exatamente esses cortes | Confirmada com ressalva de reconciliação | Lista P0 reconstruída em `10-REGRESSION-MATRIX.md` e no baseline |
| D5 | Papel de recepcionista no P0, permissões verificadas no servidor; interface dedicada em P1 | Mesma recomendação | Confirmada | Matriz de autorização no desenho de segurança |
| D6 | Cancelamento configurável, default 24 h; 1 reagendamento configurável; exceções administrativas auditadas; links revogáveis, por agendamento, máximo 30 dias, respeitando estado e limites temporais | Recomendação semelhante | Confirmada com detalhes | Requisitos em `02-ARCHITECTURE.md`/`08-SECURITY-REVIEW.md` |
| D7 | PT-BR no MVP; i18n estrutural desde M1; inglês P1 | Mesma recomendação | Confirmada | Pacote i18n na fundação |
| D8 | Sinal (admin) e Papel & Tinta (público) são **candidatos**, não identidades homologadas | Três direções propostas | Confirmada como exploração | Protótipos de baixa fidelidade em `12-DESIGN-EXPLORATION.md` |
| D9 | Retenção provisória configurável: 24 m PII inativa, 24 m auditoria, 30 d outbox. Justificativa, minimização, exclusão, tratamento de backups e revisão antes de dados reais | Pacote G7 propunha defaults semelhantes | Confirmada como provisória | Requisitos de privacidade; sem uso de dados reais |
| D10 | Pequenas equipes como público principal; profissionais individuais como entrada | B como produto, A como cunha | Confirmada | Mantém escopo multi-profissional de uma organização |

## Pendências que permanecem do proprietário

1. **Nome comercial**: nenhum homologado (D1).
2. **Identidade visual/logo**: não homologados (D8).
3. **Parecer jurídico**: licença, marca, retenção/LGPD (D2/D9).
4. **Revisão de P0**: D4 é condicional à lista integral reconciliada.
5. **Homologação dos gates desta operação (G9)**.

## Decisões que esta operação pode fechar internamente

- Protocolo de locks (G2) após prova.
- Estrutura modular e migrações (G4/G5).
- Segurança e qualidade da fundação (G6).
- Pareceres V1–V4 (G7) e relatório (G8).

## Princípio de reconciliação

Nada do histórico foi apagado. Onde uma decisão nova contradiz um documento antigo, o documento antigo permanece e a decisão nova é registrada aqui e replicada em `14-CHANGE-INVENTORY.md`.
