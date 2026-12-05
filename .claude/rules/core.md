---
paths:
  - "cmd/**"
  - "internal/api/**"
  - "internal/archtest/**"
  - "internal/buildinfo/**"
  - "internal/cache/**"
  - "internal/config/**"
  - "internal/cveid/**"
  - "internal/db/**"
  - "internal/ingest/**"
  - "internal/linkcheck/**"
  - "internal/status/**"
  - "internal/store/**"
  - "internal/durable/**"
---

# The binary and the shared packages

Loaded when you touch `cmd/` or a shared package under `internal/` (every directory except `internal/source`). The always-on invariants are in CLAUDE.md.

## Layout

- **`cmd/vulnfeed/`**: the binary, with four subcommands.
  - `serve`, `ingest` and `spec`.
  - `version` prints one JSON line from build info: the version Go stamps from VCS, the revision and the four upstreams (`version.go`, `add-goreleaser` D3).
  - `modules.go` wires the source modules into `internal/api` and `internal/ingest`: `newSources`, and the `sourceModules` table with each module's `Mount` for `serve` and its `Register` for `spec`.
  - `serve` mounts the modules in order and closes them in reverse. Its `/readyz` pings the pool, then stats `storage.dir` (a missing directory is ready, any other error is not), then runs each mount's non-nil `Ready` (`newReadiness`). It sets fixed idle, write and header limits; on a shutdown overrun or a second signal, it closes the connections and exits 0 (`serve.go`).
  - `upstreamlog.go` routes upstream log15 lines into the JSON logger.
  - `main.go` sets `//go:debug tarinsecurepath=0` and `zipinsecurepath=0`, so an archive entry with a non-local name fails its item (`TestDefaultGODEBUG`; `harden-ingest-fetch`).
- **`internal/api/`**: the Huma API builder.
  - `Page[T]`, `Paginate` and the page queries (`page.go`).
  - The shared read-error mapping `ReadError`/`Unavailable` (`readerror.go`; 499 for a request whose client left).
  - `Mount` (`mount.go`): a module's operations, its `Close` and an optional `Ready` check that `/readyz` runs.
  - `CheckHost` (`host.go`), the Host check.
- **`internal/config/`**: configuration, including `server.allowed_hosts` and `storage.dir` (env `VULNFEED_STORAGE_DIR`, default `./data`, never empty). Amazon Linux `1` is refused at load.
- **`internal/store/`** and **`internal/durable/`**: `storage.dir`. Neither imports a module or an upstream package.
  - `store` owns the layout `<storage.dir>/<source>/<item>/` with its `CURRENT` file and generation files, and `TryLock`, the exclusive file lock `<storage.dir>/<source>/.lock` that serializes ingest runs of a source (a crash releases it). `Readable(ctx, root, source, item, schema)` reads the item's `CURRENT` and the generation's `meta` row (read-only, immutable); it returns `ErrNotPublished` for an item with no `CURRENT` and a `*SchemaError` for another schema version. A publish syncs the item directory after the rename and again after `CURRENT`, and build connections enforce foreign keys. Item directories are 0755 and `CURRENT` 0644, like the generation files, because `serve` may run as another user.
  - `Batcher` (`batch.go`) spreads a build's inserts over transactions of `DefaultBatch` (5,000) rows (`msrc`, `oval` and `cpe` loads; each module keeps its own `insertBatch` variable, initialised from it, as a test seam). `Compress`/`Decompress` (`compress.go`) share one zstd encoder with concurrency 1 (one retained state of about 18 MB rather than one per GOMAXPROCS), since loads compress records one at a time.
  - `ReadOutcome` (`readerr.go`) is the read-error mapping the three file modules share: nil is published, `ErrNotPublished` reads as empty or not found, an ended request context keeps its error (499), and anything else is logged once and wrapped in the module's `ErrUnavailable` (503).
  - `durable` is the write-through-a-temporary-name, fsync and rename sequence that `store` (`CURRENT`) and `status` (status files) share.
