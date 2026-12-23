# 22 — Registro de riscos (G6)

Probabilidade/Impacto: Baixa/Média/Alta. Severidade = combinação qualitativa. Nenhum número é uma medição; são julgamentos a revisar.

| ID | Risco | Prob. | Impacto | Sev. | Mitigação | Gatilho de revisão | Status |
|---|---|---|---|---|---|---|---|
| R01 | Nome provisório colide com Appointment Hub LLC e não pode ser usado | Alta | Alto | Crítico | triagem de 10 nomes; busca de marca e domínio antes de lançar | decisão G2 | Aberto |
| R02 | Licença escolhida bloqueia adoção ou proteção comercial | Média | Alto | Alto | ADR-0004 com três opções | decisão G7 | Aberto |
| R03 | Stack escolhida gera retrabalho ou manutenção cara | Média | Alto | Alto | ADR-0003 comparado; decisão humana | após 1º marco | Aberto |
| R04 | Escopo do MVP grande demais atrasa o lançamento | Alta | Médio | Alto | P0 enxuto; P1 explícito; exclusões | revisão mensal | Aberto |
| R05 | Convoy de deadlocks sob contenção | Média | Alto | Alto | advisory lock por profissional; constraint de defesa; testes em CI | se latência p95 > alvo | **Mitigado parcial** |
| R06 | Bug silencioso de fuso/DST | Alta | Alto | Crítico | política explícita; testes de propriedade; snapshot IANA | qualquer incidente | Aberto |
| R07 | Abuso/spam da página pública | Alta | Médio | Alto | rate limit, idempotência, honeypot/CAPTCHA opcional | métrica de reservas inválidas | Aberto |
| R08 | Vazamento/retenção excessiva de PII | Média | Alto | Alto | minimização, retenção, redaction, tokens hasheados | revisão de privacidade | Aberto |
| R09 | E-mail não entrega (spam) | Alta | Médio | Alto | outbox + documentação SPF/DKIM/DMARC; diagnóstico | após beta | Aberto |
| R10 | Backup exposto ou restauração falha | Média | Alto | Alto | teste de restore; permissões; documentação | antes do beta | **Restore testado** |
| R11 | Baixa adoção | Alta | Alto | Crítico | cunha definida; entrevistas; diferenciação sentida | após beta | Aberto |
| R12 | Cal.diy (MIT) absorve o espaço | Alta | Médio | Alto | foco em equipe pequena + operação + correção; não competir em features | pesquisa trimestral | Aberto |
| R13 | Dependência comprometida | Baixa | Alto | Alto | lockfile, auditoria, minimização, SBOM | cada release | Aberto |
| R14 | Acessibilidade inadequada | Média | Médio | Médio | auditoria WCAG no M5 | antes do beta | Aberto |
| R15 | Provas apenas de banco não detectam bugs de aplicação | Alta | Médio | Alto | E2E no M3; testes HTTP no M2+ | fim de M3 | Aberto |
| R16 | Versão mínima do PostgreSQL incompatível | Baixa | Médio | Médio | fixar após teste da stack; CI matricial | implementação | Aberto |
| R17 | Agenda admin complexa demais | Média | Médio | Médio | protótipo + teste com usuários | M3 | Aberto |
| R18 | Falta de usuários reais para validar | Alta | Médio | Alto | proprietário recruta; não inventar usuários | G5/M6 | **Bloqueado** |
| R19 | Documentação desatualizada após implementação | Média | Médio | Médio | docs no mesmo PR; revisão de release | cada marco | Aberto |
| R20 | Operador do servidor tem acesso total (insider) | Alta | Alto | Alto | fora do modelo self-hosted; documentar criptografia de backup | decisão de produto | Aceito |
| R21 | Multi-tenancy adicionado por conveniência | Média | Alto | Alto | exclusão explícita; ADR nova obrigatória | qualquer pedido | Controlado |
| R22 | Complexidade temporal subestimada | Alta | Médio | Alto | biblioteca central única; testes de propriedade | M2 | Aberto |

## Top 5 para o proprietário decidir agora

1. R01 nome
2. R02 licença
3. R03 stack
4. R11/R12 posicionamento
5. R18 validação com usuários reais

Nenhum risco crítico é dado como resolvido.
