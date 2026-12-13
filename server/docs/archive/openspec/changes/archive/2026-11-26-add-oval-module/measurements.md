# Measurements: add-oval-module (TEST-019 for `oval`, NFR-003)

Task 13.1, design D13, owner decision O7. One full default `ingest oval` (18 items) on `vulnfeed-local`, then `serve` against the loaded schema.

- **Date:** 2026-11-26, 09:54 to 10:00 UTC (ingest); serve measured right after.
- **Machine:** Podman machine `default-machine` on macOS, 8 vCPUs, 12 GiB memory. PostgreSQL 18.7 (compose image, pinned by digest). Images built from branch `add-oval-module` at `edbfdd7`.
- **Sampling:** `podman stats` memory of the ingest container about every 3 s (125 samples). A spike shorter than that can be missed. `podman stats` prints decimal units: 7.217 GB is 6.72 GiB.
- **Latency:** `curl` from the host to `127.0.0.1:8080`, so it includes encoding and transfer of the whole body. `serve` was restarted before the serve half, so every cache started empty. "Warm" is three further calls.

## Ingest

Exit 0; every item `ok`, `upstreamVersion` v0.15.3. Wall time **6 min 29 s**.

| Item | Time |
|---|---|
| debian/13 | 12.9 s |
| debian/12 | 13.7 s |
| ubuntu/24.04 | 26.3 s |
| ubuntu/22.04 | 20.9 s |
| alpine/3.24 | 2.2 s |
| alpine/3.23 | 1.7 s |
| redhat/9 | 31.0 s |
| redhat/8 | 16.3 s |
| oracle/10 | 8.2 s |
| oracle/9 | 7.6 s |
| amazon/2023 | 2.7 s |
| amazon/2 | 50.3 s |
| fedora/45 | 3.3 s |
| fedora/44 | 31.9 s (Bugzilla lookups) |
| suse-enterprise-server/15 | **1 min 49 s** (eight roots, 15 to 15.7) |
| suse-enterprise-server/12 | 34.2 s (six roots, 12 to 12.5) |
| opensuse-leap/16.0 | 9.1 s |
| opensuse-leap/15.6 | 6.8 s |

| What | Value |
|---|---|
| Peak memory, ingest container | **7.217 GB = 6.72 GiB**, 251 s into the run, during the SLES 15 load (S3 measured 6,979 MiB of heap for SLES 15 alone) |
| `oval` schema size (`pg_total_relation_size`, all tables) | **3,771 MB** |
| `oval.fetch_meta` | revision `v0.15.3`, schema version 2 |

### Rows per root

| Root | Definitions | Package rows |
|---|---|---|
| alpine 3.23 / 3.24 | 9,167 / 9,687 | 11,240 / 11,006 |
| amazon 2 / 2023 | 4,143 / 2,905 | 80,020 / 55,942 |
| debian 12 / 13 | 64,132 / 63,745 | 51,916 / 54,793 |
| fedora 44 / 45 | 546 / 290 | 21,770 / 11,427 |
| opensuse.leap 15.6 / 16.0 | 7,474 / 14,223 | 359,107 / 424,589 |
| oracle 9 / 10 | 2,547 / 1,180 | 57,325 / 25,616 |
| redhat 8 / 9 | 13,128 / 15,197 | 345,971 / 859,423 |
| SLES 12, 12.1 … 12.5 | 6,234; 6,238; 8,353; 15,064; 10,313; 18,552 | 223,607; 127,346; 213,120; 404,731; 254,921; 722,998 |
| SLES 15, 15.1 … 15.7 | 10,214; 11,186; 22,119; 22,716; 29,366; 21,595; 23,934; 30,523 | 392,843; 492,211; 614,298; 731,943; 1,320,190; 980,849; 843,625; 1,218,699 |
| ubuntu 22.04 / 24.04 | 42,058 / 38,657 | **947,539 / 562,279** |

Ubuntu's package rows come from the ported converter (owner decision O8); goval's own converter would have stored none.

## Serve

### Largest answers

For each family, its largest release (most definitions), the package in the most definitions, and the CVE in the most definitions, found by SQL.

| Request | Definitions | Bytes | First | Warm |
|---|---|---|---|---|
| `listOvalByPackage` suse-enterprise-server/15.7 `OES-release` | 30,052 | **215,566,502** | 5.40 s | **5.14 to 5.24 s** |
| `listOvalByPackage` ubuntu/22.04 `linux-riscv` | 20,530 | **173,112,734** | 1.97 s | 2.00 to 2.02 s |
| `listOvalByPackage` redhat/9 `kernel-rt` | 9,313 | **92,660,606** | 1.83 s | 1.80 to 1.82 s |
| `listOvalByPackage` opensuse-leap/16.0 `cluster-md-kmp-64kb` | 5,594 | 52,691,810 | 0.91 s | 0.65 to 0.66 s |
| `listOvalByPackage` debian/12 `linux` | 14,506 | 21,063,532 | 0.47 s | 0.43 to 0.44 s |
| `listOvalByPackage` amazon/2 `kernel` | 526 | 6,460,137 | 0.10 s | 0.085 s |
| `listOvalByPackage` oracle/9 `kernel` | 147 | 2,472,839 | 0.04 s | 0.026 to 0.030 s |
| `listOvalByPackage` alpine/3.24 `qt6-qtwebengine` | 552 | 263,097 | 0.04 s | 0.012 s |
| `listOvalByPackage` fedora/44 `python3-ruff` | 3 | 61,932 | 0.004 s | 0.003 s |
| `listOvalByCve`, slowest (debian/12 `CVE-2009-3736`, 24 definitions) | 24 | 19,047 | 0.08 s | **0.063 to 0.068 s** |
| `listOvalByCve`, others (one per family) | 1 to 28 | 1 KB to 87 KB | ≤ 0.06 s | ≤ 0.045 s |

