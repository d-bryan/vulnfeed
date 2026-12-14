# Design

## Context

What was built, from `git log --oneline --grep '^add-readme-and-license:'` and the archived change:

| Commit | Task | What |
| --- | --- | --- |
| `2f38a31` | 1.1 | `LICENSE`, Apache-2.0, SHA-256 `cfc7749b…3d30`, identical to two downloads from apache.org |
| `f9578a5` | 2.1 | `deploy/e2e.sh` `licences_match`: `$ENGINE create`, `$ENGINE cp …:/usr/share/doc/vulnfeed/.`, `cmp` against `LICENSE` and the four `third_party/*/LICENSE`; containers removed by `cleanup` |
| `7a5aa98` | 2.2 | `COPY LICENSE /usr/share/doc/vulnfeed/LICENSE` in both runtime stages; `!LICENSE` in `.dockerignore`, without which the `COPY` fails (not foreseen in the design; added within the task); `deploy/README.md` names the file |
| `ebf74e6` | 3.1 | `README.md`; two claims corrected against the code before commit: only seven operations page (not `searchCpes`, `listOvalByCve`, `listSources`), and only MSRC downloads are size-capped |
| `da3a41e` | 3.2 | quick start run as written with `-p vulnfeed-e2e` (a `vulnfeed-local` volume exists): every command worked, no README change |
| `d1b5b84` | 4.1 | lint, tests, `make check`, `make e2e`, strict validation pass |

**Correction found while planning:** the task 2.1, 2.2 and 4.1 commit messages say "38 PASS, 2 FAIL" and "40 PASS" / "40/40". Those came from `grep -c '^PASS'`, which misses one PASS line that starts with a terminal colour code. The logs hold 39 PASS and 2 FAIL before the `COPY`, and 41 PASS after it, with the host-address check run (`API refused on host address 192.168.1.85:8080`). `deploy/e2e.sh` holds 41 `check` calls. So the script is at 41 checks, 40 when the host has no non-loopback address, consistent with the documented 39 before.

Two doc gaps found that no earlier task foresaw: `make help` omits `check` (its `##` line stands apart from the target; pre-existing; the README does not claim otherwise), which is a Makefile matter and needs no doc change; and `.dockerignore`'s allowlist, now worth one clause in the "Licences" item.

## Goals / Non-Goals

**Goals:** every statement in `docs/architecture/` about licences, the README, the e2e count and the pre-push step matches `master` after `add-readme-and-license` and the withdrawal.

**Non-Goals:** rewriting dated history (D1); deciding what takes over the withdrawn work.

## Decisions

### D1. Dated notes stay as written

`08-IMPLEMENTATION-ROADMAP.md` lines 31, 69, 85, 176, 203 and 218, and the dated entries of TEST-017 in `09-VALIDATION-PLAN.md`, record what was planned on their date. They keep their text; the new dated note (item 8.3) says the plan changed. Only living text is rewritten: the phase 4 row, the phase 4 bullet, the status cells and the security descriptions. Settled by the convention every earlier `sync-docs-*` change followed (each appended an "Update" note and left earlier ones alone).

### D2. "Carried into `review-security-pass`" becomes "accepted; no review assigned"

Each of the four places keeps the owner's acceptance and its record, and replaces the forward reference with: no review is assigned since `review-security-pass` was withdrawn on 2026-11-27. The risk is unchanged; only its follow-up is gone. Settled by owner decision O1.

### D3. Items

