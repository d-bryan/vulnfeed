# Proposal

## Why

Phase 2 starts with CPE: FR-006 (list vendor/product pairs, list the CPEs of a pair, fuzzy-match CPEs by title) has no implementation, and the `cpe` schema has been prepared since phase 0 but never loaded. The CVE module settled the pattern a source module follows (linkname read driver, per-source upstream settings, ported feed loads, DTOs, the list cache), so CPE repeats it for go-cpe-dictionary. The compose deployment also cannot change any `sources.*` setting yet (Q-009); the owner chose a mounted config file on 2026-11-25, and CPE, merging first in phase 2, carries it so that later modules need no compose edit.

## What Changes

- **`internal/source/cpe`** (new), embedding go-cpe-dictionary v0.10.0 (CON-003), the second source module (06-ARCHITECTURE.md components):
  - **Ingest:** an `ingest.Source` with three feed items in a fixed order: `nvd`, `vuls`, `jvn` (`jvn` off by default, 06-ARCHITECTURE.md Configuration). Each load ports the body of upstream's `commands/fetch<feed>.go`: open with `NewDB` (migrating the `cpe` schema), check and upsert `fetch_meta`, fetch, `InsertCpes`, then stamp `LastFetchedAt`. A failed feed is skipped and flagged by the framework (ADR-006, BR-004). `nvd` reads two GHCR artifacts and needs the ingest image's `git` (CON-007); `vuls` reads one JSON file from GitHub; `jvn` reads JVN's RSS.
  - **Upstream revision:** go-cpe's own `config.Revision`, set from build info through `ApplyUpstreamSettings` (S1 D2; `add-cve-module` D2).
  - **Read-only driver for `serve`:** upstream's unexported `db.newDB` through `//go:linkname`, then `OpenDB()` only (S4 D1, ADR-001, NFR-005). TEST-021 for `cpe`.
  - **DTOs:** our own camelCase types, unique across the API (ADR-003): `CpeVendorProduct`, `CpeEntry`, `CpeMatch`, and a search response object. Golden tests and a field-coverage test over upstream's `CategorizedCpe`, as for CVE (TEST-008, ADR-003 "New risks").
- **API**, tag `cpe` (FR-006; 06-ARCHITECTURE.md API surface):
  - `GET /v1/cpes/vendor-products` (`listCpeVendorProducts`): pages vendor/product pairs, 50 at a time.
  - `GET /v1/cpes/{vendor}/{product}` (`listCpes`): pages the CPEs of one pair, current and deprecated, 50 at a time.
  - `GET /v1/cpes/search?title=&limit=` (`searchCpes`): CPEs whose titles best match `title`, at most `limit` (1 to 50), each with a similarity score. Not paged.
  - Both lists page with `limit` and `cursor` over sorted sets cached in `serve` and dropped when `cpe.fetch_meta.LastFetchedAt` changes (ADR-005; spec `pagination`).
  - **Disabled feeds:** a disabled CPE feed's rows, kept from an earlier load, are left out of all three operations, which answer from the enabled feeds only (BR-002). New for CPE: upstream's own reads cannot tell feeds apart (design).
  - **Before the first ingest** the lists answer empty pages and search an empty result; **while PostgreSQL cannot be reached**, 503 problem+json, as for CVE. New for CPE, following `add-cve-module`.
- **Configuration:** a `sources.cpe` section with one strict boolean per feed (`nvd` and `vuls` true, `jvn` false) and an optional `sources.cpe.stale_after`, unset by default so the global `stale_after` applies (Q-001, answered).
- **`vulnfeed ingest cpe`** becomes valid, with `--feed` (FR-010). `ingest all` runs it after `cve`; `/v1/sources` lists its three feeds.
- **Compose reads a mounted config file (Q-009, owner decision 2026-11-25):** `deploy/compose.yaml` mounts one YAML file read-only into the `vulnfeed` and `ingest` services and passes `--config` to both, so `serve` and `ingest` see the same `sources.*` settings and a later module needs no compose edit. The file's host path is configurable and defaults to a committed file that changes nothing. Environment variables still override it, so the passwords stay in `deploy/.env`. New.
- **End-to-end check:** `deploy/e2e.sh` ingests the `vuls` feed (one small JSON file, no GHCR) and calls all three CPE operations against it (TEST-017, CPE part). It also runs with its own config file and checks that `serve` and `ingest` both honour it (Q-009).
- **Measurement:** one full `ingest cpe`, by hand on local compose, recording time per feed, the `cpe` schema's disk size, peak ingest memory, `serve` memory with the CPE caches built, and `searchCpes` latency (TEST-019, NFR-003).

New behaviour not in `docs/architecture/`: masking disabled CPE feeds, empty answers before the first load, the 503 rule for CPE, the search response object and its ordering, and the compose config file. Choices FR-006 and `04-DOMAIN-MODEL.md` leave open, including the `CpeEntry.uri` form that `04-DOMAIN-MODEL.md` defers to phase 2, are set in `design.md`.

## Capabilities

### New Capabilities

- `cpe-source`: the CPE source: its feeds and how each loads, the read-only driver, the CPE DTOs, and the three CPE operations with their behaviour for disabled feeds, an unloaded schema and an unreachable database.

