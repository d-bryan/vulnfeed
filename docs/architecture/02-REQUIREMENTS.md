# Requirements: vulnerability-feed

## Problem statement

Vulnerability data for CVEs, CPEs, Linux distro advisories (OVAL) and Microsoft updates is spread across four upstream projects. They use different storage layouts and offer no shared contract. A self-hoster wants one local API over all four, with a contract stable enough to generate SDKs from, and visible staleness when vendors stop publishing.

## Functional requirements

| ID | EARS statement | Priority | Provenance | Acceptance criterion | Flags | Status |
|---|---|---|---|---|---|---|
| FR-001 | When a client requests a CVE by ID, the system shall return one array per CVE feed (NVD, VulnCheck, EUVD, Cisco, Palo Alto, MITRE, Fortinet, JVN). | Must | inferred | Given an ingested CVE, `GET /v1/cves/{cveId}` returns 200 with eight arrays. An unknown ID returns 404 problem+json. A disabled feed's array is empty, and a CVE whose only records are in disabled feeds returns 404. An ID that is not `CVE-<year>-<4 or more digits>` in upper case returns 422. Before the first ingest the answer is 404, not 5xx. While PostgreSQL cannot be reached, including after the driver has opened, the answer is 503 problem+json naming no host, role or password (`add-cve-module`; spec `cve-source`). | none | Draft |
| FR-002 | When a client submits up to 50 CVE IDs, the system shall return their details in one response. | Must | inferred | `POST /v1/cves/batch` with 50 IDs returns 200; with 51 IDs returns 422, and so do 0 IDs and a null `cveIds`. The body is `{"cves": [...]}`: the known CVEs in the order their IDs were first given; unknown IDs are left out and a repeated ID appears once (`add-cve-module`; spec `cve-source`). | none | Draft |
| FR-003 | The system shall list all CVE IDs, paginated. | Should | explicit | `GET /v1/cves/ids` (`listCveIds`) returns at most 50 IDs and a `nextCursor`, in numeric order: by year, then by number. A full cursor walk returns each ID once (TEST-012). An ID whose only records are in disabled feeds is left out (BR-002). A `limit` outside 1 to 50, or a cursor the operation did not return, is 422 (`add-cursor-pagination`; specs `cve-source`, `pagination`). | none | Draft |
| FR-004 | When given a CPE URI, the system shall return matching CVE IDs and CVE details. | Must | inferred | `GET /v1/cves/ids?cpe=` pages at 50 and `GET /v1/cves/by-cpe?cpe=` (`listCvesByCpe`) at 25, over the same CVEs in the same order. `cpe` is a CPE 2.2 URI (`cpe:/<part>:<vendor>:<product>…`); anything else, or no `cpe` on `by-cpe`, is 422. A CVE matches when an enabled feed has a record for the same part, vendor and product and, where the URI gives one, a matching version; each detail keeps only those records (`add-cursor-pagination`; spec `cve-source`). CVE IDs only: an advisory's own ID, which upstream's Palo Alto and Cisco tables store where it has no CVE, is never listed (`speed-up-cpe-matching` D7). | none | Draft |
| FR-005 | The system shall list advisory-to-CVE mappings for each advisory feed. | Should | inferred | `GET /v1/cves/advisories/{feed}` (`listCveAdvisories`) for `euvd`, `fortinet`, `paloalto` and `cisco` pages at 25, ordered by advisory ID; each item is an `AdvisoryCves`. A disabled feed answers an empty page (BR-002). `jvn` and any other feed return 404, whatever the configuration (Q-003, answered No) (`add-cursor-pagination`; spec `cve-source`). | none | Draft |
| FR-006 | The system shall list CPE vendor/product pairs, list the CPEs for a pair, and fuzzy-match CPEs by title. | Must | inferred | `GET /v1/cpes/vendor-products` (`listCpeVendorProducts`) and `GET /v1/cpes/{vendor}/{product}` (`listCpes`) page at 50 with cursors; a full walk returns each item once (TEST-012). `listCpes` matches vendor and product exactly (`%` and `_` are literal), and an unknown pair answers an empty page. Each `CpeEntry` carries `uri` (2.2), `formattedString` (2.3) and `deprecated`. `GET /v1/cpes/search?title=&limit=` (`searchCpes`) returns `CpeSearchResult`: at most `limit` CPEs of the enabled-feed titles most similar by Jaro, by score, then title, then `uri`. `title` is 1 to 128 characters and `limit` 1 to 50, default 50; anything else is 422. A disabled feed contributes nothing (BR-002); before the first ingest the answers are empty, not 5xx; while PostgreSQL cannot be reached, 503 (`add-cpe-module`; spec `cpe-source`) | none | Draft |
| FR-007 | When given a family, release and package (optional arch), the system shall return matching OVAL definitions; the same for a CVE ID. | Must | inferred | `GET /v1/oval/{family}/{release}/packages/{name}` (`listOvalByPackage`) and `.../cves/{cveId}` (`listOvalByCve`) return 200. The package lookup pages its definitions, 25 at a time, by `definitionId` (`add-oval-module` O9); the CVE lookup returns an `OvalDefinitions` object, not paged. An unknown family or an unconfigured release returns 404 without reading (BR-003); a SUSE release configured without a dot also serves its service packs, `15.7` under `15` (O1). `arch` narrows packages for amazon, oracle and fedora only. A malformed `cveId`, a `{name}` over 256 characters or a `limit` over 25 is 422. Before the first load the answers are empty; while PostgreSQL cannot be reached, 503. | none | Draft |
| FR-008 | The system shall list OVAL advisories for a family and release. | Should | inferred | `GET /v1/oval/{family}/{release}/advisories` (`listOvalAdvisories`) pages at 25: `OvalAdvisoryCves` items by `advisoryId` in byte order, each with its `cveIds` once and in numeric order. Alpine's feed names no advisories, so it answers an empty page. Unconfigured releases, the empty answer before the first load and 503 as FR-007 (`add-oval-module` D9). | none | Draft |
| FR-009 | The system shall return Microsoft vulnerability data by CVE, and KB supersedence by KB ID. | Must | inferred | `GET /v1/msrc/vulnerabilities/{cveId}` and `GET /v1/msrc/kbs/{kbId}/supersedence` return 200 for ingested data. They return 404 problem+json for an unknown ID, while `sources.msrc.enabled` is false, and before the first load; for a KB with no supersedence entry, the detail says no supersedence is recorded (`add-msrc-module` O4). A `cveId` outside `CVE-<year>-<4+ digits>` or a `kbId` outside 5 to 8 digits is 422 (O5). While PostgreSQL is unreachable they return 503. Neither is paged (O2). | none | Draft |
| FR-010 | When a user runs `ingest <source>\|all [--feed X] [--family F] [--release R]`, the system shall refresh that scope. | Must | explicit | Runs per source, per feed, per family, per release, or `all` (every known source in a fixed order; the selection flags are not allowed with `all`). A second concurrent run of the same source does not wait: it loads nothing and reports the source busy, and a busy source counts against the run (exit 3, or 1 when nothing loaded). A source with no configured item, run without selection flags, has nothing to ingest; with a flag it is a usage error. A source whose run stops with its own error (connect, lock, a lost connection) is logged, does not stop `all`, and counts against the run the same way (`harden-ingest-runs` D1, D2). Specified in `openspec/specs/ingest-runs` and `service-cli`. | design-implication | Draft |
| FR-011 | The system shall report every source, feed and release with its status and last successful load. | Must | inferred | `GET /v1/sources` lists every configured item; status is one of disabled, never-loaded, ok, stale, unavailable. | none | Draft |
| FR-012 | When `spec` runs, the system shall write `openapi.yaml` (3.1) and `openapi-3.0.yaml` (3.0.3) without a database. | Must | explicit | The files are byte-identical to what the running server serves at `/openapi.yaml` and `/openapi-3.0.yaml`. | none | Draft |
| FR-013 | The system shall expose liveness and readiness endpoints. | Should | inferred | `/healthz` returns 200 while the process runs. `/readyz` returns 200 only when the DB is reachable and every schema version matches the pinned upstream. | none | Draft |

