# 11 — Especificação do motor de disponibilidade (G3)

## Entrada

| Dado | Tipo | Observação |
|---|---|---|
| Profissional | id + fuso IANA | fuso obrigatório |
| Serviço | duração, buffer antes/depois | minutos inteiros ≥ 0 |
| Regras semanais | weekday + janela local | múltiplas por dia; horário de parede |
| Exceções | data + indisponível/extra ± janelas | feriados à parte |
| Feriados | data | escopo organização |
| Bloqueios | `tstzrange` | instantes |
| Reservas ativas | `tstzrange` com buffers | instantes |
| Antecedência mínima/máxima | duração | relógio injetável |
| Janela consultada | datas locais | fuso do profissional |
| Incremento de slot | minutos | default = duração se não configurado |

## Algoritmo

```
para cada data local D no intervalo:
  1. janelas = regras semanais de D (respeitando effective_from/to)
  2. se D é feriado: janelas = ∅
  3. se exceção indisponível em D: janelas -= janelas da exceção
  4. se exceção extra em D: janelas += janelas extras
  5. converter cada janela local para instantes [início, fim)
       - gap de DST: truncar a janela ao trecho existente (aviso no admin)
       - fold de DST: gerar as duas ocorrências e unir
  6. ocupado = união das reservas ativas + bloqueios do profissional
               (já incluindo buffers das reservas)
  7. livres = janelas - ocupado
  8. candidatos: percorrer cada trecho livre em passos de `incremento`
       - início do candidato dentro do trecho
       - [início, início + duração) ⊆ trecho livre
       - [início - buffer_antes, início + duração + buffer_depois) ∩ ocupado = ∅
  9. filtrar por antecedência mínima (início >= agora + min) e máxima
 10. opcional: limite de reservas por dia, ordem cronológica
```

Complexidade: O(b + s), onde b é o número de intervalos ocupados do dia (consulta indexada GiST) e s o número de slots gerados.

## Propriedades que os testes devem provar

| ID | Propriedade | Método |
|---|---|---|
| AV-P1 | **Solidez**: todo slot retornado está livre contra o conjunto ocupado no momento da consulta | teste de propriedade com intervalos aleatórios |
| AV-P2 | **Completude**: nenhum slot bookável é omitido, exceto descartes intencionais de DST | oráculo por força bruta |
| AV-P3 | **Determinismo**: mesmas entradas + mesmo relógio ⇒ mesma saída | repetição |
| AV-P4 | **Adjacência**: [10,11) e [11,12) não se bloqueiam mutuamente | vetor fixo |
| AV-P5 | **Buffers**: um candidato que invade buffer de reserva existente nunca aparece | vetor fixo |
| AV-P6 | **Fronteira de dia**: janela 23:00–01:00 cruza a meia-noite corretamente | vetor fixo |
| AV-P7 | **DST gap**: horário inexistente nunca é retornado | NY/Lisboa |
| AV-P8 | **DST fold**: as duas ocorrências são distintas e rotuladas, se couberem | NY |
| AV-P9 | **Offsets fracionários**: Kathmandu/Eucla/St. John's preservados | vetor fixo |
| AV-P10 | **Mudança de fuso do profissional** não altera reservas existentes | teste de integração |
| AV-P11 | **Consulta não vaza dados de outro profissional** | teste de autorização |

## Interface conceitual

```
GET /api/public/{org-slug}/availability
    ?service=<id>&provider=<id>&from=YYYY-MM-DD&to=YYYY-MM-DD
    &tz=<IANA do visitante opcional>

200 {
  "timezone": "America/Sao_Paulo",        // fuso do profissional
  "days": [
    { "date": "2026-05-04",
      "slots": [
        { "start": "2026-05-04T12:00:00Z",
          "provider_local": "2026-05-04T09:00:00-03:00",
          "customer_local": "2026-05-04T13:00:00+01:00" }
      ] }
  ]
}
```

- A resposta é **informação**, não reserva. O cliente pode receber 409 no commit.
- Nunca cachear autorização; cache de disponibilidade pública, se houver, deve ser curto e revalidado.

## Regras de exibição

- Página pública mostra o fuso detectado do navegador com rótulo explícito (“Horários no seu fuso: …”), e o fuso do profissional em texto secundário.
- Admin sempre mostra o fuso do profissional; visão por profissional é padrão.
- Slots ambíguos aparecem com offset explícito (`01:30 -04:00` e `01:30 -05:00`).

## Limites e decisões abertas

- Incremento configurável por serviço (P1) ou global (P0).
- Limite de reservas por dia por profissional (P1).
- Capacidade > 1 não suportada (uma reserva por profissional por intervalo).
- Não há “hold” de slot no MVP; a confirmação é imediata.
- A POC validou o núcleo de interseção e a leitura indexada (0,393 ms para 73.000 ocupações), mas **não** implementou a geração completa de janelas com exceções; isso é trabalho de implementação com testes de propriedade.
