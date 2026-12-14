---
paths:
  - "server/cmd/**"
  - "server/internal/api/**"
  - "server/internal/archtest/**"
  - "server/internal/buildinfo/**"
  - "server/internal/cache/**"
  - "server/internal/config/**"
  - "server/internal/cveid/**"
  - "server/internal/ingest/**"
  - "server/internal/linkcheck/**"
  - "server/internal/status/**"
  - "server/internal/store/**"
  - "server/internal/durable/**"
---

# The binary and the shared packages

Loaded when you touch `cmd/` or a shared package under `internal/` (every directory except `internal/source`). The always-on invariants are in CLAUDE.md.

## Layout

- **`cmd/vulnfeed/`**: the binary, with four subcommands.
  - `serve`, `ingest` and `spec`.
  - `version` prints one JSON line from build info: the version Go stamps from VCS, the revision and the four upstreams (`version.go`, `add-goreleaser` D3).
  - `modules.go` wires the source modules into `internal/api` and `internal/ingest`: `newSources`, and the `sourceModules` table with each module's `Mount` for `serve` and its `Register` for `spec`.
  - `serve` opens no database (`newServeHandler(cfg, logger)`). It mounts the modules in order and closes them in reverse. Its `/readyz` stats `storage.dir` (a missing directory is ready, any other error is not), then runs each mount's non-nil `Ready`, which checks that every enabled item's published generation is readable in this build's schema (`newReadiness`). A mount error is the usage error `source module <name>: <err>`. It sets fixed idle, write and header limits; on a shutdown overrun or a second signal, it closes the connections and exits 0 (`serve.go`).
  - `upstreamlog.go` routes upstream log15 lines into the JSON logger.
  - `main.go` sets `//go:debug tarinsecurepath=0` and `zipinsecurepath=0`, so an archive entry with a non-local name fails its item (`TestDefaultGODEBUG`; `harden-ingest-fetch`).
- **`internal/api/`**: the Huma API builder.
  - `Page[T]`, `Paginate` and the page queries (`page.go`).
  - The shared read-error mapping `ReadError`/`Unavailable` (`readerror.go`; 499 for a request whose client left).
  - `Mount` (`mount.go`): a module's operations, its `Close` and an optional `Ready` check that `/readyz` runs.
  - `CheckHost` (`host.go`), the Host check.
- **`internal/config/`**: configuration, including `server.allowed_hosts` and `storage.dir` (env `VULNFEED_STORAGE_DIR`, default `./data`, never empty). Amazon Linux `1` is refused at load. So are PostgreSQL settings (`refuseDatabase`, owner decision D1): any `database.*` key or a bare `database` key in the file, and any non-empty `VULNFEED_DATABASE_INGEST_DSN`, `VULNFEED_DATABASE_SERVE_DSN` or `VULNFEED_DATABASE_SERVE_ROLE`. The error names the first key in sorted order, never its value: `<key>: PostgreSQL is no longer used; vulnfeed keeps all data in storage.dir. Remove the database settings and run vulnfeed ingest for each source`. An empty variable counts as unset, as for every `VULNFEED_*` variable.
- **`internal/store/`** and **`internal/durable/`**: `storage.dir`. Neither imports a module or an upstream package.
  - `driver.go` registers the one SQLite driver, `modernc.org/sqlite` v1.63.0 (SQLite 3.54.1, pure Go, so `CGO_ENABLED=0` builds), as `store.Driver` (`sqlite`). `fileURI` always builds `file:` URIs, which the driver hands to SQLite whole, so `mode=ro&immutable=1` applies (a plain path would have its query dropped and open read-write; `TestReadOnlyOpenRefusesWrites`). `_pragma` values run as given.
  - `store` owns the layout `<storage.dir>/<source>/<item>/` with its `CURRENT` file and generation files, and `TryLock`, the exclusive file lock `<storage.dir>/<source>/.lock` that serializes ingest runs of a source (a crash releases it). `Readable(ctx, root, source, item, schema)` reads the item's `CURRENT` and the generation's `meta` row (read-only, immutable); it returns `ErrNotPublished` for an item with no `CURRENT` and a `*SchemaError` for another schema version. A publish syncs the item directory after the rename and again after `CURRENT`, and build connections enforce foreign keys. Item directories are 0755 and `CURRENT` 0644, like the generation files, because `serve` may run as another user.
  - `Reader` (`reader.go`) follows one item's `CURRENT`: each opened generation gets a pool of `readConns` (4) connections, all connected up front so a generation unlinked by a later publish stays readable, and closes when its last `Handle` is released. `Handle.Installed` numbers the generations in the order the Reader installed them, for the list caches.
  - `Batcher` (`batch.go`) spreads a build's inserts over transactions of `DefaultBatch` (5,000) rows (every module's load; each module keeps its own `insertBatch` variable, initialised from it, as a test seam). `Compress`/`Decompress` (`compress.go`) share one zstd encoder with concurrency 1 (one retained state of about 18 MB rather than one per GOMAXPROCS), since loads compress records one at a time.
  - `ReadOutcome` (`readerr.go`) is the read-error mapping the four modules share: nil is published, `ErrNotPublished` reads as empty or not found, an ended request context keeps its error (499), and anything else is logged once and wrapped in the module's `ErrUnavailable` (503).
  - `durable` is the write-through-a-temporary-name, fsync and rename sequence that `store` (`CURRENT`) and `status` (status files) share.
