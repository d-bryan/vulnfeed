# Tasks

Every task is one commit, and each message starts with `strengthen-test-suite:`. This change adds and tightens tests, so "a failing test first" means a mutation check:
1. write the test;
2. break the code under test on purpose (for example, delete the wiring, change a signature or drop a lock check) and see the new test fail for the stated reason;
3. revert the break and see it pass.

Each task records its mutation check in the commit message. Run lint before committing (`go tool -modfile=tools/go.mod golangci-lint run`). Integration tests run on Podman with the `CLAUDE.md` settings (`make test-integration`, or `go test -race -tags integration ./<pkg>/...`).

If a new test fails on unmutated code, it has exposed a real defect. Stop and hand it to the owning change (design, Risks); do not fix behaviour here.

## 1. Baseline

- [x] 1.1 On branch `strengthen-test-suite`, off `master` and carrying the planning commits, record the baseline before any code. Verify:
  - `make check` passes;
  - `make test-integration` passes.

## 2. Linkname signatures (CR-029; design D1)

- [x] 2.1 Add `internal/linkcheck` with `Signatures(t, dir)` and `ModuleDir(t, module)` (stdlib only). Its own `linkcheck_test.go` runs on fixture packages under `internal/linkcheck/testdata/`, a local bodyless declaration and a stand-in "upstream" directory. It covers:
  - equal signatures pass, with different parameter names;
  - an added parameter, a changed result type and a qualifier that resolves to another import path each fail with both signatures printed;
  - a missing upstream function fails;
  - a directory with no `//go:linkname` fails.

  Verify that `go test ./internal/linkcheck/...` and `go test ./internal/archtest/...` pass. TEST-010 must accept the new shared package.
- [x] 2.2 Add `linkname_test.go` with `TestLinknameSignatures` calling `linkcheck.Signatures(t, ".")` in `internal/source/cve` (4 linknames), `cpe` (1) and `oval` (1). Switch oval's `upstreamDir` to `linkcheck.ModuleDir`. Verify:
  - `go test ./internal/source/{cve,cpe,oval}/ -run 'TestLinknameSignatures|TestFedoraPortMatchesUpstream|TestUbuntuPortMatchesUpstream|TestReleaseRulesMatchUpstream'` passes;
  - mutation: adding a parameter to `samePVP`'s declaration in `cve/driver.go` (it still links) makes `TestLinknameSignatures` fail.
- [x] 2.3 Correct the comments in `cve/driver.go:17-19`, `cpe/driver.go:16-18`, `oval/driver.go:16-18` and `cve/driver_test.go:10-13`: a rename fails the link, a signature change fails `TestLinknameSignatures`, and the `TestNewDBName`/`*Linkname` tests pin the meaning. Make `TestMatchRowLinkname` assert each of the three booleans per case, adding the expected exact, rough and vendor-product values. Verify:
  - `go test ./internal/source/cve/ -run Linkname` passes;
  - `grep -rn "changed signature upstream fails the link" internal/source` finds nothing.

## 3. Ingest and status (CR-020, CR-021; design D2, D3)

- [x] 3.1 Add `TestIngestAllBusySourceExit3` to `cmd/vulnfeed/ingest_integration_test.go`:
  - fakes `r`, `s` and `t`;
  - `s`'s lock is held through `pg_advisory_lock` with `ingest.LockKeys("s")` on a second connection;
  - it expects exit 3, `r` and `t` loaded, `s` not loaded, and stderr order `r` loaded → `s` busy → `t` loaded.

  Correct `TestIngestAllRunsEverySource`'s comment, which covers a failed source. Verify:
  - `go test -race -tags integration ./cmd/vulnfeed/ -run 'TestIngestAll'` passes;
  - mutation: making `ingest all` stop at the first busy result (`return` in the loop at `ingest.go:60-67`) fails the test.
- [x] 3.2 Add `TestSourcesStaleAfterPerSource` to `cmd/vulnfeed/modules_test.go`. Distinct `StaleAfter` per source must appear on every item of `statusEndpoint`, and `Endpoint.StaleAfter` must equal the global value. Verify:
  - `go test ./cmd/vulnfeed/ -run TestSourcesStaleAfterPerSource` passes;
  - mutation: dropping `StaleAfter: src.StaleAfter()` (`modules.go:117`) fails it.
