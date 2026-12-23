# 14 — Especificação temporal (G3)

## 1. Conceitos

| Termo | Definição |
|---|---|
| **Instante** | ponto absoluto na linha do tempo (UTC) |
| **Horário local (wall time)** | data + hora sem fuso, ex.: `2026-03-08 02:30` |
| **Fuso** | identificador IANA com regras históricas, ex.: `America/New_York` |
| **Offset** | deslocamento em vigor naquele instante (ex.: `-05:00`); é derivado, não identidade |
| **Gap** | horário local inexistente na primavera (relógio salta) |
| **Fold** | horário local ambíguo no outono (relógio repete) |

## 2. Onde cada coisa é armazenada

| Dado | Tipo | Por quê |
|---|---|---|
| início/fim de reserva, bloqueio, evento | `timestamptz` | instante absoluto |
| fuso do profissional / organização | `text` IANA | regra completa, não offset |
| snapshot do fuso na reserva | `text` IANA | auditoria/exibição fiel |
| regras semanais | `smallint weekday` + `time` | horário de parede |
| exceções/feriados | `date` | dia local |
| duração/buffers | `integer` minutos | independe de fuso |
| exibição ao cliente | calculada | nunca persistida como verdade |

**Proibido:** coluna `utc_offset` como substituto de fuso; armazenar apenas `timestamp` local; somar `-03:00` fixo.

## 3. Resolução de horário local para instante

Pseudocódigo da camada temporal (única no domínio):

```
resolve(local_datetime, iana_zone, policy) -> list<instant>:
  candidates = ocorrências reais cujo wall time == local_datetime
  if len(candidates) == 1: return candidates
  if len(candidates) == 0:  # gap
      return []            # política MVP: descartar
  if len(candidates) == 2:  # fold
      return candidates    # política MVP: enumerar ambos, rotular offset
```

Nunca usar o default implícito da biblioteca para gap/fold.

## 4. Evidência de divergência entre bibliotecas (POC)

Mesmo horário de parede resolvido por três implementações:

| Caso | PostgreSQL 18.7 | Python 3.14 `zoneinfo` fold=0 / fold=1 | Go 1.27 `time.Date` |
|---|---|---|---|
| NY gap `2026-03-08 02:30` | `07:30Z` (volta como 03:30) | `07:30Z` / `06:30Z` | `06:30Z` (normaliza para 01:30) |
| NY fold `2026-11-01 01:30` | `06:30Z` (EST) | `05:30Z` (EDT) / `06:30Z` (EST) | `05:30Z` (EDT) |
| Lisboa gap `2026-03-29 01:30` | `01:30Z` | `01:30Z` / `00:30Z` | `01:30Z` |

**Conclusão:** confiar no default é um bug em potencial. A política tem de ser explícita e testada.

## 5. Disponibilidade recorrente e DST

Exemplo: regra semanal “segunda 09:00–12:00” em `America/New_York`.

- Em semanas normais: 09:00–12:00 local; em `America/New_York` isso é 13:00–16:00Z durante o EDT e 14:00–17:00Z durante o EST. O relógio local permanece 09:00–12:00; o offset muda.
- Na segunda após o spring forward, o relógio local existe normalmente (a transição ocorre no domingo); o instante UTC muda de offset.
- Se uma janela cruzar a transição (ex.: domingo 01:00–04:00), o trecho inexistente é truncado e o trecho repetido é unido.
- O cálculo é feito em horário local e convertido **por janela**, nunca por offset fixo da semana.

Ordem de aplicação das exceções: regra semanal → feriado (zera) → exceção indisponível (subtrai) → exceção extra (soma).

## 6. Reservas e DST

- Reserva que atravessa o fall-back: `[2026-11-01 00:30-04, 2026-11-01 03:30-05)` tem **4 h absolutas** e **3 h de relógio de parede**. A duração do serviço é absoluta (minutos); o display mostra ambos.
- Reserva que atravessa o spring-forward: 01:30→03:30 local tem 1 h absoluta e 2 h de parede.
- O armazenamento é o intervalo absoluto; a duração do serviço é aplicada em minutos absolutos.

## 7. Mudança de fuso do profissional

Procedimento:

1. Reservas existentes mantêm `start_at`/`end_at` e `provider_timezone_snapshot`.
2. Regras semanais passam a ser interpretadas no novo fuso a partir de `effective_from` (data da mudança).
3. O admin mostra a reserva no fuso snapshot e no fuso atual, com aviso se diferirem.
4. Nenhuma reserva é deslocada silenciosamente; se o profissional quiser mover, é um reagendamento auditado.
5. Bloqueios e janelas futuras já materializados? O MVP recalcula disponibilidade on-the-fly a partir das regras; não há materialização. Reservas já criadas permanecem.

## 8. Exibição

| Contexto | Fuso mostrado |
|---|---|
| Página pública | fuso do navegador do cliente (rótulo claro) + fuso do profissional |
| Confirmação/e-mail | profissional + cliente (quando detectável) |
| Agenda admin | profissional (padrão), com opção de organização |
| Logs/auditoria | UTC ISO-8601 |
| API | ISO-8601 com offset e campo `timezone` IANA |

## 9. Casos de teste obrigatórios

| ID | Caso |
|---|---|
| TZ-1 | mesmo instante exibido em São Paulo, Lisboa e Nova York |
| TZ-2 | gap NY e Lisboa |
| TZ-3 | fold NY e Lisboa |
| TZ-4 | offsets fracionários: Kathmandu +05:45, Eucla +08:45, St. John's −02:30/−03:30 |
| TZ-5 | virada de dia/mês/ano: `2026-01-01T02:30Z` = `2025-12-31 23:30` em São Paulo |
| TZ-6 | mudança de fuso do profissional não move instantes |
| TZ-7 | anti-padrão: 09:00 local em SP vs Lisboa gera instantes diferentes |
| TZ-8 | reserva atravessando fall-back (4 h absolutas / 3 h de parede) |
| TZ-9 | reserva atravessando spring-forward (1 h absoluta / 2 h de parede) |
| TZ-10 | adjacência semiaberta não se sobrepõe |
| TZ-11 | regra semanal cruzando a transição de DST |
| TZ-12 | exceção em data de feriado |
| TZ-13 | limite de antecedência calculado no instante, não no horário local |
| TZ-14 | profissional em offset fracionário |

## 10. Limitações

- A POC validou conversões e divergências de biblioteca, não o gerador completo de janelas.
- Bases de tzdata do sistema/linguagem podem divergir entre versões; a implementação deve fixar/atualizar tzdata e testar transições conhecidas.
- Mudanças legislativas futuras (ex.: fim do DST) exigem atualização da base e regressão.
