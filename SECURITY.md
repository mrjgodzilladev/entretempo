# Security policy

Entretempo is **pre-alpha**. It has not been externally audited and makes no
claim of production security or legal compliance.

## Supported versions

Only the latest revision of the default branch receives fixes.

## Reporting a vulnerability

**Do not open a public issue.** Use GitHub's private vulnerability reporting
for the repository once it is published, or contact the owner through the
private channel published in the repository profile.

Include: affected version/commit, environment, reproduction steps, impact and,
if possible, a proof of concept.

## Scope

- Application, migrations and web console in this repository.
- No declared LGPD, GDPR, HIPAA or other legal compliance.
- Never send real personal data in a report; use fictional data.

## Project practices

- PostgreSQL is the only database; there is no silent SQLite fallback.
- Secrets stay outside the code and the logs; the logger redacts sensitive keys.
- Session and booking tokens are stored hashed.
- Migrations are transactional and reversible.
- Dependencies are audited before releases (`govulncheck`, `npm audit`).
- The runtime database role has no superuser and no `BYPASSRLS`.

## Known limitations

MFA is experimental and has not been independently reviewed. Its encryption
keys can now be rotated, but that is not a substitute for review. Credential
tables remain outside RLS by a documented architectural decision. There is no
external penetration test, no manual accessibility audit and no final retention
policy. See `docs/governance/ah-gov-002a/15-M2-READINESS-REPORT.md`,
`docs/governance/ah-gov-003/07-SECURITY.md`,
`docs/governance/ah-gov-003a/06-SECURITY.md` and
`docs/governance/ah-gov-004/04-SECURITY.md`.
