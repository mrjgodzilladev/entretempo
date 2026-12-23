# 12 — Experiência Administrativa (G7, Frente L)

**Direção recuperada**: Sinal (`phase-zero/19-visual-proposals.md`,
`ah-gov-001/12-DESIGN-EXPLORATION.md`). Mantidos o branco, grafite, sinal
vermelho, azul de link, verde de confirmado, a grotesca + mono para horários e a
régua de 1 px. O admin é agenda, não dashboard.

## 1. Entregável

`preview/admin.html` — protótipo navegável, autocontido, com dados sintéticos.
Capturas: `preview/screenshots/admin-day.png` (1280×800),
`admin-week.png` e `admin-mobile.png` (390×844).

## 2. Telas e estados prototipados

| Tela | Conteúdo |
|---|---|
| Agenda diária | linhas por horário: cliente, serviço, duração, estado; livre; bloqueio; cancelada; conflito |
| Agenda semanal | tabela por dia com pílulas de reserva/bloqueio/conflito |
| Detalhe da reserva | drawer com cliente, serviço, quando, profissional, estado/versão, contato |
| Ações contextuais | reagendar, cancelar (desabilitadas em estado terminal), fechar |
| Conflito | banner e destaque de duas reservas sobrepostas |
| Bloqueio | botão e mensagem de que bloqueio + ocupação são gravados na mesma transação |
| Serviços | cards com duração, buffers, profissionais, arquivamento/histórico |
| Equipe | papéis e fuso por pessoa |
| Clientes | busca por nome/e-mail |
| Configurações | fuso, antecedência, horizonte, janela de cancelamento, reagendamentos (com aviso de que a regra não é aplicada no código atual) |

Não há métricas inventadas, cards decorativos ou gráficos sem função.

## 3. Densidade, leitura e teclado

- Grade fixa de colunas no desktop (hora · cliente · serviço · duração · estado · ação); no mobile vira lista com rótulos via CSS grid areas.
- Horários e IDs em monoespaçada tabular; nomes em peso 600.
- Foco visível; skip link; drawer recebe foco no botão de fechar; **Escape** fecha e devolve o foco; `aria-hidden` acompanha o estado.
- Navegação lateral com `aria-current="page"`; visão dia/semana com `aria-pressed`.
- `aria-live` nas notificações de ações simuladas.
- Confirmações proporcionais ao risco: cancelamento é simulado com aviso claro; nada é destrutivo no protótipo.
- `prefers-reduced-motion` desliga a transição do drawer.

## 4. Acessibilidade medida

**Lighthouse (snapshot, desktop)**: Acessibilidade **100**, Boas práticas
**100**, SEO **100**. Relatórios em `evidence/lighthouse-admin/`. É auditoria
automatizada (axe-core via Lighthouse), não teste manual com leitor de tela.

## 5. Navegação testada em navegador real

Abrir reserva A → drawer aberto com foco em Fechar → Escape → drawer fechado →
visão semanal alternada → layout mobile. Sem erros de console.

## 6. Comparação com os conselhos (V2 UX)

- **A favor**: densidade adequada, estado por texto + cor, teclado, mobile, sem dashboard genérico.
- **Contra**: protótipo estático; não há arrastar/soltar, edição inline, filtros combinados, nem teste com operador real.
- **Pendente**: teste de tarefas com 5–8 responsáveis de estabelecimento, leitor de tela e zoom 200%.

## 7. Limitações

- Não conecta à API real; ações são simulações rotuladas.
- Agenda diária/semanal visual do **produto** continua PENDENTE (UIX-2); este é um protótipo de design, não a implementação.
- Identidade não homologada.

## 8. Conclusão

Direção Sinal refinada em protótipo navegável, denso e acessível automaticamente.
A agenda administrativa do produto segue pendente; o protótipo serve para decisão de design, não para operação.
