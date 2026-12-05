# CLAUDE.md

## What this is

`vulnfeed` is a greenfield rewrite that will replace `../vulnerability-feed`. One Go binary (`serve`, `ingest`, `spec`, `version`) embeds four vulsio upstreams as libraries: go-cve-dictionary, go-cpe-dictionary, goval-dictionary and windows-vuln-feed. `cve` is stored in its own PostgreSQL schema; `msrc`, `oval` and `cpe` are stored as SQLite generations under `storage.dir`, one per load (owned-sqlite-storage, phases 1 to 3; `cve` follows). All four are served through one Huma v2 REST API. `../vulnerability-feed-sdk` consumes the OpenAPI 3.0.3 output; never edit that repo from here.

The old repo is a source of lessons and reusable code (golden tests, Podman setup, Huma notes). Its architecture (Redis, its own sync pipeline, staging-schema swap) is **not** this design; do not port it wholesale.

Each rule's source decision is in `.claude/provenance.md`; read it only when you need the reason behind a rule.

## Repo map

| Path | Holds |
| --- | --- |
| `go.mod` | Module `github.com/d-bryan/vulnfeed`; upstream pins (CON-003) |
| `cmd/vulnfeed/` | The binary. `modules.go` is the one place source modules are wired, into `internal/api.New` (`Mount` for `serve`, `Register` for `spec`) and `internal/ingest` (`newSources`) |
| `internal/api/` | Huma builder, `Page[T]`/`Paginate` (`page.go`), `ReadError`/`Unavailable` (`readerror.go`), `Mount`, `CheckHost` (`host.go`) |
| `internal/db/` | DSNs, `Prepare`, PostgreSQL error checks, `LazyDriver`/`LazyPool` (`lazy.go`); `dbtest/` is the testcontainers harness and `Forwarder` |
| `internal/ingest/` | Ingest runs: selection, per-source lock, skip-and-flag, redaction; `upstream.go` sets upstream globals; `ingesttest/` is a fake source |
| `internal/status/` | Status records (`status/<source>.json` in `storage.dir`, `meta.source_status` for items without a file) and `GET /v1/sources` |
| `internal/{buildinfo,cache,cveid,linkcheck}/` | Code the modules share: upstream version, list cache, CVE ID order, linkname test helpers |
| `internal/config/`, `internal/archtest/` | Our configuration (private `viper.New()`); the TEST-010 module-boundary check |
| `internal/source/{cve,cpe,oval,msrc}/` | One source module per upstream: ingest source, read driver or store, DTOs and mappers, API operations. `msrc`, `oval` and `cpe` are on `storage.dir`: each writes a SQLite generation through `ingest.FileSource` (`load.go`, `sql/schema.sql`, sqlc queries in `sqlitedb/`) and reads it through `store.Reader` (`store.go`); none has a PostgreSQL schema, tables or migrations |
| `internal/{store,durable}/` | `storage.dir`: generations, `CURRENT`, the per-source file lock, and the write-fsync-rename sequence the status files share |
| `api/` | Generated `openapi.yaml` and `openapi-3.0.yaml` |
| `Dockerfile`, `deploy/` | `serve` (distroless) and `ingest` (Debian + `git`) images; `compose.yaml` (`vulnfeed-local`), `config.yaml`, `sql/roles.sql`, `e2e.sh`, `tests/` (`vulnfeed-test` full ingests) |
| `examples/` | Five bash + curl + jq client examples; `make e2e` runs them |
| `tools/<name>/go.mod` | One module per pinned tool (`tools/README.md`); never in the main `go.mod` |
| `.github/workflows/ci.yml`, `.githooks/`, `CONTRIBUTING.md` | CI, the pre-commit hook (`make git-hooks`), the branch flow |
| `.golangci.yml` | Linters, depguard module boundaries, forbidigo `viper.*` ban |
| `.claude/hooks/`, `.claude/settings.json` | Session, path, bash, port, format and pin hooks; `make hooks-test` |
| `.claude/rules/` | Path-scoped detail, loaded when you touch a matching file (below) |
| `.claude/skills/spike/`, `.claude/lsp-marketplace/` | `/spike <id>` (user-invoked only); the `vulnfeed-gopls` plugin (Local environment) |
| `docs/architecture/` | The canonical design |
| `docs/vulnerability-feed-unified-vulnerability-api-design-package.md` | Frozen review snapshot of the design |
| `docs/superpowers/` | Per change: `specs/YYYY-MM-DD-<topic>-design.md` and `plans/YYYY-MM-DD-<topic>.md` |
| `docs/archive/openspec/` | Read-only record of the OpenSpec process, retired 2026-12-04 (14 specs, 59 changes) |
| `docs/reviews/` | Dated code reviews |
| `spikes/` | Only each spike's `RESULT.md` is tracked |
| `README.md`, `LICENSE` | Public overview (quick start checked as written; no account of how it was built) and the unmodified Apache-2.0 licence |