- **`internal/archtest/`**: the module-boundary check (TEST-010).
- **Shared module code** (`lift-shared-module-code`). None of these imports an upstream package or a module.
  - `internal/buildinfo`: the upstream version from build info (`ModuleVersion`).
  - `internal/cache`: the stamp-scoped list cache `Lists` used by `cve` and `cpe`. Both stamp with `Gen`, the view's generation tuple, which the caller passes to `GetAt`; a replaced stamp never resets it. (`At`, `Seq`, `StampFunc` and `Get`, the PostgreSQL-era fetch-time stamp, remain but no module uses them.) Both set `Config.Older` to the shared `OlderByOrder` over `Stamp.Order`, each feed's `store.Handle.Installed`: an unseen stamp it places behind the cache's, or cannot order, is built for its caller alone, never kept, and never resets the cache, so the cache only moves forward. `GetAt` also returns the stamp its value was built under, which can be newer than the caller's: a caller that combines the value with its own reads (`cpe`'s `Search`) compares the two and computes uncached on a mismatch, so one response never mixes generations.
  - `internal/cveid`: the CVE ID form and numeric order (`Pattern`, `Valid`, `Compare`, `Sort`).
  - `internal/linkcheck`: one test helper, `ModuleDir`, a module's directory in the module cache, where the hash tests read pinned upstream source (`strengthen-test-suite` D1). `Signatures` went with the last linkname (phase 4).
- **`internal/ingest/`**: ingest runs.
  - `Source`/`Item`, and selection: a source with no configured item has nothing to ingest.
  - A per-source file lock at `<storage.dir>/<source>/.lock` (`store.TryLock`), taken before anything else, so a fresh `storage.dir` is created by the first run. A held lock cannot be lost mid-run. A `storage.dir` that cannot be created or locked stops the source, counted in `Result.Stopped`, and `ingest all` goes on.
  - Every source is an `ingest.FileSource` (loads into a SQLite generation under `storage.dir`: `StoreItem`, `SchemaVersion`, `LoadFile`). `CheckSources` refuses any other (`source "<name>" is not a file source; …`), and `Run` stops one, counted in `Result.Stopped`.
  - Every outcome is recorded in `<storage.dir>/status/<source>.json` (`status.Files`).
  - Skip-and-flag: a panic in `LoadFile` is the item's failure, and an unrecordable outcome fails only its item.
  - Redaction (`newRedactors(httpProxy)`): logs drop credentials (URL userinfo, `password=` values, the proxy's by value) but keep hosts and paths; the stored `lastError` also drops every host, port, database and role shape in `location`. Those patterns stay without PostgreSQL, since upstream and Go's net errors still carry them.
  - The optional `LoadedVersioner` hook, through which a source records the data revision it loaded instead of its library version (`msrc`). `ErrUnchanged` from `LoadFile` is a skipped load that still records success. A failure keeps the stored version for every source (`harden-ingest-runs`).
  - `upstream.go` (see below).
  - `ingesttest/` is the fake source.
- **`internal/status/`**: the status records, state derivation and `GET /v1/sources`.
  - Records live only in `<storage.dir>/status/<source>.json` (`status.Files`); `cmd/vulnfeed/modules.go` `statusEndpoint` reads them. The `meta.source_status` fallback, `status.Merge`, `mergedStatus` and `Record.InFile` went with PostgreSQL (phase 4).
  - A missing status directory reads as no records, so a fresh deployment gets 200. Any other read error, a corrupt status file included, is logged and answered 503 (`source status is unavailable: the status files in storage.dir cannot be read`; with no `List`, as under `spec`, `… storage.dir is not configured`).
  - `Item.Published` is set for every item (`statusEndpoint`, `publishedCheck` over `store.Readable`). A status record on an item whose data is not readable reads `unavailable`:
    - a record with an error always keeps its own `lastError`, over every text below; an unreadable-data cause is still logged;
    - nothing published: `lastError` is `the data now lives in storage.dir; run vulnfeed ingest <source>` (a success recorded before the source moved to files, or a generation removed by hand);
    - another schema version: the `SchemaError` text, through `status.PublicError`;
    - any other read error: the fixed `the published data cannot be read; see the serve log`, with the cause logged.
  - Status files are 0644 in a 0755 directory, so a `serve` running as another user reads them.

## Upstream globals: what `SetUpstreamSettings` sets

`internal/ingest/upstream.go` is the one file allowed package-level `viper.*`. It runs once, at `ingest` startup.

- **Viper keys the libraries read**, with their values:
  - `batch-size` 25: one global value for all sources (owner, 2026-11-24; `06-ARCHITECTURE.md`, upstream globals).
  - `threads`: the CPU count. Left unset, go-cpe ingest deadlocks silently.
  - `wait` 0; `full`, `without-jvncert` and `no-details` all false.
  - `log-json` **true**: false draws upstream progress bars on stderr.
  - `http-proxy` **empty**: every upstream fetch path then uses `http.DefaultTransport`, which carries `ingest.http_proxy` instead. With the key set, goval and go-cve's JVN cert fetch would build bare transports with no limits (`harden-ingest-fetch` D2, owner decision O1 b).
- **`http.DefaultTransport`**: a clone of Go's own, with a 2-minute idle deadline on every connection, a 60 s response-header timeout, and `ingest.http_proxy` as its `Proxy` (`ProxyFromEnvironment` when empty). It must stay an `*http.Transport`, because go-cve's GHCR proxy branch and the MSRC fetcher type-assert it (`harden-ingest-fetch` D1, D3).
- **The ingest image's git environment**, set with `os.Setenv` so the `git` that upstream's GHCR fetchers run has it on a host too (`harden-ingest-fetch` D5):
  - `GIT_CONFIG_NOSYSTEM`, `GIT_CONFIG_GLOBAL` and `GIT_ATTR_NOSYSTEM`;
  - `GIT_CONFIG_COUNT`, forcing `core.fsmonitor=false` and `core.hooksPath=/dev/null`.
- **Each upstream's `config.Revision`**, taken from build info (owner, 2026-11-24; `06-ARCHITECTURE.md`, upstream globals). It is not a viper key, so each source module sets its own through `ingest.Source.ApplyUpstreamSettings()`. `cmd/vulnfeed/ingest.go` calls it once per planned source, right after `SetUpstreamSettings` (`add-cve-module` design D2). Only `oval` sets it, in its `version.go` (goval's fetchers send it in the User-Agent); `cve`, `cpe` and `msrc` implement a no-op (go-cve and go-cpe read `config.Revision` only in their `db` packages and `version` commands, none of which is linked).

`TestServeLeavesUpstreamSettingsUnset` checks that `serve` and `spec` change none of these: the viper keys, `config.Revision`, the default transport and the git variables.
