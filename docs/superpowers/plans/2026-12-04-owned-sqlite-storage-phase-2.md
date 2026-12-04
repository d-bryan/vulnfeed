# Owned SQLite storage: implementation plan, phase 2 (`oval`)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task by task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:**
- First, close the five follow-ups the phase 1 review left on `internal/store`, `internal/status` and CI.
- Then move `oval` from goval's PostgreSQL tables to owned SQLite generations, one per configured family and release, with the API unchanged, and delete its PostgreSQL path.

**Architecture:**
- **`oval` becomes an `ingest.FileSource`.** Each item (`<family>-<release>`) is one SQLite generation that holds every root its glue builds. A SUSE `15` item holds 15 and its service packs. `ingest.Run` publishes the generation only when the whole item loads, so a failure on any root keeps every root's earlier load (O4).
- **The generation stores one row per definition:** the goval model as compressed JSON and, for the OVAL-format families, the published `<definition>` element. Lookup tables for packages, CVEs and advisories are filled at ingest by goval's read rules, which are ported with hash tests.
- **`serve` reads each item through a `store.Reader`.** A request holds one handle, so it sees one generation. The PostgreSQL snapshot, the stamp bracket, the orphan delete and the linknamed driver all go.

**Tech stack:** Go 1.27.4 with `CGO_ENABLED=0`; `github.com/glebarez/go-sqlite` v1.21.2 (driver `sqlite`, SQLite 3.41.2); sqlc v1.31.1 (`tools/sqlc`); `github.com/klauspost/compress/zstd` v1.20.4 through `store.Compress`; goval-dictionary v0.15.3 (fetchers, models and the ported glue only); Huma v2.

**Spec:** `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md`. Read O4, §1 to §6, the Phases table (phase 2) and Verification. The phase 0 and 1 plan, `docs/superpowers/plans/2026-12-04-owned-sqlite-storage.md`, built what this one reuses. Where that plan and the code differ, the code in `internal/store`, `internal/status`, `internal/ingest` and `internal/source/msrc` wins.

**Scope:** spec phase 2 only, plus the phase 1 follow-ups (Tasks 1 to 4). Commits name the topic: `owned-sqlite-storage: <what>`. Never push, tag or open a pull request.

## Global constraints

- **Driver:** only the blank import in `internal/store/driver.go` (`github.com/glebarez/go-sqlite`, driver `"sqlite"`). Never import `modernc.org/sqlite` before phase 4. Use SQLite 3.41.2 features only: STRICT, `WITHOUT ROWID`, `json_valid`, `GLOB` and foreign keys are fine. Do not use `->>`/JSONB (3.45) or anything newer.
- **Builds:** `CGO_ENABLED=0`, and `GOOS=darwin go build ./...` and `GOOS=windows go build ./...` compile.
- **Tables:** STRICT. `WITHOUT ROWID` on every OVAL table, since every key is natural (spec §2). Foreign keys are enforced in build files (Task 2).
- **Opening and durability:** as phase 0 (`store.NewBuild`, `store.Reader`). Task 2 adds the directory sync between the two renames.
- **Records:** `model` is `store.Compress(json.Marshal(models.Definition))`. `source` is `store.Compress(<definition> bytes as published)`, and `source_sha256` is the lower-case hex SHA-256 of the uncompressed bytes. Both are NULL for alpine, amazon and fedora (spec §3).
- **Item names:** `StoreItem` is `<our family name>-<configured release>`, such as `debian-12`, `suse-enterprise-server-15` or `opensuse-leap-16.0`. The status key stays (oval, family, release).
- **`meta`:** `module` `oval`, `item` as above, `schema_version` is `storeSchemaVersion` (1), `upstream_version` is goval's version (`upstreamVersion()`), `upstream_revision` is `""` (goval's fetchers expose no snapshot ID), and `records` is the definitions written over every root.
- **API:** `make spec` leaves `api/` unchanged and `make api-breaking` stays green. The `ErrUnavailable` text `the OVAL database is unavailable` stays byte for byte (O2).
- **Order:** arrays with a defined order today keep it: definitions by `definitionId`, advisories by `advisoryId`, an advisory's `cveIds` in numeric order. Today every array inside a definition is a GORM preload with no `ORDER BY`. Those arrays are `affectedPackages`, `references`, `advisory.cves`, `advisory.bugzillas`, `advisory.affectedResolutions` with their `components`, and `advisory.affectedCpes`. The new store keeps the converter's order, sorted by natural key where the converter iterates a map (Task 9), and parity compares those arrays as multisets.
- **Upstream code:** every ported goval function keeps its Apache-2.0 notice and is held by a hash test against the pinned source. `TestCopiedFilesCarryNotice` stays green.
- **Memory:** keep `bound-ingest-memory` D1 to D3. The SUSE build drops each parsed file's body, and the load drops each root once written.
- **Before each commit:** `make lint test`. Before the last commit: `make check`, `make test-integration` and `make e2e`.

## Review focus

These are the inputs most likely to bite a user that no task's feature tests would otherwise exercise. Each is pinned by a test in the task named.

1. **Overlapping SUSE configuration** (`15` and `15.6` both configured, and only `15` loaded). `suse-enterprise-server/15.6` answers from its own item, empty until `ingest` loads it. `15.7` answers from item `15`. A request never depends on load order (spec §5; Task 10, `TestOverlappingServicePackItem`).
2. **A SUSE reload that fails on its last root.** Every root, 15, 15.6 and 15.7, still serves the earlier generation, and `/v1/sources` shows `unavailable` (O4; Task 9, `TestLoadFileFailingRootKeepsEveryRoot`).
3. **A generation of another schema version, or one deleted by hand.** That item's three operations answer 503 with `the OVAL database is unavailable`, and `/readyz` answers 503. Other items keep answering, and the Reader does not reopen the bad file on every request (Tasks 1 and 10).
4. **A cursor from another release, or a bogus cursor, on a loaded release and on a never-loaded one.** It answers 422, as today, because `Paginate` still runs after the (possibly empty) key read (Tasks 5 and 10, parity requests).
5. **An upgrade from phase 1**, where oval's data is in PostgreSQL with no files yet. The OVAL operations answer empty pages, `/readyz` answers 200, and `/v1/sources` shows each loaded release `unavailable` with `the data now lives in storage.dir; run vulnfeed ingest oval` (Task 10, `TestStatusEndpointOvalItems`).

## Owner decision pending (default taken unless the owner says otherwise)

- **Upstream storage failures are not reproduced.** Today a load fails when PostgreSQL rejects a value:
  - more than 255 characters in a goval `varchar(255)` column, such as a definition ID or a CVE `href`;
  - a NUL byte;
  - invalid UTF-8.

  The SQLite store has no such limits, so the same feed now loads. No current full ingest hits any of these, because today's loads succeed.
  - **Default A:** do not reproduce them.
  - **B:** add Go checks that fail the item the same way.

## Builder calls (spec "Left to the builder", or forced by the spec's own rules)

