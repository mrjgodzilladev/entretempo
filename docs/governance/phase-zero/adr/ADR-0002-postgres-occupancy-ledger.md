# ADR-0002 — PostgreSQL como banco único e ledger de ocupação

Status: **Proposta**

## Contexto

Precisamos garantir que reservas, buffers e bloqueios administrativos nunca se sobreponham por profissional, sob concorrência, sem depender de checagem otimista na aplicação.

## Decisão proposta

1. PostgreSQL é o único banco no MVP (sem Redis obrigatório).
2. Um ledger `occupancy(provider_id, during tstzrange, kind, released_at)` com `EXCLUDE USING gist (provider_id WITH =, during WITH &&) WHERE (released_at IS NULL)` e extensão `btree_gist`.
3. A aplicação serializa por profissional com `pg_advisory_xact_lock` **antes** da checagem/inserção; a exclusion constraint permanece como última linha de defesa.
4. Índice GiST parcial `(provider_id, during) WHERE released_at IS NULL` para leitura.

## Alternativas

- **UNIQUE(provider_id, start_at)**: não detecta sobreposições parciais nem buffers.
- **Checar no SELECT e inserir**: corre o risco clássico de TOCTOU; duas transações leem “livre” e inserem.
- **Lock pessimista em tabela inteira**: serializa todos os profissionais, mata a concorrência.
- **Serializable isolation sem constraint**: pode abortar por conflito de serialização, mas não garante o invariante como contrato do banco e exige retry.
- **Trigger checando duas tabelas (booking + block)**: complexo, propenso a corrida entre tabelas e difícil de auditar.

Escolhido: ledger único + exclusion constraint + advisory lock por profissional.

## Consequências

- Invariante é verificável no banco, inclusive para scripts administrativos.
- Cancelamento não apaga: `released_at` libera o intervalo da constraint parcial.
- A constraint sozinha **não** basta: a POC observou convoy de deadlocks sob contenção (1 deadlock/s, até 31 s). O advisory lock elimina o convoy (0 deadlocks; 1 aceito + N−1 conflitos; 621 ms médios com 100 clientes).
- PostgreSQL 18 foi usado na POC; a versão mínima suportada será fixada na implementação (a constraint existe desde 9.0 e `btree_gist` há muito tempo).
- PostgreSQL é um requisito operacional único e justificado.

## Evidência

`evidence/logs/races.log`, `13-concurrency-spec.md`, `18-experiment-evidence.md`, `10-database-model.md`.
