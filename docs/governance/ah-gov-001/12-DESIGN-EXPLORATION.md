# 12 — Design Exploration (G5)

Duas direções candidatas, **não homologadas** (D8). Protótipos de baixa fidelidade, sem logo. Nenhuma interface de concorrente foi copiada.

## Princípios

1. O tempo é o herói: data e hora juntas, fuso sempre rotulado.
2. Uma decisão por tela no público.
3. Admin é agenda, não dashboard.
4. Mobile-first no público; teclado-first no admin.
5. Estado nunca só por cor.

---

## Direção A — “Sinal”

Conceito: instrumento de precisão. Denso, escaneável, tipografia grotesca + mono para horários.

### Tokens

| Token | Valor |
|---|---|
| `--bg` | `#FFFFFF` |
| `--ink` | `#111214` (18,74:1) |
| `--muted` | `#5B6166` (6,28:1) |
| `--signal` | `#C6321F` (5,42:1) |
| `--link` | `#1F4FC4` (7,06:1) |
| `--ok` | `#0B6B3A` (6,61:1) |
| `--line` | `#D9DCDF` |
| Tipo display | Inter Tight 600, 32/36 |
| Tipo corpo | Inter Tight 400, 16/24 |
| Tipo dado | IBM Plex Mono 400, 14/20 |
| Espaço | 4/8/12/16/24/32 |
| Raio | 4 px |
| Movimento | 120 ms ease-out |

### Público — mobile (320–480 px)

```
┌──────────────────────────────┐
│ AURORA STUDIO          PT-BR │
│ São Paulo · UTC−03           │
├──────────────────────────────┤
│ 1 · SERVIÇO                  │
│ ┌──────────────────────────┐ │
│ │ Consultoria       60 min │ │
│ │ Sessão            45 min │ │
│ └──────────────────────────┘ │
│ 2 · PROFISSIONAL             │
│  [ Ana ]  [ Bruno ]          │
│ 3 · DATA E HORA              │
│  ◀ dezembro 2026 ▶          │
│  seg 22   09:00  10:00  14:00 │
│  ter 23   09:00  11:00        │
│  Seu fuso: America/Sao_Paulo  │
│  Profissional: Europe/Lisbon │
│ ┌──────────────────────────┐ │
│ │        Continuar         │ │
│ └──────────────────────────┘ │
└──────────────────────────────┘
```

### Admin — desktop (≥ 1024 px)

```
┌────────────┬─────────────────────────────────────────────────┐
│ AH         │ 22 dez 2026 · segunda   [dia] [semana] [Ana v]  │
│ Agenda     │─────────────────────────────────────────────────│
│ Serviços   │ 09:00 │ Ana Fictícia   │ Corte    │ 60 │ conf. │
│ Equipe     │ 10:00 │ ░░ almoço ░░                              │
│ Clientes   │ 10:30 │ Bruno Fictício │ Consulta │ 30 │ conf. │
│ Saúde      │ 11:00 │ — livre —                                 │
│            │ 11:30 │ Carla Fictícia │ Sessão   │ 90 │ ⚠     │
│ [+ reserva]│       │ conflito: reagendar ou manter             │
└────────────┴─────────────────────────────────────────────────┘
```

### Acessibilidade
- Foco: anel de 2 px `--link` com offset 2 px.
- Alvos ≥ 44×44 px no público; ≥ 24×24 no admin.
- Slots são botões com `aria-pressed`; a data usa `<time datetime>`.
- Tabela da agenda com `<th scope>`; no mobile vira lista com rótulos.
- Contraste AA em todos os pares de texto (tabela adiante).

---

## Direção B — “Papel & Tinta”

Conceito: caderno de compromissos bem cuidado. Editorial, quente, humano.

### Tokens

| Token | Valor |
|---|---|
| `--paper` | `#F7F3EA` |
| `--ink` | `#1E1B16` (15,50:1) |
| `--muted` | `#6B5F52` (5,60:1) |
| `--terracotta` | `#9C4527` (5,76:1) |
| `--forest` | `#2F4B3A` (8,67:1) |
| `--sand` | `#DED3BF` |
| Tipo display | Fraunces 500, 34/38 |
| Tipo corpo | Source Sans 3 400, 17/26 |
| Espaço | 6/10/16/24/36 |
| Raio | 2 px (quase reto) |
| Movimento | 160 ms ease |

