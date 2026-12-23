# 13 — Conselhos V1–V4 (G-A8)

> **Aviso**: lentes simuladas por mim, formuladas independentemente e depois
> confrontadas. Não são pessoas reais, não votaram e não homologam nada. Não há
> notas numéricas: o que mudou em relação à R2 é indicado com evidência.

## V1 — Estratégia e prontidão de M2

**Parecer: GO CONDICIONAL para homologação privada; preparar M3 sem iniciar.**

- Evidências: reagendamento recuperável implementado, limite aplicado, limitador compartilhado opcional, worker operacional com heartbeat, retenção com comando, RLS de identidade documentada.
- Riscos: P0 ainda incompleto (agenda admin visual, página pública final, conclusão/no-show); mercado não validado; sem MFA.
- Objeções: homologar tecnicamente não é lançar; o produto não está pronto para público.
- Confiança: média.
- Condições: proprietário revisar as ressalvas, decidir políticas de retenção/reagendamento e autorizar M3 explicitamente.

## V2 — Impacto das regras e erros na experiência

**Parecer: GO CONDICIONAL.**

- Evidências: recuperação de resposta perdida evita cliente preso; limite retorna 409 claro; token inválido 404; sem vazamento de SQL; previews complementares em `preview/`.
- Riscos: o cliente não vê quantos reagendamentos restam; o token ainda viaja na URL; a agenda administrativa do produto não existe (só protótipo); erros de banco agora 503 genéricos.
- Objeções: "409 reschedule limit reached" é técnico; faltam microcopy e ação de contato.
- Confiança: média.
- Condições: teste com 5–8 pessoas, tela de agenda, contador de limite e mensagem acionável.

## V3 — Arquitetura, concorrência, persistência e segurança

**Parecer: GO.**

- Evidências: suíte completa e race limpos; 100 concorrentes → 1 vencedora; EXCLUDE rejeita 23P01; idempotência de reagendamento com 20 retries concorrentes → `reschedule_count=1`; worker com 5 processos simulados → 10 entregas sem duplicata; backup/restore R2.
- Riscos: evidência de uma máquina; RLS ausente em credenciais; limitador compartilhado adiciona latência; at-least-once no outbox.
- Objeções: nenhum teste finito prova ausência universal de deadlock.
- Confiança: alta no escopo testado, média em operação real.
- Condições: antes de público, MFA/rate limit/retenção; nada bloqueia o regime privado.

## V4 — Contraponto adversarial

**Parecer: GO CONDICIONAL para homologação privada; NO-GO para público.**

- Evidências: recuperação exige token antigo + chave; janela de 24h nominal sem expurgo automático; token em URL; fail-open do limitador; `app_user` legível pelo runtime; outbox duplica na janela pós-envio; retenção de PII sem prazo jurídico; admin bypass do limite.
- Riscos: exposição indevida se o token vazar; abuso se o limitador for contornado por múltiplas chaves/IPs; dados retidos além do necessário.
- Objeções aos outros: "PASS" é sobre o que foi medido; o que não foi medido continua aberto.
- Confiança: alta nos bloqueios; baixa na urgência relativa.
- Condições: MFA, política de retenção, rate limit adequado, auditoria manual de acessibilidade, decisão sobre token em URL.

## Contestação cruzada

| Tema | V1 | V2 | V3 | V4 | Síntese |
|---|---|---|---|---|---|
| Homologar M2 privado | sim | sim (técnico) | sim | condicional | **GO CONDICIONAL privado** |
| Exposição pública | não | não | ressalvas | **não** | **NO-GO** |
| Limitador PostgreSQL | opcional | indiferente | bom | **cuidado com contenção/fail-open** | opt-in por endpoint |
| Recuperação do reagendamento | positiva | positiva | segura | janela a limitar | aceitável com expurgo e rotação |
| Fechar P0 antes de M3 | sim | sim | depende | não | preparar, não iniciar M3 |
| RLS de identidade | não | não | ressalva | **importante** | E2/E4 em M3 |

## Opções comparadas

| Opção | Parecer | Fundamento |
|---|---|---|
| **Homologar M2 privadamente após correções** | **recomendada, condicional** | integridade e recuperação comprovadas; ressalvas declaradas |
| Manter M2 bloqueado | não justificada para privado | nenhuma falha crítica nova; bloqueio público já existe |
| Reduzir escopo autorizado | decisão humana | P0 já tem cortes D4 |
| Adiar funcionalidades operacionais não essenciais | sim | worker/limitador/retenção são opcionais por configuração |
| Preparar M3 sem iniciar | **sim** | critérios e protótipos existem; M3 não autorizado |

Divergências não foram resolvidas por consenso fabricado: V3 considera o núcleo
pronto no escopo testado; V4 mantém o bloqueio de exposição pública.
