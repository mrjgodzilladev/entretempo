# 06 — Personas e jornadas (G2)

Prioridade: profissionais autônomos e pequenas equipes **não clínicas**. Uma organização por instalação, múltiplos profissionais.
Cenários são simulações de discovery, não entrevistas reais.

## Personas

| Persona | Contexto | Objetivo | Dor |
|---|---|---|---|
| P1 Dev consultor | Reuniões de briefing, clientes em vários fusos | Ser reservado sem troca de e-mails | Link em inglês/português, fuso claro, cancelamento |
| P2 Freelancer global | Consultas com clientes internacionais | Evitar confusão de horário | Fuso do cliente vs. fuso do profissional |
| P3 Professor particular | Aulas semanais recorrentes | Manter recorrência sem retrabalho | Reservas repetidas manualmente |
| P4 Barbearia | 3–5 profissionais, recepção informal | Encaixar clientes e evitar conflito | Dois barbeiros reservados no mesmo horário |
| P5 Estúdio criativo | Serviços diferentes (consultoria, produção) | Durações e buffers distintos | Serviço de 30 min atropelando reunião de 2 h |
| P6 Assistência técnica | Duração variável conforme o problema | Estimativa + ajuste | Slot fixo não cabe no diagnóstico |
| P7 Equipe com recepcionista | Recepção atende telefone | Criar/reagendar em nome do cliente | Permissões excessivas ou insuficientes |
| P8 Cliente final mobile | Reserva no celular | Resolver em 2 minutos | Formulário longo, fuso confuso, link expirado |
| P9 Profissional bloqueando dia | Folga, curso, imprevisto | Bloquear mantendo histórico | Bloqueio que não desmarca disponibilidade |
| P10 Organização offline/SMTP fora | Internet instável ou e-mail quebrado | Não perder reservas | Confirmação dependente de e-mail |

## Jornadas por cenário

### 1. Desenvolvedor recebendo reuniões de briefing

- **Necessidade:** link público com duração fixa, antecedência mínima e limite diário.
- **Jornada:** configura serviço 30 min → disponibilidade seg/qua 14–18 → compartilha link → cliente escolhe no fuso dele → reserva confirmada com local/URL de vídeo (campo texto no MVP).
- **Alternativas:** Calendly/Cal.com (SaaS), Google Appointment Schedules.
- **Fricções:** dupla reserva; confirmação em fuso errado; e-mail na caixa de spam.
- **Entidades:** Organization, Provider, Service, AvailabilityRule, Booking, Customer, OutboxMessage.
- **Regras:** duração fixa; buffer 10 min; sem sobreposição; antecedência 12 h.
- **Riscos:** spam de reservas; exposição do e-mail do profissional; abuso do link.
- **Aceitação:** reserva criada com um clique após escolha; e-mail mostra fuso do dev e do cliente; cancelamento pelo link.
- **Limite MVP:** sem integração com Google/Outlook; sem videoconferência automática.

### 2. Freelancer agendando consultas com clientes internacionais

- **Necessidade:** clareza de fuso e confirmação inequívoca.
- **Jornada:** define fuso `America/Sao_Paulo` → cliente em Lisboa vê os horários no próprio fuso (explicitamente rotulado) → escolhe → confirmação mostra os dois fusos.
- **Alternativas:** Calendly, Cal.com, World Time Buddy + e-mail.
- **Fricções:** DST de Portugal/EUA; offsets fracionários; erro de 1 dia.
- **Entidades:** Provider.timezone, Organization.timezone, Booking.start_at, Booking.provider_timezone_snapshot.
- **Regras:** armazenar instante; renderizar em IANA; nunca offset fixo.
- **Riscos:** horário ambíguo no fall-back; reunião perdida.
- **Aceitação:** mesma reserva exibida corretamente em São Paulo, Lisboa e Nova York; instante idêntico.
- **Limite MVP:** sem vídeo embutido; sem pagamento.

### 3. Professor particular com horários semanais recorrentes

- **Necessidade:** reservas semanais sem repetir formulário.
- **Jornada:** disponibilidade segunda 18–21 → aluno reserva 19:00 → professora replica mentalmente as semanas seguintes.
- **Alternativas:** Calendly (recorrência limitada por plano), Google Calendar + convite.
- **Fricções:** recorrência não é cidadã de primeira classe; cancelar uma ocorrência sem afetar a série.
- **Entidades:** RecurringSeries (P1), Booking, AvailabilityRule, Exception.
- **Regras:** uma série gera N reservas independentes; cancelar uma não destrói as demais.
- **Riscos:** conflito entre série e reserva avulsa; feriado no meio.
- **Aceitação (P1):** criar série de 4 semanas; cancelar apenas uma ocorrência; as outras permanecem.
- **Limite MVP:** recorrência fica P1; MVP entrega reservas avulsas.

### 4. Barbearia com vários profissionais

- **Necessidade:** escolher barbeiro, serviço de 30/45 min, sábado cheio.
- **Jornada:** recepção cria reserva → vê agenda por profissional → cliente reserva online → dois barbeiros nunca no mesmo horário consigo mesmo, mas podem atender em paralelo.
- **Alternativas:** Trinks/Booksy (SaaS), planilha.
- **Fricções:** dois clientes para o mesmo barbeiro no mesmo minuto; serviço de 45 min com intervalo de 30.
- **Entidades:** Provider, Service, ServiceProvider, Booking, Occupancy.
- **Regras:** capacidade unitária por profissional; buffers; bloqueio de almoço.
- **Riscos:** reserva criada pela recepção enquanto cliente reserva online.
- **Aceitação:** corrida entre duas reservas do mesmo barbeiro → uma vence; barbeiros diferentes → ambas.
- **Limite MVP:** sem pagamento, comissão ou fidelidade.

