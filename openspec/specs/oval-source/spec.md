# oval-source Specification

## Purpose

Defines the OVAL source: which family and release items it loads and how, how `serve` reads them without writing, and how the three OVAL operations answer, including for unconfigured releases, before the first load and while the database is away.

## Requirements

### Requirement: OVAL release items
The source `oval` SHALL have one item per configured family and release, in a fixed order: families in the order debian, ubuntu, alpine, redhat, oracle, amazon, fedora, suse-enterprise-server, opensuse-leap, and within a family the releases in their configured order. Every item is enabled; a family with no configured release has no items. (FR-007, FR-010, CON-005)

#### Scenario: Default run
- **GIVEN** the default configuration
- **WHEN** the user runs `vulnfeed ingest oval`
- **THEN** the run loads 18 items, starting with `debian/13`, `debian/12`, `ubuntu/24.04`, and ending with `opensuse-leap/16.0`, `opensuse-leap/15.6`

#### Scenario: One family
- **WHEN** the user runs `vulnfeed ingest oval --family alpine`
- **THEN** only `alpine/3.24` and `alpine/3.23` load

#### Scenario: One release
- **WHEN** the user runs `vulnfeed ingest oval --family redhat --release 9`
- **THEN** only `redhat/9` loads

#### Scenario: Listed in source status
- **WHEN** a client calls `GET /v1/sources` (`listSources`)
- **THEN** the list holds one entry per configured release with source `oval`, the family as `feed` and the release as `release`, in the fixed order, after the `cpe` entries and before `msrc`

### Requirement: An OVAL release load replaces that release's definitions
Loading an OVAL release SHALL replace that release's definitions with the upstream feed's current content and leave every other release unchanged. A release that fails to fetch or load SHALL keep its earlier definitions and be recorded `unavailable`, and the run SHALL continue with the next release. A SUSE release's service packs are each replaced on their own. A successful load SHALL leave no stored row whose parent row is gone. (FR-010, ADR-006, BR-004, NFR-006)

#### Scenario: Reload
- **GIVEN** `alpine/3.24` was loaded before
- **WHEN** `vulnfeed ingest oval --family alpine --release 3.24` succeeds
- **THEN** the `alpine/3.24` definitions match the feed's current content
- **AND** the `alpine/3.23` definitions are unchanged

#### Scenario: Missing URL
- **GIVEN** a loaded release whose feed URL now answers 404
- **WHEN** the user runs `vulnfeed ingest oval`
- **THEN** that release's definitions are unchanged and its status is `unavailable` with the error
- **AND** the other releases load
- **AND** the process exits with code 3 (TEST-011, OVAL case; phase 2 gate)

#### Scenario: Insert fails part way
- **GIVEN** a loaded `debian/12`
- **WHEN** a reload of it fails after some of its new definitions were written
- **THEN** its definitions are those of the earlier load
- **AND** its status is `unavailable` with the error

#### Scenario: SUSE service pack fails part way
- **GIVEN** a loaded `suse-enterprise-server/15`
- **WHEN** a reload stores service packs 15 to 15.3 and then fails on 15.4
- **THEN** 15 to 15.3 hold the new definitions and 15.4 to 15.7 the earlier ones
- **AND** the item's status is `unavailable` with the error

#### Scenario: Reload leaves no orphan rows
- **GIVEN** a loaded `redhat/9` whose definitions carry resolutions with components
- **WHEN** `vulnfeed ingest oval --family redhat --release 9` succeeds again
- **THEN** no stored row of the oval schema points at a parent row that is gone, components included (CR-014)
- **AND** every `listOvalByPackage` and `listOvalByCve` answer for `redhat/9` holds the same definitions, with the same components, as before the reload

### Requirement: An OVAL load that stores nothing fails
A release load that would store no definition for its configured release, or definitions that name no affected package, SHALL fail before any write with an error naming the family and release, and SHALL keep that release's earlier definitions. This is new behaviour: upstream skips an unknown Debian, Ubuntu, Oracle or Amazon release without error, and builds Ubuntu definitions without packages from phrases it does not know. (BR-004, ADR-006)

