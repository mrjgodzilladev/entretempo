# 04 — Relatório de naming (G2)

`AppointmentHub` é **codinome provisório**. Nenhuma marca foi comprada, registrada ou juridicamente verificada.
Este relatório é uma triagem preliminar, não um parecer de disponibilidade.

## 1. Colisão do codinome

| Fonte | Achado |
|---|---|
| `appointmenthub.com` (consultado em 2026-12-22) | Operado por **Appointment Hub, LLC** (Frisco, TX), plataforma de agendamento de visitas comerciais para consultórios de saúde, com login em `app.appointmenthub.com`, termos e política de privacidade próprios. |
| GitHub (API, 2026-12-22) | `total_count = 10` repositórios com “appointmenthub” no nome (ex.: `LiamHill667/AppointmentHub`, `barook10/appointmenthub`). |
| DNS | `appointmenthub.com` resolve (Cloudflare); `.dev`, `.io`, `.app` sem registro A no momento da consulta (isso **não** prova disponibilidade). |

**Conclusão:** o codinome colide com um produto real no mesmo domínio de atividade (agendamento). Não deve ir para lançamento sem decisão de marca.

## 2. Critérios de avaliação

1. Distinção no setor de agendamento.
2. Pronunciável em português e inglês.
3. Curto, sem hífen, tolerante a erro de digitação.
4. Domínio plausível (não necessariamente `.com`).
5. Baixa colisão em GitHub/npm/PyPI (triagem).
6. Expansível (não prende a “barbearia” ou “clínica”).
7. Evoca tempo, disponibilidade, compromisso, organização ou ofício profissional.

## 3. Candidatos testados

Consultas: GitHub search por nome (2026-12-22), registro exato em npm/PyPI (HTTP 200 = já existe), e registro A de DNS para `.com/.dev/.io/.app` (presença = domínio em uso; ausência **não** é disponibilidade).

| Nome | Sentido | GitHub (nº repositórios) | npm | PyPI | `.com` | `.dev` | `.io` | `.app` |
|---|---|---|---|---|---|---|---|---|
| **Entretempo** | “o tempo entre”; intervalo | 5 | livre | livre | em uso | sem A | sem A | em uso |
| **Hoursmith** | artesão das horas | sem resultado na consulta | livre | livre | em uso | sem A | em uso | em uso |
| **Agendário** | agenda + diário | 16 | livre | livre | em uso | sem A | sem A | em uso |
| **Compasso** | ritmo, medida | 824 | em uso | livre | em uso | sem A | em uso | em uso |
| **Fresta** | janela, abertura | 59 | livre | em uso | em uso | em uso | em uso | sem A |
| **Cadência** | ritmo | 153 | livre | livre | em uso | em uso | em uso | sem A |
| **Kairós** | momento oportuno | 8.061 | em uso | em uso | em uso | em uso | em uso | em uso |
| **Tessitura** | tecido, estrutura | 64 | em uso | em uso | em uso | em uso | em uso | em uso |
| **Concerto** | acordo, harmonia | 870 | em uso | em uso | em uso | sem A | desconhecido | em uso |
| **Bússola** | direção | 793 | livre | em uso | em uso | em uso | em uso | em uso |

Limitações: contagens do GitHub incluem projetos de qualquer área; registro em npm/PyPI pode ser de pacote homônimo não relacionado; DNS é apenas um indício; `whois`/registrador não foi consultado; nenhuma busca de marca em INPI/USPTO/EUIPO foi feita.

## 4. Avaliação

### Tier A — aprofundar verificação
- **Entretempo** — conceito mais alinhado ao produto (o tempo entre compromissos), baixa colisão em GitHub/npm/PyPI, pronunciável nos dois idiomas. `.com` em uso; alternativas `.dev/.io` sem A record na consulta.
- **Hoursmith** — altamente distintivo, inglês claro, npm/PyPI livres, mas pode soar artesanal demais ou pouco claro para o público PT-BR.
- **Agendário** — direto, memorável, ligado a agenda/diário; exige fallback ASCII `agendario`; colisões baixas.

### Tier B
- **Compasso** (elegante, mas 824 repositórios e npm ocupado), **Fresta** (boa metáfora, PyPI ocupado), **Cadência** (boa, mas genérica e `.com` em uso).

### Tier C — colisão alta ou ambígua
- **Kairós**, **Tessitura**, **Concerto**, **Bússola** (termos muito usados em outras áreas).

## 5. Recomendação

Submeter ao proprietário a escolha entre **Entretempo**, **Hoursmith** e **Agendário**, com preferência preliminar por **Entretempo**.
Antes de decidir:

1. Busca de marca em INPI (BR), USPTO (US) e EUIPO (EU).
2. Consulta a registrador para domínios desejados (não apenas DNS).
3. Handles sociais e nome no GitHub.
4. Revisão jurídica antes de uso público.

Nenhuma disponibilidade é afirmada.