- **`internal/archtest/`**: the module-boundary check (TEST-010).
- **Shared module code** (`lift-shared-module-code`). None of these imports an upstream package or a module.
  - `internal/buildinfo`: the upstream version from build info (`ModuleVersion`).
  - `internal/cache`: the stamp-scoped list cache `Lists` used by `cve` and `cpe`. A `Stamp` is `At` and `Seq` (`cve`'s fetch time, through its `StampFunc` and `Get`) or `Gen` (`cpe`'s generation tuple, which the caller passes to `GetAt`); a replaced stamp never resets it. A module may set `Config.Older` (`cve` and `cpe`: the shared `OlderByOrder` over `Stamp.Order`, each feed's `store.Handle.Installed`): an unseen stamp it places behind the cache's, or cannot order, is built for its caller alone, never kept, and never resets the cache, so the cache only moves forward. `GetAt` also returns the stamp its value was built under, which can be newer than the caller's: a caller that combines the value with its own reads (`cpe`'s `Search`) compares the two and computes uncached on a mismatch, so one response never mixes generations.
  - `internal/cveid`: the CVE ID form and numeric order (`Pattern`, `Valid`, `Compare`, `Sort`).
  - `internal/linkcheck`: test helpers. `Signatures` holds each `//go:linkname` declaration to the pinned upstream function's parameter and result types; `ModuleDir` is a module's directory in the module cache (`strengthen-test-suite` D1).
- **`internal/ingest/`**: ingest runs.
  - `Source`/`Item`, and selection: a source with no configured item has nothing to ingest.
  - A per-source file lock at `<storage.dir>/<source>/.lock` (`store.TryLock`), taken before anything else, so a fresh `storage.dir` is created by the first run. A held lock cannot be lost mid-run. A `storage.dir` that cannot be created or locked stops the source, counted in `Result.Stopped`, and `ingest all` goes on.
  - `Source` is either an `ingest.DBSource` (loads into PostgreSQL: `Schema`, `Load`) or an `ingest.FileSource` (loads into a SQLite file under `storage.dir`: `StoreItem`, `LoadFile`). `cve` is the one `DBSource`; `msrc`, `oval` and `cpe` are `FileSource`s.
  - Every outcome is recorded in `<storage.dir>/status/<source>.json` (`status.Files`), whichever kind the source is.
  - Skip-and-flag: a panic in `Load` is the item's failure, and an unrecordable outcome fails only its item.
  - Redaction (`newRedactors`): logs keep the database location, but the stored `lastError` drops it.
  - The optional `LoadedVersioner` hook, through which a source records the data revision it loaded instead of its library version (`msrc`). `ErrUnchanged` from `LoadFile` is a skipped load that still records success. A failure keeps the stored version for every source (`harden-ingest-runs`).
  - `upstream.go` (see below).
  - `ingesttest/` is the fake source.
- **`internal/status/`**: the status records, state derivation and `GET /v1/sources`.
  - Records live in `<storage.dir>/status/<source>.json` (`status.Files`) and, for items an earlier run recorded before the move, in `meta.source_status`. `status.Merge` combines them and a file record wins for its key. `cmd/vulnfeed/modules.go` `mergedStatus` reads the files first, then the table.
  - A missing status table or schema, or a missing status directory, reads as no records, so a fresh deployment gets 200. Any other read error, a corrupt status file included, is logged and answered 503.
  - `Item.Published` is set for each item of a `FileSource` (`statusEndpoint`, `publishedCheck` over `store.Readable`). A status record on an item whose data is not readable reads `unavailable`:
    - nothing published: `lastError` is `the data now lives in storage.dir; run vulnfeed ingest <source>` for a `meta.source_status` record or a file record without an error;
    - a file record with an error (`Record.InFile`) always keeps its own `lastError`, over every text below; an unreadable-data cause is still logged;
    - another schema version: the `SchemaError` text, through `status.PublicError`;
    - any other read error: the fixed `the published data cannot be read; see the serve log`, with the cause logged.
  - Status files are 0644 in a 0755 directory, so a `serve` running as another user reads them.
