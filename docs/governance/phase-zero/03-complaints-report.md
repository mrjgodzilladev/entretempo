# 03 — Relatório de reclamações (G1)

Classificação de confiança:

- **CONFIRMADO**: documentação oficial, issue reproduzível ou reconhecimento de mantenedor/empresa.
- **HISTÓRICO CORRIGIDO**: havia bug e há nota de correção.
- **LIMITAÇÃO DOCUMENTADA**: comportamento por desenho.
- **RELATO INDIVIDUAL**: thread/review de usuário, não auditado.
- **HIPÓTESE**: inferência nossa a validar.

## 1. Instalação e manutenção

| Achado | Classe | Fonte |
|---|---|---|
| Cal.com/Cal.diy: imagem Docker pública compilada com `localhost:3000`; domínio próprio exige rebuild com `NEXT_PUBLIC_WEBAPP_URL` em build time | CONFIRMADO | issue #28712 e docs Docker |
| Cal.diy: “Docker setup completely broken (?)”, setup travado no primeiro usuário | CONFIRMADO (issue aberta) | #27250, #25340 |
| Easy!Appointments exige stack LAMP (PHP 8.2+, MySQL, Apache/Nginx) | LIMITAÇÃO DOCUMENTADA | documentação oficial |
| Nextcloud: agendar exige instância Nextcloud completa | LIMITAÇÃO DOCUMENTADA | manual Nextcloud |
| Booked Scheduler abandonou o OSS | CONFIRMADO | anúncio oficial da empresa |

**Implicação de produto:** instalação simples e diagnósticos são diferencial, não detalhe.

## 2. Reservas conflitantes / double booking

| Achado | Classe | Fonte |
|---|---|---|
| Easy!Appointments só ganhou checagem de disponibilidade em tempo real no calendário na 1.6 (alpha) | HISTÓRICO CORRIGIDO (alpha) | notas 1.6 |
| Calendly: cliente reservou em cima de evento marcado como “free” no Google Calendar; suporte explica que eventos “free” são ignorados por design | LIMITAÇÃO DOCUMENTADA + RELATO | comunidade Calendly |
| Nextcloud: slot pendente de confirmação por e-mail continua reservável até alguém confirmar primeiro | LIMITAÇÃO DOCUMENTADA | manual Nextcloud |
| Calendly: relatos de horários duplicados após transição de fuso | RELATO INDIVIDUAL | comunidade/reviews |

**Implicação:** disponibilidade exibida é apenas informativa; a decisão precisa ser transacional no commit.

## 3. Disponibilidade e regras

- Easy!Appointments #1043: eventos de indisponibilidade não bloqueiam serviços com múltiplos atendentes (CONFIRMADO, issue).
- Nextcloud: sem roteamento de equipe; reserva por usuário (LIMITAÇÃO DOCUMENTADA).
- Cal.diy: sem Teams/Organizations (LIMITAÇÃO DOCUMENTADA).
- Buffers existem em Easy!Appointments/Nextcloud, mas a composição buffer + conflito raramente é explicitada (HIPÓTESE).

## 4. Fuso horário e horário de verão

| Achado | Classe | Fonte |
|---|---|---|
| Easy!Appointments #961: dia errado selecionado quando fuso difere em -1 dia | CONFIRMADO (issue) |
| Easy!Appointments #1789: não era possível editar reserva se o profissional mudasse de fuso; corrigido na 1.6 | HISTÓRICO CORRIGIDO |
| Easy!Appointments #1685: campo de fuso sempre visível na reserva | CONFIRMADO (issue/enhancement) |
| Calendly: British Columbia adotou UTC−7 permanente; reservas após 2026-11-01 apareciam 1h erradas no Google Calendar; suporte reconheceu e só depois liberou o fuso “Vancouver” | CONFIRMADO pela thread oficial da comunidade |
| Calendly: usuários relatam erros de fuso após mudança de horário e em confirmações | RELATO INDIVIDUAL |
| Microsoft Bookings: evento aparece 1h depois no Apple/iCloud Calendar em relato de usuário | RELATO INDIVIDUAL |

