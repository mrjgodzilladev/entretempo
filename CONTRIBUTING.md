# Contributing

The project is pre-alpha. Small, focused changes with tests are welcome;
large redesigns should start as an issue.

## Before sending a change

1. Read `docs/ARCHITECTURE.md` and `docs/architecture/modules.md`; respect the
   module boundaries (`./scripts/check-boundaries.sh`).
2. `make lint` and `make test` must pass.
3. Integration tests need a **real PostgreSQL**:
   `TEST_DATABASE_URL` (runtime role) and `TEST_MIGRATION_URL` (schema owner).
   **SQLite is not a substitute.**
4. `make ci` runs everything available and reports every skip explicitly.
5. New migrations need both `up` and `down` SQL and must pass
   `go test ./internal/migrate` against a disposable database.
6. Do not include real customer data, secrets, tokens or personal data in
   tests, logs or fixtures. Use `example.test` addresses and fictional names.

## Style

- Go: `gofmt`, explicit errors, no `panic` in domain code.
- TypeScript: `strict`, no implicit `any`.
- SQL: reversible migrations; prefer expand/contract for destructive changes.
- Portuguese or English are both fine in prose; the UI catalog is pt-BR/en.

## Commits

Conventional Commits, for example `feat(scheduling): enforce occupancy
reference integrity`. Keep one logical change per commit and explain *why* in
the body when the diff is not self-evident.

## License of contributions

By contributing you agree that your contribution is licensed under the
repository license (Apache-2.0, provisional). No contributor license agreement
is in place yet; this will be revisited before public releases.
