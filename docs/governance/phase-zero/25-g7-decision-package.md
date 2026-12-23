# 25 — Pacote de decisão humana do Gate G7

**Projeto**: AppointmentHub (codinome provisório)
**Fase**: G7 — revisão humana obrigatória
**Data**: 2026-12-22
**Documentos-base lidos**: `24-master-report.md`; `ADR-0001` a `ADR-0008`; `04-naming-report.md`; `13-concurrency-spec.md`; `14-temporal-spec.md`; `18-experiment-evidence.md`; `22-risk-register.md`.

> **Aviso sobre V1–V4**: as lentes V1 (produto/mercado), V2 (UX/design), V3 (engenharia) e V4 (adversarial) são simulações internas feitas por mim. Não são membros reais de conselho, não votaram e não endossam nada. Onde escrevo “V1”, leia-se “parecer simulado sob a lente de produto/mercado”.

---

## 0. Sumário executivo

| # | Decisão | Recomendação preliminar | Bloqueia M1? | Ressalva principal |
|---|---|---|---|---|
| D1 | Nome definitivo | **Entretempo** (shortlist: Entretempo, Hoursmith, Agendário) | Não para M1 local; **sim** para lançamento | exige busca de marca e registro de domínio |
| D2 | Licença | **Apache-2.0** (AGPL-3.0 se o negócio for SaaS próprio; MIT se adoção máxima) | **Sim** | intenção comercial do proprietário |
| D3 | Stack | **A: Go + PostgreSQL + Svelte/TS** (C se tempo até MVP dominar) | **Sim** | familiaridade da equipe |
| D4 | Escopo P0 | **Homologar com cortes**: lembrete, UI de recepção e visualizador de auditoria → P1 | Parcial (M2+) | evita inchaço do MVP |
| D5 | Recepção no MVP | **Papel P0**; tela dedicada P1 | **Sim** (modelo de autorização) | matriz de permissões |
| D6 | Política de cancelamento | Configurável por organização, **default 24 h**; 1 reagendamento; link 30 dias | Não | texto legal e comunicação |
| D7 | Idioma inicial | **PT-BR no MVP**, i18n desde o início, **EN na P1** | **Sim** (arquitetura i18n) | público-alvo |
| D8 | Direção visual | **Sinal** como base; **Papel & Tinta** na camada pública; protótipo antes de fechar | Não (M3) | teste com 5 pessoas |
| D9 | Retenção/anonimização | Configurável; default **24 meses** para PII inativa; auditoria 24 m; outbox 30 d | Não | parecer jurídico LGPD |
| D10 | Direção de produto | **B (pequena equipe)** com A como cunha; D futura; C adiada | Não | validação com usuários |

**Classificação mantida: GO CONDICIONAL.** Nenhuma decisão está homologada; M1 não foi iniciado.

---

## 1. Método, evidências e limitações dos benchmarks

### 1.1 O que foi lido e usado

- Fatos competitivos: documentação oficial, repositórios e issues públicas (2026-12-22).
- Fatos experimentais: PostgreSQL 18.7 descartável via Podman rootless, logs em `evidence/logs/`.
- Simulações: personas e lentes V1–V4, marcadas como simulação.
- Nenhum dado de usuário real, cliente real ou produção.

### 1.2 O que foi medido

| Medida | Como | Onde |
|---|---|---|
| Deadlocks | contador do log do servidor PostgreSQL (`deadlock detected`) | `races.log`, `races-extra.log` |
| Transações falhas/aceitas | saída do `pgbench` + tabela `poc.results` | idem |
| Latência média | `pgbench` (média, incluindo falhas quando houve) | idem |
| Sobreposição ativa | self-join em `occupancy` | idem |
| Tempo de consulta de leitura | `EXPLAIN (ANALYZE, BUFFERS)` | `06-read-load.log` |
| Integridade de backup | contagem + md5 agregado | `backup-restore.log` |

### 1.3 O que não foi medido

- **Percentis de latência (p50/p95/p99)**: não foram configurados nem calculados. O `pgbench` reporta média; não houve coleta de log por transação para percentis. Portanto, **não há dados de cauda** além do caso patológico observado.
- Latência de cauda real: as execuções ingênuas com deadlock chegaram a ~97 s de média (incluindo falhas), o que indica cauda grave, mas **não é um p95/p99**.
- Throughput HTTP, tempo de renderização, TTFB, LCP.
- Memória, CPU, I/O por operação.
- Múltiplas repetições com intervalos de confiança; cada configuração foi executada uma vez.
- Carga com 1 milhão de linhas, réplica, failover, disco lento, latência de rede.
- Acessibilidade, mobile, navegador, SMTP real.

### 1.4 Limitações metodológicas específicas

1. **Nível de banco**: funções PL/pgSQL simulam a seção crítica da aplicação; não há HTTP, pool, middleware, autorização real nem serialização de aplicação.
2. **Uma máquina, 16 CPUs, container**: não representa produção; o overhead do Podman e do `pgbench` pode influenciar.
3. **Deadlocks não determinísticos**: a mesma corrida pode ser limpa ou patológica entre execuções. Por isso a conclusão não é “a constraint é lenta”, e sim “a constraint sozinha é imprevisível sob contenção”.
4. **Média engana**: nas execuções com deadlock, a média inclui transações abortadas; ela mede sofrimento, não capacidade.
5. **Uma execução por configuração**: sem aquecimento controlado, sem repetição, sem variância.
6. **Carga de leitura**: 73.000 ocupações, uma consulta de um dia, execução única (0,393 ms). Não é throughput nem p95.
7. **Comparação de stacks**: não houve benchmark de frameworks; a tabela do ADR-0003 é qualitativa.
8. **Tzdata**: depende da base do sistema/container; pode mudar.

### 1.5 Como melhorar antes de um parecer de capacidade

- Coletar log por transação (`pgbench -l`) e calcular p50/p95/p99.
- Repetir cada configuração N vezes e reportar mediana e dispersão.
- Testar via HTTP com gerador de carga (k6/wrk) e aplicação real.
- Injetar latência de rede e disco lento.
- Dataset de produção sintético (1M+) e consultas reais.
- Medir memória/CPU e tempo de cada consulta.

---

## 2. Decisões D1–D10

### D1 — Nome definitivo

**Questão.** Qual nome usar no repositório, domínio, imagem Docker, pacotes, e-mails e documentação?

**Opções.** A shortlist completa avaliada em 2026-12-22 (10 nomes). `AppointmentHub` fica apenas como codinome.

| Nome | Sentido | GitHub (repos) | npm | PyPI | `.com` | `.dev` | `.io` | `.app` |
|---|---|---:|---|---|---|---|---|---|
| **Entretempo** | o tempo entre; intervalo | 5 | livre | livre | em uso | sem A | sem A | em uso |
| **Hoursmith** | artesão das horas | sem resultado na consulta | livre | livre | em uso | sem A | em uso | em uso |
| **Agendário** | agenda + diário | 16 | livre | livre | em uso | sem A | sem A | em uso |
| Compasso | ritmo, medida | 824 | em uso | livre | em uso | sem A | em uso | em uso |
| Fresta | janela, abertura | 59 | livre | em uso | em uso | em uso | em uso | sem A |
| Cadência | ritmo | 153 | livre | livre | em uso | em uso | em uso | sem A |
| Kairós | momento oportuno | 8.061 | em uso | em uso | em uso | em uso | em uso | em uso |
| Tessitura | tecido, estrutura | 64 | em uso | em uso | em uso | em uso | em uso | em uso |
| Concerto | acordo, harmonia | 870 | em uso | em uso | em uso | sem A | desconhecido | em uso |
| Bússola | direção | 793 | livre | em uso | em uso | em uso | em uso | em uso |