`OES-release` is in 30,052 of 15.7's 30,523 definitions: SLES's feed names the Open Enterprise Server release package in its platform criteria, and goval's SUSE converter stores it as an affected package. The worst ordinary packages are Ubuntu's kernel flavours and Red Hat's `kernel-rt`.

### Advisories

| Request | First | Warm |
|---|---|---|
| `listOvalAdvisories` suse-enterprise-server/15.7 (32,355 advisories) | 0.62 s (builds the list) | 0.8 to 1.2 ms |
| `listOvalAdvisories` debian/12 (784 DSAs) | 0.07 s | 0.8 to 1.2 ms |

| `serve` memory (container) | Value |
|---|---|
| Fresh | 7.1 MB |
| Every release's advisory list built (30 roots, no other request) | **580.9 MB** |
| After the package and CVE lookups above, then every advisory list | 1.48 GB, then 705 MB |

What the 30 advisory lists hold: 368,143 advisories with 3,014,904 CVE IDs and 48.5 MB of string data. At 40 bytes per entry and a 16-byte header per string, that is **about 111 MB (106 MiB) of live data**, before Go's allocation rounding. The rest of the 581 MB is what building the lists left behind (goval's `GetAdvisories` preloads every definition with its CVEs) and the garbage collector's headroom (`GOGC` 100); Go returns freed memory to the system slowly.

## Gates (design D13, owner decision O7)

| Gate | Limit | Measured | Verdict |
|---|---|---|---|
| Peak ingest memory | ≤ 8 GiB | 6.72 GiB | **Pass** |
| `listOvalByPackage` worst case | ≤ 64 MB and ≤ 5 s warm | 215.6 MB and 5.14 to 5.24 s (SLES 15.7 `OES-release`); also 173 MB (Ubuntu 22.04 `linux-riscv`) and 93 MB (RHEL 9 `kernel-rt`) | **Fail** (size and time) |
| `listOvalByCve` | ≤ 1 s warm | ≤ 0.068 s | **Pass** |
| Advisory caches in `serve` | ≤ 128 MB | 581 MB of container memory with every list built; about 111 MB of live list data, before rounding | **Fail as measured** (container memory); the lists alone are near the limit |

Two gates fail, so apply stops for the owner (O7). The options are in the stop message; the chosen fallback becomes a design decision and its tasks.

## After O9 and O10 (task 13.4)

The owner chose to page `listOvalByPackage` through narrow reads of our own (O9, design D16) and to gate the advisory caches on their lists' live data (O10). Measured on the same loaded schema, with `serve` rebuilt from `5714127`.

### `listOvalByPackage`, paged (25 per page)

| Package | Pages | Definitions | Largest page | Slowest page, first pass | Warm: first / middle / last page | Whole walk |
|---|---|---|---|---|---|---|
| suse-enterprise-server/15.7 `OES-release` | 1,203 | 30,052 | 1.88 MB | 0.18 s | 0.157 / 0.158 / 0.156 s | 238.5 s |
| ubuntu/22.04 `linux-riscv` | 822 | 20,530 | 0.38 MB | 0.045 s | 0.034 / 0.037 / 0.034 s | 47.4 s |
| redhat/9 `kernel-rt` | 373 | 9,313 | 0.72 MB | 0.046 s | 0.039 / 0.040 / 0.036 s | 23.3 s |

A page's time is mostly the read of every matching definition ID (30,052 for `OES-release`), which runs for each page. `serve`'s memory after the three walks: 15.4 MB.

### Advisory caches

| What | Value |
|---|---|
| Estimated live size of every release's list (30 builds, logged as `cacheBytes`) | **111,427,963 bytes (106.3 MiB)**, equal to the estimate above |
| `serve` container memory with every list built, after a restart | 637.5 MB (recorded, not gated: O10) |

### Gates, restated (design D13)

| Gate | Limit | Measured | Verdict |
|---|---|---|---|
| Peak ingest memory | ≤ 8 GiB | 6.72 GiB | **Pass** |
| `listOvalByPackage`, per page | ≤ 64 MB and ≤ 5 s warm | 1.88 MB; 0.17 s | **Pass** |
| `listOvalByCve` | ≤ 1 s warm | ≤ 0.068 s | **Pass** |
| Advisory caches, live list data | ≤ 128 MB | 111.4 MB | **Pass** |

Not gated, recorded: walking every page of the largest SLES package takes about 4 minutes, and `serve`'s container holds about 640 MB once every advisory list is built.