#### Scenario: Release the feed does not hold
- **GIVEN** `sources.oval.oracle` lists `8.9`, which the Oracle feed does not split out
- **WHEN** the user runs `vulnfeed ingest oval --family oracle --release 8.9`
- **THEN** the item is recorded `unavailable` with an error saying no definitions were loaded for `oracle` `8.9`
- **AND** the process exits with code 1

#### Scenario: Definitions without packages
- **GIVEN** a loaded `ubuntu/24.04`
- **WHEN** a reload's feed phrases every package status in a way the converter does not recognise
- **THEN** the item is recorded `unavailable` with an error saying no affected packages were loaded for `ubuntu` `24.04`
- **AND** the `ubuntu/24.04` definitions are those of the earlier load (TEST-011, OVAL case)

#### Scenario: Some definitions without packages
- **GIVEN** a `debian/12` feed in which one definition names no package and the others do
- **WHEN** the release loads
- **THEN** the load succeeds and stores every definition

### Requirement: Fedora releases load without the Modular repository
A Fedora release load SHALL read the release's `Everything` updates repository for x86_64 and aarch64, and SHALL NOT require Fedora's retired `Modular` repository. (FR-007, CON-005, spike S3, owner decision S3 D1)

#### Scenario: Current Fedora release
- **GIVEN** the Fedora mirror publishes `updates/45/Everything` and no `updates/45/Modular`
- **WHEN** the user runs `vulnfeed ingest oval --family fedora --release 45`
- **THEN** the load succeeds with the release's security advisories as definitions (TEST-003, Fedora half; TEST-009)

### Requirement: Ubuntu releases load the packages Canonical's feed names
An Ubuntu release load SHALL give each definition the packages its criteria name in the phrasing of Canonical's current OVAL feeds as well as in the older phrasing: a package that "is affected and has been fixed" with its fixed version, and a package that "might be affected and may need fixing" as not fixed yet. Advisory dates in RFC 3339 form SHALL be kept. This is new behaviour: upstream as pinned recognises only the older phrasing. (FR-007, CON-005, owner decision O8)

#### Scenario: Fixed package
- **GIVEN** an Ubuntu 24.04 definition whose criterion says `libxml-parser-perl` "is affected and has been fixed" with fixed version `2.47-1ubuntu0.24.04.1`
- **WHEN** the release loads
- **THEN** the definition affects `libxml-parser-perl` version `2.47-1ubuntu0.24.04.1`, not marked not fixed yet

#### Scenario: Package that might be affected
- **GIVEN** an Ubuntu 24.04 definition whose criterion says `gcc-mingw-w64` "might be affected and may need fixing"
- **WHEN** the release loads
- **THEN** the definition affects `gcc-mingw-w64` with no version, marked not fixed yet

#### Scenario: Older phrasing
- **GIVEN** an Ubuntu definition whose criterion says a package "was vulnerable but has been fixed"
- **WHEN** the release loads
- **THEN** the package is converted as upstream converts it

### Requirement: OVAL loads record the upstream version
Each successful OVAL release load SHALL record the pinned goval-dictionary version both in the item's status and in the upstream's own fetch metadata in the `oval` schema. (S1 decision D2, FR-011)

#### Scenario: Version recorded
- **WHEN** an OVAL release load succeeds
- **THEN** `GET /v1/sources` shows the item's `upstreamVersion` as the pinned goval-dictionary version
- **AND** the upstream fetch metadata in the `oval` schema records the same version as its revision

### Requirement: Serve reads OVAL data without writing
`serve` SHALL read OVAL data through the read-only connection and SHALL neither create, migrate nor change anything in the `oval` schema, whatever state that schema is in. (NFR-005, A-004, ADR-001)

#### Scenario: Reads succeed read-only
- **GIVEN** a loaded `oval` schema and `serve` connected as the read-only role
- **WHEN** a client calls each of the three OVAL operations
- **THEN** each response is 200
- **AND** no write, DDL or migration is attempted (TEST-004, TEST-021)

