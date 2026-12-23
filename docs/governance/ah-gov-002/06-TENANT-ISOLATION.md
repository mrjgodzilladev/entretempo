# 06 — Tenant Isolation (M2A)

## 1. Modelo

O produto opera **uma organização por instalação**, mas o schema suporta N para provar isolamento e evitar acoplamento a um único tenant. Não há multi-tenancy SaaS: não há billing, onboarding de terceiros nem UI de troca de organização.

## 2. Papéis de banco

| Papel | Uso | Privilégios |
|---|---|---|
| `ah_owner` | dono do schema e das migrações | DDL; sem BYPASSRLS |
| `ah_app` | runtime da aplicação | DML; **NOSUPERUSER NOBYPASSRLS**; não é dono das tabelas |

Verificado em `pg_roles`: ambos `rolsuper=f`, `rolbypassrls=f`.
A aplicação nunca conecta como `ah_owner`.

## 3. Contexto transacional

`database.InTx` executa, no início da transação:

```sql
SELECT set_config('app.organization_id', $1, true),
       set_config('app.user_role', $2, true),
       set_config('app.provider_id', $3, true)
```

`true` = escopo de transação (`SET LOCAL`). Não vaza para outra requisição mesmo com conexão reutilizada do pool.

## 4. Políticas RLS

| Tabela | Política |
|---|---|
| professional, service, availability_rule, availability_exception, holiday, block, customer, occupancy, booking_token, idempotency_key, outbox_message, audit_log | `organization_id = app.current_organization_id()` |
| booking | organização **E** (`role != professional` **OU** `provider_id = app.current_provider_id()`) |

`app_user`, `session` e `password_reset_token` **não** têm RLS: o login precisa consultar por e-mail antes de haver contexto de organização. Esses dados são de equipe, não de clientes; o acesso é limitado por código e privilégios. `service_provider` também não tem RLS (sem coluna de organização); é protegida pelas tabelas que referencia.

## 5. Provas executadas

| Prova | Resultado |
|---|---|
| Org 1 lê reserva da Org 2 | 0 linhas |
| Org 2 lê a própria reserva | 1 linha |
| Repetição 3× intercalada no mesmo pool | nenhum vazamento de GUC |
| Profissional 1 lê reserva do profissional 2 | 0 linhas |
| UPDATE cruzado entre organizações | 0 linhas afetadas |
| DELETE cruzado | 0 linhas afetadas |
| INSERT com organização alheia | violação de RLS (erro) |
| Mesmo provider_id e horário em organizações diferentes | ambas as reservas aceitas |
| Chaves de advisory lock por organização | sem falso conflito |

## 6. Limitações

- RLS não cobre `app_user`/`session` (justificado acima).
- Sem teste de isolamento via HTTP entre duas organizações autenticadas (o teste é de integração SQL/Go).
- Sem BYPASSRLS no runtime, mas `ah_owner` (migração) pode ler tudo: é o esperado.
- Sem multi-tenancy de clientes externos.
