# 06 — Identidade, Autorização e RLS (G-A5, Frente E)

## 1. Modelo recuperado

- Uma organização por instalação; o schema suporta N para provar isolamento.
- `app_user.organization_id NOT NULL` → entidade **organizacional**.
- `session` referencia `app_user` → escopo derivado da organização do usuário.
- `password_reset_token` referencia `app_user` → idem.
- Papéis: `admin`, `professional`, `reception`; autorização no servidor pela matriz + `CanAccessProvider`.
- Dois papéis PostgreSQL: `ah_owner` (dono/DDL/migração) e `ah_app` (runtime, `NOSUPERUSER NOBYPASSRLS`).

## 2. Fatos medidos (`TestIdentityRLSSurface`)

| Fato | Resultado |
|---|---|
| `ah_app` é superusuário / `BYPASSRLS` | **não / não** |
| RLS em `app_user`, `session`, `password_reset_token`, `organization` | **desabilitado** |
| RLS em `booking`, `professional` | **habilitado** |
| `ah_app` lê `app_user` de duas organizações | **sim** (2 linhas) |
| `ah_app` com contexto org 1 lê `professional` | **1** (filtrado) |
| `ah_app` sem contexto lê `professional` | **0** (default-deny) |
| Sessão da org 1 valida org 1; sessão da org 2 valida org 2 | **sim** |
| Revogar sessão de um usuário | não afeta a sessão de outro |
| Pool reutilizado entre requisições | nenhum vazamento de GUC (testes R2/anteriores) |

O teste usa a role real de runtime, não o dono nem superusuário. A documentação
PostgreSQL 18 confirma que dono/superusuário/BYPASSRLS ignoram RLS; por isso
testes com eles não provariam nada.

## 3. Estratégias comparadas

| Estratégia | Isolamento | Complexidade | Risco de quebrar login | Veredito |
|---|---|---|---|---|
| **E1** status quo documentado | parcial: tabelas globais legíveis pelo runtime | baixa | nenhum | **mantida nesta operação** |
| **E2** RLS nas tabelas de identidade + funções `SECURITY DEFINER` estreitas para login/sessão/reset | forte | média-alta | alto se mal desenhado | recomendada para M3 |
| E3 schema/role de autenticação separado | forte | alta | médio | possível, mas mais infraestrutura |
| E4 revogar DML direto e expor apenas funções para todo o ciclo de identidade | forte | alta | alto | alvo de longo prazo |

Aplicar RLS indiscriminadamente seria errado: login por e-mail e validação de sessão
precisam ler antes de existir contexto de organização. Uma política org-scoped
sem contexto bloquearia o próprio login.

## 4. Riscos residuais classificados

| ID | Severidade | Descrição | Mitigação atual | Ação futura |
|---|---|---|---|---|
| S9 | **Média** | `ah_app` pode ler todos os `app_user` (hashes de senha) e `session` se houver SQL injection ou módulo comprometido | consultas parametrizadas, role sem DDL, sem bypass de RLS no domínio | E2/E4: funções estreitas + RLS |
| S9b | Média | `ah_app` pode criar/alterar usuários (o `bootstrap` usa essa role) | operação de um único operador; auditável | mover bootstrap/gestão para função ou role de manutenção |
| S9c | Baixa | Sessões não expiram fisicamente; só são revogadas/marcadas | TTL lógico + comando `retention` | agendar o expurgo |
| S10 | Baixa | Rotas de gestão por token sem rate limit | token de 256 bits | limitador compartilhado |

Em instalação de uma organização o impacto é menor; em multi-tenancy SaaS seria
mais grave - e o produto **não** é SaaS multi-tenant.

## 5. Autorização (além de RLS)

- Rotas admin exigem sessão + permissão + CSRF em mutações.
- Profissional limitado ao próprio `provider_id` por `CanAccessProvider` e pela policy de `booking`.
- Teste HTTP entre organizações executado nesta operação: org 2 vê 0 serviços,
  0 profissionais, 0 reservas; cancelar reserva da org 1 → **404**.
- Nenhuma escalada de privilégio foi encontrada.

## 6. Decisão

**Não aplicar RLS nesta operação.** A ausência é documentada, testada e classificada
como risco médio, não vulnerabilidade explorável direta. O desenho E2/E4 fica para M3,
com critérios: funções `SECURITY DEFINER` com `search_path` fixo, testes com `ah_app`,
testes de login/sessão/reset, e migração de privilégios sem quebrar o bootstrap.
