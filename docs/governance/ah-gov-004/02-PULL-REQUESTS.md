# 02 — Pull requests, branches and runs

All work followed branch → commits → push → PR → CI → merge. No force push and
no ruleset bypass.

| PR | Branch | Title | Merge commit | CI run |
|---|---|---|---|---|
| [#12](https://github.com/mrjgodzilladev/entretempo/pull/12) | `feat/playwright-e2e` | test(e2e): run Playwright console flows in CI | `88d91f6` | [51425477269](https://github.com/mrjgodzilladev/entretempo/actions/runs/51425477269) |
| [#13](https://github.com/mrjgodzilladev/entretempo/pull/13) | `feat/shared-resources` | feat(scheduling): shared resources | `aaf17f3` | [51426970915](https://github.com/mrjgodzilladev/entretempo/actions/runs/51426970915) |
| [#14](https://github.com/mrjgodzilladev/entretempo/pull/14) | `feat/privacy-ops` | feat(privacy): operator export, anonymization and deletion | `522a547` | [51428608573](https://github.com/mrjgodzilladev/entretempo/actions/runs/51428608573) |
| [#15](https://github.com/mrjgodzilladev/entretempo/pull/15) | `feat/recurrence-preview` | feat(recurrence): bounded RFC 5545 expansion | `3c3382e` | [51429883351](https://github.com/mrjgodzilladev/entretempo/actions/runs/51429883351) |
| [#16](https://github.com/mrjgodzilladev/entretempo/pull/16) | `feat/mfa-key-rotation` | feat(auth): MFA encryption key rotation | `ae83bbe` | [51431153595](https://github.com/mrjgodzilladev/entretempo/actions/runs/51431153595) |

Post-merge CI on `main` also passed for every merge; the last is
[51432718066](https://github.com/mrjgodzilladev/entretempo/actions/runs/51432718066).

## Issues

- **#5 closed** by PR #12 (`Closes #5`).
- **#6, #7, #3, #1** progressed with a comment and remain open: each slice is
  partial by design.
- #2 received the reproducible RLS experiment; it remains open for the
  architectural decision.
- #8, #9, #10 were not started.

## Dependabot

A TypeScript 7 major PR failed CI and was closed with an explanation; the npm
Dependabot group now ignores TypeScript major updates until the frontend
toolchain is upgraded together.
