# ADR-0003 — Stack de implementação

Status: **Proposta** (decisão final do proprietário em G7)

## Contexto

Três alternativas foram pedidas: A) Go + PostgreSQL + Svelte/TypeScript; B) Node.js/TypeScript + PostgreSQL; C) Python/Django + PostgreSQL. Critérios: organização do domínio, testabilidade das regras, desempenho, manutenção, distribuição, segurança, migrações, bibliotecas, autenticação, tarefas em segundo plano e complexidade operacional.

Legenda: ● forte · ◐ adequado · ○ fraco (avaliação qualitativa, não medida).

| Critério | A: Go + Svelte/TS | B: Node/TS | C: Django |
|---|---|---|---|
| Organização do domínio | ● pacotes explícitos | ◐ módulos por convenção | ◐ apps Django |
| Testar regras de reserva | ● `go test` + testcontainers/postgres | ● Vitest + testcontainers | ● pytest + pytest-postgresql |
| Desempenho do motor | ● compilado, concorrência nativa | ◐ event loop, suficiente | ◐ ORM/worker, suficiente |
| Manutenção | ◐ duas linguagens | ◐ churn de dependências npm | ● um ecossistema estável |
| Distribuição | ● binário único + assets embutidos | ◐ runtime Node no contêiner | ◐ runtime Python + worker |
| Segurança | ● explícito, poucas mágicas | ◐ depende de bibliotecas | ● CSRF/auth/admin maduros |
| Migrações | ◐ ferramenta externa (goose/atlas) | ◐ Drizzle/Prisma | ● nativas |
| Bibliotecas de agendamento/tempo | ◐ IANA via tzdata embutida/OS | ◐ IANA via ICU/Temporal | ● `zoneinfo` + maturidade |
| Autenticação | ○ construir (sessões, Argon2) | ◐ bibliotecas | ● embutida |
| Tarefas em segundo plano | ● goroutine + outbox no Postgres | ● pg-boss (sem Redis) | ◐ worker Django-Q/Huey/Celery |
| Complexidade operacional | ● mínima (1 binário + Postgres) | ◐ média (Node) | ◐ média (web + worker) |
| Velocidade até MVP | ◐ | ◐ | ● |

## Decisão proposta

**Alternativa A**: Go no backend (domínio + API HTTP + worker in-process) e Svelte/TypeScript na interface (build estático embutido no binário via `go:embed`), PostgreSQL como banco.

Justificativa:

1. O diferencial do produto é um motor transacional correto; Go + SQL explícito (`pgx`/`sqlc`) favorece invariantes visíveis e testáveis.
2. Auto-hospedagem simples é valor central: um binário + PostgreSQL, sem Node em produção.
3. Worker de outbox roda no mesmo processo (ou subcomando) sem Redis.
4. Svelte é produtivo para a página pública e para a agenda administrativa.

## Alternativas rejeitadas (nesta proposta)

- **B (Node/TS)**: excelente para velocidade e uma linguagem só, mas runtime maior, mais superfície de dependências e cadeia de suprimentos npm; não é o melhor ajuste ao valor “instalação mínima”. Reavaliar se o dono priorizar velocidade de MVP.
- **C (Django)**: entrega CRUD/admin/auth mais rápido e tem o melhor suporte a migrações e i18n; porém a distribuição exige Python + servidor WSGI/ASGI + worker, e a UX pública rica exigiria templates/HTMX ou SPA separada. Reavaliar se o dono priorizar tempo até MVP acima de distribuição mínima.

## Consequências

- Duas linguagens exigem disciplina de contrato (OpenAPI ou tipos gerados).
- O frontend estático simplifica deploy; SSR fica restrito ao desenvolvimento, se desejado.
- Go exige construir sessão/CSRF/rate limit com cuidado; o threat model cobre isso.
- A escolha não é irreversível no domínio: regras podem ser portadas, mas há custo real de reescrita.

## Condição de revisão

Se o tempo até um MVP validável for a restrição dominante, escolher **C** (Django). Se a equipe for full-stack TypeScript, escolher **B**. O proprietário decide em G7.
