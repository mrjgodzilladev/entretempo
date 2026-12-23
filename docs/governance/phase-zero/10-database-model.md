# 10 — Modelo preliminar do banco de dados (G3)

Banco-alvo: **PostgreSQL**. Versão mínima a fixar após validação; a POC rodou em **18.7**. Extensão obrigatória: **btree_gist** (para igualdade escalar em índice GiST). Nada de MySQL/SQLite no produto.

Convenções: `snake_case`, PK bigint identity, `timestamptz` para instantes, `text` para IDs de fuso IANA, `jsonb` só para payloads/auditoria, sem hard delete de reservas.

## Razão do desenho: o ledger de ocupação

O invariante “não sobrepor” precisa valer conjuntamente para reservas, buffers e bloqueios administrativos. Se cada um mora em uma tabela diferente, um trigger teria que checar as duas sob concorrência (frágil). A solução é um **ledger único de ocupação** protegido por exclusion constraint.

```
occupancy
  id              bigint generated always as identity PK
  organization_id bigint not null references organization(id)
  provider_id     bigint not null references professional(id)
  during          tstzrange not null          -- [início, fim), já com buffers
  kind            text not null check (kind in ('booking','block','hold'))
  booking_id      bigint null references booking(id)
  created_at      timestamptz not null default now()
  released_at     timestamptz null
  constraint occupancy_nonempty check (not isempty(during))
  constraint occupancy_no_overlap exclude using gist (
    provider_id with =,
    during with &&
  ) where (released_at is null)
create index on occupancy using gist (provider_id, during) where released_at is null;
```

- `booking` e `block` competem pelo mesmo espaço.
- Cancelar = `released_at = now()` (a linha histórica permanece; a constraint parcial a ignora).
- Buffer já está dentro de `during`; a reserva guarda `start_at`/`end_at` “comerciais” separados.
- `hold` existe no modelo para reservas temporárias, mas **não é usado no MVP** (sem holds).

## Tabelas preliminares

### organization
```
id, name, timezone text not null, locale text not null default 'pt-BR',
contact_email, sender_email, sender_name, public_base_url,
created_at, updated_at
```
Uma linha no MVP (constraint de unicidade opcional via `singleton boolean unique check`).

### app_user / session
```
app_user: id, organization_id, email citext unique, password_hash text,
          role text check (role in ('admin','professional','reception')),
          status text check (status in ('active','disabled')),
          totp_secret text null, created_at, last_login_at

session: id, user_id, token_hash bytea unique, created_at, expires_at,
         revoked_at, ip inet, user_agent text
```

### professional
```
id, organization_id, user_id bigint null unique, display_name,
timezone text not null, active boolean not null default true, color text,
created_at, updated_at
```

### service / service_provider
```
service: id, organization_id, name, description, duration_minutes int check (>0),
         buffer_before_minutes int check (>=0), buffer_after_minutes int check (>=0),
         active boolean, created_at, updated_at

service_provider: service_id, provider_id, primary key (service_id, provider_id)
```

### availability_rule
```
id, provider_id, weekday smallint check (0..6),
start_local time not null, end_local time not null,
effective_from date null, effective_to date null, active boolean,
check (end_local > start_local)
```
Múltiplas linhas por dia = pausas.

### availability_exception / holiday
```
availability_exception: id, provider_id, date date, kind text check in ('unavailable','extra'),
                        reason text, created_by, created_at
availability_exception_window: id, exception_id, start_local time, end_local time

holiday: id, organization_id, date date, name, created_at
```

### block
```
id, organization_id, provider_id, during tstzrange, reason, created_by, created_at, cancelled_at
```

### customer
```
id, organization_id, name, email citext null, phone text null, notes text null,
created_at, updated_at
unique (organization_id, lower(email)) where email is not null
```
Minimização: sem documento, endereço ou dado sensível no MVP.

### booking
```
id, organization_id, provider_id, service_id, customer_id,
start_at timestamptz, end_at timestamptz,
occupied tstzrange not null,             -- cópia do intervalo gravado em occupancy
status text check (confirmed|cancelled|completed|no_show|rescheduled),
source text check (public|admin|reception),
created_by bigint null references app_user(id),
idempotency_id bigint null references idempotency_key(id),
superseded_by_id bigint null references booking(id),
notes text, cancellation_reason text,
created_at, updated_at, cancelled_at,
check (end_at > start_at)
create index on booking (provider_id, start_at);
create index on booking (organization_id, created_at);
```

