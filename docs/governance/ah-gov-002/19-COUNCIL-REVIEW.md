# 19 — Council Review (V1–V4)

> **Aviso**: lentes simuladas por mim. Não são pessoas reais, não votaram e não endossam decisões. Convergências são convergências de lentes, não consenso de um conselho.

## V1 — Estratégia, público, escopo, sustentabilidade

**Veredito: GO CONDICIONAL.**

- O núcleo existe e é diferenciável: reserva correta, fuso explícito, equipe pequena sem SaaS.
- M2 entregou mecanismo, não produto completo: falta a agenda administrativa (UIX-2) e a página pública final (BKG-1/UIX-1).
- O P0 não fechou. É aceitável num M2 privado, mas não há como prometer adoção.
- Cal.diy (MIT) continua o concorrente mais forte.
- Nenhum nome comercial homologado; isso bloqueia lançamento, não o desenvolvimento.

Condições: entrevistas com usuários, fechar UIX-2, definir posicionamento.

## V2 — Experiência, clareza, acessibilidade, fluxos

**Veredito: GO CONDICIONAL.**

- O console experimental cobre login, organização, disponibilidade, reserva, gestão, cancelamento, reagendamento e estados de erro/carregamento.
- A página pública final não existe; o console não é um produto.
- Não há agenda diária/semanal visual, apesar de a API existir.
- Contraste estático AA nos pares propostos; teclado, leitor de tela, zoom e mobile não foram testados.
- O texto em PT-BR é claro; i18n estrutural presente.

Condições: protótipo navegável, teste com 5 pessoas, auditoria WCAG.

## V3 — Arquitetura, Go, PostgreSQL, segurança, qualidade

**Veredito: GO.**

- Sete pacotes de domínio/plataforma novos; fronteiras verificadas; sem SQLite; sem Redis.
- 25 cenários de domínio + RLS + idempotência + migrações + backup passando.
- Protocolo S/X organizacional fechado e provado; 0 deadlocks e 0 sobreposições nos benchmarks HTTP.
- Outbox com lease em duas fases e finalização condicional.
- Race detector limpo.
- Ressalvas: rate limit local; CSP com `unsafe-inline`; sem p99.9; evidência de uma máquina.

Nenhuma objeção bloqueia M2 privado.

## V4 — Adversarial: premissas, abuso, release

**Veredito: GO CONDICIONAL; BLOQUEAR exposição pública.**

- Sem MFA; rate limit contornável com múltiplas instâncias; sem política de proxy confiável.
- Sem teste de abuso real da página pública.
- Token de gerenciamento é portador: vazamento por histórico/compartilhamento continua possível.
- E-mail duplicado é possível na janela pós-SMTP; não declarar exactly-once.
- Retenção de PII depende de parecer jurídico; sem job de expurgo.
- Acessibilidade não auditada.
- Benchmarks: p99 existe, p99.9 não; uma máquina; sem rede.
- P0 incompleto não é o mesmo que “produto pronto”.

O que bloquearia um release: expor admin/público sem MFA/rate limit distribuído/auditoria de a11y; declarar segurança integral; usar dados reais sem política.

## Divergências e resolução

| Tema | V1 | V2 | V3 | V4 | Resolução |
|---|---|---|---|---|---|
| Fechar o P0 agora | sim | sim (UX) | depende | não (risco) | Continuar M3 com foco em UIX-2/BKG-1 |
| MFA no MVP | talvez | sim | P1 | **sim antes de público** | P1, bloqueia exposição pública |
| Rate limit distribuído | não | não | ressalva | **sim se multi-instância** | Documentado; Redis não obrigatório → avaliar em M3 |
| Teste de navegador | sim | **sim** | sim | sim | Próximo passo obrigatório |
| Benchmarks suficientes | sim | não | sim | **não** | Complementar com HTTP e p99.9 em M3 |
| Nome | escolher | testar | indiferente | **não lançar sem busca** | Decisão do proprietário |

## Convergências

- M2 é tecnicamente sólido no núcleo.
- Não é produção.
- Acessibilidade e navegador precisam ser testados.
- O P0 não está completo.
- Nenhuma homologação humana foi feita.

## Parecer consolidado

**PRONTO COM RESSALVAS** para homologação de M2. G9 permanece pendente.