## Non-functional requirements

Full scenarios are in `03-QUALITY-ATTRIBUTES.md`.

| ID | Attribute | Statement | Measure | Provenance |
|---|---|---|---|---|
| NFR-001 | Contract stability | The spec changes only by deliberate edit, never through an upstream bump. Additive response changes don't break SDKs generated from an older spec. | CI regenerates the spec and fails on any diff; a breaking-change check runs on every PR to `master`; an SDK from the current spec decodes responses with added fields (TEST-020). | explicit |
| NFR-002 | SDK generability | The 3.0.3 spec validates and generates all five SDK targets. | CI generates and compiles five SDKs from `openapi-3.0.yaml`. | inferred |
| NFR-003 | Local footprint | Runs on one developer machine. | Disk, full-ingest time and peak ingest memory, per source (TEST-019). CVE, measured 2026-11-25 on an 8-vCPU, 12 GiB Podman machine (`add-cve-module` `measurements.md`): about 21 min, about 7.1 GiB in the `cve` schema, 6.3 GiB peak in the ingest container. `serve` holds about 156 MB with every CVE list and seven CPE lists cached (`speed-up-cpe-matching` `measurements.md`). CPE, measured 2026-11-25 on the same machine (`add-cpe-module` `measurements.md`): 392 s (`nvd` 6 min 28 s), 913 MB in the `cpe` schema, 4.79 GiB peak in the ingest container (sampled about every 4.5 s), 8.68 GiB peak temporary disk while an NVD artifact is unpacked; `serve` holds 379 to 424 MB with every CPE cache built, within the owner's 512 MB budget (`add-cpe-module` O6). MSRC, measured 2026-11-26 (`add-msrc-module` `measurements.md`): 3.1 s, 80 MB in the `msrc` schema, 30.8 MB peak in the ingest container (cgroup `memory.peak`); an unchanged commit takes 0.2 s and downloads nothing. OVAL, measured 2026-11-26 on the same 8-vCPU, 12 GiB machine (`add-oval-module` `measurements.md`): 6 min 29 s for the 18 default releases (SLES 15 the longest at 1 min 49 s), 3,771 MB in the `oval` schema, 6.72 GiB peak in the ingest container during the SLES 15 load (sampled about every 3 s); `serve`'s 30 advisory lists hold about 111.4 MB of live data, under the 128 MB gate, and its container reaches about 640 MB once every list is built (recorded, not gated; `add-oval-module` O10). | explicit |
| NFR-004 | Distribution | Two ways to run it. | `make build` gives one binary; `docker compose up` gives the API plus PostgreSQL. | inferred |
| NFR-005 | Secure default | Without auth, the API is not reachable from the network by default. | By default, `serve` binds 127.0.0.1 and compose publishes on 127.0.0.1 only; both addresses are configurable (ADR-008); `serve` uses a read-only DB role (`default_transaction_read_only` plus `SELECT`-only grants; recipe in `06-ARCHITECTURE.md`, shown to hold by spike S4). | inferred |
| NFR-006 | Ingest resilience | One failed feed or release never fails the whole run. | Failed items are skipped, logged and flagged `unavailable`; a panic in a load counts as a failed item (`harden-ingest-runs` D3); exit code 3 signals partial success (Q-002). | explicit |
| NFR-007 | Observability | Ingest and serve emit structured logs. | JSON logs carry source, feed, release, URL, duration, row counts and error. | assumed |
| NFR-008 | Freshness visibility | Freshness is user-driven; staleness is visible. | A release older than its stale threshold shows `stale`; the threshold is configurable (`stale_after`), default 7 days (Q-001). | explicit |

