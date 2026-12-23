# 07 — API, Idempotência e Experiência de Erro (G5, Frente G)

## 1. Superfície HTTP existente

### Público (sem sessão)

| Método e rota | Corpo | Sucesso | Erros previstos |
|---|---|---|---|
| `GET /api/v1/public/{slug}` | — | 200 organização | 404 |
| `GET /api/v1/public/{slug}/services` | — | 200 lista | 404 |
| `GET /api/v1/public/{slug}/providers?service_id=` | query | 200 lista | 400, 404 |
| `GET /api/v1/public/{slug}/availability?service_id&provider_id&from&to` | query | 200 `{timezone, organization_timezone, slots}` | 400, 404, 429 |
| `POST /api/v1/public/{slug}/bookings` | JSON + `Idempotency-Key` | 201, ou 200 replay | 400, 409, 422, 429, 503 |
| `GET /api/v1/public/{slug}/manage/{token}` | — | 200 reserva | 404 |
| `POST …/manage/{token}/cancel` | — | 200 reserva | 404, 409 |
| `POST …/manage/{token}/reschedule` | `{start}` | 200 reserva + token novo | 400, 404, 409, 503 |

### Autenticação

`POST /api/v1/auth/login`, `POST /logout` (sessão+CSRF),
`GET /me`, `POST /password/change` (sessão+CSRF),
`POST /password/reset/request`, `POST /password/reset/confirm`.

### Administração (sessão + CSRF quando mutação + permissão)

Profissionais (listar/criar), serviços (listar/criar), vínculo serviço↔profissional,
regras, exceções, bloqueios, reservas (listar/criar/cancelar/reagendar/transferir),
clientes (busca), diagnóstico, disponibilidade administrativa, usuários
(criar, papel, status).

## 2. Contratos

- Entrada JSON estrita: `DisallowUnknownFields`, 1 MiB, um documento.
- Saída JSON com `Content-Type: application/json; charset=utf-8`.
- Datas civis em `YYYY-MM-DD`; instantes em RFC3339.
- DTOs de instante normalizam para UTC; o fuso IANA vai em campo próprio.
- Não há campos de organização no payload: escopo vem da sessão ou do slug.
- Não há paginação. Limites existentes: busca de clientes 20; disponibilidade 62 dias; listagem de reservas por intervalo; corpo 1 MiB; timeout HTTP 10 s.
- `X-Request-ID` é gerado pelo servidor (8 bytes aleatórios), devolvido no header e no envelope de erro; nunca aceito do cliente.
- Versionamento por prefixo `/api/v1`; não há política de deprecação.

## 3. Taxonomia de erro

| Classe | Código | HTTP | Exemplo |
|---|---|---|---|
| Entrada | `invalid_input` | 400 | JSON inválido, campo desconhecido, relógio inválido |
| Domínio | `conflict` | 409 | horário indisponível, janela de cancelamento, serviço inativo |
| Domínio | `idempotency_key_reuse` | 422 | mesma chave, payload diferente |
| Autorização | `unauthorized` / `forbidden` | 401 / 403 | sem sessão; sem CSRF; papel sem permissão |
| Recurso | `not_found` | 404 | id inexistente, token inválido, outra organização |
| Abuso | `rate_limited` | 429 | limites públicos/login |
| Infra | `unavailable` | 503 | lock timeout, falha de serialização, banco indisponível |
| Interno | `internal` | 500 | erro não classificado; detalhe só no log do servidor |

O envelope é `{error:{code,message,request_id}}`. Nenhuma mensagem contém SQL,
stack trace, DSN, credencial ou caminho interno. Verificado no smoke.

## 4. Idempotência

Escopo `booking:create`, PK `(organization_id, scope, key)`.

| Situação | Comportamento | Verificado |
|---|---|---|
| Primeira requisição | cria e memoriza `booking_id` | sim |
| Repetição, mesmo payload | devolve a mesma reserva, `replayed=true` | sim (Go e HTTP) |
| Mesma chave, payload diferente | 422, sem efeito | sim (HTTP) |
| Concorrência com a mesma chave | as outras esperam o índice e fazem replay | sim (50 clientes Go; 100×2 HTTP) |
| Falha de validação/conflito | chave não persiste; retry é nova tentativa | sim |
| Timeout após commit | retry com a mesma chave recupera | sim (Go, resposta perdida) |
| Chave expirada | tratada como nova (sem job de limpeza) | não testado |

**Ressalvas**: erros não são memorizados; o replay não devolve o token de
gestão; a chave expira em 24 h mas nada a apaga; não há idempotência no
reagendamento (ver `06-CANCELLATION-RESCHEDULING.md`).

## 5. Testes executados na R2

Smoke HTTP completo (33/33 PASS, `evidence/final/07-http-smoke.log`):
fundação, login, CSRF, criação de catálogo, catálogo público, disponibilidade,
reserva, replay, chave reutilizada com payload diferente (422), conflito (409),
gestão por token, reagendamento, rotação de token, token antigo rejeitado (404),
cancelamento, cancelamento repetido, POST admin sem CSRF (403), rota admin sem
sessão (401), campo desconhecido (400), e-mail inválido (400), chave ausente
(400), envelope de erro sem vazamento.

Concorrência HTTP: 100 reservas no mesmo slot → 1×201 + 99×409; 200 requisições
idempotentes → 1×201 + 199×200; duas instâncias → 1×201 + 1×200 + 98×409.

Não executados: payload duplicado com id de outro proprietário via HTTP,
derrubada de conexão no meio da requisição, banco indisponível em rota
autenticada, timeout de cliente real.

## 6. Achados e correções

| ID | Achado | Ação |
|---|---|---|
| A1 | Erros de banco viravam 404 falso | **corrigido** na R2 |
| A2 | Falha de conexão virava 500 | **corrigido**: 503 `unavailable` |
| A3 | Token de gestão no log de path | **corrigido**: `[REDACTED]` |
| A4 | `decodeJSON` ignora dados após o primeiro documento | documentado |
| A5 | Rotas de gestão por token sem rate limit | documentado |
| A6 | Sem paginação/limite superior em listagens por intervalo | documentado |
| A7 | Reagendamento sem idempotência; resposta perdida bloqueia acesso | documentado (alto) |
| A8 | Sem política de deprecação da API | documentado |

## 7. Conclusão G5

Contratos existem, validação é estrita, erros são seguros e a idempotência de
criação funciona sob concorrência real. **PASS com ressalvas** de idempotência de
reagendamento, rate limit nas rotas de gestão e ausência de política de
paginação/versionamento.
