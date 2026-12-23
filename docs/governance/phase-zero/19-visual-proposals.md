# 19 — Propostas visuais (G5)

Três direções originais. Nenhuma copia layout, cor ou componente de concorrente. São especificações de design, não implementação.
Princípios transversais:

1. **O tempo é o herói**: data e hora sempre juntas, fuso sempre rotulado, 24 h no admin e formato local no público.
2. **Uma decisão por tela** no fluxo público: serviço → profissional (se necessário) → horário → dados mínimos → confirmação.
3. **Admin é agenda, não dashboard**: sem cards decorativos nem métricas inventadas.
4. **Mobile-first** no público, **teclado-first** no admin.
5. Contraste AA, foco visível, `prefers-reduced-motion`.

---

## Direção 1 — “Papel & Tinta”

Conceito: um caderno de compromissos bem cuidado. Editorial, humano, profissional sem ser corporativo.

- **Paleta**: papel `#F7F3EA`, tinta `#1E1B16`, terracota `#B4552D` (ação), verde-floresta `#2F4B3A` (sucesso), areia `#DED3BF` (bordas).
- **Tipografia**: display serifada (ex.: Fraunces) para títulos; sans humanista (ex.: Source Sans 3) para corpo; números tabulares.
- **Forma**: cantos quase retos (4 px), filetes de 1 px, sombras quase inexistentes, bastante margem.
- **Movimento**: transição de página suave, sem bounce.

Página pública:
```
┌────────────────────────────────────────────┐
│  Estúdio Aurora                 [idioma]   │
│  ────────────────────────────────────────  │
│                                            │
│  Escolha um serviço                        │
│  ( ) Consultoria inicial · 60 min          │
│  ( ) Sessão de acompanhamento · 45 min      │
│                                            │
│  [ Continuar ]                             │
│                                            │
│  Horários no seu fuso: America/Sao_Paulo    │
│  Profissional: Europe/Lisbon               │
└────────────────────────────────────────────┘
```

Admin:
```
┌───────────────┬──────────────────────────────────────────┐
│ segunda 22    │ 09:00  Ana Fictícia    Corte     60 min   │
│ [dia] [semana]│ 10:00  ── almoço ──                      │
│ profissional  │ 10:30  Bruno Fictício  Consulta  30 min   │
│ [todos    v]  │ 11:00  (livre)                           │
│               │ 11:30  Carla Fictícia  Sessão    90 min   │
└───────────────┴──────────────────────────────────────────┘
```

Riscos: serifada pode dificultar leitura em telas pequenas; usar serif só em títulos.

---

## Direção 2 — “Sinal”

Conceito: instrumento de precisão. Suíço, denso, escaneável. O horário é o maior elemento da tela.

- **Paleta**: branco `#FFFFFF`, grafite `#111214`, cinza `#6B7075`, sinal vermelho `#E5482D` (ação/conflito), azul `#2156D6` (links), verde `#0F7B4F` (confirmado).
- **Tipografia**: grotesca (ex.: Inter Tight) + mono (IBM Plex Mono) para horários, IDs e diagnósticos.
- **Forma**: grid rígido, bordas 1 px, sem sombra, tabelas e réguas.
- **Movimento**: mínimo; foco em estados.

Página pública:
```
┌────────────────────────────────────────────┐
│ AURORA STUDIO                    UTC-03    │
│                                            │
│  09:00  ─  10:00  ─  11:00  ─  14:00        │
│   ●        ○         ●         ○           │
│                                            │
│  Serviço: Consultoria · 60 min             │
│  Seu fuso: Sao Paulo (UTC-03)               │
│  [ Reservar 09:00 ]                        │
└────────────────────────────────────────────┘
```

Admin:
```
┌────────────────────────────────────────────────────────┐
│ 22 DEZ 2026 · SEGUNDA · [dia] [semana] [profissional v] │
│ ────────────────────────────────────────────────────── │
│ 09:00 │ Ana Fictícia    │ Corte      │ 60 │ confirmado  │
│ 10:00 │ ▓▓ ALMOÇO ▓▓                            │
│ 10:30 │ Bruno Fictício  │ Consulta   │ 30 │ confirmado  │
│ 11:00 │ — livre —                               │
│ 11:30 │ Carla Fictícia  │ Sessão     │ 90 │ ⚠ conflito  │
└────────────────────────────────────────────────────────┘
```

Riscos: pode parecer frio para estética/bem-estar; mitigar com tipografia generosa e microcopy humano.

---

## Direção 3 — “Janela”

Conceito: uma janela aberta para o dia. Suave, acolhedor, mas sem infantilizar. Bom para estúdios, professores e serviços pessoais.

- **Paleta**: marfim `#FBFAF6`, sálvia `#7C8F7A`, argila `#C98B6B`, céu `#A9C4D6`, carvão `#22262A`.
- **Tipografia**: sans geométrica amigável (ex.: Figtree) com títulos semibold; números com tracking levemente aberto.
- **Forma**: raio 12–16 px, chips, divisórias suaves, ilustração linear própria (opcional).
- **Movimento**: entrada de slots em fade+rise de 120 ms; respeitar reduced motion.

Página pública:
```
┌────────────────────────────────────────────┐
│  ┌──────────────────────────────────────┐  │
│  │  Estúdio Aurora                      │  │
│  │  terça, 22 de dezembro               │  │
│  └──────────────────────────────────────┘  │
│                                            │
│  [ 09:00 ] [ 10:00 ] [ 11:00 ] [ 14:00 ]   │
│  [ 15:00 ] [ 16:00 ]                       │
│                                            │
│  Horários no seu fuso · ver outro fuso      │
│  [ Continuar ]                             │
└────────────────────────────────────────────┘
```

Admin:
```
┌────────────────────────────────────────────┐
│  Boa tarde, Sr(a). Fictício(a)              │
│  Hoje: 6 reservas · próximo 14:00           │
│  ─────────────────────────────────────     │
│  [ + nova reserva ]  [ bloquear horário ]   │
│  14:00  Carla Fictícia  Sessão 90 min       │
│  15:30  Bruno Fictício  Consulta 30 min     │
└────────────────────────────────────────────┘
```

Riscos: virar “fofo demais”; limitar raios e cores pastel no admin.

---

## Comparação

| Critério | Papel & Tinta | Sinal | Janela |
|---|---|---|---|
| Público | quente, confiável | preciso, rápido | acolhedor |
| Admin denso | médio | **forte** | fraco |
| Mobile | bom | **forte** | bom |
| Identidade | alta | alta | média |
| Risco | legibilidade | frieza | infantilização |

Proposta preliminar: **Sinal** para o admin e **Papel & Tinta** ou **Janela** para o público, mantendo um sistema de tokens comum. A escolha é do proprietário (G5/G7).

## Acessibilidade (a validar na implementação)

- Contraste mínimo 4,5:1 para texto; 3:1 para componentes.
- Foco visível com anel de 2 px e offset.
- Áreas de toque ≥ 24×24 px (WCAG 2.2) e alvo preferencial 44×44.
- Ordem de foco = ordem visual; modais com foco preso e retorno.
- Não depender só de cor para estado (usar ícone + texto).
- Texto redimensionável a 200% sem perda.
- Tabelas da agenda com cabeçalhos e navegação por teclado.
