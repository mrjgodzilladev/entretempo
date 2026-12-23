# 02 — Publication

## 1. Authorization

Owner authorization 2026-12-23 (`00-OWNER-DECISIONS.md`): create
`mrjgodzilladev/entretempo` as **private**, push the audited history, fix CI,
create issues/milestones, and publish only after the final conditions pass.

## 2. Remote creation

Authenticated as `mrjgodzilladev` (`gh auth status`). The candidate name was
free before creation (`git ls-remote` → "Repository not found").

```
gh repo create mrjgodzilladev/entretempo --private --source=. --remote=origin --push
→ https://github.com/mrjgodzilladev/entretempo
→ [new branch] HEAD -> main
```

Remote: `origin https://github.com/mrjgodzilladev/entretempo.git`.
`main` tracks `origin/main`. No force push, no history rewrite.

## 3. Exposure audit

Pre-push audit: `evidence/02-pre-push-audit.log`.

| Check | Result |
|---|---|
| Real-looking credential patterns in all history | **none** |
| Credentialed DSNs | only local documentation examples (`127.0.0.1`, `localhost`) |
| E-mail heuristic | `booking-%d@entretempo.local` is an iCalendar UID template, not an address |
| Author | `MRJGodzilla <mrjgodzilladev@users.noreply.github.com>` |
| Largest tracked file | 276 KB |
| Tags / branches | none / `main` only |

The audit also flags `docs/governance/ah-gov-003a/evidence/*.log` as an
artifact type because the 003 script only allowlists 003 logs. Those 003A logs
were reviewed and contain no secrets; the script from the previous operation
was intentionally not rewritten.

## 4. Conditions for the public flip

| Condition | State |
|---|---|
| Final audit satisfactory | pending the post-push rerun |
| Licensing confirmed | technical review done (`01-LICENSE-REVIEW.md`); legal counsel still recommended |
| CI green | run `51421280873` succeeded |
| No sensitive content in history | confirmed by the audit |

The repository stays private until the final audit is recorded. No deploy and
no public service is involved.

## 5. Repository settings after publication

Planned: private vulnerability reporting, Dependabot alerts, secret scanning/
push protection where GitHub offers them for free, and a `main` ruleset that
requires the CI check. No paid feature is enabled without approval.