### Modified Capabilities

- `service-config`: adds the `sources.cpe` feed switches and `sources.cpe.stale_after`.
- `service-cli`: `ingest` knows the source `cpe` as well as `cve`; the source-argument requirement names both.
- `ingest-runs`: the source-settings requirement gains the CPE revision scenario.
- `local-deployment`: compose passes settings to `serve` and `ingest` through one mounted config file (Q-009), and the compose-ingest requirement gains the CPE feed.

## Impact

- **Design IDs:**
  - implemented: FR-006; FR-010, FR-011, BR-002 and BR-004 for `cpe`; ADR-003 (CPE mapper); S4 D1 and S1 D2 for go-cpe;
  - touched: ADR-001, ADR-002 (`cpe` schema under `search_path`), ADR-005 (two more cached lists; see design for the CPE reads), ADR-006, ADR-008 (the config file sets no publish address), NFR-003 (CPE measured), NFR-004 and NFR-005 (compose), CON-003, CON-007 (`nvd` needs `git`), Q-001 (CPE uses the global default), Q-005 (a second vulsio dependency), Q-009 (answered by the owner, implemented here);
  - tests: TEST-004 (CPE read-only reads), TEST-008, TEST-011 (CPE feed failure), TEST-012 (CPE cursor walk), TEST-014 (CPE), TEST-017 (CPE part), TEST-019 (CPE), TEST-021 (`cpe`).
  - 02-REQUIREMENTS.md lists "go-cpe replaces data in one transaction" as unverified. At v0.10.0, `InsertCpes` deletes one fetch type's rows and inserts the new ones in one transaction (`db/rdb.go:292-366`), so readers see old or new data per feed; the design records one caveat.
- **Roadmap:** phase 2, "CPE and OVAL modules": its CPE half, "CPE ingest and FR-006". Phase 2's gate items are OVAL's (every release loads or shows `unavailable`; the missing-URL test); this change adds the CPE part of NFR-003's measurement. It merges before `add-msrc-module` (phase 3), which relies on the compose config file.
- **OpenAPI output:** yes, additive. Three operations under the new tag `cpe`, and the schemas `CpeVendorProduct`, `CpeEntry`, `CpeMatch`, the search response, `PageCpeVendorProduct` and `PageCpeEntry`. Existing names (`CveCpe`, `NvdCpe`) do not collide. Nothing existing changes, so no SDK breaks; `info.version` stays `0.1.0` until the v0.1.0 tag (`add-service-foundation` D6, as every earlier change).
- **Code:** new `internal/source/cpe/`; changes to `cmd/vulnfeed/modules.go` (`newSources`, `moduleDeps.CPE`, `modules`), `cmd/vulnfeed/serve.go` (the CPE store), `internal/config` (`sources.cpe`), `deploy/compose.yaml`, a committed `deploy/config.yaml`, `deploy/e2e.sh`, `deploy/README.md`, `CLAUDE.md` (repo map and invariants), and the regenerated `api/`. `internal/source/cve` is unchanged.
- **Dependencies:** `github.com/vulsio/go-cpe-dictionary` v0.10.0 (CON-003, Apache-2.0); its `go` directive is 1.27 (CON-001). It shares gorm v1.25.7, the gorm PostgreSQL driver v1.5.7, log15, viper v1.21.0 and `knqyf263/go-cpe` with go-cve. Minimum version selection raises `oras.land/oras-go/v2` from v2.6.0 to v2.7.0, which go-cve's GHCR fetcher also uses, and `github.com/cheggaaa/pb/v3` from v3.1.7 to v3.3.0; `klauspost/compress` stays at our v1.20.4. It adds `github.com/hbollon/go-edlib` v1.7.0 (MIT), which search calls directly. The CVE load and driver tests and `make e2e` run again after the bump.
- **Network:** a full `ingest cpe` downloads two GHCR artifacts, `vuls-data-raw-nvd-api-cpe` (989 MB) and `vuls-data-raw-nvd-api-cpematch` (724 MB), from the manifests read on 2026-11-25, unpacked with `git restore` into a temporary directory; plus the `vuls` file (`raw.githubusercontent.com`, `master` branch). JVN is off by default. CI's e2e job reads only the `vuls` file for CPE.
- **Documentation updates implied** (applied by the `sync-docs-add-cpe-module` follow-up, not here): listed in `design.md`.

### Out of scope

- The OVAL module and spike S3 (phase 2's other half), and the MSRC module (`add-msrc-module`, phase 3).
- Matching CVEs by CPE: FR-004, built in the `cve` module, which reads go-cve's own CPE tables in the `cve` schema. This change does not join the `cpe` and `cve` schemas, and the modules stay apart (TEST-010). A merged cross-source view is OOS-003.
- Exposing which CPE feed a CPE came from, its WFN attributes, or upstream's choice of fuzzy-search algorithm: not in FR-006; addable later without breaking SDKs.
- Scanning hosts or matching installed software to CPEs (OOS-001); authentication (OOS-002); SDK generation (OOS-004).
- Lifting code shared with `internal/source/cve` (error classification, the list cache) into a common package: a candidate when OVAL arrives (design).