#### Scenario: Empty schema
- **GIVEN** the `oval` schema exists but no OVAL release has ever loaded
- **WHEN** `serve` starts
- **THEN** it starts normally and creates no table

### Requirement: Only configured releases are served
The three OVAL operations SHALL answer 404 problem+json for a family that is not a known OVAL family or a release that is not configured for it, without reading, even when rows from an earlier configuration remain. A SUSE family's configured release with no dot also serves its service-pack releases, its value followed by a dot and a number. (BR-003, FR-007)

#### Scenario: Unconfigured release
- **GIVEN** the default configuration
- **WHEN** a client calls `GET /v1/oval/debian/11/packages/openssl`
- **THEN** the response is 404 problem+json

#### Scenario: Unknown family
- **WHEN** a client calls `GET /v1/oval/gentoo/1/advisories`
- **THEN** the response is 404 problem+json

#### Scenario: Release removed from configuration
- **GIVEN** `ubuntu/22.04` was loaded and is then removed from `sources.oval.ubuntu`
- **WHEN** `serve` restarts and a client calls `GET /v1/oval/ubuntu/22.04/cves/CVE-2024-6387`
- **THEN** the response is 404 problem+json

#### Scenario: SUSE service pack
- **GIVEN** `sources.oval.suse.suse-enterprise-server` lists `15` and `15` was loaded
- **WHEN** a client calls `GET /v1/oval/suse-enterprise-server/15.7/packages/openssl-3`
- **THEN** the response is 200 with the definitions the SLES 15 feed holds for service pack 7

#### Scenario: Contract does not depend on configuration
- **GIVEN** two configurations with different `sources.oval` release lists
- **WHEN** `vulnfeed spec` runs under each
- **THEN** both spec files are byte-identical (TEST-014, OVAL case)

### Requirement: OVAL definitions by package
`GET /v1/oval/{family}/{release}/packages/{name}` (`listOvalByPackage`, tag `oval`) SHALL page, at most 25 at a time, every definition of that release with an affected package named exactly `name`, each once, ordered by `definitionId` in byte order. `arch` narrows the answer to packages of that architecture for the families whose feeds give one: amazon, oracle and fedora. Walking every page SHALL give the definitions upstream's own lookup gives. (FR-007, ADR-005, owner decision O9)

#### Scenario: Known package
- **GIVEN** a loaded `alpine/3.24` with definitions affecting `openssl`
- **WHEN** a client calls `GET /v1/oval/alpine/3.24/packages/openssl`
- **THEN** the response is 200 with a page of those definitions in `definitionId` order, each listed once

#### Scenario: Many definitions
- **GIVEN** a loaded release with more than 25 definitions affecting a package
- **WHEN** a client calls `listOvalByPackage` for it
- **THEN** the response holds 25 definitions and a `nextCursor`

#### Scenario: Cursor walk
- **WHEN** a client walks `listOvalByPackage` at `limit=1` and at the default
- **THEN** every matching definition is returned exactly once, in order, as the unpaged upstream lookup returns them (TEST-012, OVAL case)

#### Scenario: Limit too large
- **WHEN** a client calls `listOvalByPackage` with `limit=26`
- **THEN** the response is 422 problem+json

#### Scenario: Arch filter
- **GIVEN** a loaded `amazon/2023` whose definitions for `kernel` list x86_64 and aarch64 packages
- **WHEN** a client calls `GET /v1/oval/amazon/2023/packages/kernel?arch=aarch64`
- **THEN** each definition's `affectedPackages` hold only aarch64 packages

#### Scenario: Unknown package
- **WHEN** a client asks a loaded, configured release for a package no definition affects
- **THEN** the response is 200 with an empty page

### Requirement: OVAL definitions by CVE
`GET /v1/oval/{family}/{release}/cves/{cveId}` (`listOvalByCve`, tag `oval`) SHALL return an `OvalDefinitions` object whose `definitions` hold every definition of that release whose advisory names the CVE, each once, ordered by `definitionId`. It is not paged; `arch` narrows packages as for `listOvalByPackage`. `cveId` SHALL match `^CVE-\d{4}-\d{4,}$`, else 422 before a read. The answer SHALL hold the definitions upstream's own lookup gives for that release, CVE and arch. (FR-007)