**Vantagens e desvantagens.**

- *Entretempo*: conceito alinhado (intervalo entre compromissos), baixa colisão em GitHub/npm/PyPI, pronunciável em PT; em inglês pode soar estranho e `.com` está em uso.
- *Hoursmith*: muito distintivo, inglês claro, npm/PyPI livres; pouco óbvio em PT e pode soar “artesanal”.
- *Agendário*: direto e memorável; exige fallback ASCII e `.com` em uso.
- Nomes de Tier B/C têm colisão alta em alguma dimensão.

**Evidências da pesquisa.** `appointmenthub.com` pertence à Appointment Hub, LLC (Frisco/TX), plataforma de agendamento de visitas comerciais para consultórios; há 10 repositórios “appointmenthub” no GitHub. Nenhum whois/registrador foi consultado; ausência de registro A não é disponibilidade. Nenhuma busca de marca foi feita.

**Resultados das simulações.** Não há simulação quantitativa de naming; as lentes V1–V4 avaliam qualitativamente.

**Consequências técnicas e operacionais.** O nome entra em: módulo Go (`module <host>/<nome>`), pacotes npm, imagem Docker, domínio de e-mail, links públicos, chaves de configuração, documentação. Trocar depois do lançamento é caro; trocar antes de M3 é barato. Nomes com acento exigem fallback ASCII em URLs e identificadores.

**Recomendação fundamentada.** **Entretempo** como primeira opção, **Hoursmith** como alternativa se o público inicial for internacional, **Agendário** como terceira. Não comprar domínio nem registrar marca antes da busca.

**Pareceres V1–V4.**
- V1 (produto/mercado): favorável a Entretempo/Hoursmith; naming é bloqueio de lançamento.
- V2 (UX/design): Entretempo é curto e memorável; validar pronúncia em inglês.
- V3 (engenharia): qualquer um serve; usar ASCII e evitar conflito com pacotes existentes.
- V4 (adversarial): não afirmar disponibilidade; risco de marca só se resolve com busca jurídica.

**Condições impeditivas/ressalvas.** Busca INPI/USPTO/EUIPO; consulta a registrador; handles sociais; parecer jurídico. Sem isso, **nenhum nome é declarado utilizável**.

---

### D2 — Licença

**Questão.** Sob qual licença o projeto será publicado?

**Opções.** MIT, Apache-2.0, AGPL-3.0 (e GPL-3.0/MPL-2.0 como alternativas).

| Dimensão | MIT | Apache-2.0 | AGPL-3.0 |
|---|---|---|---|
| Adoção/contribuição | máxima | alta | menor |
| Concessão de patentes | não explícita | **sim** | sim |
| Cláusula de marca | não | **sim (não concede marca)** | não |
| Copyleft | não | não | **forte, inclui uso em rede** |
| Proteção contra SaaS fechado | nenhuma | nenhuma | **alta** |
| Compatibilidade/ecosystem | alta | alta | exige cuidado com código proprietário |
| Simplicidade para contribuidores | **alta** | média | média/baixa |
| Modelo comercial | qualquer | qualquer | SaaS próprio protegido; parceiros podem rejeitar |

**Vantagens e desvantagens.**

- *MIT*: adoção máxima, simples; permite que um concorrente feche o produto; sem cláusula de patentes.
- *Apache-2.0*: permissiva com proteção patentária, cláusula de marca e NOTICE; ainda permite fork fechado; mais formal.
- *AGPL-3.0*: protege um SaaS próprio contra concorrente fechado; espanta integrações corporativas e dificulta adoção por empresas.
- *GPL-3.0*: copyleft clássico; não cobre uso em rede.
- *MPL-2.0*: copyleft por arquivo; alternativa intermediária não aprofundada.

**Evidências da pesquisa.** Easy!Appointments é GPL-3.0; Nextcloud Calendar é AGPL-3.0; Cal.diy é MIT. Não há evidência de que uma licença específica determine adoção; é uma troca de incentivos.

**Resultados das simulações.** V1 (mercado) prefere permissiva para adoção; V4 (adversarial) prefere AGPL para proteger o negócio; V3 quer clareza de patentes; V2 é indiferente.

**Consequências técnicas e operacionais.** Licença deve constar antes de qualquer código. Dependências precisam ser compatíveis (auditar antes de fixar). Se o proprietário quiser dual licensing, precisa de CLA ou deter o copyright das contribuições. Sem parecer jurídico.

**Recomendação fundamentada.** **Apache-2.0** como default: permissiva o suficiente para adoção, com concessão de patentes e cláusula de marca. Escolher **AGPL-3.0** somente se a exploração comercial principal for hospedar o próprio produto e houver decisão firme de bloquear concorrentes fechados. Escolher **MIT** se a prioridade for máxima reutilização e simplicidade.

**Pareceres V1–V4.**
- V1: Apache/MIT maximizam adoção; AGPL limita mercado corporativo.
- V2: sem impacto direto na UX.
- V3: Apache-2.0 reduz risco patentário e é bem compreendida.
- V4: AGPL é o único com proteção de rede; se o modelo for SaaS, é a escolha defensiva.

**Condições impeditivas/ressalvas.** Intenção comercial do proprietário; auditoria de licenças de dependências; revisão jurídica. Não é aconselhamento jurídico.

---

### D3 — Stack de implementação

**Questão.** Implementar em A) Go + PostgreSQL + Svelte/TS, B) Node/TS + PostgreSQL, ou C) Python/Django + PostgreSQL?

| Critério | A: Go + Svelte | B: Node/TS | C: Django |
|---|---|---|---|
| Organização do domínio | ● pacotes explícitos | ◐ convenções | ◐ apps |
| Testar regras de reserva | ● go test + Postgres real | ● Vitest + Postgres | ● pytest + Postgres |
| Desempenho do motor | ● | ◐ | ◐ |
| Manutenção | ◐ duas linguagens | ◐ churn npm | ● ecossistema estável |
| Distribuição | ● binário único | ◐ runtime Node | ◐ Python + worker |
| Segurança pronta | ○ construir | ◐ bibliotecas | ● CSRF/auth/admin |
| Migrações | ◐ ferramenta | ◐ Drizzle/Prisma | ● nativas |
| Bibliotecas de tempo | ◐ tzdata | ◐ ICU/Temporal | ● zoneinfo |
| Autenticação | ○ | ◐ | ● |
| Background | ● goroutine + outbox | ● pg-boss | ◐ worker |
| Complexidade operacional | ● mínima | ◐ média | ◐ média |
| Velocidade até MVP | ◐ | ◐ | ● |

**Vantagens e desvantagens.**

- *A (Go+Svelte)*: binário único, baixa memória, SQL explícito, concorrência nativa, ótimo para o motor; mais trabalho para auth/CRUD e duas linguagens.
- *B (Node/TS)*: uma linguagem, SvelteKit produtivo, ecossistema enorme, `pg-boss` no Postgres; runtime maior, mais dependências, menor estabilidade a longo prazo.
- *C (Django)*: admin/auth/migrações/i18n prontos, MVP mais rápido, ótimo suporte temporal; distribuição Python, worker separado, UX rica exige templates/HTMX ou SPA separada.

**Evidências da pesquisa.** Nenhum benchmark de framework foi executado. A POC usou SQL puro, que é neutro em relação à stack. As fricções dos concorrentes (Cal.diy/Node, Easy!/PHP) sugerem que simplicidade operacional importa, mas não provam superioridade de linguagem.

