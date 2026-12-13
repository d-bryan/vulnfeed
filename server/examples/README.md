# Examples

Five small scripts that use the vulnfeed API for a task, each answering one question. They show paging (`nextCursor`), batching, reading several sources about one CVE, and turning an answer into an exit code a CI job or a cron entry can act on. They are written in bash with curl and jq, so they read as API documentation; the typed SDKs and their examples live in the separate SDK repository.

| Script | Question | Operations |
| --- | --- | --- |
| [`check-sources.sh`](check-sources.sh) | Is the data fit to use right now? | `ready`, `listSources` |
| [`cve-card.sh`](cve-card.sh) | What does vulnfeed know about one CVE, across all four sources? | `getCve`, `getMsrcVulnerability`, `listOvalByCve` |
| [`cpe-exposure.sh`](cpe-exposure.sh) | Which CVEs match an inventory of CPEs? | `listCveIds` (paged), `getCvesBatch`, `searchCpes` |
| [`oval-package-fix.sh`](oval-package-fix.sh) | Which advisories name a package on a distro release, and which version fixes each? | `listOvalByPackage` (paged) |
| [`kb-coverage.sh`](kb-coverage.sh) | Do these Windows KBs include the fix for a CVE? | `getMsrcVulnerability`, `getKbSupersedence` |

