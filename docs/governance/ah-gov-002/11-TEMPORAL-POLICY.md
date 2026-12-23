# 11 — Temporal Policy (M2)

## 1. Representação

| Dado | Tipo | Regra |
|---|---|---|
| Instante de reserva/bloqueio/evento | `timestamptz` | absoluto |
| Fuso de organização/profissional | `text` IANA | nunca offset fixo |
| Snapshot do fuso na reserva | `text` IANA | mantém a interpretação original |
| Regra semanal | `time` local + `weekday` | horário de parede |
| Exceção/feriado | `date` | dia local |
| Duração/buffers | minutos inteiros | absoluto |

Um horário local **não** identifica um instante. O instante é sempre a autoridade.

## 2. Política para gap e fold

| Contexto | Gap | Fold |
|---|---|---|
| Geração de slots | descartar | enumerar as duas ocorrências, rotuladas por offset |
| Janela recorrente | truncar | unir ocorrências |
| Entrada manual | rejeitar com horários próximos | exigir escolha explícita do offset |
| Reserva existente | não se aplica | não se aplica |

Justificativa: no gap não existe instante; no fold existem dois. Escolher silenciosamente é o defeito que a POC documentou em PostgreSQL, Go e Python.

## 3. Evidência desta operação

Logs: `evidence/logs/06-temporal.log` e `06-temporal-python.log`.

### Fusos sazonais e não sazonais

| Fuso | Janeiro | Julho | Sazonal |
|---|---|---|---|
| America/Sao_Paulo | −03:00 | −03:00 | não |
| Asia/Kathmandu | +05:45 | +05:45 | não |
| Australia/Eucla | +08:45 | +08:45 | não |
| Europe/Lisbon | 00:00 | +01:00 | sim |
| America/New_York | −05:00 | −04:00 | sim |
| America/St_Johns | −03:30 | −02:30 | sim |

### Gap/fold

| Caso | PostgreSQL | Python fold=0 / fold=1 |
|---|---|---|
| NY gap 02:30 | 07:30Z (roundtrip 03:30) | 07:30Z / 06:30Z |
| NY fold 01:30 | 06:30Z | 05:30Z / 06:30Z |
| Lisboa gap 01:30 | 01:30Z (roundtrip 02:30) | 01:30Z / 00:30Z |
| Lisboa fold 01:30 | 01:30Z | 00:30Z / 01:30Z |
| São Paulo 02:30 | 05:30Z (existe) | igual |

### Achado crítico: round-trip não é identidade no fold

`(instante → local → instante)` para cada hora de 2026:

| Fuso | Checados | Divergências |
|---|---:|---:|
| America/Sao_Paulo | 8.760 | 0 |
| Asia/Kathmandu | 8.760 | 0 |
| Australia/Eucla | 8.760 | 0 |
| America/New_York | 8.760 | **1** |
| Europe/Lisbon | 8.760 | **1** |
| America/St_Johns | 8.760 | **1** |

A divergência é a hora repetida do fall-back. Consequência: **nunca reconstruir um instante a partir do horário de parede** para validar ou recuperar reservas. Se uma reserva precisar ser editada no fold, o offset/fold armazenado deve ser usado.

### Adjacência e duração

- `[09:00,10:00)` e `[10:00,11:00)`: `overlaps=false`, `adjacent=true`.
- Reserva `[00:30-04, 03:30-05)` no fall-back: 4 h absolutas, 3 h de parede.

## 4. Serialização JSON e frontend

- A API serializa instantes em RFC3339 (UTC após normalização nos DTOs), com `provider_timezone` IANA explícito.
- O frontend converte para o fuso do navegador com `Intl.DateTimeFormat` e exibe o fuso do profissional em texto separado.
- Nenhum offset numérico é persistido como identidade de fuso.
- Entrada do admin no fold: a UI deve oferecer as duas opções; a API recebe o instante com offset.

## 5. Persistência e leitura

Teste de integração confirma que uma reserva criada em São Paulo continua no mesmo instante após:
- atualização do fuso do profissional para Lisboa;
- leitura pelo banco;
- serialização/deserialização.

`provider_timezone_snapshot` permanece o original.

## 6. Limites

- O gerador completo de janelas com exceções foi implementado e testado no núcleo, mas a matriz de DST do frontend não foi executada em navegador.
- tzdata depende do ambiente.
- Mudanças legislativas exigem atualização e regressão.

## 7. Critérios de aceitação

- Nenhum slot em gap: coberto por teste de unidade e integração (DST day).
- Fold enumerado: coberto.
- Adjacência: coberta.
- Round-trip de instantes armazenados não é usado como validação no fold: regra documentada.
