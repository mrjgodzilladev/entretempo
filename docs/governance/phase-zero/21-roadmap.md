# 21 — Roadmap (proposta G7)

Sem datas: o proprietário define o calendário. Cada marco tem critério de saída e gate humano.

## M0 — Phase Zero (concluída)
- Research, discovery, arquitetura, provas, documentação.
- Saída: este pacote + decisão G7.

## M1 — Fundação (após G7)
- Repositório local, licença, README, contrato de contribuição.
- Esqueleto do monólito, configuração, logging, health check.
- PostgreSQL + migrações + CI (testes em Postgres real) + Docker Compose de desenvolvimento (Postgres + Mailpit).
- Organização, usuários, sessões, papéis, CSRF, rate limit básico.
- Saída: login admin + setup da organização + health funcionando; nenhum domínio de reserva ainda.

## M2 — Motor de reservas
- Agenda de profissionais/serviços.
- Disponibilidade semanal, exceções, feriados, bloqueios.
- Geração de slots com política temporal explícita + testes de propriedade (AV-P1..P11).
- Criação transacional, advisory lock, exclusion constraint, idempotência, máquina de estados.
- Testes de concorrência em CI (10/50/100) e fuso (gap/fold/offsets).
- Saída: reserva via API interna sem UI, provada sob concorrência.

## M3 — Interfaces
- Página pública: serviço → profissional → data → horário → dados → confirmação; cancelamento/reagendamento por token.
- Admin: agenda diária/semanal por profissional, criação rápida, gestão de conflito, serviços, profissionais, clientes.
- Design system com a direção escolhida.
- Saída: fluxo completo ponta a ponta em navegador, acessível por teclado, mobile.

## M4 — Notificações e operação
- Outbox worker, templates, lembretes, retentativas, dead-letter.
- Diagnóstico (banco, migrações, worker, fila), auditoria visível.
- Backup/restore documentado e testado; script de operação.
- Saída: SMTP indisponível não afeta reservas; diagnóstico mostra a fila.

## M5 — Endurecimento
- Threat model aplicado: CSP, headers, tokens, redaction, rate limit público.
- Auditoria de acessibilidade (WCAG 2.2 AA) e correções.
- Carga de leitura e escrita; ajustes de índice.
- Revisão de dependências e licenças; SBOM.
- Documentação de instalação, operação, atualização e recuperação.
- Saída: critérios de liberação de `08-scope-and-exclusions.md` atendidos.

## M6 — Beta interno
- Instalação limpa em ambiente do proprietário (não produção).
- Piloto com usuários reais recrutados pelo proprietário (não inventados).
- Feedback → ajustes → decisão de lançamento.
- Saída: parecer de beta + nova avaliação de riscos.

## Dependências e paralelismo

```
M1 → M2 → M3 → M4 → M5 → M6
        ↘ testes de fuso e concorrência podem rodar em paralelo a M3
M3 (design system) pode começar em paralelo a M2
M5 depende de M2–M4
```

## Portões

- G7 agora: decide nome, licença, stack e escopo P0.
- Revisão após M2: motor provado?
- Revisão após M4: operação confiável?
- Revisão pré-beta: segurança e acessibilidade.
- Revisão de lançamento: novo GO/NO-GO.
