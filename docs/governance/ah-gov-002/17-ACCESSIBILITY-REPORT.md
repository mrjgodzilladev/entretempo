# 17 — Accessibility Report

**Escopo**: console Svelte experimental (`web/src/App.svelte`) e direções visuais documentadas. Não é auditoria WCAG.

## 1. Revisão estática realizada

| Critério | Situação |
|---|---|
| HTML semântico | `main`, `header`, `section`, `h1/h2/h3`, `label`, `button`, `dl` |
| Labels associadas | inputs dentro de `<label>` |
| Botões reais | `<button>` para ações; sem `div` clicável |
| Estado de seleção | `aria-pressed` nos slots |
| Mensagens dinâmicas | `aria-live="polite"` em carregamento/aviso; `role="alert"` em erro |
| Foco visível | `:focus-visible` com outline 2 px |
| Contraste | pares Sinal/Papel & Tinta medidos: todos ≥ 4,5:1 (ver `12-DESIGN-EXPLORATION.md` da Phase Zero e `12-DESIGN-EXPLORATION.md` desta operação) |
| Cor não é o único indicador | status tem texto; slot selecionado tem `aria-pressed` e mudança de fundo |
| Movimento reduzido | `prefers-reduced-motion` no CSS |
| Responsividade | `clamp()`, flex-wrap, largura fluida |
| Zoom 200% | **não testado** |
| Teclado | **não testado em navegador** |
| Leitor de tela | **não testado** |
| axe/Lighthouse | **não executado** |
| Mobile real | **não testado** |

## 2. Riscos conhecidos

1. Inputs com `min-width: 12rem` podem gerar overflow em 320 px; não verificado.
2. O console não tem `skip link`.
3. Mensagens de erro não são associadas a campos específicos (`aria-describedby`).
2. O seletor de organização é um campo de texto (slug), não um combobox com anúncio.
3. A tabela de agenda/admin não existe na UI; só a API.
4. A página pública final (não o console) não foi prototipada em navegador.

## 3. O que não foi feito

- Teste manual com teclado (Tab/Shift+Tab/Enter/Escape).
- Leitor de tela (NVDA/VoiceOver).
- Teste com pessoas com deficiência.
- Auditoria automatizada (axe, Lighthouse).
- Teste de contraste computado no navegador (o cálculo foi estático).
- Zoom 200% e texto grande.
- Dispositivos móveis reais.

## 4. Veredito

**PARCIAL / NÃO AUDITADO.** Há boas práticas estruturais, mas nenhuma evidência de conformidade WCAG 2.2 AA. Não declarar acessibilidade aprovada.

## 5. Próximos passos

1. Adicionar skip link e `aria-describedby` nos erros.
2. Rodar axe/Lighthouse no navegador.
3. Teste de teclado e leitor de tela.
4. Teste com zoom 200% e 320 px.
5. Corrigir o que for encontrado e reexecutar.