## Business rules

| ID | Invariant | Test |
|---|---|---|
| BR-001 | Each source's data is returned as that source states it; no merging or ranking across sources. | The DTO golden tests show one array per feed with no cross-feed fields. |
| BR-002 | A disabled feed's endpoints stay in the spec and return empty results. | Disable a feed, regenerate the spec: no diff. Call its endpoint: empty page. |
| BR-003 | Only releases listed in config are served. | A request for an unconfigured release returns 404. |
| BR-004 | Data for a release that becomes unavailable is kept and flagged, never auto-deleted. | Point a loaded release at a missing URL and re-ingest: row count unchanged, status `unavailable`. |

## Hard constraints

| ID | Constraint | Evidence | Candidate impact |
|---|---|---|---|
| CON-001 | Go 1.27 or later; Huma v2 (v2.41.0 at time of writing). | User choice; go-cpe-dictionary v0.10.0 declares `go 1.27` (go-cve v0.16.2 and goval v0.15.3 declare `go 1.25.0`); `go.mod` pins `toolchain go1.27.4` | Excludes non-Go stacks |
| CON-002 | PostgreSQL 18 (18.7 pinned by digest in compose), schemas `cve`, `cpe`, `oval`, `msrc`, plus the service's own status schema, `meta`. | User choice; upstream `fetch_meta` tables collide; version and status schema decided after spike S1 (D1, D3) | Needs a schema-per-source mechanism (ADR-002), validated by S1 |
| CON-003 | Upstream imported as libraries, pinned: go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, goval-dictionary v0.15.3, windows-vuln-feed's code at a pinned commit (pseudo-version in `go.mod`; no tags), its data fetched at `sources.msrc.ref`, default `main`, and recorded per load (`add-msrc-module` O1). | User choice; tags read 2026-11-24 | Excludes proxy and CLI-built candidates |
| CON-004 | Ship LICENSE and NOTICE for three Apache-2.0 modules; MIT for windows-vuln-feed. | LICENSE files at HEAD | Adds a `third_party/` bundle |
| CON-005 | OVAL releases as configured in `06-ARCHITECTURE.md`. | User choices; vendor listings checked 2026-11-24 | Release list lives in config, not code (ADR-007) |
| CON-006 | Default branch is `master`; CI triggers on it. | User preference | CI configuration |
| CON-007 | `ingest` needs outbound network access to GHCR, GitHub and distro security feeds, and the `git` binary at run time: the upstream fetchers unpack each GHCR feed with `git restore`. | Upstream fetcher code (go-cve-dictionary v0.16.2 `fetcher/fetcher.go`; go-cpe-dictionary v0.10.0 `fetcher/nvd/nvd.go`) | No air-gapped ingest in the MVP; the ingest container image carries `git` (`06-ARCHITECTURE.md`, "Local deployment") |