- **`internal/db/`**: database access.
  - Per-source `search_path` DSNs and the serve DSN (`SourceDSN`/`ServeDSN`), both with a default `connect_timeout`.
  - `Prepare` (schemas, grants and the status table), run by `ingest` and serialized by a transaction advisory lock on `PrepareLockKeys`.
  - Password-free `Describe`.
  - The shared PostgreSQL error checks `IsUndefinedTable`/`IsUnreachable`/`IsOverloaded` (`pgerr.go`).
  - The lazy handles every source store uses (`lazy.go`), with `ReadFailure` and `OpenCause`:
    - `LazyDriver[D]`, opened through singleflight, with every read through `Do`, at most `DriverCalls` at a time;
    - `LazyPool`, capped by `PoolConfig` at `PoolConns`.
    - Together `serve` holds at most 1 x `DriverCalls` + 2 x `PoolConns` = 1 x 8 + 2 x 4 = 16 connections (the `cve` driver and pool, and serve's own pool), under the serve role's `CONNECTION LIMIT 50` (unchanged). `msrc`, `oval` and `cpe` hold none.
    - `SourceSchemas` lists the schemas of the source still on PostgreSQL (`cve`); `Prepare` creates it and `meta`, never `msrc`, `oval` or `cpe`, and leaves an existing `msrc`, `oval` or `cpe` schema alone (`TestPrepareLeavesMsrcSchemaAlone`, `TestPrepareLeavesOvalSchemaAlone`, `TestPrepareLeavesCpeSchemaAlone`).
  - `dbtest/`: the testcontainers harness, with `SampleServeConnections` for connection bounds, and `Forwarder` (`StartForwarder`, `ViaForwarder`, `Cut`, `Restore`; `forwarder.go`), a TCP relay that takes the database away and back on the same port.

## Upstream globals: what `SetUpstreamSettings` sets

`internal/ingest/upstream.go` is the one file allowed package-level `viper.*`. It runs once, at `ingest` startup.

- **Viper keys the libraries read**, with their values:
  - `batch-size` 25: one global value for all sources (S4 decision D2).
  - `threads`: the CPU count. Left unset, go-cpe ingest deadlocks silently.
  - `wait` 0; `full`, `without-jvncert` and `no-details` all false.
  - `log-json` **true**: false draws upstream progress bars on stderr.
  - `http-proxy` **empty**: every upstream fetch path then uses `http.DefaultTransport`, which carries `ingest.http_proxy` instead. With the key set, goval and go-cve's JVN cert fetch would build bare transports with no limits (`harden-ingest-fetch` D2, owner decision O1 b).
- **`http.DefaultTransport`**: a clone of Go's own, with a 2-minute idle deadline on every connection, a 60 s response-header timeout, and `ingest.http_proxy` as its `Proxy` (`ProxyFromEnvironment` when empty). It must stay an `*http.Transport`, because go-cve's GHCR proxy branch and the MSRC fetcher type-assert it (`harden-ingest-fetch` D1, D3).
- **The ingest image's git environment**, set with `os.Setenv` so the `git` that upstream's GHCR fetchers run has it on a host too (`harden-ingest-fetch` D5):
  - `GIT_CONFIG_NOSYSTEM`, `GIT_CONFIG_GLOBAL` and `GIT_ATTR_NOSYSTEM`;
  - `GIT_CONFIG_COUNT`, forcing `core.fsmonitor=false` and `core.hooksPath=/dev/null`.
- **Each upstream's `config.Revision`**, taken from build info (S1 decision D2). It is not a viper key, so each source module sets its own through `ingest.Source.ApplyUpstreamSettings()`. `cmd/vulnfeed/ingest.go` calls it once per planned source, right after `SetUpstreamSettings` (`add-cve-module` design D2). `cve` and `oval` set it in their `version.go`; `msrc` and `cpe` implement a no-op (go-cpe reads `config.Revision` only in its `db` package and `version` command, neither of which `cpe` uses).
- **`debug-sql`** is not a viper key. It is `OpenDB`'s `debugSQL` argument, and modules always pass false, because gorm would print plain text (`spikes/s4/RESULT.md`; `add-ingest-framework` design D7, D14).

`TestServeLeavesUpstreamSettingsUnset` checks that `serve` and `spec` change none of these: the viper keys, `config.Revision`, the default transport and the git variables.
