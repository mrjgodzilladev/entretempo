# 08 — M2A Gate

Gate intermediário antes da integração M2B às rotas HTTP.

## 1. Checklist

| Item | Status | Evidência |
|---|---|---|
| Testes unitários | **PASS** | `go test ./...`; CI local |
| Testes de integração PostgreSQL | **PASS** | `TEST_DATABASE_URL` + `TEST_MIGRATION_URL` |
| Matriz de autorização negativa | **PASS (representativa)** | `authz_test.go`; `TestRLSCrossOrganization`; privilégio cruzado bloqueado |
| Testes de revogação | **PASS** | mudança de papel, senha, logout, desativação |
| Testes de isolamento | **PASS** | RLS org + profissional; 3 ciclos no mesmo pool |
| Testes de sessão | **PASS** | CSRF, expiração, rotação, logout |
| Testes de CSRF | **PASS (HTTP)** | admin block com CSRF 201; sem CSRF 403 |
| Testes de abuso controlado | **PASS (unitário)** | rate limiter; não há teste de carga de abuso |
| Auditoria de dependências | **PASS** | `npm audit`: 0; licenças permissivas; `go list -m all` |
| Race detector | **PASS** | `go test -race -p 1 ./internal/...` |

## 2. Falhas impeditivas

Nenhuma falha impeditiva nas operações implementadas.

## 3. Ressalvas (não bloqueiam M2A privado, bloqueiam produção)

| ID | Ressalva | Impacto |
|---|---|---|
| G1 | Matriz de autorização não é exaustiva (papel × ação × recurso) | Médio |
| G2 | Rate limit em memória, não distribuído | Médio com múltiplas instâncias |
| G3 | Sem MFA | Médio |
| G4 | Sem teste de CSRF/XSS em navegador real | Médio |
| G5 | `APP_COOKIE_SECURE=false` no laboratório HTTP | Baixo (local) |
| G6 | Sem política de proxy confiável | Médio atrás de proxy |
| G7 | Sem verificação de e-mail | Baixo |
| G8 | Sem teste de abuso de reservas em carga | Médio |

## 4. Veredito

**M2A APROVADO COM RESSALVAS** para continuidade em regime privado de pré-alpha.

Não é aprovação de produção. As ressalvas G1–G8 devem ser tratadas antes de qualquer exposição pública.

## 5. Condições para M2B

- O protocolo de concorrência deve ser validado (G2 desta operação).
- Nenhuma operação de reserva deve ser exposta sem autorização, escopo e validação.
- Os testes de domínio devem cobrir os cenários mínimos.