**Resultados das simulações.** V1 quer velocidade de validação; V2 quer Svelte; V3 quer testabilidade e SQL explícito; V4 quer menos dependências e superfície de ataque.

**Consequências técnicas e operacionais.** A escolhida define estrutura, CI, runtime, imagem, testes e tempo até o primeiro release. A escolha é reversível no domínio, mas cara.

**Recomendação fundamentada.** **A** se “instalação simples + motor correto” é a identidade do produto (é o que o material indica). **C** se o proprietário priorizar tempo até um MVP completo. **B** se a equipe for full-stack TypeScript. Em todas: PostgreSQL único, outbox no banco, sem Redis obrigatório.

**Pareceres V1–V4.**
- V1: escolher a que chega antes a usuários; C acelera.
- V2: Svelte (A ou B) entrega melhor UX.
- V3: A tem melhor história de distribuição e concorrência; C tem melhor história de produtividade.
- V4: A reduz dependências de runtime; C reduz código de segurança escrito à mão.

**Condições impeditivas/ressalvas.** O proprietário precisa informar familiaridade da equipe. Sem isso, a recomendação é condicional.

---

### D4 — Escopo P0 (lista integral)

**Questão.** Homologar a lista P0 abaixo, cortar itens ou expandir?

**Opções.**
- **A) Homologar como está** (inclui lembrete, tela de recepção e visualizador de auditoria).
- **B) Homologar com cortes** (recomendada): lembrete agendado, tela dedicada de recepção e visualizador de auditoria vão para P1; o papel `reception`, o log de auditoria e a outbox permanecem P0.
- **C) Expandir** (recorrência, ICS, campos personalizados).

**Lista P0 proposta (detalhada).**

| ID | Capacidade | Por que é P0 | Critério de aceite | Depende de |
|---|---|---|---|---|
| ORG-1 | Setup da organização (nome, fuso IANA, locale, remetente, URL pública) | sem isso não há produto | wizard em instalação limpa; fuso inválido rejeitado | — |
| ORG-2 | Uma organização por instalação | modelo do produto | constraint/validação; nenhuma noção de tenant | ORG-1 |
| AUTH-1 | Login, logout, sessão revogável | acesso da equipe | cookie HttpOnly/Secure/SameSite; revogação funciona | ORG-1 |
| AUTH-2 | Papéis admin/profissional/recepção | segmento de equipe pequena | matriz de permissões testada | AUTH-1 |
| AUTH-3 | Recuperação de senha por e-mail | operação básica | resposta genérica; link expira | AUTH-1, NTF-1 |
| PRO-1 | CRUD de profissionais (nome, fuso IANA, ativo, serviços) | agenda multi-profissional | fuso obrigatório e validado | ORG-1 |
| PRO-2 | Desativar profissional sem apagar histórico | integridade | reservas antigas permanecem | PRO-1 |
| SVC-1 | CRUD de serviços (duração, buffers, ativo) | ocupação correta | duração > 0; buffers ≥ 0 | ORG-1 |
| SVC-2 | Associação serviço↔profissional | disponibilidade | só serviços habilitados aparecem | PRO-1, SVC-1 |
| AVL-1 | Regras semanais multi-janela | motor | múltiplas janelas por dia | PRO-1 |
| AVL-2 | Pausas/intervalos | caso básico | pausa subtrai disponibilidade | AVL-1 |
| AVL-3 | Exceções, indisponibilidades e feriados | sem isso a agenda mente | ordem de aplicação documentada | AVL-1 |
| AVL-4 | Antecedência mínima/máxima | evita passado e abuso | relógio injetável; teste | AVL-1 |
| AVL-5 | Bloqueios administrativos | operação | entram no mesmo ledger | PRO-1 |
| BKG-1 | Página pública: serviço → profissional → data → horário → dados → confirmação | conversão | mobile, teclado, fuso rotulado | UIX-1 |
| BKG-2 | Criação transacional anti-conflito | diferencial central | E1–E14 da matriz de testes | AVL-*, ADR-0002 |
| BKG-3 | Estados e transições | ciclo de vida | máquina de estados testada | BKG-2 |
| BKG-4 | Cancelamento/reagendamento por token | sem conta de cliente | token escopado/expirado/revogado | BKG-3 |
| BKG-5 | Idempotência de criação | retry móvel | mesma chave = mesma resposta | BKG-2 |
| BKG-6 | Agenda admin diária/semanal por profissional, criação rápida, gestão de conflito | operação diária | conflito mostra alternativas | BKG-2 |
| CST-1 | Cadastro mínimo de cliente | contato | nome + e-mail; telefone opcional | BKG-2 |
| CST-2 | Busca de clientes | recepção | por nome/e-mail | CST-1 |
| NTF-1 | E-mail de confirmação/cancelamento/reagendamento | valor esperado | outbox; nunca bloqueia reserva | BKG-3 |
| NTF-3 | Outbox com retentativas e diagnóstico | confiabilidade | SMTP fora não altera reserva | NTF-1 |
| AUD-1 | Auditoria de transições | confiança/suporte | ator, antes/depois, instante | BKG-3 |
| AUD-2 | Auditoria de ações administrativas sensíveis | responsabilização | log append-only | AUTH-2 |
| OPS-1 | Diagnóstico (banco, migração, worker, fila, versão) | suporte | página mostra estado real | NTF-3 |
| OPS-2 | Backup/restauração documentados e testados | auto-hospedagem | restore com checksum | OPS-3 |
| OPS-3 | Migrações versionadas com rollback | manutenção | up/down testados | — |
| UIX-1 | Página pública responsiva e acessível | conversão | WCAG 2.2 AA alvo; teclado | BKG-1 |
| UIX-2 | Admin: agenda diária/semanal, pesquisa | eficiência | por profissional e geral | BKG-6 |
| UIX-3 | Sem cadastro obrigatório do cliente | redução de atrito | fluxo completa sem conta | BKG-1 |
| SEC-1 | Rate limit público e login | abuso | limites por IP/token/profissional | BKG-1, AUTH-1 |
| SEC-2 | CSRF em operações da equipe | integridade | token validado | AUTH-1 |
| SEC-3 | Tokens de reserva hasheados, escopados, expiráveis, revogáveis | privacidade | testes E04–E08 | BKG-4 |
| SEC-4 | Headers de segurança e CSP | XSS/clickjacking | headers presentes | UIX-1 |
| SEC-5 | Testes negativos de autorização/IDOR | isolamento | E01–E03 | AUTH-2 |
| NFR-1..13 | Invariantes e confiabilidade | qualidade | `17-test-matrix.md` | todas |

**Itens propostos para P1 (corte B).** NTF-2 (lembrete agendado), tela dedicada de recepção (o papel permanece), visualizador de auditoria (o log permanece), branding, EN, TOTP, recorrência, ICS, campos personalizados, lista de espera, fusão de clientes.

**Vantagens e desvantagens.**
- A: escopo completo, mais valor percebido; mais tempo e mais superfície de teste.
- B: menor tempo até um MVP validável; menos risco de escopo; perde lembrete (valor) e conveniência de recepção.
- C: mais valor, muito mais risco.

**Evidências da pesquisa.** Concorrentes falham em conflito, fuso, e-mail e equipe. O POC demonstrou que o núcleo transacional é viável. Não há evidência de que lembretes ou recorrência sejam decisivos para adoção inicial.

**Resultados das simulações.** V1 quer recorrência e lembretes; V2 quer fluxo público curto; V3 quer o motor antes de tudo; V4 quer cortar.