| # | File and place | Change | Design ID |
| --- | --- | --- | --- |
| 1 | `06` layout table | new row: root `README.md` (overview, quick start) and `LICENSE` (Apache-2.0, also in both images) | NFR-004, CON-004 |
| 2 | `06` `third_party/` row | no change: still accurate | CON-004 |
| 3 | `06` "Local deployment", "Licences" | `.dockerignore` admits `LICENSE`; both stages copy it to `/usr/share/doc/vulnfeed/LICENSE`; `deploy/e2e.sh` reads both from a created container | CON-004 |
| 4 | `06` e2e paragraph | 41 checks (40 without a non-loopback address); a sixth record: passed on `add-readme-and-license` (task 2.2 at `7a5aa98`, again in 4.1 at `d1b5b84`), the licence files read back from both images | TEST-017, TEST-018 |
| 5 | `06` "Security", "Licences are bundled" | the project's own licence is shipped (root and both images); the other linked Go modules' licences still are not | CON-004 |
| 6 | `06` trust boundary 1; "Security" filter driver, promisor remote, AL2 | D2 wording | ADR-001, `add-cve-module` D15, `add-oval-module` D5/O6 |
| 6b | `06` "Container settings", "How to check" (found by the task 5.1 sweep) | `harden-e2e-checks` "is to assert it" becomes: was to, withdrawn, no automated check assigned | NFR-005 |
| 7 | `02` CON-004 note | the project's own licence shipped since `add-readme-and-license`; other linked modules still not | CON-004 |
| 8.1 | `08` phase 4 row | pre-push step "`add-secret-scan`, then the first push"; "README (done, `add-readme-and-license`, 2026-11-27)"; the project LICENSE noted done beside the bundled licences | phase 4 |
| 8.2 | `08` phase 4 bullet (line 20) | same pre-push step | phase 4 |
| 8.3 | `08` new note "Update 2026-11-27, `add-readme-and-license`" | what was built; the withdrawal (`38af918`); the secret scan taken over by `add-secret-scan` (planned, not applied); what is now unassigned (below); no OpenAPI change; no gate moves | phase 4, TEST-017 |
| 9 | `09` TEST-017 status | append the `add-readme-and-license` record (licence check, 41/40) and that the container-settings assertions `harden-e2e-checks` was to add are no longer assigned | TEST-017 |
| 10 | `09` security note (AL2) | D2 wording | `add-oval-module` D5/O6 |
| 11 | `ADR-001` risks | D2 wording for the filter driver | ADR-001 |
| 12 | `CLAUDE.md` | repo-map row for `README.md` and `LICENSE`; `third_party/` row: both images also carry the project `LICENSE`; `Dockerfile, deploy/` row: `e2e.sh` also checks the licence files | CON-004 |
| 13 | `docs/architecture/README.md` | no change: its status text names no withdrawn change and the README/licence are not in its table | — |
| 14 | `openspec/config.yaml` | no change: it names neither the withdrawn changes nor licences | — |

What the withdrawn changes covered and is now unassigned (for item 8.3), from their proposals at `d2f3172`:
- `harden-e2e-checks`: the existing-volume, missing-password, image-user and changed-publish-address e2e checks; the vacuous checks of CR-019; the `bash -c` argument of CR-041; the entry-point and default-config-file checks of CR-052; assertions of the container settings on running containers.
- `review-security-pass`: confirming the 57 findings of the 2026-11-26 review closed; a `/security-review` pass; `govulncheck`; a pin audit; the history secret scan (taken over by `add-secret-scan`); the "no authentication" warning under compose and the `service-cli` usage-error wording (open verification findings); re-checking the accepted exceptions and residuals (filter driver, promisor remote, old host git, AL2 plain HTTP and its uncapped catalog, uncapped HTTPS vendor feeds, trickle feeds).

## Risks / Trade-offs

- [The withdrawn list goes stale as later changes pick items up] → It is a dated note; each later change's own follow-up records what it takes.

## Owner decisions

- O1 (2026-11-27): rewrite the references to the withdrawn changes in this follow-up (recommended option). Pre-push step: `add-secret-scan`, then the first push; a dated note records the withdrawal; the accepted risks stay accepted with no review assigned; the withdrawn e2e work is listed as unassigned.

Checked against every accepted ADR: ADR-001's decision is unchanged; only its risk text loses a forward reference. ADR-008 is cited by the README, unchanged.

## Open Questions

- No Q- ID is touched.
- None new.
