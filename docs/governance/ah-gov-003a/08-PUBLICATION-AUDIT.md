# 08 — Publication exposure audit

## 1. Gate

Source publication is **prepared, not executed**. The owner has not yet given
the final confirmation of name, license and this exposure report. Creating the
remote or pushing is therefore blocked by policy, not by a technical defect.

Service exposure remains **NO-GO** and is a separate decision.

## 2. Identity and remote

| Item | State (2026-12-23) |
|---|---|
| GitHub account | `mrjgodzilladev` exists; `gh` authenticated as it |
| Candidate remote | `mrjgodzilladev/entretempo` — **free** (`git ls-remote` → "Repository not found") |
| Local branch | `main`, 16 commits at the final audit (including the docs commit), 0 remotes |
| Name | Entretempo is the working name; D1 still not homologated |

## 3. History audit

Run over **all commits** with the 003 audit script (redacted output):

| Check | Result |
|---|---|
| `.env`, dumps, zips, gz, keys tracked | none |
| Private keys / AWS keys / GitHub / OpenAI / Slack tokens | **none** |
| Credentialed DSNs | only `127.0.0.1`/`localhost` documentation examples |
| E-mail heuristic | one match: `booking-%d@entretempo.local` is an iCalendar UID template, not an address |
| Author identity | `MRJGodzilla <mrjgodzilladev@users.noreply.github.com>` |
| Largest tracked file | 276 KB Lighthouse HTML |

Governance evidence logs for earlier operations are kept out of Git by
`.gitignore` because they contain local DSNs; the AH-GOV-003A evidence logs are
reviewed and included. Baseline snapshots, delivery ZIPs and database dumps are
local only.

## 4. What is intentionally public

Source, migrations, tests, docs, OpenAPI, CI, governance reports, synthetic
fixtures (`example.test`).

## 5. What must never be published

Real customer data, `.env`, dumps, raw manage/session tokens, private keys,
unreviewed evidence packages.

## 6. Remaining approval checklist

1. Owner confirms the commercial name (D1).
2. Owner confirms the license (D2) or accepts Apache-2.0 provisionally.
3. Owner reads this report and the master report.
4. Only then: create the remote and push (no force push, no deploy).

The exact command is documented in `../ah-gov-003/10-PUBLICATION.md` and was
not executed.
