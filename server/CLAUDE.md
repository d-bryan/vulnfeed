# CLAUDE.md

## What this is

`vulnfeed` replaced an earlier prototype, `vulnerability-feed`; its lessons are recorded in the next paragraph. One Go binary (`serve`, `ingest`, `spec`, `version`) embeds four vulsio upstreams as libraries: go-cve-dictionary, go-cpe-dictionary, goval-dictionary and windows-vuln-feed. All four are stored as SQLite generations under `storage.dir`, one per item and load, written by `ingest` and read by `serve` (owned-sqlite-storage); there is no PostgreSQL. They are served through one Huma v2 REST API. `../sdk` consumes the OpenAPI 3.0.3 output. It is another component of the monorepo: a change to `api/` is followed by the SDK, web and docs updates in their own components, not made from a server-only change.

The prototype was a source of lessons and reusable code (golden tests, Podman setup, Huma notes). Its architecture (Redis, its own sync pipeline, staging-schema swap) is **not** this design; do not port it wholesale.

Each rule's source decision is in the repository root's `.claude/provenance.md`; read it only when you need the reason behind a rule.

## Repo map

Paths are relative to `server/`. Rows marked **root** live at the monorepo root, shared with the other components (see the root `CLAUDE.md`).

| Path | Holds |
| --- | --- |
| `go.mod` | Module `github.com/d-bryan/vulnfeed/server`; upstream pins (CON-003) |
| `cmd/vulnfeed/` | The binary. `modules.go` is the one place source modules are wired, into `internal/api.New` (`Mount` for `serve`, `Register` for `spec`) and `internal/ingest` (`newSources`) |
| `cmd/synthdata/` | Test-only generator: writes an invented dataset (`full` and `partial`) through each module's real load code, from the `cvetest`, `cpetest`, `ovaltest` and `msrctest` records, for the SDK and web integration suites. Built into no image |
| `internal/api/` | Huma builder, `Page[T]`/`Paginate` (`page.go`), `ReadError`/`Unavailable` (`readerror.go`), `Mount`, `CheckHost` (`host.go`) |
| `internal/ingest/` | Ingest runs: selection, per-source lock, skip-and-flag, redaction; `upstream.go` sets upstream globals; `ingesttest/` is a fake source |
| `internal/status/` | Status records (`status/<source>.json` in `storage.dir`) and `GET /v1/sources` |
| `internal/{buildinfo,cache,cveid,linkcheck}/` | Code the modules share: upstream version, list cache, CVE ID order, `ModuleDir` (a pinned upstream's source, for hash tests) |
| `internal/config/`, `internal/archtest/` | Our configuration (private `viper.New()`); the TEST-010 module-boundary check |
| `internal/source/{cve,cpe,oval,msrc}/` | One source module per upstream: ingest source, store, DTOs and mappers, API operations. Each writes a SQLite generation per item through `ingest.FileSource` (`load.go`, `sql/schema.sql`, sqlc queries in `sqlitedb/`) and reads it through `store.Reader` (`store.go`) |
| `internal/{store,durable}/` | `storage.dir`: the SQLite driver (`modernc.org/sqlite`, `driver.go`), generations (`Build`, `Reader`, `Batcher`), `CURRENT`, the per-source file lock, and the write-fsync-rename sequence the status files share |
| `api/` | Generated `openapi.yaml` and `openapi-3.0.yaml` |
| `Dockerfile`, `deploy/` | `serve` (distroless) and `ingest` (Debian + `git`) images; `compose.yaml` (`vulnfeed-local`), `config.yaml`, `e2e.sh`, `tests/` (`vulnfeed-test` full ingests) |
| `examples/` | Five bash + curl + jq client examples; `make e2e` runs them |
| `tools/<name>/go.mod` | One module per pinned tool (`tools/README.md`); never in the main `go.mod` |
| `CONTRIBUTING.md` | The server's contributor notes (shared rules in the root `CONTRIBUTING.md`). Its CI is the root `.github/workflows/ci.yml` (jobs `server-lint`, `server-test` and `server-checks`, and the image build in `integration-sdk`), `release.yml` (the images and archives of a release, with the rest of the repository) and `data-demo.yml` |
| **root** `.githooks/`, `.gitleaksignore` | The pre-commit hook (`make git-hooks`) and the reviewed secret-scan findings |
| `.golangci.yml` | Linters, depguard module boundaries, forbidigo `viper.*` ban |
| **root** `.claude/hooks/`, `.claude/settings.json` | Session, path, bash, port, format and pin hooks for every component, scoped by path; `make hooks-test` |
| **root** `.claude/rules/` | Path-scoped detail, loaded when you touch a matching `server/` file (below) |
| **root** `.claude/lsp-marketplace/` | The `vulnfeed-gopls` plugin (Local environment) |
| `docs/architecture/` | The canonical design |
| `docs/vulnerability-feed-unified-vulnerability-api-design-package.md` | Frozen review snapshot of the design |
| `docs/superpowers/` | Per change: `specs/YYYY-MM-DD-<topic>-design.md` and `plans/YYYY-MM-DD-<topic>.md` |
| `docs/archive/openspec/` | Read-only record of the OpenSpec process, retired 2026-12-04 (14 specs, 59 changes) |
| `docs/reviews/` | Dated code reviews |
| `README.md`, `LICENSE` | Public overview (quick start checked as written; "How this was built" is the owner's wording) and the unmodified Apache-2.0 licence |
| `docs/README.md`, **root** `.claude/README.md` | The map of `docs/` (design first, then the process record), and what each hook enforces; keep both in step when a directory or hook changes |

## Path-scoped rules

These files in the root `.claude/rules/` load only when you read or edit a matching file under `server/`. When a task touches one of these areas but you haven't opened a matching file, read the rule file first.

| File | Loads for | Holds |
| --- | --- | --- |
| `upstream-cve.md`, `upstream-cpe.md`, `upstream-oval.md`, `upstream-msrc.md` | that module's directory, and `go.mod` | The module's layout, what it relies on upstream, and the tests to check on an upstream bump |
| `core.md` | `cmd/`, the shared `internal/` packages | Package detail; every upstream global setting and its value |
| `deploy.md` | `Dockerfile`, `deploy/`, `examples/`, `Makefile` | Images, compose limits, e2e, examples |
| `build-ci.md` | `.github/`, `.githooks/`, `tools/`, lint, release and gitleaks files | Tool versions, CI jobs, licences |
| `hooks.md` | `.claude/hooks/`, `.claude/settings.json` | What each hook does, and the bash guard's accepted limits |

## Sources of truth, in order

1. `docs/architecture/`. Read the relevant file before touching an area:
   - `02-REQUIREMENTS.md`: FR/NFR/BR/CON, assumptions A-001 to A-006, out of scope.
   - `adr/ADR-00N-*.md`: one file per decision; its Status line is authoritative.
   - `04-DOMAIN-MODEL.md`: DTOs and status states.
   - `06-ARCHITECTURE.md`: components, API surface, config, and the per-package detail.
   - `08-IMPLEMENTATION-ROADMAP.md`: phases and gates.
   - `09-VALIDATION-PLAN.md`: TEST-001 to TEST-023.
   - `10-OPEN-QUESTIONS.md`: Q-001 to Q-010.
2. The package snapshot. Where it disagrees with `docs/architecture/`, `docs/architecture/` wins. The snapshot is the only place the fallbacks for TEST-002 and TEST-004 are written down.
3. Change specs. `docs/superpowers/specs/` holds specs from 2026-12-04 on; `docs/archive/openspec/specs/` holds the requirements as they stood when OpenSpec was retired. A later spec wins over the archive.

`docs/architecture/machine-readable/*.json` is a dated snapshot of the 2026-11-24 package and lags the markdown. Never cite it over the markdown.

## Workflow

Specs come first: new behaviour starts as a requirement, then a test, then code. The Superpowers skills drive it:

1. `superpowers:brainstorming` writes the design spec to `docs/superpowers/specs/YYYY-MM-DD-<topic>-design.md` and commits it.
2. `superpowers:writing-plans` writes the implementation plan to `docs/superpowers/plans/YYYY-MM-DD-<topic>.md`.
3. `superpowers:subagent-driven-development` or `superpowers:executing-plans` carries out the plan, test first (`superpowers:test-driven-development`).
4. `superpowers:verification-before-completion` runs before any claim that the work is done.

**Review on decisions only.** This overrides the skills' own review stops: brainstorming asks the owner a question only when it meets a decision, and planning runs straight from the spec to the plan, with no spec-review stop. Stop for the owner only after the step that raises a decision. A decision is any of:

- a tradeoff between viable options that `docs/architecture/`, an accepted ADR or a project convention does not settle;
- an open question (Q-) or TBD the change touches;
- a new or superseding ADR;
- scope that differs from the spec (behaviour added, dropped or deferred);
- a breaking OpenAPI change (an `info.version` major bump).

When you stop, give the options, the evidence and a recommended default (AskUserQuestion), then continue once the owner answers. Choices that the design or a convention already settles are recorded in the spec, but they are not stops. The spec lists the owner decisions taken, or says there were none.

When the plan is written, stop before implementation with a short summary; the owner starts implementation. Implementation still pauses on blockers, and on a design that proves wrong.

How `docs/architecture/` is kept in step with what was built is to be redesigned (owner, 2026-12-04). Until then, each spec lists the `docs/architecture/` updates its change implies. An edit to the canonical design is a decision, so it waits for the owner.

```sh
make check                              # lint, test, hooks-test, spec, api-breaking, sqlc-check, tidy, secret-scan. CI runs only lint, test, spec, sqlc-check, breaking-change and secret-scan, so also run test-integration and e2e yourself
make test                               # unit tests (-race)
make test-integration                   # unit tests with the integration build tag; since phase 4 no file carries it
go test -run '^TestName$' ./internal/source/cve/   # one test
make e2e                                # compose up, TEST-018 checks, down -v (project vulnfeed-e2e)
make full-ingest                        # full real ingest, cve then cpe (SOURCES=...), down -v (project vulnfeed-test; uses the network)
deploy/tests/compare.sh <ref> cve       # real-data comparison with an older ref, also msrc|oval|cpe (project vulnfeed-test; uses the network)
make git-hooks                          # once per clone: enable the .githooks pre-commit rules
make sqlc / sqlc-check                  # sqlc v1.31.1 (tools/sqlc): regenerate internal/source/*/sqlitedb from each sqlc.yaml / fail on a diff; sqlc-check is part of check
make api-breaking BASE=<ref>            # TEST-006: oasdiff against <ref>'s api/openapi-3.0.yaml (default master)
make hooks-test                         # table tests for .claude/hooks
make secret-scan                        # gitleaks over every commit of every ref; a finding fails it (triage rule in the root .gitleaksignore)
make licences                           # licence of every linked module into build/licences
make version-test                       # check the version scripts (latest-version.sh, snapshot-version.sh) against a scratch repository; the archives are built by `make package` at the repository root, nothing published
make image / image-data [IMAGE_TAG=x]   # serve and ingest as localhost/vulnfeed{,-ingest}:x (default local) / the data image from the export in DEST; image-version takes x from the latest release tag (vX.Y.Z)
# `vulnfeed version` is never (devel): internal/buildinfo.version, set with -ldflags -X, is X.Y.Z in a release (archives, release images) and
# <next patch>-snapshot+<rev12>[.dirty] in every build made here (make build/image, make package; scripts/snapshot-version.sh, BUILD_VERSION=
# overrides). A plain go build falls back to 0.0.0-snapshot+<rev>; a go install of a module version (no release has one: there is no `server/vX.Y.Z` tag) keeps it.
make up                                 # owner's stack (vulnfeed-local), no data. Its clean-image step force-removes localhost/vulnfeed{,-ingest}:local only (rmi --force), recreating a running serve
make sync                               # ingest $(SYNC) (default all) into the running vulnfeed-local stack; exit 3 warns, 1/2 fail
make down / make clean                  # stop vulnfeed-local (volume kept) / also delete its volume vfdata (every published source) and bin/. Never run clean on the owner's data without asking
go tool -modfile=tools/golangci-lint/go.mod golangci-lint run          # lint, pinned
go tool -modfile=tools/golangci-lint/go.mod golangci-lint fmt <file>   # gofumpt + goimports (not gofmt); the go-fmt hook runs it on .go edits
go run ./cmd/vulnfeed spec              # regenerate api/, then commit the result
```

golangci-lint reports only one issue per line, so a finding can hide behind another on the same line.

## Hard rules

- **Never contradict an accepted ADR** (nine ADRs: ADR-009 superseded ADR-002, and the other eight are accepted). If work shows one is wrong, stop and propose a superseding ADR; it needs the owner's sign-off.
- **Pin everything.** Upstream modules stay at the CON-003 versions, each tool runs from its own `tools/<name>/go.mod` with `go tool -modfile=<that file>`, GitHub Actions are pinned by SHA and images by digest. The exception is exactly `ghcr.io/d-bryan/vulnfeed`, `vulnfeed-ingest` and `vulnfeed-client` with the tag of the root `VERSION`: they need no digest in the repository, and the released charts carry digests; `vulnfeed-data` stays pinned by digest with its own version. Never use `latest`.
- **Verify every version, API name, flag and config key** against primary sources (Context7, pkg.go.dev, GitHub releases, `--help`) before writing it down. Mark anything you can't verify `UNVERIFIED`.
- **The canonical design changes only with the owner.** Each spec lists the `docs/architecture/` updates its change implies. Never edit the frozen package snapshot in `docs/`, or anything in `docs/archive/`.
- **Branches.** Start every branch from `master` as `feature/<name>`, and open its pull request into `master`. Merge it with a merge commit, never a squash or a rebase. Nothing is pushed to `master` directly (CONTRIBUTING.md).

## Design invariants that are easy to break

**Upstream code:**

- No upstream `db` package, linkname or upstream table is used. The modules link the upstreams' fetchers, converters and models only; `go list -deps ./cmd/vulnfeed` shows no `-dictionary/db` package, pgx or glebarez.
- No test binary may link an upstream `db` package either: each pulls in glebarez's driver, which registers `sqlite` beside `modernc.org/sqlite` and panics. Upstream read behaviour is held by recorded goldens and hash tests instead.
- Before any upstream bump, read that module's `.claude/rules/upstream-*.md`: it lists the tests to check and how to re-record a golden.

**Upstream globals** are set once, at `ingest` startup, never in `serve` or `spec`:

- Our own configuration uses a private `viper.New()`.
- forbidigo bans every package-level `viper.*` identifier (`^viper\.\w+$`, except `viper.New`) outside `internal/ingest/upstream.go`, whose `SetUpstreamSettings` sets them all: the viper keys, `http.DefaultTransport` and the git environment.
- `oval`'s `ApplyUpstreamSettings()` sets goval's `config.Revision`; `cve`'s, `cpe`'s and `msrc`'s do nothing (go-cve and go-cpe read it only in their `db` packages and `version` commands).
- Two values break things silently if changed: `http-proxy` must stay empty (the proxy goes on the default transport instead), and `threads` must be set (unset, go-cpe deadlocks).
- `TestServeLeavesUpstreamSettingsUnset` guards all of this.
- Values and reasons: `.claude/rules/core.md`.

**Upstream logs** go through log15's global root logger, which `run()` routes into our JSON logger in every subcommand (`err` becomes `error`, `logger: upstream`).

**`serve`'s reads are bounded.**

- Every item has one `store.Reader`. Its pool for an open generation holds at most 4 connections (`store.readConns`), opened up front and read-only (`mode=ro&immutable=1`). A replaced generation closes when its last request releases it.
- `serve` holds no server connection: there is no database, role, connection budget or `connect_timeout`.
- A request holds one handle per item it reads to its end, so it sees one generation of each. `cve`'s batch reads at most 8 records at once (`batchConcurrency`).
- An item with nothing published reads as empty or not found. An unreadable generation, a schema version this build does not read, or a `CURRENT` naming a missing file answers 503 (`store.ReadOutcome`, the module's `ErrUnavailable`). A request whose client left answers 499.

**Writes and status.** Only `ingest` writes, and only to `storage.dir` (env `VULNFEED_STORAGE_DIR`, default `./data`; compose sets `/var/lib/vulnfeed`, a volume `ingest` mounts read-write and `serve` read-only). Each item is one generation per load under `<storage.dir>/<source>/<item>/`: `cve/<feed>/`, `cpe/<feed>/`, `oval/<family>-<release>/` (published whole, O4) and `msrc/msrc/` (skipped by its `meta`: `upstream_revision` is the data commit, `upstream_version` the code pin, `schema_version` is `storeSchemaVersion`). No module has migrations. `ingest` takes a file lock at `<storage.dir>/<source>/.lock` for each source and records every outcome in `<storage.dir>/status/<source>.json`; `/v1/sources` reads only those files. `stale`, `never-loaded` and `disabled` are derived when `/v1/sources` is read. `/readyz` needs `storage.dir` to be readable (a missing directory is ready, a fresh deployment) and every enabled item's published schema to be one this build reads. Nothing refreshes on a timer (NFR-008). A `database.*` key in the settings file, or a non-empty `VULNFEED_DATABASE_*` variable, is refused at load (exit 2), so a shell that still exports one fails every `cmd/vulnfeed` test that loads the configuration.

**Module boundaries:**

- `internal/source/*` modules never import each other; no shared package (any `internal/` directory except `internal/source`, `internal/store` included) imports a module; only the modules import upstream packages (`github.com/vulsio/…`, `gorm.io/…`). `internal/archtest` (TEST-010) and depguard enforce all three.
- Shared code lives outside `internal/source`. Schemas, `sqlitedb/`, ported upstream code, masks, mappers and DTOs stay per module.

**API:**

- Upstream GORM structs never leave their module. Map them to our own camelCase DTOs, with names unique across the API (`CveReference`, `OvalReference`, never `Reference`).
- Every Huma operation has an explicit `OperationID` and `Tags`. Set `config.CreateHooks = nil`.
- `info.version` is semver and is bumped by hand.
- `api/openapi.yaml` and `api/openapi-3.0.yaml` are generated by `spec`; never hand-edit them. CI's `spec` job and `make check` fail on any diff.
- Disabled feeds keep their endpoints and return empty results (BR-002).
- Unavailable feeds are skipped and flagged, never deleted (BR-004, ADR-006).

**Network exposure (ADR-008):**

- `serve` binds `127.0.0.1` by default, and compose publishes on `127.0.0.1`. Both addresses are configuration, never hard-coded: `server.listen` for `serve`, and the host publish address for compose.
- Inside the container, compose sets `server.listen` to `0.0.0.0:8080`. The loopback publish address on the host is what keeps the default safe.
- `serve` answers 421 to any `Host` that is not `localhost`, an IP literal or a `server.allowed_hosts` name. This applies on every listener and every path, `/healthz` included, so a probe must use an IP literal or a listed name.

**Containers:**

- Both vulnfeed services run with `no-new-privileges` and `cap_drop: [ALL]`. `serve` has a read-only root filesystem, so it must write no file.
- `ingest` unpacks several GiB under `/tmp`, so it keeps a writable root. It has no hard memory limit, because an out-of-memory kill would bypass skip-and-flag (ADR-006). Instead it has Go's soft `GOMEMLIMIT` (default 8GiB). Numbers and the capability check: `.claude/rules/deploy.md`.

## Local environment

- **Podman on macOS.** Use `podman compose` where the design says `docker compose`.
- **Other projects' containers.** Never stop them.
- **Ports.** Check that 8080 (and 18080 for `deploy/tests/`) is free first: `lsof -nP -iTCP:<port> -sTCP:LISTEN`.
- **Compose projects.** The project name `vulnfeed` and its volumes (`vulnfeed_pgdata`, `vulnfeed_vfwork`) belong to the earlier project; never touch them. This repo uses `vulnfeed-local`, `vulnfeed-e2e` and `vulnfeed-test` (full real ingests, `deploy/tests/`, API on `127.0.0.1:18080`).
- **The bash guard** (`bash-guard.sh`) matches commands with quotes removed, so it refuses harmless text that quotes a destructive command, such as a `grep` for one. Search with the Grep tool, or a bracket pattern such as `docker r[m]`. In a `-f deploy/compose.yaml` command line, use `-p` instead of `cd`. Its accepted limits: `.claude/rules/hooks.md`.
- **zsh.** Unquoted `$var` does not word-split (`set -- $r` silently fails). Wrap such loops in `bash -c`.
- **Upstream code at a pinned version:**
  ```sh
  gh api "repos/vulsio/<repo>/contents/<path>?ref=<tag-or-sha>" --jq .content | base64 -d
  ```
- **Navigating Go code.** For `cmd/`, `internal/` and the pinned upstream modules, use the `LSP` tool before grep or sed. Load it with ToolSearch `select:LSP`.
  - It is the `vulnfeed-gopls` plugin. Its `.lsp.json` runs `go tool -modfile=${CLAUDE_PROJECT_DIR}/tools/gopls/go.mod gopls` (v0.24.0) with `buildFlags: ["-tags=integration"]`, so `*_integration_test.go` files resolve. Check the version with `go tool -modfile=tools/gopls/go.mod gopls version`.
  - Use `goToDefinition`, `findReferences`, `goToImplementation`, `hover`, `documentSymbol`, `workspaceSymbol` and the call hierarchy.
  - Enable it once per machine: `claude plugin marketplace add <absolute path to .claude/lsp-marketplace>`, then `claude plugin install vulnfeed-gopls@vulnfeed-dev`, then in `.claude/settings.local.json` `enabledPlugins` set it `true` and `gopls-lsp@claude-plugins-official` `false` (two servers claiming `.go` leaves only the first registered in use).
  - Grep stays for non-Go files (specs and plans, YAML, shell, hooks, docs) and for plain-text searches such as log strings.