#### Scenario: Known CVE
- **GIVEN** a loaded `redhat/9` with a definition naming `CVE-2024-6387`
- **WHEN** a client calls `GET /v1/oval/redhat/9/cves/CVE-2024-6387`
- **THEN** the response is 200 with that definition, whose advisory lists `CVE-2024-6387`

#### Scenario: Malformed CVE ID
- **WHEN** a client calls `GET /v1/oval/redhat/9/cves/cve-2024-6387`
- **THEN** the response is 422 problem+json

#### Scenario: Unknown CVE
- **WHEN** a client asks a loaded, configured release for a CVE no definition names
- **THEN** the response is 200 with an empty `definitions` list

#### Scenario: Same as upstream
- **GIVEN** fixture loads of a release of every family
- **WHEN** `listOvalByCve` is called for every CVE each root names, with no arch and with each arch the root's packages carry
- **THEN** each answer equals upstream's own lookup for the same release, CVE and arch, deduplicated and ordered by `definitionId`

### Requirement: OVAL definition fields
Each `OvalDefinition` SHALL carry the definition's `definitionId`, `title`, `description`, an `advisory` (severity, CVEs with their scores, bugzillas, affected CPEs, resolutions, affected repository, issued and updated dates), `affectedPackages` (name, version, arch, `notFixedYet`, modularity label), `references` (`OvalReference`: source, ID, URL), and, for Debian, its DSA record. Values are as the feed states them; nothing is merged across releases or sources. (FR-007, ADR-003, BR-001)

#### Scenario: Golden output
- **WHEN** the mapper converts fixture definitions of every family
- **THEN** the JSON equals the committed golden files (TEST-008)

#### Scenario: Debian record
- **GIVEN** a Debian definition with a DSA
- **WHEN** a client receives it
- **THEN** it carries `debian` with the DSA, and definitions of other families carry no `debian`

### Requirement: List OVAL advisories
`GET /v1/oval/{family}/{release}/advisories` (`listOvalAdvisories`, tag `oval`) SHALL page, at most 25 at a time, the release's advisories, each an `OvalAdvisoryCves` with `advisoryId` and `cveIds` (each once, in numeric order), sorted by `advisoryId` in byte order. A family whose feed names no advisories (alpine) SHALL answer an empty page. (FR-008, ADR-005)

#### Scenario: First page
- **GIVEN** a loaded `debian/12` with more than 25 DSAs
- **WHEN** a client calls `GET /v1/oval/debian/12/advisories`
- **THEN** the response is 200 with 25 items in `advisoryId` order and a `nextCursor`

#### Scenario: Cursor walk
- **WHEN** a client walks `listOvalAdvisories` for a loaded release at `limit=1` and at the default
- **THEN** every advisory is returned exactly once, in order (TEST-012, OVAL case)

#### Scenario: Limit too large
- **WHEN** a client calls `listOvalAdvisories` with `limit=26`
- **THEN** the response is 422 problem+json

#### Scenario: Alpine
- **WHEN** a client calls `GET /v1/oval/alpine/3.24/advisories`
- **THEN** the response is 200 with an empty page

#### Scenario: Cache follows a reload
- **GIVEN** a client has read a release's advisories
- **WHEN** that release is reloaded with different advisories
- **THEN** the next request answers from the new load

### Requirement: OVAL answers before the first load and while the database is away
For a configured release, the OVAL operations SHALL answer empty results, never 5xx, before that release or the `oval` schema has ever been loaded. While PostgreSQL cannot be reached they SHALL answer 503 problem+json naming no host, role or password, and answer normally once it is back, without a restart. Any other read error SHALL be a 500 that hides its cause. (NFR-006, ADR-006)

