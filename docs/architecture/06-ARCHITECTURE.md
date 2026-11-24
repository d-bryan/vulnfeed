# Proposed Architecture: vulnerability-feed

Status: Proposed. The deployment style and storage are accepted (ADR-001, ADR-002); the details below await design approval.

## Context and selected deployment style

One Go binary with three subcommands, run locally next to PostgreSQL (see `diagrams/container.mmd`):
- `ingest` is the only command that reaches the network or writes to the database.
- `serve` reads each source's schema through per-source adapters and Huma.
- `spec` builds the same Huma API with no database and writes the OpenAPI files.

| Command | Does | DB role | Network |
|---|---|---|---|
| `serve` | Huma API on 127.0.0.1; drivers opened with `OpenDB()` only, no migration | read-only | none outbound |
| `ingest <source> [--feed X] [--release Y]` | Sets the upstream viper keys, runs `NewDB()` (migrates), fetches, converts, inserts, records status; takes a Postgres advisory lock per source | read-write | upstream hosts |
| `spec [--out dir]` | Writes `openapi.yaml` (3.1) and `openapi-3.0.yaml` (3.0.3) | none | none |

## Container/component responsibilities

| Component | Responsibility | Dependencies | Data owned | Failure handling |
|---|---|---|---|---|
| `cmd/vulnfeed` | CLI entry: `serve`, `ingest`, `spec` | all internal packages | none | Exit codes: success, failure, partial success (value TBD, Q-002) |
| `internal/api` | Huma config, route registration through each module's `Register`, `Page[T]`, errors | Huma v2 | none | RFC 9457 problem+json |
| `internal/config` | Config file plus environment variables; release matrix | none | none | Fails fast on invalid config |
| `internal/status` | Status table, stale detection, `/v1/sources`, `/readyz` checks | PostgreSQL | status rows | Never deletes history |
| `internal/ingest` | Orchestration, advisory locks, skip-and-flag, partial-success exit | modules, status | none | Per item: skip, log, flag (ADR-006) |
| `internal/source/cve` | Store wrapping go-cve `db.DB`; mapper; Huma ops; ingest glue | go-cve-dictionary v0.16.2 | `cve` schema (upstream migrations) | Mapper errors return 500 problem+json and are logged |
| `internal/source/cpe` | Same pattern for go-cpe | go-cpe-dictionary v0.10.0 | `cpe` schema | same |
| `internal/source/oval` | Same pattern for goval, plus ported fetch glue per distro | goval-dictionary v0.15.3 | `oval` schema | Per-release skip and flag |
| `internal/source/msrc` | Own repository and migrations, JSON loader, mapper, Huma ops | windows-vuln-feed `model` package | `msrc` schema | Whole-feed skip and flag |
| `api/` | Committed `openapi.yaml` and `openapi-3.0.yaml` | `spec` | spec files | CI fails on any diff |
| `deploy/` | `compose.yaml` (API plus Postgres), `Dockerfile` | none | none | none |
| `third_party/` | Upstream LICENSE and NOTICE files | none | none | none |

Modules never import each other; a test enforces that. `internal/api` knows each module only through its `Register(api, store)` function.

## Trust boundaries, APIs, events and data flow

**Trust boundaries:**
1. Upstream data hosts to `ingest`: external data is parsed as untrusted input. Fetches use TLS. windows-vuln-feed is pinned by commit.
2. Client to `serve`: no auth in the MVP (ADR-008). Exposure is limited by binding 127.0.0.1.
3. `serve` to PostgreSQL: a read-only role.

**API surface (v1):**

| Method and path | Operation ID | Tag | Paged |
|---|---|---|---|
| `GET /v1/cves/{cveId}` | `getCve` | cve | no |
| `POST /v1/cves/batch` | `getCvesBatch` | cve | no (max 50 IDs) |
| `GET /v1/cves/ids?cpe=` | `listCveIds` | cve | 50 |
| `GET /v1/cves/by-cpe?cpe=` | `listCvesByCpe` | cve | 25 |
| `GET /v1/cves/advisories/{feed}` | `listCveAdvisories` | cve | 25 |
| `GET /v1/cpes/vendor-products` | `listCpeVendorProducts` | cpe | 50 |
| `GET /v1/cpes/{vendor}/{product}` | `listCpes` | cpe | 50 |
| `GET /v1/cpes/search?title=&limit=` | `searchCpes` | cpe | max 50 |
| `GET /v1/oval/{family}/{release}/packages/{name}?arch=` | `listOvalByPackage` | oval | no |
| `GET /v1/oval/{family}/{release}/cves/{cveId}?arch=` | `listOvalByCve` | oval | no |
| `GET /v1/oval/{family}/{release}/advisories` | `listOvalAdvisories` | oval | 25 |
| `GET /v1/msrc/vulnerabilities/{cveId}` | `getMsrcVulnerability` | msrc | no |
| `GET /v1/msrc/kbs/{kbId}/supersedence` | `getKbSupersedence` | msrc | no |
| `GET /v1/sources` | `listSources` | meta | no |
| `GET /healthz`, `GET /readyz` | `health`, `ready` | meta | no |
| `GET /openapi.yaml`, `GET /openapi-3.0.yaml` | served by Huma | none | no |