- 5,000 rows per write transaction; `source_sha256` as lower-case hex `TEXT`.
- Duplicates are removed in Go, with plain `INSERT`s.
- Per-key `GetDefinition` reads, since sqlc's `sqlc.slice` cannot be prepared.
- `advisoryCache` stays, stamped by generation name.
- Foreign keys are enforced for every build file (`store`), not only oval's.
- **A configured release whose normalized form differs from itself** (`debian` `12.5`, allowed by `releaseValue`) reads its own item at `normalizeRelease`'s `os_version`, which gives an empty answer, as today. Loading it no longer deletes the base release's root. Today `InsertOval` looks up the old root by the normalized version (`db/rdb.go`) and the Debian glue names the root `r.Target`, so a `12.5` load that fetched anything replaced root `12` with a root `12.5` that no read reaches. Whether goval's Debian fetcher accepts `12.5` at all is UNVERIFIED.

---

## Part A: phase 1 follow-ups

### Task 1: `store.Reader` releases orphaned generations and caches failed opens

**Files:**
- Modify: `internal/store/reader.go`
- Test: `internal/store/reader_test.go`

**Interfaces:**
- Consumes: the existing `Reader`, `testHook` and the test helpers `publishValue` and `dbReader`.
- Produces:
  - **Orphans.** When `Acquire` finds that `CURRENT` no longer names the open generation, the Reader drops its own reference to that generation. This covers three cases: no `CURRENT`, an open that fails, and an open that is still in progress. The generation then closes when its last request handle is released.
    - Drop it through `func (r *Reader[Q]) dropStale()`. Under `r.mu` it re-reads `CURRENT`, as `openAndInstall` does, and drops `r.open` only when the fresh name differs. A stale read can then never drop a newer generation.
    - Call it on the `ErrNotPublished` path and on every open failure that is not the caller's context.
  - **Failed opens.** `r.failed struct{ name string; err error }`, guarded by `r.mu`, caches an open failure of the generation called `name`.
    - `Acquire` returns the cached error without opening while `CURRENT` still names that generation. It tries again once `CURRENT` names another.
    - Only deterministic failures are cached: a `*SchemaError`, `os.ErrNotExist` after Acquire's one retry, a failed `meta` read, and a failed `prepare`. Anything else, such as `EMFILE` during the pre-connect, is not cached. A successful install clears the cache.
  - New `testHook` point `"open"`, called once per `openGeneration` attempt.

- [ ] **Step 1: Write the failing tests**

```go
func TestReaderReleasesOrphanOnUnpublish(t *testing.T)   // publish g1; h := Acquire; Release; remove CURRENT; Acquire returns ErrNotPublished; g1's *sql.DB (captured by prepare) is closed
func TestReaderReleasesOrphanOnFailedOpen(t *testing.T)  // publish g1 (schema 1); Acquire+Release; publish g2 with schema 2; Acquire returns *SchemaError; g1's *sql.DB is closed
func TestReaderOrphanWaitsForLastHandle(t *testing.T)    // as above but h1 held across the failed Acquire: g1 still reads "a" through h1; closed only after h1.Release()
func TestReaderCachesFailedOpen(t *testing.T)            // g2 schema 2: 10 Acquires -> every err is *SchemaError, hook("open") counted 1
func TestReaderRetriesAfterCurrentChanges(t *testing.T)  // after the cached failure, publish g3 schema 1: Acquire succeeds and reads g3; open count 2
func TestReaderDoesNotCacheTransientOpen(t *testing.T)   // hook("stat") makes the first preconnect fail once (chmod 0 the file, restore after): second Acquire opens again and succeeds
```

- [ ] **Step 2: Run them to see them fail**

Run `go test -race ./internal/store/ -run 'Orphan|FailedOpen|RetriesAfter|Transient'`. Expected: FAIL. Today `g1` stays open, and the open count is 10.

- [ ] **Step 3: Implement `dropStale`, the `failed` cache and the `"open"` hook**

- [ ] **Step 4: Run the package**

Run `go test -race -count=3 ./internal/store/`. Expected: PASS, including the existing `TestReadsDuringRepublish` and `TestAcquire*`, with no race reported.

- [ ] **Step 5: Commit** `owned-sqlite-storage: release orphaned generations and cache failed opens`

### Task 2: sync the directory before `CURRENT`, enforce foreign keys in builds, drop `store.Published`

**Files:**
- Modify: `internal/store/build.go`, `internal/store/build_test.go`, `internal/ingest/run_test.go` (line ~709), `.claude/rules/core.md` (the `store` bullet)
- Test: `internal/store/build_test.go`

**Interfaces:**
- Produces:
  - **The directory sync.** `var syncDir = durable.SyncDir`, a package-level seam. `Publish` runs: rename the generation into place, then `syncDir(b.dir)`, then `point()`, then `syncDir(b.dir)`, then GC.
    - If the first sync fails, `Publish` removes the renamed file and returns the error, with `CURRENT` unchanged.
  - **Foreign keys.** The build DSN gains `&_pragma=foreign_keys(1)`. Every build connection then enforces foreign keys; msrc has none, so nothing changes there.
  - **`store.Published` is deleted.** Its callers use `store.Current` with `errors.Is(err, store.ErrNotPublished)`, or `readCurrent` inside the package. `core.md` drops the sentence about it.

- [ ] **Step 1: Write the failing tests**

```go
func TestPublishSyncsDirBeforeCurrent(t *testing.T) // syncDir replaced by a recorder: exactly two calls; at call 1 the generation file exists and CURRENT still names the previous one (or is absent); at call 2 CURRENT names b.Generation
func TestPublishFirstDirSyncFails(t *testing.T)     // recorder fails call 1: Publish errors, CURRENT unchanged, the new generation file is gone
func TestBuildEnforcesForeignKeys(t *testing.T)     // CREATE TABLE p(k TEXT PRIMARY KEY) STRICT; CREATE TABLE c(k TEXT REFERENCES p(k)) STRICT; INSERT INTO c VALUES('x') fails with a FOREIGN KEY error
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/store/ -run 'DirSync|SyncsDir|ForeignKeys'`. Expected: FAIL.

- [ ] **Step 3: Implement, then delete `Published` and move its tests and the one in `run_test.go` to `Current`**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/store/ ./internal/ingest/ ./cmd/vulnfeed/ && rg -n 'store\.Published|\bPublished\(root' -g '*.go'`. Expected: PASS, and `rg` finds no hit. (`status.Item.Published` is a different name and stays.)

- [ ] **Step 5: Commit** `owned-sqlite-storage: sync the item directory before CURRENT, enforce foreign keys, drop store.Published`

### Task 3: a file record's own error wins in `/v1/sources`

**Files:**
- Modify: `internal/status/endpoint.go` (`publishedError`)
- Test: `internal/status/endpoint_test.go`

**Interfaces:**
- Produces:
  - In `publishedError`, the case `rec.InFile && rec.LastError != ""` comes first: `""`, so the record's `LastError` stands.
  - A non-public error is still logged in that case, at ERROR with the same message, because the data being unreadable is news to the operator.
  - The state stays `unavailable`, since `Derive` already returns it for any `LastError`.

- [ ] **Step 1: Extend `TestListUnpublishedLastError` with two cases**

```go
{name: "file record with an error beats a schema error", rec: status.Record{Source: "msrc", LastAttemptAt: now, LastError: "fetch: 429", InFile: true},
 published: func() (bool, error) { return false, &status.PublicError{Err: errors.New("schema 1, reads 2")} }, want: "fetch: 429"},
{name: "file record with an error beats an unreadable file", rec: /* same */, published: func() (bool, error) { return false, errors.New("open /x: corrupt") },
 want: "fetch: 429", wantLog: "checking published data failed"},
