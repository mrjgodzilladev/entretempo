# ADR-0007 — Modelo temporal

Status: **Proposta**

## Contexto

Agendamentos atravessam fusos, horário de verão, offsets fracionários e mudanças de regra (ex.: país que abandona o DST). Bibliotecas resolvem horários ambíguos e inexistentes de formas diferentes e silenciosas.

## Decisão proposta

1. **Instantes** de reserva, bloqueio e eventos: `timestamptz` (UTC no armazenamento, exibição conforme fuso).
2. **Fusos** são identificadores IANA (`America/Sao_Paulo`, `Europe/Lisbon`, `America/New_York`), nunca offsets fixos como `-03:00` ou `UTC-3`.
3. **Regras de disponibilidade** são horário de parede: `weekday` + `time` local + fuso do profissional (coluna IANA).
4. **Snapshot** do fuso do profissional na reserva (`provider_timezone_snapshot`) para exibição fiel e auditoria; a mudança posterior de fuso não altera instantes.
5. **Política de DST explícita** (a detalhar em `14-temporal-spec.md`):
   - horário inexistente (gap): o candidato é **descartado** pela geração de slots; não deslocar silenciosamente;
   - horário ambíguo (fold): enumerar as duas ocorrências por instante (se couberem na janela), exibindo o offset de cada uma; nunca escolher “a primeira” por acidente de biblioteca;
   - regras administrativas que gerem gap/fold exibem aviso.
6. Conversão de exibição: fuso do navegador do cliente para a página pública, com o fuso do profissional sempre visível; fuso do profissional/organização no admin.
7. Testes obrigatórios em transições conhecidas (NY, Lisboa), offsets fracionários (Kathmandu +05:45, Eucla +08:45, St. John's −02:30/−03:30), virada de dia/mês/ano e mudança de fuso do profissional.

## Alternativas rejeitadas

- Guardar `timestamp` local + offset: perde a identidade do fuso e muda o instante quando o fuso muda.
- Guardar só UTC e recalcular o local com offset fixo: quebra na mudança de DST.
- Confiar no default da biblioteca para gap/fold: a POC mostra que Postgres, Go e Python escolhem resultados diferentes para o mesmo horário.

## Consequências

- O motor precisa de uma camada de resolução temporal testada por propriedades, não apenas de chamadas diretas a `time.Date`/`ZoneInfo`.
- Relatórios e e-mails mostram fuso por extenso.
- A UI deve deixar claro “horário no seu fuso” vs “horário do profissional”.
- Não há suporte a fuso fixo por reserva individual além do snapshot.

## Evidência

`04-temporal.sql` e `temporal-python.log`/`temporal-go.log`: para NY 2026-03-08 02:30, Postgres → 07:30Z, Python fold=0 → 07:30Z, fold=1 → 06:30Z, Go → 06:30Z. Para o fold 2026-11-01 01:30: Postgres → 06:30Z, Python fold=0 → 05:30Z, fold=1 → 06:30Z, Go → 05:30Z. Ver `18-experiment-evidence.md`.