**Consequências técnicas e operacionais.** Cada item P0 exige teste, documentação e manutenção. O corte reduz M2–M4 em semanas de trabalho, mas precisa ser comunicado.

**Recomendação fundamentada.** **B**, homologando o P0 acima com os três cortes. O motor, a segurança e a operação não podem ser cortados; lembretes e conveniências podem.

**Pareceres V1–V4.**
- V1: aceitaria B se a página pública for impecável; resiste a cortar lembrete.
- V2: apoia o corte; menos tela = menos fricção.
- V3: apoia; quer o motor e os testes primeiro.
- V4: apoia fortemente; escopo é o maior risco.

**Condições impeditivas/ressalvas.** Nenhum item de SEC/NFR pode ser cortado. Se o proprietário mantiver lembrete no P0, aceitar o custo de mais um estado na outbox.

---

### D5 — Papel de recepção no MVP

**Questão.** O papel `reception` entra no MVP como P0 ou fica para P1?

**Opções.**
- P0 completo (papel + tela dedicada).
- **P0 do papel** (reutiliza a UI admin com permissões restritas) — recomendado.
- P1 (só admin e profissional no MVP).

**Vantagens e desvantagens.**
- Ter recepção: atende o cenário 7 (equipe com recepcionista), diferencia de soluções “por usuário” (Nextcloud) e de Cal.diy sem Teams.
- Custo: matriz de permissões, testes negativos, risco de escalada.
- Sem recepção: MVP menor; o admin pode cobrir provisoriamente.

**Evidências da pesquisa.** Easy!Appointments tem papéis incluindo secretária; Nextcloud não tem recepção; Cal.diy community não tem Teams. Dono de pequena equipe espera que alguém atenda o telefone.

**Resultados das simulações.** V1 favorece; V2 quer uma tela simples; V3 afirma que o modelo de autorização deve nascer com três papéis (retrofit é caro); V4 alerta para IDOR e confusão de permissões.

**Consequências técnicas e operacionais.** A matriz de autorização precisa ser definida antes de M1. A recepção usa a UI admin filtrada por ações permitidas; sem tela separada no MVP.

**Recomendação fundamentada.** **Papel P0, tela dedicada P1.** Matriz inicial proposta:

| Ação | admin | professional | reception |
|---|---|---|---|
| Ver agenda própria | sim | sim | n/a |
| Ver agenda de todos | sim | não | sim |
| Criar reserva (qualquer profissional) | sim | própria | sim |
| Reagendar/cancelar | sim | própria | sim |
| Bloquear horário | sim | próprio | não |
| Gerenciar serviços | sim | não | não |
| Gerenciar profissionais/equipe | sim | não | não |
| Configurações da organização | sim | não | não |
| Exportar dados/auditoria | sim | não | não |
| Ver dados de cliente | sim | dos próprios | dos clientes das reservas que gerencia |

**Pareceres V1–V4.**
- V1: favorável.
- V2: favorável se a UI não parecer “admin pela metade”.
- V3: favorável; fazer agora é mais barato.
- V4: condicionar a testes negativos completos e RLS.

**Condições impeditivas/ressalvas.** Se a matriz não for aprovada, escolher P1.

---

### D6 — Política de cancelamento e reagendamento

**Questão.** O cliente final pode cancelar/reagendar? Até quando? Quantas vezes?

**Opções.**
1. Sem autosserviço; somente contato com a organização.
2. **Autosserviço até 24 h antes, configurável por organização (default), 1 reagendamento, link válido por 30 dias** — recomendada.
3. Autosserviço a qualquer momento.
4. Autosserviço com taxa/no-show (fora do MVP; sem pagamentos).

**Vantagens e desvantagens.**
- 1: simples, menos abuso; pior experiência e mais trabalho para recepção.
- 2: equilíbrio; precisa de regras claras e comunicação; protege o profissional.
- 3: máxima conveniência, menor proteção.
- 4: fora do escopo sem pagamentos.

**Evidências da pesquisa.** Nextcloud exige o organizador para cancelar (limitação); Calendly/Cal oferecem links. A ausência de autosserviço é fricção real; o excesso gera no-show de negócio.

**Resultados das simulações.** V1 quer conveniência; V2 quer poucos cliques; V3 quer regra determinística (deadline em instante, não em hora local); V4 quer preventiva de abuso e token seguro.

**Consequências técnicas e operacionais.** Cálculo do prazo em relação a `start_at` (instante), não ao horário de parede. Token rotacionado após reagendar. Outbox para notificar a mudança. Texto configurável. Política diferente por serviço pode ser P1.

**Recomendação fundamentada.** Opção 2: configurável por organização, default 24 h, 1 reagendamento, link de 30 dias, cancelamento sempre permitido à equipe com motivo. Sem taxas no MVP.

**Pareceres V1–V4.**
- V1: favorável; reduz atrito.
- V2: favorável; precisa de copy clara.
- V3: favorável; implementável com a máquina de estados.
- V4: favorável com token seguro, rate limit e auditoria.

**Condições impeditivas/ressalvas.** Definir se o prazo pode ser diferente por serviço (P1) e se reserva no-show pode ser cancelada pelo cliente.

---

### D7 — Idioma inicial

**Questão.** Quais locales no MVP?

**Opções.**
- PT-BR apenas.
- EN apenas.
- **Ambos no MVP**.
- **PT-BR no MVP, i18n pronto, EN na P1** — recomendada.

**Vantagens e desvantagens.**
- PT-BR: atende o proprietário e o mercado brasileiro; menos trabalho.
- EN: público OSS global; mas pode afastar o mercado local.
- Ambos: melhor alcance; custo de tradução/teste.
- i18n desde o início + PT-BR: evita hardcode e permite EN depois com baixo custo.

**Evidências da pesquisa.** Projetos OSS internacionais são EN; o proprietário é PT-BR. Não há evidência sobre o mercado inicial.

**Resultados das simulações.** V1 quer alcance global; V2 quer clareza; V3 quer chaves de tradução desde o início; V4 alerta para formato de data e fuso por locale.

**Consequências técnicas e operacionais.** Biblioteca de i18n, arquivos de tradução, formatação de data/hora, templates de e-mail, pluralização, testes por locale, documentação.

**Recomendação fundamentada.** **PT-BR no MVP, EN na P1**, com i18n implementado desde o primeiro commit. O locale da organização define a página pública e os e-mails; o cliente pode ver uma sugestão do navegador (P1).

**Pareceres V1–V4.**
- V1: aceitaria EN primeiro se o público inicial for internacional.
- V2: PT-BR clareza para o dono; EN para o mundo.
- V3: i18n agora, traduções depois.
- V4: cuidado com fuso associado ao locale.

**Condições impeditivas/ressalvas.** O proprietário precisa declarar o mercado inicial. Se for global, EN deve ser P0.

---

### D8 — Direção visual

**Questão.** Qual direção visual seguir no primeiro protótipo?

**Opções.** Papel & Tinta (editorial/quente), Sinal (suíço/denso), Janela (suave/acolhedor), ou combinação.

**Vantagens e desvantagens.**
- Papel & Tinta: identidade forte, acolhedor; pode perder legibilidade em telas densas.
- Sinal: melhor para agenda densa, acessibilidade e leitura rápida; pode parecer frio.
- Janela: acolhedor e amigável; risco de infantilizar e piorar densidade.
- Combinação: Sinal no admin + Papel & Tinta no público; mais trabalho de sistema de tokens.

**Evidências da pesquisa.** Nenhum teste visual foi feito. Os concorrentes não foram auditados visualmente nesta fase.

