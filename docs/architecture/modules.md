# Contratos de módulos (M1)

## Mapa

```
cmd/appointmenthub
  └── internal/httpserver ──► internal/config
          │                  internal/health ──► (interfaces)
          │                  internal/i18n
          │                  internal/apperr
          └── internal/database ──► pgxpool
              internal/migrate  ──► pgxpool
              internal/logging
              internal/config
```

## Regras

| Módulo | Pode importar | Não pode importar |
|---|---|---|
| `config` | stdlib | qualquer pacote internal |
| `apperr` | stdlib | qualquer pacote internal |
| `logging` | stdlib | qualquer pacote internal |
| `i18n` | stdlib | qualquer pacote internal |
| `health` | stdlib | `database`, `migrate`, `httpserver` |
| `database` | `pgxpool` | `health`, `httpserver` |
| `migrate` | `pgxpool` | `httpserver` |
| `httpserver` | `config`, `health`, `i18n`, `apperr` | `database`, `migrate` |
| `cmd` | todos | — |

A checagem é executada por `scripts/check-boundaries.sh` no CI local.

## Por que

- `health` define interfaces (`Pinger`, `MigrationStatus`) para não depender da
  implementação. Isso permite testar readiness com dublês.
- `httpserver` recebe as dependências, não as constrói.
- `database` e `migrate` são infraestrutura; não conhecem HTTP.
- Os módulos de domínio (Organization, Providers, Services, Availability,
  Booking, Customers) entram em M2+ e deverão seguir as mesmas regras:
  domínio não importa infraestrutura.

## Módulos futuros (não implementados)

`organization`, `identity`, `providers`, `services`, `availability`, `booking`,
`customers`, `notifications`, `audit`. Cada um com repositório próprio e
dependência apenas de contratos do domínio.
