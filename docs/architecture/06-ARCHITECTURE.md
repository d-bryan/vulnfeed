# Architecture: vulnerability-feed

Status: Approved (owner, 2026-11-25); implementation builds on it. Each ADR's own Status line still governs that decision. Approval does not freeze the details. When building shows one must change, the change goes through a superseding ADR or the owner's review rather than drifting from this design.

## Context and selected deployment style

One Go binary with three subcommands, run locally next to PostgreSQL (see `diagrams/container.mmd`):
- `ingest` is the only command that reaches the network or writes to the database.
- `serve` reads each source's schema through per-source adapters and Huma.
- `spec` builds the same Huma API with no database and writes the OpenAPI files.

| Command | Does | DB role | Network |
|---|---|---|---|
| `serve` | Huma API on the configured `server.listen` address (default `127.0.0.1:8080`, ADR-008); drivers built through upstream's unexported `db.newDB` (go:linkname) and opened with `OpenDB()` only, no migration | read-only | none outbound |
| `ingest <source>\|all [--feed X] [--family F] [--release R]` | Sets the upstream globals (see "Database setup"), prepares the database (`internal/db.Prepare`: schemas, grants, status table), then per source takes a Postgres advisory lock, runs `NewDB()` (migrates; `msrc` applies its own migrations instead), fetches, converts, inserts and records status per item. A source whose lock is held is reported busy. Preparation is serialized across processes by a transaction advisory lock, and the connection that holds a source's lock turns `idle_session_timeout` off. A source with no configured item has nothing to ingest. A source whose run stops with an error of its own (it cannot connect, cannot take its lock, or writes a status on a closed connection) is logged and counted, and `all` goes on with the next source (`harden-ingest-runs` D1, D2, D5, D7) | read-write | upstream hosts |
| `spec [--out dir]` | Writes `openapi.yaml` (3.1) and `openapi-3.0.yaml` (3.0.3) | none | none |

## Container/component responsibilities