**Resultados das simulações.** V1 quer identidade; V2 quer testar; V3 quer tokens; V4 quer contraste e não depender de cor.

**Consequências técnicas e operacionais.** Tokens, componentes, tipografia, contraste, dark mode (P1), testes.

**Recomendação fundamentada.** Prototipar **Sinal** para o admin (o caso mais difícil) e **Papel & Tinta** para a página pública, com tokens compartilhados; validar com 5 pessoas antes de fechar. Se for escolher uma só: **Sinal**, por legibilidade e acessibilidade.

**Pareceres V1–V4.**
- V1: escolher a que comunica confiança.
- V2: testar as três, decidir com evidência.
- V3: uma biblioteca de tokens, sem duplicar componentes.
- V4: contraste e estados não dependentes de cor.

**Condições impeditivas/ressalvas.** Teste com usuários; sem ele, a escolha é estética.

---

### D9 — Retenção e anonimização

**Questão.** Por quanto tempo guardar dados de clientes, reservas, auditoria, outbox, sessões e tokens?

**Opções.** Indefinido; 12/24/36 meses; **configurável com defaults**; anonimizar sob solicitação.

**Vantagens e desvantagens.**
- Indefinido: simples, mas risco de privacidade.
- Curto: privacidade, mas perde histórico útil e pode conflitar com obrigações.
- Configurável com defaults: flexível, mais trabalho.
- Anonimização sob solicitação: necessário para direitos do titular, mas exige processo.

**Evidências da pesquisa.** Nenhum concorrente pesquisado documenta retenção clara na UI (não verificado). O threat model lista R08 como risco alto.

**Resultados das simulações.** V1 não prioriza; V2 quer transparência; V3 quer job de limpeza; V4 quer minimização.

**Consequências técnicas e operacionais.** Jobs de expurgo/anonimização, backups (o expurgo não remove do backup antigo), exportação, logs, auditoria. Precisa de parecer jurídico LGPD.

**Recomendação fundamentada (defaults propostos, configuráveis):**
- Reservas ativas: nunca expurgadas.
- Reservas concluídas/canceladas: mantidas; PII do cliente anonimizada após **24 meses** da última reserva, salvo obrigação legal.
- Auditoria: **24 meses**.
- Outbox enviada: **30 dias**; falhas: 90 dias.
- Sessões: expiração + 30 dias.
- Tokens: até expirar + 30 dias.
- Backups: rotação de 30 dias (documentado).
- Exportação e exclusão sob solicitação: processo manual documentado no MVP; automação P1.

**Pareceres V1–V4.**
- V1: retenção maior ajuda suporte/histórico.
- V2: informar na página e nos e-mails.
- V3: implementável com jobs e testes.
- V4: 24 meses é um default razoável, não uma conclusão jurídica.

**Condições impeditivas/ressalvas.** Parecer jurídico LGPD; a decisão não pode ser tratada como conformidade.

---

### D10 — Direção de produto

**Questão.** Qual direção seguir?

**Opções.**
- A. Agenda individual.
- B. Pequena equipe.
- C. SaaS multi-tenant com integrações.
- D. Motor headless + admin.

**Vantagens e desvantagens.**

| Direção | Prós | Contras |
|---|---|---|
| A | simples, rápido, público amplo | mercado saturado; pouca defensabilidade |
| **B** | espaço menos atendido; papéis, agenda, equipe | permissões mais complexas |
| C | escala e integrações | operação, regulatório, concorrência pesada |
| D | foco no motor; API | público pequeno; DX exigente |

**Evidências da pesquisa.** Cal.diy community sem Teams/Organizations; Nextcloud por usuário; Easy!Appointments com providers. Há espaço para equipe pequena auto-hospedada.

**Resultados das simulações.** V1: B com A de entrada. V2: B se a agenda for boa. V3: D é o mais limpo tecnicamente. V4: C é armadilha de escopo.

**Consequências técnicas e operacionais.** B mantém uma organização por instalação e papéis; C exigiria multi-tenancy (fora); D exigiria API pública (P2).

**Recomendação fundamentada.** **B como produto**, **A como cunha de entrada**, **D como opção arquitetural futura** (o domínio separado permite API), **C adiada**.

**Pareceres V1–V4.**
- V1: B com validação de usuários.
- V2: B se a agenda de equipe for eficiente.
- V3: B sem multi-tenancy é administrável.
- V4: B já é grande; não adicionar C.

**Condições impeditivas/ressalvas.** Entrevistas com usuários reais antes de expandir.

---

## 3. Aprofundamentos técnicos

### 3.1 Protocolo de serialização por profissional — reavaliação

**Pergunta.** O protocolo atual protege todas as operações conflitantes, incluindo reservas, bloqueios, cancelamentos e reagendamentos envolvendo múltiplos profissionais?

**Resposta curta.** O protocolo anterior era suficiente para operações de **um** profissional. Ele estava **incompleto** para operações multi-profissional e para o worker de outbox. As regras abaixo fecham essas lacunas. A constraint de exclusão continua sendo a garantia final de integridade; o advisory lock garante previsibilidade.

#### Inventário de operações e locks

| Operação | Profissionais | Locks (nesta ordem) | Observações |
|---|---|---|---|
| Criar reserva (pública/admin/recepção) | 1 | L1(p) | advisory → checar → inserir occupancy + idem + outbox + audit |
| Criar bloqueio | 1 | L1(p) | mesmo ledger |
| Criar bloqueio organizacional/feriado materializado | N | **L0 → L1(1..N asc)** | N ocupações na mesma transação |
| Cancelar reserva | 1 | L1(p) → L2(booking) | libera occupancy |
| Reagendar no mesmo profissional | 1 | L1(p) → L2(booking) → L3 | nova occupancy antes de liberar a antiga |
| **Transferir para outro profissional** | 2 | **L1(min) → L1(max) → L2(booking) → L3** | falha em B preserva A |
| Concluir / no-show | 1 | L1(p) → L2(booking) | mantém occupancy |
| Ajustar duração | 1 | L1(p) → L2(booking) → L3 | revalida conflito |
| Desativar profissional | 1 | L1(p) | não apaga histórico |
| Alterar serviço/buffers | N afetados | L1(1..N asc) **ou** lock de configuração | definir na implementação |
| Worker de outbox | 0 | lease da linha (sem L1/L2) | nunca mantém transação aberta durante SMTP |
| Replay idempotente | 0–1 | leitura da chave; se em voo, L1(p) | devolve resposta gravada |

Legenda: **L0** = advisory lock organizacional (`pg_advisory_xact_lock(4242, 0)`); **L1(p)** = advisory lock do profissional (`pg_advisory_xact_lock(4242, p)`); **L2** = `SELECT ... FOR UPDATE` na reserva; **L3** = gravações (occupancy, idempotency, outbox, audit).

#### Hierarquia e invariantes

```
L0 (organização)  <  L1(1) < L1(2) < ... < L1(n)  <  L2(booking id asc)  <  L3
```

- **I-LOCK-1**: nenhuma transação adquire L1 fora da ordem crescente de `provider_id`.
- **I-LOCK-2**: L0 é sempre o primeiro lock e só existe em operação organizacional.
- **I-LOCK-3**: L2 só é adquirido depois de todos os L1 necessários.
- **I-LOCK-4**: nenhuma transação mantém L2 enquanto tenta L1 de outro profissional.
- **I-LOCK-5**: operação de um profissional nunca adquire L0.
- **I-LOCK-6**: o worker de outbox não adquire L1/L2; usa lease.
- **I-LOCK-7**: retry recomeça a transação inteira, nunca do meio.
- **I-LOCK-8**: se duas reservas forem travadas na mesma transação (série), ordenar por `booking.id` crescente.
- **I-LOCK-9**: usar uma única forma de advisory lock em todo o código; não misturar `(int,int)` com `bigint`.
- **I-LOCK-10**: `provider_id = 0` é reservado ao lock organizacional; IDs de profissional começam em 1.