### idempotency_key
```
scope text, key text, request_hash text, booking_id bigint null,
response_status int, response_body jsonb, created_at, expires_at,
primary key (scope, key)
```

### booking_token
```
id, booking_id, token_hash bytea unique (sha256 do token),
scope text check in ('manage','cancel','reschedule'),
expires_at, revoked_at, used_at, created_at
```

### outbox_message
```
id, organization_id, dedupe_key text unique, kind text,
booking_id bigint null, recipient citext, payload jsonb,
status text check (pending|sent|failed|dead),
attempts int default 0, next_attempt_at timestamptz default now(),
last_error text, sent_at, created_at
create index on outbox_message (status, next_attempt_at);
```

### audit_log
```
id, organization_id, actor_user_id bigint null, actor_kind text (user|public|system),
action text, entity text, entity_id bigint null,
before jsonb null, after jsonb null, request_id text, ip inet null,
created_at timestamptz default now()
```
Append-only (sem UPDATE/DELETE para o papel da aplicação). PII mínima; sem segredos.

### schema_migrations
```
version text primary key, applied_at timestamptz, checksum text
```

## Constraints e índices que não podem faltar

1. `occupancy_no_overlap` (EXCLUDE GiST) — invariante central.
2. GiST parcial `(provider_id, during) WHERE released_at IS NULL` — leitura de disponibilidade.
3. `idempotency_key` PK `(scope, key)`.
4. `outbox_message.dedupe_key` UNIQUE.
5. `booking_token.token_hash` UNIQUE.
6. `session.token_hash` UNIQUE.
7. CHECKs de duração/buffer/intervalo.
8. Índice `outbox_message(status, next_attempt_at)` para o worker.
9. Índice `booking(provider_id, start_at)` para agenda.
10. Índice de auditoria `(entity, entity_id, created_at)`.

## Transações e isolamento

- Isolamento padrão `READ COMMITTED`.
- Reserva: `pg_advisory_xact_lock(namespace, provider_id)` → checagem de disponibilidade → insert booking → insert occupancy → insert idempotency → insert outbox → insert audit → COMMIT.
- Motivo do advisory lock: a exclusion constraint sozinha **gera deadlocks em convoy** sob alta contenção (ver `18-experiment-evidence.md`); o lock serializa por profissional e mantém a constraint como última defesa.
- Reagendamento: `SELECT ... FOR UPDATE` na reserva (ordem de locks: sempre advisory do profissional → reserva) → validar alvo → atualizar occupancy → evento.
- Cancelamento: `FOR UPDATE` na reserva → `released_at` na occupancy → evento.
- Tratamento de `40P01` (deadlock) e `40001` (serialization): retry limitado com jitter; nunca retry cego de efeito colateral externo.

## RLS (defesa em profundidade, proposta)

- Aplicação usa papel sem BYPASSRLS.
- `booking`/`customer`: policy por `app.organization_id` no MVP (organização única); política por `app.provider_id` para o papel de profissional é opcional em P1.
- Funções de `SECURITY DEFINER` restritas a operações específicas.
- A POC demonstrou RLS por profissional com IDOR bloqueado (`18-experiment-evidence.md`).

## Migrações

- Uma ferramenta só (a escolher com a stack).
- DDL transacional no PostgreSQL.
- Expand/contract para mudanças destrutivas; nunca remover coluna no mesmo deploy.
- Toda migração tem teste de ida e volta em banco descartável.
- Constraints pesadas: criar índice concorrente fora da transação quando necessário (volume futuro).

## Backup e retenção

- `pg_dump -Fc` documentado + teste de restauração com checksum (executado na POC: 73.000 linhas, md5 idêntico).
- WAL archiving/PITR: P2.
- Retenção: reservas canceladas e auditoria por prazo configurável; anonimização de clientes P1.
- Exportação completa dos dados do operador: P0 (dump documentado já atende ao mínimo).

## O que este modelo não cobre

- Recursos físicos (salas/equipamentos) — extensão futura do ledger (`resource_id`).
- Capacidade > 1 (turmas) — o ledger unitário precisaria de contador/faixa de capacidade.
- Multi-tenant — exigiria `organization_id` em todas as policies e revisão completa.
