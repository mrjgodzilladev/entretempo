# ADR-0001 — Monólito modular

Status: **Proposta**

## Contexto

O produto tem um domínio transacional único (agendamento), escala de uma organização por instalação e um público inicial de autônomos e equipes pequenas. O proprietário pediu explicitamente monólito modular como direção inicial e descartou microserviços sem justificativa.

## Decisão proposta

Um único deployable, dividido em módulos de domínio com fronteiras explícitas (Organization, Identity & Access, Providers, Services, Availability, Booking, Customers, Notifications, Audit, Persistence, Public Interface, Administrative Interface). Comunicação entre módulos por chamadas de aplicação e eventos internos persistidos na outbox; nenhum broker externo.

## Alternativas

- **Microserviços**: rejeitados. Não há escala nem times independentes que justifiquem rede, consistência eventual e operação distribuída.
- **Monólito em camadas técnicas** (controllers/services/DAOs globais): rejeitado. Mistura domínios e dificulta testar o motor de reservas isoladamente.
- **Monólito modular**: escolhido.

## Consequências

- Um processo, uma transação de banco, deploy simples.
- A extração futura de um módulo (ex.: Notifications) é possível se o acoplamento for respeitado.
- Regra: nenhum módulo lê tabelas de outro; acesso via repositório do dono.
- Risco: erosão das fronteiras sob pressão de prazo. Mitigação: revisão de imports/dependências e testes de arquitetura (ex.: lint de dependências).

## Evidência

Sem medição necessária; decisão arquitetural qualitativa. O POC demonstrou que uma transação única resolve reserva + ocupação + outbox + auditoria sem coordenação distribuída.