The examples are lookups. They do not scan a machine or read its installed packages or updates; that is what [vuls](https://github.com/future-architect/vuls) does, and it is out of scope for vulnfeed (OOS-001).

## Before you start

You need bash 3.2 or later (macOS's own bash works), curl, jq 1.6 or later, and a running `vulnfeed serve` with some data. From the repository root, after the README's quick start, these four small loads give every example something to answer (Docker users type `docker compose`):

```sh
podman compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto
podman compose -f deploy/compose.yaml run --rm ingest cpe --feed vuls
podman compose -f deploy/compose.yaml run --rm ingest oval --family alpine --release 3.24
podman compose -f deploy/compose.yaml run --rm ingest msrc
```

Two environment variables apply to every example:

- `VULNFEED_URL`: where `serve` answers, default `http://127.0.0.1:8080`. Use an IP address, `localhost`, or a name listed in `server.allowed_hosts`: `serve` answers 421 to any other host name.
- `VULNFEED_PAGE_LIMIT`: the page size for paged lists, default the operation's own. Only the number of requests changes, never the result.

All five share one exit-code convention, from [`lib.sh`](lib.sh):

| Exit | Meaning |
| --- | --- |
| 0 | Answered; nothing to act on |
| 1 | Answered with a finding: an unusable source, a matching CVE, a product not covered |
| 2 | Could not answer: bad usage, `serve` not ready or unreachable, `curl` or `jq` missing, or an API error, whose RFC 9457 problem details go to stderr |
| 3 | Not found or not configured: an unknown CVE, a release that is not configured |

Keeping 2 apart from 1 lets a job tell a broken service from a real finding. Every script prints its usage with `--help`.

## check-sources.sh

Before relying on the data, check that it is loaded and current. The script reads `/readyz`, then `GET /v1/sources`, and prints a row per source, feed and release. It exits 1 when an enabled item is `unavailable` (its last load failed; the row shows the error), and with `--strict` also when one is `stale` or `never-loaded`. `--source` limits it to one source.

```console
$ examples/check-sources.sh --source cpe
SOURCE FEED                     RELEASE  STATUS        LAST SUCCESS           UPSTREAM
cpe    nvd                      -        never-loaded  -                      -
cpe    vuls                     -        ok            2026-11-27T16:02:25Z   v0.10.0
cpe    jvn                      -        disabled      -                      -
check-sources.sh: usable: all 3
```

A cron entry that only speaks up when something is wrong:

```sh
examples/check-sources.sh >/dev/null || echo "vulnfeed data needs attention"
```

## cve-card.sh

One CVE, one screen: a summary, every feed's CVSS scores with the one `cpe-exposure.sh` would rank first, exploitation signals (CISA KEV and SSVC from MITRE, EPSS from EUVD), CWEs, advisory IDs, Microsoft's products and KBs, and, for each `--oval FAMILY/RELEASE`, the distribution's fixed versions. A source with no record is left out. The merge happens in the script: the API serves each source as it states it.

```console
$ examples/cve-card.sh CVE-2024-3400
CVE-2024-3400
  PAN-OS: Arbitrary File Creation Leads to OS Command Injection Vulnerability in GlobalProtect
  A command injection as a result of arbitrary file creation vulnerability in the GlobalProtect feature of ...

Scores
  best          10 CRITICAL  (paloalto CVSS 4.0)
  paloalto  10 CRITICAL  CVSS:4.0/AV:N/AC:L/AT:N/PR:N/UI:N/VC:H/VI:H/VA:H/SC:H/SI:H/SA:H/AU:Y/R:U/V:C/RE:M/U:Red

Weaknesses
  CWE-20, CWE-77

Advisories
  paloalto  PAN-CVE-2024-3400
```

With more feeds loaded, the card grows. `--oval debian/12 --oval ubuntu/24.04` adds each release's definitions with their packages and fixed versions. The script exits 3 only when no source has the CVE.

## cpe-exposure.sh

Give it an inventory, one CPE 2.2 URI per line (blank lines and `#` comments are ignored), and it prints a tab-separated line per matching CVE: the CPE, the CVE, and the first score in a fixed order of feeds (NVD, VulnCheck, MITRE, then the vendors, JVN and EUVD; see `best_score` in `lib.sh`). A URI without a version matches every version. Per-CPE counts go to stderr, so stdout stays a clean TSV for `sort`, `cut` or a spreadsheet. It exits 1 when anything matches.

```console
$ cat inventory.txt
# lab firewalls
cpe:/o:paloaltonetworks:pan-os:10.2.9
$ examples/cpe-exposure.sh inventory.txt
cpe	cveId	severity	score	feed
cpe:/o:paloaltonetworks:pan-os:10.2.9	CVE-2023-48795	MEDIUM	6	paloalto
cpe:/o:paloaltonetworks:pan-os:10.2.9	CVE-2024-0012	CRITICAL	9.3	paloalto
cpe:/o:paloaltonetworks:pan-os:10.2.9	CVE-2024-2550	HIGH	8.7	paloalto
...
cpe-exposure.sh: cpe:/o:paloaltonetworks:pan-os:10.2.9: 33 matching CVEs
```

The IDs come from `listCveIds` page by page, and the details from `getCvesBatch` in requests of at most 50 IDs. To find the URI for a product, search the CPE dictionary by title:

```console
$ examples/cpe-exposure.sh --search 'Go Programming Language' --limit 3
0.899	cpe:/a:golang:go:1.3.0::~~~~386~	Go Programming Language 386 go1.3
0.899	cpe:/a:golang:go:1.4.0::~~~~386~	Go Programming Language 386 go1.4
0.899	cpe:/a:golang:go:1.5.0::~~~~386~	Go Programming Language 386 go1.5
```

## oval-package-fix.sh

For a package on a configured distribution release, it lists every OVAL definition that affects it: the definition, the version that fixes it (or `no fix` while none is released) and the CVEs its advisory names. `--arch` narrows Amazon Linux, Oracle Linux and Fedora results to one architecture.

```console
$ examples/oval-package-fix.sh alpine 3.24 openssl
DEFINITION                               FIXED IN                 CVES
def-main-v3.24-CVE-2018-0734             1.1.1a-r0                CVE-2018-0734
def-main-v3.24-CVE-2018-0735             1.1.1a-r0                CVE-2018-0735
...
oval-package-fix.sh: 112 entries for openssl on alpine 3.24
```

Versions earlier than the fixed one are affected. Comparing them with an installed version is left to the distribution's own tools, as the API leaves it to the client: `apk version -t`, `dpkg --compare-versions` or `rpmdev-vercmp`. A plain `sort -V` gets distribution versions wrong.

## kb-coverage.sh

Given a CVE and KB numbers (with or without the `KB` prefix), it reports, for each product Microsoft lists, whether one of those KBs is a fixing KB or supersedes one, directly or through others. `--product` keeps the products whose name contains the text. It exits 1 when a selected product is not covered, and names the KB to install.

```console
$ examples/kb-coverage.sh CVE-2004-0230 KB2509553 --product 'windows xp'
COVERED      Microsoft Windows XP Service Pack 1  by KB2509553 (supersedes fix KB922819)
COVERED      Microsoft Windows XP Service Pack 2  by KB2509553 (supersedes fix KB922819)
COVERED      Microsoft Windows XP Professional x64 Edition  by KB2509553 (supersedes fix KB922819)
kb-coverage.sh: covered: all 3 products
```

It works on the numbers you give it. On Windows, `Get-HotFix | Select-Object -ExpandProperty HotFixID` in PowerShell lists the installed ones.

## How they are checked

`make e2e` runs every example against its own deployment, with inputs taken from the data it loaded (`deploy/e2e.sh`, the "examples" section). An API change that breaks an example fails that run.
