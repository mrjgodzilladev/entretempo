# 20 — Avaliação simulada V1–V4 (G6)

> **Aviso**: estas são simulações internas de lentes de avaliação, produzidas pelo próprio agente. Não representam decisões, pareceres ou endosso de membros reais de um conselho.

## Direções de produto

| Direção | Alvo | Proposta de valor | Escopo | Riscos | Critério de escolha |
|---|---|---|---|---|---|
| **A. Agenda individual** | autônomo | livro de horas bonito e confiável | 1 profissional | mercado saturado; pouco defensável | se o objetivo é lançar rápido e validar UX |
| **B. Pequena equipe** | 2–10 profissionais + recepção | coordenação de equipe auto-hospedada sem SaaS | múltiplos profissionais, papéis | complexidade de permissões, agenda | **recomendada**: espaço menos atendido |
| **C. SaaS multi-tenant** | escala | integrações e conveniência | billing, tenancy, integrações | operação, regulatório, concorrência com Cal.diy/Calendly | só com capital e equipe |
| **D. Motor headless + admin** | desenvolvedores | API de reservas transacional | API-first, UI mínima | público pequeno; exige DX excelente | se a diferenciação for o motor |

Recomendação: **B como produto**, **A como cunha de entrada** (instalação individual é o caso mais simples), **D como opção arquitetural futura** (o domínio separado permite API depois), **C explicitamente adiado**.

## V1 — Lente de produto/mercado

**Veredito: GO CONDICIONAL.**

Pontos fortes: dor real de fuso/conflito documentada em concorrentes; espaço de “equipe pequena sem SaaS” deixado por Cal.diy (sem Teams) e Nextcloud (por usuário); auto-hospedagem com privacidade é proposta clara.

Objeções:
- O mercado é cheio. Cal.diy é MIT e gratuito. A diferenciação precisa ser sentida pelo usuário, não apenas arquitetural.
- “Simplicidade de instalação” precisa ser medida contra o Easy!Appointments (Docker pronto) e Cal.diy.
- Nome provisório colide com produto existente; sem nome, não há lançamento.
- Não há evidência de demanda primária (entrevistas). Personas são simulações.

Mudanças exigidas: definir cunha (barbearia? professor? estúdio?), preço/valor comercial, e fazer 5–10 entrevistas antes de construir muito. Critério de morte: se ninguém achar o fluxo público melhor que Calendly/Easy!, o produto não justifica existência.

## V2 — Lente de UX/design

**Veredito: GO CONDICIONAL.**

Pontos fortes: princípios claros (tempo é o herói; uma decisão por tela; admin agenda-first); três direções visuais distintas; fluxo público sem cadastro.

Objeções:
- Fuso “claro” é fácil de falar e difícil de acertar; precisa de testes com pessoas.
- Agenda admin densa é onde o produto ganha ou perde; wireframe não é prova.
- Nenhum teste de teclado, contraste, leitor de tela ou mobile foi executado.
- Três direções podem diluir; escolher uma e testar.

Mudanças exigidas: protótipo clicável do fluxo público mobile + agenda diária; teste com 5 pessoas; auditoria WCAG 2.2 AA antes do beta.

## V3 — Lente de engenharia

**Veredito: GO.**

Pontos fortes: invariante provado no banco (0 sobreposições); descoberta real do convoy de deadlocks e solução serializada medida; idempotência e outbox provadas; divergência de bibliotecas de fuso documentada; backup/restore e migração com rollback; modelo de domínio separado em módulos.

Objeções:
- Provas são de banco, não HTTP ponta a ponta.
- O gerador completo de disponibilidade com exceções/DST ainda não existe.
- Stack e licença pendentes.
- Sem CI, sem SBOM, sem revisão de dependências.
- O modelo de ocupação unitária não cobre capacidade > 1 nem recursos físicos.

Mudanças exigidas: implementar o motor com testes de propriedade (AV-P1..P11); CI rodando Postgres real; contrato de API antes do frontend.

## V4 — Lente adversarial

**Veredito: GO CONDICIONAL.**

Achados:
- **Concorrência**: o invariante resistiu, mas a estratégia ingênua gera DoS de latência sob contenção. A serialização é obrigatória, não opcional.
- **Exposição**: links tokenizados e RLS mitigam IDOR, mas `Referer`, histórico e compartilhamento de link continuam riscos.
- **Abuso**: página pública sem rate limit implementado é alvo fácil.
- **Autenticação**: sem CSRF/rate limit testados; sem MFA no MVP.
- **Tempo**: gap/fold são uma fábrica de bugs silenciosos; política explícita é obrigatória.
- **Operação**: SMTP quebrado não derruba reserva (provado), mas backup exposto e retenção de PII são riscos abertos.
- **Escopo**: o PRD já é grande; recorrência, lista de espera e branding são P1 e não devem entrar no MVP.

Mudanças exigidas: rate limit no MVP; CSP; tokens com rotação; teste de CSRF/XSS; retenção configurável; nenhuma integração de calendário antes de G7.

## Divergências registradas

| Tema | V1 | V2 | V3 | V4 | Síntese |
|---|---|---|---|---|---|
| Recorrência no MVP | gostaria (professor) | gostaria | indiferente | **não** (escopo) | P1 |
| Visual | escolher rápido | testar 3 | indiferente | indiferente | escolher 1 para protótipo |
| Stack | tanto faz | prefere Svelte | quer testável | quer simples | decisão do dono (ADR-0003) |
| Multi-tenant | considera no futuro | não no MVP | adiar | **rejeitar** agora | fora |
| API pública | talvez | não | sim depois | risco de escopo | P2 |

## Veredito consolidado

**GO CONDICIONAL** para começar a implementação do MVP após G7, com as condições:

1. Nome e licença decididos.
2. Stack escolhida.
3. Rate limiting e testes de segurança no primeiro ciclo.
4. Motor de disponibilidade com testes de propriedade.
5. Nenhuma integração externa antes de nova governança.
