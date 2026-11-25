# Domain Model: vulnerability-feed

Four sources, each in its own PostgreSQL schema, sit behind one public vocabulary of DTOs. Upstream GORM structs never leave their module.

## Bounded contexts and language

| Context | Entities/aggregates | Owner | Source of truth | Integrations |
|---|---|---|---|---|
| CVE (`cve` schema) | CveDetail with one record set per feed; advisory mappings | go-cve-dictionary v0.16.2 (Apache-2.0) | Upstream feeds: GHCR `vuls-data-raw-*` (NVD, VulnCheck, EUVD, Cisco, Palo Alto), GitHub archives (MITRE, Fortinet), JVN RSS | `db.DB` interface; fetchers |
| CPE (`cpe` schema) | Vendor/product pairs; CPE entries, current and deprecated | go-cpe-dictionary v0.10.0 (Apache-2.0) | NVD; vuls annotation file; JVN (off) | `db.DB` interface; fetchers |
| OVAL (`oval` schema) | Definitions by family and release; affected packages; advisories | goval-dictionary v0.15.3 (Apache-2.0) | Distro security feeds: Debian, Canonical, Alpine secdb, Red Hat, Oracle, Amazon, Fedora, SUSE | `db.DB` interface; fetchers; ported command glue |
| MSRC (`msrc` schema) | Vulnerabilities with products and KBs; KB supersedence | This service (own tables) | windows-vuln-feed `dist/*.json.gz` at a pinned commit (MIT) | windows-vuln-feed `model` package for decoding |
| Source status (own schema `meta`, table `meta.source_status`; never `public`) | One status row per source, feed and release | This service | Ingest outcomes plus each schema's `fetch_meta` | `/v1/sources`, `/readyz` |

### Why separate schemas

All three dictionaries define `FetchMeta` (table `fetch_meta`). A schema per source, selected with `search_path` in each connection's DSN, avoids the collision without changing upstream migrations. This was assumption A-001; spike S1 validated it on 2026-11-24. (An earlier version also listed a `references` collision; at go-cve v0.16.2, only goval creates that table.)

## Public DTOs

Names are unique across the API, because Huma names schemas after the Go type. Fields are camelCase and documented. Field lists marked TBD are settled when each mapper is written.

| DTO | Shape | Notes |
|---|---|---|
| `CveDetail` | `cveId`; arrays `nvd`, `vulncheck`, `euvd`, `cisco`, `paloalto`, `mitre`, `fortinet`, `jvn` | Arrays empty for disabled feeds (BR-002) |
| `NvdRecord`, `VulnCheckRecord`, ... | One DTO per feed | Fields TBD per mapper |
| `CpeVendorProduct` | `vendor`, `product` | |
| `CpeEntry` | `uri`, `deprecated` | Upstream returns current and deprecated CPEs as separate lists. go-cpe stores the CPE 2.2 URI binding (`cpe:/…`) as `CpeURI` and the 2.3 formatted string as `CpeFS`, whichever form the feed gave (spike S4); which form `uri` exposes, or both, is decided in phase 2 |
| `CpeMatch` | `uri`, `title`, `score` | From fuzzy search |
| `OvalDefinition` | `definitionId`, `title`, `description`, `advisory`, `affectedPackages[]`, `references[]` (`OvalReference`) | Package fields TBD |
| `AdvisoryCves` | `advisoryId`, `cveIds[]` | One item per advisory in paged lists |
| `MsrcVulnerability` | `cveId`, `title`, `description`, `products[]` with `kbs[]`, `revisions[]` | From windows-vuln-feed `Vulnerability` |
| `KbSupersedence` | `kbId`, `updateId`, `product`, `supersededBy.kbIds[]`, `supersededBy.updateIds[]` | From windows-vuln-feed `Supercedence` (upstream spelling stays internal) |
| `HealthStatus` | `status` (always `ok`) | Body of `GET /healthz` |
| `SourceStatus` | `source`, `feed`, `release`, `enabled`, `status`, `lastSuccessAt`, `lastAttemptAt`, `lastError`, `upstreamVersion` | Body item of `GET /v1/sources`. An OVAL family is reported in `feed`; `feed` and `release` are absent where they do not apply. `status` is derived when read |
| `Page[T]` | `items[]`, `nextCursor` | Named `Page<T>` in the spec, for example `PageCve` (spike S2). `items` is required but may be `null` (arrays stay nullable, ADR-004); `nextCursor` is absent on the last page |
| Errors | RFC 9457 problem+json | Huma's built-in error model, kept under its own names `ErrorModel` and `ErrorDetail` (owner decision, `add-service-foundation` D2) |

## Commands, events, invariants

| Command | Input | Event/outcome | Transaction boundary | Failure behavior |
|---|---|---|---|---|
| `ingest cve [--feed X]` | Config, feed list | Feed rows replaced; status updated; `fetch_meta` updated | Per feed, as upstream inserts it (each feed: one delete-then-insert transaction) | Feed skipped, old rows kept, status `unavailable`; run continues |
| `ingest cpe [--feed X]` | Config | CPE rows replaced; status updated | Per upstream insert | Same as above |
| `ingest oval [--family F] [--release R]` | Release matrix | Definitions for that family and release replaced | Per family and release | Same as above, per release |
| `ingest msrc` | Pinned commit | `msrc` tables replaced | One transaction | Same as above |
| `ingest all` | Config | Every known source ingested in a fixed order, each as its own run; the database prepared once | Per source, as above | A failed or busy source does not stop the others; exit 3 for partial success, 1 when nothing loaded |
| `serve` request | HTTP | Read-only query | Read transaction | 404 problem+json for unknown or unconfigured items; 503 from `/readyz` when the DB does not answer (and, from phase 4, when a schema version is wrong) |
| `spec` | none | Two OpenAPI files written | none | Non-zero exit on write error |

Invariant: an ingest never deletes data for a source, feed or release it failed to fetch (BR-004).

## State transitions and forbidden transitions

Source status lifecycle (diagram: `diagrams/source-status.mmd`):

| From | To | Trigger |
|---|---|---|
| (none) | `disabled` | Config turns the item off |
| (none) | `never-loaded` | Item enabled, never ingested |
| `never-loaded`, `unavailable`, `stale`, `ok` | `ok` | Ingest succeeds |
| `ok` | `stale` | Data age (since the last successful load) passes `stale_after`. A trigger on an upstream file timestamp that stops moving is not built (Q-008) |
| `never-loaded`, `ok`, `stale` | `unavailable` | Fetch or parse fails |
| any | `disabled` | Config turns the item off (data kept) |

Forbidden: `unavailable` to `never-loaded` (history is not erased), and any transition that deletes rows.