#### Scenario: Never loaded
- **GIVEN** the default configuration and an `oval` schema no ingest has migrated
- **WHEN** a client calls `GET /v1/oval/debian/13/packages/openssl`, `GET /v1/oval/debian/13/cves/CVE-2024-6387` and `GET /v1/oval/debian/13/advisories`
- **THEN** all three responses are 200: an empty page, an empty `definitions` list and an empty page

#### Scenario: Database unreachable
- **GIVEN** `serve` is running and PostgreSQL stops
- **WHEN** a client calls any OVAL operation
- **THEN** the response is 503 problem+json that names no host, role or password
- **AND** after PostgreSQL is back, the same call answers normally

### Requirement: OVAL operations answer 503 while the database is overloaded
While PostgreSQL refuses work for lack of resources (SQLSTATE class 53, such as "too many connections") or cancels a statement at the serve role's statement timeout, `listOvalByPackage`, `listOvalByCve` and `listOvalAdvisories` SHALL answer 503 problem+json naming no host, role or password, as they do while it cannot be reached, never 500. This is new behaviour. (NFR-005, NFR-007)

#### Scenario: Too many connections
- **GIVEN** `serve` is running and PostgreSQL refuses the serve role's new connections with SQLSTATE 53300
- **WHEN** a client calls `GET /v1/oval/debian/13/cves/CVE-2024-6387` (`listOvalByCve`) and the read needs a new connection
- **THEN** the response is 503 problem+json
- **AND** its body contains no host name, role name or password

#### Scenario: Statement timeout
- **GIVEN** an OVAL read runs longer than the serve role's `statement_timeout` and the client is still waiting
- **WHEN** PostgreSQL cancels the statement (SQLSTATE 57014)
- **THEN** the response is 503 problem+json naming no host, role or password

### Requirement: A cancelled OVAL request is not a read failure
When a client goes away before its OVAL read finishes, `serve` SHALL NOT log the read as failed at ERROR and SHALL NOT report the database as unreachable; it SHALL log the cancellation at DEBUG only. A context deadline SHALL never count as an unreachable database. This is new behaviour. (NFR-007)

#### Scenario: Client disconnects
- **GIVEN** a `GET /v1/oval/debian/13/packages/openssl` (`listOvalByPackage`) request is waiting on a database read
- **WHEN** the client closes the connection
- **THEN** `serve` writes no ERROR log line for that request
- **AND** no log line says the oval database cannot be reached

### Requirement: OVAL reads hold a bounded number of connections
`serve` SHALL hold at most 12 PostgreSQL connections for the `oval` source at once: at most 8 concurrent reads through the upstream driver and at most 4 for its own reads (the Debian advisories and the package pages). A request that finds every slot busy SHALL wait for one until its client goes away, rather than fail. This is new behaviour. (NFR-005, ADR-001)

#### Scenario: Many concurrent requests
- **GIVEN** a loaded `oval` release `debian/13`
- **WHEN** 40 clients call `GET /v1/oval/debian/13/cves/CVE-2024-6387` at the same time
- **THEN** every response is 200
- **AND** the serve role never holds more than 12 connections for the `oval` source

### Requirement: Unrecognised Ubuntu phrases are counted
An Ubuntu criterion whose phrase matches neither Canonical's current nor its older phrasing SHALL give no package. A release load SHALL log one warning per feed file giving the number of such criteria and at most three example phrases, instead of one warning per criterion. This is new behaviour. (FR-007, NFR-006)

#### Scenario: Unknown phrase
- **GIVEN** an Ubuntu 24.04 feed file in which two criteria use a phrase the converter does not recognise and the others use known phrases
- **WHEN** the release loads
- **THEN** those two criteria give no package and the others give their packages
- **AND** the log holds one warning for the file with a count of 2 and the unknown phrase as an example (TEST-009)

### Requirement: OVAL reads see each root from one load
Each OVAL operation SHALL answer from one load of every root it reads: a reload that commits while a request is being answered is either wholly in the answer or not in it at all. No definition SHALL come back without the packages, advisory or references its load stored, and a page that returns a `nextCursor` SHALL hold `limit` items. This makes `02-REQUIREMENTS.md`'s "Readers see a root either old or new" true for OVAL. (FR-007, FR-008, ADR-005)

