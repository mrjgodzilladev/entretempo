# 10 — Mercado, Concorrentes e Posicionamento (G7, Frente J)

**Data de consulta**: 2026-12-22. Fontes primárias consultadas nesta rodada:
páginas oficiais de preços de Calendly e Cal.com. O restante vem de
`phase-zero/02-competitive-research.md` (mesma data) e está marcado quando não
verificado. Preços mudam; nenhum número abaixo deve ser citado sem a data.

## 1. Panorama

Quatro grupos:

1. **SaaS de agenda**: Calendly, Cal.com comercial, Microsoft Bookings, Google Appointment Schedules.
2. **Open source auto-hospedável**: Easy!Appointments, Cal.diy, Nextcloud Calendar.
3. **Suítes/ERPs com módulo de agenda**: Odoo e similares (não verificado).
4. **Ferramentas adjacentes**: Rallly (enquete de horários), não é página de reserva.

## 2. Fichas

### Calendly (SaaS)
- **Fonte**: https://calendly.com/pricing · consultado em 2026-12-22.
- **Preço oficial no dia**: Free (1 tipo de evento, 1 calendário); Standard **US$ 10/assento/mês** (anual); Teams **US$ 16/assento/mês** (anual); Enterprise a partir de **US$ 15 mil/ano**, mínimo 50 assentos.
- **Público**: indivíduos a empresas; foco em reuniões.
- **Fluxo**: link de evento, disponibilidade, confirmação, integrações com calendários e CRMs.
- **Cancelamento/reagendamento**: links de gestão; política de cancelamento configurável (planos pagos).
- **Privacidade**: SaaS do provedor; depende de configuração e contrato.
- **Acessibilidade**: não auditada aqui; NÃO VERIFICADO.
- **Limitações conhecidas**: foco em reunião, não em operação de estabelecimento com serviços, buffers e recepção; preço por assento.

### Cal.com comercial
- **Fonte**: https://cal.com/pricing · consultado em 2026-12-22.
- **Preço oficial no dia**: Individuals grátis; Teams **US$ 12/usuário/mês** (anual; US$ 16 mensal); Organizations **US$ 28/usuário/mês** (anual; US$ 37 mensal); Enterprise sob consulta.
- **Recursos**: buffers, antecedência mínima, intervalos, limites de frequência, cancelamento/reagendamento, equipes, round-robin, SSO em Organizations, hospedagem EU/US.
- **Público**: de indivíduo a organização; agenda genérica e API.
- **Privacidade**: SaaS ou self-host pago/enterprise; depende do plano.

### Cal.diy (open source, MIT)
- Edição comunitária derivada do Cal.com; **MIT**; ~51 mil estrelas no GitHub em 2026-12-22 (fonte secundária: phase-zero com link do repositório).
- Documentação declara **sem Teams e sem Organizations** na edição comunitária.
- Auto-hospedagem via Docker Compose + PostgreSQL; API v2 exige Redis e variáveis adicionais.
- Fricção relatada em issues públicas: setup Docker, URL embutida em build time, primeiro usuário travado.
- **É o concorrente mais forte**: enorme base, MIT, agenda madura.

### Easy!Appointments (GPL-3.0)
- PHP/MySQL; imagem Docker; serviços, profissionais, planos de trabalho, exceções, campos personalizados, sync Google Calendar.
- Issues de fuso horário e bloqueios com múltiplos atendentes (phase-zero, 2026-12-22).
- Preço: software gratuito; hospedagem por conta.

### Nextcloud Calendar (AGPL-3.0)
- Agendamento dentro de uma instância Nextcloud inteira; foco em organizador individual.
- Limitação documentada: horário ainda não confirmado continua aparecendo como reservável.
- Público: quem já opera Nextcloud.