```

Add `published` and `wantLog` fields to the table. Existing cases default to `func() (bool, error) { return false, nil }` and expect no log line.

- [ ] **Step 2: Run it to see it fail**

Run `go test ./internal/status/ -run TestListUnpublishedLastError`. Expected: the two new cases FAIL.

- [ ] **Step 3: Reorder `publishedError`**

- [ ] **Step 4: Run the package**

Run `go test ./internal/status/`. Expected: PASS. `TestListPublishedPublicError` keeps its expectation, since its record has no error.

- [ ] **Step 5: Commit** `owned-sqlite-storage: keep a status file's own error over the readability text`

### Task 4: `make sqlc-check` in CI

**Files:**
- Modify: `.github/workflows/ci.yml` (new job `sqlc`), `Makefile` (`sqlc-check` also fails on untracked generated files), `.claude/rules/build-ci.md` (CI bullet), `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md` (Risks: record the outcome)

**Interfaces:**
- Produces:
  - **The CI job `sqlc`.** Same triggers as `spec`. `runs-on: ubuntu-latest`, `timeout-minutes: 20`. It reuses the exact `actions/checkout` and `actions/setup-go` SHAs and `with:` blocks already in `ci.yml`, sets `env: CGO_ENABLED: "1"`, and runs `make sqlc-check`.
  - **`sqlc-check`:** `git diff --exit-code -- 'internal/source/*/sqlitedb'`, then `test -z "$(git status --porcelain -- 'internal/source/*/sqlitedb')"`, so a new generated file that was never committed fails too.

- [ ] **Step 1: Find out whether sqlc needs cgo**

Run `CGO_ENABLED=0 go build -modfile=tools/sqlc/go.mod -o /dev/null github.com/sqlc-dev/sqlc/cmd/sqlc; echo $?`. Record the result. If it builds without cgo, drop the `CGO_ENABLED` line from the job.

- [ ] **Step 2: Run the job's command in a Linux container like CI's**

Run `podman run --rm -v "$PWD":/src:Z -w /src docker.io/library/golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee bash -c 'git config --global --add safe.directory /src && make sqlc-check'`. This is the image digest the `Dockerfile` build stage already pins. Expected: exit 0.
- If it fails only for lack of a C toolchain, which `ubuntu-latest` has, note that.
- If it fails for any other reason, take the spec's fallback: CI skips the check, `make check` keeps it locally, and the Risks line says so.

- [ ] **Step 3: Add the job and the Makefile change, then run** `make sqlc-check`. Expected: exit 0.

- [ ] **Step 4: Prove that a stale or untracked file fails**

Touch `internal/source/msrc/sqlitedb/x.go`, then run `make sqlc-check`. Expected: non-zero. Remove the file.

- [ ] **Step 5: Update the spec's Risks line**

Change "UNVERIFIED for CI" to what Steps 1 and 2 showed. CI itself runs only when the owner pushes, so the line says "first CI run pending".

- [ ] **Step 6: Commit** `owned-sqlite-storage: check the committed sqlc output in CI`

---

## Part B: phase 2, `oval`

### Task 5: record the OVAL parity goldens from today's path

Do this before any `oval` code changes.

**Files:**
- Create:
  - `internal/source/oval/parity_requests_test.go` (no build tag);
  - `internal/source/oval/parity_record_integration_test.go`;
  - `internal/source/oval/testdata/parity/*.golden`.
- Modify: `internal/source/oval/fedora_test.go`, which gains `fedoraFetch`, moved out of `load_integration_test.go` so untagged tests can use it.

**Interfaces:**
- Produces, all in `parity_requests_test.go`, which Task 10 reuses:
  - **`var parityOVAL = config.OVALSource{…}`:** Debian `12`, `13`; Ubuntu `24.04`; Alpine `3.24`; Red Hat `9`; Oracle `10`, `9`; Amazon `2023`, `2`; Fedora `45`; SLES `15`; Leap `16.0`.
  - **`type parityLoad struct{ Family, Release string; Step func(t *testing.T) FetchStep }`** and **`var parityLoads []parityLoad`:** every configured release except `debian/13`, which stays never-loaded. Each `Step` wraps the existing sample helpers: `sample`, `alpineSamples`, `redhatSamples`, `oracleSamples`, `amazonSamples`, `slesSamples`, `newFedoraServer` with `fedoraFetch`, and the Debian, Ubuntu and Leap `sample` calls from their glue tests.
  - **`func paritySeeds(t *testing.T) []string`:** request paths with no cursor, derived only from the build steps' output (glue, unchanged by this phase). For each loaded item and each root `os_version` it serves (`suse-enterprise-server/15`, `15.6` and `15.7` included), it emits:
    - `…/advisories?limit=2`;
    - `…/packages/<name>` for the distinct package names, sorted. The list is capped at 60 per root by taking every k-th name. The first three names also get `?limit=1`.
    - for amazon, oracle and fedora: the first three names with `?arch=<that name's first arch>`, and one with `?arch=nosucharch`;
    - `…/packages/nosuchpackage`;
    - `…/cves/<id>` for the distinct `cveid.Valid` IDs, capped at 60 the same way. For arch families, the first three also get `?arch=…`.
    - `…/cves/CVE-2099-0001` and `…/cves/cve-2024-0001` (422);
    - `…/packages/<first name>?cursor=AAAA` (bogus cursor).
  - **Further seeds:** each operation on `debian/13` (never loaded, with a bogus cursor too), `debian/11` (404), `nosuchfamily/1` (404), `suse-enterprise-server/12` (404) and `suse-enterprise-server/15.99` (a service pack with no root: empty).
  - **Golden format:** one file per configured item, `testdata/parity/<family>-<release>.golden`, plus `misc.golden` for requests whose family or release is not configured.
    - One line per response: `<path>\t<status>\t<body without its trailing newline>`, in request order.
    - A walk records every page. The recorder follows `nextCursor` and writes each page's full path.
  - **`func parityEqual(op string, got, want []byte) bool`:** true when the bytes are equal. For a 200 of `listOvalByPackage` or `listOvalByCve`, also true when both bodies decode into `api.Page[OvalDefinition]` or `OvalDefinitions` and re-marshal equal after sorting the unspecified-order arrays (Global constraints, Order) by each element's JSON. `listOvalAdvisories` and non-200 bodies compare as bytes only.
  - **`func ovalHandler(t *testing.T, r Reader) http.Handler`:** `api.New(...).Handler()` with `Register(r, logger)`, as msrc's recorder serves.

- [ ] **Step 1: Write the recorder**

`TestRecordParity` (build tag `integration`) runs only when `VULNFEED_RECORD_PARITY=1`. It:
1. loads each of `parityLoads` through today's `Source.Load` (with `WithFetchSteps`) into PostgreSQL (`loadDB`);
2. serves `NewStore(pg.ServeDSN, parityOVAL, logger)` through `ovalHandler`;
3. walks every seed and writes the golden files.

- [ ] **Step 2: Write `TestParityEqual`** (unit)
- Two bodies differing only in `affectedPackages` order are equal.
- Bodies differing in a package's `version` are not.
- Bodies differing in definition order are not.
- Two advisory pages differing in `cveIds` order are not.

- [ ] **Step 3: Record**

Run `VULNFEED_RECORD_PARITY=1 go test -tags=integration ./internal/source/oval/ -run TestRecordParity && go test ./internal/source/oval/ -run TestParityEqual`. Expected:
- PASS, with 12 item files plus `misc.golden`;
- `debian-13.golden` holds 200 empty pages and a 422 for the bogus cursor;
- `misc.golden` holds 404s.

