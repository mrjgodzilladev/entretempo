# 09 — Commits

Baseline: `4a208df9a830cb0ca9388ef1391cb2db973904b9` (8 commits from AH-GOV-003).
No commit was amended, rebased or rewritten. No force push was used (there is no
remote).

## AH-GOV-003A commits

| SHA | Subject |
|---|---|
| `864f41e346119579e2c09632e5a3970fe6da9a34` | feat(security): add trusted proxy policy and experimental TOTP MFA |
| `97ff38b02068b8cb3924d3bdf33f7ed789fcdf9c` | feat(scheduling): update services and professionals under locks |
| `9d0a8395eaeb12bd6ca0b0fdbe08ef6241f8ae80` | feat(web): support MFA challenge, enrollment and recovery codes |
| `6037517e6c3f6cc604244be1b0bc2934655ac8d6` | feat(observability): add metrics, ICS export and fuzzing |
| `5107c070e9dba62bb372c456f6f7b2ee0cda5769` | feat(web): add week/month calendar views and ICS download |
| `4fa53b82b6f4bc2baae92fe6351e72f21868042b` | chore(ci): validate OpenAPI, scan secrets and audit dependencies |
| `f2a108e24a6111f34025cc61e329878adda56c46` | feat(notifications): add SSRF-safe signed webhook sender |

A final docs commit adds the AH-GOV-003A record and updates the public docs; its
SHA cannot be written inside itself.

## Diff

`git diff --stat 4a208df..f2a108e`: **35 files, +3117 / −59** (plus the docs
commit). Author identity is `MRJGodzilla
<mrjgodzilladev@users.noreply.github.com>`; no personal e-mail is exposed.

## Staging inspection

Before each commit, `git status --short` was inspected and only the intended
paths were staged. `git log --stat` and the publication audit were run on the
resulting history. Nothing was fabricated: every commit contains code that was
executed by the test suite described in `02-TESTS.md`.
