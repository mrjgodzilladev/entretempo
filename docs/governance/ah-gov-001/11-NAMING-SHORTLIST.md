# 11 — Naming Shortlist (G2 reavaliado)

**Contexto**: `AppointmentHub` permanece codinome interno (D1). O proprietário informou que **Entretempo** e **Hoursmith** têm produtos existentes e **Agendário** tem concorrência direta; os três saem da shortlist ativa. Nenhum nome é declarado disponível.

## 1. Critérios

Distinção no setor de agendamento; pronúncia PT/EN; curto e sem hífen; domínio plausível; baixa colisão em GitHub/npm/PyPI; expansível; evocação de tempo/disponibilidade/compromisso/ofício.

## 2. Método

- GitHub: contagem de repositórios com o nome (API, 2026-12-22).
- npm/PyPI: registro exato (HTTP 200 = já existe).
- DNS: registro A de `.com/.dev/.io/.app` (presença = em uso; **ausência não é disponibilidade**).
- Buscadores: verificação de produto existente para parte dos nomes; os demais estão marcados “sem busca dedicada”.

## 3. Candidatos (19 nomes avaliados nesta operação)

| Nome | Sentido | GitHub | npm | PyPI | .com | .dev | .io | .app | Busca web |
|---|---|---:|---|---|---|---|---|---|---|
| **Interstício** | intervalo entre coisas | 7 | livre | livre | em uso | sem A | sem A | sem A | **nenhum produto encontrado** |
| **Clepsidra** | relógio de água | 13 | livre | livre | em uso | sem A | sem A | sem A | agência homônima + projeto “reverse clock”; não agendamento |
| **Cadência** | ritmo | 153 | livre | livre | em uso | em uso | em uso | sem A | nenhum produto direto encontrado |
| Interlúdio | intervalo musical | 19 | livre | livre | em uso | sem A | em uso | sem A | nenhum produto direto encontrado |
| Fresta | janela, abertura | 59 | livre | ocupado | em uso | em uso | em uso | sem A | sem busca dedicada |
| Compasso | ritmo, medida | 824 | ocupado | livre | em uso | sem A | em uso | em uso | sem busca dedicada |
| Pontual | pontualidade | 234 | livre | livre | em uso | em uso | em uso | em uso | sem busca dedicada |
| Meridiana | relógio solar | 121 | livre | livre | em uso | sem A | em uso | em uso | sem busca dedicada |
| Efeméride | registro de datas | 155 | livre | livre | em uso | sem A | sem A | em uso | sem busca dedicada |
| Sextante | instrumento de navegação | 43 | livre | livre | em uso | em uso | em uso | em uso | sem busca dedicada |
| Solstício | marco do ano solar | 46 | livre | livre | em uso | sem A | sem A | em uso | widget sazonal “Solstice” na App Store |
| Véspera | véspera | 629 | ocupado | ocupado | em uso | em uso | em uso | em uso | sem busca dedicada |
| Tessitura | tecido, estrutura | 64 | ocupado | ocupado | em uso | em uso | em uso | em uso | sem busca dedicada |
| Gnomon | ponteiro do relógio solar | 265 | ocupado | ocupado | em uso | em uso | em uso | em uso | sem busca dedicada |
| Horarium | quadro de horas | 39 | livre | livre | em uso | sem A | sem A | em uso | **horarium.ai** — gerador de horários escolares |
| Tempário | livro de tempos | 10 | livre | livre | em uso | sem A | sem A | sem A | **tempario.com.br** — precificação automotiva |
| Minutário | livro de minutos | 4 | livre | livre | em uso | sem A | sem A | sem A | **minutario.online** (jurídico) + outros |
| Horalia | horas | 13 | livre | livre | em uso | sem A | sem A | em uso | **horaliahr.com** — RH/documentos |
| Agendário | agenda + diário | 16 | livre | livre | em uso | sem A | sem A | em uso | **concorrência direta** (informada pelo proprietário) |

Histórico: os 10 nomes da Phase Zero (Entretempo, Hoursmith, Agendário, Compasso, Fresta, Cadência, Kairós, Tessitura, Concerto, Bússola) permanecem em `04-naming-report.md`; três foram excluídos por informação do proprietário.

## 4. Tiers

### Tier A — aprofundar verificação
1. **Interstício** — menor colisão da amostra (7 no GitHub), npm/PyPI livres, nenhum produto encontrado. Contras: longo, acentuado (fallback `intersticio`), significado abstrato.
2. **Clepsidra** — distintivo, sem acento, conceito de tempo forte, 13 no GitHub, registries livres; há agência homônima. Bom para público internacional.
3. **Cadência** — palavra familiar, registries livres, sem produto direto encontrado; genérica e 153 repositórios.

### Tier B
- Fresta, Compasso, Interlúdio, Pontual, Meridiana, Efeméride, Sextante, Solstício — colisões moderadas ou verificação incompleta.

### Tier C
- Tempário, Minutário, Horalia, Horarium, Véspera, Tessitura, Gnomon, Agendário — produto existente, registro ocupado ou concorrência direta.

## 5. Recomendação

**Interstício** como primeira candidata (mercado lusófono) e **Clepsidra** como alternativa internacional. **Nenhuma disponibilidade é afirmada.**

## 6. Próximos passos obrigatórios antes de decidir

1. Busca de marca em INPI (BR), USPTO (US) e EUIPO (EU) — não executada.
2. Consulta ao registrador para os domínios desejados — não executada (DNS não prova disponibilidade).
3. Handles sociais e nome no GitHub.
4. Revisão jurídica.
5. Decisão humana (D1 continua aberta).
