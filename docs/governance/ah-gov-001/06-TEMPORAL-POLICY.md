# 06 — Temporal Policy (G3)

**Scripts**: `evidence/lab/06-temporal.sql`, `evidence/lab/temporal_cases.py`
**Logs**: `evidence/logs/06-temporal.log`, `evidence/logs/06-temporal-python.log`

## 1. Decisões mantidas

| Contexto | Gap (horário inexistente) | Fold (horário ambíguo) |
|---|---|---|
| Geração de slots | **descartar** | **enumerar as duas ocorrências**, rotuladas por offset |
| Janela recorrente que cruza a transição | **truncar** ao trecho existente | **unir** as ocorrências |
| Entrada manual no admin | **rejeitar** com horários válidos próximos | **exigir escolha explícita** do offset |
| Reserva existente | não se aplica (instante) | não se aplica |
| Exibição | rotular | mostrar offset em cada opção |
| Mudança de fuso do profissional | regras futuras no novo fuso | idem |

## 2. Fusos sazonais e não sazonais (T1)

| Fuso | Janeiro | Julho | Sazonal? |
|---|---|---|---|
| America/Sao_Paulo | −03:00 | −03:00 | não |
| Europe/Lisbon | 00:00 | +01:00 | sim |
| America/New_York | −05:00 | −04:00 | sim |
| Asia/Kathmandu | +05:45 | +05:45 | não (fracionário) |
| Australia/Eucla | +08:45 | +08:45 | não (fracionário) |
| America/St_Johns | −03:30 | −02:30 | sim (fracionário) |

## 3. Gap e fold (T2 + Python)

| Caso | PostgreSQL | Python fold=0 / fold=1 |
|---|---|---|
| NY gap 2026-03-08 02:30 | 07:30Z (roundtrip 03:30, diferente) | 07:30Z / 06:30Z |
| NY fold 2026-11-01 01:30 | 06:30Z (EST) | 05:30Z / 06:30Z |
| Lisboa gap 2026-03-29 01:30 | 01:30Z (roundtrip 02:30) | 01:30Z / 00:30Z |
| Lisboa fold 2026-10-25 01:30 | 01:30Z (WET) | 00:30Z / 01:30Z |
| São Paulo 2026-03-08 02:30 | 05:30Z (existe) | igual |
| Kathmandu 02:30 | 20:45Z do dia anterior | igual |

O `roundtrip_equal = false` identifica gaps de forma robusta no PostgreSQL. Fold não é detectável só pelo roundtrip: é preciso comparar os dois offsets candidatos.

## 4. O achado mais importante: round-trip não é identidade no fold

Teste de propriedade: para **cada hora de 2026** em cada fuso, `(instante → local → instante)`.

| Fuso | Instantes checados | Divergências |
|---|---:|---:|
| America/Sao_Paulo | 8.760 | 0 |
| Asia/Kathmandu | 8.760 | 0 |
| Australia/Eucla | 8.760 | 0 |
| America/New_York | 8.760 | **1** |
| Europe/Lisbon | 8.760 | **1** |
| America/St_Johns | 8.760 | **1** |

A divergência é a hora repetida do fall-back: o instante 05:00Z (EDT) vira 01:00 local e, ao voltar, resolve para 06:00Z (EST). Consequência de projeto:

- **Nunca** reconstruir um instante a partir de horário de parede para validar ou recuperar reservas.
- Armazenar o instante; se precisar exibir/editar o horário local de uma reserva no fold, carregar também o offset ou o `fold` explícito.
- Testes de “round-trip” devem excluir a hora do fold ou comparar com o offset armazenado.

## 5. Adjacência (T4)

`[09:00,10:00)` e `[10:00,11:00)` → `overlaps = false`, `adjacent = true`. O motor usa intervalos semiabertos em todo lugar.

## 6. Reserva atravessando fall-back (T5)

```
during = [2026-11-01 00:30-04, 2026-11-01 03:30-05)
duração absoluta = 04:00:00
delta de relógio = 03:00:00
```

A duração do serviço é absoluta (minutos); a UI mostra ambos quando o intervalo cruza transição.

## 7. Regras recorrentes e exceções

- Cálculo em horário de parede por data local; conversão por janela (nunca offset fixo da semana).
- Ordem: regra semanal → feriado (zera) → exceção indisponível (subtrai) → exceção extra (soma).
- Janela que cruza spring-forward: `01:00–04:00` vira `[06:00Z, 08:00Z)` (2 h absolutas para 3 h de parede).
- Janela que cruza fall-back: `01:00–03:00` vira `[05:00Z, 08:00Z)` (3 h absolutas para 2 h de parede).
- Slots ambíguos: `01:30` no fold gera `05:30Z` **e** `06:30Z`, ambos válidos e distintos.
- Slots inexistentes: `02:30` no gap não é gerado.

## 8. Mudança de fuso do profissional

- Reservas mantêm instante e snapshot IANA.
- Regras semanais passam a valer no novo fuso a partir da data da mudança.
- Admin mostra snapshot e fuso atual; se diferirem, aviso.
- Nenhuma reserva é movida silenciosamente; mover é reagendamento auditado.

## 9. Critérios de aceitação

1. Nenhum slot gerado cai em gap.
2. Slot em fold é duplicado por offset, não escolhido silenciosamente.
3. Entrada manual em gap é rejeitada; em fold exige escolha.
4. Round-trip de instantes armazenados não é usado como validação no fold.
5. Janela recorrente que cruza transição tem duração absoluta esperada.
6. Offsets fracionários preservados.
7. Mudança de fuso não altera `start_at`/`end_at` existentes.
8. Adjacência semiaberta.

## 10. Limitações

- O gerador completo de disponibilidade ainda não foi implementado; a POC validou conversões e propriedades.
- tzdata pode mudar; a implementação deve fixar/atualizar e testar transições conhecidas.
- Nenhum teste com fuso de offset não inteiro em regra semanal completa.

## 11. Veredito

Política explícita, testável e conservadora. A descoberta de que o round-trip falha no fold é um requisito de implementação, não um detalhe.