### Público — mobile

```
┌──────────────────────────────┐
│ Estúdio Aurora               │
│ ──────────────────────────── │
│ terça, 22 de dezembro        │
│                              │
│ Escolha um serviço           │
│ ○ Consultoria inicial · 60m  │
│ ● Sessão de acompanh. · 45m  │
│                              │
│ Horários                     │
│ [ 09:00 ] [ 10:00 ] [ 14:00 ] │
│ [ 15:00 ] [ 16:00 ]           │
│                              │
│ No seu fuso · ver outro      │
│ ┌──────────────────────────┐ │
│ │        Reservar          │ │
│ └──────────────────────────┘ │
└──────────────────────────────┘
```

### Admin

```
┌─────────────────────────────────────────────────────────────┐
│ Bom dia, Fictícia(o)          terça, 22 de dezembro de 2026 │
│ Hoje: 6 reservas · próximo 14:00                            │
│ ─────────────────────────────────────────────────────────── │
│ [+ nova reserva]   [bloquear horário]   [Ana Fictícia  v]   │
│                                                             │
│ 14:00  Carla Fictícia   Sessão     90 min   confirmada       │
│ 15:30  Bruno Fictício   Consulta   30 min   confirmada       │
│ 16:00  Ana Fictícia     Corte      60 min   ⚠ conflito       │
└─────────────────────────────────────────────────────────────┘
```

### Acessibilidade
- Serifada apenas em títulos; corpo sans para leitura.
- Contraste AA em todos os pares.
- Foco visível com sublinhado além da cor.
- Áreas de toque 44 px.
- Papel texturizado, se houver, deve ser CSS sutil e não prejudicar contraste.

---

## Contraste medido (WCAG)

| Direção | Par | Razão | Nível |
|---|---|---:|---|
| Sinal | texto/branco | 18,74:1 | AA/AAA |
| Sinal | muted/branco | 6,28:1 | AA |
| Sinal | signal/branco | 5,42:1 | AA |
| Sinal | link/branco | 7,06:1 | AA |
| Sinal | ok/branco | 6,61:1 | AA |
| Papel | texto/papel | 15,50:1 | AA/AAA |
| Papel | muted/papel | 5,60:1 | AA |
| Papel | terracotta/papel | 5,76:1 | AA |
| Papel | forest/papel | 8,67:1 | AA |

Cálculo WCAG 2.x de luminância relativa. Texto grande tem requisito 3:1; todos passam no requisito normal (4,5:1).

## Responsividade

| Faixa | Público | Admin |
|---|---|---|
| 320–479 | uma coluna; slots em chips; botão fixo no rodapé | lista vertical |
| 480–767 | uma coluna; calendário compacto | agenda em lista |
| 768–1023 | duas colunas (serviço + horário) | tabela por dia |
| ≥ 1024 | coluna central 640 px | sidebar + semana |

## Testes de teclado e leitor de tela (planejados, não executados)

- Ordem de foco = ordem visual; skip link; foco preso em modal; retorno ao elemento de origem.
- Slots: setas movem, Enter seleciona, Escape fecha.
- Anúncio de mudança de data via `aria-live="polite"`.
- Mensagens de erro associadas por `aria-describedby`.

## Não executado

- Protótipo navegável em navegador.
- Teste com 5 pessoas.
- Auditoria com leitor de tela (NVDA/VoiceOver).
- Teste de zoom 200%.
- Logo ou identidade homologada.

## Veredito

Duas direções coerentes. **Sinal** é a mais forte para o admin e para acessibilidade; **Papel & Tinta** comunica melhor acolhimento no público. A combinação (tokens comuns, Sinal no admin, Papel & Tinta no público) é a hipótese a prototipar primeiro. Nenhuma decisão está homologada.
