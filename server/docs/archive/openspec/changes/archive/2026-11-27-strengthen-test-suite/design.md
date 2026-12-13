# Design

## Context

See `proposal.md` (Why) and the cited findings in `docs/reviews/2026-11-26-full-code-review.md`. Several of the findings' locations have moved since the review. The code this design works from, at `d215b2c`:

- **Linknames (CR-029).**
  - `internal/source/cve/driver.go` declares four bodyless functions: `newDB` (:21-22), `filterByCpe` (:29-30), `matchRow` (:39-40) and `samePVP` (:47-48).
  - `internal/source/cpe/driver.go:20-21` and `internal/source/oval/driver.go:20-21` each declare `newDB`.
  - The comments at `cve/driver.go:17-19`, `cpe/driver.go:16-18`, `oval/driver.go:16-18` and `cve/driver_test.go:10-13` say "a rename or a changed signature upstream fails the link". The toolchain resolves a `//go:linkname` by symbol name only, so only a rename fails the link.
  - The upstream targets in the module cache at the pinned versions are:
    - go-cve-dictionary v0.16.2: `db/db.go:92` `func newDB(dbType string) (DB, error)`, `:139` `func isSamePartVendorProduct(cpeA, cpeB string) (bool, error)`, `:158` `func match(specifiedURI string, cpeBase models.CpeBase) (isExactVerMatch, isRoughVerMatch, isVendorProductMatch bool, err error)`, `:544` `func filterCveDetailByCpeURI(uri string, d *models.CveDetail) error`;
    - go-cpe-dictionary v0.10.0: `db/db.go:60` `func newDB(dbType string) (DB, error)`;
    - goval-dictionary v0.15.3: `db/db.go:61` `func newDB(dbType string) (DB, error)`.
  - `TestMatchRowLinkname` ORs the three booleans together (`cve/driver_test.go:62`).
  - The `oval` module already reads goval's source from the module cache, with `go list -m -json` (`upstreamDir`, `oval/fedora_port_test.go:51-65`) and `go/parser`.
- **`ingest all` with a busy source (CR-020).** `TestIngestAllRunsEverySource` (`cmd/vulnfeed/ingest_integration_test.go:100-115`) injects a failure, not a held lock.
  - `ingest all` runs the targets in order and adds up their results (`cmd/vulnfeed/ingest.go:60-67`). `ingestOutcome` gives exit 3 when something failed or was busy and something loaded (`errors.go:48-58`).
  - `ingest.Run` logs with `source=<name>` (`internal/ingest/run.go:55`), and a busy source logs "source is already being ingested by another run; nothing loaded" (`run.go:78`).
  - `ingest.LockKeys` is exported (`internal/ingest/lock.go:17`).
- **`stale_after` wiring (CR-021).** It is in `statusEndpoint` (`cmd/vulnfeed/modules.go:110-126`; `StaleAfter: src.StaleAfter()` at :117), not at the `modules.go:79` the review gives.
  - `TestDerive` has a 30-day source threshold that keeps an item `ok`, and a zero one that falls back (`internal/status/derive_test.go:36-37`). It has no case where a shorter source threshold makes an item stale.
  - Its closing check (`:46-49`) tests a fixture the test built itself.
- **Loose assertions (CR-049).**
  - `TestPrepareIdempotent` compares only the size of the owner maps (`internal/db/prepare_integration_test.go:73-80`). `TestServeCannotWrite` accepts any error (`:117-138`).
  - `TestCpeListsOnFixtures` checks counts (`internal/source/cve/list_integration_test.go:243-249`).
  - `TestFrameworkRoutesOff` checks only the 404 status (`internal/api/api_test.go:76-88`), although `assertProblem` exists (`problem_test.go:12`).
  - The singleflight test is now `TestListsBuildOnce` in `internal/cache/lists_test.go:86-111`, which sleeps 50 ms at :105. `lift-shared-module-code` moved it out of the `cve` and `cpe` `lists_test.go` the review names, and no other overlap test sleeps.
- **Hooks (CR-050).**
  - `.claude/hooks/test/run.sh` has sections 1-3 and 5-8; section 4 is missing and `docs-sync-after-archive.sh` (87 lines) has no cases.
  - bash-guard's stop/remove rule (`bash-guard.sh:43-47`) matches only `(podman|docker) [container] stop|kill|rm`, and its prune rule (:37-40) only volume, system, container and image prune.
  - Compose v5 (the provider `podman compose` runs here, `docker-compose` v5.6.1) names this project's network `<project>_default`, for example `vulnfeed-e2e_default`, which the current "ours" pattern (`vulnfeed-(local|e2e)-`) does not match.
- **Recovery (CR-051).**
  - The forwarder that is cut and restored on the same port is copied twice, in `internal/source/msrc/store_integration_test.go:89-160` and `internal/source/oval/store_integration_test.go:217-302`.
  - `cve` has only an outage test (`store_integration_test.go:110`, the container stopped), and `cpe` has none.
  - `/readyz` is tested going down only (`cmd/vulnfeed/readiness_integration_test.go:18-43`).
  - The OVAL scenario "Release the feed does not hold" (`openspec/specs/oval-source/spec.md:58-62`: `unavailable`, exit 1) is tested at load level only (`internal/source/oval/load_integration_test.go:236`).
