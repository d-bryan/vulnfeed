# Domain Model: vulnerability-feed

Four sources, each in its own PostgreSQL schema, sit behind one public vocabulary of DTOs. Upstream GORM structs never leave their module.

## Bounded contexts and language

| Context | Entities/aggregates | Owner | Source of truth | Integrations |
|---|---|---|---|---|
| CVE (`cve` schema) | CveDetail with one record set per feed; advisory mappings | go-cve-dictionary v0.16.2 (Apache-2.0) | Upstream feeds: GHCR `vuls-data-raw-*` (NVD, VulnCheck, EUVD, Cisco, Palo Alto), GitHub archives (MITRE, Fortinet), JVN RSS | `db.DB` interface; fetchers |
| CPE (`cpe` schema) | Vendor/product pairs; CPE entries, current and deprecated | go-cpe-dictionary v0.10.0 (Apache-2.0) | NVD; vuls annotation file; JVN (off) | `db.DB` interface; fetchers |
| OVAL (`oval` schema) | Definitions by family and release; affected packages; advisories | goval-dictionary v0.15.3 (Apache-2.0) | Distro security feeds: Debian, Canonical, Alpine secdb, Red Hat, Oracle, Amazon, Fedora, SUSE | `db.DB` interface; fetchers; ported command glue, plus ported copies of goval's non-modular Fedora fetcher (spike S3 D1) and its Ubuntu converter (`add-oval-module` O8) |
| MSRC (`msrc` schema) | Vulnerabilities with products and KBs; KB supersedence | This service (own tables and migrations) | windows-vuln-feed `dist/*.json.gz` (MIT code; Microsoft's data) at the commit `sources.msrc.ref` resolves to, default `main` (`add-msrc-module` O1) | windows-vuln-feed `pkg/vulnerability/model` and `pkg/supercedence/model` for decoding; no driver |
| Source status (own schema `meta`, table `meta.source_status`; never `public`) | One status row per source, feed and release | This service | Ingest outcomes plus each schema's `fetch_meta` | `/v1/sources`, `/readyz` |

### Why separate schemas

All three dictionaries define `FetchMeta` (table `fetch_meta`). A schema per source, selected with `search_path` in each connection's DSN, avoids the collision without changing upstream migrations. This was assumption A-001; spike S1 validated it on 2026-11-24. (An earlier version also listed a `references` collision; at go-cve v0.16.2, only goval creates that table.)

## Public DTOs

Names are unique across the API, because Huma names schemas after the Go type. Fields are camelCase and documented. Each field list was settled when its mapper was written, OVAL's last (`add-oval-module` O3); later additions are additive (ADR-004). For the CVE DTOs (`add-cve-module` D8) the rows below summarise the shape. The exact fields are in `internal/source/cve/dto.go` (with their `doc` tags) and their JSON in `internal/source/cve/testdata/*.golden.json`. A list with no entries may be `null`; a field with no value is omitted.

| DTO | Shape | Notes |
|---|---|---|
| `CveDetail` | `cveId`; arrays `nvd`, `vulncheck`, `euvd`, `cisco`, `paloalto`, `mitre`, `fortinet`, `jvn` | Arrays empty for disabled feeds (BR-002); a CVE found only in disabled feeds is unknown (404). Each array holds its own feed's records, with nothing merged (BR-001) |
| `NvdRecord` | `cveId`, `descriptions[]`, `cvss2[]`, `cvss3[]`, `cvss40[]`, `cwes[]`, `cpes[]` (`NvdCpe`), `references[]`, `certs[]`, `publishedDate`, `lastModifiedDate` | Every NVD field upstream stores |
| `VulnCheckRecord` | As `NvdRecord`, with `cpes[]` as `CveCpe` | VulnCheck's NVD++ feed |
| `EuvdRecord` | `euvdId`, `enisaUuid`, `description`, `datePublished`, `dateUpdated`, `baseScore` with `baseScoreVersion` and `baseScoreVector`, `references[]`, `aliases[]`, `assigner`, `epss`, `exploitedSince` | Found by its aliases, which include the CVE ID |
| `CiscoRecord` | `advisoryId`, `cveId`, `title`, `summary`, `sir`, `bugIds[]`, `cweIds[]`, `affected[]` (`CveCpe`), `references[]`, `firstPublished`, `lastUpdated` | |
| `PaloaltoRecord` | `advisoryId`, `cveId`, `title`, `descriptions[]`, `affected[]`, `problemTypes[]` (CWE IDs), `impacts[]` (CAPEC IDs), `cvss3[]`, `cvss40[]`, `workarounds[]`, `solutions[]`, `exploits[]`, `configurations[]`, `references[]`, `datePublic` | |
| `FortinetRecord` | `advisoryId`, `cveId`, `title`, `summary`, `descriptions`, `cvss3` (object), `cwes[]`, `cpes[]`, `references[]`, `publishedDate`, `lastModifiedDate`, `advisoryUrl` | `cvss3` is omitted when the advisory has none |
| `JvnRecord` | `cveId`, `jvnId`, `title`, `summary`, `jvnLink`, `cvss2` and `cvss3` (objects), `cpes[]`, `references[]`, `certs[]`, `publishedDate`, `lastModifiedDate` | JVN iPedia; the feed is off by default |
| `MitreRecord` | `cveId`, `assignerOrgId`, `assignerShortName`, `state`, `datePublished`, `dateUpdated`, `dateReserved`, `dateRejected`, `containers[]` (`MitreContainer`) | The core of the CVE JSON 5 record (`add-cve-module` D8, option ii). Left out: supporting media, impacts, workarounds, solutions, exploits, configurations, timeline, credits, tags, taxonomy mappings, metric scenarios and the untyped `other` metric. They can be added later without breaking SDKs |
| `MitreContainer` | `containerType` (CNA or ADP), `providerMetadata` (`MitreProviderMetadata`: `orgId`, `shortName`, `dateUpdated`), `title`, `descriptions[]`, `affected[]` (`MitreProduct`), `problemTypes[]` (`MitreProblemType`), `metrics[]` (`MitreMetric`), `references[]`, `datePublic` | The CNA container and each ADP container, such as CISA's |
| `MitreProduct`, `MitreProductVersion` | `vendor`, `product`, `defaultStatus`, `cpes[]`, `versions[]`; a version has `status`, `versionType`, `version`, `lessThan`, `lessThanOrEqual` | |
| `MitreProblemType`, `MitreProblemTypeDescription` | `descriptions[]`, each with `type`, `lang`, `description`, `cweId`, `references[]` | |
| `MitreMetric`, `MitreSsvc`, `MitreKev` | `format`, `cvssV2`, `cvssV30`, `cvssV31`, `cvssV40`, `ssvc` (`role`, `version`, `timestamp`, `exploitation`, `automatable`, `technicalImpact`), `kev` (`dateAdded`, `reference`) | |
| `CveCvss2`, `CveCvss3`, `CveCvss40` | The CVSS vector, its components, base score and severity, plus `source` and `type` where the feed names them. v2 also carries NVD's and VulnCheck's exploitability, impact and privilege flags; v4.0 the threat and environmental scores | Shared by every feed that gives an assessment |
| `CveCpe`, `NvdCpe` | `uri` (2.2), `formattedString` (2.3), `wellFormedName`, the WFN parts, and the version range (`versionStart…`, `versionEnd…`); `NvdCpe` adds `envCpes[]` | `envCpes` are the not-vulnerable CPEs of the same NVD configuration |
| `CveReference`, `CveCert`, `CveDescription`, `CveCwe` | `link`, `source`, `tags`, `name`; `title`, `link`; `lang`, `value`; `source`, `type`, `cweId` | Shared by the feeds that have them |
| `CveBatchRequest`, `CveBatch` | `cveIds[]` (1 to 50, each `CVE-<year>-<4 or more digits>`); `cves[]` (`CveDetail`) | Body of `POST /v1/cves/batch` and its response: first-given order, unknown IDs left out, repeats once (FR-002) |
| `CpeVendorProduct` | `vendor`, `product` | One item of `listCpeVendorProducts`. The values are the WFN values upstream stores, special characters escaped with a backslash (`multi\-tool`), and `listCpes` matches them exactly (`add-cpe-module` D10). A path value is at most 255 characters, and one with a NUL byte or invalid UTF-8 matches nothing (`harden-serve-http` D4) |
| `CpeEntry` | `uri` (2.2), `formattedString` (2.3), `deprecated` | One item of `listCpes`. go-cpe stores both forms on every row, as `CpeURI` and `CpeFS`, whichever form the feed gave (spike S4), and both are exposed, with the names `CveCpe` uses (`add-cpe-module` O2). `uri` is the form `listCveIds` and `listCvesByCpe` take. A CPE that one feed marks deprecated and another lists as current appears once with each flag |
| `CpeMatch` | `title`, `score`, `uri`, `formattedString`, `deprecated` | One CPE of a title that matched a search. `score` is the Jaro similarity of `title` to the query, above 0 and at most 1 (`add-cpe-module` D8, O3) |
| `CpeSearchResult` | `matches[]` (`CpeMatch`) | Response of `searchCpes`: at most `limit` items (1 to 50, default 50), each title's CPEs together, ordered by score descending, then title, then `uri`. The query `title` is 1 to 128 characters (`add-cpe-module` O7) |
| `OvalDefinition` | `definitionId`, `title`, `description`, `advisory` (`OvalAdvisory`), `debian` (`OvalDebian`), `affectedPackages[]` (`OvalPackage`), `references[]` (`OvalReference`) | Every field goval stores, with values as the feed states them, nothing merged across releases or sources (`add-oval-module` O3, D10; BR-001). `debian` is present for Debian definitions only. Row IDs and the root's family, release and load time are left out: the path gives the first two. The nested lists (`affectedPackages`, `references`, and in `advisory` the `cves`, `bugzillas`, `affectedResolutions` with their `components`, and `affectedCpes`) come in no fixed order, in goval's reads and ours alike (`fix-oval-read-consistency` apply notes) |
| `OvalAdvisory` | `severity`, `cves[]` (`OvalCve`), `bugzillas[]` (`OvalBugzilla`), `affectedResolutions[]` (`OvalResolution`), `affectedCpes[]` (strings), `affectedRepository`, `issued`, `updated` | `issued` and `updated` are RFC 3339, omitted when unknown: goval's zero time, or the `1000-01-01` placeholder its SUSE converter writes |
| `OvalCve` | `cveId`, `cvss2`, `cvss3`, `cwe`, `impact`, `href`, `public` | Strings, as published |
| `OvalBugzilla`, `OvalResolution` | `bugzillaId`, `url`, `title`; `state`, `components[]` (strings) | |
| `OvalPackage` | `name`, `version`, `arch`, `notFixedYet`, `modularityLabel` | `version` is the fixed version where there is one. For Ubuntu, a package Canonical's feed says "might be affected and may need fixing" is `notFixedYet` with no version, which includes packages Canonical still triages (`add-oval-module` O8) |
| `OvalReference`, `OvalDebian` | `source`, `refId`, `refUrl`; `dsa`, `moreInfo`, `date` | `date` is RFC 3339, omitted when unknown |
| `OvalDefinitions` | `definitions[]` (`OvalDefinition`) | Response of `listOvalByCve`, an object so fields can be added later (ADR-004); `definitions` each once, by `definitionId` |
| `OvalAdvisoryCves` | `advisoryId`, `cveIds[]` | One item per advisory of `listOvalAdvisories`, by `advisoryId` (byte order); `cveIds` each once, sorted numerically. Not the CVE module's `AdvisoryCves`: modules share no types |
| `AdvisoryCves` | `advisoryId`, `cveIds[]` | One item per advisory of `listCveAdvisories`, ordered by `advisoryId` (byte order); `cveIds` sorted numerically, each once (`add-cursor-pagination`). CVE IDs only: an advisory's own ID is dropped, and an advisory with no CVE is not listed (`fix-api-data-edge-cases` D2, O1) |
| `MsrcVulnerability` | `cveId`, `title`, `description`, `faqs[]`, `tag`, `cna`, `exploitStatus`, `mitigation`, `workaround`, `products[]` (`MsrcProduct`), `url`, `acknowledgments[]` (`MsrcAcknowledgment`), `revisions[]` (`MsrcRevision`) | Every field windows-vuln-feed's `Vulnerability` stores, with values as published (`add-msrc-module` D10). Scores and dates are strings, and dates come in two forms, with and without a trailing `Z`. Text may hold HTML, which clients must not render unsanitized. Exact fields are in `internal/source/msrc/dto.go`; JSON in `internal/source/msrc/testdata/*.golden.json` |
| `MsrcProduct` | `productId`, `name`, `impact`, `severity`, `scoreSet` (`MsrcScoreSet`), `kbs[]` (`MsrcKb`) | `scoreSet` is omitted when the product has none |
| `MsrcScoreSet` | `baseScore`, `temporalScore`, `vector` | Strings, such as `"9.8"` |
| `MsrcKb` | `article`, `restartRequired`, `subType`, `fixedBuild`, `articleUrl`, `downloadUrl` | `article` is usually a KB number, but may be a label such as `Release Notes` |
| `MsrcAcknowledgment`, `MsrcRevision` | `name`, `url`; `number`, `date`, `description` | |
| `KbSupersedence` | `kbId`, `supersededBy` (`KbSupersededBy`: `kbIds[]`) | From windows-vuln-feed `Supercedence`; upstream's spelling stays internal. `kbIds` is every KB that supersedes `kbId`, directly or through others, in ascending numeric order, each once, and never `kbId` itself: upstream stores the list in byte order and, where its graph has a cycle, with `kbId` in it, so the mapper sorts and filters at read time (`fix-api-data-edge-cases` D6, O3). Upstream's `UpdateID`, `Product` and `UpdateIDs` are left out because its build never writes them; adding them later is additive (`add-msrc-module` O3) |
| `HealthStatus` | `status` (always `ok`) | Body of `GET /healthz` |
| `SourceStatus` | `source`, `feed`, `release`, `enabled`, `status`, `lastSuccessAt`, `lastAttemptAt`, `lastError`, `upstreamVersion` | Body item of `GET /v1/sources`. An OVAL family is reported in `feed`; `feed` and `release` are absent where they do not apply. `status` is derived when read. `upstreamVersion` is the data commit for `msrc` and the upstream library version for the other sources (`add-msrc-module` O6). It is recorded on success and kept when a load fails, for every source, and is absent before the first success (`harden-ingest-runs` O2). `lastError` names no database host, port, database or role (`harden-ingest-runs` O1) |
| `Page[T]` | `items[]`, `nextCursor` | Named `Page<T>` in the spec, for example `PageString`, `PageCveDetail`, `PageAdvisoryCves`, `PageOvalDefinition` and `PageOvalAdvisoryCves` (spike S2). `items` is required but may be `null` (arrays stay nullable, ADR-004); `nextCursor` is absent on the last page |
| Errors | RFC 9457 problem+json | Huma's built-in error model, kept under its own names `ErrorModel` and `ErrorDetail` (owner decision, `add-service-foundation` D2) |

## Commands, events, invariants

| Command | Input | Event/outcome | Transaction boundary | Failure behavior |
|---|---|---|---|---|
| `ingest cve [--feed X]` | Config, feed list | Feed rows replaced; status updated; `fetch_meta` updated | Per feed, as upstream inserts it (each feed: one delete-then-insert transaction). NVD, MITRE and JVN download inside that transaction; the other feeds download first (go-cve-dictionary v0.16.2 `db/rdb.go`) | Feed skipped, old rows kept, status `unavailable`; run continues. A fetch that yields nothing fails before the insert for `vulncheck`, `euvd`, `cisco`, `paloalto` and `fortinet`, so their rows stay. For `nvd`, `mitre` and `jvn`, an empty download commits an empty feed inside upstream's insert; the post-load count fails the item, so the status is `unavailable` and the rows are lost (`guard-empty-loads` D4, D5, O2) |
| `ingest cpe [--feed X]` | Config | CPE rows replaced; status updated | Per upstream insert | Same as above. A fetch with no CPE fails before `InsertCpes`, so the rows stay. An insert that stores none, or for `nvd` and `vuls` fewer than were fetched, fails with "inserted X of Y CPEs" (`guard-empty-loads` D2, D3) |
| `ingest oval [--family F] [--release R]` | Release matrix | Definitions for that family and release replaced; status updated | Per root, as goval's `InsertOval` replaces it: one transaction with its commit checked. A SUSE release holds one root per service pack, so it is several (`add-oval-module` D3) | Same as above, per release. A load that stores no definition for its release fails before anything is written (`add-oval-module` D6); so does a load whose definitions name no affected package, checked per release (`guard-empty-loads` D7); so does a root that holds one definition ID twice (`fix-oval-read-consistency` D4). A SUSE release that fails part way keeps the service packs it already replaced and the earlier rows of the rest |
| `ingest msrc` | `sources.msrc.ref` resolved once to a commit; both files fetched at it | `msrc` tables replaced and the commit recorded; when the commit is already loaded, success is recorded with nothing downloaded or changed (`add-msrc-module` O8), provided the code pin and schema version recorded with it are the binary's; otherwise it reloads (`fix-api-data-edge-cases` D5, O2) | One transaction: `DELETE`, then `COPY` with each record checked as it streams (`add-msrc-module` D6) | Same as above; the whole feed is the one item; a file that stores no record fails the load and the transaction rolls back (`guard-empty-loads` D10) |
| `ingest all` | Config | Every known source ingested in a fixed order, each as its own run; the database prepared once | Per source, as above | A failed, busy or stopped source does not stop the others, nor does one with no configured item. A stopped source is one whose run ends with its own error: it cannot connect, cannot take its lock, or loses its connection. It counts like a failed item. Exit 3 for partial success, 1 when nothing loaded (`harden-ingest-runs` D1, D2) |
| `serve` request | HTTP | Read-only query | Read transaction | 404 problem+json for unknown or unconfigured items; 503 when the source's database cannot be reached or is overloaded (SQLSTATE class 53, or a statement cancelled at the serve role's `statement_timeout`), and from `/readyz` when the DB does not answer (and, from phase 4, when a schema version is wrong); 499 when the client went away, logged at DEBUG (`bound-serve-database-access` D6, O3, O4); 421 problem+json for a `Host` that is not accepted, before routing (`harden-serve-http` D3); 503 with `Retry-After: 1` from `searchCpes` when both search slots stay busy for 2 s (D5) |
| `spec` | none | Two OpenAPI files written | none | Non-zero exit on write error |

Invariant: an ingest never deletes data for a source, feed or release it failed to fetch (BR-004). The one exception is `nvd`, `mitre` and `jvn`, which download inside upstream's transaction: an empty download there replaces the feed's rows with nothing and is flagged `unavailable` (`guard-empty-loads` O2).

## State transitions and forbidden transitions

Source status lifecycle (diagram: `diagrams/source-status.mmd`):

| From | To | Trigger |
|---|---|---|
| (none) | `disabled` | Config turns the item off |
| (none) | `never-loaded` | Item enabled, never ingested, including before any ingest has created the status table, when `/v1/sources` still answers 200 (`fix-api-data-edge-cases` D3) |
| `never-loaded`, `unavailable`, `stale`, `ok` | `ok` | Ingest succeeds |
| `ok` | `stale` | Data age (since the last successful load) passes `stale_after`. A trigger on an upstream file timestamp that stops moving is not built (Q-008) |
| `never-loaded`, `ok`, `stale` | `unavailable` | Fetch or parse fails |
| any | `disabled` | Config turns the item off (data kept) |

Forbidden: `unavailable` to `never-loaded` (history is not erased), and any transition that deletes rows.
