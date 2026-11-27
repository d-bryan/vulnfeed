# CLAUDE.md

## What this is

A greenfield rewrite of `vulnfeed` that will replace `../vulnerability-feed`. One Go binary (`serve`, `ingest`, `spec`) embeds four vulsio upstreams as libraries (go-cve-dictionary, go-cpe-dictionary, goval-dictionary, windows-vuln-feed), stores each in its own PostgreSQL schema (`cve`, `cpe`, `oval`, `msrc`) and serves them through one Huma v2 REST API. `../vulnerability-feed-sdk` consumes the OpenAPI 3.0.3 output; never edit that repo from here.

The old repo is a source of lessons and reusable code (golden tests, Podman setup, Huma notes). Its architecture (Redis, own sync pipeline, staging-schema swap) is **not** this design; do not port it wholesale.

## Repo map

| Path | Holds |
| --- | --- |
| `docs/architecture/` | The design (canonical; see below) |
| `docs/vulnerability-feed-unified-vulnerability-api-design-package.md` | Frozen review snapshot of the same design |
| `openspec/` | OpenSpec root: `config.yaml`, `specs/`, `changes/` |
| `.claude/skills/spike/` | `/spike <id>`; user-invoked only (`disable-model-invocation`) |
| `.claude/settings.json` | `permissions.deny` for `git push`, `git tag`, `gh pr create`, `gh release`. Hooks, all scripts in `.claude/hooks/` (shared helpers in `lib.sh`, bash 3.2): **SessionStart** `session-start.sh` (exports the testcontainers variables, prints branch, changes in flight, locked worktrees); **PreToolUse** `protected-paths.sh` (Write/Edit: generated `api/` spec, frozen snapshot, `machine-readable/`, `docs/architecture/` off a `sync-docs-*` branch), `bash-guard.sh` (the earlier project's compose project and volumes, pruning, other projects' containers, removing `hardening-proposals`, shell writes to protected paths), `port-check.sh` (publish port before `compose up`; 18080 for `vulnfeed-test`); **PostToolUse** `go-fmt.sh` (pinned `golangci-lint fmt`, this project only), `pin-check.sh` (digests, action SHAs, no `latest`; compose files under `deploy/` and its subdirectories), `openspec-validate.sh` (strict validation once a change's planning is complete), `docs-sync-after-archive.sh` (after an archive commit). Tests: `make hooks-test` (`.claude/hooks/test/run.sh`) |
| `.golangci.yml` | Linters and formatters, including the depguard module boundaries (per-module `source-*` rules; `shared` for non-test files under `internal/` outside `internal/source`; `cmd`) and the forbidigo ban on every package-level `viper.*` except `viper.New` |
| `.claude/lsp-marketplace/` | Directory marketplace `vulnfeed-dev` with one plugin, `vulnfeed-gopls`, whose `.lsp.json` runs the pinned gopls (`go tool -modfile=${CLAUDE_PROJECT_DIR}/tools/gopls/go.mod gopls`) with `buildFlags: ["-tags=integration"]`, so the integration tests are indexed. Enabled per machine: `claude plugin marketplace add <absolute path to it>`, `claude plugin install vulnfeed-gopls@vulnfeed-dev`, then in `.claude/settings.local.json` `enabledPlugins` set it `true` and `gopls-lsp@claude-plugins-official` `false` (two servers claiming `.go` leaves only the first registered in use) |
| `go.mod`, `tools/go.mod`, `tools/gopls/go.mod` | Module `github.com/d-bryan/vulnfeed`; golangci-lint pinned in `tools/go.mod`; gopls v0.24.0 in its own `tools/gopls/go.mod`, because gopls needs a different `golang.org/x/tools` than golangci-lint and one module graph would build one of them against a version it was not released with |
| `cmd/vulnfeed/` | The binary: `serve`, `ingest`, `spec`; `modules.go` wires source modules into `internal/api` and `internal/ingest` (`newSources`, and the `sourceModules` table: each module's `Mount` for `serve` and its `Register` for `spec`); `serve` mounts them in order and closes them in reverse; `serve` sets fixed idle, write and header limits and, on a shutdown overrun or a second signal, closes the connections and exits 0 (`serve.go`); `upstreamlog.go` routes upstream log15 lines into the JSON logger |
| `internal/api/`, `internal/config/`, `internal/archtest/` | Huma API builder with `Page[T]`, `Paginate` and the page queries (`page.go`), the shared read-error mapping `ReadError`/`Unavailable` (`readerror.go`; 499 for a request whose client left), `Mount` (`mount.go`) and `CheckHost` (`host.go`), the Host check; configuration (including `server.allowed_hosts`); module-boundary check (TEST-010: modules never import each other; the shared packages, every `internal/` directory except `internal/source`, import no module; only modules import upstream) |
| `internal/buildinfo/`, `internal/cache/`, `internal/cveid/` | Code the source modules share (`lift-shared-module-code`): the upstream version from build info (`ModuleVersion`); the stamp-scoped list cache `Lists` of `cve` and `cpe` (its `Stamp` is a time and a sequence number; a replaced stamp never resets it); the CVE ID form and numeric order (`Pattern`, `Valid`, `Compare`, `Sort`). None imports an upstream package or a module |
| `internal/ingest/` | Ingest runs: `Source`/`Item`, selection (a source with no configured item has nothing to ingest), per-source advisory lock (its connection turns `idle_session_timeout` off), skip-and-flag (a panic in `Load` is the item's failure; an unrecordable outcome fails only its item; a lost connection stops the source, counted in `Result.Stopped`, and `ingest all` goes on), redaction (`newRedactors`: logs keep the database location, the stored `lastError` drops it); the optional `LoadedVersioner` hook, through which a source records the data revision it loaded instead of its library version (`msrc`), while a failure keeps the stored version for every source (`harden-ingest-runs`); `upstream.go` is the only file that sets global viper; `ingesttest/` is the fake source |
| `internal/source/cve/` | The CVE source module (go-cve-dictionary v0.16.2): `ingest.Source` with eight feeds, per-feed loads with the empty-load checks (`load.go`), the linkname read driver and CPE helpers (`driver.go`), store, DTOs and mappers, `getCve`/`getCvesBatch`; the list operations (`list_api.go`) over the list cache (`lists.go`), the narrow per-feed ID reads (`ids.go`), CPE lists from the CPE rows (`cpe_rows.go`), CPE details (`cpe.go`), advisories (`advisories.go`) and CVE order (`order.go`), where every listed ID and every advisory `cveIds` entry passes `cveid.Valid` and an advisory left with none is not listed; worker panic recovery for batch and by-CPE reads (`recover.go`); `version.go` sets `config.Revision` |
| `internal/source/cpe/` | The CPE source module (go-cpe-dictionary v0.10.0): `ingest.Source` with three feeds (`nvd`, `vuls`, `jvn`), per-feed loads with the empty-fetch and commit checks (`load.go`), the linkname read driver (`driver.go`), store, the narrow reads of `categorized_cpes` (`rows.go`, names from `table.go`), the list cache, stamped by `LastFetchedAt` and `MAX(id)` (`lists.go`), and orders (`order.go`), title search behind a two-slot gate (`search.go`, `api.go`), DTOs and mappers, `listCpeVendorProducts`/`listCpes`/`searchCpes` (`api.go`; an unknown pair's empty list is not cached, `lists.go`); `version.go` sets `config.Revision` |
| `internal/source/oval/` | The OVAL source module (goval-dictionary v0.15.3): `ingest.Source` with one item per configured family and release (`source.go`, the family table in `families.go`). Each family has a fetch step, upstream's fetcher call (`fetch.go`), and a pure build step, the ported body of goval's `commands/fetch-<distro>.go` (`glue_<distro>.go`). Two ports go further: the non-modular half of goval's Fedora fetcher (`fedora.go`, S3 D1) and goval's Ubuntu converter with Canonical's current phrases (`ubuntu.go`, O8). The shared load with the empty-load and package-floor checks (`load.go`), the linkname read driver (`driver.go`), the store with configured-release resolution and the CVE lookup (`store.go`), the paged package reads (`pages.go`), Debian's own advisory read (`debian_advisories.go`; both name goval's tables from `table.go`), the advisory cache and order (`lists.go`, `order.go`), DTOs and mapper, `listOvalByPackage`/`listOvalByCve`/`listOvalAdvisories` (`api.go`); `version.go` sets `config.Revision`. Trimmed real feeds in `testdata/feeds/` (sources in its `README.md`) |
| `third_party/` | Licences of the four upstreams, each folder a `LICENSE` copied unchanged and a `README.md` naming the pinned version (CON-004), both images carry it under `/usr/share/doc/vulnfeed/third_party`: `go-cve-dictionary/`, `go-cpe-dictionary/`, `goval-dictionary/` (Apache-2.0; also the `oval` module's ports, each copied file with a notice and listed in its README) and `windows-vuln-feed/` (MIT). `TestThirdPartyLicences` (`internal/buildinfo`) and `TestCopiedFilesCarryNotice` (`internal/source/oval`) fail when a bump or a new copied file leaves them stale (`harden-deployment-config`) |
| `internal/source/msrc/` | The MSRC source module (windows-vuln-feed code pinned in `go.mod`; only its two `model` packages are imported): `ingest.Source` with one item and `LoadedVersion` (`source.go`). Data comes from `sources.msrc.ref` (default `main`), which one GitHub API call resolves to a commit; both files are fetched at that commit with size caps (`fetch.go`). It has a streaming decoder with record checks (`decode.go`), its own tables and migrations, run by `ingest` only (`migrate.go`), and a one-transaction DELETE plus COPY replace that skips a load only when the commit, the code pin and the schema version all match (`load.go`; migration 2 in `migrate.go`) and fails on a file with no record. Also a read-only store (`store.go`), DTOs and mapper (`kbIds` in numeric order, never the KB: `map.go`), and `getMsrcVulnerability`/`getKbSupersedence` (`api.go`). `msrctest/` is a fake upstream |
| `internal/status/` | `meta.source_status` records, state derivation, `GET /v1/sources` (a missing status table or schema reads as no records, so a fresh deployment gets 200; any other read error is logged and answered 503) |
| `internal/db/` | Per-source `search_path` DSNs and the serve DSN, both with a default `connect_timeout` (`SourceDSN`/`ServeDSN`), `Prepare` (schemas, grants and the status table, run by `ingest`, serialized by a transaction advisory lock on `PrepareLockKeys`), password-free `Describe`, the shared PostgreSQL error checks `IsUndefinedTable`/`IsUnreachable`/`IsOverloaded` (`pgerr.go`); the lazy handles every source store uses, `LazyDriver[D]` (opened through singleflight; every read through `Do`, at most `DriverCalls`) and `LazyPool` (capped by `PoolConfig` at `PoolConns`), with `ReadFailure` and `OpenCause` (`lazy.go`); `dbtest/` is the testcontainers harness, with `SampleServeConnections` for connection bounds |
| `api/` | Generated `openapi.yaml` and `openapi-3.0.yaml` |
| `Dockerfile`, `deploy/` | Two images from one `Dockerfile`: `serve` (distroless, no shell, no `git`) and `ingest` (`debian:trixie-slim` with pinned `git`, which upstream's GHCR fetchers run, plus git hardening); `compose.yaml` (project `vulnfeed-local`), `config.yaml` (the settings file compose mounts read-only into `serve` and `ingest` with `--config`, all commented out; `VULNFEED_CONFIG_FILE` names another; Q-009), `sql/roles.sql` and `initdb/` first-run roles, `e2e.sh` (TEST-017 in part, TEST-018, the settings file, the Host refusal), `README.md`; `tests/`: the `vulnfeed-test` project for full real ingests (`compose.yaml`, an override of `deploy/compose.yaml` with its own `:test` image tags and `127.0.0.1:18080`; `full-ingest.sh`, also `make full-ingest`; `README.md` with a full run's time, memory and disk) |
| `spikes/` | Phase 0 spike modules and their `RESULT.md` files |

Planned code layout (`cmd/vulnfeed`, `internal/{api,config,status,ingest,source/*}`, `api/`, `deploy/`, `third_party/`): `docs/architecture/06-ARCHITECTURE.md`.

## Sources of truth, in order

1. `docs/architecture/`. Read the relevant file before touching an area:
   - `02-REQUIREMENTS.md`: FR/NFR/BR/CON, assumptions A-001 to A-006, out of scope
   - `adr/ADR-00N-*.md`: one file per decision; its Status line is authoritative
   - `04-DOMAIN-MODEL.md`: DTOs, status states; `06-ARCHITECTURE.md`: components, API surface, config
   - `08-IMPLEMENTATION-ROADMAP.md`: phases and gates; `09-VALIDATION-PLAN.md`: TEST-001 to TEST-019 (S1 to S4 are TEST-001 to TEST-004)
   - `10-OPEN-QUESTIONS.md`: Q-001 to Q-007
2. The package snapshot. Where it disagrees with `docs/architecture/`, the split wins. It is the only place the S2 and S4 fallbacks are written down.
3. `openspec/`: changes derived from `docs/architecture/`.

`docs/architecture/machine-readable/*.json` is a dated snapshot of the 2026-11-24 package, kept but not updated (`sync-docs-catch-up` D7); it lags the markdown (no Q-005 to Q-008; ADR-008 flattened to accepted). Never cite it over the markdown.

## Workflow

Specs come first: new behaviour starts as a requirement, then a test, then code. The OpenSpec skills drive it: `/openspec-explore`, `/openspec-propose` (or `/openspec-new-change` then `/openspec-continue-change`), `/openspec-apply-change`, `/openspec-verify-change`, `/openspec-archive-change`.

Review on decisions only. Planning runs straight through proposal, specs, design and tasks; `/openspec-continue-change` keeps creating the next artifact until planning is complete or a decision comes up. Stop for the owner only after the artifact that raises a decision. A decision is any of:

- a tradeoff between viable options that `docs/architecture/`, an accepted ADR or a project convention does not settle;
- an open question (Q-) or TBD the change touches;
- a new, proposed or superseding ADR;
- scope that differs from the proposal (behaviour added, dropped or deferred);
- a breaking OpenAPI change (an `info.version` major bump).

When you stop, give the options, the evidence and a recommended default (AskUserQuestion), then continue once the owner answers. Choices that the design or a convention already settles are recorded in `design.md`, but they are not stops. `design.md` lists the owner decisions taken, or says there were none. When planning is complete, stop before apply with a short summary; the owner starts apply. Apply still pauses on blockers and on a design that proves wrong.

Every archived change gets a documentation follow-up. When a commit archives a change (adds `openspec/changes/archive/<date>-<name>/proposal.md`), the hook `.claude/hooks/docs-sync-after-archive.sh` creates branch and worktree `sync-docs-<name>` from that commit, scaffolds the change `sync-docs-<name>` (`skip_specs: true`), and asks Claude to plan it: the `docs/architecture/` updates the change implies, checked against what was actually built. Proposal, design and tasks are written in one pass, pausing only on decisions. The `docs/` edits wait for the owner's review of that planning. It skips archives of `sync-docs-*` changes, and a follow-up that already exists. To undo one: `git worktree remove .claude/worktrees/sync-docs-<name>` and `git branch -D sync-docs-<name>`.

Phase 0 (the skeleton plus spikes S1, S2, S4) comes before any module work. S3 belongs to phase 2: it needs the ported goval glue.

```sh
openspec list --json                    # changes in flight
openspec list --specs                   # durable capabilities
openspec status --change <name> --json  # artifact state of one change
openspec validate --all --strict        # before any PR
make check                              # lint, test, hooks-test, spec; same as CI
make hooks-test                         # table tests for the Claude Code hooks in .claude/hooks
make test-integration                   # adds the PostgreSQL tests (testcontainers; finds the Podman socket itself)
make e2e                                # compose up, TEST-018 checks, down -v (project vulnfeed-e2e)
make full-ingest                        # full real ingest cve then cpe (SOURCES=...), down -v (project vulnfeed-test; reaches the network)
go tool -modfile=tools/go.mod golangci-lint run   # lint with the pinned version
go tool -modfile=tools/go.mod golangci-lint fmt <file>   # gofumpt + goimports, not gofmt; the go-fmt hook runs it on .go edits
go tool -modfile=tools/gopls/go.mod gopls version   # the pinned gopls the LSP tool runs
go run ./cmd/vulnfeed spec              # regenerate api/; commit the result
```

golangci-lint keeps one issue per line, so a finding can hide behind another on the same line.

## Hard rules

- **Never contradict an accepted ADR.** If work shows one is wrong, stop and propose a superseding ADR. Proposed ADRs (005 mechanism, 007) need the owner's sign-off.
- **Pin everything.** Upstream modules at the versions in CON-003, tools through `tools/go.mod` (gopls through `tools/gopls/go.mod`) and `go tool -modfile=<that file>`, GitHub Actions by SHA, images by digest. No `latest`.
- **Verify every version, API name, flag and config key** against primary sources (Context7, pkg.go.dev, GitHub releases, `--help`) before writing it down. Mark anything unverifiable `UNVERIFIED`.
- **Only a `sync-docs-<name>` change edits `docs/`.** Every other change lists the doc updates it implies (its design, and the archive summary) and leaves `docs/` alone; that change's `sync-docs-<name>` follow-up applies them to `docs/architecture/` after the owner reviews its planning (`openspec/config.yaml`, apply guidance). The frozen package snapshot in `docs/` is never edited.
- Default branch is `master`; CI triggers on it.

## Design invariants that are easy to break

- `serve` builds the upstream drivers and calls only `OpenDB()`, never `NewDB()`/`MigrateDB()`, because it runs as a read-only role. Upstream's only exported constructor migrates, so each driver comes from the upstream's unexported `db.newDB` through `//go:linkname`, inside the module that owns it. A per-module test asserts `newDB("postgres").Name() == "postgres"` (S4 decision D1). The `cve` module also linknames three CPE helpers, each with its own test: `filterByCpe` (`filterCveDetailByCpeURI`), `matchRow` (`match`) and `samePVP` (`isSamePartVendorProduct`). It reads upstream tables itself in two places, as the read-only role, with names from upstream's models:
- the eight CVE-ID columns of `GetCveIDs`, to mask disabled feeds (`ids.go`; `TestFeedIDReadsMatchUpstream`);
- the six CPE tables, to build CPE lists (`cpe_rows.go`; `TestCpeTableQueries`, `TestCpeRowsMatchPerCVEPath`).

The `cve` loads also rely on how upstream's `Insert*` behave. Each deletes the feed's rows and inserts in one transaction, but `InsertEuvd`, `InsertCisco`, `InsertPaloalto` and `InsertFortinet` return on a mid-stream error without `tx.Rollback()`; the earlier rows survive because that transaction never commits (`TestLoadIteratorErrorKeepsRows`, `TestLoadFailureKeepsRows`). An empty fetch is refused before any `Insert*`: `nonEmpty` peeks at the iterator feeds and `fortinet` checks its slice (`TestLoadEmptyFetchKeepsRows`). `nvd`, `mitre` and `jvn` download inside their `Insert*`, so after every load `loadWith` calls the feed's `Count*`, and zero fails the item and still stamps `LastFetchedAt` (`TestLoadEmptyAfterInsertFails`, `TestListsFollowEmptiedFeed`). Source: `guard-empty-loads` D4, D5, D9.

The `cpe` module reads go-cpe's `categorized_cpes` itself, with names from `models.CategorizedCpe` (`table.go`; `TestCpeTableName`):
- `serve`, as the read-only role: the pairs, the CPEs of one exact pair, the titles and the CPEs of chosen titles, each filtered by the enabled feeds' `fetch_type` and matched with `=`, never `LIKE` (`rows.go`; `TestReadsMatchUpstream`); and `MAX(id)`, which with `LastFetchedAt` is the list cache's stamp, so the lists follow every committed insert, even one whose load then failed (`lists.go`; `TestListsFollowCommittedInsertOfFailedLoad`; `fix-api-data-edge-cases` D4);
- `ingest`, after each insert: `id` and `fetch_type`, because upstream ignores `Commit`'s result, and the row count, which must equal the fetched count for `nvd` and `vuls` and be above zero for `jvn` (`load.go`; `TestLoadDetectsUncommittedInsert`, `TestLoadDetectsShortInsert`). An empty fetch fails before `InsertCpes`, which would delete the feed's rows (`TestFetchStepEmptyFails`, `TestLoadEmptyFetchKeepsRows`; `guard-empty-loads` D2, D3).

It also relies on upstream's insert: one transaction per fetch type, the ignored `Commit` result, and one result per `FetchedCPE` in `ConvertToModels`. `TestFieldCoverage` fails when `CategorizedCpe` gains or loses a field.

Both modules also hash their upstream's HTTP fetch functions and list every site that builds an HTTP client or reads `http-proxy` (`TestHTTPPathsMatchUpstream`), because `ingest` relies on each fetch path using `http.DefaultTransport` when `http-proxy` is empty (`harden-ingest-fetch` D8).

Check all of these on every upstream bump (`add-cursor-pagination` D3, D4; `speed-up-cpe-matching` D2, D3; `add-cpe-module` D3, D5, D10, D17; `guard-empty-loads` D2 to D5, D9; `harden-ingest-fetch` D8).

The `oval` module links goval's `newDB` the same way (`driver.go`; `TestNewDBName`). It reads goval's tables itself in two places, as the read-only role, with names from `table.go` (`TestOvalTableNames`):
- Debian's DSA-to-CVE map, because goval's own rule (`dsa != ""`) fails on PostgreSQL (`debian_advisories.go`; `TestDebianAdvisoriesMatchUpstream`, which compares with goval on SQLite);
- the paged package reads behind `listOvalByPackage`: the matching definition IDs, then one page with goval's preloads (`pages.go`; `add-oval-module` O9, D16). `TestPackagePagesMatchUpstream` holds every page walk equal to goval's `GetByPackName`, and `TestReleaseRulesMatchUpstream` hashes the two goval functions it copies, `formatFamilyAndOSVer`'s release rules and `filterByRedHatMajor`.

It also ports two pieces of goval beyond command glue, because goval as pinned cannot read a vendor's current feed: the non-modular half of `fetcher/fedora` (`fedora.go`; Fedora retired Modular) and the `models/ubuntu` converter (`ubuntu.go`; goval knows none of Canonical's current status phrases). It relies on `InsertOval`'s one transaction per root with a checked commit (a SUSE release is several roots), and on `formatFamilyAndOSVer`'s release rules for the configured-release check. On a goval bump, check: `TestNewDBName`; `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream`, which hash the upstream code each port copies; the two Debian-read tests; `TestPackagePagesMatchUpstream` and `TestReleaseRulesMatchUpstream`; `TestOvalFieldCoverage`; `TestHTTPPathsMatchUpstream`, which hashes `fetchFileWithUA` and lists every HTTP client site (`harden-ingest-fetch` D8); the TEST-009 build goldens, which also show whether Canonical changed its phrasing again; and those two upstream behaviours (`add-oval-module` D4, D7, D9, D10, D14, D15).

The `msrc` module has no upstream driver, so no linkname and no `MigrateDB`. It owns its tables and migrations, which only `ingest` applies; `serve` only reads them. Its pin is code only: data follows `sources.msrc.ref`, and `/v1/sources` records the loaded data commit (`add-msrc-module` O1, O6). On a windows-vuln-feed bump, `TestMsrcFieldCoverage` fails when the `model` types gain or lose a field. A windows-vuln-feed bump, or a new MSRC migration, makes the next `ingest msrc` reload even when the commit is unchanged, because `load_meta` records the code pin and the schema version beside the commit (`fix-api-data-edge-cases` D5, O2).
- Upstream package globals are set once, at `ingest` startup, never in `serve`. Our own configuration uses a private `viper.New()` instance; forbidigo bans every package-level `viper.*` identifier (`^viper\.\w+$`), except `viper.New` and except in `internal/ingest/upstream.go`, the one file that sets these globals (`SetUpstreamSettings`):
  - Every viper key the libraries read, with its value: `batch-size` 25 (one global value for all sources, S4 decision D2), `threads` the CPU count (unset deadlocks go-cpe ingest silently), `wait` 0, `full` false, `without-jvncert` false, `no-details` false, `log-json` **true** (false draws upstream progress bars on stderr), `http-proxy` **empty**: every upstream fetch path then uses `http.DefaultTransport`, which carries `ingest.http_proxy` instead; with the key set, goval and go-cve's JVN cert fetch would build bare transports with no limits (`harden-ingest-fetch` D2, owner decision O1 b).
  - `http.DefaultTransport`: a clone of Go's own, with a 2-minute idle deadline on every connection, a 60 s response-header timeout and `ingest.http_proxy` as its `Proxy` (`ProxyFromEnvironment` when empty). It stays an `*http.Transport`, because go-cve's GHCR proxy branch and the MSRC fetcher type-assert it (`harden-ingest-fetch` D1, D3).
  - The git environment of the ingest image (`GIT_CONFIG_NOSYSTEM`, `GIT_CONFIG_GLOBAL`, `GIT_ATTR_NOSYSTEM`, and `GIT_CONFIG_COUNT` forcing `core.fsmonitor=false` and `core.hooksPath=/dev/null`), set with `os.Setenv` so the `git` that upstream's GHCR fetchers run has it on a host too (`harden-ingest-fetch` D5).
  - `serve` and `spec` change none of these; `TestServeLeavesUpstreamSettingsUnset` checks the viper keys, `config.Revision`, the default transport and the git variables.
  - Each upstream's `config.Revision`, taken from build info (S1 decision D2). It is not a viper key, so each source module sets its own through `ingest.Source.ApplyUpstreamSettings()`, which `cmd/vulnfeed/ingest.go` calls once per planned source right after `SetUpstreamSettings` (`add-cve-module` design D2). `cve`, `cpe` and `oval` set it in their `version.go`; a source with no such setting implements a no-op, as `msrc` does: it reads no upstream globals.
  - `debug-sql` is not a viper key; it is `OpenDB`'s `debugSQL` argument, and modules always pass false (gorm would print plain text). Source: `spikes/s4/RESULT.md`; `add-ingest-framework` design D7, D14.
- Upstream logs go through log15's global root logger, which `run()` routes into our JSON logger in every subcommand (`err` becomes `error`, `logger: upstream`). That is output routing, not an upstream setting, so `serve` and `spec` do it too (`add-ingest-framework` design D6).
- `serve`'s use of PostgreSQL is bounded (`bound-serve-database-access`). The three numbers must change together:
  - Every upstream driver call in `serve` goes through `LazyDriver.Do`, 8 at a time per store (`db.DriverCalls`). A store read never calls the driver's `Get` directly, and no `fn` passed to `Do` calls `Do`.
  - Every `serve` pgx pool, each module's `LazyPool` and the serve pool, is capped at 4 (`db.PoolConns`, through `db.PoolConfig`).
  - That caps `serve` at 3 × 8 + 5 × 4 = 44 connections, under the serve role's `CONNECTION LIMIT 50` in `deploy/sql/roles.sql`. Every serve and per-source DSN without `connect_timeout` gets 5 s (`db.ServeDSN`, `db.SourceDSN`).
  - Overload (SQLSTATE class 53, or 57014 from the role's 60 s `statement_timeout`) answers 503. A request whose client left answers 499.
- Only `ingest` writes to the database. `meta.source_status` stores ingest outcomes; `stale`, `never-loaded` and `disabled` are derived when `/v1/sources` is read. Nothing refreshes on a timer (NFR-008).
- `internal/source/*` modules never import each other, and no shared package (every `internal/` directory except `internal/source`) imports a module: `cmd/vulnfeed/modules.go` wires each module into `internal/api.New` (its `Mount` for `serve`, its `Register` for `spec`), the one place modules are wired. Only the modules import upstream packages (`github.com/vulsio/…`, `gorm.io/…`); no non-test file under `cmd/` or a shared package does. `internal/archtest` (TEST-010) and depguard enforce all three. Code the modules share lives outside `internal/source` (`internal/buildinfo`, `internal/cache`, `internal/cveid`, and `internal/api`/`internal/db`); linkname drivers, masks, mappers and DTOs stay per module (`lift-shared-module-code`).
- Upstream GORM structs never leave their module. Map them to our own camelCase DTOs with names that are unique across the API (`CveReference`, `OvalReference`, not `Reference`).
- Every Huma operation has an explicit `OperationID` and `Tags`. `config.CreateHooks = nil`. `info.version` is semver and is bumped by hand.
- `api/openapi.yaml` and `api/openapi-3.0.yaml` are generated by `spec`. Never hand-edit them. CI fails on any diff.
- Disabled feeds keep their endpoints and return empty results (BR-002). Unavailable feeds are skipped and flagged, never deleted (BR-004, ADR-006).
- `serve` binds `127.0.0.1` by default, and compose publishes on `127.0.0.1` by default. Both addresses are configuration, never hard-coded (ADR-008): `server.listen` for `serve`, and a host publish address for compose. Inside the container compose sets `server.listen` to `0.0.0.0:8080`; the loopback publish address on the host is what keeps the default safe. `serve` also answers 421 to a `Host` that is not `localhost`, an IP literal or a `server.allowed_hosts` name, on every listener and every path (`/healthz` included), so a probe must use an IP literal or a listed name (`harden-serve-http` O1 c).

## Local environment

The container engine is Podman on macOS, so use `podman compose` where the design says `docker compose`. For testcontainers, Ryuk fails on rootless Podman:

```sh
export DOCKER_HOST="unix://$(podman machine inspect "$(podman machine list --format '{{.Name}}' | head -n1 | tr -d '*')" --format '{{.ConnectionInfo.PodmanSocket.Path}}')" TESTCONTAINERS_RYUK_DISABLED=true
```

The `SessionStart` hook exports both for the session's shell when `DOCKER_HOST` is unset, so this is only needed outside Claude Code.

Never stop other projects' containers. Check that ports 5432 and 8080 are free first (`lsof -nP -iTCP:<port> -sTCP:LISTEN`). The compose project name `vulnfeed` and its volumes (`vulnfeed_pgdata`, `vulnfeed_vfwork`) belong to the earlier vulnerability-feed project; this repo uses `vulnfeed-local`, `vulnfeed-e2e` and `vulnfeed-test` (full real ingests, `deploy/tests/`, API on `127.0.0.1:18080`), and never touches those volumes.

- The shell is zsh: unquoted `$var` does not word-split (`set -- $r` silently fails). Wrap such loops in `bash -c`.
- Read upstream code at a pinned version: `gh api "repos/vulsio/<repo>/contents/<path>?ref=<tag-or-sha>" --jq .content | base64 -d`.
- Navigate Go application code (`cmd/`, `internal/`, and the pinned upstream modules it resolves) with the `LSP` tool before grep or sed. It is the project's `vulnfeed-gopls` plugin (repo map, `.claude/lsp-marketplace/`): gopls v0.24.0 from `tools/gopls/go.mod`, built with the `integration` tag so `*_integration_test.go` files resolve. Use `goToDefinition`, `findReferences`, `goToImplementation`, `hover`, `documentSymbol`, `workspaceSymbol` and the call-hierarchy operations. `LSP` is a deferred tool; load it with ToolSearch `select:LSP` first. Grep stays for non-Go files (OpenSpec artifacts, YAML, shell, `.claude/hooks`, docs) and for plain-text searches such as log or error strings.
