# Design

## Context

See `proposal.md` (Why, What Changes) for motivation and scope. This section covers only the state that shapes the approach.

- **Upstream, pinned at goval-dictionary v0.15.3 (CON-003), tag commit `2f5e347e8c3a`, read with `gh api` on 2026-11-26.**
  - **`db.DB` (`db/db.go`):** `OpenDB(dbType, dbPath string, debugSQL bool, Option)`, `CloseDB`, `MigrateDB`, `IsGovalDictModelV1`, `GetFetchMeta`, `UpsertFetchMeta`, `GetByPackName(family, osVer, packName, arch)`, `GetByCveID(family, osVer, cveID, arch)`, `GetAdvisories(family, osVer) (map[string][]string, error)`, `InsertOval(*models.Root)`, `CountDefs`, `GetLastModified`. The exported `NewDB` runs `newDB`, `OpenDB`, `IsGovalDictModelV1` and `MigrateDB`. The unexported `newDB(dbType string) (DB, error)` only builds `&RDBDriver{name: dbType}`, whose `Name()` is `"postgres"`.
  - **Tables** (`MigrateDB`, no foreign keys): `fetch_meta`, `roots`, `definitions`, `packages`, `references`, `advisories`, `cves`, `bugzillas`, `resolutions`, `components`, `cpes`, `debians`. Indexes exist on every `*_id` column and on `packages.name`; there are none on `roots(family, os_version)` or `cves.cve_id`. `models.LatestSchemaVersion` is 2.
  - **`InsertOval`** (`db/rdb.go:409-520`):
    - normalises family and release (`formatFamilyAndOSVer`), opens one transaction (the `Begin` error is not checked), and finds the first root with that family and release;
    - deletes the root's definitions and their children in chunks of 998, then the root itself;
    - inserts the new root with the caller's raw values, then its definitions, CVEs and packages in `batch-size` chunks;
    - returns `tx.Commit().Error`.

    One root, one transaction; the commit result is checked, unlike go-cpe's. Readers see a root either old or new.
  - **Reads** (`db/rdb.go:191-406`):
    - `GetByPackName` joins `roots` (family, release) and `packages` (`packages.name = ?`, plus `packages.arch = ?` for amazon, oracle and fedora when `arch` is given). It preloads the advisory with its CVEs, bugzillas, resolutions with components and CPEs, the references, *every* package of each definition, and Debian's record. There is no limit (`FindInBatches(998)` only batches).
    - `GetByCveID` does the same through `advisories` and `cves.cve_id = ?`.
    - Both deduplicate only SUSE families, by `DefinitionID`. Red Hat packages go through `filterByRedHatMajor`. For the other families, a definition with several matching package rows comes back once per row.
    - `GetAdvisories` reads a release's definitions with their CVEs and maps advisory IDs to CVE IDs, one rule per family: Debian by DSA; Ubuntu by USN reference URL (`LIKE`); Red Hat and Oracle by RHSA and ELSA reference; Amazon and Fedora by title, without deduplication; SUSE by `SUSE-SU` reference. Alpine and unknown families get `nil`.
    - **Debian's rule is `Preload("Debian", "dsa != \"\"")` (`db/rdb.go:318`).** In PostgreSQL `""` is a zero-length delimited identifier, so this read fails there. It works on SQLite and MySQL, where `""` is a string.
    - `formatFamilyAndOSVer` maps a release before every read:
      - `major` for debian, redhat, oracle and fedora;
      - `majorDotMinor` for ubuntu, alpine and the SUSE families;
      - for amazon, `getAmazonLinuxVer`: `2023`, `2022`, `2`, else `"1"`.
  - **Fetch commands** (`commands/fetch-<distro>.go`) all do `NewDB`, the `fetch_meta` schema check and upsert, one fetcher call, a per-distro `ConvertToModel`, one `InsertOval` per root, then `LastFetchedAt`. Fedora's command skips the final stamp.

    | Family | Fetcher | Release handling | Roots per item |
    |---|---|---|---|
    | debian | `fetcher/debian.FetchFiles` (`www.debian.org/security/oval/oval-definitions-<codename>.xml.bz2`) | 7 to 13 by codename; others skipped with a warning | 1 |
    | ubuntu | `fetcher/ubuntu.FetchFiles` (`security-metadata.canonical.com/oval/oci.com.ubuntu.<codename>.cve.oval.xml.bz2`) | switch from 14.04 to 25.04; others skipped | 1 |
    | alpine | `fetcher/alpine.FetchFiles` (`secdb.alpinelinux.org/v<ver>/main.yaml` and `community.yaml`) | none; a 404 fails | 1 (main and community merged) |
    | redhat | `fetcher/redhat.FetchFiles`: OVAL v2 `rhel-<v>-including-unpatched` and friends, plus, for 8 and 9, the frozen v1 archive `oval_v1_20230706.tar.gz` (27 MB, once per release) | 1 to 3 skipped | 1 (`ConvertToModel` deduplicates by definition ID) |
    | oracle | `fetcher/oracle.FetchFiles()` (`linux.oracle.com/security/oval/com.oracle.elsa-all.xml.bz2`, about 288 MB decompressed) | the command keeps the requested releases (`slices.Contains(args, osVer)`); an unknown one inserts nothing, with no error | 1 |
    | amazon | `fetcher/amazon.FetchFiles` (mirror lists on `cdn.amazonlinux.com`; for 2, the extras catalog on **plain-HTTP** `amazonlinux.default.amazonaws.com`, which has no HTTPS endpoint, checked 2026-11-26) | 1, 2, 2022, 2023; others skipped with no error | 1 |
    | fedora | `fetcher/fedora.FetchUpdateInfosFedora`, which **fails** on the 404 Modular repository (S3) | at least 32 | 1 |
    | suse | `fetcher/suse.FetchFiles` (`ftp.suse.com/pub/projects/security/oval/<type>.<ver>.xml.gz`) | none | **one per service pack** (SLES 15: 15 and 15.1 to 15.7; SLES 12: 12 and 12.1 to 12.5; Leap: 1) |

    No fetcher runs `git` or reads GHCR. `fetcher/util.FetchFeedFiles` reads each body fully into memory through an `http.Client` with no timeout, and `http-proxy` replaces its transport.
  - **Globals** goval's library packages read: `batch-size`, `log-json`, `no-details` and `http-proxy`, all set today (`internal/ingest/upstream.go`), plus `config.Revision`, which also goes into the User-Agent.