- **`make check` and CI (CR-042).**
  - `check` runs lint, test, hooks-test and spec (`Makefile:40-42`). CI's lint job runs lint and the hook tests only (`.github/workflows/ci.yml`).
  - `go mod tidy -diff` exists in Go 1.27.4 (`go help mod tidy`: "print the necessary changes as a unified diff. It exits with a non-zero code if the diff is not empty"). It exits 0 on the root module today.
  - `go mod verify` prints "all modules verified".
  - `openspec validate --all --strict` exits **1** today: 8 of 24 items fail, all of them proposal-only hardening changes with no deltas yet. The local CLI is 2.2.0; CI pins `@fission-ai/openspec@2.1.1` through npx.
- **Drift guards (CR-056).**
  - The field walkers skip every unexported field, so an embedded struct of an unexported type hides its promoted exported fields. This is true of `cve` `leafPaths` (`coverage_test.go:48`), `oval` `ovalLeafPaths` (`dto_test.go:193`) and `msrc` `leafPaths` (`coverage_test.go:25`). `cpe`'s `TestFieldCoverage` reads one flat struct and is not affected.
  - `dtoFixtures` (`oval/dto_test.go:25-139`) has 8 entries for the 9 families in `families.go:35-80`; `opensuse-leap` is missing.

No accepted ADR is touched. Every change is in tests, hooks, the Makefile, CI and `CLAUDE.md`, plus comment fixes in the three `driver.go` files. The design invariants stay as they are: linkname stays (S4 decision D1, ADR-001), no shared package imports a module or upstream (TEST-010), and `serve` stays read-only (NFR-005).

## Goals / Non-Goals

**Goals:**
- Each test the proposal names fails on the defect it is named for, deterministically.
- A changed upstream signature behind any `//go:linkname` fails `go test` in the owning module on the bump PR, and the comments say exactly that.
- `make check` and CI's lint job carry the module-hygiene checks, and `CLAUDE.md` describes `make check` truthfully.

**Non-Goals:**
- Behaviour fixes. When a new test exposes a defect, apply stops and the fix goes to the sibling change that owns it (see Risks).
- `go mod tidy -diff` on `tools/go.mod` and `tools/gopls/go.mod`. Both are untidy today: `go.sum` lacks the sums of the tools' own test dependencies. They are only used through `go tool -modfile`, and the proposal names the root module's check (D10).
- Lifting oval's `upstreamDecls`/`checkPort` port-hash helpers. Only `oval` uses them; only the module-directory lookup is shared (D1).
- A new TEST ID in `09-VALIDATION-PLAN.md`. That is the `sync-docs` follow-up's call (Doc updates).

## Decisions

### Owner decisions

The proposal expected none. Two came up while checking the code. The owner decided both on 2026-11-26, both as recommended:

- **O1. What `make check` validates with OpenSpec.** Decided: (B). `make check` uses the hook's rule, CI keeps `--all --strict`, and `CLAUDE.md` is reworded to match.
  - (A) `openspec validate --all --strict`, as the proposal says and CI runs. Today it exits 1, because the 8 proposal-only hardening changes have no deltas. Every sibling's apply ends with `make check`, so `make check` would stay red until the last of those changes is planned.
  - (B) Do what the `openspec-validate` hook already does (`.claude/hooks/openspec-validate.sh`): `openspec validate --specs --strict`, plus `openspec validate <name> --type change --strict` for each active change whose `openspec status` reports `isPlanningComplete`. It is green today. `make check` then differs from CI only on half-planned changes, and the reworded `CLAUDE.md` line says so. CI keeps `--all --strict`, which is right at push time (phase 4), when nothing is half-planned.
  - (C) Leave OpenSpec out of `make check`. That does not deliver the CR-042 recommendation.
- **O2. How `TestListsBuildOnce` proves the requests overlap.** Decided: (B), `testing/synctest`.
  - (A) The proposal's "entered" counter. Each goroutine increments it before calling `Get`, and the test waits for 10 before releasing the build. A goroutine can still be between the increment and `singleflight.Group.Do` when the build is released. It then finds the cached value, and the test passes without proving sharing: the vacuous pass CR-049 names.
  - (B) `testing/synctest`, in the standard library since Go 1.25 (`go doc testing/synctest` on the pinned 1.27.4). Start the 10 goroutines inside `synctest.Test`, then call `synctest.Wait()`. It returns only when every goroutine is durably blocked: one in the build's `<-release` (a channel made in the bubble) and nine in singleflight's `c.wg.Wait()`. That counts as durable because the `Add` ran in the bubble (`golang.org/x/sync` v0.25.0 `singleflight.go:99,109`). Then assert one build has started, release it, and assert `n == 1`. No sleep, no dependency, and the overlap is guaranteed.