| Component | Responsibility | Dependencies | Data owned | Failure handling |
|---|---|---|---|---|
| `cmd/vulnfeed` | CLI entry: `serve`, `ingest`, `spec`; wires every source module into `internal/api.New` (`modules.go`): the `sourceModules` table holds each module's `Mount` for `serve` and its `Register` for `spec` (`lift-shared-module-code` D6); `serve` runs its HTTP server with fixed limits (`serve.go`): header read 10 s, idle 120 s, write 60 s and a 64 KiB header block, and no `ReadTimeout`, because Huma bounds each body read itself (5 s); it wraps the API in `api.CheckHost` (`harden-serve-http` D1, D3, O3); `main.go` sets `//go:debug tarinsecurepath=0` and `zipinsecurepath=0` for the whole binary, so an archive entry whose name is absolute or leaves its directory fails the item before it is written; only `ingest` reads archives (`harden-ingest-fetch` D4; `TestDefaultGODEBUG`) | all internal packages | none | Exit codes: 0 success; 1 failure, including an ingest that loaded no item; 2 usage error; 3 partial success, when some items loaded and others failed or their source was busy or stopped (Q-002, `add-ingest-framework` D2, `harden-ingest-runs` D2). A `serve` shutdown that overruns its 10 s budget, or a second SIGINT or SIGTERM during it, logs WARN, closes the remaining connections, which cancels their requests, and still exits 0; the database closes after that (`harden-serve-http` D2, O2) |
| `internal/api` | Huma config, the API builder `New(modules...)` that `serve` and `spec` share, `Page[T]` with the paging helper `Paginate`, its `Order` and the `limit`/`cursor` query types (`IDPageQuery`, `ObjectPageQuery`), `/healthz`, `/readyz` (database ping; the schema-version check comes in phase 4), errors; the read-error mapping every module shares, `ReadError` and `Unavailable` (an API error passes through; a request whose client went away is a 499, logged at DEBUG, a runtime status no operation declares (`bound-serve-database-access` D6, O4); the module's sentinel is a 503; anything else a logged 500), and `Mount`, a module as `serve` runs it (`lift-shared-module-code` D2, D6, O1); `CheckHost` (`host.go`), the middleware that answers a `Host` that is not `localhost`, an IP literal or a `server.allowed_hosts` name with 421 problem+json before routing, logged at INFO (`harden-serve-http` D3, O1 c); imports no source module | Huma v2 | none | RFC 9457 problem+json, including unrouted 404 and 405 and the Host check's 421 |
| `internal/config` | Config file plus environment variables; release matrix; `server.allowed_hosts`, a list of DNS host names (`harden-serve-http` O1 c); Amazon Linux `1` is refused, with its reason (`harden-ingest-fetch` D9, O4 a) | none | none | Fails fast on invalid config; an entry that is empty, an IP address, longer than 253 characters or not a DNS name (a port, a scheme, a wildcard) is a usage error naming the key; so is `1` in `sources.oval.amazon` |
| `internal/status` | Status store (`meta.source_status`, written only by `ingest`); states derived when read (`stale` by age, `never-loaded`, `disabled`); `GET /v1/sources`; before the first ingest, when neither `meta.source_status` nor its schema exists (SQLSTATE 42P01), the store reads no records, so the endpoint answers 200 with every item `never-loaded` or `disabled` (`fix-api-data-edge-cases` D3). Phase 4 adds the `/readyz` schema-version check (each schema's `fetch_meta.SchemaVersion` against the upstream's `models.LatestSchemaVersion`) | `internal/db`, PostgreSQL | status rows, in schema `meta` (never `public`) | Never deletes history; any other read error is answered 503 and logged at ERROR with its cause, and a cancelled request is still 503, logged at DEBUG (`fix-api-data-edge-cases` D3) |
| `internal/ingest` | Orchestration, advisory locks, skip-and-flag, partial-success exit; `upstream.go` is the only file that sets the upstream globals. The optional `LoadedVersioner` hook lets a source report the data revision it loaded: `Run` records that instead of the library version on success (`add-msrc-module` D7). A failure keeps the stored version, for every source (`harden-ingest-runs` D8, O2). `newRedactors` gives two redactors: log lines keep the database location, while the stored `lastError` drops its host, port, database and role (D6, O1); since `harden-ingest-fetch`, `upstream.go` also installs the bounded default HTTP transport, which carries `ingest.http_proxy`, and the git environment (D1, D3, D5; "Database setup") | modules, `internal/status`, `internal/db` | none | Per item: skip, log, flag (ADR-006). A panic in `Load`, on the goroutine `Run` calls it from, is that item's failure, logged with its `stack`; a panic on a goroutine that upstream starts still ends the process (D3). An outcome that cannot be recorded fails only its item while the lock connection is open; once that connection is closed, the source stops and is counted in `Result.Stopped` (D2, D4). A fetch that stalls fails inside upstream's own error path, so it is an ordinary item failure, and the run, and with it the source lock, moves on (`harden-ingest-fetch` D1, D2) |
| `internal/db` | Per-source `search_path` DSNs from the `database.*` settings; `Prepare` (schemas, the serve role's default privileges, the status table), run by `ingest` under `pg_advisory_xact_lock` on `PrepareLockKeys()`: the `vfed` namespace `AdvisoryLockNamespace`, which every ingest lock shares, with the reserved key 0 (`harden-ingest-runs` D7); password-free `Describe` for logs; `ServeDSN` and `SourceDSN` add `connect_timeout=5` when neither the DSN nor `PGCONNECT_TIMEOUT` sets one (`bound-serve-database-access` D2); `IsUndefinedTable`, `IsUnreachable` (a cancelled or timed-out context never counts) and `IsOverloaded` (SQLSTATE class 53, or 57014), the PostgreSQL error checks every source module shares (`add-msrc-module` D9; `bound-serve-database-access` D6); the lazy handles every source store uses, `LazyDriver[D]` (an upstream driver opened on first use through the module's own read-only opener, through singleflight outside its lock, so a waiter leaves with its client; every read goes through `Do`, at most `DriverCalls` = 8 at once) and `LazyPool` (capped by `PoolConfig` at `PoolConns` = 4), with `ReadFailure` (the 503 classification: a context error passes, then the sentinel, overloaded, unreachable, anything else) and `OpenCause` (`lift-shared-module-code` D3; `bound-serve-database-access` D3 to D6) | pgx v5, `golang.org/x/sync` | none | Preparation runs in one transaction, serialized across processes; a failed open answers the module's 503 and is retried by the next request; an overloaded database or open is the module's 503, logged at WARN |
| `internal/buildinfo` | `ModuleVersion`: a module's version from the binary's build info, which each source module reports as its upstream version (`lift-shared-module-code` D1); imports no upstream package and no module | none | none | `unknown` without build info |
| `internal/cache` | `Lists`, the stamp-scoped list cache the `cve` and `cpe` modules share, each with its own LRU prefix, size and label (`lift-shared-module-code` D4; see "Pagination"); the stamp is a `Stamp`, a time and a sequence number, and a stamp the cache has already replaced never resets it (`fix-api-data-edge-cases` D4); imports no upstream package and no module | `golang.org/x/sync` | in-memory sorted sets | A failed build is not kept; a request holding a replaced stamp is answered from the current entries, or built without being kept |
| `internal/cveid` | The API's CVE ID form and numeric order, `Pattern`, `Valid`, `Compare` and `Sort`, which `cve` and `oval` sort by (`lift-shared-module-code` D5, O2); imports no upstream package and no module | none | none | An ID not of the form sorts last, by text |
| `internal/source/cve` | Store wrapping go-cve `db.DB`; mapper; Huma ops; ingest glue; every listed CVE ID and every advisory `cveIds` entry passes `cveid.Valid`, and an advisory with none left is not listed (`fix-api-data-edge-cases` D1, D2, O1) | go-cve-dictionary v0.16.2 | `cve` schema (upstream migrations) | Mapper errors return 500 problem+json and are logged; a panic in a batch or by-CPE worker is recovered, logged with its `stack` and answered 500 (`bound-serve-database-access` D9); ingest: an empty load fails, before any write for the iterator and slice feeds and after it for `nvd`, `mitre` and `jvn` (`guard-empty-loads` D4, D5) |
| `internal/source/cpe` | Store wrapping go-cpe `db.DB`; narrow reads of `categorized_cpes`; title search; mapper; Huma ops; ingest glue with the commit check (`add-cpe-module` D1, D3, D5); the list stamp is `LastFetchedAt` plus `MAX(categorized_cpes.id)` (`fix-api-data-edge-cases` D4, O4); `searchCpes` runs behind a gate of 2 slots and ranks titles under the request's context; an unknown pair's empty list is not cached (`harden-serve-http` D4, D5, O3) | go-cpe-dictionary v0.10.0 | `cpe` schema (upstream migrations) | Per-feed skip and flag; a lost commit is a failed load; an empty fetch fails before any write, and a short insert is a failed load (`guard-empty-loads` D2, D3); a search that finds no slot within 2 s is a 503 with `Retry-After: 1`, not logged |
| `internal/source/oval` | The family table and one item per configured family and release; per-distro build steps ported from goval's `commands/fetch-*.go`; the ported non-modular Fedora fetcher (S3 D1) and Ubuntu converter (O8); the shared load with the empty-load check; the linknamed read driver; a lazy read-only store that serves configured releases only; the Debian advisory read, and the paged package reads and the CVE lookup, each in one read-only snapshot (`fix-oval-read-consistency` D1, D2); the advisory cache; mapper; Huma ops (`add-oval-module` D1 to D16) | goval-dictionary v0.15.3 (`db`, `fetcher/*`, `models/*`) | `oval` schema (upstream migrations) | Per-release skip and flag; one transaction per root, so a SUSE release is several (a part-failed release keeps its earlier service packs); an empty load, or a release whose definitions name no affected package, fails before any write (`guard-empty-loads` D7). A root that repeats a definition ID fails before any write too, and after its inserts each load deletes the `components` a reload left behind (`fix-oval-read-consistency` D4, D6). Port and model drift is caught at a bump by `TestFedoraPortMatchesUpstream`, `TestUbuntuPortMatchesUpstream` and `TestOvalFieldCoverage` |
| `internal/source/msrc` | Own tables and migrations, applied by `ingest` only; fetching at the commit `sources.msrc.ref` resolves to; a streaming JSON decoder with record checks; a one-transaction replace; a lazy read-only store; mapper; Huma ops (`add-msrc-module` D1 to D8); a load skips only when the commit, the code pin and the schema version all match, and `kbIds` come once each in numeric order and never the KB (`fix-api-data-edge-cases` D5, D6, O2, O3); each record has a 16 MiB budget, counted with the whitespace before it, and a redirect is followed only to the first request's scheme and host (`harden-ingest-fetch` D6, D7, O3 a) | windows-vuln-feed `pkg/vulnerability/model` and `pkg/supercedence/model` (no driver) | `msrc` schema (own migrations) | Whole-feed skip and flag; a failed load keeps the rows; a file that stores no record fails the load (`guard-empty-loads` D10); so does a record over its budget, and a refused redirect fails the fetch (`harden-ingest-fetch` D6, D7) |
| `api/` | Committed `openapi.yaml` and `openapi-3.0.yaml` | `spec` | spec files | CI fails on any diff |
| `deploy/` | `compose.yaml` (see "Local deployment (compose)"), `initdb/10-roles.sh` and `sql/roles.sql` (first-run roles), `e2e.sh` (TEST-017 in part, TEST-018), `README.md`; the `serve` and `ingest` images are built from the root `Dockerfile`; the compose services run with `no-new-privileges` and no capability, `serve` also with a read-only root filesystem and `GOMEMLIMIT`, and `sql/roles.sql` takes its passwords from the environment and is safe to run again (`harden-deployment-config` D1, D2, D4, D5); `tests/` holds the `vulnfeed-test` project for full real ingests (`compose.yaml`, an override of the deployment's, `full-ingest.sh` and `README.md`; `harden-ingest-fetch` task 4.3; see "Local deployment") | none | none | none |
| `third_party/` | Upstream LICENSE and NOTICE files, including `goval-dictionary/` for the code the `oval` module copies (Apache-2.0); the `LICENSE` files of the four upstreams, copied unchanged at the pinned refs (none has a NOTICE file), each folder with a `README.md` naming the pinned version, and both images carry the folder under `/usr/share/doc/vulnfeed/third_party`. Each copied goval file carries an Apache-2.0 notice, and `TestThirdPartyLicences` (`internal/buildinfo`) and `TestCopiedFilesCarryNotice` (`internal/source/oval`) fail when a bump or a new copied file leaves them stale (`harden-deployment-config` D7; CON-004) | none | none | none |

The boundaries (`lift-shared-module-code` D7):
- Modules never import each other.
- No shared package imports a module; `cmd/vulnfeed` wires each module into `internal/api.New`. The shared packages are every directory under `internal/` except `internal/source`.
- Only the modules import upstream packages (`github.com/vulsio/…`, `gorm.io/…`); no non-test file under `cmd/` or a shared package does (ADR-003).

`internal/archtest` (TEST-010) and depguard enforce all three. Code the modules share lives in those shared packages (`internal/buildinfo`, `internal/cache`, `internal/cveid`, and parts of `internal/api` and `internal/db`). Each module keeps what must name its upstream: the linkname driver, masks, mappers and DTOs. The Go module path is `github.com/d-bryan/vulnfeed`.

Wiring lives in `cmd/vulnfeed/modules.go` (`add-cve-module` D12):
- `newSources` returns each source module's `ingest.Source`, in the fixed order `ingest all` runs them and `/v1/sources` lists them: `cve`, `cpe`, `oval`, `msrc`, matching `db.SourceSchemas`.
- `sourceModules` lists the source modules in the same order (`lift-shared-module-code` D6). Each entry holds:
  - `mount`, for `serve`: the module's `Mount` builds its store from the serve DSN and its `sources.*` settings read at startup, and returns an `api.Mount` with its operations and the store's `Close`;
  - `spec`, for `spec`: its `Register` with no store.
- `modules(moduleDeps{Ready, Sources, Mounted, Logger})` returns readiness, the status endpoint, then the source modules. `serve` passes the mounted modules; `spec` passes the zero value, and the table's `spec` registrations give the same operations without a database. Both build from one table, so the served and the written contract match (FR-012).
- `newServeHandler` takes the logger and mounts each module in order:
  - a module that fails to mount is a usage error naming the module and its error (never the DSN), and the modules mounted before it are closed in reverse;
  - shutdown closes every module in reverse, then the pool.

## Trust boundaries, APIs, events and data flow

**Trust boundaries:**
1. Upstream data hosts to `ingest`: external data is parsed as untrusted input. Fetches use TLS, with one exception: goval fetches Amazon Linux 2's extras catalog from `http://amazonlinux.default.amazonaws.com/2/extras-catalog.json`, which has no HTTPS endpoint (checked 2026-11-26). The catalog's topic names become path segments of HTTPS URLs on the fixed host `cdn.amazonlinux.com`, so an on-path attacker could hide extras topics, dropping their advisories, or steer which paths on that host are read, but could not change the host or the TLS-fetched advisory data. The exception is carried into phase 4's `review-security-pass` (`add-oval-module` D5, O6). windows-vuln-feed's code is pinned by commit; its data commit is resolved from `sources.msrc.ref` and recorded with each load (`add-msrc-module` O1). Since `harden-ingest-fetch` (review CR-008, CR-009, CR-010, CR-038, CR-043, CR-053):
   - every fetch, whichever upstream path it takes and with or without a proxy, fails after 2 minutes without data or 60 s without response headers, and `ingest.http_proxy` reaches every fetch, GHCR included (D1 to D3, O1 b, O2 a);
   - an archive entry whose name is absolute or leaves its directory fails the item (D4);
   - each MSRC record has a 16 MiB budget, and MSRC redirects stay on the first request's scheme and host, `https` on GitHub's hosts in production (D6, D7, O3 a);
   - Amazon Linux `1` cannot be configured: goval reads its mirror list over plain HTTP, then `repomd.xml` and updateinfo from the mirrors that list names, so an on-path attacker would choose the hosts and with them the advisory data (D9, O4 a). The AL2 catalog is also read into memory with no size cap (goval `fetcher/util/fetcher.go` `fetchFileWithUA`), which the owner added to the AL2 exception's record (O4 a).
2. Client to `serve`: no auth in the MVP (ADR-008). Exposure is limited by the default bind address, 127.0.0.1. The address is configurable; changing it exposes an API with no auth, a deliberate choice by the user. Since `harden-serve-http`, `serve` also checks the `Host` header of every request, on every listen address, so compose's in-container `0.0.0.0` listener is covered as well (O1 c):
   - `localhost` in any case, any IP literal and any name in `server.allowed_hosts` pass, with or without a port; anything else, and an empty `Host`, is 421 problem+json before routing, logged at INFO;
   - it keeps a DNS-rebinding page from reading the API through the loopback default: such a page always reaches `serve` under a name the attacker controls, and a browser sends an IP-literal `Host` only when the page's own origin is that IP;
   - it covers every path, `/healthz`, `/readyz` and the OpenAPI documents included, so a probe must use an IP literal or a listed name (compose has none);
   - it is not declared per operation, like the 404 and 405 of unrouted paths, so the contract does not depend on the setting. The bind default is unchanged, and the Host check does not replace it.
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
| `GET /v1/oval/{family}/{release}/packages/{name}?arch=` | `listOvalByPackage` | oval | 25 |
| `GET /v1/oval/{family}/{release}/cves/{cveId}?arch=` | `listOvalByCve` | oval | no |
| `GET /v1/oval/{family}/{release}/advisories` | `listOvalAdvisories` | oval | 25 |
| `GET /v1/msrc/vulnerabilities/{cveId}` | `getMsrcVulnerability` | msrc | no |
| `GET /v1/msrc/kbs/{kbId}/supersedence` | `getKbSupersedence` | msrc | no |
| `GET /v1/sources` | `listSources` | meta | no |
| `GET /healthz`, `GET /readyz` | `health`, `ready` | meta | no |
| `GET /openapi.yaml`, `GET /openapi-3.0.yaml` (and their `.json` forms) | served by Huma | none | no |

**CVE operations** (`add-cve-module`; spec `cve-source`):
- **IDs:** a CVE ID must match `^CVE-\d{4}-\d{4,}$`, in upper case, as the `getCve` path parameter and as each item of the batch's `cveIds`. Huma checks it before the handler runs and answers 422 problem+json.
- **`getCve` answers:**
  - 200 with a `CveDetail` when an enabled feed has the CVE;
  - 404 when none does, including a CVE whose only records are in disabled feeds (BR-002), and a schema that no ingest has migrated yet (SQLSTATE `42P01`, read as an empty source);
  - 503 while PostgreSQL cannot be reached;
  - 503 also while PostgreSQL refuses work for lack of resources (SQLSTATE class 53, such as "too many connections") or cancels a statement at the serve role's `statement_timeout` (57014), logged at WARN as overloaded (`bound-serve-database-access` D6, O3);
  - 499 for a request whose client went away, logged at DEBUG only: a runtime status no operation declares (O4);
  - 500 for any other read error.
- **`getCvesBatch`:** takes `{"cveIds": [...]}` with 1 to 50 IDs; 0, 51 or a null list is 422. It answers `{"cves": [...]}`: the known CVEs in the order their IDs were first given, unknown IDs left out, a repeated ID once. It also declares 400 (JSON that does not parse, or no body), 408 (the body not received within Huma's 5 s read limit), 413 (a body over 1 MiB) and 415 (a `Content-Type` Huma cannot decode), which Huma answers for any operation with a body, as problem+json (`harden-serve-http` D7, O5).
- **List operations** (`add-cursor-pagination`; specs `cve-source`, `pagination`):
  - `listCveIds` pages, 50 at a time and in numeric order (year, then number), the IDs of every CVE an enabled feed has; IDs only in disabled feeds are left out. With `cpe` it lists only the CVEs matching that CPE. CPE lists hold CVE IDs only: upstream's Palo Alto and Cisco tables store an advisory's own ID (`PAN-SA-…`, `cisco-sa-…`) where it has no CVE, and those are left out (`speed-up-cpe-matching` D7). Every list holds only IDs of the form `^CVE-\d{4}-\d{4,}$`, the rule the cursors use, so a malformed stored ID such as `CVE-2024-123` is left out of the full list too, and every `nextCursor` the operation returns is accepted (`fix-api-data-edge-cases` D1, CR-031).
  - `listCvesByCpe` pages, 25 at a time, the details of the same CVEs in the same order; each detail keeps only the enabled-feed records matching the CPE. `cpe` is required.
  - `cpe` must be a CPE 2.2 URI (`cpe:/<part>:<vendor>:<product>…`, parsed with go-cpe's `naming.UnbindURI`); anything else is 422.
  - `listCveAdvisories` pages, 25 at a time and ordered by advisory ID (byte order), the `AdvisoryCves` of `euvd`, `fortinet`, `paloalto` or `cisco`. `{feed}` is a plain string: `jvn` and any other value are 404, whatever the configuration (Q-003). A disabled feed answers an empty page without reading. Each `cveIds` holds CVE IDs only, each once in numeric order: an advisory's own ID, which upstream's Cisco and Palo Alto tables store where it names no CVE, is dropped, and an advisory left with none is not listed, as upstream's `euvd` and `fortinet` reads already leave such advisories out (`fix-api-data-edge-cases` D2, O1 (a); CR-015).
  - Before the first load every list answers an empty page; while PostgreSQL cannot be reached or is overloaded, 503, and for a client that went away 499, as `getCve` does.
  - Never loaded is decided by the cache stamp. Once a feed has loaded, a CVE table missing during a list build is a 500 that hides its cause, never an empty page, and the failed build is not cached (`bound-serve-database-access` D7, CR-032).

**CPE operations** (`add-cpe-module` D6 to D9; spec `cpe-source`):
- **`listCpeVendorProducts`:** pages, 50 at a time, every vendor/product pair with a CPE, current or deprecated, in an enabled CPE feed, once each, by vendor and then product in byte order.
- **`listCpes`:** pages, 50 at a time, the CPEs of enabled feeds whose vendor and product equal the path values exactly. `%` and `_` are literal. Each `CpeEntry` carries `uri` (2.2), `formattedString` (2.3) and `deprecated` (O2), sorted by `uri`, current before deprecated. A CPE that one feed marks deprecated and another lists as current appears twice. A pair with no such CPE answers an empty page, not 404, and that empty list is not cached, so made-up pairs cannot fill the LRU of 128. `vendor` and `product` are at most 255 characters, the column width (Huma counts characters; longer is 422). A value holding a NUL byte or invalid UTF-8 can match no stored CPE, so it answers the empty page with no read and no log line (`harden-serve-http` D4).
- **Values:** vendor and product are the WFN values upstream stores, with special characters escaped by a backslash (`multi\-tool`), as `listCpeVendorProducts` returns them.
- **`searchCpes`:** returns `CpeSearchResult {matches}`, not paged:
  - the CPEs of the enabled-feed titles most similar to `title` by Jaro similarity;
  - each title's CPEs together, by score descending, then title, then `uri`;
  - scores of 0 are left out.

  `title` is required, 1 to 128 characters (O7); `limit` is 1 to 50 items, default 50. Huma rejects anything else with 422 before a read.

  At most 2 searches run at once. A request waits up to 2 s for a slot, then answers 503 problem+json ("CPE search is busy; retry shortly") with `Retry-After: 1`, which the operation already declared, and the refusal is not logged. A request whose client leaves, while waiting or while its titles are ranked, is a 499 at DEBUG like any CPE read; ranking checks the request context every 4,096 titles, so an abandoned search stops (`harden-serve-http` D5, O3; spec `cpe-source`).
- **Every CPE operation:**
  - a disabled feed contributes nothing, even with rows left from an earlier load (BR-002); with no feed enabled, nothing is read;
  - before the first load, the lists answer empty pages and search no matches. Never loaded is decided by the cache stamp, whose `GetFetchMeta` read alone says it, so a missing `categorized_cpes` at the stamp's `MAX(id)` read is a 500 too (`fix-api-data-edge-cases` D4); once a feed has loaded, a missing `categorized_cpes` is a 500 that hides its cause, never an empty answer, and is not cached (`bound-serve-database-access` D7, CR-032);
  - while PostgreSQL cannot be reached, 503 naming no host, role or password;
  - 503 also while PostgreSQL refuses work for lack of resources (SQLSTATE class 53) or cancels a statement at the serve role's `statement_timeout` (57014), logged at WARN as overloaded (`bound-serve-database-access` D6, O3);
  - 499 for a request whose client went away, logged at DEBUG only (O4);
  - any other read error is a 500 that hides its cause.

**MSRC operations** (`add-msrc-module` D8, D10, O2 to O5; spec `msrc-source`):
- **Lookups:** `getMsrcVulnerability` and `getKbSupersedence` are unpaged single-key lookups (O2). Each reads one row of the `msrc` tables through a lazily opened read-only `pgxpool` on the `search_path=msrc` DSN.
- **IDs:** `cveId` must match `^CVE-\d{4}-\d{4,}$`, and `kbId` must be 5 to 8 digits with no `KB` prefix. Huma answers anything else with 422 before a read (O5). Records whose IDs are `ADV…`, `CAN-…` or malformed (574 of 40,496 at the measured commit) are stored but cannot be reached.
- **`getMsrcVulnerability`:** 200 with an `MsrcVulnerability`. The values are as published: scores and dates are strings, and the description, FAQs, mitigation, workaround, acknowledgment names and revision notes may hold HTML, which clients must not render unsanitized.
- **`getKbSupersedence`:** 200 with a `KbSupersedence`, whose `kbIds` is every KB that supersedes the given one, directly or through others, in ascending numeric order (O3). Each KB is listed once, in numeric order (digit strings by length, then text; anything that is not all digits last, in byte order), and never the requested KB: upstream's publisher stores the successors in byte order and, where its graph has a cycle, with the KB itself, so the mapper sorts and filters at read time. A KB with no supersedence entry, such as a current update, answers 404 saying no supersedence is recorded (O4), and so does an entry left with no successor (`fix-api-data-edge-cases` D6, O3).
- **Both operations:**
  - 404 for an unknown ID; for a disabled source, without reading, even when rows remain (BR-002); and for a schema `ingest` never migrated (SQLSTATE `42P01`);
  - 503 while PostgreSQL cannot be reached, naming no host, role or password, and normal answers again once it is back, without a restart;
  - 503 also while PostgreSQL refuses work for lack of resources (SQLSTATE class 53) or cancels a statement at the serve role's `statement_timeout` (57014), logged at WARN as overloaded (`bound-serve-database-access` D6, O3);
  - 499 for a request whose client went away, logged at DEBUG only (O4);
  - any other read error, including a stored record that fails to decode, is a 500 that hides its cause.

**OVAL operations** (`add-oval-module` D7 to D9, D11, D16, O1, O9; spec `oval-source`):
- **Configured releases only (BR-003):** `{family}` is one of `debian`, `ubuntu`, `alpine`, `redhat`, `oracle`, `amazon`, `fedora`, `suse-enterprise-server` and `opensuse-leap` (the configuration keys, O2) with at least one configured release, and `{release}` is a release configured for it. Anything else answers 404 problem+json naming what is configured, without reading, even when rows from an earlier configuration remain. The store takes its snapshot of `sources.oval` when `serve` starts.
- **SUSE service packs (O1):** a SUSE family's configured release with no dot (`15`) also serves `<rel>.<n>` (`15.7`), because one SLES file stores one root per service pack. Leap's releases already carry a dot and get none.
- **`listOvalByPackage`:** pages, 25 at a time and by `definitionId` in byte order, every definition of the release with an affected package named exactly `{name}`, each once (O9). Walking every page gives what goval's unpaged `GetByPackName` gives.
- **`listOvalByCve`:** returns `OvalDefinitions {definitions}`, not paged: every definition whose advisory names the CVE, each once, by `definitionId`. Its largest measured answer was 87 KB. It reads in one read-only snapshot, as `listOvalByPackage` does (`fix-oval-read-consistency` D2, O1 a).
- **`listOvalAdvisories`:** pages, 25 at a time, the release's `OvalAdvisoryCves {advisoryId, cveIds}` by `advisoryId` in byte order. Alpine's feed names no advisories, so it answers an empty page.
- **Inputs:** `arch` narrows `affectedPackages` for amazon, oracle and fedora, whose feeds give one, and has no effect for the others. `cveId` must match `^CVE-\d{4}-\d{4,}$`, `{name}` is 1 to 256 characters, and `limit` is 1 to 25. Huma answers anything else with 422 before a read. `{family}`, `{release}` and `{name}` are plain path strings, so the contract does not depend on configuration (TEST-014).
- **Every OVAL operation:**
  - before the release or the `oval` schema was ever loaded, empty results: an empty page or an empty `definitions` list;
  - while PostgreSQL cannot be reached, 503 naming no host, role or password, and normal answers once it is back, without a restart;
  - 503 also while PostgreSQL refuses work for lack of resources (SQLSTATE class 53) or cancels a statement at the serve role's `statement_timeout` (57014), logged at WARN as overloaded (`bound-serve-database-access` D6, O3);
  - 499 for a request whose client went away, logged at DEBUG only (O4);
  - any other read error is a 500 that hides its cause;
  - each answer comes from one load of each root it reads; an advisory list whose release is reloaded twice while it is built answers 503 (`fix-oval-read-consistency`; see Consistency);
  - the lists inside a definition (`affectedPackages`, `references`, and in `advisory` the `cves`, `bugzillas`, `affectedResolutions` with their `components`, and `affectedCpes`) come in no fixed order, in goval's reads and ours alike: the preloads have no `ORDER BY`.

**Source status operation** (`fix-api-data-edge-cases` D3; spec `source-status`):
- **`listSources`:** 200 with one `SourceStatus` per configured item, in the fixed source order. Status states are derived when read (`internal/status`).
- **Before the first ingest:** the status table and its schema do not exist, PostgreSQL reports both as SQLSTATE 42P01, and the store reads that as no records. Every item is `never-loaded`, or `disabled` where configuration turns it off, with no times, error or version.
- **Any other read error:** 503 whose body names no host, role or password, and whose cause is logged at ERROR. A cancelled request is still 503, logged at DEBUG: unlike the source modules' operations it has no 499.

**Huma settings that shape the SDKs:**
- `config.CreateHooks = nil`, so there is no `$schema` field and no `Link` header in responses.
- An explicit `OperationID` and `Tags` on every operation.
- Unique DTO names (`CveReference`, `OvalReference`). Huma's default namer drops the package path, so two Go types with the same name would collide.
- `info.version` follows semver and is bumped by hand together with the spec. It is `0.1.0` until the v0.1.0 tag.
- Every object schema says `additionalProperties: true`, so SDKs from an older spec tolerate added response fields (ADR-004, spike S2 D1). Huma has no exported switch for this at v2.41.0, so the API builder sets it on every registered schema after all modules have registered.
- Arrays stay nullable (`huma.DefaultArrayNullable = true`, Huma's default; S2 D2).
- Errors use Huma's own schema names, `ErrorModel` and `ErrorDetail`, served as `application/problem+json`.
- Huma's `/docs` UI and `/schemas` routes are off; only the API and the OpenAPI documents are served.
- Both spec files list one server, `http://127.0.0.1:8080`, the default listen address, whatever `server.listen` is set to.
- Every operation ID is unique and lower camel case (`getCve`), with exactly one tag; the builder rejects anything else.

**Pagination (ADR-005):**
- Requests take `limit` and `cursor`; responses return `{ "items": [...], "nextCursor": "..." }`. `items` may be `null`; `nextCursor` is absent on the last page. `Page[T]` is named `Page<T>` in the spec (`PageString`, `PageCveDetail`, `PageAdvisoryCves`, `PageCpeVendorProduct`, `PageCpeEntry`, `PageOvalDefinition`, `PageOvalAdvisoryCves`).
- `limit` runs from 1 to the operation's page size, which is also its default: 50 for IDs, 25 for full objects. Huma answers anything else with 422 before the handler runs.
- The cursor is the last sort key, base64url-encoded without padding. The next page starts at the first item whose key sorts strictly after it, so a cursor resumes after a re-ingest even when its key is gone. A cursor that does not decode to a key the operation can read is 422 at `query.cursor`.
- Order: CVE IDs numerically, by year and then number; advisory IDs in byte order, since their formats differ per feed. CPE pairs by vendor, then product, and CPE entries by `uri`, current before deprecated, all in byte order. Their cursor keys join the parts with `\x00`, which PostgreSQL text cannot hold, so key order is tuple order (`add-cpe-module` D6). OVAL definitions by `definitionId` and OVAL advisories by `advisoryId`, both in byte order, with each advisory's `cveIds` in numeric order (`add-oval-module` D9, D16). Sets are sorted in Go, so the order does not depend on the database's collation.
- Cache (`internal/cache.Lists`, configured by `internal/source/cve/lists.go`): each sorted set (all CVE IDs, each advisory feed, each requested CPE) is built on its first request; concurrent first requests share one build (singleflight). Every paged request reads `fetch_meta.LastFetchedAt` through upstream's `GetFetchMeta`; when it changes, the whole cache is dropped. The stamp is a `Stamp`, a time and a sequence number: `cve` uses `LastFetchedAt` alone, and `cpe` adds `MAX(id)` of `categorized_cpes`, read through its read-only pool, one primary-key lookup per request, so its lists follow every insert that commits rows, even when the load then fails before it writes `LastFetchedAt` (`fix-api-data-edge-cases` D4, O4). A request holding a stamp the cache has already replaced (it remembers the last 8) is answered from the current entries and never resets them, so a request that read its stamp before a load cannot roll a newer build back; "replaced" is the test, not "smaller", so a clock that steps back, or a `MAX(id)` that falls when a feed is emptied, cannot freeze the cache. Nothing refreshes on a timer. Per-CPE lists live in an LRU of 128 and hold IDs only. Failed builds are not kept. The `cpe` module uses the same shared type (`internal/source/cpe/lists.go` configures it), its own instance, dropped when its stamp changes (`LastFetchedAt` and `MAX(id)`, above). `add-cpe-module` D16 first copied the cache into `cpe`; `lift-shared-module-code` (D4) reversed that, and each module now passes only its LRU key prefix (`cpe:` or `pair:`), its LRU size (128) and its log label. Its fixed entries are the pair set and the title set; per-pair CPE lists live in an LRU of 128.
- OVAL (`internal/source/oval/lists.go`, `add-oval-module` D9, D16): one advisory list per (family, release), built on its first request, one build per key at a time, failed builds not kept, in an LRU of 64 for the service-pack keys. Its stamp is the root's load time (`GetLastModified`); a changed stamp drops that key only. A build is kept only when the stamp, read again after it, is unchanged (`fix-oval-read-consistency` D3; see Consistency). A stamp before 1970 is goval's answer for a root that does not exist yet, so it counts as never loaded and nothing is cached. `listOvalByPackage` caches nothing: each request reads the matching definition IDs and loads only its page (O9).
- CPE lists (`internal/source/cve/cpe_rows.go`, `speed-up-cpe-matching` D2, D3, D7) give the result of `GetByCpeURI`'s rule at v0.16.2, without reading whole CVEs:
  - **Reads:** one joined `SELECT` per enabled CPE-bearing feed fetches the CPE rows with the requested part, vendor and product, with their CVE IDs: `nvd_cpes`, `fortinet_cpes`, `paloalto_products` and `cisco_products` first, then `vulncheck_cpes` and `jvn_cpes`.
  - **Decision:** each row is decided as it arrives:
    - a verified row (NVD, Fortinet, Palo Alto, Cisco) keeps its CVE when upstream's `match` finds an exact, rough or vendor-product match;
    - a CVE with any verified row ignores its VulnCheck and JVN rows;
    - otherwise a VulnCheck row counts on `match`, and a JVN row on `isSamePartVendorProduct`.
  - **IDs:** only `CVE-` IDs count. Only per-CVE flags are held during the build.
  - **Pages:** `listCvesByCpe` still reads the 25 IDs of a page with `Get` at concurrency 8, masks them, and applies upstream's `filterCveDetailByCpeURI`. That per-CVE path is also the reference `TestCpeRowsMatchPerCVEPath` holds the rows to.
- Measured 2026-11-25 (`speed-up-cpe-matching` `measurements.md`), after a full ingest:
  - **Memory:** about 156 MB in `serve` with every CVE list and seven CPE lists cached.
  - **Full lists:** about 2 s to build the ID and EUVD lists.
  - **CPE lists:** 0.42 s for `cpe:/o:linux:linux_kernel` (22,230 CVEs; 114 s on the earlier per-CVE path), 0.89 s for a versioned `linux_kernel` request, and 20 to 40 ms for products with a few hundred CVEs.
  - **Pages:** warm in 1 to 3 ms; a `listCvesByCpe` page takes 0.18 to 0.19 s.
- Measured 2026-11-25 and 2026-11-26 for the `cpe` module (`add-cpe-module` `measurements.md`), after a full `ingest cpe` with 204,421 pairs and 2,093,696 distinct titles:
  - **Lists:** `listCpeVendorProducts` 0.42 s on its first request, about 1 ms warm; `listCpes` 33 ms first for `linux/linux_kernel` and 111 ms for `vim/vim`, about 1 ms warm.
  - **Search:** `searchCpes` with `limit=50` takes 1.42 to 1.44 s on its first request after a load, which builds the title set. Warm, it takes 0.18 to 0.22 s for typical titles and at most 0.84 s at 128 characters. Time grows linearly with `title`'s length, which is why `title` is capped at 128 characters (O7; 1.28 to 1.35 s at the earlier 256).
  - **Memory:** `serve` holds 379 to 424 MB with every CPE cache built (7.9 MB fresh), mostly the title set. That is within the owner's 512 MB budget for the CPE caches (O6). A later run on 2026-11-27 with the 128 largest pair lists built too (`harden-deployment-config` `measurements.md`, TEST-019) shows a live heap of 169 to 177 MB, and the container reaches 504 to 528 MB after warm searches, because title scoring leaves garbage that the runtime returns late; the owner kept the 512 MB budget (`harden-deployment-config` owner decision O6 at apply; NFR-003).
- Measured 2026-11-26 for the `oval` module (`add-oval-module` `measurements.md`, after O9 and O10), against a full default `ingest oval`:
  - **Package pages:** the worst page is 1.88 MB at 0.157 s warm (SLES 15.7 `OES-release`, 30,052 definitions, 1,203 pages). A page's time is mostly the read of every matching ID, which runs for each page, so a full walk of that package takes 238.5 s. Unpaged, the same answer was 215.6 MB in about 5.2 s, which is why the operation pages (O9).
  - **CVE lookups:** at most 0.068 s warm.
  - **Advisories:** 0.62 s on the first request for SLES 15.7 (32,355 advisories), 0.07 s for Debian 12, 0.8 to 1.2 ms warm.
  - **Memory:** the 30 advisory lists hold about 111.4 MB of live data, under the 128 MB gate (O10). `serve`'s container reaches about 640 MB once every list is built; that figure is recorded, not gated.

**Ingest flow (ADR-006):** see `diagrams/ingest-flow.mmd`.

**Future additions are additive:**
- A merged view gets a new path such as `/v1/vulnerabilities/{cveId}`.
- Auth adds a `securitySchemes` entry, applied in the one route registration function.

## Configuration

Settings resolve from built-in defaults, then an optional YAML file given with the global `--config` flag, then environment variables named `VULNFEED_` plus the upper-case key with dots and hyphens as underscores (`server.listen` is `VULNFEED_SERVER_LISTEN`, `sources.oval.suse.opensuse-leap` is `VULNFEED_SOURCES_OVAL_SUSE_OPENSUSE_LEAP`; `add-oval-module` D12). Unknown keys and invalid values are usage errors (exit 2). `spec` reads no configuration. Every section below exists, and every source has its own. Feed switches are strict booleans: a value that is not `true` or `false` (in YAML, or a string `strconv.ParseBool` reads, as an environment variable is) is a usage error naming the key (`add-cve-module` D11). `server.allowed_hosts` is a list of DNS host names, labels of letters, digits and hyphens separated by dots, at most 253 characters, with no port, scheme, wildcard or IP address; anything else is a usage error naming the key (`harden-serve-http` D3).

```yaml
server:
  listen: 127.0.0.1:8080          # default; VULNFEED_SERVER_LISTEN overrides it (ADR-008). Port is an assumption (A-006)
  allowed_hosts: []               # extra DNS names serve accepts as Host, beyond localhost and IP addresses; VULNFEED_SERVER_ALLOWED_HOSTS, comma-separated (harden-serve-http O1 c)
database:                         # the defaults carry no password; a DSN must not set search_path (vulnfeed sets it per source, ADR-002)
  ingest_dsn: postgres://vulnfeed_ingest@127.0.0.1:5432/vulnfeed   # used by ingest only
  serve_dsn: postgres://vulnfeed_serve@127.0.0.1:5432/vulnfeed     # used by serve only (read-only role)
  # a DSN without connect_timeout (and no PGCONNECT_TIMEOUT) gets 5 s; serve's connection bounds are fixed in code (bound-serve-database-access D2, O2)
  # no sslmode in the defaults, which pgx treats as prefer (TLS if the server offers it, no certificate check): for a database on another host use sslmode=verify-full (deploy/README.md; harden-deployment-config D8; TLS deployment is OOS-006)
  serve_role: vulnfeed_serve      # the role ingest grants read access to
stale_after: 168h                 # a Go duration > 0; 7 days (Q-001). Each module adds a per-source override
ingest:
  http_proxy: ""                  # optional http or https URL; carried by ingest's default HTTP transport, so every fetch uses it; the upstreams' http-proxy key stays empty (harden-ingest-fetch O1 b)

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
    stale_after: ""    # optional; unset uses the global stale_after (Q-001)
  cpe:
    nvd: true          # GHCR vuls-data-raw-nvd-api-cpe and -cpematch
    vuls: true         # raw.githubusercontent.com vulsio/go-cpe-dictionary annotation/vuls.json
    jvn: false         # jvndb.jvn.jp RSS
    stale_after: ""    # optional; unset uses the global stale_after (Q-001)
  oval:                # one release list per family; a release is ^[0-9]+(\.[0-9]+)?$, listed once (add-oval-module D12)
                       # quote releases: an unquoted 16.0 is a YAML float and is rejected; integers such as 13 are accepted
                       # from the environment a list is comma-separated; emptying a family (fedora: []) needs this file
    debian: ["13", "12"]
    ubuntu: ["24.04", "22.04"]
    alpine: ["3.24", "3.23"]
    redhat: ["9", "8"]
    oracle: ["10", "9"]
    amazon: ["2023", "2"]   # "1" is refused: fetched over plain HTTP end to end (harden-ingest-fetch O4 a)
    fedora: ["45", "44"]
    suse:
      suse-enterprise-server: ["15", "12"]
      opensuse-leap: ["16.0", "15.6"]
    stale_after: ""    # optional; unset uses the global stale_after (Q-001)
  msrc:
    enabled: true
    ref: main          # a branch, tag or commit SHA of windows-vuln-feed; a SHA pins the data (add-msrc-module O1)
    stale_after: ""    # optional; unset uses the global stale_after (Q-001)
```

### Release matrix evidence (checked 2026-11-24; loaded 2026-11-26)

Every release below loaded `ok` in `add-oval-module`'s full ingest of 2026-11-26 (`measurements.md`).

| Distro | Releases | Evidence |
|---|---|---|
| Debian | 13, 12 | goval supports up to 13; Debian publishes OVAL for both trixie and bookworm |
| Ubuntu | 24.04, 22.04 | goval supports both; 26.04 not yet in goval's version switch (OOS-005). Loaded through the `oval` module's port of goval's converter: goval's own recognises none of the status phrases in Canonical's current feeds (OVAL generator v2) and would load every definition without packages (`add-oval-module` O8) |
| Alpine | 3.24, 3.23 | secdb has `main.yaml` and `community.yaml` for both; no v3.25 yet |
| RHEL | 9, 8 | Red Hat's OVAL stream index lists no RHEL 10 file (OOS-005) |
| Oracle | 10, 9 | goval parses the version from definition text; Oracle Linux 10 definitions exist |
| Amazon | 2023, 2 | goval supports both. AL2 reached end of support 2026-06-30; it stays `ok` while it loads, because `stale` is measured from the last successful load, not from upstream's last change (Q-008). Its extras catalog is fetched over plain HTTP (trust boundary 1; `add-oval-module` O6). Release `1` is refused at configuration load (exit 2), because goval fetches it over plain HTTP end to end (`harden-ingest-fetch` D9, O4 a) |
| Fedora | 45, 44 | Fedora 45 released 2026-11-03. goval's fetcher fails: it requires the Modular repository, which Fedora retired (S3). Both load through the `oval` module's port of goval's non-modular fetcher (S3 D1) |
| SLES | 15, 12 | SLES 16 is published as `suse.linux.enterprise.16`, which goval doesn't build (OOS-005). Both load (S3). Each file stores one root per service pack (15, 15.1 to 15.7; 12, 12.1 to 12.5), served under the configured `15` and `12` (`add-oval-module` O1) |
| openSUSE Leap | 16.0, 15.6 | Files published under the names goval builds. Leap 15.6 reached end of life 2026-04-30, and its file has not changed since 2026-06-25; it stays in the defaults and shows `ok` while it loads (O6) |

## Database setup (from spikes S1 and S4)

**Server:** PostgreSQL 18.7, the Debian variant `postgres:18.7-trixie`, pinned by digest in `deploy/compose.yaml` (`add-local-deployment`).

**Roles.** An admin step runs once and creates only the roles (`deploy/sql/roles.sql`, run by compose's first-run script `deploy/initdb/10-roles.sh`, or by the user on their own Postgres):

```sql
CREATE ROLE vulnfeed_ingest LOGIN PASSWORD '...';
CREATE ROLE vulnfeed_serve  LOGIN PASSWORD '...';
GRANT CONNECT, CREATE ON DATABASE vulnfeed TO vulnfeed_ingest;
GRANT CONNECT ON DATABASE vulnfeed TO vulnfeed_serve;
ALTER ROLE vulnfeed_serve SET default_transaction_read_only = on;
ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;
ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';
```

`serve` holds at most 44 connections itself (see the store paragraph below), so the connection limit is a backstop: it keeps PostgreSQL's other connections for `ingest` and administrators. The statement timeout ends a runaway read; the slowest legitimate one, a CVE list build, takes about 2 s. Both statements are idempotent. The first-run script applies them; a volume or roles created before they were added need them once, as `deploy/README.md` describes (`bound-serve-database-access` D8); running the script again applies them too (`harden-deployment-config` D5).

**Passwords and re-runs** (`harden-deployment-config` D5; CR-040):
- The script reads both passwords from the environment of the psql process (`VULNFEED_INGEST_PASSWORD`, `VULNFEED_SERVE_PASSWORD`, with `\getenv`, so psql 15 or later), never from its command line, and stops with a message naming the variable if one is unset. An empty password passes that check and PostgreSQL treats it as none, so both must be non-empty.
- It creates a role only when it is missing, using `\gset` and `\if`, because psql neither expands nor sends the lines of a false branch. On a re-run no password reaches the server, an existing role keeps its password and is not otherwise altered, and the grants, `default_transaction_read_only`, the connection limit and the statement timeout apply every time. psql's `\password` changes a password.
- The session sets `log_statement = 'none'`, `log_min_error_statement = 'panic'`, `log_min_duration_statement = -1`, `log_min_duration_sample = -1` and `log_transaction_sample_rate = 0`, so the first run's `CREATE ROLE ... PASSWORD` stays out of the server log whatever the server's logging is (owner decision O3 a; the fifth setting is the owner's addition at apply, 2026-11-27, because a sampled transaction would log the statement). `pg_stat_statements`, if the user's own server has it, is not covered.
- Tests (`internal/db`): `TestRolesScriptRerun`, `TestRolesScriptOneRoleMissing` and `TestRolesScriptPasswordUnset`.

Every `ingest` run then prepares the database before any `NewDB`: `internal/db.Prepare` runs as the ingest role, in one transaction, and is idempotent. The transaction first takes the preparation lock, `pg_advisory_xact_lock` on `PrepareLockKeys()`. The lock waits and ends with the transaction, so concurrent `ingest` processes prepare one after another. Without it, two processes starting together failed on catalog rows: `TestPrepareConcurrent` reproduced a duplicate key in `pg_default_acl` before the fix (review CR-006; `harden-ingest-runs` D7). It grants `serve` (the `database.serve_role` setting) read access to everything `ingest` creates, creates the schemas, and creates the status table `meta.source_status`:

```sql
ALTER DEFAULT PRIVILEGES GRANT USAGE ON SCHEMAS TO vulnfeed_serve;
ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO vulnfeed_serve;
CREATE SCHEMA IF NOT EXISTS cve;                       -- likewise cpe, oval, msrc and meta
GRANT USAGE ON SCHEMA cve TO vulnfeed_serve;           -- covers schemas and tables made before
GRANT SELECT ON ALL TABLES IN SCHEMA cve TO vulnfeed_serve;  -- the default privileges existed
CREATE TABLE IF NOT EXISTS meta.source_status (...);   -- one row per (source, feed, release)
```

The status schema is `meta` (ADR-002). Its table keeps, per item, the last attempt and last success times, the last error and the upstream version: for `msrc`, the data commit it loaded; for the other sources, the upstream library version (`add-msrc-module` D7, O6). The version is recorded on success and kept when a load fails, for every source, because the old data is still what is served. An item that has never loaded has none (`harden-ingest-runs` D8, O2). The last error is stored without the database's host, port, database or role, because `/v1/sources` serves it without authentication; log lines keep them (D6, O1). `stale`, `never-loaded` and `disabled` are derived when `/v1/sources` reads it, never stored.

- Every schema and table `ingest` creates later is readable by `serve` with no further admin step.
- Two layers stop `serve` from writing: `default_transaction_read_only` and the missing privileges.
- A missing schema makes upstream migrations fail with SQLSTATE 3F000. A table in `public` before `cve` or `cpe` has migrated makes their `NewDB` refuse with a misleading "SchemaVersion is incompatible" error, so the service keeps nothing in `public`.

**MSRC migrations** (`add-msrc-module` D4, D5). The `msrc` module has no upstream driver and owns its tables. `Load` applies its migrations first, in one transaction, as the ingest role, on the `search_path=msrc` DSN, so the tables land in `msrc` only.
- `schema_migrations` records each version applied.
- Version 1 creates `vulnerabilities (cve_id, record jsonb)`, `kb_supersedence (kb_id, superseded_by text[])` and `load_meta`, which holds the commit loaded.
- Version 2 adds `load_meta.code_version` (text, default `''`) and `load_meta.schema_version` (int, default 0): the windows-vuln-feed code pin and the schema version the rows were stored with. A row stored before version 2 holds the defaults (`fix-api-data-edge-cases` D5, O2).
- The skip rule: `Load` records success with nothing downloaded only when the stored commit, code pin and schema version equal the resolved commit, the binary's pin and its latest schema version. A pin of `unknown` (no build info) never matches. The first run after version 2, a windows-vuln-feed bump or a later migration therefore reloads once (3.1 s at the measured commit, NFR-003). A change to what `Load` stores beyond upstream's model must come with a migration step, which may be a no-op, so the version moves (`migrate.go`).
- Rollback: this is the first migration whose rollback needs a note. A binary at schema version 1 refuses a database at version 2 ("use a newer vulnfeed"), so going back to an older binary needs the `msrc` tables dropped and a fresh `ingest msrc`. Setting `sources.msrc.ref` to an earlier commit, the phase 3 rollback, needs no binary change.
- `Prepare` runs before `Load`, so the default privileges above give `serve` `SELECT` on them.
- A database at a newer version than the binary knows fails the load, naming both versions.
- `serve` never migrates. Before the first `ingest msrc`, the missing tables read as an empty source.

**Upstream globals, set once at `ingest` startup and never in `serve`.** These are the viper keys library code reads at the pinned tags, plus each upstream's revision. Since `harden-ingest-fetch`, `SetUpstreamSettings` also sets two process-wide settings the upstream fetchers inherit: Go's default HTTP transport and the git environment (the last two rows). `internal/ingest/upstream.go` is the only file that sets the viper keys (forbidigo bans package-level viper calls everywhere else). Each source module sets its own upstream's revision through `ingest.Source.ApplyUpstreamSettings()`:

| Global | Value | Read by | Notes |
| --- | --- | --- | --- |
| `batch-size` | 25, one value for all sources (S4 D2) | all three `db/` packages | Upstream CLI defaults differ (cve 5, cpe 100, goval 25); one global can't safely vary per source while sources run concurrently. Performance is measured per module (NFR-003); OVAL at 25 loads all 18 default releases in 6 min 29 s (`add-oval-module` `measurements.md`) |
| `log-json` | `true` (`add-ingest-framework` D7) | all three `db/` packages | `false`, the upstream default, draws progress bars on stderr |
| `http-proxy` | empty (`harden-ingest-fetch` O1 b) | all three fetchers | Every upstream fetch path then takes its no-proxy branch, which uses `http.DefaultTransport`, and `ingest.http_proxy` goes on that transport (below). With the key set, goval and go-cve's JVN cert fetch would build bare transports with no limits, and go-cpe's GHCR fetch has no proxy branch at all (review CR-008, CR-009; D2, D3) |
| `threads` | `runtime.NumCPU()` | go-cpe `models.ConvertToModels`, `fetcher/jvn` | **Unset, it deadlocks go-cpe ingest silently** |
| `wait` | upstream default, `0` | go-cpe `fetcher/jvn` | |
| `full` | upstream default, `false` | go-cve `fetcher/nvd` | |
| `without-jvncert` | upstream default, `false` | go-cve `fetcher/jvn` | |
| `no-details` | upstream default, `false` | goval `models/<distro>` | |
| each upstream's `config.Revision` | the module version from `runtime/debug.ReadBuildInfo()`, for example `v0.16.2` (S1 D2) | `UpsertFetchMeta` | Embedded builds leave it empty otherwise. Each source module sets its own through `ingest.Source.ApplyUpstreamSettings()`, which `cmd/vulnfeed/ingest.go` calls once per planned source right after `SetUpstreamSettings` (`add-cve-module` D2). `cve`, `cpe` and `oval` each set their upstream's in their own `version.go`; a source with none, such as `msrc`, implements a no-op |
| `http.DefaultTransport` | a clone of Go's default transport with an idle deadline of 2 minutes, moved on every read and write of a connection, a 60 s `ResponseHeaderTimeout`, and `ingest.http_proxy` as its `Proxy` (the environment's proxy settings when it is empty); constants, not settings (`harden-ingest-fetch` D1, D3, O2 a) | goval `fetchFileWithUA` (every goval fetcher and the Fedora port); go-cve `fetchFile`, `FetchFromGHCR` and `collectCertLinks`; go-cpe `fetchFile` and its GHCR `fetch`, through oras' retry transport, which resolves `http.DefaultTransport` on every round trip | It stays an `*http.Transport`, because go-cve's GHCR proxy branch and the MSRC fetcher type-assert and clone it, so the MSRC client inherits both limits. Go's dial (30 s), TLS handshake (10 s) and idle-connection (90 s) timeouts and HTTP/2 stay. A stall becomes an I/O error inside upstream's own code, so the item fails after upstream's retries and the run moves on (ADR-006). `TestHTTPPathsMatchUpstream` in `cve`, `cpe` and `oval` hashes these functions and lists every upstream site that builds an HTTP client or reads `http-proxy`, so a bump that changes or adds one fails (D8) |
| git environment | `GIT_CONFIG_NOSYSTEM=1`, `GIT_CONFIG_GLOBAL=/dev/null`, `GIT_ATTR_NOSYSTEM=1` and `GIT_CONFIG_COUNT=2` with `core.fsmonitor=false` and `core.hooksPath=/dev/null`, set with `os.Setenv` (`harden-ingest-fetch` D5) | the `git restore` that go-cve's `FetchFromGHCR` and go-cpe's `fetch` run, which inherits the process environment | The ingest image's `ENV` values (`Dockerfile`), so a host binary run has them too. Set unconditionally: a user's own `GIT_CONFIG_COUNT` entries are replaced ("Security") |

Owner decisions: `batch-size` (S4 D2), `config.Revision` (S1 D2), `log-json` (`add-ingest-framework` D7), `http-proxy` empty with the proxy on the transport (`harden-ingest-fetch` O1 b) and the transport's limits (O2 a). The other viper values are upstream's CLI defaults. `internal/ingest/upstream_test.go` asserts every key and value, and `cmd/vulnfeed/upstream_settings_test.go` asserts that `serve` and `spec` leave them unset; that test also checks they leave Go's default transport in place and set no git variable, and `internal/ingest/transport_test.go` and `gitenv_test.go` test the transport and the git environment.

`debug-sql` is not a viper key; it is `OpenDB`'s `debugSQL` argument. `serve` needs none of these globals: library code reads them only on insert paths.

**`serve` drivers.** Upstream's only exported constructor, `NewDB`, always runs `MigrateDB`, and a driver built outside the package has no dialect name, so `OpenDB` rejects it. Each module that owns an upstream driver (`cve`, `cpe`, `oval`) therefore pulls the upstream's unexported `db.newDB` through `//go:linkname` (a bodyless declaration, an empty `.s` file, `import _ "unsafe"`), then calls `OpenDB()` only (S4 D1). The linkname stays inside its module, and TEST-021 pins it. The `cve` module also linknames three helpers for its CPE lists, each pinned by its own test:
- `filterByCpe` (`filterCveDetailByCpeURI`, `add-cursor-pagination` D4);
- `matchRow` (`match`, `speed-up-cpe-matching` D3);
- `samePVP` (`isSamePartVendorProduct`, `speed-up-cpe-matching` D3).

**Narrow reads.** To mask disabled feeds in `listCveIds`, the `cve` module reads each enabled feed's CVE-ID column with `SELECT DISTINCT`, the eight columns upstream's `GetCveIDs` reads, through a lazily opened read-only `pgxpool` on the same `search_path=cve` DSN (`internal/source/cve/ids.go`). Table and column names come from upstream's model types through `gorm.io/gorm/schema` with GORM's default naming, as upstream's `OpenDB` uses. Only values starting `CVE-` count, for every feed; upstream applies that rule to EUVD aliases only. `TestFeedIDReadsMatchUpstream` compares the union with `GetCveIDs` (`add-cursor-pagination` O2, D3). For CPE lists, the same pool reads the six CPE-bearing child tables, each joined to its parent for the CVE ID. The `SELECT` fetches only the URI and the four version bounds upstream's `match` uses, with names from upstream's models (`internal/source/cve/cpe_rows.go`; `TestCpeTableQueries`; `speed-up-cpe-matching` D2).

The `cpe` module reads go-cpe's `categorized_cpes` itself, through its own lazily opened read-only `pgxpool` on the `search_path=cpe` DSN (`internal/source/cpe/rows.go`; `add-cpe-module` O1, D5). Its four `SELECT DISTINCT`s read:
- the pairs;
- the CPEs of one exact pair;
- the non-empty titles;
- the CPEs of chosen titles.

Each is filtered by `fetch_type = ANY(<enabled feeds>)` and matches with `=`. Upstream's reads do neither:
- none filters by `fetch_type`, so a disabled feed's old rows would show;
- `GetCpesByVendorProduct` matches with `LIKE` (`db/rdb.go:246` at v0.10.0), so `%` and `_` act as wildcards;
- `\` is `LIKE`'s escape character, so a WFN-escaped name such as `multi\-tool` never matches itself.

Names come from `models.CategorizedCpe` (`table.go`; `TestCpeTableName`), and `TestReadsMatchUpstream` holds the results equal to upstream's reads, with every feed enabled and `LIKE`'s special characters escaped. On the ingest side, the `cpe` module's load reads `max(id)` before each feed's insert. After it, the load fails ("the new CPEs were not committed") when a row of that fetch type still has an ID at or below it. It fails with "inserted X of Y CPEs" when the feed holds none, and, for `nvd` and `vuls`, whose counts were measured equal, when it holds fewer than were fetched; `jvn`'s count was never measured, so it fails only on none. Before the insert, `fetchStep` refuses a fetch with no CPE ("no CPEs fetched"), because `InsertCpes` deletes the feed's rows before it inserts. Go-cpe ignores its transaction's `Commit` result (`db/rdb.go:304`), and the commit check catches a lost commit (`internal/source/cpe/load.go`; `TestLoadDetectsUncommittedInsert`, `TestLoadDetectsShortInsert`, `TestFetchStepEmptyFails`, `TestLoadEmptyFetchKeepsRows`; `add-cpe-module` D3, O5; `guard-empty-loads` D2, D3).

The `oval` module reads goval's tables itself in three places, through its own lazily opened read-only `pgxpool` on the `search_path=oval` DSN, with table and column names from goval's models (`internal/source/oval/table.go`; `TestOvalTableNames`):
- **Debian advisories** (`debian_advisories.go`; `add-oval-module` O4, D9): `listOvalAdvisories` reads `debians.dsa` and `cves.cve_id` for the release's root itself, because goval's `GetAdvisories` filters Debian with `dsa != ""` (`db/rdb.go:318` at v0.15.3). PostgreSQL reads `""` as an identifier, so that read fails there. Every other family uses `GetAdvisories`. `TestDebianAdvisoriesMatchUpstream` loads one fixture into a SQLite goval database, where upstream's rule works, and into PostgreSQL, and holds our read equal to upstream's.
- **Package pages** (`pages.go`; `add-oval-module` O9, D16): `listOvalByPackage` reads the IDs of the release's definitions with an affected package named exactly `{name}` (`SELECT DISTINCT`, joining `roots` and `packages`, with `arch` for amazon, oracle and fedora), pages them by `definitionId`, then loads only that page through GORM with goval's models and the preloads `GetByPackName` uses. Releases are normalised as goval's `formatFamilyAndOSVer` does, and Red Hat packages go through a port of goval's `filterByRedHatMajor`; `TestReleaseRulesMatchUpstream` hashes both upstream functions. `TestPackagePagesMatchUpstream` walks every page at `limit=1` and at the default and holds the result equal to `GetByPackName`'s. Both steps run in one read-only REPEATABLE READ transaction, begun through GORM over that pool (`snapshot`), so a reload that commits between them is wholly outside the page (`fix-oval-read-consistency` D1; `TestPackagePageDuringReload`).
- **CVE lookup** (`pages.go`, `cveDefinitions`; `fix-oval-read-consistency` O1 a, D2): `listOvalByCve` reads the IDs of the release's definitions whose advisory names the CVE (`SELECT DISTINCT`, joining `roots`, `advisories` and `cves` as `GetByCveID` does, `db/rdb.go:254-258` at v0.15.3), then loads them with the same preloads, in the same kind of snapshot. It replaced goval's `GetByCveID`, whose `Find` and preloads ran as separate statements (review CR-012). Releases, `arch` and Red Hat packages are handled as for the package pages. `TestCveLookupMatchesUpstream` holds every CVE of every fixture root, with and without each arch, equal to `GetByCveID`, and `TestCveLookupDuringReload` holds the snapshot. goval's driver now serves only the advisory stamps (`GetLastModified`) and `GetAdvisories`.

On the ingest side, the module writes goval's tables in one place outside goval's API (`load.go`, `deleteOrphanComponents`; `fix-oval-read-consistency` O2 A, D6; review CR-014). After a load's last `InsertOval` and before its final `UpsertFetchMeta`, it deletes the `components` rows whose `resolutions` row is gone, as the ingest role, on its own pgx connection to the source DSN. `InsertOval` deletes a root's old advisories with `Select(clause.Associations)` (`db/rdb.go:452` at v0.15.3), and gorm v1.25.7's `DeleteBeforeAssociations` builds the nested has-many delete from an empty `Resolution` and skips it, because its ID list is empty (`callbacks/delete.go:44-75`). So every reload of a release with components, Red Hat's, left them behind: 4 of 4 per reload of the Red Hat fixture. Nothing read them. The delete runs on every family's load, which also clears what earlier loads left, and a failure fails the item while the roots stay replaced. `TestReloadOrphans` asserts no orphan in any of the ten parent-child relations of goval's models after a reload of every fixture family; `TestReloadKeepsReachableComponents` holds every Red Hat answer, through the package pages and the CVE lookup, equal before and after a reload; `TestOvalTableNames` now also names `resolutions` and `components`.

The `cve` store (`internal/source/cve/store.go`) opens its driver lazily, on the first CVE request, because upstream's `gorm.Open` pings and `serve` must start while PostgreSQL is down. A failed open is retried on the next request; a successful one is kept, and upstream's gorm pool reconnects by itself (`add-cve-module` D4). While PostgreSQL cannot be reached, before or after the open, CVE requests answer 503 problem+json naming no host, role or password. A failed connection attempt, a network error, a connection cut mid-read, a bad connection, or SQLSTATE class 08 or 57P01 to 57P03 all count as unreachable. Any other read error is a 500 whose body hides the cause. A batch reads with at most 8 concurrent `Get`s, because each upstream `Get` issues about 60 queries in sequence (`add-cve-module` D7; 0.22 s for 50 IDs, `measurements.md`).

**Serve's connection bounds** (`bound-serve-database-access`, review CR-003, CR-004, CR-032, CR-033):
- **Open:** a store's driver opens through singleflight, outside the store's lock. Concurrent first requests share one open, and a request whose client leaves stops waiting at once while the open finishes on its own. A panicking open answers the module's 503 (D3).
- **Bound:** every upstream driver call goes through `LazyDriver.Do`, at most 8 at a time per store (`db.DriverCalls`). The upstream `db` packages start no goroutines at the pinned tags and serve's driver calls open no transaction, so this also caps each gorm pool at 8 connections, without reaching into upstream's pool settings. Every serve pgx pool, each module's `LazyPool` and the serve pool, is capped at 4 (`db.PoolConns`). `serve`'s ceiling is 3 × 8 + 5 × 4 = 44 connections, under the serve role's limit of 50. A request beyond the bound waits for a slot until its client leaves. Measured peaks under concurrent load: cve 8, cpe 8 to 9 and oval 8 (each against 12), msrc 4 (against 4) (D4, D5). Since `fix-oval-read-consistency` moved `listOvalByCve` from goval's driver to the oval pool, oval's peak for 40 concurrent CVE lookups is 4 (`TestOvalConnectionsBounded`, which still asserts at most 12). Its snapshot transaction holds one pool connection for all its statements and acquires nothing else while open.
- **Search gate** (`harden-serve-http` D5, O3): `searchCpes` is also bounded in CPU, at most 2 at once. A search holds its slot through all its reads, so searches hold at most 2 of the `cpe` pool's 4 connections (`db.PoolConns`), and the other 2 stay for the other CPE operations. The two bounds differ on purpose: the pool bounds connections, the gate bounds CPU, and a search spends most of its time ranking with no connection held. The gate adds no connection, so the ceiling of 44 is unchanged.
- **Timeouts:** every serve and per-source DSN without `connect_timeout` gets 5 s, so a host that never answers gives a 503 within about 5 s (D2).
- **Classification** (`db.ReadFailure`, in order):
  - a context error passes unchanged, and `ReadError` answers 499 when it is the request's own;
  - the module's sentinel passes;
  - overload (SQLSTATE class 53, or 57014 from the role's `statement_timeout`) is logged at WARN and answered 503, as is an open refused for overload;
  - unreachable is logged at ERROR and answered 503;
  - anything else is a 500 (D6, O3, O4).
- **Panics:** a panic in one of the `cve` module's batch or by-CPE workers is recovered, logged with its `stack` and answered 500, and `serve` goes on (D9).
- **Never loaded:** in the `cve` and `cpe` modules, never loaded is decided by the list cache's stamp. A table missing during a list build is a read failure, not an empty source (D7). For `cpe` the `GetFetchMeta` read decides it, and a missing `categorized_cpes` at the `MAX(id)` read of the stamp is a read failure too (`fix-api-data-edge-cases` D4).

This closes `add-cve-module`'s Risks entry "Unbounded gorm pool". The `cpe` store (`internal/source/cpe/store.go`) follows the same rules for its driver, its pool and its errors (`add-cpe-module` D4, D9; `TestServeCpeDatabaseDown`). So does the `oval` store (`internal/source/oval/store.go`), which also checks the family and release against its configuration snapshot before any read (`add-oval-module` D7, D8, D11; `TestStoreUnavailable`, `TestStoreRecoversAfterOutage`).

### Local deployment (compose)

`deploy/compose.yaml` runs the service on one machine (NFR-004) as compose project `vulnfeed-local`. The project name is not `vulnfeed`, because the earlier vulnerability-feed project used that name and its volumes. Usage is in `deploy/README.md`. Two more compose projects run the same file: `vulnfeed-e2e`, for `deploy/e2e.sh` (below), and `vulnfeed-test`, for full real ingests (below; `harden-ingest-fetch` task 4.3).

| Service | Runs | Holds | Published |
|---|---|---|---|
| `postgres` | PostgreSQL 18.7 (see "Server"); its first-run script creates the two roles | the admin and both role passwords | no |
| `vulnfeed` | `serve --config=/etc/vulnfeed/config.yaml`, listening on `0.0.0.0:8080` inside the container; `no-new-privileges`, no capability, a read-only root filesystem and `GOMEMLIMIT` 1GiB (see below) | the serve role's DSN only; the settings file, read-only | on `${VULNFEED_PUBLISH_ADDR:-127.0.0.1}:${VULNFEED_PUBLISH_PORT:-8080}` (ADR-008) |
| `ingest` | one-shot `ingest --config=/etc/vulnfeed/config.yaml` in its own image, `localhost/vulnfeed-ingest:local`, under profile `ingest` so `up` does not start it (`compose run --rm ingest <source>`); it needs outbound network access (CON-007); `no-new-privileges`, no capability, a writable root filesystem and no memory limit (see below) | the ingest role's DSN only; the settings file, read-only | no |

All three passwords are required; compose refuses to start without them (`deploy/.env.example`).

**Container settings** (`harden-deployment-config` D1 to D4; CR-039, CR-055):
- **Privileges:** both vulnfeed services have `security_opt: no-new-privileges:true` and `cap_drop: [ALL]`. Both run as UID 65532 and need no capability: `serve` listens on 8080, and `git` in `ingest` needs none.
- **How to check:** the container, not the dropped list. Podman reports `cap_drop: [ALL]` as its eleven default capabilities in `HostConfig.CapDrop`, so the check is that the container has no effective and no bounding capabilities (`EffectiveCaps` and `BoundingCaps` empty in `podman inspect`, or `CapEff` and `CapBnd` zero with `NoNewPrivs: 1` in `/proc/self/status` of `ingest`), which holds on Podman and Docker (owner, 2026-11-27). It was checked by hand on a running stack (task 2.2); `harden-e2e-checks` is to assert it the same way.
- **Read-only `serve`:** `vulnfeed` has `read_only: true`. It writes no file, and its settings file is mounted read-only. Podman adds writable tmpfs mounts under a read-only root where Docker adds none, and `serve` behaves the same on both because it writes nothing. If it ever needs a scratch directory, it gets an explicit `tmpfs:` entry.
- **`ingest`:** it keeps a writable root filesystem, since GHCR artifacts unpack under `/tmp` (8.68 GiB peak), and has no memory limit (owner decision O1 a, 2026-11-26). Its measured peaks are 4.8 to 6.7 GiB, and a limit near them would turn feed growth into an out-of-memory kill, which skips skip-and-flag (ADR-006), though the interrupted transaction rolls back and the run lock is released when its connection closes. The Podman machine's own memory is the bound. A full `ingest cve` and `ingest cpe` on 2026-11-27 reached 10.17 GiB and 8.66 GiB under `/tmp`, and a cgroup `memory.peak` of 6.53 GiB and 8.71 GiB. `memory.peak` also counts the page cache of what `ingest` writes under `/tmp`, so the CPE figure is not comparable with the 4.8 GiB that `podman stats` gave in `add-cpe-module` (`harden-ingest-fetch` `measurements.md`; NFR-003).
- **`postgres`:** the official image, unchanged by these settings. Its entrypoint starts as root and needs capabilities to prepare the data directory.
- **`GOMEMLIMIT`:** `serve` gets `${VULNFEED_SERVE_GOMEMLIMIT:-1GiB}` (O2 a). It is Go's soft limit: the garbage collector works harder near it and `serve` keeps answering above it. `1GiB` is the sum of the recorded cache figures (CVE 156 MB, CPE 512 MB, OVAL 128 MB; 796 MB) plus about 35 % for the garbage that cache builds create. `off` disables it, an empty variable gives the default, and a malformed value stops `serve` at start.
- **Measured** (2026-11-27, TEST-019, CPE part; `harden-deployment-config` `measurements.md`): after a full `ingest cpe` and the 128 largest pair lists built, the live heap is 169 to 177 MB. The container is at 504 to 528 MB after warm searches, with sampled maxima of 509 MB with the limit and 652 MB without, and a warm 128-character `searchCpes` takes 0.82 to 0.86 s with the limit. The limit does not bind. The owner accepted the result: the 512 MB budget (`add-cpe-module` O6) and `1GiB` stay (`harden-deployment-config` owner decision O6 at apply).

The first-run script also gives the serve role its connection limit and statement timeout ("Database setup", "Roles"). A volume initialised before those were added keeps the old role, because the script runs once; `deploy/README.md` gives the two statements to run once, how to undo them, and notes that two overlapping `serve` processes share the limit (`bound-serve-database-access` D8).

**Settings file** (Q-009, answered by the owner; `add-cpe-module` D13). Compose mounts one YAML file read-only at `/etc/vulnfeed/config.yaml` in `vulnfeed` and `ingest`, and passes it to both with `--config`, so both read the same settings, `sources.*` included:
- **Which file:** `${VULNFEED_CONFIG_FILE:-./config.yaml}`, relative to `deploy/`. The committed `deploy/config.yaml` lists the `sources.*` switches with their defaults, all commented out, so by default it changes nothing.
- **Precedence:** environment variables still win. Compose sets the connection strings and `server.listen` from `deploy/.env`, so the file never needs a password and cannot move `serve` off `0.0.0.0:8080` inside the container (ADR-008 is unaffected).
- **Host check:** the container's `0.0.0.0` listener is checked too (trust boundary 2). Reaching the published port by IP address, as the default does, needs nothing. A DNS name, such as `vulnfeed.lan`, goes into `server.allowed_hosts` in the settings file; compose names no `VULNFEED_SERVER_ALLOWED_HOSTS`, so that variable does not reach the container (Q-009). An unlisted name gets 421 (`harden-serve-http` O1 c).
- **Credentials:** none in the file, since both containers read it.
- **Reloading:** `serve` reads the file at start, so a change needs `compose up -d --force-recreate vulnfeed`; `ingest` reads it on every run.

**Images** (`add-cve-module` D15). The root `Dockerfile` builds two images from one `golang:1.27.4-trixie` build stage, every base pinned by digest:
- **`serve`** (`localhost/vulnfeed:local`, the last stage and the default target): `distroless/static-debian13:nonroot`, with the binary, CA certificates and tzdata. It has no shell and no `git`.
- **`ingest`** (`localhost/vulnfeed-ingest:local`): `debian:trixie-slim`, adding `git=1:2.47.3-0+deb13u1` and `ca-certificates=20250419+deb13u1`. It runs as non-root UID 65532, with entry point `vulnfeed ingest`. It carries `git` because the upstream fetchers unpack each GHCR feed with `git restore` (CON-007). Its environment:
  - `XDG_CACHE_HOME=/tmp/cache`, because upstream's MITRE fetcher unpacks under `os.UserCacheDir()` and the user has no home directory;
  - `GIT_CONFIG_NOSYSTEM`, `GIT_CONFIG_GLOBAL=/dev/null` and `GIT_ATTR_NOSYSTEM`, so git ignores system and global configuration;
  - `GIT_CONFIG_COUNT`/`KEY`/`VALUE`, which force `core.fsmonitor=false` and `core.hooksPath=/dev/null` over the unpacked repository's own config (see "Security").
- **Licences** (both images; `harden-deployment-config` D7): `.dockerignore` admits `third_party/`, and both runtime stages copy it to `/usr/share/doc/vulnfeed/third_party`, so the four upstreams' `LICENSE` files are at `.../<project>/LICENSE` (CON-004). The `serve` image gains no shell and no `git`.

`make image` builds both. `deploy/e2e.sh` (compose project `vulnfeed-e2e`) checks the deployment end to end, 39 checks in all (38 when the host has no non-loopback address, which skips the address check), which passed on 2026-11-26 at `1fc6c36` and again on 2026-11-27 at `5be0e54`, with the serve role's limits in place, and a third time at `9b53fb0` with the Host check, which reported 38 checks, and a fourth time with the container settings of `harden-deployment-config` (task 7.4, recorded at `da13ce4`), which passed 38 checks because that host had no non-loopback address, and a fifth time on the rebased `harden-ingest-fetch` branch (recorded at `74addab`), with all 39 checks, its ingest image running the bounded transport with the git variables set by both `ENV` and `ingest`, and the Palo Alto GHCR artifact unpacked with `tarinsecurepath=0`:
- the image checks above, and loopback publishing;
- ingesting the Palo Alto feed from GHCR and reading it back through `getCve` and `getCvesBatch`;
- ingesting the CPE `vuls` feed (one JSON file from GitHub) and reading it back through `listCpeVendorProducts`, `listCpes` and `searchCpes` (`add-cpe-module` D14);
- ingesting `msrc` from live GitHub data. `/v1/sources` then shows `msrc` `ok` with a 40-character commit. `getMsrcVulnerability` and `getKbSupersedence` answer 200 for IDs taken from the loaded rows, and 404 for well-formed unknown IDs (`add-msrc-module` D14);
- ingesting OVAL `alpine/3.24` (two YAML files from secdb) and reading it back: `listOvalByPackage` answers a page of definitions and `listOvalByCve` definitions for a package and a CVE taken from the loaded rows, `listOvalAdvisories` an empty page (Alpine names no advisories), and `debian/11` is 404 because it is not configured. With a settings file listing alpine `3.99`, which secdb does not publish, `ingest oval --family alpine --release 3.99` exits 1 and `/v1/sources` shows it `unavailable` (TEST-011 against a real missing URL; `add-oval-module` D12);
- the settings file: with its own file, `/v1/sources` shows `serve` honours it, `ingest cve --feed cisco` exiting 2 shows `ingest` does, and `/healthz` on the published port shows the environment's listen address wins. A request to the published port with `Host: attacker.example` is 421, which shows the Host check runs under the container's `0.0.0.0` listener (`harden-serve-http` O1 c).

**Full real ingests** (`harden-ingest-fetch` task 4.3, an owner-approved scope addition, 2026-11-27; `deploy/tests/README.md`). `deploy/tests/` is this repository's third compose project, `vulnfeed-test`, beside `vulnfeed-local` and `vulnfeed-e2e`. It is TEST-019's route: whole real ingests, which show what only real upstream data shows.
- **Project:** `deploy/tests/compose.yaml` overrides `deploy/compose.yaml`, so every service setting, the container settings included, is the deployment's. It sets its own images, `localhost/vulnfeed:test` and `localhost/vulnfeed-ingest:test`, and publishes the API on `127.0.0.1:${VULNFEED_TEST_PORT:-18080}` only; its volume is `vulnfeed-test_pgdata`.
- **Script:** `deploy/tests/full-ingest.sh`, also `make full-ingest` (default `cve`, then `cpe`; `SOURCES=` for others), builds the two images, starts the stack with throwaway `test-only-` passwords, runs each ingest, samples the ingest container's cgroup `memory.peak`, its anonymous memory and `/tmp` every 5 s (`--interval`), prints each item's outcome, the schema sizes and `/v1/sources`, and removes the project, its volume and its images unless `--keep` (`--down` removes a kept stack). It refuses port 8080, a busy port and an existing `vulnfeed-test` project.
- **Network:** it reaches the real upstream hosts, as `ingest` does in production.
- **Hooks:** `bash-guard.sh` accepts `vulnfeed-test` as this repository's project, and `port-check.sh` checks its port before `compose up`.
- **First run** (2026-11-27, task 4.2): every default `cve` and `cpe` item loaded with `tarinsecurepath=0` and `zipinsecurepath=0`; the figures are in NFR-003 and TEST-019.

## Consistency, recovery, security and observability

- **Consistency:** per-feed replacement inside upstream transactions. The read caches are invalidated by `fetch_meta` changes. OVAL replaces per root: goval's `InsertOval` deletes and reinserts one root in one transaction and returns the commit's error (`db/rdb.go:409-520` at v0.15.3). That alone did not let a reader see a root either old or new, because each of our reads takes several statements under READ COMMITTED (review CR-012). Since `fix-oval-read-consistency` it does: a package page and a CVE lookup run all their statements in one read-only REPEATABLE READ transaction (`pages.go`, `snapshot`; D1, D2), and an advisory build is kept only under a stamp read both before and after it (D3). A SUSE release holds one root per service pack, so its load is several transactions, and a failure part way leaves the earlier service packs new and the rest old, with the item `unavailable` until the next successful load. OVAL's advisory cache drops one key when that root's load time changes (`add-oval-module` D3, D9). The stamp check suffices because each load gives its root a new `Timestamp` (`TestLoadStampsEachReload`) and loads of `oval` never overlap, so two equal readings bracket no commit of that root. A moved stamp keeps nothing and builds once more under the new one; a second move answers 503 and logs a WARN naming the release (`TestAdvisoriesDuringReload`, `TestAdvisoryStampCheck`). Before its first `InsertOval`, a load fails when one root holds a definition ID twice, so the release keeps its rows and `listOvalByPackage`'s cursor key stays unique within a root (D4; `TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`). After its last, it deletes the `components` rows a reload left behind (D6, O2 A; see "Narrow reads"). MSRC replaces both of its tables in one transaction of its own: `DELETE`, then `COPY` from the streaming decoders, which check each record as it streams. A reader sees the old rows until the commit (`TestLoadReadsDuringLoad`), and a failed check rolls everything back, a file that stores no record failing the load the same way (`guard-empty-loads` D10). A load whose resolved commit is already loaded changes nothing (`add-msrc-module` D6, O8), unless the code pin or schema version recorded with it differs, which reloads once (`fix-api-data-edge-cases` D5, O2). A panic in a load is recorded as the item's failure (`harden-ingest-runs` D3), but two upstream inserts do not roll back cleanly when one happens:
  - go-cpe's `deleteAndInsertCpes` commits from a deferred call whenever its named error is nil, which it still is during a panic (`db/rdb.go:296-304` at v0.10.0). A panic there can leave partial rows behind an `unavailable` status.
  - goval's `InsertOval` has no deferred rollback (`db/rdb.go:421` at v0.15.3). A panic there leaves its transaction open until the process exits, and it is rolled back then, never committed.
- **Empty loads:** a load that leaves its feed with no record fails, and the item is `unavailable` (`guard-empty-loads`; ADR-006, BR-004, NFR-006). Every go-cve `Insert*` and go-cpe's `InsertCpes` delete the feed's rows before they read the first record, so an empty input would commit an empty feed. A first load that yields nothing fails too, instead of recording `ok` with no data. The check runs as early as our code can see the fetch:
  - `cpe`: `fetchStep` fails a fetch with no CPE before `InsertCpes`, and the commit check fails an insert that stored none, or for `nvd` and `vuls` fewer than were fetched ("inserted X of Y CPEs"). The earlier rows stay in the first case and are gone in the second (D2, D3).
  - `cve`: for the iterator feeds (`vulncheck`, `euvd`, `cisco`, `paloalto`) `nonEmpty` peeks at the first record, and `fortinet`'s slice is checked, both before the insert, so upstream's transaction is never opened and the rows stay (D4). `nvd`, `mitre` and `jvn` download inside their insert transaction, which has deleted the rows by the time the download proves empty. After every load, `loadWith` therefore counts the feed's parent rows (`CountNvd` and the other `Count*`), and zero fails the item ("holds no records after the load"). The status is truthful and the rows are lost, as the owner decided (O2; D5).
  - `oval`: besides the check for no definitions, a release whose definitions name no affected package fails before any `InsertOval` ("no affected packages loaded"). The floor is per release, because Debian has definitions without packages (D7). The Ubuntu converter counts the criteria whose phrase it does not recognise and the build logs one `Failed to detect patch status.` warning per file, with the count and up to three examples. A phrase change that breaks the converter only in part still loads, with the count visible in the log (D8, O1).
  - `msrc`: a file that stores no record fails the load inside the transaction, which rolls back, so the rows and the recorded commit stay (D10, O3). A supersedence file whose entries all lack successors counts as empty.
  - **The cache stamp:** a check that fails after a commit still moves `fetch_meta.LastFetchedAt` (the CVE count at zero, a short CPE insert), so `serve`'s list caches rebuild instead of listing what is no longer stored. `/v1/sources` reads `meta.source_status`, so the status stays `unavailable`. A failed or empty fetch, an insert error and a lost commit leave the stamp alone, because the stored data is unchanged (D6). For `cpe` the stamp also holds `MAX(id)`, which moves at the insert's own commit, so a commit whose check or metadata write then fails still moves it (`fix-api-data-edge-cases` D4).
  - **go-cve's rollback (CR-030):** `InsertEuvd`, `InsertCisco`, `InsertPaloalto` and `InsertFortinet` return on a mid-stream error without `tx.Rollback()` (`db/rdb.go:916`, `:1428`, `:1523`, `:1185` at v0.16.2). Their earlier rows survive because that transaction never commits, and PostgreSQL rolls it back when `ingest` exits; `InsertVulncheck` does roll back. `TestLoadIteratorErrorKeepsRows` pins the outcome, and the peek keeps the empty-fetch path from opening that transaction at all (D4, D9).
  - Tests: `TestFetchStepEmptyFails`, `TestLoadEmptyFetchKeepsRows` (`cpe` and `cve`), `TestNonEmpty`, `TestLoadEmptyAfterInsertFails`, `TestPackagesFor`, `TestLoadNoPackagesFailsBeforeWrite`, `TestUbuntuConvertUnknownPhrase` and `TestLoadFailureKeepsRows` (`msrc`).
- **Recovery:** data is re-derivable from upstream, so recovery is a re-ingest. No backup is needed for the MVP; the user can `pg_dump` if they want one.
- **Security:**
  - Loopback bind by default (configurable, ADR-008) and a read-only `serve` role (recipe under "Database setup").
  - Fixed protections of `serve` (`harden-serve-http`; CR-007, CR-017, CR-018, CR-024, CR-047; NFR-005):
    - an idle keep-alive connection is closed after 120 s, a response stops 60 s after the request headers were read (the handler is not cancelled), and a header block over 64 KiB is refused with Go's plain-text 431 before routing;
    - every request's `Host` is checked on every listen address (trust boundary 2);
    - `searchCpes`, the one request that costs several CPU-seconds, runs at most 2 at a time ("Serve's connection bounds"), and a `listCpes` value over 255 characters is 422;
    - a shutdown ends within its 10 s budget or at the second signal.
  - The serve role's `CONNECTION LIMIT 50` keeps PostgreSQL's remaining connections for `ingest` and administrators, whatever load `serve` takes, and its `statement_timeout` of 60 s ends a runaway read (`bound-serve-database-access` D8; NFR-005).
  - Container settings (`harden-deployment-config` D1, D2; CR-039; NFR-005): the two vulnfeed services run with `no-new-privileges` and no capability, and `serve`'s root filesystem is read-only ("Local deployment"). The `postgres` service is the official image, unchanged.
  - The role script (D5; CR-040): both passwords come from the environment, never a command line, and the script's own statements stay out of the server log. It is safe to run again ("Database setup").
  - Database TLS (CR-057): the default DSNs leave `sslmode` unset, which pgx treats as `prefer`, so a database on another host should use `sslmode=verify-full` (`deploy/README.md`). Setting up TLS is out of scope (OOS-006).
  - `lastError`, which `/v1/sources` serves without authentication, names no database host, port, database or role in any form a connection string or connection error carries them. Log lines still name them (`harden-ingest-runs` D6, O1; NFR-005).
  - Upstream content is parsed defensively.
  - No secrets are needed: all feeds are public.
  - Licences are bundled. The `LICENSE` files of the four upstreams (none has a NOTICE file) are in `third_party/` and in both images under `/usr/share/doc/vulnfeed/third_party`, and each copied goval file carries an Apache-2.0 notice (`harden-deployment-config` D7; CON-004). The licences of the other Go modules the binary links, and a licence of this project's own, are not shipped.
  - The upstream fetchers run `git restore` on a `.git` directory unpacked from a GHCR artifact fetched by tag, never by digest. A tampered artifact could ship a `.git/config` that makes git run a command. The ingest image ignores system and global git configuration and forces `core.fsmonitor=false` and `core.hooksPath=/dev/null` over the repository's own config ("Local deployment"); an e2e check proves the override. **Accepted residual risk:** a filter driver whose name the artifact chooses cannot be disabled from the environment. It would run in the one-shot ingest container, as non-root, with the ingest role's credentials. The owner accepted this on 2026-11-25, and it is carried into phase 4's `review-security-pass` (`add-cve-module` D15, security note).
  - Only the ingest image carries `git` and a shell; the network-facing `serve` image has neither.
  - **Accepted exception:** Amazon Linux 2's extras catalog is fetched over plain HTTP (trust boundary 1). The owner kept AL2 in the defaults on 2026-11-26, and the exception is carried into phase 4's `review-security-pass` (`add-oval-module` D5, O6).
- **Observability:** JSON logs with source, feed, release, URL, duration, row counts and error; `/v1/sources`; `/healthz`; `/readyz`. A source's single unnamed item, such as `msrc`'s, is logged under the source's name. The upstreams log through log15's root logger, which every subcommand routes into the same JSON log: each line carries `logger: upstream`, the upstream key `err` becomes `error`, and log15 levels map onto the JSON log's levels (`add-ingest-framework` D6). A panic recovered from a load is logged on the item's ERROR line with a `stack` attribute. A source whose run stops gets its own ERROR line, `source run stopped; continuing with the next source`, naming the source and the error (`harden-ingest-runs` D2, D3). In `serve`:
  - an overloaded database is a WARN line, `the <source> database is overloaded; <SOURCE> requests answer 503`;
  - a request whose client went away is a DEBUG line, never ERROR;
  - a recovered CVE worker panic is an ERROR line, `a CVE read panicked`, with a `stack` attribute (`bound-serve-database-access` D6, D9);
  - a refused `Host` is one INFO line, `refused a request for an unlisted host`, with the host cut to 100 characters; nothing is logged at WARN, so a scan cannot flood the log (`harden-serve-http` D3);
  - a shutdown cut short is a WARN line, `shutdown ran out of time; closing the remaining connections` or `shutdown forced by a second signal; closing the remaining connections`; a search that waits out its slot is not logged (D2, D5).

## Links to diagram sources and ADRs

- `diagrams/container.mmd`: containers, modules and schemas.
- `diagrams/ingest-flow.mmd`: ingest with skip and flag.
- `diagrams/source-status.mmd`: source status states.
- `diagrams/roadmap.mmd`: phases and gates.
- `adr/ADR-001` to `adr/ADR-008`.
