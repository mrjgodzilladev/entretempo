# 07 — Matriz de funcionalidades (G2)

Classificação: **P0** (MVP), **P1** (próxima), **P2** (depois), **FORA** (exige nova governança).
Toda capacidade P0 deve ter teste associado (`17-test-matrix.md`).

| Capacidade | Classe | Justificativa | Depende de |
|---|---|---|---|
| Setup da organização (nome, fuso, idioma, remetente) | P0 | Sem isso não há produto | — |
| Serviços (duração, buffers, ativo) | P0 | Núcleo da ocupação | ORG |
| Profissionais (fuso, serviços) | P0 | Múltiplos profissionais é premissa | ORG |
| Papéis admin / professional / reception | P0 | Recepção é cenário real de equipe pequena; sem isso não há autorização | AUTH |
| Disponibilidade semanal | P0 | Motor de slots | PRO |
| Pausas e múltiplos intervalos | P0 | Caso básico de almoço | AVL |
| Exceções, indisponibilidades e feriados | P0 | Sem isso a agenda mente | AVL |
| Duração por serviço | P0 | Ocupação correta | SVC |
| Buffers antes/depois | P0 | Invariante de ocupação | SVC |
| Antecedência mínima/máxima | P0 | Evita reserva no passado e abuso | AVL |
| Agenda administrativa diária/semanal por profissional | P0 | Operação | BKG |
| Criação rápida de reserva pelo admin | P0 | Recepção/telefone | BKG |
| Página pública responsiva | P0 | Conversão | UIX |
| Reserva com validação transacional | P0 | Diferencial central | BKG |
| Cancelamento | P0 | Ciclo de vida | BKG |
| Reagendamento | P0 | Ciclo de vida + mobile | BKG |
| Estados de reserva | P0 | Histórico/auditoria | BKG |
| Cadastro mínimo de cliente | P0 | Contato e lembrete | CST |
| Confirmação e lembrete por e-mail | P0 | Valor esperado | NTF |
| Histórico e auditoria | P0 | Confiança e suporte | AUD |
| Diagnóstico operacional | P0 | Diferencial e suporte | OPS |
| Backup e restauração | P0 | Requisito de auto-hospedagem | OPS |
| Recuperação de senha | P0 | Operação básica | AUTH |
| Link tokenizado de cancelar/reagendar | P0 | Sem conta de cliente | BKG |
| Ajuste manual de duração pelo admin (com revalidação) | P1 | Cenário 6 pode ser operado manualmente no MVP | BKG |
| Recorrência semanal | P1 | Cenário 3 | BKG |
| Anexo ICS | P1 | Integração com calendário do cliente sem sync | NTF |
| Campos personalizados do formulário | P1 | Personalização | UIX |
| TOTP | P1 | Segurança adicional | AUTH |
| Branding (logo/cor) | P1 | Identidade | ORG |
| i18n PT-BR/EN | P1 | Público OSS | UIX |
| Lista de espera | P1 | Ocupação | BKG |
| Fusão/exportação/exclusão de clientes | P1 | Privacidade | CST |
| Reservas coletivas (grupo) | P2 | Fora do perfil inicial | BKG |
| Recursos físicos (sala/equipamento) | P2 | Só se o motor generalizar | OCC |
| Múltiplas organizações por instalação | FORA | Multi-tenancy SaaS: governança nova | ORG |
| Google Calendar / Outlook / CalDAV | FORA | Integração complexa; revisão humana | NTF |
| Pagamentos / PIX | FORA | Regulatório e escopo | BKG |
| WhatsApp / SMS | FORA | Custo e compliance | NTF |
| Marketplace | FORA | Modelo de negócio diferente | ORG |
| Integrações por IA | FORA | Não é diferencial do motor | — |
| Prontuários / dados clínicos | FORA | Regulamentação de saúde | CST |
| App nativo iOS/Android | FORA | Web responsiva resolve | UIX |
| RBAC customizável | P2 | Papéis fixos bastam | AUTH |
| SSO/OIDC | P2 | Equipe pequena | AUTH |
| Rate limit distribuído / Redis | FORA | Sem Redis obrigatório; limite no app | OPS |
| Réplica de leitura / HA | P2 | Complexidade operacional | OPS |
| Webhooks de saída | P2 | Integração futura | OPS |
| API pública v1 | P2 | Só depois do domínio estável | BKG |

## Regras de classificação

- P0 é o menor conjunto que entrega reserva pública + agenda + equipe + operação confiável.
- P1 não bloqueia o MVP, mas deve caber no modelo de dados (ex.: série recorrente referencia reservas).
- P2 exige ADR novo.
- FORA exige nova governança (G7) e nunca é adicionado por conveniência.
