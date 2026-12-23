# 05 — Product Requirements Document (G2)

## 1. Contexto

Profissionais autônomos e pequenas equipes não clínicas precisam de uma agenda auto-hospedável simples de instalar, com página pública de reserva excelente e integridade transacional. As soluções pesquisadas falham em pelo menos um desses eixos: instalação pesada, escopo comunitário reduzido, conflitos/fuso mal tratados ou ausência de recursos de equipe.

## 2. Objetivo do produto

Plataforma auto-hospedável de agendamentos para autônomos e pequenas equipes, com:

- uma organização por instalação e múltiplos profissionais;
- motor de disponibilidade e reservas consistente;
- página pública responsiva;
- agenda administrativa eficiente;
- notificações por e-mail que não bloqueiam a reserva;
- privacidade e operação diagnosticável.

## 3. Usuários e jobs

| Usuário | Job principal |
|---|---|
| Administrador/proprietário | Configurar a organização, serviços, profissionais e disponibilidade; olhar a operação. |
| Profissional | Ver a própria agenda, bloquear horários, atender e concluir reservas. |
| Recepção (justificado em equipe com recepcionista) | Criar/reagendar/cancelar reservas em nome de clientes sem alterar configurações sensíveis. |
| Cliente final (sem conta) | Escolher serviço, data e horário, reservar, cancelar ou reagendar pelo celular. |

## 4. Proposta de valor

1. **Conflito zero**: a última palavra é do banco, com constraint de exclusão e serialização por profissional.
2. **Tempo correto**: instante absoluto + fuso IANA + política explícita de DST.
3. **Instalação leve**: um serviço da aplicação + PostgreSQL. Sem Redis obrigatório.
4. **Equipe pequena de verdade**: profissionais, recepção, serviços com duração e buffers.
5. **Operação transparente**: fila de e-mail visível, backup e restauração documentados.

## 5. Requisitos funcionais do MVP

Legenda: P0 = MVP obrigatório; P1 = próxima; P2/fora = ver `07-feature-matrix.md`.

### Organização (ORG)
- ORG-1 (P0): configuração inicial com nome, fuso IANA, idioma, e-mail remetente e dados de contato.
- ORG-2 (P0): uma única organização por instalação; nenhuma noção de tenant.
- ORG-3 (P1): identidade visual (logo, cor primária).

### Identidade e acesso (AUTH)
- AUTH-1 (P0): login de equipe com e-mail/senha (Argon2id) e sessão revogável.
- AUTH-2 (P0): papéis `admin`, `professional`, `reception`.
- AUTH-3 (P0): recuperação de senha por e-mail (outbox), sem revelar se o e-mail existe.
- AUTH-4 (P1): TOTP opcional.

### Profissionais (PRO)
- PRO-1 (P0): CRUD de profissionais com nome de exibição, fuso IANA e serviços habilitados.
- PRO-2 (P0): desativar sem apagar histórico.
- PRO-3 (P1): cor na agenda e foto.

### Serviços (SVC)
- SVC-1 (P0): CRUD de serviços com duração, buffer antes/depois, ativo/inativo.
- SVC-2 (P0): associação serviço ↔ profissional.
- SVC-3 (P1): preço informativo opcional.

### Disponibilidade (AVL)
- AVL-1 (P0): regras semanais por profissional (múltiplas janelas por dia).
- AVL-2 (P0): pausas/intervalos como múltiplas janelas.
- AVL-3 (P0): exceções por data (indisponível ou janela extra), feriados configuráveis.
- AVL-4 (P0): limites de antecedência mínima e máxima.
- AVL-5 (P0): bloqueios administrativos.

### Reservas (BKG)
- BKG-1 (P0): página pública com serviço → profissional (quando necessário) → data → horário → confirmação.
- BKG-2 (P0): criação transacional anti-conflito.
- BKG-3 (P0): estados `confirmed`, `cancelled`, `completed`, `no_show`, `rescheduled`.
- BKG-4 (P0): cancelamento e reagendamento por link tokenizado.
- BKG-5 (P0): idempotência de criação.
- BKG-6 (P0): agenda administrativa diária/semanal, por profissional, com criação rápida e gestão de conflito.
- BKG-7 (P1): reservas recorrentes, lista de espera, campos personalizados.

### Clientes (CST)
- CST-1 (P0): cadastro mínimo automático por nome + e-mail + telefone opcional.
- CST-2 (P0): busca por nome/e-mail na agenda.
- CST-3 (P1): fusão de duplicados, exportação e exclusão sob solicitação.

