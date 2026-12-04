# Proposal

## Why

FR-007 (OVAL definitions by family, release and package, or by CVE) and FR-008 (OVAL advisories per release) have no implementation, and phase 2's gate is OVAL's: every configured release loads or shows `unavailable`, and the missing-URL test passes. The `oval` schema has been prepared since phase 0 but never loaded. Spike S3 (2026-11-26, `spikes/s3/RESULT.md`) settled the remaining unknowns: the four SUSE releases load through ported glue, and Fedora 45 and 44 load once the Fedora fetch skips the retired Modular repository (owner decision S3 D1). This is the last module before phase 4.

## What Changes

- **`internal/source/oval`** (new), embedding goval-dictionary v0.15.3 (CON-003), the third module that owns an upstream driver (06-ARCHITECTURE.md components):
  - **Ingest:** an `ingest.Source` with one item per configured family and release, in a fixed order. There are 18 items under the default matrix: Debian 13 and 12, Ubuntu 24.04 and 22.04, Alpine 3.24 and 3.23, RHEL 9 and 8, Oracle 10 and 9, Amazon 2023 and 2, Fedora 45 and 44, SLES 15 and 12, and openSUSE Leap 16.0 and 15.6 (CON-005, 06-ARCHITECTURE.md Configuration).
    - Each load ports the body of upstream's `commands/fetch-<distro>.go`: open with `NewDB`, which migrates the `oval` schema; check and upsert `fetch_meta`; fetch; one `InsertOval` per root; stamp `LastFetchedAt`.
    - Fedora's load also ports the non-modular half of goval's `fetcher/fedora` (S3 D1), because goval's own fetcher fails on the Modular repository that Fedora retired.
    - Ubuntu's load also ports goval's `models/ubuntu` converter (owner decision O8, raised at apply), because goval's recognises none of the status phrases in Canonical's current feeds and would load every Ubuntu definition without packages. The port adds those phrases: fixed packages carry their fixed version, every other status is `notFixedYet`.
    - A failed release is skipped and flagged (ADR-006, BR-004).
    - New: a load that stores no definitions for its release also fails. Upstream skips an unknown Oracle, Amazon, Debian or Ubuntu release without error, so a typo would otherwise be recorded `ok`.
  - **Upstream revision:** goval's `config.Revision`, set from build info through `ApplyUpstreamSettings` (S1 D2; `add-cve-module` D2).
  - **Read-only driver for `serve`:** upstream's unexported `db.newDB` through `//go:linkname`, then `OpenDB()` only (S4 D1, ADR-001, NFR-005). TEST-021 for `oval`.
  - **DTOs:** our own camelCase types, unique across the API (ADR-003), closing `04-DOMAIN-MODEL.md`'s "Package fields TBD". They get golden tests and a field-coverage test over goval's models (TEST-008), plus golden tests of the ported glue per distro (TEST-009).
- **API**, tag `oval` (FR-007, FR-008; 06-ARCHITECTURE.md API surface):
  - `GET /v1/oval/{family}/{release}/packages/{name}?arch=` (`listOvalByPackage`): pages the definitions affecting a package, 25 at a time (ADR-005), through narrow reads of our own (owner decision O9, raised at apply: unpaged answers reached 215.6 MB).
  - `GET /v1/oval/{family}/{release}/cves/{cveId}?arch=` (`listOvalByCve`). Not paged.
  - `GET /v1/oval/{family}/{release}/advisories` (`listOvalAdvisories`): pages the advisory-to-CVE mappings of a release, 25 at a time (ADR-005), over a sorted set cached in `serve`.
  - **Unconfigured releases:** a family or release not in configuration answers 404 (BR-003), even when rows from an earlier configuration remain.
  - **Empty and unreachable states:** before the first load, a configured release answers empty results. While PostgreSQL cannot be reached, 503 problem+json, as for the other sources.
- **Configuration:** a `sources.oval` section with one release list per family, as `06-ARCHITECTURE.md` shows, defaulting to the matrix above, plus an optional `sources.oval.stale_after`. Release values are checked when configuration loads.
- **`vulnfeed ingest oval`** becomes valid, with `--family` and `--release` (FR-010), the first source to use them. `ingest all` runs `oval` after `cpe` and before `msrc`, and `/v1/sources` lists one entry per configured release.
- **End-to-end check:** `deploy/e2e.sh` ingests one small release (Alpine 3.24, two YAML files) and calls all three operations against it (TEST-017, OVAL part).
- **Measurement:** one full `ingest oval` by hand on local compose (TEST-019, NFR-003). It records time per release, disk, peak memory, and the size and latency of the largest package answers. Spike S3 already measured SLES 15 at a 7 GiB peak heap.

New behaviour not in `docs/architecture/`: the empty-load check, release validation, empty answers before the first load, the 503 rule for OVAL, the response object of the two unpaged operations, and how SUSE service-pack releases are served. That last one is a design decision; S3 found that one SLES file stores one release per service pack.

## Capabilities

### New Capabilities

- `oval-source`: the OVAL source. Its family and release items and how each loads, the read-only driver, the OVAL DTOs, and the three OVAL operations, including unconfigured releases, an unloaded schema and an unreachable database.

### Modified Capabilities

- `service-config`: adds the `sources.oval` release lists and `sources.oval.stale_after`. Environment variable names also map `-` to `_`, so the SUSE keys can be set from the environment.
- `service-cli`: `ingest` knows the source `oval`, and `--family` and `--release` gain a scenario against a real source.
- `ingest-runs`: the source-settings requirement gains the goval revision scenario.
- `local-deployment`: the compose-ingest requirement gains the OVAL release.