#### Por que não há deadlock (esboço)

Se toda transação adquire locks em uma ordem total consistente, um ciclo de espera exigiria que algum participante esperasse por um lock de ordem menor já tendo um de ordem maior, o que contradiz a regra. Casos:

1. **Duas transferências opostas A→B e B→A**: ambas adquirem A e depois B (ordem crescente), logo serializam em A. A segunda relê o estado após o lock.
2. **Bloqueio organizacional vs. transferência**: a organizacional toma L0 e depois L1 em ordem; a transferência toma L1 em ordem sem L0. Não há ciclo porque a transferência nunca espera por L0.
3. **Cancelamento vs. transferência**: ambas tomam L1 crescentes antes de L2; se compartilham o profissional de menor ID, serializam ali; a que espera por L2 não mantém L2.
4. **Cancelamento vs. reagendamento no mesmo profissional**: serializam em L1 e depois em L2; a segunda relê o estado.
5. **Duas criações no mesmo horário**: serializam em L1; a segunda vê a ocupação e retorna 409.
6. **Criação vs. bloqueio**: mesmo L1 e mesmo ledger; exatamente uma vence.
7. **Worker vs. cancelamento**: o worker não toma L1/L2; usa lease. Não há ciclo. Pode enviar um e-mail obsoleto se não checar versão (ver 3.3).

#### Detalhes de implementação

- **Pool/conexão**: o advisory lock transacional pertence à sessão/transação; a mesma conexão deve executar lock e trabalho. Pool em modo transação é compatível; pool em modo statement não é.
- **Timeout**: `lock_timeout` de 3 s (proposto) impede espera infinita; 503 com `Retry-After`.
- **Failover**: locks não são replicados. Na queda, a conexão falha e a transação aborta; o retry com idempotência resolve. A constraint no novo primário continua valendo.
- **Escritores fora da aplicação**: scripts SQL, jobs e futuros módulos devem usar o helper `withProviderLock`. A constraint protege a integridade, mas não evita o convoy de deadlocks de quem ignorar o protocolo.
- **Custo**: um bloqueio organizacional com 100 profissionais adquire 100 advisory locks. Para o porte alvo é aceitável; acima disso, revisar (talvez um lock organizacional exclusivo para todos os escritores, ao custo de concorrência).
- **Escalabilidade**: o lock serializa apenas o mesmo profissional. Profissionais diferentes rodam em paralelo (32/32 aceitas no POC).
- **Testes obrigatórios**: transferência A→B e B→A concorrentes; bloqueio org-wide vs. transferência; cancelamento vs. transferência; dois bloqueios org-wide; worker vs. cancelamento.

#### Veredito

| Aspecto | Antes | Depois desta reavaliação |
|---|---|---|
| Mesmo profissional | coberto | coberto |
| Dois profissionais | regra vaga (“ordenar”) | **regra explícita + prova** |
| Organização inteira | não previsto | **L0 + ordem crescente** |
| Worker de outbox | transação mantida durante envio (risco) | **lease em duas fases** |
| Escritores externos | não tratado | **helper obrigatório + auditoria** |

**Pareceres V1–V4 (simulados).**
- V1: favorável; não muda o produto.
- V2: favorável; conflitos retornam 409 com alternativas em vez de estourar timeout.
- V3: favorável; regra total de ordem é testável e provável.
- V4: favorável com ressalva; exige testes dos casos multi-profissional e revisão de código.

---

### 3.2 Política explícita para horários inexistentes (gap) e ambíguos (fold)

#### Regra por contexto

| Contexto | Gap (horário não existe) | Fold (horário ambíguo) |
|---|---|---|
| Geração de slots | **descartar** o candidato | **enumerar as duas ocorrências**, rotuladas por offset |
| Janela recorrente que cruza a transição | **truncar** ao trecho existente | **unir** as duas ocorrências |
| Entrada manual no admin | **rejeitar** com os horários válidos mais próximos | **exigir escolha explícita** do offset |
| Reserva existente | não se aplica (instante armazenado) | não se aplica |
| Exibição | rotular o horário normalizado | mostrar offset em cada opção |
| Mudança de fuso do profissional | regras futuras no novo fuso | idem |

Justificativa: no gap não existe instante correspondente; escolher um deslocamento seria inventar. No fold existem dois instantes reais; escolher um silenciosamente pode marcar a reunião na hora errada. Para uma janela de parede, as duas ocorrências pertencem semanticamente à janela.

#### Exemplos numéricos verificados (America/New_York)

Transições de 2026: spring forward em 2026-03-08 02:00; fall back em 2026-11-01 02:00.

| Caso | Janela local | Cálculo | Resultado absoluto | Duração parede vs. absoluta |
|---|---|---|---|---|
| Spring | 01:00–04:00 | 01:00–02:00 EST (06–07Z) + 03:00–04:00 EDT (07–08Z) | `[06:00Z, 08:00Z)` | 3 h parede / **2 h absolutas** |
| Fall | 01:00–03:00 | 01:00–02:00 EDT (05–06Z) + 01:00–02:00 EST (06–07Z) + 02:00–03:00 EST (07–08Z) | `[05:00Z, 08:00Z)` | 2 h parede / **3 h absolutas** |
| Slot 1 h | 01:30 no fall | duas ocorrências | `05:30Z` e `06:30Z` | ambas válidas |
| Slot 1 h | 02:30 no spring | inexistente | descartado | — |

O POC confirmou a aritmética de instantes: reserva `[2026-11-01 00:30-04, 03:30-05)` = 4 h absolutas e 3 h de parede; e que PostgreSQL, Go e Python divergem na resolução de gap/fold:

| Caso | PostgreSQL | Python fold=0/1 | Go |
|---|---|---|---|
| NY gap 02:30 | 07:30Z | 07:30Z / 06:30Z | 06:30Z |
| NY fold 01:30 | 06:30Z | 05:30Z / 06:30Z | 05:30Z |
| Lisboa gap 01:30 | 01:30Z | 01:30Z / 00:30Z | 01:30Z |

Conclusão operacional: a camada de domínio **não** chama `time.Date`/`ZoneInfo`/`AT TIME ZONE` diretamente para resolver entrada do usuário. Ela implementa `resolve()` com a política acima e usa as bibliotecas apenas para aritmética de instantes e exibição.

#### Propriedades de teste

- **TZ-P1 (round-trip)**: todo slot gerado, convertido de volta ao fuso do profissional, reproduz exatamente o horário de parede e o offset rotulado.
- **TZ-P2 (gap)**: nenhum slot gerado tem horário de parede dentro do gap.
- **TZ-P3 (fold)**: as duas ocorrências aparecem quando ambas cabem na janela; nenhuma duplicata de instante.
- **TZ-P4 (determinismo)**: mesmas entradas → mesma saída.
- **TZ-P5 (monotonicidade)**: slots em ordem crescente de instante.
- **TZ-P6 (janela)**: a medida da união gerada para uma janela que cruza transição é igual à esperada (2 h no spring, 3 h no fall para os exemplos acima).
- **TZ-P7 (entrada admin)**: gap rejeitado; fold exige offset explícito.
- **TZ-P8 (offsets fracionários)**: Kathmandu +05:45, Eucla +08:45, St. John's −02:30/−03:30 round-trip.
- **TZ-P9 (mudança de fuso)**: instantes de reservas existentes não se alteram.
- **TZ-P10 (feriado/exceção)**: ordem de aplicação preservada.

