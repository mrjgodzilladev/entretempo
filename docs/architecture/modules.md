# Module contracts

## Map (M2 + AH-GOV-003)

```
cmd/appointmenthub
  └── internal/httpserver ──► config, health, i18n, apperr, identity, scheduling
          │
          ├── internal/identity ──────► database
          ├── internal/scheduling ────► database, notifications, audit, authz
          ├── internal/notifications ─► database
          └── internal/health ───────► interfaces (Pinger, MigrationStatus)

internal/database ──► pgxpool
internal/migrate  ──► pgxpool
internal/logging, internal/i18n, internal/authz, internal/apperr, internal/audit
```

## Rules

| Module | May import | Must not import |
|---|---|---|
| `config` | stdlib | any internal package |
| `apperr` | stdlib | any internal package |
| `logging` | stdlib | any internal package |
| `i18n` | stdlib | any internal package |
| `authz` | stdlib | infrastructure |
| `health` | stdlib | `database`, `migrate`, `httpserver` |
| `database` | `pgxpool` | `health`, `httpserver`, domain |
| `migrate` | `pgxpool` | `httpserver`, domain |
| `httpserver` | `config`, `health`, `i18n`, `apperr`, `identity`, `scheduling` | `database`, `migrate` |
| `scheduling` | `database`, `notifications`, `audit`, `authz` | `httpserver` |
| `identity` | `database` | `httpserver`, `scheduling` |
| `notifications` | `database` | `httpserver`, `scheduling` |
| `cmd` | all | — |

`scripts/check-boundaries.sh` enforces the critical edges in CI.

## Why

- `health` depends on interfaces, not implementations, so readiness is
  testable with fakes.
- `httpserver` receives dependencies; it does not build pools or services.
- `database` and `migrate` are infrastructure and know nothing about HTTP.
- Domain modules own their SQL for now (accepted M2 trade-off); they do not
  import the HTTP layer.

## Known debt

- `scheduling` mixes domain rules with SQL and is a large package.
- `identity` and `scheduling` both talk to the database directly instead of
  repository interfaces.
- Refactoring these is backlog work in AH-GOV-003's `11-BACKLOG.md`, not a
  blocker for private homologation.