### Fresha, Booksy, Acuity, SimplyBook.me, Setmore e ferramentas brasileiras
- **NÃO PESQUISADOS em profundidade nesta rodada.** A Phase Zero também não os detalhou. Não são apresentados preços, limites ou funcionalidades sem fonte primária consultada.
- Conhecidos apenas como categorias: beleza/bem-estar (Fresha, Booksy), agendamento genérico (Acuity, SimplyBook, Setmore) e suítes brasileiras de agendamento/comandas. Qualquer comparação exige nova consulta às páginas oficiais.

### Booked Scheduler
- OSS descontinuado pela empresa; repositório congelado desde ~2021. Exemplo de abandono comunitário.

## 3. Matriz resumida (somente o que foi verificado)

| Produto | Modelo | Auto-hospedável | Equipe multi-profissional | Reserva pública | Fricção documentada |
|---|---|---|---|---|---|
| Calendly | SaaS freemium por assento | não | sim (pago) | sim | preço por assento; foco em reunião |
| Cal.com | SaaS + enterprise | conforme plano | sim | sim | dependência de SaaS/plano |
| Cal.diy | MIT | **sim** | **não** (Teams removido) | sim | setup Docker/Redis, escopo reduzido |
| Easy!Appointments | GPL-3.0 | sim | sim | sim | fuso, manutenção LAMP |
| Nextcloud Calendar | AGPL-3.0 | sim (Nextcloud) | por usuário | sim | slot não confirmado; peso da plataforma |
| Fresha/Booksy/Acuity/SimplyBook/Setmore | não verificado | não verificado | não verificado | não verificado | não verificado |

## 4. Segmentos potenciais (hipóteses, não priorizados)

Barbearias · salões · profissionais autônomos · pequenos prestadores de serviço ·
professores particulares · consultorias · oficinas · estabelecimentos com
reserva por horário.

Não se presume que o MVP deva atender todos. Os que mais se beneficiam de
buffers, múltiplos profissionais e recepção são salões/barbearias/consultórios
pequenos; autônomos se beneficiam da simplicidade; consultorias, da
auto-hospedagem e do fuso explícito.

## 5. Hipóteses de posicionamento

**H1 — Simplicidade radical para autônomos.** "Sua agenda em uma página, sem
conta para o cliente." Valor em poucos passos e operação mínima. Risco: Cal.com
free e Calendly free já são simples e cheios de integrações.

**H2 — Controle operacional para pequenas equipes.** "Agenda de verdade para
quem atende: vários profissionais, recepção, serviços com duração e buffers,
sem conflito." Valor em regras de disponibilidade, bloqueios, agenda diária e
correção transacional. Risco: Cal.com Teams faz muito; precisa ser sentido
como mais simples de operar.

**H3 — Auto-hospedagem e soberania de dados.** "Seus dados no seu PostgreSQL,
com backup restaurável." Valor em privacidade operacional, sem SaaS, sem Redis
obrigatório. Risco: mercado pode não valorizar; exige operador técnico.

**H4 (secundária) — Correção temporal explícita.** Instante absoluto + IANA +
política de DST documentada. É um diferencial técnico observável, mas
dificilmente é motivo de compra sozinho.

Avaliação preliminar: o valor defensável parece ser **H2 + H3**, com H1 como
porta de entrada. Nenhuma delas foi validada com pessoas; são hipóteses.

## 6. O que não foi verificado

- Preços de Fresha, Booksy, Acuity, SimplyBook, Setmore e brasileiras.
- Acessibilidade, mobile e suporte dos concorrentes.
- Métricas de adoção, faturamento, demanda ou disposição a pagar: **não inventadas**.
- Entrevistas com usuários (protocolo existe; nenhuma foi feita).

## 7. Conclusão

O espaço crível não é "mais um Calendly": é operação de pequena equipe,
auto-hospedada, com correção de reserva e temporalidade explícitas. A evidência
de mercado é insuficiente para afirmar product-market fit; o posicionamento
permanece **hipótese** até pesquisa humana.
