# Owned SQLite storage: implementation plan, phases 0 and 1

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:**
- Phase 0: lay the owned-file storage framework (the data directory, generations, file lock, status files and readers).
- Phase 1: move `msrc` onto it, with the API unchanged.

**Architecture:**
- **`internal/store`** is a new shared package. It owns one SQLite file per ingest item, as immutable generations under `<storage.dir>/<source>/<item>/`, with a `CURRENT` pointer.
  - `ingest` builds a generation, then publishes it.
  - `serve` reads through reference-counted handles that reopen when `CURRENT` changes.
- **`ingest.Run`** moves its lock and status to files for every source. Sources still on PostgreSQL keep loading through their DSN until their own phase.
- **`msrc`** becomes the first `ingest.FileSource`, with sqlc-generated queries.

**Tech stack:**
- Go 1.27.4 with `CGO_ENABLED=0`.
- SQLite through `github.com/glebarez/go-sqlite` v1.21.2 (driver name `sqlite`, SQLite 3.41.2).
- sqlc v1.31.1.
- `github.com/klauspost/compress/zstd` v1.20.4.
- `golang.org/x/sys` v0.50.0 for file locks.
- Huma v2 and testcontainers, as today.

**Spec:** `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md`. The spike evidence is in `spikes/s5-storage/RESULT.md`.

**Scope of this plan:** spec phases 0 and 1 only. Phases 2 (`oval`), 3 (`cpe`) and 4 (`cve`, PostgreSQL removed) each get their own plan when the phase before them lands, since each reuses what this one builds. Commits name the topic: `owned-sqlite-storage: <what>`. Never push, tag or open a pull request; the owner does.

## Global constraints

- **Driver:** register SQLite only through a blank import of `github.com/glebarez/go-sqlite`, driver name `"sqlite"`. Never import `modernc.org/sqlite` before phase 4 (spec §7; it panics with "Register called twice").
- **Builds:** `CGO_ENABLED=0` for every build, and `GOOS=darwin go build ./...` and `GOOS=windows go build ./...` must compile. Linux is the only tested runtime (spec §4).
- **Tables:** every SQLite table is `STRICT`, and `WITHOUT ROWID` where the key is natural (spec §2).
- **Opening:**
  - Build connection: `file:<path>?_pragma=journal_mode(OFF)&_pragma=synchronous(OFF)`, `SetMaxOpenConns(1)`, then `ANALYZE` before publish.
  - Read connection: `file:<path>?mode=ro&immutable=1`, `SetMaxOpenConns(4)` and `SetMaxIdleConns(4)`.
- **Generations:**
  - Name: `<UTC yyyymmddThhmmssZ>-<8 lower-case hex>.sqlite`. Temp name: `.<generation>.sqlite.tmp`.
  - `CURRENT` holds one line: the generation file name.
  - A publish keeps the current and the previous generation and deletes older ones. A failed delete is logged and retried on the next publish, never fatal.
- **Durability order:** close the build, `fsync` the file, rename it into place, write `CURRENT.tmp`, `fsync` it, rename it to `CURRENT`, then `fsync` the item directory.
- **Shared-package rule:** `internal/store` and `internal/status` import no `internal/source/*`, no `github.com/vulsio/…` and no `gorm.io/…` (depguard `shared`, TEST-010).
- **OpenAPI:** `make spec` leaves `api/` unchanged in both phases (O3). `make api-breaking` stays green.
- **Settings:** `storage.dir` (env `VULNFEED_STORAGE_DIR`), default `./data`; compose sets `/var/lib/vulnfeed`. `database.*` keys stay in these phases.
- **Images and compose:** both images run as UID 65532. The named volume `vfdata` is mounted read-write in `ingest` and read-only (`:ro`) in `serve`.
- **Moved-source message:** a status record on a source whose data is not published reports `unavailable`, with `lastError` exactly `the data now lives in storage.dir; run vulnfeed ingest <source>` (spec §5, "My call").
- **Records:**
  - zstd uses the default encoder level, with no dictionary.
  - The MSRC tables hold the record as `store.Compress(json.Marshal(v))` and `superseded_by` as a JSON array in upstream order.
- **Before each commit:** `make lint test` must pass. Before a phase's last commit, `make check test-integration e2e` must pass.

## Review focus

These are the inputs most likely to bite a user that no feature test would naturally cover. Each is pinned by a test in the task named:

1. **A fresh deployment:** `storage.dir` missing, or present but not writable by UID 65532. `ingest` fails the run with an error naming the directory. `serve` answers `/v1/sources` 200 and `/readyz` 200, and MSRC lookups answer 404 (Tasks 2, 7, 12).
2. **A killed build** leaves a `.…sqlite.tmp` file. The next publish of that item deletes it, and `CURRENT` never names a temp file (Task 2).
3. **`CURRENT` names a missing or corrupt generation** (deleted by hand). That item's reads answer 503 and `serve` keeps running. The next `ingest` publishes again and reads recover (Tasks 3, 11).
4. **Two publishes in quick succession** while a reader resolves `CURRENT`. The reader reopens or retries once; no read fails and none mixes generations (Task 3).
5. **A corrupt or hand-edited status file.** `/v1/sources` answers 503 and logs the cause. `ingest` replaces the file on its next record and never panics (Task 4).

---

## Phase 0: framework

### Task 1: `internal/store` layout, generations and the file lock

