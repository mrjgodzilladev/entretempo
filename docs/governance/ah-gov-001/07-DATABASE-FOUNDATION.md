# 07 — Database Foundation (G5)

**Banco**: PostgreSQL 18.7 no laboratório. Versão mínima suportada: **a fixar** após matriz de CI (a constraint de exclusão e `btree_gist` existem há muitas versões; a decisão depende do driver e do ecossistema).
**Proibido**: SQLite ou qualquer substituto silencioso.

## 1. Configuração da conexão

- Pool `pgxpool` com `MaxConns` configurável (10 no servidor, 5 em CLI), `MaxConnLifetime=1h`, `MaxConnIdleTime=30min`, `HealthCheckPeriod=1min`.
- `Open` falha imediatamente se o `Ping` falhar: nenhum servidor sobe “pronto” sem banco.
- Nenhuma credencial embutida; DSN vem do ambiente.

## 2. Runner de migrações

Implementado em `internal/migrate` + `migrations/`.

| Propriedade | Implementação |
|---|---|
| Arquivos pareados | `NNNN_nome.up.sql` / `.down.sql`; par incompleto é erro |
| Ordem | versão crescente |
| Checksum | SHA-256 do SQL `up`; divergência em migração já aplicada aborta |
| Transação | cada migração em uma transação (DDL transacional do PostgreSQL) |
| Concorrência | `pg_advisory_lock` durante toda a execução |
| Registro | `schema_migrations(version PK, name, checksum, applied_at)` |
| Up idempotente | migrações já aplicadas não repetem |
| Down | reverte as últimas N em ordem inversa |
| Status | não muta schema; consulta `to_regclass` |
| Falha no meio | rollback completo daquela migração |

## 3. Schema da fundação

```
schema_migrations:
  version text PK, name text, checksum text, applied_at timestamptz

app_meta:
  key text PK, value text, updated_at timestamptz
```

`0001_init` cria `app_meta` e insere `schema_owner=appointmenthub`; o `down` remove. Nenhuma tabela de domínio em M1.

## 4. Modelo futuro de ocupação (M2)

```
occupancy(
  organization_id, provider_id, during tstzrange, kind, booking_id, released_at,
  EXCLUDE USING gist (organization_id WITH =, provider_id WITH =, during WITH &&)
    WHERE (released_at IS NULL)
)
```

- `btree_gist` obrigatório.
- Índice GiST parcial para leitura de disponibilidade.
- A mesma constraint cobre reservas, buffers e bloqueios (ver `03-LOCK-PROTOCOL.md`).
- Nenhuma tabela de domínio foi criada em M1.

## 5. Verificações executadas

| Verificação | Resultado |
|---|---|
| Migração em banco vazio | **PASS** (`ahdev`, `ahgov_test`) |
| `Up` idempotente | **PASS** (segunda execução aplica 0) |
| `Status` com pendências | **PASS** |
| `Down` remove tabela e versão | **PASS** |
| Integração Go contra PostgreSQL real | **PASS** (`internal/database`, `internal/migrate`) |
| Backup/restore com checksum | **PASS** (source = restore) |
| Servidor de saúde com migrações em dia | **PASS** (`/readyz` 200) |
| Servidor com banco indisponível | **PASS** (503 em teste unitário) |

Logs: `evidence/logs/` e `evidence/02-backup-restore.log`.

## 6. Política de evolução

- Expand/contract: adicionar → migrar dados → trocar leitura → remover depois.
- Nunca remover coluna no mesmo release que para de usá-la.
- Índices pesados: `CREATE INDEX CONCURRENTLY` fora de transação quando o volume justificar.
- Toda migração tem teste up/down em banco descartável.
- Dados de backup seguem a política de retenção (D9).

## 7. Limitações

- Apenas 1 migração real; o runner suporta N, mas a sequência múltipla não foi exercitada além do teste unitário com `MapFS`.
- Sem teste de migração concorrente (dois processos) além do advisory lock por desenho.
- Sem PITR/WAL archiving (P2).
- Sem RLS implementada em M1 (esqueleto futuro).