### 5. Estúdio criativo com diferentes tipos de atendimento

- **Necessidade:** serviços com durações distintas e buffers diferentes (ex.: reunião 60 min, produção 180 min).
- **Jornada:** cadastra serviços → associa a profissionais específicos → agenda mostra cores/durações.
- **Alternativas:** Cal.com, Acuity.
- **Fricções:** serviço longo bloqueando vários slots; buffer antes e depois; profissional que só atende certos serviços.
- **Entidades:** Service.duration_minutes, buffer_before, buffer_after, ServiceProvider.
- **Regras:** ocupação = [início − buffer_antes, fim + buffer_depois).
- **Riscos:** buffer esquecido no cálculo público.
- **Aceitação:** dois serviços seguidos respeitam o buffer mesmo com slot “bonito”.
- **Limite MVP:** sem recursos físicos (salas/equipamentos) além do profissional.

### 6. Assistência técnica com duração variável

- **Necessidade:** diagnóstico 30 min, reparo 90 min, ou duração estimada ajustável pelo profissional.
- **Jornada:** serviço padrão 60 min → profissional ajusta para 90 após diagnóstico → agenda reflete.
- **Alternativas:** planilha + WhatsApp.
- **Fricções:** duração editada depois da reserva; colisão com o próximo cliente.
- **Entidades:** Service, Booking.end_at, Booking.adjustment_reason.
- **Regras:** ajuste de duração é uma operação auditada que revalida conflito; se conflitar, exige remarcação explícita.
- **Riscos:** esticar atendimento e destruir a próxima reserva.
- **Aceitação:** ajuste que conflita é rejeitado com opções.
- **Limite MVP:** sem ordem de serviço/estoque.

### 7. Pequena equipe com recepcionista

- **Necessidade:** recepção cria/reagenda/cancela, mas não muda serviços, disponibilidade ou papéis.
- **Jornada:** recepcionista entra → busca cliente → cria reserva em nome dele → profissional vê.
- **Alternativas:** Easy!Appointments (papéis de secretária), Calendly Teams.
- **Fricções:** permissão demais (vira admin) ou de menos (não consegue cancelar).
- **Entidades:** User.role, AuditLog, Booking.created_by.
- **Regras:** RBAC por operação; recepção limitada aos próprios recursos da organização; toda ação auditada.
- **Riscos:** IDOR horizontal entre profissionais; recepção alterando configuração.
- **Aceitação:** recepção não acessa settings; não lê reserva de profissional fora do escopo concedido; ação registrada.
- **Limite MVP:** papéis fixos (sem RBAC customizável).

### 8. Cliente reagendando pelo celular

- **Necessidade:** abrir o link do e-mail e mudar o horário sem criar outra reserva.
- **Jornada:** abre link tokenizado → vê reserva atual → escolhe novo horário → confirma → recebe e-mail com novo horário e o antigo liberado.
- **Alternativas:** ligar para a empresa; responder e-mail.
- **Fricções:** link expirado; precisar de cadastro; fuso confuso; tela pequena.
- **Entidades:** BookingToken (hash, escopo, expiração, revogação), Booking, Occupancy.
- **Regras:** token escopado; reagendamento atômico; conflito preserva a reserva original.
- **Riscos:** vazamento de link; enumeração; reuso após cancelamento.
- **Aceitação:** reagendar para horário livre funciona; para horário ocupado retorna erro e mantém a original.
- **Limite MVP:** sem login de cliente; um link por reserva.

### 9. Profissional bloqueando um dia de trabalho

- **Necessidade:** marcar folga/curso e impedir reservas futuras.
- **Jornada:** painel → “bloquear 2026-05-20” com motivo → slots somem → reservas existentes ficam visíveis para decisão manual.
- **Alternativas:** editar plano de trabalho.
- **Fricções:** bloqueio não desmarcar reservas existentes silenciosamente.
- **Entidades:** Block/Exception, Occupancy, AuditLog.
- **Regras:** bloqueio entra na mesma invariante de ocupação; não cancela reserva automaticamente no MVP.
- **Riscos:** cliente com reserva confirmada no dia bloqueado.
- **Aceitação:** nova reserva no dia bloqueado é rejeitada; reserva anterior permanece e aparece sinalizada.
- **Limite MVP:** sem cancelamento em massa.

### 10. Organização com perda de conectividade ou falha de notificações

- **Necessidade:** continuar operando e não perder dados.
- **Jornada:** banco disponível, SMTP fora → reservas continuam sendo criadas → fila cresce → diagnóstico mostra backlog → SMTP volta → worker drena.
- **Alternativas:** nenhuma nativa nos concorrentes pesquisados.
- **Fricções:** confirmação dependente de e-mail; falta de visibilidade da fila.
- **Entidades:** OutboxMessage, WorkerHeartbeat, Diagnostics.
- **Regras:** outbox na mesma transação da reserva; entrega é at-least-once; sem promessa de exactly-once por SMTP.
- **Riscos:** duplicidade de e-mail; fila esquecida; perda de reserva se o banco cair.
- **Aceitação:** SMTP indisponível não altera o estado da reserva; após recuperação, mensagens são enviadas uma vez pelo worker; duplicatas são deduplicadas.
- **Limite MVP:** sem alta disponibilidade do banco; backup/restore documentado.

## Priorização de discovery

- Fortes para o MVP: 1, 2, 4, 5, 7, 8, 9, 10.
- P1: 3 (recorrência), 6 (ajuste de duração pode entrar como operação administrativa simples no MVP).
- Fora: necessidades clínicas, multi-tenant, marketplace.
