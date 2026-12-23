# 10 — Publication

## 1. Two different authorizations

| Question | Answer |
|---|---|
| Publish the **source code** on GitHub? | Prepared and audited; **waiting for the owner's final approval** |
| Expose a **running service** to the internet? | **NO-GO** — unchanged from M2 readiness |

Publishing the repository would not authorize hosting, deploying or accepting
real bookings.

## 2. Identity and remote

- GitHub account `mrjgodzilladev` exists (profile fetched 2026-12-23) and the
  local `gh` CLI is authenticated as that account.
- Candidate remote `mrjgodzilladev/entretempo` was **free** at audit time
  (`git ls-remote` returned "Repository not found").
- The name is still subject to D1 (not homologated). No repository was
  created and no remote was added.

## 3. Local Git state

- Repository initialized at the confirmed project root
  (`/home/mrjgodzilla/Documentos/Github/appointmenthub`), branch `main`.
- Baseline commit `9f95fdd` reconstructed from the baseline snapshot, then
  incremental commits for scheduling, the web console, tests, governance and
  the public foundation.
- Remote count: **0**. Nothing was pushed, tagged or deployed.
- Commit author uses the GitHub noreply address, not a personal e-mail.

## 4. Exposure audit

Script: `evidence/publication-audit.sh` · Log: `evidence/13-publication-audit.log`.
Run at the time of writing over all commits.

| Check | Result |
|---|---|
| `.env`, dumps, zips, gz, logs, keys tracked | none |
| Private keys / cloud keys / bot tokens in history | none |
| Credentialed DSNs | only local disposable examples (`127.0.0.1`, `localhost`, `host`) |
| E-mail addresses that are not example/test/noreply | none |
| Largest tracked file | 276 KB (lighthouse HTML evidence) |
| Author identity | `MRJGodzilla <mrjgodzilladev@users.noreply.github.com>` |

Kept out of Git by `.gitignore`: `web/node_modules`, `web/dist`, `bin`,
`.env*`, dumps, the AH-GOV-003 baseline snapshot, delivery ZIPs, browser
artifacts, and earlier raw logs that contain local DSNs. Those remain on the
owner's machine. AH-GOV-003 evidence logs are intentionally included.

No real customer data exists in the repository; all fixtures are fictional
(`example.test`).

## 5. Blockers before a public push

1. **Owner's explicit approval** of this audit (required by the charter).
2. Confirm the commercial name and remote name (D1).
3. License decision after legal audit (D2) and retention review (D9).
4. Review of README claims at the moment of publication.
5. Optional: enable branch protection and private vulnerability reporting
   immediately after creation.

## 6. If the owner approves

Proposed, **not executed**:

```bash
# From the repository root, after confirming name and license:
gh repo create mrjgodzilladev/entretempo --public \
  --source=. --remote=origin --push
```

Recommended settings: description "Self-hostable appointment scheduling",
topics `scheduling`, `go`, `postgresql`, `svelte`, `self-hosted`; private
vulnerability reporting; secret scanning; Dependabot; protected `main`;
milestones below.

Proposed milestones (matching `ROADMAP.md`):

1. `M2 homologation` — close owner decisions and remaining M2 risks.
2. `M3 product surface` — public page, admin calendar, recurrence/export.
3. `Operations` — metrics, real notification sender, retention policy.

Proposed first issues: MFA design, shared resource model, recurrence/`.ics`,
external notification sender, metrics endpoint, module/binary rename to
Entretempo, browser E2E suite, manual accessibility audit.

No issue or milestone was created remotely.

## 7. What must never be published

Real customer data, `.env` files, database dumps, manage/session tokens, private
keys, internal logs containing credentials, or any evidence package not
reviewed by this audit.