#### Rótulos de UI

- Público: “Horários no seu fuso: `America/Sao_Paulo`”, com o fuso do profissional em texto secundário.
- Ambíguo: “01:30 (−04:00, horário de verão)” e “01:30 (−05:00, horário padrão)”, ou equivalentes no fuso do cliente.
- Admin: sempre o fuso do profissional; ao digitar 01:30 no fold, mostrar as duas opções.
- Gap: “02:30 não existe em 8 de março; os horários próximos são 01:30 e 03:30”.

#### Veredito

A política é fechada e testável. O POC não implementou o gerador completo; a implementação deve fazê-lo com as propriedades acima.

---

### 3.3 Idempotência e outbox

#### Idempotência

| Situação | Comportamento |
|---|---|
| Primeira requisição, sucesso | cria e grava status/corpo da resposta |
| Repetição com mesma chave e mesmo hash | devolve a resposta gravada; zero efeitos |
| Mesma chave, payload diferente | 409/422 `IDEMPOTENCY_KEY_REUSE`; zero efeitos |
| Duas requisições concorrentes com a mesma chave | a segunda espera o índice único; depois replay |
| Primeira falha (validação/conflito) | chave **não** é gravada no MVP; retry é tentativa nova |
| Timeout após commit | retry com a mesma chave → replay |
| Chave expirada | tratada como nova; linha antiga limpa |
| Chave de outra organização | fora do escopo (PK inclui escopo/organização) |

Regras: chave opaca gerada pelo cliente (UUID) ou pelo servidor; escopo por operação (`booking:create`, `booking:reschedule`, `booking:cancel`); hash canônico do payload relevante (sem headers, locale ou timestamp); armazenar status + corpo + `booking_id`; TTL default 24 h; job de limpeza; nunca cachear 5xx; nunca autenticar por posse da chave.

Evidência POC: 32 repetições → 32 replays com o mesmo `booking_id`; 32 concorrentes com chave nova → 1 criada + 31 replays; mesma chave com hash diferente → rejeitada.

#### Outbox

Estados propostos: `pending → leased → sent | failed | dead | superseded`.

```
claim (transação curta):
  SELECT ... FROM outbox
   WHERE status='pending' AND next_attempt_at <= now()
   ORDER BY id
   FOR UPDATE SKIP LOCKED LIMIT 1;
  UPDATE SET status='leased', lease_owner=:w, lease_expires_at=now()+5min;
COMMIT;

envio (fora de transação): SMTP com timeout curto;

finalize (transação curta):
  UPDATE SET status='sent', sent_at=now() WHERE id=:id AND lease_owner=:w;
  INSERT INTO outbox_send_log(outbox_id) VALUES (:id);  -- PK garante 1 envio lógico
```

- Se o processo morrer após o envio e antes do `finalize`, o lease expira e a mensagem pode ser reenviada: **duplicata possível**. Mitigação: `Message-ID` determinístico, corpo com identificador, log de envio e diagnóstico.
- `booking_version` no payload: antes de enviar, o worker compara com a versão atual da reserva; se mudou (cancelamento/reagendamento), marca `superseded` e não envia confirmação obsoleta.
- Lembretes agendados são linhas com `next_attempt_at` futuro; cancelar/reagendar marca os antigos como `superseded`.
- Retry: backoff exponencial com jitter; 4xx permanente → `dead`; 5xx/timeout → retry; máximo de tentativas.
- `dedupe_key = {entity}:{id}:{event}:v{n}` único.
- Diagnóstico: pendentes, mais antiga, mortas, último envio, heartbeat do worker; botão de reprocessar `dead` com auditoria.
- Retenção: 30 dias enviadas; 90 dias falhas.

Evidência POC: 32 workers vs. 32 mensagens → 32 enviadas e 32 registros exactly-once; SMTP indisponível 3× → `failed` com backoff e reserva intacta; recuperação → enviada; dedupe duplicado → rejeitado. A POC não testou expiração de lease nem crash entre envio e finalize; ficam como testes obrigatórios da implementação.

#### Veredito

Idempotência e outbox são sólidas para o MVP, com duas condições: `booking_version`/supersede e worker de duas fases. A promessa continua **at-least-once**; exactly-once só por mensagem lógica.

---

### 3.4 Segurança, autorização e privacidade

#### Matriz de autorização proposta (detalhe de D5)

| Recurso/ação | admin | professional | reception |
|---|---|---|---|
| Reservas — criar | qualquer | própria agenda | qualquer |
| Reservas — ler | todas | próprias | todas |
| Reservas — reagendar/cancelar | todas | próprias | todas |
| Reservas — concluir/no-show | todas | próprias | não |
| Bloqueios | todos | próprios | não |
| Serviços | CRUD | não | não |
| Profissionais | CRUD | próprio perfil | não |
| Equipe/papéis | CRUD | não | não |
| Configurações | CRUD | não | não |
| Clientes | CRUD | próprios | contato das reservas |
| Auditoria/exportação | sim | não | não |
| Diagnóstico/backup | sim | não | não |

Aplicação em camadas: sessão → CSRF (admin) → papel → escopo do recurso (filtro por profissional/organização) → regra de negócio → RLS como defesa extra. Negação retorna 404 para não revelar existência.

#### Sessões e tokens

| Item | Sessão de equipe | Token público de reserva |
|---|---|---|
| Aleatoriedade | 256 bits | 256 bits |
| Armazenamento | SHA-256 | SHA-256 |
| Transporte | cookie `HttpOnly; Secure; SameSite=Lax` | link/URL ou formulário |
| Expiração | absoluta + inatividade | 30 dias (default) |
| Revogação | logout/dispositivo | cancelamento, rotação, expiração |
| Escopo | papel na organização | `manage`/`cancel`/`reschedule` |
| Rotação | login | após reagendar |
| Comparação | constante | constante |

#### Página pública

Rate limit por IP + token + profissional; idempotência; validação; honeypot (P1 CAPTCHA); limites por janela; respostas genéricas; sem revelar se um e-mail já é cliente; sem listar clientes; logs sem PII.

#### Mapa de dados pessoais

| Dado | Finalidade | Onde | Retenção proposta | Acesso |
|---|---|---|---|---|
| Nome do cliente | identificar reserva | `customer`, `booking` | 24 m após inatividade | admin, recepção, profissional da reserva |
| E-mail | confirmação/lembrete | idem + outbox | idem; outbox 30 d | idem |
| Telefone | contato | `customer` | idem | idem |
| Notas | contexto do atendimento | `customer`/`booking` | idem; evitar dados sensíveis | admin, profissional |
| Histórico de reservas | operação/auditoria | `booking` | conforme retenção | admin, recepção, profissional |
| IP/User-Agent de sessão | segurança | `session` | 30 d após expirar | admin |
| Ator em auditoria | responsabilização | `audit_log` | 24 m | admin |

Minimização: sem CPF, endereço, dado de saúde, documento ou pagamento no MVP. Notas recebem aviso para não inserir dados sensíveis.

#### Logs

Proibido: senha, token, cookie, corpo de e-mail, PII desnecessária, SQL com parâmetros de cliente. Usar request id, ator, entidade e resultado. Redaction testada.

#### Itens abertos antes do beta

- Implementar e testar rate limit, CSRF, CSP, headers.
- Auditoria de dependências e SBOM.
- Testes XSS/IDOR/CSRF automatizados.
- Revisão de retenção por parecer jurídico.
- Política de resposta a incidente e contato de segurança.