## Exceptions, data ownership and race cases

- **Ownership:** upstream vendors own the data. This service owns only its copy, its status table and its contract.
- **Concurrent ingest of one source:** blocked by a Postgres advisory lock per source. The connection holding it turns `idle_session_timeout` off, so a site setting cannot end the session and free the lock mid-item. A run whose session is lost anyway loads no further item of that source. Concurrent preparations, from runs of different sources, are serialized by a transaction advisory lock (`harden-ingest-runs` D4, D5, D7).
- **Concurrent ingest and serve:** go-cve replaces each feed's data with delete-then-insert in one transaction: every `Insert<Feed>` in `db/rdb.go` at v0.16.2 (`add-ingest-framework` design, Context). Readers therefore see either old or new data. go-cpe does the same per fetch type: `InsertCpes` deletes one feed's rows and inserts the new ones in one transaction (`db/rdb.go:292-366` at v0.10.0). It ignores `Commit`'s result (`db/rdb.go:304`), so the `cpe` module's load checks afterwards that the old rows are gone, and records a lost commit as a failed load (`add-cpe-module` D3, O5). MSRC replaces its tables with `DELETE` and `COPY` in one transaction of its own, which `TestLoadReadsDuringLoad` shows readers see as old or new, never a mix (`add-msrc-module` D6). goval replaces per root: `InsertOval` deletes a root's definitions and the root, then inserts the new ones, in one transaction, and returns `Commit`'s error (`db/rdb.go:409-520` at v0.15.3). Readers see a root either old or new. A SUSE file holds one root per service pack, so a SUSE release is several transactions, and a failure part way leaves some service packs new and the rest old, with the item recorded `unavailable` (`add-oval-module` D3).
- **Mid-walk re-ingest:** keyset cursors stay valid; items changed by the re-ingest may be skipped or repeated, which is acceptable.
- **Vendor feed missing or frozen:** skip and flag (ADR-006).

## Assumptions

