# 00 — Baseline · AH-GOV-003A

**Operation**: AH-GOV-003A · **Date**: 2026-12-23 · **Owner**: MRJGodzilla ·
**Executor**: SubQ Savant 1.4 (agent) · **Project**: Entretempo

## 1. Starting commit

| Item | Value |
|---|---|
| Commit | `4a208df9a830cb0ca9388ef1391cb2db973904b9` (`docs(governance): record the final local CI run`) |
| Branch | `main` |
| Commits | 8 |
| Remotes | 0 |
| Working tree | clean |
| Tracked files | 517 |
| Tree manifest SHA-256 (`git ls-tree -r \| sha256sum`) | `5ee64da515a6b2945d9b417b4b9a2ae112f9e470b8a1ec62674a2e63657b630a` |

No reset, clean, rebase, amend or history rewrite was performed. All eight
commits remain reachable.

## 2. Recovered state

- M0 Phase Zero, M1 foundation, M2 identity/scheduling are complete.
- AH-GOV-003 recorded 93/103 VERIFIED, 2 IMPLEMENTED, 2 PARTIAL, 2 BLOCKED,
  4 DEFERRED, with M2 ready for private homologation *with caveats*, public
  service NO-GO, G9 pending and M3 not started.
- D1–D10 preserved (naming, provisional license, stack, one org per install,
  PT-BR MVP, identity design, concurrency protocol, retention pending).
- Backlog and publication plan recovered from
  `docs/governance/ah-gov-003/{03,10,11,13}-*.md`.

## 3. Baseline verification before changes

Run on a fresh disposable PostgreSQL 18.7 container with `ah_owner`/`ah_app`
(no superuser, no `BYPASSRLS`):

| Check | Result |
|---|---|
| `go test -p 1 ./...` | PASS, no skips |
| `go test -race` core packages | PASS |
| `go vet`, `gofmt`, build, boundaries | PASS |
| Frontend `svelte-check`/build | 0 errors/0 warnings, PASS |

## 4. Constraints inherited

No public service exposure, no production deploy, no real customer data, no
automatic M3 promotion. Public source publication still requires the owner's
final confirmation of name, license and exposure report.
