# 00 — Baseline

**Operation**: AH-GOV-003 · **Date**: 2026-12-23 · **Owner**: MRJGodzilla ·
**Executor**: SubQ Savant 1.4 (agent) · **Regime**: pre-alpha, private

## 1. Starting state

- Directory: `~/Documentos/Github/appointmenthub/` (Linux).
- **No Git repository** existed, and no parent directory is a Git repository
  (verified with `git rev-parse --show-toplevel`). The project root was
  confirmed before `git init`.
- No remote, no commits, no tags at start.
- Working tree: 602 files in the baseline manifest (excluding
  `web/node_modules`, `web/dist`, `bin`, `.playwright-mcp` and the new
  AH-GOV-003 directory).

## 2. Baseline evidence

| Item | Value |
|---|---|
| Manifest | `evidence/00-baseline-sha256.txt` (602 files) |
| Snapshot | `snapshot/ah-gov-003-baseline.tar.gz` |
| Snapshot SHA-256 | `14c87b926f20970b9dc1fa3321df60c07a0320a3ab993df094db5d0ddee5bb18` |

The snapshot is kept locally and is excluded from Git; its hash is recorded
here. Nothing in the baseline was deleted or rewritten.

## 3. Confirmed stack

| Layer | Confirmed |
|---|---|
| Go | 1.27.4 (`go version`) |
| Node / npm | 26.13.1 / 12.2.3 |
| PostgreSQL | 18-alpine in Podman (host has no `psql`; the disposable lab ran in a container) |
| Frontend | Svelte 5.63, TypeScript 5.9, Vite 8.4 |

The charter's reference stack (Go, PostgreSQL, Svelte, TypeScript) matches.
No framework was replaced.

## 4. Baseline quality state (executed before fabrication)

| Check | Result |
|---|---|
| `go test -p 1 ./...` with real PostgreSQL | PASS (all packages) |
| `go test -race` on core packages | PASS |
| `go vet`, `go build`, `gofmt` | PASS |
| Boundary contract | PASS |
| Frontend `svelte-check` / `vite build` | 0 errors, 0 warnings / PASS |

The integration database was a disposable PostgreSQL 18 container owned by a
non-superuser runtime role (`ah_app`, no `BYPASSRLS`) with an owner role
(`ah_owner`).

## 5. Recovered prior operations

| Operation | Content | State |
|---|---|---|
| Phase Zero | research, PRD, domain model, 8 ADRs | M0 done |
| AH-GOV-001 | foundation (config, logging, health, migrations, CI, locks, outbox lab) | M1 conditionally homologated |
| AH-GOV-002 | identity, authorization, RLS, booking domain, concurrency, HTTP benchmarks | M2 delivered |
| AH-GOV-002 R2 | reverification and nine corrections | M2 ready with caveats |
| AH-GOV-002A | reschedule idempotency/limit, rate limit, outbox worker, retention, MFA review | M2 private homologation with caveats |

**Historical conclusion preserved**: M2 is ready for private homologation
*with caveats*; public exposure is NO-GO; G9 is pending human homologation;
M3 was not started. Publishing source code is not authorization to expose a
service.

## 6. Decisions D1–D10 (recovered, not re-decided)

| ID | Decision | State |
|---|---|---|
| D1 | Entretempo preliminary, AppointmentHub codename | not homologated |
| D2 | Apache-2.0 intended, subject to legal audit | not homologated |
| D3 | Go + PostgreSQL + Svelte/TS strict, modular monolith | maintained |
| D4 | P0 with cuts (reminders, dedicated reception UI, advanced audit → P1) | partial |
| D5 | One organization per installation | maintained |
| D6 | PT-BR MVP, structural EN | maintained |
| D7 | Identity/session/tokens | implemented |
| D8 | Sinal admin, Papel & Tinta public | not homologated |
| D9 | Provisional retention (24 m PII/audit, 30 d outbox) | legal review pending |
| D10 | Concurrency via locks + exclusion constraint | implemented |

## 7. Limits inherited

No real personal data, no real e-mail, no external services, no deploy, no
force push, no public exposure, no homologation on the owner's behalf. This
operation maintained them.
