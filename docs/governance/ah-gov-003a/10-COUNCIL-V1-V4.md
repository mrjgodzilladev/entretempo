# 10 — Council V1–V4 (SIMULATED)

Four lenses produced by the agent, not real people. Frameworks are named for
traceability; the opinions are simulated and evidence-bound to this operation.

## V1 — Transactional core and database (architecture lens)

**Verdict: GO CONDITIONAL.**

- Composite tenant FKs, occupancy checks, the exclusion constraint and the
  status trigger make the critical invariants database-enforced.
- Deterministic lock tests now prove the previously partial
  availability-change race; admin service/professional updates take the same
  locks.
- 100-client runs still produce exactly one booking per slot; 200 idempotent
  requests produce one booking.
- Conditions: `scheduling` remains a large mixed domain/SQL package; add a
  split when M3 grows; no fuzzing of SQL paths.

## V2 — Product and interface (jobs-to-be-done lens)

**Verdict: GO CONDITIONAL for private homologation.**

- The console now has functional list/week/month calendars, booking detail and
  history, MFA, settings and diagnostics.
- Still missing for a real product: recurrence, shared resources, two-way
  calendar sync, payments, a customer-facing polished page.
- Conditions: do not promote to M3 without the owner's G9 and a user research
  round; the "rescheduled" status remains reserved/unused.

## V3 — Security and privacy (abuse and data-life lens)

**Verdict: NO-GO for public service; GO CONDITIONAL for private use.**

- Real improvements: TOTP MFA with replay protection and hashed recovery
  codes, trusted-proxy policy, public `user_id` leak removed, 503 mapping,
  metrics behind a bearer token, SSRF-safe webhooks.
- Unresolved: MFA not independently reviewed, credential tables without RLS
  (documented architecture limit), no external pentest, retention/legal policy
  pending, no e-mail verification enforcement.
- Conditions: independent review, legal retention decision, then a public
  service gate.

## V4 — Operations, open source and sustainability

**Verdict: GO for source-publication preparation; owner approval pending.**

- CI covers formatting, vet, tests, race, govulncheck, npm audit, OpenAPI
  consistency and secret scanning; docs, changelog, roadmap and issue templates
  exist; commits are incremental and audited.
- Remote does not exist and was not created; no push, no deploy.
- Sustainability concern: one maintainer, no support policy, license still
  provisional. Add a support statement and release process after approval.

## Disagreements

- V2 wants recurrence/shared resources next; V1 and V3 insist on closing the
  data-integrity and security decisions first. Resolution: owner decides; the
  evidence does not authorize skipping.
- V4 would publish now; V3 requires the exposure report approval and rejects
  any implication that source publication homologates the service.

## Combined recommendation

Publish the **source** only after the owner confirms name/license/report;
keep the **service** private. Continue with an independent MFA/security review
and the retention decision before any public exposure.