**Huma settings that shape the SDKs:**
- `config.CreateHooks = nil`, so there is no `$schema` field and no `Link` header in responses.
- An explicit `OperationID` and `Tags` on every operation.
- Unique DTO names (`CveReference`, `OvalReference`).
- `info.version` follows semver and is bumped by hand together with the spec.

**Pagination (ADR-005):**
- Requests take `limit` and `cursor`; responses return `{ "items": [...], "nextCursor": "..." }`.
- The cursor is the last sort key, base64url-encoded.
- Upstream sets are sorted and cached in memory per source, and invalidated when `fetch_meta.LastFetchedAt` changes.
- MSRC paginates in SQL.

**Ingest flow (ADR-006):** see `diagrams/ingest-flow.mmd`.

**Future additions are additive:**
- A merged view gets a new path such as `/v1/vulnerabilities/{cveId}`.
- Auth adds a `securitySchemes` entry, applied in the one route registration function.

## Configuration

```yaml
server:
  listen: 127.0.0.1:8080          # port is an assumption (A-006)
database:
  dsn: postgres://vulnfeed@localhost:5432/vulnfeed   # each source adds search_path=<schema>
stale_after: TBD                  # Q-001

sources:
  cve:
    nvd: true          # GHCR vuls-data-raw-nvd-api-cve
    vulncheck: true    # GHCR vuls-data-raw-vulncheck-nist-nvd2
    euvd: true         # GHCR vuls-data-raw-enisa-euvd-list
    cisco: true        # GHCR vuls-data-raw-cisco-json
    paloalto: true     # GHCR vuls-data-raw-paloalto-json
    mitre: true        # GitHub archive CVEProject/cvelistV5
    fortinet: true     # GitHub archive vuls-data-raw-fortinet
    jvn: false
  cpe:
    nvd: true
    vuls: true
    jvn: false
  oval:
    debian: ["13", "12"]
    ubuntu: ["24.04", "22.04"]
    alpine: ["3.24", "3.23"]
    redhat: ["9", "8"]
    oracle: ["10", "9"]
    amazon: ["2023", "2"]
    fedora: ["45", "44"]
    suse:
      suse-enterprise-server: ["15", "12"]
      opensuse-leap: ["16.0", "15.6"]
  msrc:
    enabled: true
    ref: <pinned windows-vuln-feed commit>
```

### Release matrix evidence (checked 2026-11-24)

| Distro | Releases | Evidence |
|---|---|---|
| Debian | 13, 12 | goval supports up to 13; Debian publishes OVAL for both trixie and bookworm |
| Ubuntu | 24.04, 22.04 | goval supports both; 26.04 not yet in goval's version switch (OOS-005) |
| Alpine | 3.24, 3.23 | secdb has `main.yaml` and `community.yaml` for both; no v3.25 yet |
| RHEL | 9, 8 | Red Hat's OVAL stream index lists no RHEL 10 file (OOS-005) |
| Oracle | 10, 9 | goval parses the version from definition text; Oracle Linux 10 definitions exist |
| Amazon | 2023, 2 | goval supports both; AL2 reached end of support 2026-06-30, so it will show `stale` |
| Fedora | 45, 44 | Fedora 45 released 2026-11-03; goval fetches 43 and later from the current mirror; data unverified (S3) |
| SLES | 15, 12 | SLES 16 is published as `suse.linux.enterprise.16`, which goval doesn't build (OOS-005); 12 unverified (S3) |
| openSUSE Leap | 16.0, 15.6 | Files published under the names goval builds |

## Consistency, recovery, security and observability

- **Consistency:** per-feed replacement inside upstream transactions. The read caches are invalidated by `fetch_meta` changes.
- **Recovery:** data is re-derivable from upstream, so recovery is a re-ingest. No backup is needed for the MVP; the user can `pg_dump` if they want one.
- **Security:**
  - Loopback bind and a read-only `serve` role.
  - Upstream content is parsed defensively.
  - No secrets are needed: all feeds are public.
  - Licences are bundled.
- **Observability:** JSON logs with source, feed, release, URL, duration, row counts and error; `/v1/sources`; `/healthz`; `/readyz`.

## Links to diagram sources and ADRs

- `diagrams/container.mmd`: containers, modules and schemas.
- `diagrams/ingest-flow.mmd`: ingest with skip and flag.
- `diagrams/source-status.mmd`: source status states.
- `diagrams/roadmap.mmd`: phases and gates.
- `adr/ADR-001` to `adr/ADR-008`.
