# 07 — Rate Limiting Distribuído (G-A5, Frente F)

## 1. Limitação reproduzida

O limitador original é um token bucket **em memória, por processo**. Duas instâncias
da API têm dois conjuntos de tokens; portanto, `burst` por instância significa
`2 × burst` no total. Ele não é global, e não há coordenação entre processos.

## 2. Comparação

| Opção | Consistência entre instâncias | Contenção | Memória | Latência | Operação | Indisponibilidade | Veredito |
|---|---|---|---|---|---|---|---|
| **F1** local | nenhuma (por processo) | mutex local | pequena | **baixa** | simples | não depende do banco | mantida como default |
| **F2** PostgreSQL transacional | **uma linha por chave, correta** | linha do bucket serializa | no banco | **maior sob a mesma chave** | sem infra nova | falha aberta (a operação já depende do banco) | **implementada como opção** |
| F3 storage dedicado (ex. Redis) | forte | baixa | externa | baixa | **nova infraestrutura** | novo ponto de falha | não justificada agora |
| F4 híbrido | forte onde importa | média | mista | média | média | complexo | não necessário |

## 3. Implementação F2

- Migração `0007`: tabela `app.rate_limit_bucket` + função
  `app.rate_limit_take(key, rate, burst, now)` `SECURITY DEFINER` com
  `search_path = pg_catalog, app`.
- `ah_app` **não tem DML direto** na tabela; só `EXECUTE` na função.
- A função faz upsert, `SELECT ... FOR UPDATE`, recarga por tempo decorrido e
  consome 1 token de forma atômica. Duas instâncias concorrentes serializam na linha.
- Identificadores são **hasheados com SHA-256** antes de chegar ao banco; nenhum IP
  ou e-mail cru é persistido.
- Configuração: `RATE_LIMIT_BACKEND=memory|postgres` (default `memory`).
- Em erro de banco, `Allow` retorna verdadeiro (fail-open): a operação protegida
  também precisa do PostgreSQL; um limitador indisponível não deve derrubar tudo.
  Isso é documentado, não oculto.

## 4. Testes executados

| Teste | Resultado |
|---|---|
| Go: duas instâncias de limitador, 20 requisições concorrentes, burst 5 | **exatamente 5 permitidas**, 15 negadas |
| Isolamento de chaves | outra chave não é afetada |
| Chave persistida | 64 hexadecimais (SHA-256), nunca o identificador cru |
| Recarga após janela | permitida |
| HTTP: burst 5, 10 requisições alternando as instâncias 18080/18081 | **5×200 + 5×429** |
| Limpeza | `retention` remove buckets ociosos após 24 h |

Evidências: `evidence/03-shared-rate-limit.log`,
`internal/identity/ratelimit_integration_test.go`.

## 5. Custos medidos

200 requisições idempotentes no mesmo IP com limitador PostgreSQL (pool 20):
p50 ~650 ms, p95 ~1,1 s. Na R2, com limitador em memória, a mesma carga tinha
p95 ~138 ms. A diferença é a espera na **mesma linha de bucket**, não no ledger de
reservas. Conclusão: F2 é adequado para endpoints de baixo volume e alto valor
(login, reset, criação de reserva), mas não é gratuito sob rajada de um único IP.

## 6. Endpoints prioritários

| Endpoint | Necessidade | Recomendação |
|---|---|---|
| Login / reset | alta (força bruta) | F2 se multi-instância |
| Criação pública de reserva | alta (abuso/DoS) | F2 se multi-instância; observar contenção |
| Disponibilidade pública | média (leitura) | F1 ou F2 com chave mais granular |
| Gestão por token | baixa (token 256 bits) | F1; avaliar F2 |
| Admin autenticado | média | sessão + F1 |

## 7. Limitações

- Uma linha por chave limita a taxa de um atacante com muitos IPs, não a de um IP só.
- `X-Forwarded-For` continua ignorado (sem proxy confiável).
- Não há rate limit por usuário autenticado, só por IP/e-mail.
- Fail-open é uma escolha de disponibilidade; numa operação com banco saudável o
  limitador funciona.
- Não há teste de abuso real (ataque distribuído).

## 8. Parecer

**Implementado e testado** como backend opcional. Default permanece memória.
A comparação não justifica Redis. A escolha de backend por endpoint é operacional.
