# Design

## Context

`strengthen-test-suite` is archived at `openspec/changes/archive/2026-11-27-strengthen-test-suite/`. Its design ends with "Doc updates", "Audit against master (2026-11-27)" and "Apply notes". What it built, from its commits (`git log --oneline --grep '^strengthen-test-suite:'`: tasks 1.1 to 9.2 and three guard rounds, archived in `860ea49`), checked against the code on `master` (`860ea49`):

| Finding | What the code does now |
|---|---|
| CR-029: linkname signatures (D1) | New shared package `internal/linkcheck` (`linkcheck.go`, standard library only: `go/ast`, `go/parser`, `go/token`, `go/types`, `os/exec` among them). `Signatures(t, dir)` parses the non-test files of `dir`, collects each `//go:linkname` with the bodyless function it annotates, resolves the target with `go list`, and compares the ordered parameter and result types, each type named by import path, parameter names ignored. It fails on no directive ("has no //go:linkname directive: nothing to check"), on a missing upstream function ("upstream no longer declares …; review the bump") and on a mismatch, printing both signatures. `ModuleDir(t, module)` is the `go list -m -json` lookup ("run go mod download" when the module is missing). Its own tests: `TestCheck`, `TestSignatureRendering` over `testdata/`. Each linking module has `linkname_test.go` with `TestLinknameSignatures` calling `linkcheck.Signatures(t, ".")`: `cve` (4 directives in `driver.go`: `newDB`, `filterByCpe`, `matchRow`, `samePVP`), `cpe` (1, `newDB`), `oval` (1, `newDB`). `oval`'s `upstreamDir` and the `cve` and `cpe` `httppaths_test.go` lookups call `linkcheck.ModuleDir`. The `driver.go` and `driver_test.go` comments in all three modules now say a rename fails the link and a changed signature fails `TestLinknameSignatures`. `TestMatchRowLinkname` checks each of the three match flags instead of their OR |
| CR-020: busy source (D2) | `cmd/vulnfeed` `TestIngestAllBusySourceExit3`: a second connection holds `ingest.LockKeys("s")`; `ingest all` over fakes `r`, `s`, `t` exits 3, `r` and `t` load, `s` loads nothing, and stderr's JSON lines show the order `r` loaded, `s` busy, `t` loaded. `TestIngestAllRunsEverySource`'s comment now says it covers a failed source |
| CR-021: `stale_after` (D3) | `cmd/vulnfeed` `TestSourcesStaleAfterPerSource` (1 h to 4 h per source; each item carries its source's value, the endpoint the global). `internal/status` `TestDerive` gains "source threshold 48h makes a 3-day load stale"; its dead closing check is gone |
| CR-049: assertions (D4, O2) | `TestServeCannotWrite` requires SQLSTATE 42501 or 25006 and `to_regclass('cve.x') IS NULL`; `TestPrepareIdempotent` compares schema owners and ACLs, `pg_default_acl` and the status table's ACL with `reflect.DeepEqual`; `TestCpeListsOnFixtures` asserts the kept record (CVE-2099-0101 with only `cpe:/a:acme:widget:1.0`, fixture row 9101); `TestFrameworkRoutesOff` uses `assertProblem` (404 problem+json); `TestListsBuildOnce` runs in a `testing/synctest` bubble with no sleep (owner decision O2 B) |
| CR-051: recovery (D6) | `internal/db/dbtest/forwarder.go` (`integration` tag): `StartForwarder`, `ViaForwarder`, `Addr`, `Cut`, `Restore`; the `msrc` and `oval` copies are gone. New: `internal/source/cve` `TestStoreCveRecoversAfterOutage`, `internal/source/cpe` `TestStoreCpeRecoversAfterOutage` (the read fails with `ErrUnavailable` while cut), `cmd/vulnfeed` `TestServeReadyzRecovers` (subtests "database goes away and returns" and "serve starts before the database": 200, 503, 200), and `TestIngestOvalReleaseNotHeldExit1` (`oracle/8.9` `unavailable`, "no definitions loaded for oracle 8.9", exit 1) |
| CR-056: drift guards (D7) | The walkers `cve` `leafPaths`, `oval` `ovalLeafPaths` and `msrc` `leafPaths` follow an embedded struct of an unexported type (unit cases: `cve` and `msrc` `TestLeafPaths`, `oval` `TestOvalLeafPaths`); no upstream type embeds one today. `TestOvalGolden` gains an `opensuse-leap` fixture and golden file and asserts that `dtoFixtures` has one entry per entry of `families` |
| CR-050: hooks (D5 and the 7.2 owner addition) | `.claude/hooks/test/run.sh` section 4 tests `docs-sync-after-archive.sh` in scratch repositories (14 checks; 93 → 107). `bash-guard.sh` and `lib.sh` (`segments`, `ours_name`, `ours_args`), after three security-review rounds approved by the owner on 2026-11-27: pods and networks; `remove` wherever `rm` is, `volume remove` and `system reset` blocked; each simple command and each named resource checked on its own, full names only, no shell-expansion or quoting character; a flag allowlist; stop, kill and remove behind `xargs`, `parallel` or `find -exec`/`-execdir`/`-ok`/`-okdir` refused; compose `down`, `stop`, `kill` and `rm` must name only this repository's projects, or, naming none, use exactly `-f deploy/compose.yaml` with no `COMPOSE_PROJECT_NAME`, `--env-file`, `--project-directory`, `cd` or `pushd` on the line. Accepted side effect (owner, 2026-11-27): quoted destructive text, such as a `grep` for `docker rm`, is refused. Residual limits are recorded in the archived Apply notes. `make hooks-test`: 175 passed |
| CR-042 local part (D8, O1) | `Makefile`: `tidy` (`go mod tidy -diff`), `openspec` (the hook's rule: `--specs --strict`, then each planning-complete change; skipped without the CLI; needs `jq`), `check: lint test hooks-test spec tidy openspec`. CI's `lint` job adds `go mod tidy -diff` and `go mod verify` (`.github/workflows/ci.yml:29-34`); the `openspec` job keeps `validate --all --strict`. O1 (B) was re-confirmed by the owner on 2026-11-27 after `--all --strict` began passing |
| Checks | 9.1: lint clean; `make check` (hooks-test 142 then); `make test-integration`; no `api/` diff; `openspec validate --all --strict` 16 of 16. After the guard rounds: hooks-test 175, `make check` passes. `make e2e` was not run. No new test exposed a defect |

- **Owner decisions in the archived change:** O1 (B) and O2 (B), 2026-11-26, each as recommended; O1 re-confirmed 2026-11-27. At apply, 2026-11-27: the bash guard's per-command and per-resource checks, in three rounds (task 7.2), and acceptance of the quote-removing match with its side effect.
- **Added by the coordinator for this follow-up (2026-11-27):** a fourth security review, after the guard was merged, found two more bypasses. They are accepted residuals; the guard does not change in this round. Both were reproduced here by piping JSON inputs into `bash-guard.sh` (no container command was run):
  - the wrapper check reads the text before the matched command within one segment, and `segments` splits at `{` and `}`, so `xargs -I{} <runtime> rm <our name> {}` puts the wrapper and the command in different segments and is allowed (exit 0; the same line without `{}` exits 2);
  - the no-project compose fallback refuses `cd` and `pushd` but not `popd`, `env -C`/`--chdir` or another way to change directory, and does not compare the hook's working directory with the repository root (`env -C /tmp … compose -f deploy/compose.yaml down` and `popd; … down` exit 0).
- **Merged before it, not documented here:** the eight hardening changes the archived audit names, whose docs follow-ups are merged.

**The docs as they stand on `master` (`860ea49`):**
- **`06-ARCHITECTURE.md`:** the components table, `internal/cveid` (line 30), last shared-package row; "The boundaries" and the shared-package list (lines 40 to 44); "**`serve` drivers.**" (352: "The linkname stays inside its module, and TEST-021 pins it."); the closing sentence after "Serve's connection bounds" (395), which names `TestServeCpeDatabaseDown` and the `oval` store's `TestStoreRecoversAfterOutage`. Nothing in `06` describes the test harness (`grep -n 'dbtest\|testcontainers'` finds nothing); the only hook mention is the `vulnfeed-test` bullet (447), which still holds.
- **`07-DESIGN-PATTERNS.md`:** the modular-monolith row (line 7) lists `internal/buildinfo`, `internal/cache`, `internal/cveid`, parts of `internal/api` and `internal/db`.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the last update is `harden-ingest-fetch` (line 192 to 205), before the closing estimates paragraph (207). Lines 72 to 84 list the eleven review changes, `strengthen-test-suite` last.
- **`09-VALIDATION-PLAN.md`:** the header (line 3) ends its change list with `harden-ingest-fetch`, and says "The list operations' "database back" case is shown at unit level … because a restarted test container comes back on another port"; TEST-004 (10), TEST-008 (14: "golden files for a definition of each family", which held for 8 of 9), TEST-011 (17), TEST-014 (20, which already cites `TestCpeListsOnFixtures`), TEST-016 (22), TEST-021 (27: "a rename or signature change fails the bump PR"); the CI/CD bullet (38).
- **ADR-001:** "New risks" (line 60: "or changes its signature (caught at build time and by TEST-021 and the helpers' tests)", wrong for a signature); "Validation and reversal trigger" (65), which ends with the 2026-11-27 `fix-oval-read-consistency` sentence.
- **`CLAUDE.md`:** already updated by the archived change (task 8.3 and the guard rounds): the `internal/linkcheck/` shared row (23), the `internal/db/` row with `Forwarder` (31), the `make check` line (74), the linkname invariant (97), the bump checklists (111, 119), and the hooks row (17), whose `bash-guard.sh` clause reads "… other projects' containers, pods and networks, checked per simple command and per full resource name, …". Not yet there: the flag allowlist, the wrappers, the compose rule, the accepted side effect, the residual limits, and the hook tests' docs-sync section. "Local environment" (154) says "Never stop other projects' containers" and names the three projects.
- **`openspec/config.yaml`:** the linkname invariant (lines 25 to 27) names only the `Name() == "postgres"` test.

## Goals / Non-Goals

**Goals:**
- Every doc statement about what the linkname tests catch, the shared packages, the recovery tests, the OVAL golden set and `make check` matches the code on `master`.
- The owner's decisions O1 (B, re-confirmed) and O2 (B), and the task 7.2 addition with its accepted side effect and residual limits, are recorded where the docs describe what they changed.

**Non-Goals:**
- New TEST IDs (see "Owner decisions").
- Re-deciding O1 or O2, or changing the guard (the two new residuals are recorded only).
- Code, hooks, `deploy/` or `api/` (see "Findings outside the docs").

## Decisions

### Owner decisions

None new. Every item follows from what was built and from the owner's decisions the archived change records. Choices that are this follow-up's own follow a convention, so they are not stops:
- **No new TEST ID.** The archived design left to this follow-up whether FR-013 (readiness), NFR-007 and NFR-008 get TEST rows. No `sync-docs-*` change has added a TEST ID; every TEST row came from the design package. Tests that no row covers have been recorded in the `09` header instead (for example `fix-api-data-edge-cases`' `TestServeListSourcesFreshDeployment`, `harden-ingest-fetch`'s `TestDefaultGODEBUG`). This follow-up does the same for `TestServeReadyzRecovers` (FR-013), `TestSourcesStaleAfterPerSource` and the new `TestDerive` case (NFR-008, Q-001). Adding rows stays open to the owner; it would be one more change to `09`, outside this follow-up.
- **TEST-008, not TEST-009, for the nine-family golden set.** `TestOvalGolden` maps upstream structs to DTO JSON, which is TEST-008 ("Fixture upstream structs mapped to DTO JSON"); TEST-009 is the build glue, whose goldens already include `testdata/build/opensuse-leap-16.0.golden.json`. The archived design says TEST-008 too.
- **TEST-014, not TEST-008, for `TestCpeListsOnFixtures`.** The archived apply note puts its stricter assertion under "TEST-008 (cve)". It is not a golden test, and `09` already cites it in TEST-014's row (a CPE match only in a disabled feed is absent). The addition goes beside that citation, so one test is not cited in two rows for one scenario.
- **The bash guard goes in `CLAUDE.md`, not `docs/architecture/`.** `docs/architecture/` names no hook rule (its one mention, `06`:447, still holds), as the archived design's doc list says; `CLAUDE.md`'s repo map describes the hooks. The residual limits, which tell an agent what the guard does not catch, go in a new bullet under `CLAUDE.md`'s existing "Local environment", beside "Never stop other projects' containers", because a table cell would not hold a list.
- **Beyond the archived design's list**, each to keep two places from disagreeing: the `06` store-recovery sentence and the "`serve` drivers" sentence (D1), the ADR-001 "New risks" correction (D6), TEST-011, TEST-014 and the CI/CD bullet in `09` (D4), and the `CLAUDE.md` items (D7).
- **Sentences now wrong, corrected in place:** TEST-021's expected result (D4), and ADR-001's "caught at build time" for a signature, corrected by an appended clause so the ADR's own text is kept (D6). TEST-008's "a definition of each family" is corrected by an appended dated sentence that says it held for 8 of 9 (D4). Everything else is appended.

### D1. `06-ARCHITECTURE.md`

- **Components table, a new row after `internal/cveid` (line 30):**
  `internal/linkcheck` | Test helpers the linking modules share (`strengthen-test-suite` D1, review CR-029): `Signatures` holds each `//go:linkname` declaration in a module's non-test files to the upstream function it names, comparing the ordered parameter and result types with every type named by import path, from upstream's source at the version `go.sum` pins; `ModuleDir`, a module's directory in the module cache. Used only by tests (`TestLinknameSignatures` in `cve`, `cpe` and `oval`); imports the standard library only, no upstream package and no module | the `go` command (`go list`) | none | A test helper: no directive in the module, an upstream function that is gone, or a differing signature fails the calling test, printing both signatures; a module not in the module cache fails with "run go mod download"
- **Shared-package list (line 44):** "(`internal/buildinfo`, `internal/cache`, `internal/cveid`, and parts of `internal/api` and `internal/db`)" becomes "(`internal/buildinfo`, `internal/cache`, `internal/cveid`, the test helpers in `internal/linkcheck`, and parts of `internal/api` and `internal/db`)". An insertion in the list; TEST-010 derives the set, so `internal/linkcheck` is checked without any listing.
- **"`serve` drivers" (line 352):** "The linkname stays inside its module, and TEST-021 pins it." gains, before its period: ": a rename upstream fails the link, and since `strengthen-test-suite` (D1) a changed parameter or result list fails `TestLinknameSignatures`, which the toolchain does not catch, since it links by symbol name only".
- **After "Serve's connection bounds" (line 395),** at the end of the closing paragraph: "Since `strengthen-test-suite` (D6), the `cve` and `cpe` stores' recovery is shown the same way, with one store across the outage (`TestStoreCveRecoversAfterOutage`, `TestStoreCpeRecoversAfterOutage`), as is `/readyz` going from 503 back to 200 (`cmd/vulnfeed` `TestServeReadyzRecovers`); each reaches PostgreSQL through `dbtest`'s TCP forwarder, cut and restored on the same port."

### D2. `07-DESIGN-PATTERNS.md`

The modular-monolith row (line 7), "Scope / placement" cell: "(`internal/buildinfo`, `internal/cache`, `internal/cveid`, parts of `internal/api` and `internal/db`)" becomes "(`internal/buildinfo`, `internal/cache`, `internal/cveid`, the test helpers in `internal/linkcheck`, parts of `internal/api` and `internal/db`)". No other cell changes.

### D3. `08-IMPLEMENTATION-ROADMAP.md`

A new "Update 2026-11-27, `strengthen-test-suite`:" after `harden-ingest-fetch`'s (line 205), before the closing estimates paragraph:
- **The test-suite findings are fixed** (review CR-020, CR-021, CR-029, CR-042 local part, CR-049, CR-050, CR-051, CR-056; ADR-001, FR-010, FR-013, NFR-008), in tests and tooling only:
  - each module that links upstream code checks every linkname's signature against the pinned upstream source (`TestLinknameSignatures`, through the new shared test helper `internal/linkcheck`); before, a changed signature still linked and failed only at run time;
  - `ingest all` with a busy source, an OVAL release the feed does not hold, the per-source `stale_after` wiring and a shorter source threshold are tested at the level the scenarios name;
  - the `cve` and `cpe` stores and `/readyz` are shown recovering after an outage, through one TCP forwarder in `internal/db/dbtest` that replaced the `msrc` and `oval` copies;
  - assertions that could not fail now check the refusal's SQLSTATE, the ACLs `Prepare` keeps, the CPE record kept, problem+json on framework routes, and the shared list build (with `testing/synctest`);
  - the field walkers see unexported embedded structs, and the OVAL DTO goldens cover all nine families;
  - the docs-sync hook has table tests, and the bash guard covers pods and networks;
  - `make check` runs `go mod tidy -diff` and OpenSpec validation, and CI's lint job `go mod tidy -diff` and `go mod verify`.
- **The owner's decisions:** `make check` validates the specs and each planning-complete change while CI keeps `openspec validate --all --strict` (O1 B; re-confirmed on 2026-11-27 after `--all --strict` began passing); `testing/synctest` proves the shared build (O2 B). At apply, on 2026-11-27: the bash guard checks each command and each named resource, after three security-review rounds (task 7.2), and refuses harmless text that quotes a destructive command, an accepted side effect; its residual limits are recorded in `CLAUDE.md`.
- **No new test exposed a defect**, so nothing was handed to another change.
- **All eleven review changes are done.** What remains of phase 4 is the final pre-push step, `harden-e2e-checks` then `review-security-pass`, and the row's other items (the SDK-build change, the `/readyz` schema-version check, the README, the SDK repo switch, weekly bump PRs).
- "**No OpenAPI change.** `make e2e` was not run; no task needed it." and "**No gate moves.**"

### D4. `09-VALIDATION-PLAN.md`

- **The header (line 3):**
  - the sentence "The list operations' "database back" case is shown at unit level (`TestOpenRetries`, `TestListsErrorsNotCached`), because a restarted test container comes back on another port." gains, before its period: "; since `strengthen-test-suite`, a store-level case through a forwarder covers `cve` and `cpe` too (below)";
  - after the `harden-ingest-fetch` sentence ("… `make e2e` (39 checks) and strict validation passed."), a new one: "`strengthen-test-suite` (2026-11-27; review findings CR-020, CR-021, CR-029, CR-042, CR-049, CR-050, CR-051 and CR-056) added `TestLinknameSignatures` in `cve`, `cpe` and `oval` (TEST-021) with the shared helper's own `TestCheck` and `TestSignatureRendering`, the busy-source case of TEST-016 (`TestIngestAllBusySourceExit3`), the CLI case of a release the OVAL feed does not hold (TEST-011), the per-source `stale_after` wiring and a shorter source threshold (`TestSourcesStaleAfterPerSource`, a new `TestDerive` case; NFR-008, Q-001), and "database back" cases for the `cve` and `cpe` stores and for `/readyz` (`TestStoreCveRecoversAfterOutage`, `TestStoreCpeRecoversAfterOutage`, `TestServeReadyzRecovers`; FR-013), all through one TCP forwarder in `internal/db/dbtest`, which replaced the `msrc` and `oval` copies. It tightened `TestServeCannotWrite` (TEST-004), `TestPrepareIdempotent` (ACLs compared), `TestCpeListsOnFixtures` (TEST-014), `TestFrameworkRoutesOff` (404 problem+json) and `TestListsBuildOnce` (`testing/synctest`, owner decision O2 B), made the field walkers see unexported embedded structs (`TestLeafPaths`, `TestOvalLeafPaths`), completed the OVAL DTO goldens (TEST-008), and added table tests for the docs-sync hook. `make check` now also runs `go mod tidy -diff` and OpenSpec validation of the specs and planning-complete changes (O1 B); CI's lint job adds `go mod tidy -diff` and `go mod verify`. Lint, `make check` (175 hook tests after the bash guard's three review rounds), `make test-integration` and `openspec validate --all --strict` passed; no new test exposed a defect, and `make e2e` was not run for it."
- **TEST-004 (line 10):** append: "2026-11-27 (`strengthen-test-suite` D4): `TestServeCannotWrite` now requires each refused statement to fail with SQLSTATE 42501 or 25006 and checks that no table was created."
- **TEST-008 (line 14):** append: "2026-11-27 (`strengthen-test-suite` D7): the OVAL set had 8 of the 9 families; it now has `opensuse-leap` too, and `TestOvalGolden` fails unless there is one fixture per configured family. The field walkers behind `TestFieldCoverage` (`cve`), `TestOvalFieldCoverage` and `TestMsrcFieldCoverage` now follow an embedded struct of an unexported type, whose promoted fields they skipped before (`TestLeafPaths`, `TestOvalLeafPaths`); no upstream type embeds one today."
- **TEST-011 (line 17):** before "Caveat:", insert: "The OVAL case of a release the feed does not hold now runs at CLI level too (2026-11-27, `strengthen-test-suite` D6): `ingest oval --family oracle --release 8.9` exits 1 and `/v1/sources` shows `oracle/8.9` `unavailable` with "no definitions loaded for oracle 8.9" (`cmd/vulnfeed` `TestIngestOvalReleaseNotHeldExit1`)."
- **TEST-014 (line 20):** after "a CPE match only in `cisco` is absent (`TestCpeListsOnFixtures`" insert "; since 2026-11-27 it also asserts which record is kept, not only how many (`strengthen-test-suite` D4)". The parenthesis closes as before.
- **TEST-016 (line 22):** append: "2026-11-27 (`strengthen-test-suite` D2): with one source's lock held from a second connection, `ingest all` exits 3, the sources before and after it load, the busy one loads nothing, and the log shows that order (`cmd/vulnfeed` `TestIngestAllBusySourceExit3`)."
- **TEST-021 (line 27):**
  - Input cell: append "; and compare each linkname's parameter and result types with the pinned upstream source".
  - Expected cell (now wrong, rewritten): "The driver's `Name()` is `"postgres"`; a rename fails the link, and a changed signature fails `TestLinknameSignatures` (`internal/linkcheck`)".
  - Status: append ". 2026-11-27 (`strengthen-test-suite` D1, review CR-029): the earlier expected result claimed a changed signature fails the bump PR, but the toolchain resolves a linkname by symbol name only. `TestLinknameSignatures` in `cve` (4 linknames), `cpe` (1) and `oval` (1) now compares each with upstream's source at the pinned version, and `TestMatchRowLinkname` checks each match flag instead of their OR".
- **The CI/CD bullet (line 38):** append: " The lint job also checks module hygiene (`go mod tidy -diff`, `go mod verify`), and the `openspec` job runs `openspec validate --all --strict`. `make check` runs the lint, unit, hook and spec checks locally, plus `go mod tidy -diff` and OpenSpec validation of the specs and the planning-complete changes, so it differs from CI only on a change paused mid-planning (`strengthen-test-suite` D8, O1 B)."

### D5. TEST-009 and the other TEST rows

No change: see "Items checked".

### D6. ADR-001: a dated sentence and a corrected clause, no decision change

- **"New risks" (line 60):** "(caught at build time and by TEST-021 and the helpers' tests)" becomes "(caught at build time and by TEST-021 and the helpers' tests; since 2026-11-27 a rename fails the build, while a changed signature still links and fails `TestLinknameSignatures`, `strengthen-test-suite` D1)". An appended clause: the original text stays readable, and the clause says which half was wrong.
- **"Validation and reversal trigger" (line 65):** append: "Since 2026-11-27 (`strengthen-test-suite` D1), `TestLinknameSignatures` in `cve`, `cpe` and `oval` holds every linkname's parameter and result types to upstream's source at the pinned version, through the shared test helper `internal/linkcheck`."
- **Status line:** unchanged (`Accepted`); no owner decision amends the ADR.

### D7. `CLAUDE.md` and `openspec/config.yaml`

- **`CLAUDE.md`, hooks row (line 17):**
  - the `bash-guard.sh` clause "checked per simple command and per full resource name" gains ", with a flag allowlist, `remove` as well as `rm`, stop, kill and remove behind `xargs`, `parallel` or `find -exec` refused, and a compose `down`, `stop`, `kill` or `rm` held to this repository's `-p` names or exactly `-f deploy/compose.yaml` (limits: "Local environment")";
  - "Tests: `make hooks-test` (`.claude/hooks/test/run.sh`)" gains ", one section per hook; the `docs-sync-after-archive.sh` cases run in scratch repositories".
  - No count is written: it changes with every case.
- **`CLAUDE.md`, "Local environment",** a new first bullet after the paragraph at line 154: "The bash guard (`bash-guard.sh`) prevents accidental damage, not a determined bypass (`strengthen-test-suite` task 7.2, three review rounds approved by the owner on 2026-11-27). It matches commands with quotes and backslashes removed, so it also refuses harmless text that quotes a destructive command, such as a `grep` for one (an accepted side effect): search with the Grep tool or a bracket pattern such as `docker r[m]`. Residual limits, accepted:", with sub-bullets:
  - a `COMPOSE_PROJECT_NAME` exported by an earlier, separate Bash call, or set in a `.env` file in the compose project directory, is invisible under the `-f deploy/compose.yaml` fallback;
  - the fallback refuses `cd` and `pushd` but not `popd`, `env -C`/`--chdir` or another way to change directory, and it does not compare the hook's working directory with the repository root (found by a fourth security review after the guard was merged);
  - indirection it cannot read: a variable expanded in `sh -c`/`bash -c` or `eval`, shell functions and aliases, a script written and then run;
  - argument-appending wrappers other than `xargs`, `parallel` and `find -exec`/`-execdir`/`-ok`/`-okdir`; and the wrapper check reads only the text before the matched command in its segment, so a command split from its wrapper at a literal `{}` placeholder (for example `xargs -I{} … {}`) evades it (fourth review);
  - false positives it accepts: quoted destructive text, a compose file spelled other than `-f deploy/compose.yaml` under the fallback, pods named `pod_<project>` (podman-compose's naming), any `cd` in a fallback command line (use `-p` there);
  - whether the Docker CLI has `container remove` and `network remove` aliases is UNVERIFIED; the guard refuses them either way.
- **`openspec/config.yaml`:** the linkname invariant, "with a test asserting newDB("postgres").Name() == "postgres" (S4 decision D1)", gains after "(S4 decision D1)": ". A linkname binds by symbol name only, so TestLinknameSignatures in each linking module (internal/linkcheck) holds every linkname's signature to the pinned upstream source". It states a rule, no value or count.
- **Nothing else in `CLAUDE.md`:** the archived change already updated the shared row, the `internal/db/` row, the `make check` line, the linkname invariant and the bump checklists (Context).

### Items checked that need no change

- **`01`, `03`, `05`, `10`, `README.md` and the diagrams:** nothing they state changed.
- **`02`:** FR-010, FR-011, FR-013 and NFR-008 state behaviour, which is unchanged; the new tests show it. Q-001 and Q-002 stay answered as they are; the tests pin them.
- **`04`:** the `ingest all` row ("A failed, busy or stopped source does not stop the others") and the state table hold; the new tests confirm them.
- **`06`, "Configuration":** the per-source `stale_after` comments hold (`TestSourcesStaleAfterPerSource` pins them).
- **`06`, the `internal/db` row:** it describes production code; `dbtest` is a test harness, which `06` describes nowhere. The forwarder is named in D1's store-recovery sentence and in `CLAUDE.md`'s `internal/db/` row.
- **`06`:447, the `vulnfeed-test` hooks bullet:** `bash-guard.sh` still accepts `vulnfeed-test` (its `ours_name` and compose rules).
- **`09`, TEST-009:** the build goldens already include `opensuse-leap` (`testdata/build/opensuse-leap-16.0.golden.json`); unchanged by this change.
- **`09`, TEST-005, TEST-006, TEST-007, TEST-010, TEST-012, TEST-013, TEST-015, TEST-017 to TEST-020:** `api/` is unchanged; `internal/linkcheck` imports no module and no upstream, so TEST-010's derived check accepts it (`TestModuleBoundaries` passes in `make check`); no figure was remeasured; e2e was not run.
- **`09`, "Claims that are not verified":** nothing new. The Docker CLI alias question and the OpenSpec 2.1.1 against 2.2.0 question concern tooling, recorded in the archived design and `CLAUDE.md`.
- **`CLAUDE.md`, the `make check` line and the bump checklists:** match the Makefile and the code.
- **The OpenAPI contract:** unchanged.
- **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

### ADR check

- **ADR-001:** the decision stands; the linkname stays permanent (S4 D1). The change adds a guard on its bounded coupling. Recorded as a dated sentence and a corrected clause (D6). **Status line:** left as it is.
- **ADR-003:** shared code still imports no upstream and no module; `internal/linkcheck` is one more shared package. No note is needed; `06` and `07` name it.
- **ADR-005:** `TestListsBuildOnce` tests the list cache's shared build; the decision and its mechanism are unchanged.
- **ADR-006:** the busy-source and not-held-release tests show skip and flag as the ADR states.
- **ADR-002, ADR-004, ADR-007, ADR-008:** not touched.

No decision or Status changes.

### Findings outside the docs

- **The two residual bash-guard bypasses** in the Context are recorded, not fixed, as the coordinator directed. A later change could split segments without breaking a wrapper from its `{}` argument, and treat any directory change (or a working directory other than the repository root) like `cd` under the fallback.
- **The CI `openspec` job pins `@fission-ai/openspec@2.1.1`** while the local CLI is 2.2.0; whether both validate alike is UNVERIFIED (archived design, Risks). For `review-security-pass` or phase 4.
- Checked and consistent: the `Makefile` header comment and `CLAUDE.md`'s `make check` line agree with the `check` target; `.github/workflows/ci.yml`'s lint job comment names D8 and CR-042.

### Sources

- The archived change's design (D1 to D10, O1, O2, Risks, "Doc updates", the audit, Apply notes) and tasks; its commits and the archive commit `860ea49`.
- The code on `master` (`860ea49`): `internal/linkcheck/{linkcheck.go,linkcheck_test.go}`; `internal/source/{cve,cpe,oval}/{driver.go,linkname_test.go}`, `cve/driver_test.go`, `cve/{coverage_test.go,list_integration_test.go,store_integration_test.go,httppaths_test.go}`, `cpe/{rows_integration_test.go,httppaths_test.go}`, `oval/{dto_test.go,fedora_port_test.go,store_integration_test.go}`, `msrc/{coverage_test.go,store_integration_test.go}`; `internal/db/dbtest/forwarder.go`, `internal/db/prepare_integration_test.go`; `internal/status/derive_test.go`; `internal/api/api_test.go`; `internal/cache/lists_test.go`; `cmd/vulnfeed/{ingest_integration_test.go,modules_test.go,readiness_integration_test.go,oval_integration_test.go}`; `Makefile`; `.github/workflows/ci.yml`; `.claude/hooks/{bash-guard.sh,lib.sh,test/run.sh}`.
- `make hooks-test` on this branch: 175 passed. The two new residuals: `bash-guard.sh` run with JSON inputs (exit 0 for the `{}` split, `env -C` and `popd`; exit 2 for the same `xargs` line without `{}` and for `cd`).

## Risks / Trade-offs

- **[Siblings edit the same text.]** Earlier follow-ups edited the `09` header, TEST rows, `08` and ADR-001. → Each edit here appends to a cell or adds a sentence, bullet, row or paragraph; TEST-021's expected cell is rewritten because it is wrong.
- **[A hook count goes stale.]** → The count (175) is recorded only in the dated `09` header sentence, as earlier changes recorded the e2e count; `CLAUDE.md` names no count.
- **[The residual list grows.]** → It sits in one bullet in `CLAUDE.md` "Local environment", so a later review appends there.

## Migration Plan

None: documentation only.

## Open Questions

None for this change. No Q ID is touched; Q-001 and Q-002 are relied on, as the archived design says. Whether FR-013, NFR-007 and NFR-008 get TEST rows of their own is left to the owner (see "Owner decisions"); this follow-up adds none.