Check `wc -l testdata/parity/*.golden` and paste the counts into the commit message.

- [ ] **Step 4: Commit** `owned-sqlite-storage: record oval parity goldens from the PostgreSQL path`

### Task 6: OVAL SQLite schema and sqlc queries

**Files:**
- Create: `internal/source/oval/sqlc.yaml` (msrc's, unchanged), `internal/source/oval/sql/schema.sql`, `internal/source/oval/sql/query.sql`, `internal/source/oval/sqlitedb/` (generated), `internal/source/oval/sqlite.go`
- Test: `internal/source/oval/schema_test.go`

**Interfaces:**
- Produces:
  - `sqlite.go`: `const storeSchemaVersion = 1`, `//go:embed sql/schema.sql` as `schemaSQL`, and `func storeItem(family, release string) string` (`family + "-" + release`).
  - `schema.sql`:

    ```sql
    CREATE TABLE definition (
      os_version    TEXT NOT NULL,
      def_id        TEXT NOT NULL,
      model         BLOB NOT NULL,
      source        BLOB,
      source_sha256 TEXT CHECK (source_sha256 IS NULL OR (length(source_sha256) = 64 AND source_sha256 NOT GLOB '*[^0-9a-f]*')),
      CHECK ((source IS NULL) = (source_sha256 IS NULL)),
      PRIMARY KEY (os_version, def_id)
    ) STRICT, WITHOUT ROWID;
    CREATE TABLE package (
      os_version TEXT NOT NULL, name TEXT NOT NULL, def_id TEXT NOT NULL, arch TEXT NOT NULL,
      PRIMARY KEY (os_version, name, def_id, arch),
      FOREIGN KEY (os_version, def_id) REFERENCES definition (os_version, def_id)
    ) STRICT, WITHOUT ROWID;
    CREATE TABLE cve (
      os_version TEXT NOT NULL,
      cve_id     TEXT NOT NULL CHECK (cve_id GLOB 'CVE-[0-9][0-9][0-9][0-9]-[0-9][0-9][0-9][0-9]*' AND substr(cve_id, 10) NOT GLOB '*[^0-9]*'),
      def_id     TEXT NOT NULL,
      PRIMARY KEY (os_version, cve_id, def_id),
      FOREIGN KEY (os_version, def_id) REFERENCES definition (os_version, def_id)
    ) STRICT, WITHOUT ROWID;
    CREATE TABLE advisory (
      os_version TEXT NOT NULL, advisory_id TEXT NOT NULL, cve_id TEXT NOT NULL,
      PRIMARY KEY (os_version, advisory_id, cve_id)
    ) STRICT, WITHOUT ROWID;
    ```

    - `advisory.cve_id` has no form check on purpose. `listOvalAdvisories` returns a CVE ID that is not of the API's form today, sorted last (`order.go`), so dropping one would change a response, against spec §2's own condition ("This must not change any response"). Task 12 records this as a departure in the spec.
    - `cve.cve_id` has the check, because that table only serves `listOvalByCve`, whose path already requires the form.
  - `query.sql`, all plain `INSERT`, since the load deduplicates in Go:
    - `InsertDefinition :exec` and `InsertPackage :exec`;
    - `InsertCve :exec` and `InsertAdvisory :exec`;
    - `GetDefinition :one`: `SELECT model FROM definition WHERE os_version = ? AND def_id = ?`;
    - `ListDefinitionIDsByPackage :many`: `SELECT DISTINCT def_id FROM package WHERE os_version = ? AND name = ? ORDER BY def_id`;
    - `ListDefinitionIDsByPackageArch :many`: the same `… AND arch = ? ORDER BY def_id`;
    - `ListDefinitionIDsByCve :many`: `SELECT def_id FROM cve WHERE os_version = ? AND cve_id = ? ORDER BY def_id`;
    - `ListAdvisoryCves :many`: `SELECT advisory_id, cve_id FROM advisory WHERE os_version = ? ORDER BY advisory_id, cve_id`;
    - `GetDefinitionSource :one`: `SELECT source, source_sha256 …`, used by tests and the future additive API.
    - No `sqlc.slice`: sqlc's docs say it is incompatible with `emit_prepared_queries`. A page reads each definition with `GetDefinition`.

- [ ] **Step 1: Write the failing tests**

```go
func TestSchemaIsStrict(t *testing.T)              // PRAGMA table_list: strict = 1 for definition, package, cve, advisory; and each is WITHOUT ROWID (PRAGMA index_list shows the pk as the table's own b-tree: sqlite_schema.sql contains "WITHOUT ROWID")
func TestSchemaChecks(t *testing.T)                // on a NewBuild running schemaSQL: InsertCve("cve-2024-0001") fails (CHECK); InsertPackage for a missing definition fails (FOREIGN KEY); source without sha fails; sha of 63 chars fails; valid rows insert
func TestQueryPlans(t *testing.T)                  // 3 os_versions x 50 definitions, 5 packages, 3 CVEs, 2 advisories each; EXPLAIN QUERY PLAN for every read query: no detail starts with "SCAN"; ListDefinitionIDsByPackage, ...Arch and ...ByCve show no "USE TEMP B-TREE"
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/oval/ -run 'Schema|QueryPlans'`. Expected: FAIL (`sqlitedb` is undefined).

- [ ] **Step 3: Write the SQL and run `make sqlc`**

- [ ] **Step 4: Run the checks**

Run `go test ./internal/source/oval/ -run 'Schema|QueryPlans' && make sqlc-check`. Expected: PASS, and an empty diff.

- [ ] **Step 5: Commit** `owned-sqlite-storage: oval SQLite schema and sqlc queries`

### Task 7: OVAL source records from the decoder's input offsets

**Files:**
- Create: `internal/source/oval/sources.go`
- Modify:
  - `internal/source/oval/glue_redhat.go`: the file-name list moves to `func redhatFiles(v string) []string`, which `buildRedHat` iterates unchanged;
  - `internal/source/oval/glue.go`: its change list names this extraction.
- Test: `internal/source/oval/sources_test.go`

**Interfaces:**
- Produces:
  - `type sourceRecord struct{ zstd []byte; sha256 string }`.
  - **`func captureSources(f *family, rel string, fetched Fetched) (map[string]sourceRecord, error)`:** keyed by definition `id`.
    - It runs only for debian, ubuntu, redhat, oracle and the two SUSE families, and returns nil for the others.
    - Files are scanned in the order the family's converter reads them, first `id` wins: for Red Hat, `redhatFiles(rel)` order, which is how upstream's `ConvertToModel` keeps the first definition of an ID; otherwise `fetched.Files` order.
    - It runs **before** `f.build`, because the SUSE build clears each `Body`. It keeps only compressed bytes, never the body.
  - **`func scanDefinitions(body []byte, yield func(id string, raw []byte) error) error`:** an `encoding/xml` `Decoder` over `body`.
    - For each `StartElement` with local name `definition` whose parent's local name is `definitions`, `start` is `Decoder.InputOffset()` taken before the `Token` call that returned it.
    - `Decoder.Skip()` then moves to the end, and `end` is `InputOffset()` after `Skip`.
    - `raw` is `body[start:end]`, and `id` is the element's `id` attribute.
    - A decode error fails the item, with the file's URL in the message.

- [ ] **Step 1: Write the failing tests**

```go
func TestScanDefinitionsExactBytes(t *testing.T)   // for every OVAL-format fixture file: each raw starts with "<definition", ends with "</definition>", bytes.Contains(file, raw), contains `id="`+id+`"`, keeps comments and test_ref attributes inside the criteria
func TestScanDefinitionsIgnoresNested(t *testing.T) // a synthetic doc with <extend_definition> and a <definition> under <foo>: only definitions/definition elements yield
func TestCaptureSourcesRedHatOrder(t *testing.T)   // an ID present in both the v2 and the v1 sample: the captured bytes are the v2 file's
func TestCaptureSourcesCoverBuild(t *testing.T)    // for each of debian, ubuntu, redhat, oracle-9, oracle-10, sles-15, leap-16.0: every definition the build step returns has a record; sha256 matches Decompress(zstd)
func TestCaptureSourcesNone(t *testing.T)          // alpine, amazon, fedora: nil, nil
func TestCaptureSourcesBadXML(t *testing.T)        // truncated body: error naming the URL
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/oval/ -run 'ScanDefinitions|CaptureSources'`. Expected: FAIL.

- [ ] **Step 3: Implement `sources.go` and the `redhatFiles` extraction**

- [ ] **Step 4: Run the package**

Run `go test ./internal/source/oval/`. Expected: PASS, and the TEST-009 build goldens are unchanged.

- [ ] **Step 5: Commit** `owned-sqlite-storage: capture oval definitions as published`

### Task 8: port goval's read and advisory rules, with hash tests

**Files:**
- Create: `internal/source/oval/rules.go`, which carries goval's Apache-2.0 notice for v0.15.3 (tag commit `2f5e347e8c3a`, as `glue.go` names it)
- Modify: `internal/source/oval/pages.go` (`normalizeRelease`, `major` and `filterByRedHatMajor` move to `rules.go`), `internal/source/oval/notice_test.go` (`copiedFromGoval` gains `rules.go`)
- Test: `internal/source/oval/rules_test.go`, `internal/source/oval/release_test.go` (its `checkPort` call names `rules.go`)

**Interfaces:**
- Produces, in `rules.go`:
  - **`func applyReadRules(gfam, osVer, arch string, d *models.Definition)`** restates the preloads of goval's `RDBDriver.GetByPackName` and `GetByCveID` (`db/rdb.go`) for one stored definition:
    - `d.Debian = nil` unless `gfam == ovalconfig.Debian`;
    - when `arch != ""` and `gfam` is one of `archFamilies`, only the `AffectedPacks` with `Arch == arch` stay;
    - for Red Hat, `d.AffectedPacks = filterByRedHatMajor(d.AffectedPacks, major(osVer))`.
  - **`func advisoryRows(gfam string, defs []models.Definition) map[string][]string`** restates `GetAdvisories`' joins and per-family rules for one root. A definition with no `Advisory.Cves` contributes nothing, because of upstream's inner `JOIN cves`. By family:
    - debian: `Debian.DSA != ""`, giving DSA → its CVEs;
    - ubuntu: references whose `RefURL` has the prefix `https://ubuntu.com/security/notices/USN-`, keyed by the URL with `https://ubuntu.com/security/notices/` trimmed;
    - redhat: skip a `DefinitionID` with the prefix `oval:com.redhat.cve:def:`; references with `Source == "RHSA"`, keyed by `RefID`;
    - oracle: `Source == "elsa"`;
    - amazon and fedora: keyed by `Title`, CVEs repeated as upstream does;
    - alpine and any other family: nil;
    - both SUSE families: `Source == "SUSE-SU"`.
    - Prefix tests are `strings.HasPrefix`, matching PostgreSQL's case-sensitive `LIKE`, which today's path runs. Values may repeat; the writer and `sortAdvisories` deduplicate.
  - **`var readRuleHashes = map[string]string{"GetByPackName": …, "GetByCveID": …, "GetAdvisories": …}`**, the sums of those `RDBDriver` methods in `db/rdb.go` from `upstreamDecls`. Fill them from the first run's "got" output, after reading each method at the tag: `gh api "repos/vulsio/goval-dictionary/contents/db/rdb.go?ref=v0.15.3" --jq .content | base64 -d`.

- [ ] **Step 1: Write the failing tests**

```go
func TestReadRulesMatchUpstream(t *testing.T) { checkPort(t, upstreamDecls(t, filepath.Join(upstreamDir(t), "db"), "rdb.go"), readRuleHashes, "rules.go", "readRuleHashes") }
func TestApplyReadRules(t *testing.T)   // table: debian keeps Debian; ubuntu with a Debian field set -> nil; amazon arch "x86_64" keeps only x86_64 packs; amazon arch "" keeps all; debian arch "x86_64" ignored; redhat osVer "9" drops an .el8 pack and keeps NotFixedYet
func TestAdvisoryRows(t *testing.T)     // table per family, built from models literals: debian empty DSA skipped; ubuntu non-USN ref skipped and key trimmed; redhat oval:com.redhat.cve:def: skipped, RHSA ref kept; oracle elsa; amazon title; fedora title; alpine nil; suse SUSE-SU; a definition with refs but no CVEs absent
func TestAdvisoryRowsMatchStoredParity(t *testing.T) // for each parity item: sortAdvisories(advisoryRows(...)) over the fixture build equals the items of every recorded listOvalAdvisories page in testdata/parity, concatenated
```

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/oval/ -run 'ReadRules|ApplyReadRules|AdvisoryRows'`. Expected: FAIL.

- [ ] **Step 3: Implement `rules.go`, move the release rules, fill the hashes**

- [ ] **Step 4: Run the package**

Run `go test ./internal/source/oval/ -run 'Rules|Release|Notice|AdvisoryRows'`. Expected: PASS, including `TestReleaseRulesMatchUpstream` and `TestCopiedFilesCarryNotice`.

- [ ] **Step 5: Commit** `owned-sqlite-storage: port goval's oval read and advisory rules`

### Task 9: `oval` loads into a generation (`FileSource`)

**Files:**
- Modify: `internal/source/oval/source.go`, `internal/source/oval/load.go`, `cmd/vulnfeed/ingest_integration_test.go` (`ovalRevisionProbe` overrides `LoadFile`)
- Create: `internal/source/oval/load_postgres.go`. Today's `load`, `insertRoots` and `deleteOrphanComponents` move here, and `Source.Load` becomes the unexported `loadPostgres(ctx, dsn, it)`. Only the integration tests call it, until Task 11, as msrc did.
- Test: `internal/source/oval/load_test.go` (unit, temp `storage.dir`), `cmd/vulnfeed/oval_test.go` (new, unit). They take over `load_integration_test.go`'s, `stall_integration_test.go`'s and `cmd/vulnfeed/oval_integration_test.go`'s cases.

**Interfaces:**
- Consumes:
  - `ingest.FileSource` and `ingest.Run`;
  - `store.Build`, `store.Current` and `store.Compress`;
  - Task 6's `sqlitedb`, `schemaSQL`, `storeItem` and `storeSchemaVersion`;
  - Task 7's `captureSources`;
  - Task 8's `advisoryRows`.
- Produces:
  - `*oval.Source` implements `ingest.FileSource`: `StoreItem(it) = storeItem(it.Family, it.Release)` and `SchemaVersion() = storeSchemaVersion`. It no longer implements `DBSource`: `Schema` is removed.
  - **`LoadFile(ctx, b, it) (store.Meta, error)`:**
    1. Find the family and fetch, as `load` does.
    2. `sources, err := captureSources(f, rel, fetched)`.
    3. `roots, err := f.build(rel, fetched)`.
    4. The three guards, unchanged, before any write: `definitionsFor`, `packagesFor` and `uniqueDefinitionIDs`.
    5. Run `schemaSQL`.
    6. `writeRoots`.
    7. Return `store.Meta{UpstreamVersion: upstreamVersion(), Records: <definitions written>}`.

    It checks `ctx` between roots.
  - **`func writeRoots(ctx context.Context, db *sql.DB, roots []models.Root, sources map[string]sourceRecord) (defs int64, err error)`:**
    - For each root, in build order: each definition's row, then its packages, deduplicated by (name, arch), then its CVEs, deduplicated by ID, skipping and counting any that fail `cveid.Valid`. Then the root's `advisoryRows(root.Family, …)`, deduplicated by (advisory, cve).
    - Transactions hold at most 5,000 rows, through `sqlitedb.New(db).WithTx`.
    - Each root is dropped (`roots[i] = models.Root{}`) once written (bound-ingest-memory D3).
    - The skipped-CVE count is logged once per item, at INFO.
  - **`func canonicalOrder(d *models.Definition)`** sorts the arrays the converters build from map iteration by their natural key, before marshalling. Which arrays those are is found by `TestBuildDeterministic`, not assumed. Upstream's `collectRedHatPacks` uses a map, so expect at least Red Hat's `AffectedPacks`, sorted by (`Name`, `ModularityLabel`, `Arch`, `Version`, `NotFixedYet`).
  - **`var afterRootWritten func(osVersion string) error`:** a test seam, nil in production, called after each root's rows.
  - `ApplyUpstreamSettings` still sets goval's `config.Revision`, because goval's fetchers send it in the User-Agent. The `version.go` comment drops `fetch_meta`.

- [ ] **Step 1: Write the failing tests** (`load_test.go`; each loads through `ingest.Run` or `NewBuild` + `LoadFile` + `Publish` over `t.TempDir()`)

```go
func TestLoadFilePublishesEveryRoot(t *testing.T)            // sles 15: one generation in oval/suse-enterprise-server-15 whose definition table has os_version 15, 15.6, 15.7; meta Module "oval", Item "suse-enterprise-server-15", UpstreamVersion == upstreamVersion(), Records == the build's definition count
func TestLoadFileStoresModels(t *testing.T)                  // for every parity item: each row's Decompress(model) == json.Marshal(the build's definition after canonicalOrder)
func TestLoadFileStoresSources(t *testing.T)                 // debian/ubuntu/redhat/oracle/suse rows have source + sha; alpine/amazon/fedora rows have NULL for both
func TestLoadFileFailingRootKeepsEveryRoot(t *testing.T)     // O4, Review focus 2: load sles 15; reload with retitled definitions and afterRootWritten failing at "15.7": Run reports Failed 1, CURRENT unchanged, every root's titles are the first load's, status/oval.json lastError names 15.7
func TestLoadFileFetchFailureKeepsCurrent(t *testing.T)      // ports TestLoadFetchFailureKeepsRows
func TestLoadFileEmptyFailsBeforeWrite(t *testing.T)         // ports TestLoadEmptyFailsBeforeWrite (oracle 8.9): no temp file left, CURRENT unchanged
func TestLoadFileNoPackagesFails(t *testing.T)               // ports TestLoadNoPackagesFailsBeforeWrite
func TestLoadFileKeepsDefinitionsWithoutPackages(t *testing.T) // ports the Debian case
func TestLoadFileRepeatedDefinitionIDFails(t *testing.T)     // ports TestLoadRepeatedDefinitionIDFails
func TestLoadFileSkipsInvalidCveIDs(t *testing.T)            // a definition with CVE "CVE-2024-XXXX": no cve row; its advisory row keeps it; the model keeps it
func TestLoadFileItemsAreSeparate(t *testing.T)              // ports TestLoadReplacesOnlyItsRelease: reloading debian-12 leaves oracle-9's CURRENT untouched
func TestWriteRootsDropsStored(t *testing.T)                 // ports TestInsertRootsDropsStored
func TestBuildDeterministic(t *testing.T)                    // each parity item built twice: per (os_version, def_id), json.Marshal after canonicalOrder is byte-equal
func TestStalledFetchFailsItem(t *testing.T)                 // ports stall_integration_test.go onto Run with a temp storage dir: Failed, unavailable, fedora-45's CURRENT unchanged, a second run is not busy
```

Also, in `cmd/vulnfeed/oval_test.go`, port `TestIngestOvalReleaseFailsExit3`, `TestIngestOvalRepeatedDefinitionIDExit1` and `TestIngestOvalReleaseNotHeldExit1` onto a temp `storage.dir`. Their exit codes are unchanged. `ingest oval` now needs no PostgreSQL, since `db.Prepare` runs only for a `DBSource`.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/oval/ ./cmd/vulnfeed/ -run 'LoadFile|WriteRoots|Deterministic|Stalled|IngestOval'`. Expected: FAIL.

- [ ] **Step 3: Implement `LoadFile`, `writeRoots` and `canonicalOrder`, and move the PostgreSQL load to `load_postgres.go`**

Point the existing integration tests, until Task 11 deletes them, and Task 5's recorder at `loadPostgres`.

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/oval/ ./internal/ingest/ ./cmd/vulnfeed/ && make test-integration`. Expected: PASS. The PostgreSQL-path tests still pass through `loadPostgres`.

- [ ] **Step 5: Commit** `owned-sqlite-storage: load oval into a published generation per release`

### Task 10: `oval` reads from files; parity

**Files:**
- Modify:
  - `internal/source/oval/store.go`, rewritten over `store.Reader`;
  - `internal/source/oval/lists.go`: the stamp becomes the generation name, and the stamp bracket and `stampMovedError` go;
  - `internal/source/oval/mount.go` and `api.go` (doc comments only; the `Reader` interface is unchanged);
  - `cmd/vulnfeed/modules.go`: `oval.Mount(cfg.Storage.Dir, cfg.Sources.OVAL, logger)`.
- Create: `internal/source/oval/reads.go` (`PackagePage`, `ByCve` and `Advisories` over a handle)
- Test: `internal/source/oval/parity_test.go` (no build tag), `internal/source/oval/store_test.go`, `internal/source/oval/lists_test.go`, `cmd/vulnfeed/modules_test.go`

**Interfaces:**
- Consumes:
  - Task 5's `parityOVAL`, `parityLoads`, goldens, `parityEqual` and `ovalHandler`;
  - Task 8's `applyReadRules`;
  - Task 9's `LoadFile`;
  - `store.NewReader`, `Handle`, `SchemaError` and `ErrNotPublished`.
- Produces:
  - **`func NewStore(storageDir string, cfg config.OVALSource, logger *slog.Logger) *Store`:** one `*store.Reader[*sqlitedb.Queries]` per configured release, keyed by `storeItem`, built at `NewStore` and opened lazily. `prepare` is `sqlitedb.Prepare`.
  - **`func (s *Store) resolve(family, release string) (target, error)`** with `type target struct{ gfam, item, osVersion string }`:
    - The release names its own item when it is configured. Otherwise a service pack names its configured base's item. This is the spec §5 overlap rule, and it is today's `resolve` order.
    - `osVersion = normalizeRelease(gfam, release)`.
    - `NotConfiguredError` texts are unchanged.
  - **`func (s *Store) read(ctx context.Context, t target, what string, fn func(q *sqlitedb.Queries, m store.Meta) error) (published bool, err error)`** maps errors as msrc's `lookup` does:
    - `ErrNotPublished` gives `published = false` and no error;
    - a context error keeps the context error (499);
    - anything else, `*SchemaError` included, is logged and wrapped in `ErrUnavailable`, then goes through `db.ReadFailure(ctx, s.logger, err, ErrUnavailable, Name, what)`.
    - The handle is released before the caller maps.
  - **`PackagePage`:**
    1. Read the IDs by package, with or without arch. The arch counts only for `archFamilies`, as today.
    2. Not published means no IDs.
    3. `api.Paginate(ids, defKeyOrder, cursor, limit)`, with `defKeyOrder` now an `api.Order[string]` with the same `Key`, `Compare` and `Valid` behaviour.
    4. `s.betweenReads`, when set.
    5. For each page ID: `GetDefinition`, decompress, unmarshal, `applyReadRules`, then `mapDefinition`.

    All of it runs on **one** handle.
  - **`ByCve`:** the same through `ListDefinitionIDsByCve`. The result is never nil.
  - **`Advisories`:**
    - Not published gives `[]OvalAdvisoryCves{}`.
    - Otherwise it calls `s.advisories.get(ctx, item+"/"+osVersion, h.Meta.Generation, build)`. The build runs `ListAdvisoryCves` on the same handle, groups the rows and calls `sortAdvisories`.
    - `advisoryCache.get` takes the stamp as a `string`.
  - **`func (s *Store) Ready(ctx context.Context) error`:** the first non-nil `Check` over the configured items, in item order.
  - **`func Mount(storageDir string, cfg config.OVALSource, logger *slog.Logger) (api.Mount, error)`** returns `api.Mount{Module: Register(s, logger), Close: s.Close, Ready: s.Ready}` and a nil error.
  - `statusEndpoint` needs no change: oval is a `FileSource`, so `publishedCheck(dir, "oval", StoreItem(it), 1)` already applies.

- [ ] **Step 1: Write the failing tests**

```go
func TestParity(t *testing.T) {
	// load every parityLoads item through LoadFile+Publish into t.TempDir(); NewStore(root, parityOVAL);
	// for every line of every testdata/parity/*.golden: GET path through ovalHandler; status equal and parityEqual(op(path), gotBody, wantBody)
	// also: the golden files' line count equals the requests replayed (no golden skipped)
}
func TestStoreNotPublished(t *testing.T)            // empty storage dir: each operation answers today's empty body for debian/12; Ready == nil
func TestStoreSchemaMismatch(t *testing.T)          // Review focus 3: debian-12 published with schema 2: its three operations 503 "the OVAL database is unavailable"; alpine-3.24 still 200; Ready returns *store.SchemaError
func TestStoreMissingGeneration(t *testing.T)       // CURRENT names a deleted file: 503; after a new publish: 200
func TestOverlappingServicePackItem(t *testing.T)   // Review focus 1: cfg SLES ["15","15.6"]; only item 15 loaded: /15.6/... answers empty, /15.7/... and /15/... answer item 15's data; then load item 15.6 from a retitled feed: /15.6 answers the retitled data, /15.7 unchanged
func TestPackagePageDuringRepublish(t *testing.T)   // betweenReads publishes a retitled generation: that response's titles are all the first generation's; the next request's all the second's
func TestCveLookupDuringRepublish(t *testing.T)     // the same for ByCve
func TestAdvisoryCacheFollowsGeneration(t *testing.T) // list cached for g1; publish g2 with one advisory removed: the next Advisories returns g2's list; cache holds one entry for the key
func TestStoreConcurrentReads(t *testing.T)         // 16 goroutines x all three operations for 2 s while 10 generations publish: no error, -race clean
```

In `lists_test.go`:
- `TestAdvisoryCacheStamp` uses generation strings.
- `TestAdvisoryStampCheck` is deleted, since the bracket is gone.

In `cmd/vulnfeed/modules_test.go`, add `TestStatusEndpointOvalItems` (Review focus 5):
- With an oval config and a db record for (oval, debian, 12) and no files, the status is `unavailable` and `lastError` is the moved text.
- After publishing a generation in `oval/debian-12`, the status is `ok`.

- [ ] **Step 2: Run them to see them fail**

Run `go test ./internal/source/oval/ ./cmd/vulnfeed/ -run 'Parity|Store|Overlapping|Republish|AdvisoryCache|StatusEndpointOval'`. Expected: FAIL.

- [ ] **Step 3: Implement the file-backed store, update `modules.go`**

- [ ] **Step 4: Run the checks**

Run `go test -race ./internal/source/oval/ ./cmd/vulnfeed/ && make spec`. Expected: PASS, with `api/` unchanged.

Any golden that fails `parityEqual` stops the task. Find the cause. If it is not an unspecified-order array, stop for the owner (spec "Open questions"), and never re-record.

- [ ] **Step 5: Commit** `owned-sqlite-storage: serve oval from its generations`

### Task 11: remove oval's PostgreSQL path

**Files:**
- Delete:
  - from `internal/source/oval/`: `driver.go`, `driver.s`, `driver_test.go`, `linkname_test.go`, `table.go`, `table_test.go`, `pages.go` (what remains of it), `debian_advisories.go`, `load_postgres.go`, every `*_integration_test.go`, and `parity_record_integration_test.go`;
  - from `cmd/vulnfeed/`: `oval_integration_test.go`, `oval_serve_integration_test.go` (port `TestServeOvalRemovedRelease` into `oval_test.go` first, on files), and `TestServeOvalStatementTimeoutIs503` in `overload_integration_test.go`;
  - `cmd/vulnfeed/ingest_integration_test.go`'s oval subtest, once it is ported to a unit test over `LoadFile` in `oval_test.go`.
- Modify:
  - `store_test.go`: delete `TestOpenRetries`, `TestOpenCauseHidesDSN`, `TestReadFailure` and `TestReadPoolLazy`;
  - `internal/db/dsn.go`: `SourceSchemas = []string{"cve", "cpe"}`. `Prepare` never creates `oval`, and leaves an existing `oval` schema alone. Update `prepare_integration_test.go`'s schema list, and the `lazy.go` and `deploy/sql/roles.sql` comments: 2 × 8 + 3 × 4 = 28 connections, under the unchanged `CONNECTION LIMIT 50`;
  - `go.mod` and `go.sum` through `go mod tidy`. `gorm.io/driver/postgres` should drop out, which removes a dependency; adding one is what needs the owner.

**Interfaces:** none new.

- [ ] **Step 1: Write the regression test, then delete**

`TestPrepareLeavesOvalSchema` (integration, `internal/db`):
- Create schema `oval` with a table first.
- After `Prepare`, the table still exists.
- `SourceSchemas` does not contain `"oval"`.

Then delete the files above.

- [ ] **Step 2: Confirm nothing references the deleted code**

Run:

```sh
go build ./... && go vet ./... && go test ./... && make sqlc-check && go mod tidy -diff
rg -n 'goval-dictionary/db|go:linkname|gorm\.io' internal/source/oval
go list -deps ./internal/source/oval | rg 'goval-dictionary/db$|gorm.io/driver/postgres|jackc/pgx'
```

Expected:
- the first line passes;
- `rg` finds nothing;
- `go list` shows no goval `db` and no `gorm.io/driver/postgres`. pgx still appears, through `internal/db` (`ReadFailure`), until phase 4; that is expected. Any other pgx path is a leftover to remove.

- [ ] **Step 3: Run the checks**

Run `make lint test test-integration`. Expected: PASS.

- [ ] **Step 4: Commit** `owned-sqlite-storage: drop oval's PostgreSQL path`

### Task 12: deployment, real-data comparison, docs, final verification

**Files:**
- Modify:
  - `deploy/e2e.sh`, `deploy/tests/full-ingest.sh` and `deploy/tests/README.md`;
  - `deploy/tests/compare.sh` (the `oval` mode);
  - `README.md` (storage sentences and diagram);
  - `CLAUDE.md`: line 5, the repo-map row for `internal/source/*`, and the connection invariant, now 2 × 8 + 3 × 4 = 28 with `oval` like `msrc`;
  - `.claude/rules/upstream-oval.md`, rewritten;
  - `.claude/rules/core.md`: `DBSource`/`FileSource` lists, `SourceSchemas` and the connection sum;
  - `.claude/rules/deploy.md`: e2e and `compare.sh`;
  - the spec's "`docs/architecture/` updates" section.

**Interfaces:**
- **`deploy/e2e.sh`, OVAL part:**
  - The package and CVE come from Alpine's feed, not PostgreSQL. Download `https://secdb.alpinelinux.org/v3.24/main.yaml` (goval's `fetcher/alpine` URL at v0.15.3) and take, with `awk`, the first `name:` under `packages` and the first `CVE-` line.
  - After `ingest oval --family alpine --release 3.24`, check through a created container that `/var/lib/vulnfeed/oval/alpine-3.24/CURRENT` exists, as for the status files.
  - Every other check stays.
