# 05 — Datas, Fusos Horários e Calendários (G4, Frente E)

**Regra central**: um horário de parede não identifica um instante. O instante
absoluto é a autoridade; regras civis recorrentes são entradas separadas.

## 1. Representação adotada

| Dado | Tipo | Regra |
|---|---|---|
| Início/fim de reserva, bloqueio, evento | `timestamptz` | instante absoluto |
| Fuso do profissional/organização | `text` IANA | nunca offset fixo |
| Snapshot do fuso na reserva | `text` IANA | interpretação original preservada |
| Regra semanal | `time` local + `weekday` | horário de parede |
| Exceção/feriado | `date` | dia civil local |
| Duração, buffers, antecedência | minutos inteiros | duração absoluta |
| Resposta HTTP | RFC3339, UTC nos DTOs | fuso IANA em campo explícito |

`timestamp` sem fuso não é usado para instantes. Nenhum offset numérico é
persistido como identidade de fuso. A conversão não ocorre só na camada visual:
a API devolve instantes absolutos **e** o fuso IANA relevante.

## 2. Gap e fold

| Contexto | Gap (horário não existe) | Fold (horário existe duas vezes) |
|---|---|---|
| Geração de slots | descartar | enumerar as duas ocorrências |
| Janela recorrente | truncar no primeiro instante válido | unir da primeira à última ocorrência |
| Entrada manual | rejeitar; sugerir horários próximos | exigir offset explícito |
| Reserva já persistida | não se aplica | não se aplica (instante é absoluto) |

Justificativa: no gap não há instante; no fold há dois. Escolher silenciosamente
é o defeito documentado na Phase Zero para PostgreSQL, Go e Python.

## 3. Evidência executada na R2

Log: `evidence/13-timezone-roundtrip.log` (programa Go só com stdlib).

Round-trip `instante → parede local → instante` para cada hora de 2026:

| Fuso | Horas checadas | Divergências |
|---|---:|---:|
| America/Sao_Paulo | 8.760 | 0 |
| UTC | 8.760 | 0 |
| America/New_York | 8.760 | **1** |
| Europe/Lisbon | 8.760 | **1** |
| America/St_Johns | 8.760 | **1** |
| Asia/Kathmandu | 8.760 | 0 |
| Australia/Eucla | 8.760 | 0 |
| Pacific/Auckland | 8.760 | **1** |

A divergência é sempre a hora repetida do fall-back. **Consequência**: nunca
reconstruir um instante a partir da hora de parede para validar ou recuperar uma
reserva. Se precisar editar no fold, use o offset/instante armazenado.

Sondas de normalização (`time.Date` com parede inexistente/ambígua):

- NY 08/03 02:30 → 01:30−05 (normalizado para trás no gap).
- NY 01/11 01:30 → 01:30−04 (primeira ocorrência do fold).
- Lisboa 29/03 01:30 → 02:30+01 (gap).
- Lisboa 25/10 01:30 → 01:30Z (segunda ocorrência).
- São Paulo, Kathmandu e Eucla: sem normalização (não há transição nessas datas).

Duração atravessando meia-noite: 23:30−03 + 90 min = 01:00−03 do dia seguinte;
4 h absolutas em um fold podem ser 3 h de parede (evidência anterior).

Casos com teste dedicado nesta operação: gap e fold (America/New_York,
Europe/Lisbon via sondas), fusos fracionários (+05:45, +08:45), adjacência de
intervalos, normalização de parede e duração atravessando meia-noite. Mudança
de dia/mês/ano e ano bissexto são representáveis por `time.Time` e foram
exercitados pela varredura de 2026, mas não têm teste de regressão específico.

## 4. Persistência e leitura

O teste de integração cria uma reserva em São Paulo e muda o fuso do
profissional para Lisboa: o instante não se move; o snapshot
`provider_timezone_snapshot` permanece o original; a leitura do banco e a
serialização preservam o instante. Alterações futuras de configuração de fuso
não reinterpretam reservas existentes.

## 5. Achado e correção desta rodada

A resposta de disponibilidade pública devolvia `timezone` = fuso da
**organização**, embora os slots fossem gerados no fuso do **profissional**.
Com profissional em `America/New_York` e organização em `America/Sao_Paulo`, o
cliente exibiria a hora errada. Corrigido: a resposta traz `timezone` do
profissional e `organization_timezone` da organização; teste de integração
`TestR2PublicAvailabilityContract` verifica NY.

## 6. Limitações

- tzdata depende do ambiente (imagem/contêiner); mudanças legislativas exigem
  atualização e regressão.
- `ResolveWall` descobre offsets sondando ±36 h; funciona para transições
  comuns, não é prova para todo fuso histórico/exótico.
- A matriz DST do frontend não foi executada em navegador.
- Regras não atravessam meia-noite; um atendimento não atravessa a janela do dia.
- `max_advance_days` conta dias de 24 h, não dias civis.

## 7. Conclusão

Representação correta (instante absoluto + IANA + regra civil separada),
política gap/fold documentada e testada, round-trip provado não confiável no
fold. **PASS com ressalvas**; nenhuma conversão depende apenas da camada visual.
