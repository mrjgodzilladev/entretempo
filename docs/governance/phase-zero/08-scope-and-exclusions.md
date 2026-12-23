# 08 — Escopo proposto e exclusões explícitas (G2)

## Declaração de escopo do MVP

> Uma instalação = uma organização. Múltiplos profissionais. Serviços com duração e buffers. Disponibilidade semanal com pausas, exceções e feriados. Página pública de reserva sem cadastro do cliente. Agenda administrativa diária/semanal por profissional. Reserva, cancelamento e reagendamento com integridade transacional, links tokenizados, auditoria, notificações por e-mail via outbox e diagnóstico operacional. PostgreSQL como único serviço obrigatório além da aplicação.

## Dentro do MVP (P0)

- Organização única, configuração inicial, fuso IANA, idioma, remetente.
- Autenticação de equipe, papéis `admin`/`professional`/`reception`, recuperação de senha.
- CRUD de serviços e profissionais, associação serviço↔profissional.
- Disponibilidade semanal multi-janela, pausas, exceções, feriados, bloqueios.
- Antecedência mínima/máxima, duração por serviço, buffers.
- Página pública responsiva; agenda admin diária/semanal; criação rápida.
- Reserva transacional, estados, cancelamento e reagendamento com token.
- Cadastro mínimo de cliente e busca.
- Confirmação/lembrete por e-mail (outbox + retentativa).
- Auditoria de transições e ações sensíveis.
- Diagnóstico (banco, migrações, worker, fila, versão) e backup/restore documentados.

## Exclusões explícitas

| Excluído | Por quê | O que exigiria inclusão |
|---|---|---|
| SaaS multi-tenant | Complexidade de isolamento, billing e operação; não é a dor inicial | Nova governança, threat model multi-tenant, ADR de tenancy |
| Google Calendar / Outlook / CalDAV | Sync bidirecional tem conflitos conceituais e OAuth pesado; não é o diferencial | ADR, escopo de conflito, testes com contas fictícias |
| Pagamentos / PIX | Regulatório, PCI, fluxo de cobrança | ADR + parecer jurídico + provedor |
| WhatsApp / SMS | Custo por mensagem, consentimento, compliance | ADR + LGPD + provedor |
| Marketplace | Modelo de negócio diferente | Governança de produto |
| Reservas coletivas | Regras de capacidade e preço diferentes | Extensão do motor de ocupação |
| IA (resumo, sugestão, agente) | Não resolve o problema central e adiciona custo/privacidade | ADR + avaliação de fornecedor |
| Prontuários / dados clínicos | Regime regulatório de saúde | Governança específica + HIPAA/LGPD/anvisa |
| App nativo | Web responsiva atende | Avaliação futura |
| Redis / fila externa | Postgres + SKIP LOCKED basta no MVP | ADR se a carga justificar |
| Kubernetes / microserviços / event streaming | Não justificado no MVP | ADR |
| SSO/SAML, RBAC customizável | Equipe pequena | P2 |
| API pública | Domínio ainda instável | P2 após estabilização |

## Premissas

1. O proprietário homologa o nome e a licença.
2. O ambiente de desenvolvimento tem PostgreSQL local (ou Podman/Docker).
3. O produto é instalado por uma pessoa técnica em um servidor próprio/VPS.
4. E-mail é o único canal de notificação no MVP.
5. Cliente final não cria conta.
6. Uma organização por instalação.

## Dependências

- PostgreSQL (versão mínima a fixar após validação; a POC usou 18.7).
- Runtime da stack escolhida (ADR-0003).
- Servidor SMTP do operador (não fornecido pelo produto).
- Navegador moderno (sem suporte a IE).

## Controle de mudanças

- Alteração de escopo P0 → decisão humana registrada em ADR.
- Item FORA → só entra com nova rodada de governança e atualização de PRD, matriz de testes e threat model.
- Nenhuma inclusão “silenciosa” durante a implementação.

## Definição de pronto do MVP

1. Todos os requisitos P0 com teste automatizado ou justificativa registrada.
2. Provas de concorrência e idempotência em PostgreSQL real passando em CI.
3. Backup/restore testado.
4. Threat model com achados críticos resolvidos.
5. Auditoria de acessibilidade do fluxo público e admin.
6. Documentação de instalação e operação.
7. Nenhuma declaração de conformidade jurídica sem parecer.

## Critérios de liberação

- Zero sobreposição ativa em testes de concorrência.
- Nenhuma ocorrência de e-mail bloqueando reserva.
- Nenhum IDOR nos testes de autorização.
- Nenhum segredo em log.
- Restauração de backup com checksum igual.
- Decisão humana em G7.
