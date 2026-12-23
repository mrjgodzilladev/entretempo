# ADR-0004 — Licenciamento

Status: **Pendente** (decisão do proprietário)

## Contexto

O projeto é autoral e open source. O licenciamento muda adoção, contribuições, possibilidade de oferta SaaS por terceiros e parcerias comerciais. A decisão do Draftmuse não deve ser reutilizada automaticamente.

## Opções avaliadas

| Licença | Natureza | Prós | Contras | Cenário em que faz sentido |
|---|---|---|---|---|
| **MIT** | Permissiva | Máxima adoção, simples, compatível com quase tudo | Sem concessão explícita de patentes; terceiros podem fechar o produto | Adoção máxima, ferramenta comunitária |
| **Apache-2.0** | Permissiva | Concessão de patentes, cláusula de marca, NOTICE | Mais formal; ainda permite fork fechado | Adoção ampla com proteção jurídica e possível modelo comercial |
| **AGPL-3.0** | Copyleft de rede | Quem oferece o software como serviço deve abrir o código derivado | Deterrenta adoção corporativa e integrações | Negócio principal é hospedagem/SaaS do próprio produto |

Contexto comparativo: Easy!Appointments é GPL-3.0; Nextcloud Calendar é AGPL-3.0; Cal.diy é MIT.

## Decisão proposta (a homologar)

- Se o objetivo for **adoção + reputação + serviços opcionais**: **Apache-2.0**.
- Se o objetivo for **proteger um futuro SaaS próprio**: **AGPL-3.0**.
- Se o objetivo for **simplicidade e máxima reutilização**: **MIT**.

Preferência preliminar do relatório: **Apache-2.0**, pelo equilíbrio entre adoção e proteção patentária/marca, condicionada à intenção comercial do proprietário.

## Consequências

- A licença precisa ser escolhida antes do primeiro commit público.
- Dependências devem ter licenças compatíveis (ex.: btree_gist/PostgreSQL não é dependência embutida; Svelte é MIT; etc. — verificar antes de fixar).
- Nenhuma licença será declarada neste repositório até homologação.
