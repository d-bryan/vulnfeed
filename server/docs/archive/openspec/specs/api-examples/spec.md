# api-examples Specification

## Purpose

Runnable client examples in `examples/` that show how to use the vulnfeed API for a task: paging, batching, reading several sources about one CVE, and turning an answer into an exit code a script can act on.

## Requirements

### Requirement: Examples share one base URL setting
Every example SHALL send its requests to the URL in the environment variable `VULNFEED_URL`, and to `http://127.0.0.1:8080` when it is unset or empty. The default is an IP literal, so it passes `serve`'s Host check. New. (NFR-004, ADR-008)

#### Scenario: Default base URL
- **WHEN** an example runs with `VULNFEED_URL` unset
- **THEN** it sends every request to `http://127.0.0.1:8080`

#### Scenario: Base URL from the environment
- **WHEN** an example runs with `VULNFEED_URL=http://127.0.0.1:18080`
- **THEN** it sends every request to `http://127.0.0.1:18080`

### Requirement: Examples share one exit-code convention
Every example SHALL exit 0 when it answered and found nothing to act on, and 1 when it answered with a finding. It SHALL exit 2 when it could not answer: bad usage, `serve` not ready, a missing tool, or an API error. It SHALL exit 3 when the thing asked about is not found or not configured (404). New.

#### Scenario: No arguments
- **WHEN** an example that needs arguments runs without them
- **THEN** it prints its usage to stderr and exits 2

#### Scenario: Missing tool
- **WHEN** an example runs where `curl` or `jq` is not on the `PATH`
- **THEN** it names the missing tool on stderr and exits 2

### Requirement: Examples report API errors from the problem details
When the API answers with a status other than 2xx or 404, an example SHALL print the response's RFC 9457 `status`, `title` and `detail` to stderr and exit 2. New. (FR-013)

#### Scenario: Request the API refuses
- **WHEN** `cve-card.sh` is given `cve-2024-3400`, which `getCve` (`GET /v1/cves/{cveId}`) answers with 422
- **THEN** stderr holds the status 422 and the problem's title, and the example exits 2

### Requirement: Examples follow every page
An example that reads a paged list SHALL request the next page with the previous page's `nextCursor`. It SHALL stop when a page has no `nextCursor`, and output each item once. It SHALL use the page size in `VULNFEED_PAGE_LIMIT` when set, and the operation's default otherwise. New. (FR-004, FR-007)

#### Scenario: A list longer than one page
- **WHEN** `cpe-exposure.sh` runs with `VULNFEED_PAGE_LIMIT=1` on a CPE that matches two or more CVEs
- **THEN** its output lists the same CVE IDs, in the same order, as the run without `VULNFEED_PAGE_LIMIT`

### Requirement: check-sources reports whether the data is fit to use
`check-sources.sh` SHALL exit 2 when `ready` (`GET /readyz`) is not 200. Otherwise it SHALL print one row per item of `listSources` (`GET /v1/sources`): source, feed, release, status, last success, upstream version, and the last error when there is one. New. (FR-011, FR-013)

#### Scenario: An enabled item is unavailable
- **WHEN** an enabled item's status is `unavailable`
- **THEN** its row holds the last error and `check-sources.sh` exits 1

#### Scenario: Only items that are ok, disabled, stale or never loaded
- **WHEN** no enabled item is `unavailable`, and `--strict` is not given
- **THEN** `check-sources.sh` exits 0

#### Scenario: Strict mode
- **WHEN** `--strict` is given and an enabled item is `stale` or `never-loaded`
- **THEN** `check-sources.sh` exits 1

#### Scenario: One source
- **WHEN** `--source msrc` is given
- **THEN** only `msrc` rows are printed, and only their statuses decide the exit code

### Requirement: cve-card summarises one CVE across the sources
`cve-card.sh CVE-ID` SHALL print, from `getCve`, a summary, the CVSS scores per feed, exploitation signals, CWEs and advisory IDs. From `getMsrcVulnerability` it SHALL print the affected products and their KBs, and for each `--oval FAMILY/RELEASE` the matching definitions from `listOvalByCve`. A feed with no record is left out. The API is not changed. New. (FR-001, FR-007, FR-009, OOS-003)

#### Scenario: CVE known to one feed only
- **WHEN** `cve-card.sh` is given a CVE that only the Palo Alto feed holds, and `getMsrcVulnerability` answers 404
- **THEN** the card shows the Palo Alto advisory ID, has no Microsoft section, and the example exits 0