#### Scenario: Package page during a reload
- **GIVEN** a loaded release with more than one definition affecting a package
- **WHEN** a reload of that release commits while `GET /v1/oval/{family}/{release}/packages/{name}?limit=1` (`listOvalByPackage`) is being answered
- **THEN** the response is 200 with one definition and a `nextCursor`
- **AND** the definition equals the one the same request answers either before or after the reload, with all its affected packages, advisory and references

#### Scenario: CVE lookup during a reload
- **GIVEN** a loaded release with a definition whose advisory names a CVE
- **WHEN** a reload of that release commits while `GET /v1/oval/{family}/{release}/cves/{cveId}` (`listOvalByCve`) is being answered
- **THEN** the response is 200 and its `definitions` equal the answer of the same request either before or after the reload, each definition with all its affected packages and CVEs

#### Scenario: Advisory list built during a reload
- **GIVEN** a loaded release whose advisory list has not been built since its last load
- **WHEN** a reload of that release commits while the first `GET /v1/oval/{family}/{release}/advisories` (`listOvalAdvisories`, page size 25) builds the list
- **THEN** the response is 200 with the first page of the list of either the earlier load or the new one
- **AND** the next request after the reload answers from the new load

### Requirement: An OVAL load with a repeated definition ID fails
A release load SHALL fail before any write, with an error naming the family, the release and the repeated `definitionId`, when a root it would store holds two definitions with the same `definitionId`; the release SHALL keep its earlier definitions. This is new behaviour: upstream stores such a root, while `listOvalByPackage`'s cursors rely on `definitionId` being unique within a root. (ADR-005, ADR-006, BR-004, NFR-006)

#### Scenario: Repeated definition ID
- **GIVEN** a loaded `debian/12`
- **WHEN** the user runs `vulnfeed ingest oval --family debian --release 12` and the feed now holds two definitions with the same ID
- **THEN** the item is recorded `unavailable` with an error naming `debian`, `12` and that definition ID
- **AND** the `debian/12` definitions are those of the earlier load
- **AND** the process exits with code 1 (TEST-011, OVAL case)

#### Scenario: Same ID in two roots
- **GIVEN** a SUSE Enterprise Server 15 feed in which a definition ID appears in two service-pack roots, once in each
- **WHEN** `suse-enterprise-server/15` loads
- **THEN** the load succeeds, because each root holds the ID once

### Requirement: An OVAL load keeps one form of the data at a time
A SUSE release load SHALL stop holding a feed file's raw content once that file is parsed, and every OVAL release load SHALL stop holding a root once it is stored, so a release's peak memory is not the sum of the raw file, the parsed file and every root. What a load stores, and the order in which it stores the roots, SHALL not change. This is new behaviour. (NFR-003, ADR-006)

#### Scenario: Raw SUSE file released after parsing
- **GIVEN** the fetched files of `suse-enterprise-server/15`
- **WHEN** the SUSE build turns them into roots
- **THEN** none of the fetched files still holds its raw content
- **AND** the roots are the same as before this change: 15 and 15.1 to 15.7, in release order, with the same definitions (TEST-009)

#### Scenario: Stored roots released during the load
- **GIVEN** a SUSE release that builds several roots
- **WHEN** the load stores them one by one
- **THEN** each root is stored whole, and once stored the load no longer holds it while the next root is stored

#### Scenario: A failed insert keeps the earlier service packs' outcome
- **GIVEN** a loaded `suse-enterprise-server/15`
- **WHEN** a reload stores service packs 15 to 15.3 and then fails on 15.4
- **THEN** 15 to 15.3 hold the new definitions and 15.4 to 15.7 the earlier ones, as without this change
- **AND** the item's status is `unavailable` with the error (TEST-011)

#### Scenario: SLES 15 peak memory
- **WHEN** a standalone `vulnfeed ingest oval --family suse-enterprise-server --release 15` runs on the `vulnfeed-test` project
- **THEN** its peak anonymous memory is recorded beside the figure before this change, and is not higher (TEST-019)
