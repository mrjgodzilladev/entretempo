# 01 — License compatibility review

**Scope**: technical compatibility of the dependency graph with Apache-2.0.
This is **not legal advice** and not a lawyer's audit.

Evidence: `evidence/01-license-inventory.log`.

## 1. Project license

`LICENSE` is the full Apache License 2.0 text. Under the owner's decision
(2026-12-23) it applies to owner-authored code in this repository.

## 2. Go dependencies linked in the binary

| Module | Version | License |
|---|---|---|
| github.com/jackc/pgx/v5 | v5.13.0 | MIT |
| github.com/jackc/puddle/v2 | v2.2.3 | MIT |
| github.com/jackc/pgpassfile | v1.0.0 | MIT |
| github.com/jackc/pgservicefile | v0.0.0-20240606120523 | MIT |
| golang.org/x/crypto | v0.62.0 | BSD-3-Clause |
| golang.org/x/sync | v0.25.0 | BSD-3-Clause |
| golang.org/x/sys | v0.51.0 | BSD-3-Clause |
| golang.org/x/text | v0.45.0 | BSD-3-Clause |

Test-only graph modules are also permissive (testify MIT, yaml.v3
Apache-2.0, x/tools BSD, go-spew ISC, go-difflib BSD). No GPL, AGPL, SSPL or
non-commercial license appears.

## 3. npm dependency tree

| License | Packages | Notes |
|---|---|---|
| MIT | 35 | includes Svelte, Vite, svelte-check, rolldown |
| Apache-2.0 | 4 | TypeScript, aria-query, axobject-query, detect-libc |
| BSD-3-Clause | 1 | source-map-js |
| ISC | 1 | picocolors |
| MPL-2.0 | 2 | lightningcss and its platform binary |

**MPL-2.0** is a file-level weak copyleft. `lightningcss` is an unmodified
build-time dependency of Vite; its files are not copied into `web/dist` and the
project does not modify them. It does not impose Apache-2.0-incompatible terms
on this repository, but any distribution of modified lightningcss files must
remain MPL-2.0. No GPL/AGPL/SSPL package is present.

## 4. Distributed artifacts

- The Go binary links the Go modules above.
- `web/dist` bundles the application plus the Svelte runtime (MIT).
- Build-only npm packages are not distributed in `web/dist`.

## 5. Attribution

`NOTICE` lists the direct dependencies and their licenses; full license texts
remain in each dependency. Apache-2.0 requires preserving third-party notices
when redistributing.

## 6. Conclusion

**Technically compatible with Apache-2.0.** The adoption condition of the
owner's decision is satisfied for this dependency graph. Legal counsel should
still confirm trademark, contribution and notice questions before a formal
release.