- [x] 3.3 In `internal/status/derive_test.go`:
  - add the case "source threshold 48h makes a 3-day load stale";
  - remove the dead closing check (`:46-49`, CR-049).

  Verify:
  - `go test ./internal/status/` passes;
  - mutation: ignoring `item.StaleAfter` in `Derive` fails the new case.

## 4. Tighter assertions (CR-049; design D4, O2)

- [x] 4.1 In `internal/db/prepare_integration_test.go`:
  - `TestServeCannotWrite` requires `*pgconn.PgError` code `42501` or `25006` for each statement, and `to_regclass('cve.x') IS NULL`;
  - `TestPrepareIdempotent` compares a snapshot of schema owners and ACLs, `pg_default_acl` and `meta.source_status`'s ACL before and after the second `Prepare`.

  Verify:
  - `go test -race -tags integration ./internal/db/ -run 'TestServeCannotWrite|TestPrepareIdempotent'` passes;
  - mutation: a temporary `GRANT CREATE ON SCHEMA cve TO vulnfeed_serve` between the two snapshots fails `TestPrepareIdempotent`;
  - mutation: running a `CREATE TABLE` statement as the superuser instead of the serve role fails `TestServeCannotWrite`.
- [x] 4.2 In `TestCpeListsOnFixtures` (`internal/source/cve/list_integration_test.go:243-249`), assert the kept CVE ID and that its one NVD record is the `cpe:/a:acme:widget:1.0` one. Verify:
  - `go test -race -tags integration ./internal/source/cve/ -run TestCpeListsOnFixtures` passes;
  - mutation: pointing the fixture's matching row at `acme:other` fails the ID check rather than the count.
- [x] 4.3 In `TestFrameworkRoutesOff` (`internal/api/api_test.go:76-88`), send the 404 paths through `assertProblem`. Verify `go test ./internal/api/` passes. A plain-text 404 would be a `harden-serve-http` defect (Risks).
- [x] 4.4 Rewrite `TestListsBuildOnce` (`internal/cache/lists_test.go:86-111`) with `testing/synctest` (O2):
  - start 10 `Get`s in the bubble and call `synctest.Wait()`;
  - assert one build has started, release it, and assert `n == 1`;
  - no `time.Sleep`.

  Verify:
  - `go test -race -count=20 ./internal/cache/ -run TestListsBuildOnce` passes;
  - mutation: bypassing `l.group.Do` (calling `build` directly) fails the test every run;
  - `grep -n 'time.Sleep' internal/cache/lists_test.go` finds nothing.

## 5. Recovery and the OVAL CLI case (CR-051; design D6)

- [x] 5.1 Move the forwarder to `internal/db/dbtest/forwarder.go` (`integration` tag): `StartForwarder`, `Addr`, `Cut`, `Restore` and `ViaForwarder`. Replace the copies in `internal/source/msrc/store_integration_test.go` and `internal/source/oval/store_integration_test.go`. Verify:
  - `go test -race -tags integration ./internal/source/msrc/ ./internal/source/oval/ -run 'Outage|Recover'` passes;
  - `grep -rn 'type forwarder' internal/source` finds nothing.
- [x] 5.2 Add `TestStoreCveRecoversAfterOutage` (`internal/source/cve/store_integration_test.go`) and `TestStoreCpeRecoversAfterOutage` (`internal/source/cpe/rows_integration_test.go`). Each goes through a forwarder: read, cut, the read fails as unavailable or unreachable, restore, and the same store reads again. Verify:
  - `go test -race -tags integration ./internal/source/cve/ ./internal/source/cpe/ -run RecoversAfterOutage` passes;
  - mutation: skipping `Restore` fails the final read.
- [x] 5.3 Add `TestServeReadyzRecovers` (`cmd/vulnfeed/readiness_integration_test.go`) with two subtests:
  - 200 → cut → 503 → restore → 200;
  - cut before `newServeHandler` → 503 → restore → 200.

  Verify:
  - `go test -race -tags integration ./cmd/vulnfeed/ -run TestServeReadyz` passes;
  - mutation: skipping `Restore` fails the last 200.