## Path-scoped rules

These files in `.claude/rules/` load only when you read or edit a matching file. When a task touches one of these areas but you haven't opened a matching file, read the rule file first.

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
   - `09-VALIDATION-PLAN.md`: TEST-001 to TEST-021 (spikes S1 to S4 are TEST-001 to TEST-004).
   - `10-OPEN-QUESTIONS.md`: Q-001 to Q-010.
2. The package snapshot. Where it disagrees with `docs/architecture/`, `docs/architecture/` wins. The snapshot is the only place the S2 and S4 fallbacks are written down.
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

Spikes S1 to S4 are done; results are in `spikes/s<N>/RESULT.md`. Re-run one only when the owner asks (`/spike <id>`).

```sh
make check                              # lint, test, hooks-test, spec, api-breaking, sqlc-check, tidy, secret-scan. CI runs only lint, test, spec, sqlc-check, breaking-change and secret-scan, so also run test-integration and e2e yourself
make test                               # unit tests (-race)
make test-integration                   # unit + PostgreSQL tests (testcontainers, finds the Podman socket)
go test -tags integration -run '^TestName$' ./internal/source/cve/   # one test; in-session, the SessionStart hook has set DOCKER_HOST
make e2e                                # compose up, TEST-018 checks, down -v (project vulnfeed-e2e)
make full-ingest                        # full real ingest, cve then cpe (SOURCES=...), down -v (project vulnfeed-test; uses the network)
make git-hooks                          # once per clone: enable the .githooks pre-commit rules
make sqlc / sqlc-check                  # sqlc v1.31.1 (tools/sqlc): regenerate internal/source/*/sqlitedb from each sqlc.yaml / fail on a diff; sqlc-check is part of check
make api-breaking BASE=<ref>            # TEST-006: oasdiff against <ref>'s api/openapi-3.0.yaml (default master)
make hooks-test                         # table tests for .claude/hooks
make secret-scan                        # gitleaks over every commit of every ref; a finding fails it (triage rule in .gitleaksignore)
make licences                           # licence of every linked module into build/licences
make release-check / release-snapshot   # goreleaser check / local archives in dist/, nothing published
make up                                 # owner's stack (vulnfeed-local), no data. Its clean-image step force-removes every image named *vulnfeed* (rmi --force): check nothing of the owner's is running first
make sync                               # ingest $(SYNC) (default all) into the running vulnfeed-local stack; exit 3 warns, 1/2 fail
make down / make clean                  # stop vulnfeed-local (volume kept) / also delete its volume (all loaded data and roles) and bin/. Never run clean on the owner's data without asking
go tool -modfile=tools/golangci-lint/go.mod golangci-lint run          # lint, pinned
go tool -modfile=tools/golangci-lint/go.mod golangci-lint fmt <file>   # gofumpt + goimports (not gofmt); the go-fmt hook runs it on .go edits
go run ./cmd/vulnfeed spec              # regenerate api/, then commit the result
```

golangci-lint reports only one issue per line, so a finding can hide behind another on the same line.

## Hard rules

- **Never contradict an accepted ADR** (all eight are accepted). If work shows one is wrong, stop and propose a superseding ADR; it needs the owner's sign-off.
- **Pin everything.** Upstream modules stay at the CON-003 versions, each tool runs from its own `tools/<name>/go.mod` with `go tool -modfile=<that file>`, GitHub Actions are pinned by SHA and images by digest. Never use `latest`.
- **Verify every version, API name, flag and config key** against primary sources (Context7, pkg.go.dev, GitHub releases, `--help`) before writing it down. Mark anything you can't verify `UNVERIFIED`.
- **The canonical design changes only with the owner.** Each spec lists the `docs/architecture/` updates its change implies. Never edit the frozen package snapshot in `docs/`, or anything in `docs/archive/`.
- **Branches.** Start every branch from `staging`, and merge it back by pull request. `master` is protected and receives only `staging`, by pull request with a merge commit (CONTRIBUTING.md).

## Design invariants that are easy to break

**Upstream drivers in `serve`:**

- These apply to `cve`, the one module still on PostgreSQL. `msrc`, `oval` and `cpe` read their own SQLite files and link no upstream driver.
- `serve` runs as a read-only role, so it calls only `OpenDB()`, never `NewDB()` or `MigrateDB()`.
- Upstream's only exported constructor migrates, so each driver comes from the upstream's unexported `db.newDB`, through `//go:linkname` inside the module that owns it. `TestNewDBName` asserts `newDB("postgres").Name() == "postgres"`.
- A linkname binds by symbol name only: a rename upstream fails the link, but a changed signature still links. `TestLinknameSignatures` in each linking module therefore compares every linkname's types with the pinned upstream source.
- The modules also read some upstream tables directly and rely on specific upstream behaviours. Before any upstream bump, read that module's `.claude/rules/upstream-*.md`.