- **`deploy/tests/full-ingest.sh`:** the schema-size query drops `oval`. It reports `du -sh /var/lib/vulnfeed/oval` from a created container, and the README's run table gains a dated row for `SOURCES=oval`: time, peak memory and disk.
- **`compare.sh <old-git-ref> oval`:**
  - **Settings:** a settings file pins `sources.oval` to one release per family: `COMPARE_OVAL_RELEASES`, with default `debian=12 ubuntu=24.04 alpine=3.24 redhat=9 oracle=9 amazon=2023 fedora=45 suse.suse-enterprise-server=15 suse.opensuse-leap=16.0`. Both sides run `ingest oval`.
  - **Request list, from the old side after its ingest:**
    - every page of `listOvalAdvisories` for each release (`limit=100`);
    - CVE IDs from those pages, and from Alpine's two secdb files for alpine;
    - package names from the old side's `listOvalByCve` bodies (`affectedPackages[].name`);
    - for SLES 15, every request is made for `15` and for each service pack `15.1` to `15.7`. One that has no root answers empty on both sides.
  - **Sampling:** the existing Park-Miller `awk` sampler (seed 5) picks `COMPARE_SAMPLE` (2,000) (release, CVE) and 2,000 (release, package) pairs.
  - **Replay:** the list is written once and replayed on both sides. A package request follows `nextCursor` on each side and stores the concatenated pages.
  - **Comparison:** after a `jq` canonicalization that sorts the Global constraints' unspecified-order arrays inside each definition by `tojson`, status and body compare byte for byte.
  - **Output:** the last line is `compare: <d> of <n> requests differ (…)`. On any difference it lists the requests and keeps both directories. The README tells the operator to check each one against the feed's own timestamp before counting it (spec Verification: feeds move between back-to-back ingests).
  - `msrc` mode is unchanged.

