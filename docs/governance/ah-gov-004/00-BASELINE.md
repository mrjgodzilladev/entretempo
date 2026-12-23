# 00 — Baseline · AH-GOV-004

**Operation**: AH-GOV-004 · **Date**: 2026-12-23 · **Owner**: MRJGodzilla ·
**Executor**: SubQ Savant 1.4 (agent) · **Project**: Entretempo

## Starting state

| Item | Value |
|---|---|
| Commit | `ed2f865` (23 commits) |
| Branch | `main`, tracking `origin/main` |
| Remote | `https://github.com/mrjgodzilladev/entretempo.git` (public) |
| License | Apache-2.0 adopted after the 003B technical review |
| Issues | 10 open |
| Milestones | 4 |
| CI | green (`51423455620`) |
| Working tree | clean |

Confirmed with `git status`, `git log`, `gh issue list`, `gh api
.../milestones` and `gh run list` before changing files.

## Recovered constraints

- Public **source** is authorized; public **service** and deploy are not.
- No real customer data, no force push, no history rewrite, no automatic M3.
- Production readiness is not claimed.
- The original 103-requirement denominator and the 32 AH-GOV-003A rows are
  preserved; AH-GOV-004 rows are separate.

## Baseline verification

Full Go suite, race detector, frontend check/build, OpenAPI consistency and
secret scan were re-run on a fresh disposable PostgreSQL 18 container: all
PASS (see `03-TESTS.md`).

## Final state

| Item | Value |
|---|---|
| Commit | `ae83bbe` + governance commit |
| Commits | 34 + governance |
| Pull requests merged | #12, #13, #14, #15, #16 |
| Issues closed | #5 |
| Issues progressed | #1, #3, #6, #7 |
| CI on `main` | green (`51432718066`) |
| Working tree | clean |