- **Spike S3** (`spikes/s3/RESULT.md`):
  - SUSE loads, at a peak of 6,979 MiB heap for SLES 15.
  - Fedora loads once the Modular request is dropped (owner decision S3 D1: port it).
  - The SUSE service-pack roots exist.
  - Leap 15.6 is past end of life and its file is frozen.
- **Our seams**, unchanged since `add-cpe-module`:
  - `ingest.Source`, whose `Item` already carries `Family` and `Release`; `ingest.Select` with `--family`/`--release`; `ingest.StatusKey`, which reports the family as `feed`;
  - `newSources`, `moduleDeps` and `modules` in `cmd/vulnfeed/modules.go`, which already reserves the `oval` slot before `msrc`;
  - `api.Paginate`, `api.ObjectPageQuery` and `api.Page[T]`;
  - `db.SourceDSN` and the `IsUndefinedTable`/`IsUnreachable` checks in `internal/db/pgerr.go`;
  - the `source-oval` depguard rule (`.golangci.yml:57-65`).
- **Status semantics as built:** `stale` is measured from `lastSuccessAt` (`internal/status/status.go:54-71`). A release whose upstream file has stopped changing but still loads stays `ok`. `06-ARCHITECTURE.md`'s "AL2 reached end of support … so it will show `stale`" is therefore not what the code does (Q-008).

## Goals / Non-Goals

**Goals:**
- FR-007 and FR-008 with the guarantees the other sources give: empty answers before the first load, 503 while the database is away, stable cursors, and, for OVAL, BR-003's 404 for anything not configured.
- Keep goval's types inside `internal/source/oval`; only our DTOs reach the API.
- Make an upstream bump visible. A link failure if `newDB` changes. A failing test if a goval model gains or loses a field, if the ported Fedora fetcher drifts from upstream's, or if our one own read disagrees with upstream's rule.
- Turn upstream's silent skips (an unknown Oracle or Amazon release) into recorded failures.

**Non-Goals:**
- Writing to goval's tables outside `InsertOval`, or adding indexes to them.
- Comparing package versions (OOS-001). Answers list definitions; clients compare.
- Tuning ingest. `batch-size` stays 25 (S4 D2); TEST-019 measures.
- Changing `stale` derivation (Q-008 stays open, O6).

## Decisions

### Owner decisions

**Taken before planning:**

| # | Question | Chosen |
|---|---|---|
| S3 D1 (2026-11-26) | Fedora 45/44 fail in goval's `fetcher/fedora` | Port its non-modular half into this module; keep Fedora in the default matrix (D4) |

**Raised by this design, answered by the owner (2026-11-26).** The owner chose the recommended option for every one; each is linked to the decision that uses it:

