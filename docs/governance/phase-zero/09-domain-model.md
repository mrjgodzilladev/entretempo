# 09 — Modelo de domínio (G3)

Estilo: monólito modular, domínio rico nos agregados centrais, aplicação transacional.
Termos do domínio em `GLOSSARY` do produto (a criar na implementação).

```
┌──────────────────────────────────────────────────────────────────┐
│                        Public Interface                          │
│  booking page · manage token · status · cancel/reschedule         │
└───────────────────────────────┬──────────────────────────────────┘
                                │
┌───────────────────────────────▼──────────────────────────────────┐
│                     Administrative Interface                     │
│  agenda · settings · services · providers · customers · health   │
└───────────────────────────────┬──────────────────────────────────┘
                                │
┌───────────────────────────────▼──────────────────────────────────┐
│                        Application Services                      │
│  BookingApp · AvailabilityApp · ProviderApp · NotificationApp …  │
└──────┬────────────┬────────────┬────────────┬────────────┬───────┘
       │            │            │            │            │
 ┌─────▼─────┐ ┌────▼────┐ ┌─────▼─────┐ ┌────▼─────┐ ┌────▼──────┐
 │  Booking  │ │Availability│ │ Providers │ │ Services │ │ Customers │
 └─────┬─────┘ └────┬────┘ └─────┬─────┘ └────┬─────┘ └────┬──────┘
       │            │            │            │            │
       └────────────┴────────────┴─────┬──────┴────────────┘
                                      │
          ┌───────────────┬───────────▼────────┬────────────────┐
          │ Organization  │  Identity & Access │     Audit      │
          └───────────────┴───────────┬────────┴────────────────┘
                                      │
          ┌───────────────┬───────────▼────────┬────────────────┐
          │ Notifications │     Persistence    │    Operations  │
          └───────────────┴────────────────────┴────────────────┘
```

## Módulos e responsabilidades

| Módulo | Responsabilidade | Não é responsável por |
|---|---|---|
| Organization | Identidade da instalação, fuso, idioma, configurações | Usuários, reservas |
| Identity & Access | Usuários, credenciais, sessões, papéis, autorização | Dados de cliente final |
| Providers | Profissionais, fuso, serviços habilitados, ativo/inativo | Disponibilidade |
| Services | Catálogo de serviços, duração, buffers | Ocupação |
| Availability | Regras semanais, exceções, feriados, bloqueios, cálculo de slots | Criar reserva |
| Booking | Agregado da reserva, estados, ocupação, idempotência, tokens | Enviar e-mail |
| Customers | Dados mínimos do cliente, busca, retenção | Credenciais de equipe |
| Notifications | Outbox, templates, worker, retentativas, diagnóstico de fila | Estado da reserva |
| Audit | Trilha imutável de transições e ações sensíveis | Regra de negócio |
| Persistence | Repositórios, migrações, transações, constraints | Regras de domínio |
| Public Interface | Rotas sem sessão, rate limit, tokens | Regras administrativas |
| Administrative Interface | Sessão, CSRF, telas e ações da equipe | Cálculo de disponibilidade |

## Agregados e entidades

### Booking (agregado raiz)
```
Booking
  id
  organization_id
  provider_id
  service_id
  customer_id
  start_at        timestamptz
  end_at          timestamptz
  occupied_range  tstzrange  -- [start - buffer_before, end + buffer_after)
  status          confirmed | cancelled | completed | no_show | rescheduled
  source          public | admin | reception
  created_by      user_id?
  notes
  idempotency_key_id?
  superseded_by_id?
  cancelled_at, cancellation_reason
  created_at, updated_at
```

Invariantes do agregado:

- **I1** ocupação ativa nunca sobrepõe outra do mesmo profissional (garantida no banco).
- **I2** `end_at > start_at`; duração = serviço, salvo ajuste administrativo auditado.
- **I3** `occupied_range = [start_at − buffer_before, end_at + buffer_after)`.
- **I4** transição só pelos estados permitidos.
- **I5** cancelamento libera ocupação; conclusão/no-show mantêm para histórico.
- **I6** nunca há hard delete.
- **I7** `start_at`/`end_at` são imutáveis após criação; reagendar cria/atualiza com evento auditado (ver estado).

### Professional
```
Professional: id, organization_id, user_id?, display_name, timezone (IANA),
              active, color, created_at, updated_at
```

### Service
```
Service: id, organization_id, name, duration_minutes, buffer_before_minutes,
         buffer_after_minutes, active, description
```

### ServiceProvider (N:N)
```
ServiceProvider: service_id, provider_id, PRIMARY KEY (service_id, provider_id)
```

### AvailabilityRule
```
AvailabilityRule: id, provider_id, weekday (0..6), start_local time, end_local time,
                  effective_from date?, effective_to date?, active
```
Interpretação: horário de parede no fuso do profissional.

### AvailabilityException
```
AvailabilityException: id, provider_id, date, kind (unavailable | extra),
                        windows (jsonb ou tabela filha), reason
```

### Holiday
```
Holiday: id, organization_id, date, name, scope (organization | provider?)
```

### Block
```
Block: id, provider_id, during tstzrange, reason, created_by, created_at
```

### Customer
```
Customer: id, organization_id, name, email, phone?, notes?, created_at, updated_at
```
Minimização: sem documentos, endereço ou dados sensíveis no MVP.

### OutboxMessage
```
OutboxMessage: id, organization_id, dedupe_key UNIQUE, kind, booking_id?,
               recipient, payload jsonb, status (pending|sent|failed|dead),
               attempts, next_attempt_at, last_error, sent_at
```

### BookingToken
```
BookingToken: id, booking_id, token_hash (SHA-256), scope (manage|cancel|reschedule),
              expires_at, revoked_at?, used_at?, created_at
```

### IdempotencyKey
```
IdempotencyKey: scope, key, request_hash, booking_id?, response jsonb?,
                created_at, expires_at
PRIMARY KEY (scope, key)
```

### User / Session
```
User: id, organization_id, email UNIQUE, password_hash (Argon2id), role, status,
      totp_secret?, created_at, last_login_at?
Session: id, user_id, token_hash, created_at, expires_at, revoked_at?, ip?, user_agent?
```

## Eventos de domínio

`BookingRequested`, `BookingConfirmed`, `BookingCancelled`, `BookingRescheduled`,
`BookingCompleted`, `BookingNoShow`, `BlockCreated`, `BlockRemoved`,
`ProviderDeactivated`, `OutboxMessageQueued`, `OutboxMessageSent`, `OutboxMessageDead`.

Publicação: dentro da transação, gravando na outbox. Consumo: worker interno. Sem broker externo no MVP.

## Mapa de contexto

- Booking → Availability (consulta de slots), Providers, Services, Customers.
- Notifications → eventos da Outbox (não acessa Booking diretamente além do payload).
- Audit → eventos de transição.
- Interfaces → Application Services → domínio.
- Persistence é infraestrutura compartilhada; nenhum módulo de domínio conhece SQL diretamente.

## Regras de fronteira

1. Nenhum módulo lê tabelas de outro módulo diretamente; usa repositório/consulta do dono.
2. A transação de reserva é única e contém: lock do profissional, validação, inserção da ocupação, idempotência, outbox e auditoria.
3. Tempo é sempre `timestamptz` + IANA; regras de parede são `date`/`time`.
4. A disponibilidade é uma **projeção**; nunca uma autorização.