- [ ] **Step 1: Update `e2e.sh` and `full-ingest.sh`; run** `make e2e`. Expected: every check passes, with the oval checks against files.

- [ ] **Step 2: Add the `oval` mode and run it against the pre-phase-2 ref**

Run `deploy/tests/compare.sh d10a3f3 oval`. `d10a3f3` is local `staging` before phase 2; never pass `staging` once phase 2 is merged. The owner's `vulnfeed-local` stack must be down first.

Expected: `compare: 0 of N requests differ`, exit 0. Any difference:
1. is checked against the feed;
2. counts only if the feed did not change between the two ingests;
3. is recorded in the README's "Comparisons" row with its triage.

A counted difference stops for the owner.

- [ ] **Step 3: Measure the full oval ingest**

Run `make full-ingest SOURCES=oval` and add a row for time, peak memory and disk to `deploy/tests/README.md`. If the peak exceeds the 8 GiB `GOMEMLIMIT` default, stop for the owner. Source capture adds compressed definitions while the SUSE and Oracle builds run.

- [ ] **Step 4: Update CLAUDE.md and the rules**

- `upstream-oval.md` describes:
  - the item layout (`oval/<family>-<release>/`), the four tables and source records;
  - the ported rules (`rules.go`: `TestReadRulesMatchUpstream`, `TestReleaseRulesMatchUpstream`), plus `TestFedoraPortMatchesUpstream`, `TestUbuntuPortMatchesUpstream`, `TestHTTPPathsMatchUpstream` and `TestCopiedFilesCarryNotice`;
  - the overlap rule, O4, and the parity goldens (`testdata/parity/`).