- [x] 5.4 Add `TestIngestOvalReleaseNotHeldExit1` (`cmd/vulnfeed/oval_integration_test.go`):
  - `withOvalSteps` learns `oracle`;
  - an oracle step serves `oracle/com.oracle.elsa-2025.xml`;
  - `sources.oval.oracle` is `[8.9]`.

  `ingest oval --family oracle --release 8.9` must exit 1, and `/v1/sources` must show `oracle/8.9` `unavailable` with an error naming `oracle` and `8.9` (spec oval-source, "Release the feed does not hold"). Verify:
  - `go test -race -tags integration ./cmd/vulnfeed/ -run TestIngestOvalReleaseNotHeldExit1` passes;
  - mutation: configuring `9` instead of `8.9` makes it fail on exit 0.

## 6. Drift guards (CR-056; design D7)

- [x] 6.1 In `cve` `leafPaths`, `oval` `ovalLeafPaths` and `msrc` `leafPaths`, walk embedded structs of unexported types. Add a unit case per walker with a local type embedding an unexported struct. Verify:
  - `go test ./internal/source/{cve,oval,msrc}/ -run 'Coverage|LeafPaths'` passes, with any field the fix surfaces mapped or omitted with a reason;
  - mutation: restoring the old `!f.IsExported()` skip fails the new cases.
- [x] 6.2 Add an `opensuse-leap` entry to `dtoFixtures`, taken from `testdata/build/opensuse-leap-16.0.golden.json`, and write `testdata/dto-opensuse-leap.golden.json` once with `-update`, reviewing it. Add the check that the `dtoFixtures` keys equal the `families` names. Verify:
  - `go test ./internal/source/oval/ -run TestOvalGolden` passes;
  - mutation: deleting the `fedora` fixture fails the completeness check.

## 7. Hooks (CR-050; design D5)

- [x] 7.1 Add section 4 of `.claude/hooks/test/run.sh` for `docs-sync-after-archive.sh`, in scratch repositories under `$tmp`, with these cases:
  - not a commit;
  - a commit that archives nothing;
  - an archive commit with a failing stub `openspec` ("NOT scaffolded"), and with the real CLI when present (`skip_specs: true`; otherwise a skip line);
  - a `sync-docs-*` archive is skipped;
  - an existing branch ("already exists", no second worktree).

  Verify:
  - `make hooks-test` passes;
  - `git -C <repo> worktree list` and `git -C <repo> branch --list 'sync-docs-*'` of the real checkout are unchanged after the run.
- [x] 7.2 Extend `bash-guard.sh`:
  - `pod prune` and `network prune` join the prune rule;
  - the stop/remove rule becomes `((container|pod) )?(stop|kill|rm)` plus `network (rm|remove)`;
  - "ours" becomes `vulnfeed-(local|e2e)[-_]`.

  Add the design D5 cases to section 2: seven blocked, three allowed. Update the header comment. Verify that `make hooks-test` passes and that every existing bash-guard case still passes.

  **Owner-approved addition (2026-11-27, from a security review during apply):**
  - the whole-command "ours" match let a command through when any vulnfeed-looking token appeared anywhere in it. The guard now splits the command into simple commands (at `;`, `&`, `|`, newlines, and `(`, `)`, backticks, braces). Each container or pod stop, kill or `rm`/`remove`, and each network `rm`/`remove`, must name at least one resource, and every named resource must match `^vulnfeed-(local|e2e|test)[-_]`. Flags are skipped. Flags that pick resources by other means (`-a`/`--all`, `-l`/`--latest`, `--filter`, `--cidfile`, `--pod-id-file`, `--depend`) block. Helpers `segments`, `ours_name` and `ours_args` live in `lib.sh`;
  - a compose `down`, `stop`, `kill` or `rm` is checked per simple command: a `-p`/`--project-name`/`COMPOSE_PROJECT_NAME` must be exactly one of this repository's projects; with none, `-f deploy/compose.yaml` is required;
  - `remove` is covered wherever `rm` is (container, pod, network, and `volume remove`), and `system reset` is blocked outright.

  Cases: each bypass fails on master's guard and passes on the new one, and the allowed cases, the e2e script's own commands among them, still pass.

  **Second review round (2026-11-27, same owner-approved scope):**
  - a resource name must match in full, `^vulnfeed-(local|e2e|test)[-_][a-z0-9_.-]+$`. A token with a shell-expansion or quoting character anywhere fails, and so does a flag or flag value outside `[a-z0-9=._:-]`;
  - commands are recognised after any non-word character, with backslashes and quotes removed from the segment. One recognised only once quotes are removed is refused. `podman-compose` is named;
  - every `-p`, `--project-name` and `COMPOSE_PROJECT_NAME` in a compose segment must be an allowed name;
  - the `-f deploy/compose.yaml` fallback is kept, so `deploy/README.md`'s documented commands still pass. It now needs exactly one `-f`/`--file` and no `--project-directory`, and it blocks when `COMPOSE_PROJECT_NAME` appears anywhere in the command line.

  14 more cases each fail on the guard before this round and pass after it; 2 more allowed cases pass.

  **Third and final review round (2026-11-27, same scope):**
  - resource flags come from an allowlist:
    - `-f`/`--force`, `-v`/`--volumes`, `-i`/`--ignore`, and short clusters of `f`, `v` and `i`;
    - `-t`/`--time`/`--timeout` and `-s`/`--signal` with a plain value (next word or `=value`).

    Every other flag is refused, the `=value` forms of `--all` and `--latest` among them;
  - a stop, kill or remove behind `xargs`, `parallel` or `find -exec`/`-execdir`/`-ok`/`-okdir` is refused;
  - the `-f deploy/compose.yaml` fallback is refused when the command line holds `--env-file`, `cd`, `pushd` or `--project-directory` in any segment.

  10 more cases each fail before this round and pass after. The `-fa` cluster case was already refused and is kept as a regression case. 6 more allowed cases pass.