| ID | Assumption | Risk if wrong | Requirements affected | How to validate |
|---|---|---|---|---|
| A-001 | `search_path` in each DSN isolates each upstream's `AutoMigrate` into its own schema. | high | CON-002 | Spike S1. **Validated 2026-11-24** (`spikes/s1/RESULT.md`): each schema matched its upstream's solo baseline, also with concurrent migrations; the schema must exist before `NewDB`, and `public` must stay empty |
| A-002 | Huma names generic `Page[T]` schemas in a form SDK generators handle cleanly. | medium | NFR-002 | Spike S2. **Validated 2026-11-24** (`spikes/s2/RESULT.md`): `Page[Cve]` becomes `PageCve`, and all five openapi-generator 7.25.0 targets generate from the 3.0.3 file |
| A-003 | SLES 15 and 12, Leap 16.0 and 15.6, and Fedora 45 and 44 load through goval's fetchers. | medium | CON-005, FR-007 | Spike S3. **Split 2026-11-26** (`spikes/s3/RESULT.md`): SUSE held, all four releases load. Fedora was refuted for goval's fetcher, which requires the Modular repository Fedora retired; the owner chose to port its non-modular half (S3 D1), and both Fedora releases load through it (`add-oval-module` full ingest, 2026-11-26) |
| A-004 | `serve` can open upstream drivers with `OpenDB()` only, under a read-only role. | medium | NFR-005 | Spike S4. **Validated with a caveat, 2026-11-24** (`spikes/s4/RESULT.md`): reads succeed with zero writes, but a driver that `OpenDB()` accepts can only be built by upstream's unexported `db.newDB`, so `serve` reaches it through `//go:linkname` (S4 D1). **Validated in code 2026-11-25** (`add-cve-module`): the `cve` module builds its driver that way and reads as the read-only role with no table or row change (TEST-021, TEST-004) |
| A-005 | GHCR `vuls-data-raw-*` artifacts and GitHub archives stay anonymously readable. | medium | FR-010, CON-007 | First full ingest; watch upstream notices. **Held 2026-11-25**: the first full `ingest cve` and the compose e2e run read every CVE feed anonymously (`add-cve-module` `measurements.md`). Held for CPE too, 2026-11-25: the full `ingest cpe` read the two NVD CPE artifacts from GHCR, and `ingest cpe --feed vuls` the `vuls` file from `raw.githubusercontent.com`, anonymously (`add-cpe-module` `measurements.md`, `make e2e`). Held for MSRC too, 2026-11-26: `ingest msrc` read `api.github.com`, one call per run against GitHub's limit of 60 per hour per address, and both files from `raw.githubusercontent.com`, anonymously (`add-msrc-module` `measurements.md`, `make e2e`) |
| A-006 | Port 8080 for local serving. | low | NFR-004 | none needed; configurable |

## Open questions

| ID | Question | Affects | Impact of each likely answer |
|---|---|---|---|
| Q-001 | Stale threshold: one default for all sources, or per source? | NFR-008, FR-011 | **Answered 2026-11-25** (`add-ingest-framework` D5): one global default of 7 days (`stale_after: 168h`), with a per-source override that each module adds. |
| Q-002 | Exit code value for partial-success ingest. | NFR-006 | **Answered 2026-11-25** (`add-ingest-framework` D2): 3 for partial success; 1 when no item loaded. |
| Q-003 | Keep the JVN advisory endpoint in the spec while JVN is off by default? | FR-005, BR-002 | **Answered 2026-11-25** (`add-cursor-pagination` O4): No. `jvn` is 404 on `listCveAdvisories` whatever the configuration, so the contract does not depend on configuration and BR-002 holds. |
| Q-004 | Keep the batch limit equal to the page size (50)? | FR-002 | Larger batches mean larger payloads; smaller ones mean more round trips. Open; first evidence 2026-11-25: a 50-ID batch takes 0.22 s (`add-cve-module` `measurements.md`). |

## Out of scope

| ID | Excluded item | Why |
|---|---|---|
| OOS-001 | Scanning hosts or matching installed packages | Considered and excluded: vuls does this |
| OOS-002 | Authentication and tokens | Future phase (ADR-008) |
| OOS-003 | Merged cross-source view | Future phase; will be an additive path |
| OOS-004 | SDK generation | Separate repository |
| OOS-005 | Ubuntu 26.04, SLES 16, RHEL 10 | Future: needs upstream or vendor support |
| OOS-006 | Hosted, multi-user or high-availability deployment | Considered and excluded for the MVP |

## Unresolved contradictions

None open. The earlier decision that the SDK repo down-converts 3.1 to 3.0 is superseded by ADR-004.
