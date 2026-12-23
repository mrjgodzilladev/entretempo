# 11 — Experiência Pública (G7, Frente K)

**Direção recuperada**: Papel & Tinta (`phase-zero/19-visual-proposals.md`,
`ah-gov-001/12-DESIGN-EXPLORATION.md`). Nenhuma decisão anterior foi descartada:
os tokens de papel, tinta, terracota, floresta e areia foram mantidos, com
tipografia serifada apenas em títulos e sans no corpo.

## 1. Entregável

`preview/public.html` — protótipo navegável, autocontido (HTML/CSS/JS local, sem
backend, sem fontes externas, sem ativos de terceiros), com dados sintéticos e
aviso visível de que **nada é real**.

Capturas: `preview/screenshots/public-mobile.png` e
`public-manage-reschedule.png` (390×844, Chromium via Playwright).

## 2. Fluxo e estados prototipados

1. Escolha de serviço (3 opções, duração visível).
2. Escolha de profissional (chips acessíveis com `aria-pressed`).
3. Data + grade de horários; horário já reservado aparece desabilitado e riscado.
4. Resumo com serviço, profissional, data, hora e fuso.
5. Dados mínimos (nome e e-mail), com erro de validação associado.
6. Confirmação com código de gestão sintético e prazo de cancelamento.
7. Gestão: cancelar e reagendar, com estados terminais.
8. Estados de demonstração: sem disponibilidade, falha de rede, horário tomado por outra pessoa.

Não há cadastro de conta do cliente. O caminho é: serviço → profissional (se
previsto) → horário → dados mínimos → confirmação.

## 3. O que a tela comunica

- **Serviço** e **duração** em cada opção.
- **Data** e **hora** juntas no resumo.
- **Fuso** do profissional em texto, além do fuso do navegador no cabeçalho.
- **Condições**: janela de cancelamento de 24 h, marcada como demonstração.
- **Disponibilidade não é garantia**: o texto do estado "horário tomado" diz que
  o servidor revalida no commit.

## 4. Acessibilidade e navegação

- HTML semântico (`main`, `section`, `fieldset`/`legend`, `dl`, `time`), todos os campos rotulados.
- Foco visível de 2 px com offset; alvos ≥ 44 px; contraste dos pares do documento de design (AA).
- `aria-live` para seleção de horários, erro e aviso; `role="alert"` no erro.
- Estado nunca só por cor: texto + atributo (`aria-pressed`, `disabled`, riscado).
- `prefers-reduced-motion` respeitado.
- Layout mobile-first, testado em viewport 390×844.

**Lighthouse (snapshot, mobile)**: Acessibilidade **100**, Boas práticas **100**,
SEO **100**. `axe-core` é o motor de acessibilidade do Lighthouse; não foi uma
auditoria manual com leitor de tela. Relatórios em `evidence/lighthouse-public/`.

## 5. Teste de navegação executado

Fluxo inteiro clicado em navegador real: serviço → profissional → horário →
resumo → confirmação → gestão → reagendamento → estado sem disponibilidade.
Resultado: todas as transições funcionaram, sem erro de console. Não houve
teste com pessoas, leitor de tela (NVDA/VoiceOver), zoom 200% ou teclado real
além do foco programático.

## 6. Limitações

- Protótipo estático: não chama a API real e não reserva nada.
- Sem teste com 5 pessoas (protocolo em `14-HUMAN-RESEARCH-PROTOCOL.md`).
- Sem auditoria manual de acessibilidade; apenas automatizada.
- Sem identidade visual homologada; o nome "Estúdio Aurora" é fictício.

## 7. Conclusão

A direção Papel & Tinta foi refinada em um protótipo navegável e acessível
automaticamente. A decisão de identidade continua humana e pendente (D8).