| # | Question | Options | Chosen |
|---|---|---|---|
| O1 | How SUSE service-pack releases are served (D8) | a. A configured SUSE release with no dot (`15`) also serves `15.<n>`; a request for `15.7` reads the 15.7 root. b. Serve only the configured name: `15` returns the GA root, and the service packs (161,439 of SLES 15's 171,653 definitions) are unreachable. c. List service packs in configuration (`15.7`, `15.6`, …) and map each to its file | **a** |
| O2 | Family names in configuration keys, `--family`, `/v1/sources` and the API path (D3) | a. The configuration keys: `debian` … `fedora`, `suse-enterprise-server`, `opensuse-leap` (SUSE nested under `suse:` in configuration, as 06-ARCHITECTURE.md shows). b. goval's family strings: `suse.linux.enterprise.server`, `opensuse.leap` | **a** |
| O3 | `OvalDefinition`'s fields, which `04-DOMAIN-MODEL.md` leaves TBD (D10) | a. Every field goval stores, as stored, with the date placeholders dropped (D10). b. A subset: id, title, description, severity, CVE IDs, package name, version, arch | **a** |
| O4 | How `listOvalAdvisories` reads (D9) | a. Upstream's `GetAdvisories` for every family except Debian; Debian through one narrow read of our own, held to upstream's rule by a test on SQLite. b. Narrow reads for every family, held to `GetAdvisories` by tests. c. Upstream only: Debian advisories fail on PostgreSQL (500) | **a** |
| O5 | ADR sign-offs (D14) | a. Accept ADR-007 (this change builds its release scope in configuration; bump PRs stay phase 4) and the ADR-001 amendment note for the Fedora fetcher port (D4). b. Amendment note only; ADR-007 stays Proposed and this change relies on CON-005 alone | **a** |
| O6 | End-of-life releases in the default matrix: Leap 15.6 (EOL 2026-04-30, file frozen since 2026-06-25) and Amazon Linux 2 (end of support 2026-06-30). AL2's extras catalog is plain HTTP only (D5) | a. Keep both; correct 06-ARCHITECTURE.md's "will show `stale`" (it stays `ok` while it loads); record AL2's plain-HTTP catalog as a trust-boundary exception for phase 4's `review-security-pass`; Q-008 stays open. b. Drop both from the defaults (OOS-005 gains them); users can list them. c. Keep both and answer Q-008 now: `stale` also fires on an unchanged upstream timestamp | **a** |
| O7 | TEST-019 gates for OVAL (D13) | As written in D13, or other thresholds. A failed gate stops apply for the owner, as O6 and O7 did in `add-cpe-module` | **As written** |

**Raised at apply, answered by the owner (2026-11-26):**

| # | Question | Options | Chosen |
|---|---|---|---|
| O8 | goval v0.15.3's Ubuntu converter recognises none of the phrases in Canonical's current OVAL feeds, so every Ubuntu definition loads with no packages (D15) | a. Port `models/ubuntu`'s converter into the module and add the generator v2 phrases: "is affected and has been fixed" gives a package with its fixed version, "might be affected and may need fixing" gives a `notFixedYet` package; parse RFC 3339 dates; hold the port to upstream with a hash test; extend the ADR-001 amendment note. b. As a, but skip "might be affected" as goval skips its closest old phrase (needs-triage). c. Accept upstream as pinned: no Ubuntu packages, documented. d. Drop Ubuntu from the default matrix | **a** (recommended) |
| O9 | TEST-019 failed the `listOvalByPackage` gate (64 MB, 5 s warm): SLES 15.7 `OES-release` 215.6 MB in 5.2 s, Ubuntu 22.04 `linux-riscv` 173 MB, RHEL 9 `kernel-rt` 93 MB (`measurements.md`; D16) | a. Page it, 25 per page by `definitionId`, through narrow reads of our own, held to goval's `GetByPackName` by a test; `listOvalByCve` stays unpaged. b. Page over goval's full read with a per-package cache. c. Accept, raise the gate. d. Trim `affectedPackages` to the requested package | **a** (recommended) |
| O10 | TEST-019 failed the advisory-cache gate (128 MB) as measured: 581 MB of `serve` container memory with all 30 roots' lists built, of which the lists' live data is about 111 MB (D9, D13) | a. Gate on the lists' live data, estimated from their entries, and accept; record container memory beside it; a unit test bounds the estimate. b. LRU of 16. c. Narrow advisory reads for every family. d. Raise the gate | **a** (recommended) |

**Defaults set without asking** (choices the design or a convention already settles):
- One item per family and release (`04-DOMAIN-MODEL.md`: "Per family and release"), so Oracle's 288 MB `elsa-all` and Red Hat's v1 archive download once per release (D3).
- A load that stores no definition for its release fails (D6). It is checked before anything is written, so the old rows stay.
- Unpaged answers are an object, `OvalDefinitions {definitions}`, not a bare array, so fields can be added later (ADR-004; as `CveBatch` and `CpeSearchResult`).
- Definitions are deduplicated and ordered by `definitionId` in our store, since upstream's join repeats them for non-SUSE families (D7).
- Release values: one number or two dot-separated numbers (`^[0-9]+(\.[0-9]+)?$`) at configuration load. That covers every configured release and keeps path and URL characters out. There is no per-family whitelist: adding a release goval supports stays a configuration change (ADR-007), and a release goval skips fails the load (D6).
- `{family}`, `{release}` and `{name}` are plain path strings, so the contract does not depend on configuration (TEST-014). `{name}` is 1 to 256 characters.
- Code shared in kind with `cve`/`cpe` (the error classification already in `internal/db/pgerr.go`; the cache shape) is copied, not lifted, as `add-cpe-module` D16 did.

### D1. Module layout and roles

`internal/source/oval` owns all of it, one concern per file, mirroring `internal/source/cpe`:

| File | Holds | DB role |
|---|---|---|
| `source.go` | `Source` (`ingest.Source`): items from `sources.oval` in fixed order, `StaleAfter`, `UpstreamVersion`, `ApplyUpstreamSettings`; `WithFetchSteps` for tests | none |
| `families.go` | The family table: our name, goval's family string, fetch step, root builder, and whether service packs apply (D3, D8) | none |
| `load.go` | `Load`: the shared command body (D3), the empty-load check (D6) | ingest DSN, `search_path=oval`, migrating through `NewDB` |
| `glue_<distro>.go` | The ported fetch-and-build body of each `commands/fetch-<distro>.go`, without cobra or `SetLogger` (D3) | none |
| `fetch.go` | Each family's default fetch step: the upstream fetcher call of its command, or the ported Fedora fetcher (D3) | none |
| `fedora.go` | The ported non-modular `fetcher/fedora` (D4) | none |
| `ubuntu.go` | The ported `models/ubuntu` converter with Canonical's generator v2 phrases (D15, O8) | none |
| `driver.go`, `driver.s` | `//go:linkname newDB github.com/vulsio/goval-dictionary/db.newDB` (D7) | none |
| `store.go` | Lazy driver and read pool, `ErrUnavailable`, error classification, the configuration snapshot (D7, D8, D11) | serve DSN, `search_path=oval`, read-only, `OpenDB` only |
| `debian_advisories.go`, `table.go` | The narrow Debian advisory read (O4 a) and the table and column names of our reads from goval's models (D9, D16) | serve, read-only pool |
| `pages.go` | `listOvalByPackage`'s pages: the narrow read of matching definition IDs and the load of one page's definitions (D16, O9) | serve, read-only pool |
| `lists.go`, `order.go` | The advisory cache and cursor order (D9) | none |
| `dto.go`, `map.go` | DTOs and mappers (D10) | none |
| `api.go` | `Register(Reader, *slog.Logger) api.Module`: the three operations | none |
| `version.go` | goval's version from build info; sets goval's `config.Revision` (D2) | none |

### D2. Upstream revision (follows `add-cve-module` D2)

- `version.go` reads `runtime/debug.ReadBuildInfo()` for `github.com/vulsio/goval-dictionary`, preferring a `Replace` version, else `unknown`. `UpstreamVersion()` returns it.
- `ApplyUpstreamSettings()` sets `github.com/vulsio/goval-dictionary/config.Revision` to it. `config.Version` stays empty, as goval's release build would set it through ldflags. `ingest` calls it once per planned source; `serve` and `spec` never do (`cmd/vulnfeed/upstream_settings_test.go` asserts that).
- No new viper key: goval reads `batch-size`, `log-json`, `no-details` and `http-proxy`, all set by `SetUpstreamSettings`. `threads`, `wait`, `full` and `without-jvncert` are not read by goval (survey, 2026-11-26) and are harmless.

### D3. Items and loads, ported per distro (follows `add-cpe-module` D3)

**Items.** `Items()` lists, in the family order of the `oval-source` spec, one `ingest.Item{Family, Release, Enabled: true, Switch: "sources.oval.<key>"}` per configured release. `Family` is our name (O2 a). A family's list can be emptied in configuration; there is no per-item switch, because an unlisted release is unconfigured (BR-003), not disabled (BR-002).

**Families** (`families.go`):

| Our name (O2 a) | Configuration key | goval family | Fetch (ported command body) |
|---|---|---|---|
| `debian` | `sources.oval.debian` | `debian` | `fetcher/debian.FetchFiles([]string{rel})`, `models/debian.ConvertToModel` |
| `ubuntu` | `sources.oval.ubuntu` | `ubuntu` | `fetcher/ubuntu.FetchFiles`, the ported converter (D15) in place of `models/ubuntu.ConvertToModel` |
| `alpine` | `sources.oval.alpine` | `alpine` | `fetcher/alpine.FetchFiles`, `models/alpine.ConvertToModel` per file, merged |
| `redhat` | `sources.oval.redhat` | `redhat` | `fetcher/redhat.FetchFiles`, `models/redhat.ConvertToModel(v, roots)` in upstream's file order |
| `oracle` | `sources.oval.oracle` | `oracle` | `fetcher/oracle.FetchFiles()`, `models/oracle.ConvertToModel`, keep `rel` only |
| `amazon` | `sources.oval.amazon` | `amazon` | `fetcher/amazon.FetchFiles`, `models/amazon.ConvertToModel` |
| `fedora` | `sources.oval.fedora` | `fedora` | the ported fetcher (D4), `models/fedora.ConvertToModel` |
| `suse-enterprise-server` | `sources.oval.suse.suse-enterprise-server` | `suse.linux.enterprise.server` | `fetcher/suse.FetchFiles`, `models/suse.ConvertToModel(filename, root)`; one root per service pack |
| `opensuse-leap` | `sources.oval.suse.opensuse-leap` | `opensuse.leap` | as above |

**Each step is split in two:**
- a *fetch* returns the raw bodies, using the network, and tests replace it;
- a pure *build* turns bodies into `[]models.Root`, which TEST-009 drives with sample files.

`Load` then runs the shared body:

```
drv := db.NewDB("postgres", sourceDSN, false, db.Option{})   // migrates the oval schema (ingest role)
defer drv.CloseDB()
meta := drv.GetFetchMeta(); if meta.OutDated() -> error ("schema version is old")
drv.UpsertFetchMeta(meta)
roots := build(fetch(rel))                                    // whole release in memory; nothing written yet
check roots hold definitions for rel (D6)                     // fails before any write
for each root: drv.InsertOval(&root)                          // one transaction per root
meta.LastFetchedAt = time.Now(); drv.UpsertFetchMeta(meta)    // Fedora too, unlike its upstream command
```

- **Timestamps:** each build keeps its command's timestamp parse (a parse error fails the load) and its three-day warning, which log15 routes into our JSON log.
- **Failure behaviour:** a failed fetch or build writes nothing. A failed `InsertOval` rolls back its root, so a failed release keeps its rows (BR-004), except that a SUSE release's earlier service-pack roots in the same load are already committed (spec scenario "SUSE service pack fails part way"; Risks). The framework records the item `unavailable` (ADR-006).
- **Why port, not call:** the commands read the database type and path from global viper and set the logger, as go-cve's and go-cpe's do.
- **Known limits:** goval ignores `ctx`, and its HTTP client has no timeout, so a hung download blocks the run until it is killed (Risks).

### D4. The Fedora fetcher (owner decision S3 D1)

- **What:** `fedora.go` ports `fetcher/fedora` at v0.15.3 (Apache-2.0, attribution in the file header and `third_party/goval-dictionary/LICENSE`). It keeps `FetchUpdateInfosFedora` minus `fetchModulesFedora` and the merge, plus the unexported helpers it needs: request building with the archive and current URLs, `repomd.xml` parsing, updateinfo decoding and security filtering, the Bugzilla CVE lookup, and package deduplication. The shape is `spikes/s3/fedora_diag.go`, which loaded Fedora 45 (290 definitions) and 44 (546).
- **Change against upstream:** only the Modular request and merge are dropped. The base URLs become package variables, so tests serve `repomd.xml`, updateinfo and Bugzilla answers from `httptest`.
- **Tests:** TEST-009 golden for the build, and the fetch against `httptest`, including one Bugzilla lookup. A bump check, `TestFedoraPortMatchesUpstream`, holds the port to upstream's `fetcher/fedora` source at the pinned version: it hashes the upstream functions we copied, read from the module cache through `go list -m -json`, and fails when a goval bump changes them. The hash list is updated by hand after reviewing the diff.
- **ADR-001 amendment note** (wording for O5 and O8, applied by `sync-docs-add-oval-module`): "*Note, 2026-11-26 (owner, spike S3 D1 and `add-oval-module` O8):* the `oval` module also ports two pieces of goval beyond command glue, each because upstream as pinned cannot read a vendor's current feed: the non-modular half of `fetcher/fedora` (goval's fetcher requires Fedora's retired Modular repository) and the `models/ubuntu` converter (goval's recognises none of the phrases Canonical's OVAL generator v2 writes, so it loads no Ubuntu packages). `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream` flag any upstream change to them on a bump. The decision is unchanged."

### D5. Trust boundary: Amazon Linux 2's extras catalog (O6)

goval fetches `http://amazonlinux.default.amazonaws.com/2/extras-catalog.json` over plain HTTP, and the host has no HTTPS endpoint (checked 2026-11-26). The catalog's topic names become path segments of HTTPS URLs on the fixed host `cdn.amazonlinux.com`.

An on-path attacker could therefore hide extras topics, which drops their advisories, or steer which `cdn.amazonlinux.com` paths are read. They could not change the host or the TLS-fetched advisory data itself.

Under O6 a, this is recorded as an exception to 06-ARCHITECTURE.md's "Fetches use TLS" and carried into phase 4's `review-security-pass`. Under O6 b, AL2 leaves the defaults, and a user who lists `2` accepts the exception.

### D6. Empty loads fail (new)

After `build` and before any write, `Load` counts the definitions in the roots for the item's release: the root whose release equals it, or, for a SUSE family with no dot in the release, also its `<rel>.<n>` roots. With none, the load fails with `no definitions loaded for <family> <release>`, before `InsertOval` touches anything.

This turns upstream's silent skips into recorded failures: Oracle's filtered-out release, Amazon's "Skip unknown amazon", and Debian's and Ubuntu's unknown codenames. *Alternative:* per-family whitelists at configuration load would duplicate goval's version switches and break ADR-007's "adding a release needs no code change" whenever goval adds one. Rejected.

### D7. The read driver and the two lookups (follows `add-cpe-module` D4)

- **Driver:** `driver.go` links `newDB` to `github.com/vulsio/goval-dictionary/db.newDB` (bodyless declaration, `import _ "unsafe"`, empty `driver.s`). `TestNewDBName` asserts `newDB("postgres").Name() == "postgres"` (TEST-021). The store opens it with `OpenDB("postgres", serveSourceDSN, false, db.Option{})` on the first request that needs it, under a mutex, keeping a success and retrying a failure. `openCause` keeps upstream's DSN-repeating error text out of the log.
- **`listOvalByPackage`:** paged through our own reads since O9 (D16); `GetByPackName(gfam, rel, name, arch)` is what they are held to.
- **`listOvalByCve`:** `GetByCveID(gfam, rel, cveID, arch)`. Both run through the driver, after the configuration check (D8).
- **Then, in our store:**
  - deduplicate by the definition's row ID (upstream repeats a definition once per matching package row for non-SUSE families);
  - sort by `definitionId`, then row ID, in byte order;
  - map to DTOs.
- **`arch`** is passed through. goval applies it only for amazon, oracle and fedora; for the other families it has no effect, and the operation's description says so.
- **Size:** answers are unbounded (a package in hundreds of definitions, each with all its packages and CPEs). S3 data suggests SLES 15's most-referenced package spans 2,779 definitions, averaging 38 packages and 42 CPEs each. D13 measures the worst case and gates it.

### D8. Only configured releases are served (BR-003; O1)

The store holds a snapshot of `sources.oval` taken when `serve` starts (as `cpe`'s switches are). Before any read, it resolves `{family}` and `{release}`:
- `{family}` must be one of our nine names with at least one configured release, else 404;
- `{release}` must equal a configured release of that family. Under O1 a, for a SUSE family whose configured release has no dot, `{release}` may also be `<rel>.<n>` with `n` digits, else 404;
- the resolved goval family and release go to the reads. goval's normalisation (`majorDotMinor`) leaves `15.7` as `15.7`.

The 404 is problem+json saying the family or release is not configured, without reading, so rows kept from an earlier configuration are never served. The service-pack rule covers SLES files, the only SUSE files with several roots (S3). Leap's configured releases already carry a dot, so they get no children.

### D9. Advisories: cache, cursors, Debian (FR-008, ADR-005; O4)

- **Read (O4 a):**
  - For every family but Debian: `GetAdvisories(gfam, rel)` through the driver. Alpine answers `nil`, which becomes an empty list.
  - For Debian: one narrow read of our own through the read-only `pgxpool`, upstream's rule written for PostgreSQL. It selects `debians.dsa` and `cves.cve_id` for the release's root, joining `definitions`, `debians` (`dsa <> ''`), `advisories` and `cves`. Table and column names come from goval's models through `gorm.io/gorm/schema` with GORM's default naming (`table.go`), as `cpe` does.
  - `TestDebianAdvisoriesMatchUpstream` loads the same fixture into a SQLite goval database through `NewDB("sqlite3", …)`, where upstream's rule works, and into PostgreSQL. It asserts our read equals upstream's `GetAdvisories` result. goval already depends on the pure-Go `glebarez/sqlite`.
- **Items:** `OvalAdvisoryCves {advisoryId, cveIds}`, with `cveIds` deduplicated and sorted numerically (year, then number), since Amazon and Fedora repeat them upstream. The name differs from the CVE module's `AdvisoryCves`, because schema names must be unique and modules do not share types.
- **Cache (`lists.go`):** a copy of `cpe`'s shape: one sorted list per (family, release), built on first request, one build per key at a time, failed builds not kept, nothing on a timer. The stamp is `GetLastModified(gfam, rel)`, the root's load time, which changes on every load of that release; a changed stamp drops that key only. An LRU of 64 bounds the service-pack keys. A `42P01` means never loaded: an empty page, nothing built. So does a release whose root does not exist yet: goval's `GetLastModified` then answers "now minus 100 years", which changes on every call, so a stamp before 1970 is read as never loaded and nothing is cached (found at apply).
- **Paging:** `api.ObjectPageQuery` (limit 1 to 25, default 25), cursor key `advisoryId`, byte order, sorted in Go. Page schema `PageOvalAdvisoryCves`.

### D10. DTOs, golden and coverage tests (ADR-003, TEST-008; O3)

Under O3 a, every stored field is mapped, with values as stored (BR-001):

| DTO | Fields |
|---|---|
| `OvalDefinitions` | `definitions[]` |
| `OvalDefinition` | `definitionId`, `title`, `description`, `advisory`, `debian` (omitted unless Debian), `affectedPackages[]`, `references[]` |
| `OvalAdvisory` | `severity`, `cves[]`, `bugzillas[]`, `affectedResolutions[]`, `affectedCpes[]` (strings), `affectedRepository`, `issued`, `updated` |
| `OvalCve` | `cveId`, `cvss2`, `cvss3`, `cwe`, `impact`, `href`, `public` (strings, as published) |
| `OvalBugzilla` | `bugzillaId`, `url`, `title` |
| `OvalResolution` | `state`, `components[]` (strings) |
| `OvalPackage` | `name`, `version`, `arch`, `notFixedYet`, `modularityLabel` |
| `OvalReference` | `source`, `refId`, `refUrl` |
| `OvalDebian` | `dsa`, `moreInfo`, `date` |
| `OvalAdvisoryCves` | `advisoryId`, `cveIds[]` |

- **Dates:** `issued`, `updated` and Debian's `date` are RFC 3339. They are omitted when unknown: goval's zero time, or the `1000-01-01` placeholder its SUSE converter writes.
- **Not exposed:** row IDs; `Root.Family`, `OSVersion` and `Timestamp`, which the path already gives or are load times.
- **Name collisions:** none (`CveReference` and `AdvisoryCves` stay the CVE module's); `internal/api` rejects a duplicate anyway.
- **Golden tests:** `testdata/*.golden.json` for definitions of each family and an advisory page, from structs built in test code; `-update` regenerates them.
- **Field-coverage test:** walks `models.Definition`, `Advisory`, `Cve`, `Bugzilla`, `Resolution`, `Component`, `Cpe`, `Package`, `Reference` and `Debian`. Each field must be mapped, or omitted with a reason. An added or removed upstream field fails it.
- **TEST-009:** one golden test per distro over small sample feed files in `testdata/feeds/`. Each drives the pure build step: expected roots and definition counts. It includes Oracle's filter by release and SUSE's service-pack split.

### D11. Before the first load, unreachable database (follows `add-cpe-module` D9)

- **Never loaded:** SQLSTATE `42P01` from any read, the stamp included, is read as an empty source: empty `definitions`, an empty page.
- **Unreachable:** a failed open, or a read failing as `db.IsUnreachable` classifies it, gives `ErrUnavailable`: 503 problem+json naming no host, role or password. Any other read error is a 500 that hides its cause; the cause is logged.
- **`spec`** registers the same operations with a nil reader, so the contract never depends on configuration (TEST-014).

### D12. Configuration and wiring (follows `add-cpe-module` D11, D12)

- **`internal/config`** gains `Sources.OVAL` (`OVALSource`):
  - `Debian`, `Ubuntu`, `Alpine`, `RedHat`, `Oracle`, `Amazon`, `Fedora` (`[]string`);
  - `SUSE` with `SUSEEnterpriseServer` and `OpenSUSELeap` (`mapstructure:"suse-enterprise-server"`, `"opensuse-leap"`);
  - `StaleAfter`.

  Defaults are the 06-ARCHITECTURE.md matrix. Validation:
  - each release matches `^[0-9]+(\.[0-9]+)?$`;
  - no release is repeated within a family;
  - `UnmarshalExact` rejects unknown families.
- **Environment:**
  - The key replacer becomes `strings.NewReplacer(".", "_", "-", "_")`. That is safe: no existing key contains `-`. So `VULNFEED_SOURCES_OVAL_SUSE_OPENSUSE_LEAP=16.0` works.
  - Lists from the environment are comma-separated. At viper v1.21.0 the default decode hook is viper's own `stringToWeakSliceHookFunc(",")` (`viper.go`, `defaultDecoderConfig`; checked at apply on 2026-11-26), which splits on `,` and reads an empty string as an empty list. `Load` splits the same way itself before validating, then sets the checked list, so decoding cannot read it differently.
  - A YAML number is not a release: an unquoted `3.20` or `16.0` is a float, which weak decoding would turn into `"3.2"` or `"16"`. Floats are rejected with a hint to quote; YAML integers (`[13, 12]`) are accepted as their decimal strings. (Found at apply; this tightens the spec's "anything else is rejected" without changing it.)
  - Viper treats an empty environment variable as unset (`AllowEmptyEnv` false), so emptying a family needs the config file (`fedora: []`). `deploy/README.md` says so.
- **Wiring in `cmd/vulnfeed`:**
  - `newSources` returns `cve`, `cpe`, `oval`, `msrc`, matching `db.SourceSchemas`;
  - `moduleDeps` gains `OVAL oval.Reader`, and `modules` appends `oval.Register(d.OVAL, logger)` before `msrc`;
  - `serve` builds `oval.NewStore(cfg.Database.ServeDSN, cfg.Sources.OVAL, logger)`, opening nothing at start, and `newServeHandler` closes it.
- **`deploy/config.yaml`** gains the commented `sources.oval` block; `TestLoadComposeConfigFile` still asserts it equals the defaults.
- **`deploy/e2e.sh` (TEST-017, OVAL part):**
  - `compose run --rm ingest oval --family alpine --release 3.24`, then exit 0;
  - pick a package and a CVE from `oval.packages` and `oval.cves` with `psql`;
  - assert `listOvalByPackage` and `listOvalByCve` are 200 with definitions, and `listOvalAdvisories` is 200 with an empty page (Alpine);
  - `listOvalByPackage` for `debian/11` is 404;
  - with a config file listing alpine `3.99`, `ingest oval --family alpine --release 3.99` exits 1 and `/v1/sources` shows it `unavailable`. That is a real missing URL, since `secdb` answers 404.

### D13. Measurement and gates (TEST-019, NFR-003; O7)

**Run:** one full default `ingest oval` on `vulnfeed-local`, by hand, recorded in `openspec/changes/add-oval-module/measurements.md`:
- wall time per release; `pg_total_relation_size` over the `oval` schema; definitions and package rows per root;
- peak memory of the ingest container (cgroup `memory.peak`);
- for the largest answers: the package with the most definitions in each family's largest release (found by SQL), plus one CVE per family. Response bytes and first and warm latency of `listOvalByPackage` and `listOvalByCve`;
- first and warm latency of `listOvalAdvisories` for SLES 15.7 and Debian 12; `serve` memory with every release's advisories cached.

**Gates** (O7; apply stops for the owner if one fails):
- **Peak ingest memory at most 8 GiB.** S3 measured 6,979 MiB of heap for SLES 15 alone, above CVE's 6.3 GiB container peak, so the CVE figure cannot be the gate. Fallback options are the owner's.
- **`listOvalByPackage` worst case at most 64 MB and 5 s warm.** Fallback: paging it, before v0.1.0 publishes the contract.
- **`listOvalByCve` at most 1 s warm.** There is no index on `cves.cve_id`, and adding one would write goval's schema. Fallback options are the owner's.
- **Advisory caches in `serve` at most 128 MB.**

**Outcome (2026-11-26, `measurements.md`):** ingest memory and `listOvalByCve` pass. The other two failed and the owner chose:
- `listOvalByPackage`: paged (O9, D16). The gate now applies per page: at most 64 MB and 5 s warm for the worst package's first, middle and last pages, measured again (task 13.2).
- Advisory caches: the gate applies to the lists' live data, estimated from their entries (40 bytes per advisory, 16 bytes per string header, plus string bytes): about 111 MB for all 30 roots, under 128 MB (O10). `serve`'s container memory (581 MB once every list is built, mostly what building them left behind) is recorded beside it, not gated. The estimate is logged with each build (`advisoryListBytes`).

### D16. `listOvalByPackage` is paged (owner decision O9, raised at apply)

**Why:** TEST-019 (`measurements.md`) measured unpaged answers of up to 215.6 MB in 5.2 s warm. goval's `GetByPackName` preloads every matching definition with all its packages, CPEs and references, with no limit.

**Contract:** `listOvalByPackage` takes `api.ObjectPageQuery` (`limit` 1 to 25, default 25; `cursor`) and answers `api.Page[OvalDefinition]` (schema `PageOvalDefinition`), ordered by `definitionId` in byte order. The cursor key is the `definitionId`: it is unique within a root (525,486 definitions, 525,486 distinct (root, `definitionId`) pairs in the measured load), so a page after a reload resumes after the last ID returned (spec pagination, "Cursors survive a re-ingest"). `listOvalByCve` stays unpaged (`OvalDefinitions`): its largest measured answer is 87 KB. The contract is not yet published (v0.1.0 untagged), so no SDK breaks.

**Reads** (`pages.go`, as the read-only role, names from goval's models through `table.go`):
1. *Matching IDs:* `SELECT DISTINCT definitions.id, definitions.definition_id` joining `roots` (family, release) and `packages` (`name = $n`, plus `arch = $a` for amazon, oracle and fedora when `arch` is given), as `GetByPackName` filters. Sorted in Go by `definitionId`, then paged with `api.Paginate`. The release is normalised as goval's `formatFamilyAndOSVer` does (`major` for debian, redhat, oracle and fedora; Amazon's `2023`/`2022`/`2`/`1`; unchanged otherwise), held to it by `TestReleaseRulesMatchUpstream`, which hashes those upstream functions.
2. *One page:* the page's definitions by row ID through GORM on the read pool (`gorm.io/driver/postgres` over `stdlib.OpenDBFromPool`), with goval's models and the same preloads as `GetByPackName`: the advisory with CVEs, bugzillas, resolutions with components and CPEs, the references, Debian's record for Debian only, and `AffectedPacks` (`arch = ?` for amazon, oracle and fedora when given). Red Hat's packages go through a port of goval's `filterByRedHatMajor`, hashed by the same test.

**Held to upstream:** `TestPackagePagesMatchUpstream` walks every page at `limit=1` and at the default for fixture loads of each family and compares the concatenation with `definitions(GetByPackName(...))`, the unpaged answer.

**Cost:** two queries per page, the first over every matching ID (30,052 for SLES 15.7 `OES-release`); measured in TEST-019's re-run (task 13.2).

### D15. The Ubuntu converter (owner decision O8, raised at apply)

**Finding (2026-11-26, task 4.1).** Canonical's current feeds (`oci.com.ubuntu.<codename>.cve.oval.xml.bz2`, "Canonical OVAL Generator" product version 2) write each package's status in one of two phrases: "`<pkg>` source package in `<codename>`, is affected and has been fixed (note: '`<version>`')." and "…, might be affected and may need fixing.". goval v0.15.3's `walkCriterion` (`models/ubuntu/ubuntu.go`) knows only the older phrases ("was vulnerable but has been fixed", "is affected and needs fixing", …): 0 of 562,284 noble criteria and 0 of 947,580 jammy criteria matched. Every definition therefore loaded with no affected packages (each criterion logs "Failed to detect patch status"), and `public_date` (`2019-10-23T18:15:00Z`) matched none of its date layouts, giving 1000-01-01. v0.15.3 is goval's newest tag; the converter is unchanged since 2023-04.

**What (O8 a):** `ubuntu.go` ports goval v0.15.3's `models/ubuntu` converter (`ConvertToModel` and the helpers it calls, Apache-2.0, attribution in the header and `third_party/goval-dictionary`). `glue_ubuntu.go` calls it instead of `ubuntu.ConvertToModel`; goval's `ubuntu.Root` XML types are still used. Changes against upstream, and only these:
- `walkCriterion` also maps "is affected and has been fixed" to a package with the state's fixed version (as goval's "was vulnerable but has been fixed"), and "might be affected and may need fixing" to a `notFixedYet` package (as goval's "is affected and needs fixing"). Every older phrase keeps upstream's meaning, so a feed in the old form converts as before.
- `public_date` is also parsed as RFC 3339.
- The `no-details` branch is dropped: forbidigo bans package-level viper outside `internal/ingest/upstream.go`, and `ingest` sets `no-details` false, so the branch never runs.
- `parseObjects` skips an object whose comment names no package, where upstream indexes a nil match and panics, which would end the whole `ingest` run instead of failing one item.

**Consequence:** "might be affected" covers every status that is not released, which goval's older phrases split (needed, deferred, pending, ignored → `notFixedYet`; needs-triage → skipped). A package Canonical still triages is now listed `notFixedYet`. Clients see the same field either way; the API documents it.

**Tests:** TEST-009 golden over the noble sample (fixed versions, `notFixedYet`, dates); a sample in goval's older phrasing still converts as goval does; `TestUbuntuPortMatchesUpstream` hashes the upstream declarations the port copies, as `TestFedoraPortMatchesUpstream` does (D4).

### D14. ADRs and doc updates this change implies

**ADR check:**

| ADR | Status | This design |
|---|---|---|
| ADR-001 embed upstream libraries | Accepted | Embeds goval; `serve` never calls `NewDB`/`MigrateDB` (D7). The Fedora fetcher port and the Ubuntu converter port need an amendment note (D4, D15; O5, O8) |
| ADR-002 schema per source | Accepted | `search_path=oval` for both roles |
| ADR-003 own versioned DTOs | Accepted | D10 |
| ADR-004 server emits 3.0 | Accepted | Additive operations and schemas only; unpaged answers are objects |
| ADR-005 cursor pagination | Accepted (amended) | Cached sorted sets and keyset cursors (D9). The Debian narrow read adds a line to its bounded couplings, as `cpe`'s did |
| ADR-006 skip and flag | Accepted | Per-release, per-root rollback (D3) and the empty-load check (D6) |
| ADR-007 pinned upstream, config release scope | **Proposed** | This change builds its release scope in configuration. O5 asks the owner to accept it |
| ADR-008 no auth, loopback default | Accepted | Unaffected |

No conflict with an accepted ADR, so no superseding ADR is needed.

**Doc updates** (applied by `sync-docs-add-oval-module`, not here):
- **`06-ARCHITECTURE.md`:**
  - an "OVAL operations" section (D7 to D9, D11);
  - the `internal/source/oval` row (ported Fedora fetcher and Ubuntu converter included);
  - `sources.oval.stale_after` and the release-value rule in Configuration;
  - the `-` to `_` environment rule;
  - the release-matrix evidence: Fedora via the ported fetcher; Ubuntu via the ported converter (O8); SLES 12 verified; service packs (O1); the AL2 and Leap 15.6 rows corrected (O6);
  - the trust-boundary exception (D5);
  - `oval` under "`serve` drivers", and the Debian read and the paged package reads under "Narrow reads";
  - the API surface row of `listOvalByPackage`: paged, 25 (O9);
  - `make e2e`'s OVAL checks;
  - the module order sentence.
- **`04-DOMAIN-MODEL.md`:** `OvalDefinition` and its parts, closing "Package fields TBD" (O3); `OvalDefinitions`, `OvalAdvisoryCves`; the `ingest oval` row (per-root transactions; empty loads fail).
- **`02-REQUIREMENTS.md`:** FR-007 and FR-008 acceptance detail; NFR-003's OVAL numbers; "Concurrent ingest and serve" for goval (one transaction per root, commit checked; a SUSE release is several); A-003 (split by S3, Fedora met through the port).
- **`09-VALIDATION-PLAN.md`:** TEST-003, 004, 008, 009, 011, 012, 014, 017, 019 and 021 for OVAL; remove goval from "Claims that are not verified".
- **`08-IMPLEMENTATION-ROADMAP.md`:** phase 2's gate.
- **`10-OPEN-QUESTIONS.md`:** Q-006 answered; Q-008's note (the end-of-life releases).
- **ADR-001:** the amendment note (D4). **ADR-007:** Status to Accepted, if O5 a.
- **`openspec/config.yaml` context:** the `oval` module's linkname, the Debian read and the ported Fedora fetcher.
- **`CLAUDE.md`:** the repo map, the `serve` invariant and the bump checklist. It is not under `docs/`, so this change updates it (tasks).

**Check on every goval bump** (CLAUDE.md and 06-ARCHITECTURE.md gain these):
- the linknamed `db.newDB` (`TestNewDBName`, TEST-021);
- the ported Fedora fetcher (`TestFedoraPortMatchesUpstream`);
- the ported Ubuntu converter (`TestUbuntuPortMatchesUpstream`), and whether Canonical's feed phrasing changed again (the Ubuntu TEST-009 golden);
- the Debian advisory read (`TestDebianAdvisoriesMatchUpstream`, `TestOvalTableNames`);
- the paged package reads (`TestPackagePagesMatchUpstream`) and the release rules and Red Hat filter they copy (`TestReleaseRulesMatchUpstream`);
- the goval model fields (the field-coverage test);
- the ported command bodies (TEST-009 goldens);
- `InsertOval`'s one transaction per root with a checked commit;
- `formatFamilyAndOSVer`'s release rules (D8).

## Risks / Trade-offs

- **[SUSE load is several transactions]** A failure part way leaves some service packs new and some old (spec scenario). Roots the file no longer holds, such as a dropped service pack, are never deleted, because `InsertOval` replaces only the roots it is given. → Item recorded `unavailable`; the next successful load completes it. Stale extra roots stay servable under O1 a; acceptable, since a dropped service pack's old definitions are still that pack's.
- **[Ingest memory]** SLES 15 peaks near 7 GiB of heap (S3); Oracle's `elsa-all` is read whole, twice. → Gate (D13). Releases run one after another, so peaks do not add.
- **[No HTTP timeout upstream]** A stalled download blocks `ingest` indefinitely while holding the `oval` lock. → Logged as the item starts; the operator can kill the run. No retry or timeout is added around upstream's client in this change.
- **[Unbounded answers]** (D7) → Measured (D13): package answers reached 215.6 MB, so `listOvalByPackage` is paged (O9, D16). CVE answers stay unpaged (at most 87 KB measured).
- **[Our package reads drift from goval's]** (D16) → `TestPackagePagesMatchUpstream` compares every page walk with `GetByPackName`; `TestReleaseRulesMatchUpstream` hashes the release rules and Red Hat filter they copy.
- **[`cves.cve_id` has no index]** → `listOvalByCve` latency gated (D13).
- **[Plain-HTTP AL2 extras catalog]** (D5) → O6.
- **[Fedora port drift]** → `TestFedoraPortMatchesUpstream` and TEST-009.
- **[Ubuntu port drift, or Canonical changes its phrasing again]** → `TestUbuntuPortMatchesUpstream` and TEST-009. A new phrase converts to no package and logs "Failed to detect patch status"; the TEST-019 run counts Ubuntu packages per root.
- **[Ubuntu `notFixedYet` for packages still in triage]** (D15, O8) → Accepted by the owner: listing a package Canonical might not consider affected is preferred to hiding unfixed ones.
- **[Bugzilla lookups]** Fedora advisories with unreliable titles query `bugzilla.redhat.com` per reference; rate limiting would fail the release. → Skip and flag; measured in D13.
- **[Debian upstream read fails on PostgreSQL]** → O4.
- **[Plain path strings]** A family or release the client misspells is 404, not 422. → Same as `listCveAdvisories`' `{feed}`; the 404 detail names what is configured.

## Migration Plan

Nothing to migrate. The `oval` schema exists (`db.Prepare`), and goval creates its tables on the first `ingest oval`. Compose users get the new defaults with no file change; `deploy/config.yaml` stays comment-only. Rollback: revert the change; the `oval` tables stay, inert without the module.

## Open Questions

- **Q-001:** touched. OVAL uses the global `stale_after` unless `sources.oval.stale_after` is set.
- **Q-005:** touched. A third vulsio library; not answered here.
- **Q-006:** answered by S3 and S3 D1; recorded by `sync-docs-add-oval-module`.
- **Q-007:** touched. Ubuntu 26.04, SLES 16 and RHEL 10 stay out (OOS-005). Each is a configuration change once goval or the vendor supports it, as D6 then lets a load prove.
- **Q-008:** touched by O6; stays open under O6 a.
- **Owner decisions O1 to O10:** answered on 2026-11-26, each with the recommended option (tables above); O8 to O10 were raised at apply. None are pending.
- **New, deferrable:** the worst-case answer size and latency, the OVAL schema size, and the full-ingest memory and time, all recorded by TEST-019 (D13).