### Notificações (NTF)
- NTF-1 (P0): confirmação, cancelamento e reagendamento por e-mail via outbox transacional.
- NTF-2 (P0): lembrete configurável (ex.: 24 h antes).
- NTF-3 (P0): retentativas com backoff e estado visível.
- NTF-4 (P1): anexo ICS.

### Auditoria (AUD)
- AUD-1 (P0): trilha de transições de reserva (ator, origem, antes/depois, instante).
- AUD-2 (P0): log de ações administrativas sensíveis.

### Operação (OPS)
- OPS-1 (P0): página de diagnóstico (banco, migrações, worker, fila de e-mail, versão).
- OPS-2 (P0): backup/restauração documentados e testáveis.
- OPS-3 (P0): migrações versionadas com rollback.

### Interface (UIX)
- UIX-1 (P0): página pública responsiva, acessível por teclado, fuso apresentado claramente.
- UIX-2 (P0): administração com agenda diária/semanal e pesquisa.
- UIX-3 (P0): sem cadastro obrigatório do cliente final.

## 6. Requisitos não funcionais

| ID | Requisito | Verificação |
|---|---|---|
| NFR-1 | Nenhuma reserva ativa sobrepõe outra do mesmo profissional/recurso unitário | Prova SQL + constraint; teste automatizado |
| NFR-2 | Disponibilidade de tela nunca é autorização; commit sempre revalida | Cenário “stale availability” |
| NFR-3 | Buffers integram o intervalo ocupado | Teste de integração |
| NFR-4 | Idempotência: repetição não duplica; mesma chave com payload diferente é rejeitada | POC executado |
| NFR-5 | Falha de SMTP não invalida reserva confirmada | POC executado |
| NFR-6 | Instantes de reservas não mudam quando o fuso do profissional muda | Ensaio temporal |
| NFR-7 | DST gap/fold têm política explícita e testes | Ensaio temporal |
| NFR-8 | Autorização por operação e por recurso; defesa em profundidade | Threat model + teste RLS |
| NFR-9 | Tokens públicos imprevisíveis, escopados, expiráveis, revogáveis e armazenados com hash | Teste |
| NFR-10 | Logs sem segredos e com PII mínima | Revisão |
| NFR-11 | Execução local isolada e distribuição futura por Docker Compose | Arquitetura |
| NFR-12 | WCAG 2.2 AA como alvo de design (a validar) | Auditoria planejada |
| NFR-13 | Migrações reversíveis e backup restaurável | POC executado |

Metas de desempenho (propostas, **não medidas em produto**): página pública utilizável em 3G; consulta de disponibilidade de um dia < 100 ms em banco com 1 ano de dados (a POC mediu 0,393 ms para 73 mil ocupações com índice GiST); criação de reserva p95 < 500 ms sob 100 concorrentes no mesmo profissional (a POC serializada ficou em 621 ms de latência média com 100 clientes).

## 7. Non-goals do MVP

Multi-tenancy SaaS, marketplace, pagamentos/PIX, WhatsApp/SMS, Google/Outlook/CalDAV, reservas coletivas, prontuários, IA, app nativo, conformidade regulatória declarada.

## 8. Critérios de aceitação do MVP (exemplos)

- **CA-1**: Dado que dois clientes abrem o mesmo horário e confirmam juntos, quando ambas as requisições chegam, então exatamente uma reserva é criada e a outra recebe 409 com horários alternativos.
- **CA-2**: Dada uma reserva confirmada, quando o SMTP está fora, então a reserva continua confirmada e a mensagem fica na outbox com retentativa.
- **CA-3**: Dado um profissional em `Europe/Lisbon`, quando um cliente em `America/Sao_Paulo` reserva 09:00 em Lisboa, então a confirmação mostra ambos os fusos e o instante armazenado é único.
- **CA-4**: Dado um link de cancelamento expirado, quando o cliente tenta usá-lo, então nada muda e a mensagem é genérica.
- **CA-5**: Dado um reagendamento para horário ocupado, quando a operação falha, então a reserva original permanece intacta.
- **CA-6**: Dado um usuário `professional`, quando tenta ler reserva de outro profissional por ID, então recebe 404/403 sem dados.

## 9. Questões abertas para o proprietário

1. Nome definitivo e licença.
2. Stack (A/B/C).
3. Recorrência e lista de espera entram no MVP?
4. Recepção é P0 ou P1?
5. Política de retenção/anonimização de dados de clientes.
6. Idioma inicial: PT-BR, EN ou ambos.
7. Política de cancelamento pelo cliente (prazo mínimo).