#### Scenario: CVE known only outside the CVE feeds
- **WHEN** `getCve` answers 404 but `getMsrcVulnerability` has the CVE, or a `--oval` release's definitions name it
- **THEN** the card says that no enabled CVE feed has a record, shows what the other sources hold, and the example exits 0

#### Scenario: Unknown CVE
- **WHEN** `getCve` and `getMsrcVulnerability` answer 404 and no `--oval` release names the CVE
- **THEN** `cve-card.sh` prints that no source has a record and exits 3

#### Scenario: OVAL release given
- **WHEN** `--oval alpine/3.24` is given for a CVE that the release's definitions name
- **THEN** the card lists each such definition with its affected packages and fixed versions

### Requirement: cpe-exposure lists the CVEs matching an inventory of CPEs
`cpe-exposure.sh [FILE]` SHALL read CPE 2.2 URIs, one per line, from FILE or standard input, ignoring blank lines and lines starting with `#`. For each it SHALL print one tab-separated line per matching CVE: CPE, CVE ID, severity, score and the feed that gave them, from `listCveIds` and `getCvesBatch`. New. (FR-002, FR-004)

#### Scenario: Inventory with a match
- **WHEN** the inventory holds a CPE that matches at least one CVE
- **THEN** each matching CVE appears once for that CPE, with a per-CPE count, and the example exits 1

#### Scenario: Inventory with no match
- **WHEN** no CPE in the inventory matches a CVE
- **THEN** the example prints a count of 0 for each CPE and exits 0

#### Scenario: More than 50 matches
- **WHEN** a CPE matches more than 50 CVEs
- **THEN** the details are fetched with `getCvesBatch` (`POST /v1/cves/batch`) in requests of at most 50 IDs

#### Scenario: Searching for a CPE by title
- **WHEN** `cpe-exposure.sh --search TITLE` runs
- **THEN** it prints the matches of `searchCpes` (`GET /v1/cpes/search`), each with its URI, title and score, and exits 0

### Requirement: oval-package-fix lists the definitions affecting a package
`oval-package-fix.sh FAMILY RELEASE PACKAGE` SHALL print one line for each definition from `listOvalByPackage` that affects the package. Each line holds the definition ID, the CVEs its advisory names, and the fixed version, or "no fix" when `notFixedYet` is true. `--arch ARCH` SHALL be passed to the operation as `arch`. New. (FR-007)

#### Scenario: Package with definitions
- **WHEN** the release has definitions affecting the package
- **THEN** each appears once, and the example exits 0

#### Scenario: Release not configured
- **WHEN** `listOvalByPackage` answers 404 for the family and release
- **THEN** the example says the release is not configured and exits 3

### Requirement: kb-coverage tells whether given KBs include a CVE's fix
`kb-coverage.sh CVE-ID KB...` SHALL, for each product of `getMsrcVulnerability`, report the product as covered when a given KB is one of its fixing KBs, or appears in that fixing KB's `getKbSupersedence` successors. A 404 from `getKbSupersedence` SHALL count as no successors. `--product TEXT` SHALL keep only products whose name contains TEXT. New. (FR-009)

#### Scenario: Covered through supersedence
- **WHEN** a given KB supersedes one of a product's fixing KBs
- **THEN** that product is reported covered, naming both KBs

#### Scenario: Not covered
- **WHEN** a selected product has no fixing KB that a given KB equals or supersedes
- **THEN** that product is reported not covered, listing its fixing KBs, and the example exits 1

#### Scenario: Unknown CVE
- **WHEN** `getMsrcVulnerability` answers 404
- **THEN** the example exits 3

### Requirement: The end-to-end run checks every example
`make e2e` SHALL run every example against its compose deployment, after its ingests, with inputs taken from the loaded rows, never from a hard-coded upstream record. A failing example SHALL fail the run. New. (TEST-017, NFR-004)

#### Scenario: All examples pass
- **WHEN** `make e2e` runs with network access
- **THEN** each example's checks pass, among them `check-sources.sh` exiting 1 on the `unavailable` alpine 3.99 release and 0 with `--source msrc`

#### Scenario: An example breaks
- **WHEN** an API change makes an example's output or exit code differ from its check
- **THEN** `make e2e` reports that check failed and exits 1
