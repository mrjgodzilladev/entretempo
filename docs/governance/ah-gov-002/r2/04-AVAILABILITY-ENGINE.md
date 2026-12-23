# 04 — Motor de Disponibilidade (G2, Frente D)

**Implementação**: `internal/scheduling/availability.go` (`Engine.Slots`) e
`internal/scheduling/temporal.go` (intervalos, gap/fold). Relógio injetável
(`Engine.Now`) usado pelos testes.

## 1. Algoritmo (ordem efetiva)

1. Valida o intervalo de datas (`to < from` → erro; mais de 62 dias → `ErrRangeTooLarge`).
2. Carrega profissional (fuso IANA + ativo) e serviço (duração, buffers, ativo).
3. Carrega organização (`min_notice_minutes`, `max_advance_days`, `slot_increment_minutes`).
4. Carrega regras semanais ativas, exceções do período e feriados.
5. Carrega ocupações ativas que intersectam o período (com folga de buffers).
6. Para cada dia local: monta janelas das regras do `weekday`, zera em feriado,
   subtrai exceções `unavailable`, soma `extra`, subtrai a ocupação do dia.
7. Gera inícios na grade de `increment` ancorada na meia-noite local, exigindo
   que `[início, início+duração)` caiba no segmento livre e que o intervalo com
   buffers não toque ocupação.
8. Filtra por antecedência mínima e horizonte máximo; deduplica por instante;
   ordena.

## 2. Matriz de regras

| Regra | Caso positivo | Caso negativo | Limite |
|---|---|---|---|
| Janela semanal | 08:00–18:00 gera slots | dia sem regra → vazio | janela de 1 min gera conforme duração |
| Múltiplas janelas | pausa de almoço em duas regras | sobreposição de janelas é unida | janela adjacente é unida por `Merge` |
| Vigência | `effective_from/to` filtra | fora da vigência não gera | início e fim inclusivos por data |
| Exceção `unavailable` | janela parcial removida | dia inteiro (`start` nulo) zera | `start` sem `end` é rejeitado no banco |
| Exceção `extra` | adiciona janela fora da regra | exige início e fim | precisa `end > start` |
| Feriado | zera o dia | não afeta outro dia | único por organização/data |
| Duração do serviço | 60 min exige 60 min livres | 30 min não cabe em segmento de 29 | último slot termina no fim da janela |
| Buffer antes/depois | ocupa além do atendimento | reduz o último slot | 0 é permitido |
| Incremento | grade de 30 min | incremento 0 usa a duração | ancorado na meia-noite local |
| Antecedência mínima | `now + min_notice` | slot anterior é omitido | comparação estrita `< earliest` |
| Horizonte máximo | `now + max_days` | slot posterior é omitido | dias absolutos de 24 h, não dias civis |
| Ocupação | reserva ativa bloqueia | cancelamento libera | buffers fazem parte da ocupação |
| Bloqueio | bloqueio administrativo bloqueia | — | mesmo ledger da reserva |
| DST gap | horário inexistente é descartado | janela é truncada | testado em America/New_York |
| DST fold | duas ocorrências enumeradas | janela cobre ambas | testado em America/New_York |
| Range | até 62 dias | `to < from` → erro | 62 dias exigem muitos slots (sem paginação) |

## 3. Representação de intervalos

`Interval{Start, End}` em `time.Time` absoluto, semântica **`[Start, End)`**.
`Intersects` é `Start < other.End && other.Start < End`; adjacentes não
intersectam. `WindowInterval` rejeita `end <= start`. O banco proíbe
`isempty(during)`; serviço exige duração > 0; buffers são `>= 0`. Não há
intervalo negativo ou vazio no caminho normal.

Precisão: o banco guarda `timestamptz` (microssegundos); a API serializa
RFC3339 (segundos, UTC nos DTOs); a grade é em minutos. Nenhum offset numérico é
persistido como identidade de fuso.

## 4. Determinismo e propriedades

Para a mesma entrada, o mesmo relógio e o mesmo estado do banco, a saída é
idêntica (ordenação final por início, deduplicação por `UnixNano`). O relógio é
a única fonte de não-determinismo e é injetável.

Propriedades verificadas em `TestIntervalProperties` (500 casos
pseudoaleatórios com semente fixa): a saída de `Subtract` fica contida nas
janelas, não toca ocupação, não se sobrepõe, e subtrair de novo não altera a
duração total. Também foi checado `Merge`/adjacência.

## 5. Execução

| Teste | Resultado |
|---|---|
| `TestWindowIntervalSpringForward` / `FallBack` | PASS |
| `TestResolveWallGap` / `Fold` / `NormalAndFractional` | PASS |
| `TestSubtractAndAdjacency` | PASS |
| `TestIntervalProperties` | PASS |
| "25 DST gap and fold" (integração, banco real) | PASS |
| `TestR2PublicAvailabilityContract` | PASS |

## 6. Achados desta rodada

1. **Corrigido**: a resposta pública rotulava os slots com o fuso da
   organização. Agora devolve `timezone` do profissional e
   `organization_timezone` separadamente.
2. **Corrigido**: a disponibilidade pública era calculada para pares
   profissional×serviço não ofertados. Agora responde 404, consistente com a reserva.
3. **Limitação**: regras não atravessam a meia-noite (`end_local > start_local`)
   e um atendimento nunca atravessa a meia-noite, porque o slot precisa terminar
   dentro da janela do dia. Não é bug, é restrição de modelo não homologada.
4. **Limitação**: `max_advance_days` usa 24 h absolutas; em DST o horizonte civil
   pode variar ~1 h.
5. **Limitação**: sem paginação; 62 dias de slots podem ser uma resposta grande.
6. **Limitação**: a geração completa de exceções foi exercitada no núcleo, mas a
   matriz DST não foi testada em navegador.

## 7. Desempenho

A evidência anterior (AH-GOV-002, uma máquina) mediu p95 de 1,3 ms (1 cliente)
a 23,4 ms (100 clientes) para o endpoint de disponibilidade, ~4,6 mil req/s.
Não foi re-medido na R2; a amostra não é promessa de escala.

## 8. Conclusão

Motor determinístico, com semântica de intervalo explícita, tratamento documentado
de gap/fold e testes de propriedade. As limitações são de escopo, não de
correção observada.

**Parecer**: APROVADO COM RESSALVAS (sem teste de navegador e sem performance re-medida).
