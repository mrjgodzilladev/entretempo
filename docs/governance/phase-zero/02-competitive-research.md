# 02 — Pesquisa competitiva (G1)

Método: leitura de documentação oficial, repositórios, issues públicas, notas de versão e relatos de usuários em fóruns/comunidades. Fatos observados em 2026-12-22. Onde não houve verificação primária, está marcado **NÃO VERIFICADO**.

## Panorama 2026

O mercado se divide em quatro grupos:

1. **SaaS de agendamento** (Calendly, Cal.com comercial, Microsoft Bookings, Google Appointment Schedules).
2. **Open source auto-hospedado de agenda** (Easy!Appointments, Cal.diy, Nextcloud Calendar).
3. **Suítes/ERPs com módulo de agendamento** (Odoo e outros — **NÃO VERIFICADO** nesta fase).
4. **Ferramentas adjacentes de coordenação** (Rallly e enquetes de horário — não são página de reserva).

O espaço mais carente que emerge das fontes: **auto-hospedagem simples + equipe pequena de verdade (múltiplos profissionais, recepção, serviços com buffers) + correção temporal e transacional explícita**.

## Fichas

### Easy!Appointments

- Licença **GPL-3.0**; PHP 8.2+ com MySQL 8 e Apache/Nginx; imagem Docker oficial.
- Repositório: 4.564 estrelas, 182 issues abertas, última versão **1.6.1 em 2026-10-19**.
- Recursos: serviços, profissionais, planos de trabalho, exceções, campos personalizados, sincronização bidirecional com Google Calendar.
- Notas da 1.6 (alpha): checagem de disponibilidade em tempo real no calendário para evitar double booking; correção de `Cannot modify appointment if provider changes time zone` (#1789); exceções de plano de trabalho em lote.
- Issues relevantes: #961 (dia errado quando o fuso difere em -1 dia), #1685 (campo de fuso sempre visível), #1043 (eventos de indisponibilidade não bloqueiam serviços com múltiplos atendentes), #1654 (erro de SMTP ao enviar confirmação).

### Calendly (SaaS)

- Freemium por assento. Preços de terceiros em 2026: US$ 0 / ~US$ 10 (Standard) / ~US$ 16 (Teams) por assento/mês; o valor oficial deve ser conferido no site antes de citar.
- Relatos públicos de: double booking por confusão “free/busy” em calendários conectados; fuso horário incorreto após mudança de horário; incidente de British Columbia com UTC−7 permanente (início em 2026-11-01), reconhecido por suporte e corrigido depois; erros de fuso em e-mails de confirmação; queixas de app móvel.
- Natureza: relatos individuais e threads comunitárias; não são auditoria. O incidente de BC foi reconhecido por funcionários da empresa na thread.

### Cal.com e Cal.diy

- **Cal.com** é o produto comercial (SaaS); desde **abril de 2026** o código do produto comercial passou a fechado (blog oficial `cal.com/blog/cal-com-goes-closed-source-why`; detalhes técnicos em `cal-diy-open-source-to-closed-source`, publicado em 2026-04-15).
- **Cal.diy** é a edição comunitária open source do próprio Cal.com, licenciada **MIT** (mudança de AGPL-3.0 para MIT), com código comercial/enterprise removido. 51.041 estrelas no GitHub em 2026-12-22.
- A documentação do Cal.diy declara ausência de **Teams** e **Organizations** na edição comunitária.
- Auto-hospedagem via Docker Compose com Postgres local; API v2 exige Redis e variáveis adicionais.
- Issues públicas: #27250 “Docker setup completely broken (?)”; #28712 (loop OAuth por `NEXT_PUBLIC_WEBAPP_URL` embutido em build time; imagem pública compilada para localhost); #25340 (setup travado no primeiro usuário).
- A 51k estrelas é um ativo competitivo enorme; a fricção está na operação e no escopo da edição comunitária.

### Nextcloud Calendar

- AGPL-3.0; agendamento disponível desde Calendar v3, com duração, incremento, buffers, antecedência mínima, máximo de vagas por dia e janela de reserva.
- Página de reserva com nome/e-mail do cliente; confirmação por e-mail obrigatória antes de aceitar a reserva.
- Limitação documentada: **um horário ainda não confirmado continua aparecendo como reservável**; se outro confirmar antes, o sistema detecta o conflito e oferece novo horário.
- A reserva é por usuário do Nextcloud; não há roteamento de equipe (**NÃO VERIFICADO** em detalhe; o manual descreve o fluxo do organizador individual). Exige uma instância Nextcloud inteira.

### Booked Scheduler

- A versão open source foi descontinuada pela empresa; o repositório público ficou congelado (último push em 2021). Hoje o produto é vendido como hosted/on-prem. Exemplo de como o modelo de negócio pode abandonar a comunidade.

### Rallly (adjacente)

- Enquetes de disponibilidade para grupos, não página de reserva com confirmação. Útil como alternativa em jornadas de coordenação, não como concorrente direto do motor de reservas.

## Matriz comparativa

| Produto | Modelo/licença | Instalação | Equipe multi-profissional | Motor de disponibilidade | Reserva pública | Notificações | Privacidade | Fricção principal documentada |
|---|---|---|---|---|---|---|---|---|
| Easy!Appointments | GPL-3.0, auto-hospedado | PHP+MySQL+Docker | Sim (providers/services) | Planos semanais + exceções | Sim | E-mail (SMTP) | Alta (dados próprios) | Fuso horário e casos de conflito; manutenção LAMP |
| Cal.diy | MIT, auto-hospedado | Docker Compose + Redis (API v2) | **Não** (Teams/Orgs removidos) | Sim, complexo | Sim | E-mail/calendário | Alta | Build-time URL, setup Docker, escopo reduzido da edição |
| Cal.com | Comercial, closed source (desde 2026-04) | SaaS/enterprise | Sim | Sim | Sim | Sim | Depende do provedor | Licenciamento/privacidade no SaaS |
| Calendly | SaaS freemium | SaaS | Sim (por assento) | Sim | Sim | Sim | Depende do provedor | Fuso/DST, double booking por free/busy, preço por assento |
| Nextcloud Calendar | AGPL-3.0 | Requer Nextcloud | Por usuário | Sim, por usuário | Sim | E-mail | Alta | Slot não confirmado continua reservável; peso do Nextcloud |
| Booked Scheduler | OSS descontinuado | LAMP legado | Sim | Sim | Sim | E-mail | Alta | Projeto OSS abandonado |

## Oportunidades de diferenciação sustentáveis

1. **Reserva transacional de verdade**: constraint de exclusão no banco + serialização por profissional; conflito nunca aceito, mesmo com disponibilidade desatualizada na tela. (Nenhum concorrente pesquisado documenta isso publicamente.)
2. **Modelo temporal explícito**: instante + fuso IANA + política para gap/fold de DST testada e documentada.
3. **Operação honesta**: painel de diagnóstico (banco, worker, fila de e-mail), backup/restore documentado, logs sem PII.
4. **Equipe pequena sem multi-tenancy**: uma organização por instalação, múltiplos profissionais, recepção — sem a complexidade de um SaaS.
5. **Instalação leve**: alvo de um único serviço + PostgreSQL (sem Redis obrigatório), via Docker Compose.

## O que não foi verificado

- Preços oficiais atualizados de Calendly, Cal.com e Easy!Appointments.
- Acessibilidade e comportamento móvel dos concorrentes (nenhum teste manual ou automatizado).
- Qualidade do suporte comercial de cada produto.
- Situação do Odoo Appointments e de outros ERPs.
