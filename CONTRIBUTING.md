# Contribuindo

Estado atual: fundação M1. O produto de agendamento ainda não existe.

## Antes de enviar mudanças

1. Leia `docs/architecture/modules.md` e respeite as fronteiras.
2. `make lint` e `make test` devem passar.
3. Testes de integração exigem PostgreSQL real: defina `TEST_DATABASE_URL`.
   **SQLite não substitui PostgreSQL.**
4. `make ci` roda tudo o que está disponível e informa skips.

## Estilo

- Go: `gofmt`, erros explícitos, sem `panic` em código de domínio.
- TypeScript: `strict`, sem `any` implícito.
- SQL: migrações têm `up` e `down`; nunca destrutivas no mesmo release
  (expand/contract).
- Nenhum segredo, token, e-mail ou dado pessoal em logs.

## Migrações

```bash
# criar migrations/0002_descricao.up.sql e .down.sql
./bin/appointmenthub migrate up
./bin/appointmenthub migrate down
```

Toda migração precisa ser testada em banco vazio e revertida.

## Commits

Convenção proposta (não executada nesta operação): Conventional Commits, por
exemplo `feat(foundation): add health endpoints`. O repositório ainda não foi
inicializado e nenhum commit é feito sem autorização do proprietário.
