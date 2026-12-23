# 01 — Owner Decisions (G1)

Decisões recebidas em AH-GOV-002. Nenhuma foi inventada.

## 1. Homologação de M1

M1 é **homologado condicionalmente**. Isso não aprova segurança integral, produção ou distribuição pública. G9 de AH-GOV-001 é registrado como atendido por esta autorização, com as ressalvas do relatório `ah-gov-001/15-MASTER-REPORT.md`.

## 2. Decisões mantidas

| Tema | Decisão |
|---|---|
| Nome | `AppointmentHub` é codinome interno; nenhum nome comercial homologado |
| Licença | Apache-2.0 pretendida, com auditoria de dependências |
| Stack | Go + PostgreSQL + Svelte/TypeScript estrito; monólito modular |
| Público | pequenas equipes como principal; profissionais individuais como entrada |
| Idioma | PT-BR no MVP; i18n estrutural |
| Recepção | papel no P0; tela dedicada no P1 |
| Lembretes programados | P1 |
| Visualizador avançado de auditoria | P1 |
| Notificações transacionais essenciais | P0 |
| Identidade visual | não homologada |
| Retenção | provisória (24 m PII/auditoria; 30 d outbox), sujeita a revisão |
| Integrações externas | nenhuma nesta operação |

## 3. Autorização desta operação

- M2 subdividido em **M2A** (identidade, sessão, autorização, CSRF, abuso, isolamento) e **M2B** (núcleo de domínio de reservas).
- Gate intermediário de segurança (M2A) antes de integrar M2B às rotas HTTP.
- Frontend mínimo para validação funcional.
- Benchmarks HTTP reais.
- 22 entregáveis em `docs/governance/ah-gov-002/`.

## 4. Limites

- Não iniciar M3.
- Não inicializar Git, criar remoto, commitar, taguear ou fazer deploy.
- Não usar dados pessoais reais.
- Não enviar e-mails reais.
- Não contratar serviços.
- Não alterar projetos vizinhos.
- Não expor o produto publicamente.
- Não declarar aprovação de produção.
- Não homologar decisões em nome do proprietário.

## 5. Pendências que continuam abertas

1. Nome comercial e domínio.
2. Identidade visual/logo.
3. Parecer jurídico de licença, marca e retenção.
4. Política de cancelamento final (default 24 h, 1 reagendamento) e exceções.
5. Direção de produto consolidada.
6. Homologação humana dos resultados de AH-GOV-002 (G9).

## 6. Regra de reconciliação

Nenhum arquivo da Phase Zero ou de AH-GOV-001 será reescrito. Decisões novas são registradas aqui e em `20-CHANGE-INVENTORY.md`.