## Impact

- **Design IDs:**
  - Implemented: FR-007, FR-008; FR-010, FR-011, BR-003 and BR-004 for `oval`; ADR-003 (OVAL mapper); S4 D1 and S1 D2 for goval; S3 D1 (the Fedora fetcher port); O8 (the Ubuntu converter port).
  - Touched:
    - ADR-001: amendment note for the ported Fedora fetcher (S3 D1) and Ubuntu converter (O8);
    - ADR-002: the `oval` schema under `search_path`;
    - ADR-005: one more cached list;
    - ADR-006;
    - ADR-007, still Proposed: this change builds its "releases in config" part;
    - NFR-003: OVAL measured;
    - NFR-005, NFR-008;
    - CON-003, CON-005;
    - A-003, which S3 split;
    - Q-001: OVAL uses the global default unless overridden;
    - Q-005: a third vulsio dependency;
    - Q-006: answered by S3 and S3 D1;
    - Q-007: Ubuntu 26.04, SLES 16 and RHEL 10 stay out;
    - Q-008: two configured releases are past end of life.
  - Tests:
    - TEST-003 (its Fedora half, through the ported fetcher);
    - TEST-004 (OVAL read-only reads);
    - TEST-008;
    - TEST-009;
    - TEST-011 (the missing-URL test, phase 2's gate);
    - TEST-014 (OVAL: an unconfigured release is 404 with no spec diff);
    - TEST-017 (OVAL part);
    - TEST-019 (OVAL);
    - TEST-021 (`oval`).
  - 02-REQUIREMENTS.md lists "delete-then-insert replacement in one transaction for goval" as unverified. At v0.15.3, `InsertOval` replaces one root in one transaction and returns `Commit`'s error (`db/rdb.go:409-520`). A SUSE file holds one root per service pack, so its load is several transactions. The design records the consequence.
- **Roadmap:** phase 2, "CPE and OVAL modules": its OVAL half and spike S3's follow-through. The change aims at phase 2's gate: every configured release loads or shows `unavailable` (BR-004), and the missing-URL test (TEST-011) passes. It completes phases 1 to 3, which phase 4 depends on.
- **OpenAPI output:** yes, additive. Three operations under the new tag `oval`, and new schemas prefixed `Oval` (definition, advisory, package, reference and the rest, a definitions response, and the pages `PageOvalDefinition` and `PageOvalAdvisoryCves`). The existing `AdvisoryCves` belongs to the CVE module and is not reused, because modules do not import each other. Nothing existing changes, so no SDK breaks. `info.version` stays `0.1.0` until the v0.1.0 tag (`add-service-foundation` D6).
- **Code:**
  - New: `internal/source/oval/`.
  - Changed: `cmd/vulnfeed/modules.go` (`newSources`, `moduleDeps.OVAL`, `modules`), `cmd/vulnfeed/serve.go` (the OVAL store), `internal/config` (`sources.oval`; the `-` to `_` environment mapping), `deploy/config.yaml` (the documented defaults), `deploy/e2e.sh`, `deploy/README.md`, `CLAUDE.md` (repo map and invariants), and the regenerated `api/`.
  - `third_party/` gains goval's LICENSE, since its code is now copied (Apache-2.0).
- **Dependencies:** `github.com/vulsio/goval-dictionary` v0.15.3 (CON-003, Apache-2.0); its `go` directive is 1.25.0 (CON-001). It shares gorm v1.25.7, the gorm PostgreSQL driver v1.5.7, log15 and viper with go-cve and go-cpe (S1). Module-graph changes from minimum version selection are recorded at apply, and the CVE and CPE tests run again after the bump.
- **Network:** a full `ingest oval` downloads from:
  - `www.debian.org`;
  - `security-metadata.canonical.com`;
  - `secdb.alpinelinux.org`;
  - `access.redhat.com` (which redirects to `security.access.redhat.com`), including the 27 MB frozen OVAL v1 archive, once per RHEL release;
  - `linux.oracle.com`: `elsa-all`, about 288 MB decompressed, once per Oracle release;
  - `cdn.amazonlinux.com` and, for Amazon Linux 2's extras catalog, **plain-HTTP** `amazonlinux.default.amazonaws.com`;
  - `dl.fedoraproject.org` and `bugzilla.redhat.com`;
  - `ftp.suse.com`.

  None of these fetches runs `git` or uses GHCR. The plain-HTTP fetch is an exception to 06-ARCHITECTURE.md's "Fetches use TLS"; the design raises it.
- **Documentation updates implied** (applied by the `sync-docs-add-oval-module` follow-up, not here): listed in `design.md`.

### Out of scope

- Releases goval does not build or vendors do not publish: Ubuntu 26.04, SLES 16, RHEL 10 (OOS-005, Q-007).
- Other goval families: Raspbian, CentOS, openSUSE Tumbleweed, SUSE Enterprise Desktop. Adding one is a configuration change only where goval already builds it; this change validates the families it lists.
- Merging OVAL with CVE data or across releases (OOS-003, BR-001). Each release answers from its own definitions.
- Scanning hosts or matching installed package versions (OOS-001): the API returns definitions and leaves version comparison to the client. Authentication (OOS-002); SDK generation (OOS-004).
- Staleness from an upstream file that stops changing (Q-008): staleness stays age-only, as built.
- Changing goval's tables or indexes: `serve` reads them as upstream creates them.
