# 16 — Conselhos V1–V4 e Contestação Cruzada (G7/G8)

> **Aviso**: as quatro lentes são simulações feitas por mim. Não são pessoas
> reais, não votaram, não foram entrevistadas e não endossam decisões. Os
> pareceres iniciais foram formulados independentemente e depois confrontados.
> Nenhuma nota é atribuída a requisito que eu não tenha avaliado.

## V1 — Estratégia, mercado, escopo e viabilidade

**Parecer: GO CONDICIONAL.**

- **Cobertura**: mercado/concorrentes (parcial), escopo P0, viabilidade técnica, modelo de negócio.
- **Evidências**: Cal.diy MIT com ~51 mil estrelas; Calendly e Cal.com com planos gratuitos fortes; P0 incompleto; auto-hospedagem sem Redis obrigatório; nenhuma entrevista com usuários.
- **Forças**: a combinação "pequena equipe + auto-hospedado + correção transacional + fuso explícito" é um espaço real, não apenas mais um Calendly.
- **Riscos**: adoção não validada; preço não pesquisado; produto incompleto (sem agenda admin visual e página pública final); concorrente gratuito e maduro.
- **Contra-argumento**: "correção técnica" pode não ser percebida como valor de compra. O comprador sente operação, não constraint.
- **Confiança**: média-baixa (mercado sem pesquisa primária ampla).
- **Condições**: 8–12 entrevistas, posicionamento escolhido, fechar UIX-2/BKG-1, definir modelo comercial.

## V2 — Produto, usabilidade, design e acessibilidade

**Parecer: GO CONDICIONAL.**

- **Cobertura**: console Svelte, protótipos públicos/admin, acessibilidade automatizada.
- **Evidências**: protótipos navegáveis com Lighthouse 100 em acessibilidade; fluxo público completo no protótipo; console do produto cobre login, catálogo, disponibilidade, reserva, gestão; **não há agenda administrativa visual no produto**.
- **Forças**: uma decisão por tela no público; admin denso e escaneável; estado por texto + cor; mobile e teclado no protótipo.
- **Riscos**: protótipo não é produto; sem teste com pessoas; sem leitor de tela/zoom; a página pública final não existe.
- **Contra-argumento**: "acessibilidade 100 no Lighthouse" não equivale a WCAG 2.2 AA; auditoria automática cobre parte dos critérios.
- **Confiança**: média.
- **Condições**: teste de tarefas com 5–8 pessoas, auditoria manual, implementar a agenda visual.

## V3 — Engenharia, PostgreSQL, concorrência, segurança e operação

**Parecer: GO.**

- **Cobertura**: código Go/Svelte, schema, migrações, concorrência, backup, operação local.
- **Evidências**: 100 clientes no mesmo slot → 1 aceita; 100×2 idempotentes → 1 criada + 199 replays; duas instâncias → 1 vencedora; 0 sobreposições no banco; race detector limpo; govulncheck sem vulnerabilidades; backup restaurado e recuperação após queda do banco.
- **Forças**: constraint de exclusão como garantia final; protocolo de locks ordenado; ledger único; testes com PostgreSQL real; migrações up/down; sem dependências pesadas.
- **Riscos**: evidência de uma máquina; `app_user`/`session` sem RLS; MFA ausente; worker de outbox não conectado; rate limit local; sem p99.9/failover.
- **Contra-argumento**: GO aqui significa "engenharia sólida no escopo testado", não "pronto para produção".
- **Confiança**: alta nos testes, média na operação real.
- **Condições**: nenhuma bloqueante para pré-alpha privado; MFA e rate limit distribuído antes de público.

## V4 — Contraponto crítico, inconsistências, complexidade e bloqueios

**Parecer: GO CONDICIONAL; NO-GO para exposição pública.**

- **Cobertura**: adversarial sobre os demais pareceres e achados.
- **Evidências**: reagendamento por token sem idempotência (resposta perdida bloqueia o cliente); token na URL (histórico/Referer/proxy); `reschedule_limit` morto; `app_user`/`session` legíveis pelo runtime; sem MFA; retenção de PII sem expurgo; P0 incompleto; documentação de estado de reserva diverge do código.
- **Riscos**: os itens acima, mais o otimismo de "PASS" em testes de curta duração.
- **Contra-argumento aos outros**: V3 mediu o que funciona; eu pergunto o que falta medir. A ausência de bug observado não é ausência de bug.
- **Confiança**: alta de que os bloqueios são reais; baixa quanto à urgência relativa.
- **Condições**: corrigir idempotência do reagendamento; decidir retenção; MFA antes de público; rate limit distribuído se multi-instância.

## Contestação cruzada

| Tema | V1 | V2 | V3 | V4 | Síntese |
|---|---|---|---|---|---|
| MFA agora? | talvez | sim | P1 | **sim antes de público** | Antes de exposição pública; não bloqueia pré-alpha privado |
| Fechar P0 antes de M3 | sim | sim (UX) | depende | não (risco) | Priorizar UIX-2/BKG-1; não parar a engenharia |
| Rate limit distribuído | não | não | ressalva | **sim se multi-instância** | Documentado; avaliar sem Redis obrigatório |
| Benchmarks suficientes | sim | não | sim para M2 | **não** | Descritivos; complementar p99.9 em M3 |
| Cal.diy é ameaça? | **sim** | indiferente | indiferente | sim | Diferenciação precisa ser sentida, não só declarada |
| Nome/identidade | escolher | testar | indiferente | não lançar sem busca | Decisão humana |
| Acessibilidade | sim | **sim** | automatizada | **insuficiente** | Auditoria manual no próximo passo |

## Decisão consolidada (opções A–E)

| Caminho | Parecer | Razão |
|---|---|---|
| **A. Preservar a arquitetura e amadurecer a fatia vertical** | **GO CONDICIONAL (escolhido)** | arquitetura adequada; núcleo transacional provado; lacunas são de produto/UI/política |
| B. Simplificar o domínio antes de integrar | NO-GO agora | o domínio já é mínimo (sem recurso físico, capacidade 1) |
| C. Alterar concorrência/persistência | NO-GO | C1+C2 com evidência fresca; sem falha crítica observada |
| D. Reduzir o escopo do MVP | decisão humana | possível, mas é autoridade do proprietário |
| E. Suspender até validação humana ou correção crítica | NO-GO para privado | não há falha crítica observada; para público, o veredito muda |

**Divergências registradas, não resolvidas por consenso fabricado**: V3 diz GO
no escopo testado; V4 bloqueia exposição pública. As duas posições coexistem:
GO CONDICIONAL para pré-alpha privado, NO-GO para público.