### D1. One shared helper checks every linkname signature (CR-029)

A new shared package, `internal/linkcheck` (stdlib only: `go/ast`, `go/parser`, `os/exec`). It follows the `lift-shared-module-code` rule that code the modules share lives outside `internal/source`. archtest derives it as a shared package, and depguard's `shared` rule allows it, since it imports no module, `vulsio` or `gorm`. It exports:

- `Signatures(t *testing.T, dir string)`. It parses every non-test `.go` file in `dir` (the calling module's directory) and collects each `//go:linkname local importpath.name` directive with the bodyless `func local(...)` it annotates. It fails when there is no directive, so the test cannot pass on nothing. For each directive it then:
  1. resolves `importpath` to its directory with `go list -f '{{.Dir}}' <importpath>`, which reads the module cache at the version in `go.sum`;
  2. parses that package's non-test files for a top-level, non-method `func name`, and fails if there is none ("upstream no longer declares …; review the bump");
  3. compares the two signatures by the ordered parameter and result types. Each type expression is rendered with every package qualifier replaced by its import path, from each file's own imports, and a bare non-predeclared identifier is qualified with its own package. Parameter names are ignored. On a mismatch it fails and prints both signatures.
- `ModuleDir(t, module string) string`. This is the `go list -m -json` lookup that `oval` has today; oval's `upstreamDir` becomes a call to it.

Each owning module gets a `linkname_test.go` with `TestLinknameSignatures` calling `linkcheck.Signatures(t, ".")`. It covers `cve` (4 linknames), `cpe` (1) and `oval` (1), and picks up any linkname added later.

Feasibility was checked with a stdlib-only probe over the six pairs at the pinned versions. All six render identically, for example local `func(string, github.com/vulsio/go-cve-dictionary/models.CpeBase) (bool, bool, bool, error)` against the same text from `db/db.go:158`.

Comparing names is complete for this purpose. Both sides refer to the same compiled types, so a change inside `models.CpeBase` or the `DB` interface is a change of the type both sides share. Only the function's own parameter and result list can drift, and that is what is compared.

Alternatives:
- Hash each upstream function, as `TestReleaseRulesMatchUpstream` does. That fails on body-only edits too: noise for a signature guard, and the behaviour tests already pin meaning.
- Type-check with `go/types` and `importer.ForCompiler("source")`. That type-checks gorm and its dependencies from source on every run, for no gain over the name comparison.
- Compare `reflect.TypeOf(newDB)` with a committed string. That checks our side only, not upstream.

The proposal names this approach ("compares the signatures … with the pinned module source"), so it is not an owner decision.

The comments are corrected: the four `driver.go` comments and `driver_test.go:10-13` say that a rename fails the link, a changed signature fails `TestLinknameSignatures`, and `TestNewDBName` and the `*Linkname` tests pin the meaning.

`TestMatchRowLinkname` also asserts each of the three returned booleans per case instead of their OR. The finding's evidence names that test (`cve/driver_test.go:62`), so it is part of CR-029.

### D2. `ingest all` with a busy source, at CLI level (CR-020)

A new `TestIngestAllBusySourceExit3` in `cmd/vulnfeed/ingest_integration_test.go`:
- Three fakes, `r`, `s` and `t`, each with one feed `a`.
- A second pgx connection to `pg.IngestDSN` holds `SELECT pg_advisory_lock($1, $2)` with `ingest.LockKeys("s")`, and closes in `t.Cleanup`.
- `ingest all` must exit 3, with `r.Loaded()` and `t.Loaded()` equal to `[a]` and `s.Loaded()` empty.
- The order comes from parsing stderr's JSON lines into `(source, msg)` pairs: `r` "item loaded", then `s` "source is already being ingested…", then `t` "item loaded".

Putting the busy source in the middle proves that the run went on past it.

A raw lock from a second connection is what the review recommends and the proposal states, and it needs no held fake run.

`TestIngestAllRunsEverySource` stays, with its comment corrected: it covers a failed source, not a busy one.

### D3. `stale_after` wiring and the missing `Derive` case (CR-021)

- **`modules_test.go`:** `TestSourcesStaleAfterPerSource` builds a `config.Config` from `config.Load("")` and gives `cfg.Sources.{CVE,CPE,OVAL,MSRC}.StaleAfter` distinct values (1 h, 2 h, 3 h, 4 h). Every item of `statusEndpoint(cfg, nil).Items` must carry its own source's value, and `Endpoint.StaleAfter` must equal `cfg.StaleAfter`. Configuration parsing is already tested in `internal/config`; this test pins the wiring.
- **`derive_test.go`:** a new case, "source threshold 48h makes a 3-day load stale": `StaleAfter: 48h`, a 7-day global and a 3-day-old load give `Stale`. The dead closing check (`:46-49`) is removed (CR-049).

### D4. Tighter assertions (CR-049)

- **`TestServeCannotWrite`:** each refused statement must return a `*pgconn.PgError` whose `Code` is `42501` (insufficient_privilege) or `25006` (read_only_sql_transaction). Which of the two comes first depends on PostgreSQL's check order per statement, so either is accepted. Afterwards `SELECT to_regclass('cve.x') IS NULL` must be true, and the existing row count stays.
- **`TestPrepareIdempotent`:** take a snapshot before and after the second `Prepare`, and compare the two with `reflect.DeepEqual`. The snapshot holds:
  - each schema in `db.Schemas()` with its owner and `nspacl::text`;
  - `pg_default_acl` (role, object type, `defaclacl::text`);
  - the ACL of `meta.source_status`.

  Together these cover `prepare.go:49-57`.
- **`TestCpeListsOnFixtures`:** assert `details[0].CveID == "CVE-2099-0101"` and that its one NVD record is the `acme:widget:1.0` one (fixture row 9101), not just the counts.
- **`TestFrameworkRoutesOff`:** the 404 paths go through `assertProblem`.
- **`TestListsBuildOnce`:** see O2.

### D5. Hook tests and the bash guard (CR-050)

**Section 4 of `run.sh`, `docs-sync-after-archive.sh`.** Every case runs in a scratch repository under the runner's `$tmp`, whose worktrees land in `$tmp/<repo>/.claude/worktrees/`, so the real checkout is never touched. The input is PostToolUse JSON with `cwd` set to the scratch repository. The cases:
1. A command that is not a commit: exit 0, no output.
2. A commit that archives nothing: exit 0, no output.
3. A commit adding `openspec/changes/archive/2026-01-01-foo/proposal.md`:
   - branch `sync-docs-foo` exists;
   - the worktree is at HEAD;
   - the JSON `additionalContext` names `sync-docs-foo`.
   It runs twice:
   - with `PATH` holding a stub `openspec` that fails, so the output says "NOT scaffolded";
   - with the real CLI when present, so `.openspec.yaml` ends with `skip_specs: true`. When the CLI is missing it prints a skip line, as section 6 does.
4. An archive of `sync-docs-bar`: no branch is created.
5. The same archive again, with the branch existing: the output says "already exists", and no second worktree is created.

The cases stay bash 3.2 compatible.

**The bash guard.**
- The prune rule gains `pod prune` and `network prune`.
- The stop/remove rule becomes `(podman|docker) ((container|pod) )?(stop|kill|rm)` plus `network (rm|remove)`.
- "Ours" widens from `vulnfeed-(local|e2e)-` to `vulnfeed-(local|e2e)[-_]`, so the compose network `vulnfeed-e2e_default` counts as this project's.
- The cases cover:
  - blocked: `podman pod rm -f x`, `podman pod stop x`, `podman pod kill x`, `podman pod prune -f`, `podman network rm other_default`, `docker network prune -f`, and `podman network rm vulnfeed_default` (the earlier project's network);
  - allowed: `podman network rm vulnfeed-e2e_default`, `podman pod ps` and `podman network ls`.

CLAUDE.md's rule "Never stop other projects' containers" settles this. The `docker network remove` alias is matched to be safe; whether it exists in a given Docker CLI is UNVERIFIED here, since no Docker CLI is installed.

### D6. One forwarder in `dbtest`; recovery tests (CR-051)

The forwarder moves to `internal/db/dbtest/forwarder.go`, behind the `integration` build tag like the rest of `dbtest`. Its API is `StartForwarder(t, target) *Forwarder`, `Addr()`, `Cut(t)`, `Restore(t)`, and a `ViaForwarder(t, dsn) (string, *Forwarder)` that rewrites a DSN's host. The `msrc` and `oval` copies are replaced by it. This follows the `lift-shared-module-code` rule for shared code, and the copy in `oval` says it exists only because "modules share no code".

The new tests:
- **`cve` `TestStoreCveRecoversAfterOutage`** (`store_integration_test.go`): load fortinet, build a store via the forwarder, `Get` → found, `Cut`, two reads → `ErrUnavailable`, `Restore`, `Get` → found, all with the same store.
- **`cpe` `TestStoreCpeRecoversAfterOutage`** (`rows_integration_test.go`): the same pattern with the pairs read. During the outage the read must fail as unreachable (`db.IsUnreachable`, which the API answers with 503); after `Restore` it returns the pairs.
- **`cmd/vulnfeed` `TestServeReadyzRecovers`:**
  - serve's DSN goes through a forwarder: `/readyz` 200, `Cut` → 503, `Restore` → 200;
  - a second subtest cuts the forwarder before `newServeHandler` and checks 503, then 200 after `Restore`. That is the scenario "Serve starts before the database".
- **`cmd/vulnfeed` `TestIngestOvalReleaseNotHeldExit1`:**
  - `withOvalSteps` learns `oracle`;
  - an oracle step serves `oracle/com.oracle.elsa-2025.xml`;
  - the configuration lists `sources.oval.oracle: [8.9]`.

  `ingest oval --family oracle --release 8.9` must exit 1, and `/v1/sources` must show `oracle/8.9` `unavailable`, with an error containing "no definitions loaded for oracle 8.9".

### D7. Drift-guard blind spots (CR-056)

- **The walkers:** in `cve` `leafPaths`, `oval` `ovalLeafPaths` and `msrc` `leafPaths`, an anonymous (embedded) field whose type is a struct is walked even when unexported, with its promoted exported fields under its name as prefix. Other unexported fields stay skipped.
  - The finding names `cve`; the `oval` and `msrc` walkers have the same `!f.IsExported()` skip, so all three get the same fix for one class of gap.
  - A unit case per walker uses a local type that embeds an unexported struct, and expects its fields listed.
- **`TestOvalGolden`:**
  - adds an `opensuse-leap` fixture, taken from the first definition of `testdata/build/opensuse-leap-16.0.golden.json`, with its `dto-opensuse-leap.golden.json` written once with `-update` and reviewed;
  - asserts that the `dtoFixtures` keys equal the `name`s of `families`.

### D8. `make check`, CI and `CLAUDE.md` (CR-042, local part)

- **Makefile:**
  - a `tidy` target runs `go mod tidy -diff`;
  - an `openspec` target, as decided in O1: if `openspec` is on `PATH`, it validates the specs and each planning-complete change, otherwise it prints `skip openspec validate: openspec CLI missing`;
  - `check: lint test hooks-test spec tidy openspec`;
  - the header comment ("CI … runs the same commands") is reworded.
- **CI's lint job** adds `go mod tidy -diff` and `go mod verify` after golangci-lint. No new action is introduced, so nothing new needs pinning.
- **`CLAUDE.md`:**
  - the `make check` line becomes "lint, test, hooks-test, spec, `go mod tidy -diff`, OpenSpec validation of specs and planning-complete changes; CI also runs integration, e2e, `go mod verify` and `openspec validate --all --strict`";
  - the repo map gains `internal/linkcheck` and dbtest's forwarder;
  - the cve/cpe/goval bump checklists gain `TestLinknameSignatures`.

  These are code-side descriptions, which feature changes have edited before (`lift-shared-module-code` 9.1, `add-oval-module` 12.3).

### D9. Roles and upstream calls

- The tests run as the roles the code under test uses:
  - read-only serve: the store, readiness and `TestServeCannotWrite`;
  - ingest: `TestIngestAllBusySourceExit3` and the OVAL CLI test;
  - superuser: only for the ACL snapshot and row checks.
- No upstream function gains a caller. The linkname check parses upstream's source and calls nothing in it.
- Ownership:
  - `internal/linkcheck` and `internal/db/dbtest` are shared;
  - each `linkname_test.go`, walker and recovery test stays in its module;
  - the CLI tests stay in `cmd/vulnfeed`.

### D10. Only the root module gets `tidy -diff`

The proposal's `go mod tidy -diff` is read as the root module's check. Running it on the tools modules would first need a commit that adds their tools' test-only checksums to `tools/go.sum` and `tools/gopls/go.sum` (the current `-diff` output). They pin build tools that are never compiled as part of the module. This is a reading of the proposal, not a new tradeoff. If the owner wants the tools modules held tidy too, it is one more `cd tools && go mod tidy -diff` line per module plus that one-time tidy commit.

### Sources

- **Go toolchain:** `go version` go1.27.4. `go help mod tidy` gives `-diff`; `go help mod verify`; `go doc testing/synctest` gives `Test`, `Wait` and the durable-blocking list.
- **Upstream source:** read from the module cache (`go env GOMODCACHE`) at the `go.mod` versions: go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, goval-dictionary v0.15.3, `golang.org/x/sync` v0.25.0.
- **Podman:** `podman pod --help` gives `kill`, `prune`, `rm` and `stop`; `podman network --help` gives `prune` and `rm`.
- **Compose:** `podman compose version` reports the external provider Docker Compose v5.6.1. The `<project>_default` network name is Compose's documented default; it was not re-read for v5.6.1 (UNVERIFIED for that exact version).
- **OpenSpec CLI:** local 2.2.0 (`openspec --version`); CI pins 2.1.1. Whether 2.1.1 and 2.2.0 validate identically is UNVERIFIED.

## Risks / Trade-offs

- [A new test exposes a real defect, for example a store that does not reconnect, or a framework route answering plain 404] → Apply stops on that task. The fix goes to the change that owns the behaviour (`bound-serve-database-access` for reconnects, `harden-serve-http` for HTTP), and the test lands with or after it.
- [Overlap with sibling changes]
  - `harden-deployment-config` adds `timeout-minutes` to every job in `.github/workflows/ci.yml`, and this change adds two steps to the lint job. Different lines, but whichever lands second rebases.
  - `guard-empty-loads` changes OVAL's empty-load check (CR-013 package floor) and may reword "no definitions loaded for …", which D6's CLI test asserts. Assert the family and release, and rebase the substring on whichever lands first.
  - `guard-empty-loads` also edits the go-cve bump checklist in `CLAUDE.md`, beside D8's edit.
  - `bound-serve-database-access` reworks the lazy openers. D6's recovery tests guard that rework, and its apply should run them.
- [`synctest` bubble rules (O2)] A bubble forbids goroutines started outside it and real network I/O. `cache.Lists` with a discard logger and in-memory stamps uses neither. → If a future `Lists` change brings in I/O, this test says so at once instead of passing vacuously.
- [Walker fix surfaces fields] If an upstream type today embeds an unexported struct, the coverage tests start failing. The review calls the gap latent, because upstream embeds exported types only. → Map or omit any surfaced field, with a reason, in the same task.
- [`go list` inside tests] `linkcheck` and oval's port tests run the `go` command. This already holds in CI and locally, as oval does today. → When the module isn't downloaded, the test fails with "run go mod download" instead of passing.
- [OpenSpec version drift] Local 2.2.0 against CI's 2.1.1. → Recorded here; `review-security-pass`/phase 4 can align them. Pinning the local CLI is out of scope.

## Migration Plan

Not applicable: tests and tooling only, nothing deployed. Revert by reverting the commits.

## Doc updates (for `sync-docs-strengthen-test-suite`; not edited here)

- **`09-VALIDATION-PLAN.md`:**
  - **TEST-021:** "a rename fails the link; a signature change fails `TestLinknameSignatures` (`internal/linkcheck`)", replacing "a rename or signature change fails the bump PR" (CR-029).
  - **TEST-016:** add `cmd/vulnfeed` `TestIngestAllBusySourceExit3` (exit 3, the others load, in order) (CR-020).
  - **TEST-004:** `TestServeCannotWrite` now checks SQLSTATE 42501/25006 and that no table was created.
  - **TEST-011:** the OVAL CLI case of a release the feed does not hold, `unavailable` and exit 1 (`TestIngestOvalReleaseNotHeldExit1`).
  - **TEST-008:** the OVAL golden set covers all nine families, with a completeness check.
  - **The header paragraph:** "The list operations' 'database back' case is shown at unit level … because a restarted test container comes back on another port". `cve`, `cpe` and readiness now have forwarder-based "database back" tests.
  - Whether FR-013 (readiness), NFR-007 and NFR-008 (derived stale state) get TEST rows of their own is for the follow-up to propose. The proposal notes they have none.
- **`openspec/config.yaml` context:** the linkname invariant names the signature test next to `newDB("postgres").Name() == "postgres"`.
- The review's own doc list (`docs/reviews/…:737`, TEST-021) is covered by the first item.
- Added at apply (9.2):
  - **`06-ARCHITECTURE.md`:** a component row for `internal/linkcheck` (test helpers `Signatures` and `ModuleDir`; stdlib only, imports no upstream package and no module). Add it to the shared-package list at :44. Also mention dbtest's `Forwarder` where the test harness is described, if anywhere.
  - **`07-DESIGN-PATTERNS.md`:** the modular-monolith row lists the shared packages (:7); `internal/linkcheck` joins them.
  - **TEST-021:** each linking module's `TestLinknameSignatures` (`cve`, `cpe`, `oval`), with `TestMatchRowLinkname` now checking each match flag.
  - **TEST-008 (cve):** `TestCpeListsOnFixtures` asserts the kept record, not the count.
  - The bash guard's per-command, per-resource check (the 7.2 owner addition) is a `.claude/hooks` matter, recorded in `CLAUDE.md`; `docs/architecture/` names no hook rule, so it needs no doc change.

## Audit against master (2026-11-27)

The plan was written at `d215b2c`. Since then eight changes merged with their docs follow-ups (harden-ingest-runs, bound-serve-database-access, guard-empty-loads, fix-api-data-edge-cases, harden-serve-http, harden-deployment-config, fix-oval-read-consistency, harden-ingest-fetch). Each task was checked against master @`79acda6`. No task is already done or obsolete; none changes scope or intent.

| Task | Finding | Class |
| --- | --- | --- |
| 1.1 | Baseline; nothing to check. | as planned |
| 2.1 | No `internal/linkcheck` yet. archtest derives shared packages (`SharedPackages`), and depguard's `shared` rule covers `**/internal/**` outside `internal/source`, so a new stdlib-only package is accepted. | as planned |
| 2.2 | Still six linknames (cve 4, cpe 1, oval 1), same pins. harden-ingest-fetch added two more copies of the `go list -m -json` lookup: `upstreamSourceDir` in `cve/httppaths_test.go:61` and `cpe/httppaths_test.go:61`. Adjustment: these become `linkcheck.ModuleDir` calls too, with oval's `upstreamDir` (D1: the module-directory lookup is what is shared). | adjusted |
| 2.3 | Comments unchanged at `cve/driver.go:17-19`, `cpe/driver.go:16-18`, `oval/driver.go:16-18`, `cve/driver_test.go:10-13`; `TestMatchRowLinkname` still ORs (`:62`). | as planned |
| 3.1 | `TestIngestAllRunsEverySource` (`ingest_integration_test.go:103-118`) still injects a failure under the busy scenario's name. harden-ingest-runs added `TestIngestAllSourceStopsOthersRun` (a stopped source, CR-005), not a busy one. The loop is now `ingest.go:69-76`; the busy line is `run.go:95`, logged with `source`. | as planned |
| 3.2 | `statusEndpoint` gained a logger: `statusEndpoint(cfg, d, logger)` (`modules.go:111`; `StaleAfter: src.StaleAfter()` at :118). The test passes `nil, nil`. | adjusted |
| 3.3 | `derive_test.go` unchanged; the dead check is still `:46-49`. | as planned |
| 4.1 | `TestPrepareIdempotent` (`prepare_integration_test.go:76-84`) and `TestServeCannotWrite` (`:120-142`) unchanged. | as planned |
| 4.2 | `TestCpeListsOnFixtures` now `list_integration_test.go:246-286`; the count check is at :265. | as planned |
| 4.3 | `TestFrameworkRoutesOff` unchanged (`api_test.go:76-88`). harden-serve-http added `TestUnknownPathIsProblem` for `/v1/does-not-exist`, not the framework routes. | as planned |
| 4.4 | `TestListsBuildOnce` now `lists_test.go:89-115`, sleep at :109. `Lists.Get` still uses `singleflight.Group.Do` and starts no goroutine. | as planned |
| 5.1 | The two forwarder copies remain (`msrc/store_integration_test.go:124-192`, `oval/store_integration_test.go:220-289`). | as planned |
| 5.2 | `cve` has only `TestStoreUnavailableAfterOutage` (container stopped); `cpe` has unit-level classification only. Since bound-serve-database-access, every cpe read maps an unreachable database to `cpe.ErrUnavailable` through `db.ReadFailure` (`rows.go:123`). Adjustment: the cpe test asserts `errors.Is(err, ErrUnavailable)` (the 503 sentinel) instead of `db.IsUnreachable`. | adjusted |
| 5.3 | `/readyz` is still tested going down only (`readiness_integration_test.go:18-43`); `TestServeStartsWithDatabaseDown` (unit, port 1) never sees it come back. | as planned |
| 5.4 | No CLI-level test; the load-level one is `load_integration_test.go:241-253`, and guard-empty-loads kept the message "no definitions loaded for oracle 8.9" (`load.go:83`). `withOvalSteps` knows debian, alpine, ubuntu. | as planned |
| 6.1 | The three walkers still skip every unexported field (`cve/coverage_test.go:48`, `oval/dto_test.go:193`, `msrc/coverage_test.go:25`). | as planned |
| 6.2 | `dtoFixtures` still has 8 entries; `opensuse-leap` missing (`families.go:77`). | as planned |
| 7.1 | `run.sh` still has no section 4; 93 hooks tests pass today. | as planned |
| 7.2 | The guard now knows `vulnfeed-test` (`bash-guard.sh:41`: `ours` ends in `vulnfeed-(local\|e2e\|test)-`). Adjustment: "ours" widens to `vulnfeed-(local\|e2e\|test)[-_]`, and the allowed cases add `podman network rm vulnfeed-test_default`. | adjusted |
| 8.1 | Makefile has `full-ingest` now; `check` unchanged (`Makefile:40-42`). `go mod tidy -diff` exits 0. See the O1 note below. | as planned |
| 8.2 | harden-deployment-config added `timeout-minutes`; the lint job's steps are unchanged. `go mod verify` prints "all modules verified". | as planned |
| 8.3 | The `make check` line is `CLAUDE.md:74`, still "same as CI". The cve/cpe checklist ("Check all of these on every upstream bump") and the goval list (`CLAUDE.md:119`) have grown; `TestLinknameSignatures` is added to each. | as planned |
| 9.1, 9.2 | Final checks. | as planned |

**O1 note.** O1's evidence has changed: `openspec validate --all --strict` now exits **0** (16 of 16 items). The eight proposal-only changes have been archived, and the two left, `harden-e2e-checks` and `review-security-pass`, set `skip_specs: true`, so they validate with zero deltas. Option (B), which the owner chose, is still green and still differs from CI only on a half-planned change. Apply keeps (B) as decided; the change from (B) to (A) is one line in the Makefile if the owner prefers it now.

## Apply notes

- **Audit outcome:** no task was already done or obsolete. Four were adjusted without changing intent:
  - 2.2 also replaced the `cve` and `cpe` `httppaths_test.go` module lookups;
  - 3.2: `statusEndpoint` takes a logger;
  - 5.2: cpe asserts `ErrUnavailable`;
  - 7.2 includes `vulnfeed-test`.

  O1's evidence changed (`--all --strict` now exits 0), and (B) was kept as decided; see the audit's O1 note.
- **Owner answers:** one addition, approved 2026-11-27. A security review found that the bash guard's whole-command allowlist could be bypassed, and that `remove`, `volume remove` and `system reset` were missing. Folded into 7.2 (tasks.md records it):
  - per-command and per-resource checks, with `segments`, `ours_name` and `ours_args` in `lib.sh`;
  - compose `down` per command, requiring an exact project name or `-f deploy/compose.yaml`;
  - `remove` wherever `rm` is, and `system reset` blocked.

  Beyond the request, compose `stop`, `kill` and `rm` are held to the same rule as `down`, and resource-selecting flags (`-a`, `--all`, `--filter`, `--latest`, and the like) block. Both are stricter, not weaker.
- **Second review round** (same scope, coordinator's request): four more bypasses were closed, each with cases that fail before and pass after (14 blocked, 2 allowed; tasks.md 7.2 lists them):
  1. full-name resource match, and no shell-expansion or quoting character in any token;
  2. a command is recognised after any non-word character and on the segment with backslashes and quotes removed; `podman-compose` is named;
  3. every project name in a compose segment is checked;
  4. **the fallback was kept, not replaced by a required `-p`**, because `deploy/README.md` documents `podman compose -f deploy/compose.yaml down` (and `down -v`). It now needs exactly one compose file and no `--project-directory`, and it blocks when `COMPOSE_PROJECT_NAME` appears anywhere in the command line.

  As bounded by the coordinator, no further bypasses were pursued. Two are known and left open:
  - an `--env-file` could set `COMPOSE_PROJECT_NAME` under the fallback;
  - a variable exported by an earlier, separate Bash call is invisible to the guard.

  A side effect of matching quote-stripped segments: harmless text that quotes a destructive command, such as `grep "docker rm" file`, is now refused too.
- **Third and final review round** (same scope; tasks.md 7.2 lists it), 10 cases that fail before and pass after:
  - an allowlist of resource flags; every other flag is refused, including `--all=…` and `--latest=…`;
  - stop, kill and remove behind `xargs`, `parallel` or `find -exec` are refused;
  - the file fallback is refused when the command line holds `--env-file`, `cd`, `pushd` or `--project-directory`.

  After this round the guard is final; further findings are recorded as residuals.
- **Owner answers (2026-11-27):**
  - O1 stays (B). The owner confirmed it after its evidence changed (`openspec validate --all --strict` now passes); no Makefile change.
  - The stricter quote-removing match is accepted with its side effect (harmless text quoting a destructive command, such as `grep "docker rm" file`, is refused); no exemption list.
- **Residual guard limits.** The guard prevents accidental damage by an agent; it does not stop a determined one:
  - a `COMPOSE_PROJECT_NAME` exported by an earlier, separate Bash call, or set in a `.env` file in the compose project directory, is invisible under the `-f deploy/compose.yaml` fallback;
  - indirection the guard cannot read: a variable expanded in `sh -c`/`bash -c` or `eval`, shell functions and aliases, and a script written and then run;
  - argument-appending wrappers other than `xargs`, `parallel` and `find -exec`/`-execdir`/`-ok`/`-okdir`;
  - false positives it accepts:
    - quoted destructive text;
    - a compose file spelled other than `-f deploy/compose.yaml` under the fallback;
    - pods named `pod_<project>` (podman-compose's naming);
    - any `cd` in a fallback command line (use `-p` there);
  - whether the Docker CLI has `container remove` and `network remove` aliases is UNVERIFIED; the guard refuses them either way.
- **Deviations:**
  - 2.3 also corrected the same wrong claim in `cpe/driver_test.go` and `oval/driver_test.go`, which the plan did not name.
  - `linkcheck` always puts result lists in parentheses (`func(...) (error)`). It is only an internal rendering.
  - 4.2's mutation was a code mutation, because the plan's fixture mutation cannot distinguish rows 9101 and 9102.
  - 4.4 reports a wrong count with `Errorf` and still releases the build, so a failure does not deadlock the bubble.
  - 5.4 configures oracle 8.9 through `VULNFEED_SOURCES_OVAL_ORACLE`, so both the run and `/v1/sources` see it.
  - 6.2's fixture is a trimmed copy of the Leap build's first definition: the first description paragraph, 2 of 4 bugzillas, 3 of 10 references.
  - 7.1 is 14 checks, including the real checkout's worktrees and branches being unchanged.
  - 8.1's `openspec` target needs `jq`, as the hooks already do.
- **No defect exposed:** every new test passed on unmutated code, so nothing was handed to another change.
- **Not run:** `make e2e`. No task needed it.

## Open Questions

- No open Q- ID is touched. Two answered ones are relied on and left as they are:
  - Q-001 (one global `stale_after` with per-source overrides, `add-ingest-framework` D5) is what D3's tests pin;
  - Q-002 (exit 3 when some items load and others fail or are busy, `add-ingest-framework` D2) is what D2's test asserts.
- No new question.
- O1 and O2 above were owner decisions, decided 2026-11-26.