**Evidência própria complementar:** as implementações de fuso de PostgreSQL, Go e Python divergem silenciosamente para horários inexistentes/ambíguos (ver `18-experiment-evidence.md`). Isso é uma classe de bug, não um incidente isolado.

## 5. Cancelamento e reagendamento

- Easy!Appointments usa link do cliente para a reserva; reagendar pode ser bloqueado por regras de fuso (#1789) (CONFIRMADO).
- Nextcloud: cancelamento pelo cliente depende do organizador (LIMITAÇÃO DOCUMENTADA).
- Calendly/Cal.com oferecem links de cancelamento/reagendamento; relatos de links expirados ou pouco claros são individuais (NÃO VERIFICADO em profundidade).
- **HIPÓTESE:** reagendamento não atômico pode deixar a reserva antiga cancelada mesmo quando o novo horário falha. É um risco de desenho a prevenir, não um bug observado.

## 6. Falhas de e-mail

- Easy!Appointments #1654: “Could not connect to SMTP host” impede confirmação (CONFIRMADO).
- Cal.diy/Cal.com: configuração de SMTP é uma fonte recorrente de problemas de setup (CONFIRMADO em docs e issues).
- **Implicação:** a reserva não pode depender do SMTP. Outbox transacional + retentativa é requisito.

## 7. Sincronização de calendários

- Easy!Appointments: sync bidirecional com Google Calendar, mas um único calendário por conta; eventos recorrentes são sincronizados mas não criados/gerenciados pelo Easy! (LIMITAÇÃO DOCUMENTADA).
- Calendly: sync depende de free/busy e da configuração correta do calendário conectado (LIMITAÇÃO + RELATOS).
- CalDAV existe em Easy!Appointments (nota de melhoria de compatibilidade #1840 na 1.6) (CONFIRMADO).

## 8. Permissões

- Cal.diy community sem Teams/Organizations (LIMITAÇÃO).
- Nextcloud: permissões herdadas do Nextcloud, não específicas de agendamento (LIMITAÇÃO).
- Easy!Appointments: papéis de admin/profissional/secretária no backend; limites de cliente por profissional apareceram em correções da 1.6 (CONFIRMADO pelas notas).
- **HIPÓTESE:** IDOR em endpoints de reserva é um risco comum em aplicações de agendamento; não foi testado em nenhum concorrente.

## 9. Dispositivos móveis

- Reviews de app Calendly citam problemas de fuso e dificuldade de suporte no celular (RELATO INDIVIDUAL).
- Página pública móvel é ponto crítico: a maioria dos clientes finais reserva pelo celular (HIPÓTESE não medida).
- Nenhum teste de responsividade nos concorrentes foi executado nesta fase.

## 10. Acessibilidade

- Nenhuma auditoria dos concorrentes foi executada. Não há base para afirmar conformidade WCAG de nenhum produto desta pesquisa (NÃO VERIFICADO).

## 11. Personalização

- Easy!Appointments: campos personalizados e tema; a 1.6 melhorou detalhes de backend (CONFIRMADO).
- Nextcloud: limitado ao que o app Calendar expõe (LIMITAÇÃO).
- Cal.diy: altamente customizável, mas exige conhecimento de Next.js/Prisma/Redis (HIPÓTESE baseada na stack).

## 12. Privacidade de dados

- Auto-hospedados (Easy!, Cal.diy, Nextcloud) mantêm os dados no servidor do operador.
- SaaS (Calendly, Cal.com) dependem de política do provedor; nenhuma auditoria de privacidade foi feita.
- Nenhum produto pesquisado documenta claramente minimização/retenção de dados de clientes na própria UI de agendamento (NÃO VERIFICADO).

## Conclusões acionáveis

1. O motor de reservas deve ser o centro do produto, não o formulário.
2. Fuso/DST precisa de política explícita e testes de propriedade, não confiança na biblioteca.
3. E-mail precisa ser assíncrono com fila persistente.
4. Diagnóstico operacional e backup são diferenciais de confiança.
5. Equipe pequena sem multi-tenancy é espaço real deixado por Cal.diy (sem Teams) e Nextcloud (por usuário).
