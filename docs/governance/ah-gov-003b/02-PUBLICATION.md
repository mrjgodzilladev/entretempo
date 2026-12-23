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
| Final audit satisfactory | **PASS** (`evidence/04-final-audit.log`: no real credential pattern, 569 tracked files) |
| Licensing confirmed | technical review done (`01-LICENSE-REVIEW.md`); legal counsel still recommended |
| CI green | runs `51421280873` and `51422378113` succeeded on `main` |
| No sensitive content in history | **PASS** by the audit above |

All conditions were met before the visibility change. The repository then
became public (section 6). No deploy and no public service is involved.

## 5. Repository settings after publication

Applied on 2026-12-23:

- private vulnerability reporting: **enabled**;
- secret scanning and push protection: **enabled** (free for public repos);
- Dependabot alerts and security updates: **enabled**;
- topics: `scheduling`, `go`, `postgresql`, `svelte`, `self-hosted`,
  `appointment-scheduling`;
- ruleset `main-protection` (id 30358636): block branch deletion and
  non-fast-forward pushes on `main`;
- `.github/dependabot.yml`: weekly Go/npm groups, monthly Actions updates.

Not enabled (would need approval or a paid feature): secret-scanning validity
checks and non-provider patterns, branch rules requiring PR review.

## 6. Outcome

The repository was created private, the audited history was pushed, CI was
fixed and passed, and the four conditions were met. It was then made public:

```
gh repo edit mrjgodzilladev/entretempo --visibility public \
  --accept-visibility-change-consequences
→ visibility PUBLIC
```

Source publication is **done**. Service publication remains **NO-GO**: no
deploy, no running public instance.