- Its "On a goval bump" list drops every deleted test and adds:
  - `TestBuildDeterministic`;
  - `TestCaptureSourcesCoverBuild`;
  - `TestParity`. A goval model change shows up there, and in `TestOvalFieldCoverage`.

- [ ] **Step 5: List the `docs/architecture/` updates**

Append "What phase 2 (`oval`) built that these updates must record" to the spec's existing section, in the same style as phase 1's. Do not edit `docs/architecture/`. Cover:
- `04-DOMAIN-MODEL.md`'s OVAL storage row;
- `06-ARCHITECTURE.md`: "Database setup" (`Prepare` creates `cve`, `cpe` and `meta`), "Serve's connection bounds" (28), and the OVAL module's package detail, now with no snapshot, no linkname and no orphan delete;
- `02-REQUIREMENTS.md` CON-002;
- `01-PROBLEM-STATEMENT.md`;
- `05-ARCHITECTURE-EVALUATION.md`;
- `08-IMPLEMENTATION-ROADMAP.md`: 40 becomes 28, and phase 2 as built;
- `09-VALIDATION-PLAN.md`: the OVAL parity goldens and `compare.sh … oval`;
- the archived `oval-source` scenario "SUSE service pack fails part way", superseded by O4;
- the departures recorded in this phase:
  - no CVE form check on `advisory`;
  - FK enforcement for every build;
  - per-key definition reads;
  - non-normalized releases read their own item.

- [ ] **Step 6: Run the full verification**

Run `make check && make test-integration && make e2e && git diff --exit-code api/`. Expected: every step PASSes, and `api/` is unchanged.

- [ ] **Step 7: Commit** `owned-sqlite-storage: oval deployment checks, real-data comparison and docs`

---

## After this plan

Stop for the owner, who reviews and starts phase 3 (`cpe`). Phase 3 reuses:
- `store.Reader` with its orphan release and failed-open cache;
- `FileSource`;
- the parity pattern with `parityEqual`-style multiset comparison;
- `compare.sh` with a `cpe` mode.

`db.ReadFailure` lives in `internal/db`, which phase 4 deletes. Lift it into `internal/api` or `internal/store` then.
