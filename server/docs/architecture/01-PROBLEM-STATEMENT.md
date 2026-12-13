# Problem Statement: vulnerability-feed

Status: approved by the owner on 2026-11-25; implementation builds on this design. Approval does not rule out change: when building shows a part of the design or a decision must change, the change goes through a superseding ADR or the owner's review, never a silent departure from the architecture and its decisions. Phase 0's up-front validations TEST-001, TEST-002 and TEST-004 ran on 2026-11-24; see `09-VALIDATION-PLAN.md`. Date: 2026-11-25.

## User-stated objective

Combine four vulsio projects into one REST API built in Go on Huma, and generate an OpenAPI 3.0 spec that a separate project uses to generate client SDKs. Source: Dylan, design review 2026-11-24 [explicit].

- go-cve-dictionary
- go-cpe-dictionary
- goval-dictionary
- windows-vuln-feed

## Actors and stakeholders

| Actor | Goal | Confirmed? |
|---|---|---|
| Individual self-hoster | Build and run the service locally, refresh data on demand, query it | Yes |
| SDK consumer (the separate SDK repo and its users) | A stable OpenAPI 3.0.3 contract that generates five SDKs | Yes |
| Maintainer (Dylan) | One codebase to own; upstream bumps that don't break the contract | Yes |
| Upstream data hosts (GHCR, GitHub, distro security feeds) | External; publish the raw data | Yes (from code) |

## Boundary and scope

**In scope:**
- Refreshing data from upstream (`ingest`).
- Storage in SQLite files under `storage.dir`, one generation per item and load (ADR-009; PostgreSQL until 2026-12-05).
- The read-only REST API (`serve`).
- OpenAPI 3.1 and 3.0.3 export (`spec`).
- A per-source status view.

**Out of scope:**
- Host scanning or package matching.
- Authentication (later).
- A merged cross-source view (later).
- SDK generation itself.
- Hosted, multi-user or high-availability deployment.

See `02-REQUIREMENTS.md`, OOS-001 to OOS-006.

## Decisions made in review

| Topic | Decision | Provenance |
|---|---|---|
| Ingestion | Embed upstream packages as Go libraries; one binary with `serve`, `ingest`, `spec` | explicit |
| Storage | SQLite files under `storage.dir`, one generation per item and load, written by `ingest` and read by `serve` (ADR-009, owner decision O1 of 2026-12-04). The review's choice, PostgreSQL with one schema per source (`cve`, `cpe`, `oval`, `msrc`; ADR-002), was replaced in four phases ending 2026-12-05 | explicit |
| Contract | Own versioned DTOs mapped from upstream models | explicit |
| OpenAPI | Server emits 3.1 and 3.0.3; the SDK repo consumes 3.0.3 directly and drops its converter | explicit |
| Hosting | Local, single user; no latency SLA | explicit |
| Auth | None in the MVP; added later | explicit |
| Cross-source merge | Not in v1 | explicit |
| Pagination | 25 to 50 items per page depending on payload size | explicit |
| CVE feeds | NVD, VulnCheck, EUVD, Cisco, Palo Alto, MITRE, Fortinet on; JVN off; each switchable | explicit |
| OVAL scope | Last two releases per distro that have published data and upstream support | explicit |
| Ubuntu | 24.04 and 22.04 (26.04 not yet supported by goval-dictionary) | explicit |
| Alpine | Latest two 3.x releases with data: 3.24 and 3.23 | explicit |
| Leap, Amazon Linux 2 | Include as long as data is available | explicit |

## Business invariants

| ID | Invariant | Consequence if violated |
|---|---|---|
| BR-001 | Each source's data is returned as that source states it; no merging or ranking across sources | Users can't tell which vendor said what; the planned merged view becomes a breaking change |
| BR-002 | A disabled feed's endpoints stay in the spec and return empty results | Generated SDKs would change shape with local config |
| BR-003 | Only releases listed in config are served | Clients get partial or stale data without knowing it |
| BR-004 | Data for a release that becomes unavailable is kept and flagged, never auto-deleted | A vendor outage silently wipes data |

## Evidence and uncertainties

| Claim | Provenance | Source | Confirmation |
|---|---|---|---|
| The three dictionaries expose public `db.DB` interfaces usable as libraries | explicit (code) | `db/db.go` in each repo at HEAD | Read 2026-11-24 |
| `fetch_meta` and `references` table names collide across upstreams | explicit (code) | `models/models.go` | Read 2026-11-24 |
| Part of goval's fetch logic lives in unexported cobra commands | explicit (code) | `commands/fetch-*.go` | Read 2026-11-24 |
| Upstream `NewDB()` always runs `MigrateDB()` | explicit (code) | `db/db.go` | Read 2026-11-24 |
| Huma serves OpenAPI 3.0.3 and supports `Downgrade()` | explicit (docs) | huma.rocks, release v2.12.0 | Docs read 2026-11-24 |
| `search_path` in the DSN isolates each upstream's migrations | assumed | none | TEST-001 |
| Huma names generic `Page[T]` schemas acceptably for SDKs | assumed | none | TEST-002 |
| SUSE and Fedora feeds load for the configured releases | assumed | SUSE checked on a March 2026 mirror; Fedora not checked | TEST-003 |
| Why vulsio disabled scheduled fetch CI (go-cve #529, goval #547) | unknown | PRs not readable at review time | Read the PRs |