#### Declaração

Nenhuma conformidade com LGPD, GDPR, HIPAA ou outra legislação é declarada. O desenho busca minimização e segurança, mas a avaliação jurídica é externa.

---

### 3.5 Critérios de homologação da fundação M1

M1 é a fundação, não o produto. Proposta de checklist de saída (todos verificáveis):

**A. Governança e repositório**
- [ ] Licença escolhida e arquivo de licença presente.
- [ ] README com propósito, estado (“pré-alpha”) e instruções.
- [ ] ADR-0001…0003 aceitas pelo proprietário.
- [ ] Nome/codinome e módulo definidos; nenhum nome de marca declarado disponível.
- [ ] Repositório **local** inicializado (somente após autorização); nenhum remoto.

**B. Build e execução**
- [ ] Um comando constrói e um comando roda.
- [ ] `.env.example` sem segredos; `.gitignore` cobre `.env`.
- [ ] Execução local isolada (Docker Compose de desenvolvimento com PostgreSQL e Mailpit, ou equivalente documentado).
- [ ] Shutdown gracioso e health check.
- [ ] Nenhuma dependência obrigatória além de PostgreSQL (Redis opcional e não obrigatório).

**C. Banco e migrações**
- [ ] Conexão com PostgreSQL e pool configurado.
- [ ] Migração inicial aplicada e revertida em banco limpo.
- [ ] `schema_migrations` com checksum.
- [ ] Teste de migração no CI.
- [ ] Nenhum dado real; fixtures fictícias.

**D. Setup e identidade**
- [ ] Wizard de primeira execução cria organização (fuso IANA validado, locale, remetente) e primeiro admin.
- [ ] Login/logout; senha com Argon2id; parâmetros documentados.
- [ ] Cookie de sessão com flags corretas; rotação no login; revogação.
- [ ] Recuperação de senha gravando na outbox (Mailpit no dev; nenhum e-mail real).
- [ ] Nenhuma enumeração de e-mail nas respostas.

**E. Autorização**
- [ ] Papéis `admin`, `professional`, `reception` e middleware.
- [ ] Matriz de D5 implementada no esqueleto.
- [ ] Testes negativos por papel e por escopo (IDOR).
- [ ] 404 em recurso não autorizado.
- [ ] RLS habilitada onde fizer sentido (pelo menos esqueleto de reservas).

**F. Segurança básica**
- [ ] CSRF em rotas de estado da equipe.
- [ ] Rate limit no login e no esqueleto público.
- [ ] Headers de segurança e CSP.
- [ ] Validação de entrada e queries parametrizadas.
- [ ] Nenhum segredo em log; redaction testada.
- [ ] Sessão não fixável; token não previsível.
- [ ] Dependências auditadas minimamente.

**G. Observabilidade e operação**
- [ ] Logs estruturados com request id.
- [ ] Health/diagnóstico: banco, migração, versão, worker, fila.
- [ ] Tabela de auditoria e helper de registro.
- [ ] Outbox com worker em duas fases e Mailpit.
- [ ] Script de backup/restore documentado (mesmo que simples).

**H. Testes e CI**
- [ ] Testes unitários e de integração contra PostgreSQL real.
- [ ] `go test -race` (se A) ou equivalente.
- [ ] CI roda lint, testes, migração e build.
- [ ] Cobertura dos caminhos críticos de auth/autorização; meta numérica definida pelo proprietário.
- [ ] Nenhum teste “skip” sem justificativa.

**I. Documentação**
- [ ] Instalação, desenvolvimento, configuração.
- [ ] Política de segurança e canal de reporte.
- [ ] Backup/restore.
- [ ] ADRs no repositório.

**J. Demonstração de aceite**
- [ ] Banco limpo → wizard → login → criar segundo usuário → logout → login → health “ok”.
- [ ] Nenhuma funcionalidade de reserva pública exigida em M1.

**K. Não-objetivos explícitos de M1**
- Motor de disponibilidade e reservas (M2).
- Página pública e agenda completa (M3).
- Envio real de e-mail (M4).
- Integrações externas (fora).
- Deploy em produção.

**Critério de homologação**: o proprietário assina o checklist, confirma que os não-objetivos não vazaram e autoriza M2. Nenhuma aprovação é automática.

---

### 3.6 Riscos residuais da arquitetura recomendada

| Risco | Residual | Por que permanece | Mitigação | Gatilho de revisão |
|---|---|---|---|---|
| Convoy de deadlocks se algum escritor ignorar o advisory lock | Médio | constraint sozinha é imprevisível | helper obrigatório, revisão, testes; constraint como defesa | latência p95 > alvo |
| Disciplina de locks multi-profissional erodida | Médio | regra depende de código | testes dos interleavings, lint de acesso | novo módulo que toque occupancy |
| E-mail duplicado/obsoleto | Médio | at-least-once + crash entre envio e finalize | Message-ID, versão, supersede, diagnóstico | reclamação de duplicata |
| Link de gestão vazado (Referer/histórico) | Médio | link é portador | no-referrer, expiração, rotação, revogação | incidente |
| Abuso da página pública | Médio-Alto | internet aberta | rate limit, idempotência, honeypot | spam observado |
| PII retida além do necessário | Médio | política padrão + backups | job de anonimização, retenção de backup | parecer jurídico |
| Backup exposto | Médio | operador | permissões, cifragem, documentação | auditoria |
| Drift de tzdata/regra DST | Médio | base externa muda | fixar/atualizar tzdata, testes de transição | nova regra legislativa |
| Adoção fraca | Alto | mercado competitivo | cunha, entrevistas, diferenciação | após beta |
| Cal.diy absorver o espaço | Alto | MIT, 51k estrelas | foco em equipe/operação/correção | pesquisa trimestral |
| Acessibilidade inadequada | Médio | não testada | auditoria WCAG | antes do beta |
| Evidência só de banco | Médio | sem produto | E2E no M3 | fim de M3 |
| Versão mínima do PostgreSQL | Baixo-Médio | não fixada | CI matricial | ao fixar stack |
| Insider/operador lê tudo | Alto (aceito) | self-hosted | documentar; backup cifrado | decisão de produto |
| Escopo cresce | Alto | pressão de features | exclusões explícitas + nova governança | qualquer pedido de integração |

Nenhum risco crítico é declarado resolvido. O maior risco de produto continua sendo mercado/adoção; o maior risco técnico, tempo/DST e disciplina de concorrência.

---

## 4. Checklist de decisão do proprietário

| # | Decisão | Resposta do proprietário | Data | Observações |
|---|---|---|---|---|
| D1 | Nome | | | |
| D2 | Licença | | | |
| D3 | Stack | | | |
| D4 | Escopo P0 (A/B/C) | | | |
| D5 | Recepção (P0 papel / P0 completo / P1) | | | |
| D6 | Política de cancelamento | | | |
| D7 | Idioma inicial | | | |
| D8 | Direção visual | | | |
| D9 | Retenção/anonimização | | | |
| D10 | Direção de produto | | | |

**Autorização para M1**: ☐ sim ☐ não ☐ condicional a:

Assinatura/registro do proprietário: ____________________

---

## 5. Estado final deste pacote

- Nenhuma decisão foi homologada.
- Nenhum código de M1 foi escrito.
- Nenhum commit, repositório remoto ou serviço externo foi criado.
- A classificação geral permanece **GO CONDICIONAL**.
- Aguardo as respostas D1–D10 e a autorização (ou recusa) de M1.
