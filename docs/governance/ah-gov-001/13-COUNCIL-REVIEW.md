# 13 — Council Review (G7)

> **Aviso**: as quatro lentes abaixo são simulações internas produzidas por mim. Não são pessoas, não votaram e não endossam nada. Onde há concordância, ela é registrada como convergência de lentes — não como consenso de um conselho real.

## V1 — Lente de produto, mercado, escopo e sustentabilidade

**Veredito: GO CONDICIONAL.**

Forças:
- Existe um espaço real: equipe pequena auto-hospedada, com reservas + bloqueios + múltiplos profissionais, não é bem atendido por Cal.diy (sem Teams/Organizations) nem por Nextcloud (por usuário).
- As decisões do proprietário (B como público, A como entrada, P0 enxuto) estão coerentes com a pesquisa.
- O motor transacional é uma diferenciação defensável se o usuário **sentir** o resultado (nunca conflito, fuso claro).

Objeções:
- Nenhuma entrevista com usuário real. As personas são simulações.
- Cal.diy é MIT, gratuito e tem 51 mil estrelas; “correto” pode não ser suficiente para adoção.
- Não há nome comercial, identidade ou posicionamento homologados.
- M1 é infraestrutura: ainda não entrega valor visível ao usuário.
- O modelo de negócio (serviços, SaaS próprio, patrocínio) não está definido.

O que bloquearia: lançar sem nome juridicamente verificável; construir M3/M4 sem 5–10 entrevistas.

Mudanças pedidas: definir a cunha (barbearia, professor, estúdio?), entrevistar, medir tempo de instalação e de reserva.

## V2 — Lente de UX, acessibilidade, clareza e complexidade

**Veredito: GO CONDICIONAL.**

Forças:
- Princípios claros: tempo é o herói, uma decisão por tela, admin agenda-first.
- Duas direções visuais com contraste AA medido.
- Fluxo público sem cadastro do cliente.
- Agenda diária/semanal por profissional é a tela certa para o operador.

Objeções:
- Nenhum protótipo foi aberto em navegador; nenhum teste com pessoa; nenhum leitor de tela.
- A página pública em SPA pode atrasar o primeiro slot em conexões ruins; considerar renderização parcial no servidor para o fluxo público.
- O admin é denso; “eficiência” não foi medida.
- Fuso “claro” é fácil de dizer e difícil de acertar com usuários reais.
- O formulário mínimo ainda não está desenhado (quantos campos? e-mail obrigatório? telefone?).

Mudanças pedidas: protótipo clicável do público mobile + agenda diária; teste com 5 pessoas; auditoria WCAG 2.2 AA; teste de zoom 200%.

## V3 — Lente de arquitetura, qualidade, segurança e manutenção

**Veredito: GO.**

Forças:
- Fundação compila, testa (unit + integração PostgreSQL), typecheck 0 erros, fronteiras verificadas.
- Invariante de ocupação provado no banco; protocolo de locks revisado com S/X organizacional e ordem total.
- Idempotência e outbox provadas; backup/restore com checksum; migração up/down.
- Sem SQLite, sem Redis obrigatório, sem Kubernetes.
- Logs com redaction; erros sem vazamento; CSP e headers.

Objeções:
- S1: autenticação, sessão, CSRF, rate limit e autorização **não existem** (M2). Nenhuma interface administrativa pode ser exposta antes.
- Percentis HTTP do produto não medidos; provas são de banco.
- O protocolo depende de disciplina de código; um helper obrigatório e revisão são necessários.
- CSP com `style-src 'unsafe-inline'`.
- TypeScript preso à série 5 por suporte experimental do svelte-check ao TS7.
- Uma única migração real.
- Sem SBOM e sem CI remoto.

Mudanças pedidas: auth/CSRF/rate limit no início de M2; testes de propriedade da disponibilidade; testes HTTP; SBOM; CI em repositório.

## V4 — Lente adversarial: premissas, cenários adversos e motivos para bloquear

**Veredito: GO CONDICIONAL; bloqueio de exposição pública até S1 ser resolvido.**

Ataques ao plano:
- “Sem auth” é aceitável em M1, mas o relatório pode criar falsa sensação de segurança. Nenhuma tela admin pode ir ao ar antes de S1.
- Abuso da página pública: sem rate limit implementado, um script pode criar centenas de reservas.
- Tokens de gestão compartilhados em histórico/Referer: expiração e rotação são obrigatórias.
- Retenção de PII: o default de 24 meses não é parecer jurídico; backups podem reter além.
- O protocolo de locks ainda tem caminhos de escrita que o ignoram (scripts, módulos futuros); a constraint protege integridade, não latência.
- A outbox pode duplicar e-mail (janela residual pós-SMTP).
- Benchmarks: latências de cauda foram medidas apenas como p99 das transações concluídas; não há p99.9, e execuções abortadas não entram no percentil.
- Nome: qualquer nome sem busca de marca é um risco de lançamento.
- Mercado: “mais um Calendly” é um destino provável se a experiência não for claramente melhor.

O que bloquearia: declarar produção/segurança integral; publicar admin antes de auth; usar nome colidente sem busca; usar dados reais antes de política de retenção.

Mudanças pedidas: gate de segurança antes de qualquer deploy público; testes negativos; revisão jurídica; não prometer exactly-once.

## Divergências e resolução

| Tema | V1 | V2 | V3 | V4 | Resolução (proposta) |
|---|---|---|---|---|---|
| SPA no público vs. SSR | indiferente | prefere SSR/progressivo | aceita SPA estática | quer resiliência | **Abrir decisão em M3**; SPA é aceitável em M1, avaliar SSR para o fluxo público |
| Recepção no P0 | favorável | favorável se simples | favorável (mais barato agora) | alerta de permissões | **Resolvido pelo proprietário: P0 do papel, UI P1** |
| Recorrência | quer (professor) | quer | indiferente | **não** (escopo) | **P1** conforme D4 |
| Nome agora | quer | quer | indiferente | **bloqueia lançamento** | Não bloqueia M1; decisão antes de M3/lançamento |
| Stack | indiferente | prefere Svelte | aceita Go/Svelte | quer menos dependências | **Decidido pelo proprietário: A** |
| Auth no M1 | não pediu | não é UX | **crítico em M2** | **bloqueia exposição** | Convergência: M2 primeiro. |

## Convergências (não consenso artificial)

- Nenhuma lente aprova exposição pública sem autenticação/CSRF/rate limit.
- Nenhuma lente aprova afirmar production-ready.
- Nenhuma lente aprova nome sem verificação jurídica.
- Todas aceitam o motor de ocupação como base, com ressalvas de disciplina.

## Parecer consolidado das lentes

**GO CONDICIONAL.** M1 está tecnicamente apto para homologação humana. M2 deve começar por identidade, sessão, CSRF, rate limit e autorização; depois domínio de reservas com testes de propriedade. Nenhuma integração externa antes de nova governança.