**Upstream globals** are set once, at `ingest` startup, never in `serve` or `spec`:

- Our own configuration uses a private `viper.New()`.
- forbidigo bans every package-level `viper.*` identifier (`^viper\.\w+$`, except `viper.New`) outside `internal/ingest/upstream.go`, whose `SetUpstreamSettings` sets them all: the viper keys, `http.DefaultTransport` and the git environment.
- `cve`'s and `oval`'s `ApplyUpstreamSettings()` set their upstream's `config.Revision`; `msrc`'s and `cpe`'s do nothing.
- Two values break things silently if changed: `http-proxy` must stay empty (the proxy goes on the default transport instead), and `threads` must be set (unset, go-cpe deadlocks).
- `TestServeLeavesUpstreamSettingsUnset` guards all of this.
- Values and reasons: `.claude/rules/core.md`.

**Upstream logs** go through log15's global root logger, which `run()` routes into our JSON logger in every subcommand (`err` becomes `error`, `logger: upstream`).

**`serve`'s PostgreSQL use is bounded.** These numbers must change together:

- Every upstream driver call goes through `LazyDriver.Do`, at most 8 at a time per store (`db.DriverCalls`). A store read never calls the driver's `Get` directly, and no `fn` passed to `Do` calls `Do`.
- Every `serve` pgx pool (the `cve` module's `LazyPool`, and the serve pool) is capped at 4 (`db.PoolConns`, via `db.PoolConfig`). `msrc`, `oval` and `cpe` read files under `storage.dir` and hold no PostgreSQL connection.
- Together that is 1 × 8 + 2 × 4 = 16 connections, under the serve role's `CONNECTION LIMIT 50` in `deploy/sql/roles.sql`.
- A serve or per-source DSN without `connect_timeout` gets 5 s (`db.ServeDSN`, `db.SourceDSN`).
- Overload (SQLSTATE class 53, or 57014 from the role's 60 s `statement_timeout`) answers 503. A request whose client left answers 499.

**Writes and status.** Only `ingest` writes, to the database and to `storage.dir` (`msrc` stores one generation per load under `<storage.dir>/msrc/msrc/`, skips a load by its `meta` (`upstream_revision` is the data commit, `upstream_version` the code pin, `schema_version` is `storeSchemaVersion`), and has no migrations; `oval` stores one generation per configured release under `<storage.dir>/oval/<family>-<release>/`, reloaded on every run and published whole (O4); an `msrc` or `oval` schema left in an older database is never read or dropped) (`storage.dir`, env `VULNFEED_STORAGE_DIR`, default `./data`; compose sets `/var/lib/vulnfeed`, a volume `ingest` mounts read-write and `serve` read-only). `ingest` takes a file lock at `<storage.dir>/<source>/.lock` for each source and records every outcome in `<storage.dir>/status/<source>.json`. `/v1/sources` reads those files and falls back to `meta.source_status` for an item without one. `stale`, `never-loaded` and `disabled` are derived when `/v1/sources` is read. `/readyz` also needs `storage.dir` to be readable; a missing directory is ready (a fresh deployment). Nothing refreshes on a timer (NFR-008).

**Module boundaries:**

- `internal/source/*` modules never import each other; no shared package (any `internal/` directory except `internal/source`) imports a module; only the modules import upstream packages (`github.com/vulsio/…`, `gorm.io/…`). `internal/archtest` (TEST-010) and depguard enforce all three.
- Shared code lives outside `internal/source`. Linkname drivers, masks, mappers and DTOs stay per module.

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
- `ingest` unpacks several GiB under `/tmp`, so it keeps a writable root. It has no hard memory limit, because an out-of-memory kill would bypass skip-and-flag (ADR-006). Instead it has Go's soft `GOMEMLIMIT` (default 8GiB). Numbers, the capability check and the roles script: `.claude/rules/deploy.md`.

## Local environment

- **Podman on macOS.** Use `podman compose` where the design says `docker compose`.
- **Testcontainers.** Ryuk fails on rootless Podman. The SessionStart hook exports `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true` for the session's shell. Outside Claude Code, run:
  ```sh
  export DOCKER_HOST="unix://$(podman machine inspect "$(podman machine list --format '{{.Name}}' | head -n1 | tr -d '*')" --format '{{.ConnectionInfo.PodmanSocket.Path}}')" TESTCONTAINERS_RYUK_DISABLED=true
  ```
- **Other projects' containers.** Never stop them.
- **Ports.** Check that 5432 and 8080 are free first: `lsof -nP -iTCP:<port> -sTCP:LISTEN`.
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