**Files:**
- Create: `internal/store/doc.go`, `internal/store/layout.go`, `internal/store/lock_unix.go`, `internal/store/lock_windows.go`, `internal/store/driver.go`
- Test: `internal/store/layout_test.go`, `internal/store/lock_test.go`
- Modify: `internal/archtest/boundaries_test.go` (add `"internal/store"` to `TestSharedPackagesDerived`'s expected list), `go.mod` (`golang.org/x/sys` and `github.com/glebarez/go-sqlite` become direct)

**Interfaces:**
- Produces:
  - `const Driver = "sqlite"`.
  - `func ItemDir(root, source, item string) string`, which returns `filepath.Join(root, source, item)`.
  - `func newGeneration(now time.Time, rnd io.Reader) (string, error)`.
  - `type Lock struct{ /* *os.File */ }` with `func TryLock(root, source string) (l *Lock, ok bool, err error)` and `func (l *Lock) Unlock() error`. `TryLock` creates `<root>/<source>/.lock` (MkdirAll, 0o755) and takes a non-blocking exclusive lock: `unix.Flock(fd, LOCK_EX|LOCK_NB)`, or `windows.LockFileEx` with `LOCKFILE_EXCLUSIVE_LOCK|LOCKFILE_FAIL_IMMEDIATELY`. If the lock is held elsewhere it returns `ok=false, err=nil`.

- [ ] **Step 1: Write the failing tests**

```go
func TestNewGeneration(t *testing.T) {
	g, _ := newGeneration(time.Date(2026, 12, 4, 15, 4, 5, 0, time.UTC), bytes.NewReader([]byte{0xde, 0xad, 0xbe, 0xef}))
	if g != "20261204T150405Z-deadbeef.sqlite" { t.Errorf("newGeneration = %q", g) }
}
func TestTryLockExcludesSecondHolder(t *testing.T) {
	root := t.TempDir()
	l1, ok, err := TryLock(root, "msrc") // ok == true, err == nil
	_, ok2, err2 := TryLock(root, "msrc") // ok2 == false, err2 == nil
	_ = l1.Unlock()
	l3, ok3, _ := TryLock(root, "msrc")   // ok3 == true after Unlock
}
func TestTryLockUnwritableRoot(t *testing.T) // root is a read-only dir (chmod 0o555): err != nil and its text contains root
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/store/`. Expected: FAIL (the package or its functions are undefined).

- [ ] **Step 3: Implement `layout.go`, the two `lock_*.go` files (build tags `!windows` and `windows`) and `driver.go`**

`driver.go` holds the blank import and `Driver`.

- [ ] **Step 4: Run the checks**

Run `go test ./internal/store/ ./internal/archtest/ && GOOS=windows go build ./internal/store/ && GOOS=darwin go build ./internal/store/`. Expected: PASS, and both builds succeed.

- [ ] **Step 5: Commit** `owned-sqlite-storage: add store layout, generations and file lock`

### Task 2: `store.Build`: build, publish, discard, current, GC, zstd

**Files:**
- Create: `internal/store/build.go`, `internal/store/meta.go`, `internal/store/compress.go`
- Test: `internal/store/build_test.go`, `internal/store/compress_test.go`

**Interfaces:**
- Consumes: Task 1's `ItemDir`, `newGeneration` and `Driver`.
- Produces:
  - `type Meta struct { Module, Item string; SchemaVersion int; CodeVersion, UpstreamVersion, UpstreamRevision, Generation string; LoadedAt time.Time; Records int64 }`.
  - `var ErrNotPublished = errors.New("not published")`.
  - `type Build struct { DB *sql.DB; Generation string /* unexported: root, source, item, tmpPath */ }`.
  - `func NewBuild(ctx context.Context, root, source, item string) (*Build, error)`. It creates the item directory, deletes leftover `.*.sqlite.tmp` files there, and opens the temp file with the build pragmas.
  - `func (b *Build) Publish(ctx context.Context, m Meta) error`. It sets `m.Generation` from `b.Generation`, creates and fills `meta`, runs `ANALYZE`, closes, and follows the durability order, then runs GC.
  - `func (b *Build) Discard() error`, which closes and removes the temp file.
  - `func (b *Build) Root() string`, the `root` passed to `NewBuild`, used by a source's skip rule (Task 10).
  - `func Current(ctx context.Context, root, source, item string) (Meta, error)`, which reads `CURRENT`'s generation `meta` read-only, or returns `ErrNotPublished` when there is no `CURRENT`.
  - `func Published(root, source, item string) (bool, error)`.
  - `func Compress(b []byte) []byte` and `func Decompress(b []byte) ([]byte, error)`, on a package-level encoder and decoder (`EncodeAll`/`DecodeAll` are safe for concurrent use).
  - `meta` DDL, a constant in `meta.go`:

    ```sql
    CREATE TABLE meta (
      singleton         INTEGER PRIMARY KEY CHECK (singleton = 1),
      module            TEXT NOT NULL CHECK (module IN ('cve','cpe','oval','msrc')),
      item              TEXT NOT NULL,
      schema_version    INTEGER NOT NULL,
      code_version      TEXT NOT NULL,
      upstream_version  TEXT NOT NULL,
      upstream_revision TEXT NOT NULL,
      generation        TEXT NOT NULL,
      loaded_at         TEXT NOT NULL,   -- RFC 3339, UTC
      records           INTEGER NOT NULL
    ) STRICT;
    ```

- [ ] **Step 1: Write the failing tests**

```go
func TestPublishNamesGeneration(t *testing.T)      // after Publish: CURRENT's line == b.Generation; Current() returns Meta{Module:"msrc", Item:"msrc", SchemaVersion:1, Generation:b.Generation, Records:3, ...}
func TestDiscardKeepsCurrent(t *testing.T)         // publish g1; NewBuild + Discard: CURRENT still g1, no *.tmp left
func TestCurrentBeforePublish(t *testing.T)        // errors.Is(err, ErrNotPublished)
func TestGCKeepsCurrentAndPrevious(t *testing.T)   // publish g1, g2, g3: dir holds exactly g2, g3 and CURRENT (plus no .tmp)
func TestNewBuildRemovesStaleTemp(t *testing.T)    // Review focus 2: a planted ".x.sqlite.tmp" is gone after NewBuild; CURRENT never names a .tmp
func TestPublishRejectsUnknownModule(t *testing.T) // Meta{Module:"nvd"}: Publish returns an error (the CHECK), CURRENT unchanged
func TestNewBuildUnwritableRoot(t *testing.T)      // Review focus 1: error text contains root
func TestCompressRoundTrip(t *testing.T)           // Decompress(Compress(x)) == x for x = 64 KiB of JSON; Decompress([]byte("junk")) returns an error
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/store/`. Expected: FAIL.

- [ ] **Step 3: Implement `build.go`, `meta.go` and `compress.go`**

GC lists `*.sqlite` in the item directory, keeps the name in `CURRENT` and the newest other generation by name, and removes the rest. A remove error never fails `Publish`. It is reported through `Build.Warn func(msg string, args ...any)`, a field that may be nil, and the file is left for the next publish.

- [ ] **Step 4: Run the tests**

Run `go test -race ./internal/store/`. Expected: PASS.

- [ ] **Step 5: Commit** `owned-sqlite-storage: build and publish item generations`

### Task 3: `store.Reader`: acquire, reopen, release, schema check

**Files:**
- Create: `internal/store/reader.go`
- Test: `internal/store/reader_test.go`

**Interfaces:**
- Consumes: Tasks 1 and 2.
- Produces:
  - `type SchemaError struct{ Item string; Have, Want int }`, whose `Error()` is `"<item>: data schema version <Have>, this vulnfeed reads <Want>: run vulnfeed ingest"`.
  - `type Reader[Q any] struct{ /* … */ }`.
  - `func NewReader[Q any](root, source, item string, schema int, prepare func(context.Context, *sql.DB) (Q, error)) *Reader[Q]`.
  - `func (r *Reader[Q]) Acquire(ctx context.Context) (*Handle[Q], error)`:
    1. It reads `CURRENT`. When the name is the open generation's, it returns that handle with its reference count raised.
    2. Otherwise it opens the named generation read-only, reads `meta`, and checks `SchemaVersion == schema`, returning `*SchemaError` if not.
    3. It runs `prepare`, swaps the open generation, and marks the old one closed when its count reaches zero.
    4. If `CURRENT` is missing, it returns `ErrNotPublished`.
    5. If opening the named file fails with not-exist, it re-reads `CURRENT` once and retries, then returns the error.
  - `func (r *Reader[Q]) Check(ctx context.Context) error`: nil when not published; `*SchemaError` or an open error otherwise. Used by `/readyz`.
  - `func (r *Reader[Q]) Close() error`.
  - `type Handle[Q any] struct{ Q Q; Meta Meta }` with `func (h *Handle[Q]) Release()`.

- [ ] **Step 1: Write the failing tests** (each builds a fixture with `NewBuild`, a one-column table `t(v TEXT)`, and `Publish`)

```go
func TestAcquireBeforePublish(t *testing.T)    // errors.Is(err, ErrNotPublished); Check(ctx) == nil
func TestAcquireFollowsCurrent(t *testing.T)   // publish g1 (v="a"); h1 := Acquire; publish g2 (v="b"); h2 := Acquire: h1 still reads "a", h2 reads "b"; h1.Meta.Generation != h2.Meta.Generation
func TestReleaseClosesReplaced(t *testing.T)   // after h1.Release(), the g1 *sql.DB is closed (prepare captured it: db.Ping() returns sql.ErrConnDone or "database is closed")
func TestAcquireSchemaMismatch(t *testing.T)   // file schema 1, reader wants 2: errors.As(err, &se) with se.Have==1, se.Want==2; Check returns it too
func TestAcquireMissingGeneration(t *testing.T) // Review focus 3: CURRENT names "x.sqlite" that does not exist: Acquire returns a non-nil error that is not ErrNotPublished; after a new Publish, Acquire succeeds
func TestReadsDuringRepublish(t *testing.T)    // Review focus 4, the generation-safety test: 8 goroutines Acquire, read v, check it equals that handle's generation value, Release, for 2 s, while another goroutine publishes 20 generations; zero read errors, zero mismatches; run with -race
```

- [ ] **Step 2: Run them to see them fail**

Run `go test -race ./internal/store/ -run 'Acquire|Release|Republish'`. Expected: FAIL.

- [ ] **Step 3: Implement `reader.go`**

Guard the open generation with a `sync.Mutex` held only to compare names and swap. Opening and preparing a new generation run outside the lock, with concurrent first openers joined through `golang.org/x/sync/singleflight` (already a dependency), keyed by generation name.

- [ ] **Step 4: Run the tests**

Same command. Expected: PASS, and no race reported.

- [ ] **Step 5: Commit** `owned-sqlite-storage: read item generations through reopening handles`

### Task 4: status records in files

**Files:**
- Create: `internal/status/files.go`
- Test: `internal/status/files_test.go`
- Modify: `internal/status/status.go`, `internal/status/endpoint.go`, `internal/status/derive_test.go`, `internal/status/endpoint_test.go`

**Interfaces:**
- Produces:
  - `type Files struct{ Dir string }`, where `Dir` is `<storage.dir>/status`.
    - One JSON file per source, `<Dir>/<source>.json`: an array of `{"source","feed","release","lastAttemptAt","lastSuccessAt","lastError","upstreamVersion"}`, sorted by (feed, release). Times are RFC 3339 UTC, and `lastSuccessAt` is omitted when zero.
    - It is written through `<source>.json.tmp`, `fsync` and rename.
  - `func (f Files) RecordSuccess(k Key, at time.Time, version string) error` and `func (f Files) RecordFailure(k Key, at time.Time, errText string) error`. Their semantics are exactly those of today's `RecordSuccess`/`RecordFailure` in `store.go`: a failure keeps the last success and the version, and an empty `errText` becomes `"unknown error"`. They read, modify and write the source's file. The caller holds the source's lock.
  - `func (f Files) List() ([]Record, error)`. A missing `Dir` returns `nil, nil`. A file that does not parse returns an error naming it.
  - `func Merge(files, db []Record) []Record`: every file record, plus each db record whose `Key` has no file record. Sorted by source, feed, release.
  - `status.Item` gains `Published func() (bool, error)`. It is nil for a source still on PostgreSQL.
  - `Derive`: when `item.Published != nil`, the record is non-nil, and `Published()` returns false, the state is `Unavailable`. `list` then sets `LastError` to `the data now lives in storage.dir; run vulnfeed ingest <source>`. A `Published` error is that item's `Unavailable`, with the error's text.

- [ ] **Step 1: Write the failing tests**

```go
func TestFilesRecordSuccessThenFailure(t *testing.T) // success at t1 v="a", failure at t2 "boom": List() == []Record{{..., LastAttemptAt:t2, LastSuccessAt:t1, LastError:"boom", UpstreamVersion:"a"}}
func TestFilesFailureBeforeAnySuccess(t *testing.T)  // LastSuccessAt zero, UpstreamVersion ""
func TestFilesKeepsOtherItems(t *testing.T)          // two releases of "oval": recording one leaves the other byte-equal
func TestFilesListMissingDir(t *testing.T)           // recs == nil, err == nil
func TestFilesListCorrupt(t *testing.T)              // Review focus 5: "{" in msrc.json: List returns an error containing "msrc.json"; RecordSuccess on that source rewrites it and List works again
func TestMerge(t *testing.T)                         // a file record wins over a db record with the same Key; db-only keys are kept
func TestDeriveMovedSource(t *testing.T)             // Published returns false, rec has LastSuccessAt: Unavailable; endpoint body lastError == "the data now lives in storage.dir; run vulnfeed ingest msrc"
func TestDeriveMovedSourceNoRecord(t *testing.T)     // Published false, rec nil: NeverLoaded
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/status/`. Expected: FAIL.

- [ ] **Step 3: Implement `files.go`, the `Item.Published` field, and the `Derive`/`list` change**

- [ ] **Step 4: Run the tests**

Run `go test ./internal/status/`. Expected: PASS. The existing `store_integration_test.go` is unchanged and still passes under `make test-integration`.

- [ ] **Step 5: Commit** `owned-sqlite-storage: record source status in files`

### Task 5: the `storage.dir` setting

**Files:**
- Modify: `internal/config/config.go`, `internal/config/config_test.go`, `deploy/config.yaml` (a commented `storage:` block, like the other keys)

**Interfaces:**
- Produces:
  - `Config.Storage Storage`, with `type Storage struct{ Dir string \`mapstructure:"dir"\` }` and `const DefaultStorageDir = "./data"`.
  - `Load` rejects an empty `storage.dir` with `storage.dir: must not be empty`.

- [ ] **Step 1: Write the failing tests**

`TestStorageDirDefault` (`cfg.Storage.Dir == "./data"`), `TestStorageDirFromEnv` (`VULNFEED_STORAGE_DIR=/x` gives `/x`) and `TestStorageDirEmpty` (`storage.dir: ""` in a file gives an error containing `storage.dir`).

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/config/`. Expected: FAIL.

- [ ] **Step 3: Implement the setting**

Add `v.SetDefault("storage.dir", DefaultStorageDir)` and the check.

- [ ] **Step 4: Run the tests**

Run `go test ./internal/config/`. Expected: PASS.

- [ ] **Step 5: Commit** `owned-sqlite-storage: add the storage.dir setting`

### Task 6: `ingest.Run` on a file lock and file status; `FileSource`

**Files:**
- Modify: `internal/ingest/source.go`, `internal/ingest/run.go`, `internal/ingest/lock.go` (deleted: the advisory lock moves to `store.TryLock`), `internal/ingest/ingesttest/fake.go`, `cmd/vulnfeed/ingest.go`
- Test: `internal/ingest/run_test.go` (new, unit). It takes over `run_integration_test.go`'s cases, and that file and `lock_integration_test.go` are deleted.

**Interfaces:**
- Consumes: Task 1 `store.TryLock`; Task 2 `store.NewBuild`/`Build`/`Meta`; Task 4 `status.Files`.
- Produces:
  - **`ingest.Source`** keeps `Name`, `Items`, `StaleAfter`, `UpstreamVersion` and `ApplyUpstreamSettings`. `Schema` and `Load` move to `DBSource`:
    - `type DBSource interface { Source; Schema() string; Load(ctx context.Context, sourceDSN string, it Item) error }`, implemented unchanged by `cve`, `cpe` and `oval`.
    - `type FileSource interface { Source; StoreItem(it Item) string; SchemaVersion() int; LoadFile(ctx context.Context, b *store.Build, it Item) (store.Meta, error) }`.
    - `var ErrUnchanged = errors.New("unchanged")`. When `LoadFile` returns it, `Run` discards the build and records success. The recorded version follows `LoadedVersioner` as today.
  - **`Options`** gains `StorageDir string` and `CodeVersion string`. `IngestDSN` stays and is used only by `DBSource` items.
  - **`Run`:**
    1. `store.TryLock(o.StorageDir, src.Name())`. When the lock is not taken, the result is `Result{Busy: 1}`.
    2. `status.Files{Dir: filepath.Join(o.StorageDir, "status")}` records each outcome.
    3. A `FileSource` item: `NewBuild`, `LoadFile`, then `Publish` of the meta with `Module = src.Name()`, `Item = StoreItem(it)`, `SchemaVersion = SchemaVersion()`, `CodeVersion = o.CodeVersion` and `LoadedAt = o.now()`. Any error discards the build.
    4. A `DBSource` item: today's `Load` through `db.SourceDSN`.
    5. A status write error fails that item, and the run goes on. The "session lost" stop goes, since a file lock cannot be lost.
  - **`cmd/vulnfeed/ingest.go`:** runs `db.Prepare` only when a planned source is a `DBSource`, and passes `StorageDir: cfg.Storage.Dir` and `CodeVersion` from `version.go`'s build info.

- [ ] **Step 1: Write the failing tests** (in `run_test.go`, with `ingesttest` extended by a `FileFake`)

`FileFake` is named `"msrc"`, because `meta.module`'s CHECK admits only the four module names. Its items are named `a` and `b`. It writes one table, `t(v TEXT)`, and returns `store.Meta{Records: 1}` or a configured error or panic.

```go
func TestRunPublishesFileItem(t *testing.T)        // Succeeded==1; store.Current(dir,"msrc","a") has Module "msrc", Item "a", CodeVersion == o.CodeVersion; status/msrc.json has LastSuccessAt
func TestRunFailedFileItemKeepsCurrent(t *testing.T) // publish once, then the fake fails: CURRENT unchanged, status LastError == fake's error, Failed==1
func TestRunUnchangedRecordsSuccess(t *testing.T)  // LoadFile returns ErrUnchanged: CURRENT unchanged, status success, no *.tmp left
func TestRunBusy(t *testing.T)                     // hold store.TryLock(dir,"msrc") first: Result{Busy:1}, no status written
func TestRunRecoversPanic(t *testing.T)            // as today's case, for a FileSource: status LastError starts with "load panicked: "
func TestRunStatusWriteFailsContinues(t *testing.T) // status dir is a file, not a dir: each item Failed, the loop visits every item
func TestRunRedactsSecrets(t *testing.T)           // today's case, moved to file status
func TestRunStorageDirUnwritable(t *testing.T)     // Review focus 1: Run returns an error containing the dir, Result{Stopped:1}
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/ingest/`. Expected: FAIL.

- [ ] **Step 3: Implement the interfaces and `Run`, and update `cmd/vulnfeed/ingest.go`**

`modules.go`'s `newSources` returns `[]ingest.Source`. `cve`, `cpe` and `oval` still compile unchanged as `DBSource`, and `msrc` too, until Task 10.

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/ingest/ ./cmd/vulnfeed/ && make test-integration`. Expected: PASS. The DB-backed loads of `cve`, `cpe`, `oval` and `msrc` still pass their integration tests.

- [ ] **Step 5: Commit** `owned-sqlite-storage: lock and record ingest runs in storage.dir`

### Task 7: serve status and readiness over files; compose volume

**Files:**
- Modify: `cmd/vulnfeed/modules.go` (`statusEndpoint`), `cmd/vulnfeed/serve.go`, `internal/api/mount.go`, `internal/api/ready.go` (no text change), `Dockerfile`, `deploy/compose.yaml`, `deploy/tests/compose.yaml`, `deploy/e2e.sh`, `Makefile` (`clean-all` also removes `vulnfeed-local_vfdata`), `CLAUDE.md` and `.claude/rules/core.md` (ingest lock, status files, `internal/store`)
- Test: `cmd/vulnfeed/serve_test.go`, `cmd/vulnfeed/modules_test.go`

**Interfaces:**
- Consumes: Task 4 `status.Files`, `status.Merge` and `Item.Published`; Task 5 `cfg.Storage.Dir`.
- Produces:
  - `api.Mount` gains `Ready func(ctx context.Context) error`, which may be nil.
  - `statusEndpoint`'s `List` returns `status.Merge(files.List(), status.List(ctx, pool))`, where an error from either is the 503.
  - For each item of a `FileSource`, `Item.Published` is `func() (bool, error) { return store.Published(dir, src.Name(), fs.StoreItem(it)) }`.
  - `serve`'s readiness pinger: `pool.Ping`, then `os.Stat(storage.dir)`, where not-exist is ready and any other error is not, then every mount's non-nil `Ready`.
  - The OpenAPI description of `/readyz` is unchanged (O5).

- [ ] **Step 1: Write the failing tests**

`TestStatusEndpointMergesFiles` (a file record and a db-only record both reported; the file wins for a shared key), `TestReadyStorageDirMissing` (200), `TestReadyStorageDirUnreadable` (chmod 0o000: 503) and `TestReadyMountNotReady` (a mount whose `Ready` errors: 503).

- [ ] **Step 2: Run them to see them fail**

Run `go test ./cmd/vulnfeed/`. Expected: FAIL.

- [ ] **Step 3: Implement the readiness and status wiring, then the deployment changes**

- **`Dockerfile`:** create `/var/lib/vulnfeed`, owned `65532:65532`, in the build stage, and `COPY --chown=65532:65532` it into both the `ingest` and `serve` stages. A fresh named volume then copies up that ownership.
- **`deploy/compose.yaml`:**
  - volume `vfdata`;
  - `ingest`: `vfdata:/var/lib/vulnfeed`;
  - `serve`: `vfdata:/var/lib/vulnfeed:ro`;
  - both: `VULNFEED_STORAGE_DIR: /var/lib/vulnfeed`.
  - `deploy/tests/compose.yaml` inherits these.
- **`deploy/e2e.sh`**, between its existing checks:
  1. After the first ingest, `/var/lib/vulnfeed/status/<source>.json` exists in the `ingest` container's volume, read through a created container as the licence check does.
  2. `serve` cannot write the volume. The image is distroless, with no shell, so check the running container's `podman inspect` and require `Mounts[]` with `Destination == "/var/lib/vulnfeed"` to have `RW == false`.
  3. `/v1/sources` reports the same states as before.

- [ ] **Step 4: Run the checks**

Run `go test ./cmd/vulnfeed/ && make check && make test-integration && make e2e`. Expected: PASS, and `make spec` leaves `api/` unchanged.

- [ ] **Step 5: Commit** `owned-sqlite-storage: serve status and readiness from storage.dir`

---

## Phase 1: `msrc`

### Task 8: record the MSRC parity goldens from today's path

**Files:**
- Create: `internal/source/msrc/testdata/parity/upstream/vulnerability.json`, `internal/source/msrc/testdata/parity/upstream/supercedence.json` (fixture), `internal/source/msrc/testdata/parity/*.golden` (recorded), `internal/source/msrc/parity_record_integration_test.go`, `internal/source/msrc/parity_requests_test.go`

**Interfaces:**
- Produces:
  - `var parityRequests = []parityRequest{…}`, where `type parityRequest struct{ Name, Path string; Enabled bool }`, and `func parityFixture(t *testing.T) (vulnerabilities, supersedence string)`. Both live in `parity_requests_test.go`, which has no build tag, and Task 11 reuses them.
  - **The fixture:** the records today's `load_integration_test.go` publishes, plus:
    - a record with no products;
    - a record whose `CVEID` is `cve-2024-0001` (lower case);
    - a KB whose only successor is itself;
    - a 9-digit KB number;
    - a KB with three successors in non-numeric order.
  - **The requests:**
    - `getMsrcVulnerability` for every fixture CVE, an unknown `CVE-2099-0001`, and `cve-2024-0001`, which the path pattern answers 422;
    - `getKbSupersedence` for every KB, an unknown `9999999`, and the self-only KB;
    - each of these again with `Enabled: false`.
  - **A golden file** holds `<status code>\n<body bytes>`, one per request, named `<Name>.golden`.

- [ ] **Step 1: Write the recorder**

`TestRecordParity` is an integration test, run only with `VULNFEED_RECORD_PARITY=1`. It loads the fixture into PostgreSQL through today's `Source.Load` and the `msrctest` upstream, then serves `Register(NewStore(...))` through `humatest`. It writes every response to `testdata/parity/<Name>.golden`.

- [ ] **Step 2: Record**

Run `VULNFEED_RECORD_PARITY=1 go test -tags=integration ./internal/source/msrc/ -run TestRecordParity`. Expected: PASS. `testdata/parity/` holds one `.golden` per request, and the lower-case and disabled cases hold `422` and `404` bodies.

- [ ] **Step 3: Commit** `owned-sqlite-storage: record msrc parity goldens from the PostgreSQL path`

### Task 9: MSRC SQLite schema, queries and the sqlc tool

**Files:**
- Create: `tools/sqlc/go.mod` (module `github.com/d-bryan/vulnfeed/tools/sqlc`, `go 1.27`, `toolchain go1.27.4`, `tool github.com/sqlc-dev/sqlc/cmd/sqlc` at v1.31.1), `internal/source/msrc/sqlc.yaml`, `internal/source/msrc/sql/schema.sql`, `internal/source/msrc/sql/query.sql`, `internal/source/msrc/sqlitedb/` (generated)
- Modify: `Makefile`, `tools/README.md` (the sqlc row), `CLAUDE.md` (tools list)
- Test: `internal/source/msrc/schema_test.go`

**Interfaces:**
- Produces:
  - **Makefile:** `make sqlc` runs `go tool -modfile=tools/sqlc/go.mod sqlc generate -f <each internal/source/*/sqlc.yaml>`. `make sqlc-check` runs `make sqlc`, then `git diff --exit-code -- internal/source/*/sqlitedb`, and joins `check`.
  - **`sqlc.yaml`:** version 2, engine `sqlite`, `gen.go.package: sqlitedb`, `out: sqlitedb`, `emit_prepared_queries: true`.
  - **`schema.sql`:**

    ```sql
    CREATE TABLE vulnerability (
      cve_id TEXT PRIMARY KEY CHECK (cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*'),
      record BLOB NOT NULL
    ) STRICT, WITHOUT ROWID;
    CREATE TABLE kb_supersedence (
      kb_id         TEXT PRIMARY KEY CHECK (length(kb_id) BETWEEN 5 AND 8 AND kb_id NOT GLOB '*[^0-9]*'),
      superseded_by TEXT NOT NULL CHECK (json_valid(superseded_by) AND json_type(superseded_by) = 'array')
    ) STRICT, WITHOUT ROWID;
    ```

  - **Queries** (`query.sql`): `InsertVulnerability :exec`, `InsertSupersedence :exec`, `GetVulnerability :one` (`SELECT record … WHERE cve_id = ?`) and `GetSupersedence :one` (`SELECT superseded_by … WHERE kb_id = ?`).
  - **In `msrc`:** `const storeSchemaVersion = 1` and `//go:embed sql/schema.sql` as `schemaSQL`.

- [ ] **Step 1: Write the failing tests**

`TestSchemaRejectsInvalidKeys` runs, on a temp `NewBuild` executing `schemaSQL`:
- `InsertVulnerability("cve-2024-0001", …)` fails with a CHECK error;
- `InsertSupersedence("123456789", …)` fails;
- `InsertSupersedence("4503327", "not json")` fails;
- valid rows insert.

`TestSchemaIsStrict` checks that `PRAGMA table_list` shows `strict = 1` for both tables.

`TestQueryPlans` (spec Verification, "Query plans") fills the schema with 10 rows each. For `GetVulnerability` and `GetSupersedence` it runs `EXPLAIN QUERY PLAN` and requires every `detail` to start with `SEARCH`, with none starting with `SCAN`.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/msrc/ -run Schema`. Expected: FAIL (`sqlitedb` is undefined).

- [ ] **Step 3: Add the tool, config, SQL and generated code**

Run `go get -modfile=tools/sqlc/go.mod -tool github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1`, then `make sqlc`.

- [ ] **Step 4: Run the checks**

Run `go test ./internal/source/msrc/ -run 'Schema|QueryPlans' && make sqlc-check`. Expected: PASS, and an empty diff.

- [ ] **Step 5: Commit** `owned-sqlite-storage: msrc SQLite schema and sqlc queries`

### Task 10: MSRC loads into a generation (`FileSource`)

**Files:**
- Modify: `internal/source/msrc/source.go`, `internal/source/msrc/load.go`
- Test: `internal/source/msrc/load_test.go` (new, unit, temp dir). It takes over `load_integration_test.go`'s cases.

**Interfaces:**
- Consumes: Task 6 `ingest.FileSource` and `ErrUnchanged`; Task 2 `store.Build`, `store.Current` and `store.Compress`; Task 9's `sqlitedb` and `schemaSQL`.
- Produces:
  - `*msrc.Source` implements `ingest.FileSource`: `StoreItem(ingest.Item) string` returns `"msrc"`, and `SchemaVersion() int` returns `storeSchemaVersion`.
  - **`LoadFile(ctx, b, it) (store.Meta, error)`:**
    1. Resolve the ref to a commit sha.
    2. Read `store.Current(root, "msrc", "msrc")`. When `UpstreamRevision == sha`, `UpstreamVersion == s.codeVersion`, `SchemaVersion == storeSchemaVersion` and `s.codeVersion != buildinfo.Unknown`, call `setLoaded(sha)` and return `ingest.ErrUnchanged`.
    3. Otherwise, download both files as today and run `schemaSQL` on `b.DB`.
    4. Stream the records with today's decoders and budgets. Skip a record whose `CVEID` fails `cveid.Valid`, and a KB that fails `^\d{5,8}$`, logging the skip count.
    5. Insert in transactions of 5,000 rows, with `record = store.Compress(json.Marshal(v))` and `superseded_by` as the JSON array of `Supersededby.KBIDs` in file order.
    6. Fail with `errNoRecords` when either table ends up empty after filtering.
    7. Call `setLoaded(sha)` and return `store.Meta{UpstreamVersion: s.codeVersion, UpstreamRevision: sha, Records: <vulnerabilities>}`.
  - The root for `store.Current` is `b.Root()` (Task 2).
  - `Load(ctx, dsn, it)` and `Schema()` stay until Task 12, but `Run` takes the `FileSource` path.

- [ ] **Step 1: Write the failing tests** (each ports the named case from `load_integration_test.go`, over a temp `storage.dir` and `msrctest.New`)

```go
func TestLoadFilePublishes(t *testing.T)                 // ports TestLoadReplaces + TestLoadStoresUpstreamJSON: Decompress(GetVulnerability) == json.Marshal(upstream record)
func TestLoadFileSkipsUnchangedCommit(t *testing.T)      // second run: ErrUnchanged, msrctest FileRequests() unchanged
func TestLoadFileReloadsOnNewCodePin(t *testing.T)
func TestLoadFileReloadsOnNewSchemaVersion(t *testing.T) // a published generation with SchemaVersion 0
func TestLoadFileAlwaysReloadsWithUnknownCodeVersion(t *testing.T)
func TestLoadFileFailureKeepsCurrent(t *testing.T)       // ports TestLoadFailureKeepsRows: truncated gzip, oversized record, empty file: each returns an error and Current() still names the earlier generation
func TestLoadFileSkipsInvalidIDs(t *testing.T)           // "cve-2024-0001" and "123456789" are absent; every valid one present
func TestLoadFileTempFilesRemoved(t *testing.T)          // ports TestLoadTempFilesRemoved
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/msrc/ -run LoadFile`. Expected: FAIL.

- [ ] **Step 3: Implement `LoadFile`**

- [ ] **Step 4: Run the tests**

Run `go test -race ./internal/source/msrc/`. Expected: PASS.

- [ ] **Step 5: Commit** `owned-sqlite-storage: load msrc into a published generation`

### Task 11: MSRC reads from files; parity

**Files:**
- Modify: `internal/source/msrc/store.go`, `internal/source/msrc/mount.go`, `cmd/vulnfeed/modules.go` (`msrc.Mount(cfg.Storage.Dir, cfg.Sources.MSRC, logger)`)
- Test: `internal/source/msrc/parity_test.go` (no build tag), `internal/source/msrc/store_test.go`

**Interfaces:**
- Consumes: Task 3 `store.Reader`, `Handle` and `SchemaError`; Task 8's `parityRequests`, `parityFixture` and goldens; Task 10's `LoadFile`.
- Produces:
  - `func NewStore(storageDir string, cfg config.MSRCSource, logger *slog.Logger) *Store`. It wraps `store.NewReader[*sqlitedb.Queries](storageDir, Name, "msrc", storeSchemaVersion, func(ctx context.Context, db *sql.DB) (*sqlitedb.Queries, error) { return sqlitedb.Prepare(ctx, db) })`.
  - **`lookup` semantics:**
    - disabled, `store.ErrNotPublished` or `sql.ErrNoRows`: not found (404 as today);
    - any other error, `*store.SchemaError` included: `db.ReadFailure(ctx, s.logger, err, ErrUnavailable, Name, …)`, a 503 with today's body text.
    - The handle is released before mapping.
  - `func Mount(storageDir string, cfg config.MSRCSource, logger *slog.Logger) (api.Mount, error)` returns `api.Mount{Module: Register(s, logger), Close: s.Close, Ready: s.Ready}`.
  - `func (s *Store) Ready(ctx context.Context) error` returns `reader.Check(ctx)`.
  - The `Reader` interface in `api.go` and `Register` are unchanged.

- [ ] **Step 1: Write the failing tests**

```go
func TestParity(t *testing.T) {
	// load parityFixture through LoadFile into t.TempDir(), mount NewStore, call every parityRequests entry through humatest;
	// for each: got == os.ReadFile("testdata/parity/"+r.Name+".golden") byte for byte
}
func TestStoreNotPublished(t *testing.T)     // Review focus 1: empty storage dir: both operations 404, Ready(ctx) == nil
func TestStoreSchemaMismatch(t *testing.T)   // publish meta SchemaVersion 2: both operations 503 with body detail "the MSRC database is unavailable"; Ready returns *store.SchemaError
func TestStoreMissingGeneration(t *testing.T) // Review focus 3: CURRENT names a deleted file: 503; after LoadFile+Publish: 200
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/msrc/ -run 'Parity|Store'`. Expected: FAIL.

- [ ] **Step 3: Implement the file-backed `Store` and `Mount`, and update `modules.go`**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/msrc/ ./cmd/vulnfeed/ && make spec`. Expected: PASS, and `api/` is unchanged.

- [ ] **Step 5: Commit** `owned-sqlite-storage: serve msrc from its generation`

### Task 12: remove MSRC's PostgreSQL path; real-data comparison; docs

**Files:**
- Delete:
  - `internal/source/msrc/migrate.go`, `migrate_integration_test.go`, `connections_integration_test.go`, `store_integration_test.go`, `load_integration_test.go` and `parity_record_integration_test.go`;
  - the PostgreSQL parts of `load.go` (`replace`, `copyVulnerabilities`, `copySupersedence`, `readLoadMeta`, `beforeCommit`), `Source.Load` and `Source.Schema`, and the `schema` constant.
- Modify:
  - `internal/db/dsn.go`: `SourceSchemas` loses `"msrc"`. `Prepare` no longer creates the schema; an existing `msrc` schema is left untouched. Update `internal/db` tests that list schemas.
  - `deploy/sql/roles.sql` only if it names `msrc`.
  - `deploy/e2e.sh`: `kb-coverage.sh` runs after `ingest msrc`, as today.
  - `CLAUDE.md` (repo map row for `internal/source/msrc`, the "Design invariants" `msrc` paragraph) and `.claude/rules/upstream-msrc.md`.
- Create:
  - `deploy/tests/compare.sh`, documented in `deploy/tests/README.md` with a "Comparisons" table.

**Interfaces:**
- Consumes everything above.
- Produces `deploy/tests/compare.sh <old-git-ref> msrc`, which runs sequentially in the `vulnfeed-test` project:
  1. Build images from `<old-git-ref>` (tags `:cmp-old`) and from the working tree (`:cmp-new`).
  2. Pin `sources.msrc.ref` to the commit `main` resolves to now, the same for both runs.
  3. For each image set: `up`, `ingest msrc`, then request `getMsrcVulnerability` for 2,000 CVE IDs and `getKbSupersedence` for 2,000 KB IDs. The IDs are sampled with seed 5 from the pinned commit's two files, through `curl` and `jq`. Write status and body per request into a temp directory, then `down -v`.
  4. `diff -r` the two directories and print the count of differing requests.
  5. Exit 0 only when there are none.

- [ ] **Step 1: Confirm nothing references the deleted code**

Run `go build ./... && go vet ./... && go test ./... && make sqlc-check`. Expected: PASS. Then run `grep -rn 'msrc' internal/db deploy/sql`, which should show no `msrc` schema use.

- [ ] **Step 2: Write `compare.sh` and run it**

Run `deploy/tests/compare.sh staging msrc`. Expected: `0 of 4000 requests differ`, exit 0. Add a dated row to `deploy/tests/README.md` "Comparisons" with the git refs, the pinned MSRC commit and the counts.

- [ ] **Step 3: Update `CLAUDE.md` and `.claude/rules/upstream-msrc.md`**

`msrc` now stores one generation per load under `<storage.dir>/msrc/msrc/`. It keeps its skip rule via `meta` (`upstream_revision` is the commit, `upstream_version` the code pin, `schema_version` is `storeSchemaVersion`), and it has no migrations. List the `docs/architecture/` updates for phase 1 under the spec's existing section; do not edit `docs/architecture/` itself (owner).

- [ ] **Step 4: Run the full verification**

Run `make check && make test-integration && make e2e`. Expected: all PASS, and `make spec` leaves `api/` unchanged.

- [ ] **Step 5: Commit** `owned-sqlite-storage: drop msrc's PostgreSQL path`

---

## After this plan

Stop for the owner. The owner reviews and starts phase 2. Phase 2's plan (`oval`) reuses:
- `store.Build`, `store.Reader` and `FileSource`;
- the parity-golden pattern (Task 8, then Task 11);
- `compare.sh`, extended with an `oval` mode.