## 8. `make check`, CI and `CLAUDE.md` (CR-042 local part; design D8, D10, O1)

- [x] 8.1 Makefile:
  - add a `tidy` target (`go mod tidy -diff`);
  - add an `openspec` target. When `openspec` is on `PATH`, it runs `openspec validate --specs --strict --no-interactive`, then `openspec validate <name> --type change --strict --no-interactive` for each active change from `openspec list --json` whose `openspec status --change <name> --json` reports `isPlanningComplete`. Otherwise it prints `skip openspec validate: openspec CLI missing`;
  - set `check: lint test hooks-test spec tidy openspec`;
  - reword the header comment;
  - list the new targets in `make help`.

  Verify:
  - `make check` passes today, while half-planned changes exist;
  - mutation: a stray unused `require` in `go.mod` fails `make tidy`;
  - a planning-complete change made invalid fails `make openspec`. Use a scratch copy, or the hook test's fixture approach.
- [x] 8.2 In `.github/workflows/ci.yml`, add `go mod tidy -diff` and `go mod verify` steps to the lint job after golangci-lint. Verify:
  - the pin-check hook passes on the edit (no new action);
  - both commands exit 0 locally (`go mod tidy -diff; go mod verify`).
- [x] 8.3 Update `CLAUDE.md`:
  - reword the `make check` line ("same as CI"): lint, test, hooks-test, spec, `go mod tidy -diff`, OpenSpec validation of specs and planning-complete changes. CI also runs integration, e2e, `go mod verify` and `openspec validate --all --strict`;
  - add `internal/linkcheck` and dbtest's forwarder to the repo map;
  - add `TestLinknameSignatures` to the cve, cpe and goval bump checklists.

  Do not edit `docs/`. Verify:
  - `make hooks-test` passes;
  - `grep -n 'same as CI' CLAUDE.md` finds nothing.

## 9. Final checks

- [x] 9.1 Run the full set. Verify:
  - `go tool -modfile=tools/go.mod golangci-lint run` is clean;
  - `make check` passes;
  - `make test-integration` passes;
  - `make hooks-test` passes;
  - `go run ./cmd/vulnfeed spec` leaves `api/` with no diff;
  - `openspec validate strengthen-test-suite --strict` passes;
  - `openspec validate --all --strict` is recorded. It may still fail only on other changes that have not been planned yet.
- [x] 9.2 Record in `design.md` any correction made during apply, and confirm that its "Doc updates" list matches what was built.

## Workflow follow-up

- The owner reviews and archives the change. The archive commit triggers `sync-docs-strengthen-test-suite`, which carries design.md's "Doc updates" into `docs/architecture/09-VALIDATION-PLAN.md` and `openspec/config.yaml`.
