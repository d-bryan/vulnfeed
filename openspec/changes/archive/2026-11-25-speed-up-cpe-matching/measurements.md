# Measurements: CPE lists from the CPE rows (speed-up-cpe-matching)

These are design D1's figures before anything is built (task 1.3) and design D5's after (task 4.2). The figures from before this change are in `openspec/changes/archive/2026-11-25-add-cursor-pagination/measurements.md`. The main ones: 114 s for the first `linux_kernel` request, 2.62 s for `pan-os`, and about 5 ms per candidate CVE.

## Setup

- **Date:** 2026-11-25.
- **Host:** Apple M5 Max, 18 cores, 128 GiB, macOS 27.2.1.
- **Container engine:** Podman machine with 8 vCPUs and 12 GiB memory.
- **Stack:** a fresh `vulnfeed-local` compose project, with images built from this branch (`make image`).
- **Ingest:** `compose run --rm ingest cve` with the default configuration: seven feeds, `jvn` off. Exit 0 in 1,268 s, close to `add-cursor-pagination`'s 1,236 s. The per-feed times:
  - NVD: 5 min 08 s.
  - VulnCheck: 6 min 08 s.
  - EUVD: 1 min 19 s.
  - Cisco: 13.1 s.
  - Palo Alto: 1.2 s.
  - MITRE: 8 min 16 s.
  - Fortinet: 1.8 s.
- **Queries:** `psql` inside the PostgreSQL container, as `vulnfeed_serve` (`default_transaction_read_only` is `on`), with `\timing`. Each set was run twice; the tables below give the second, warm run, and the first was within 5 ms of it.
  - The `SELECT`s fetch what the row path needs: the parent's `cve_id` and the child's `uri` and four version bounds.
  - The parameters are the WFN strings `naming.UnbindURI` gives, as in upstream's candidate query: `o`, `linux`, `linux_kernel`, and `o`, `paloaltonetworks`, `pan\-os`.
- **Per-row cost:** `BenchmarkMatchRow` (task 1.2), upstream's `match` on an NVD row with a version range, five runs: 10.3 to 10.5 µs, 14.7 kB and 299 allocations per call. Upstream's debug lines are discarded, as `serve`'s info-level handler drops them. That is on the host; `serve` runs in the Podman VM on the same CPU.
- **Scripts:** kept outside the repository, in the job's scratch directory.

## Before: rows and query time (task 1.3)

| Child table | `linux_kernel` rows | `pan-os` rows |
|---|---|---|
| `nvd_cpes` | 166,775 | 6,364 |
| `vulncheck_cpes` | 192,729 | 2,832 |
| `jvn_cpes` | 0 (feed off) | 0 (feed off) |
| `fortinet_cpes` | 0 | 0 |
| `paloalto_products` | 0 | 1,177 |
| `cisco_products` | 0 | 0 |
| **Total** | **359,504** | **10,373** |
| Six joined `SELECT`s | 203 ms | 8.3 ms |
| CVEs with any row | 22,230 | 330 |

The CVE counts with any row equal the lists the per-CVE path built (22,230 and 330). For a request without a version, every row with the requested part, vendor and product matches, so that is expected.

## Projection against the gate

Projected first request = query time + rows × per-call `match` time. That is an upper bound: it calls `match` on every row, one at a time. D3 stops at a CVE's first verified match, and never calls it on the VulnCheck rows of a CVE that has a verified row.

| CPE | Projection | Before | Gate (design D1) |
|---|---|---|---|
| `cpe:/o:linux:linux_kernel` | 0.20 s + 359,504 × 10.4 µs ≈ **3.9 s** | 114 s | 11.4 s: **passes**, about 29× faster |
| `cpe:/o:paloaltonetworks:pan-os` | 0.008 s + 10,373 × 10.4 µs ≈ **0.12 s** | 2.62 s | |

The change proceeds to the row path (tasks 2.1 to 3.2).

## After (task 4.2)

**Method:**
- **The old path:** the `serve` from `make image` before task 3.2, on the same loaded database. Every list below was walked to its end with `limit=50` (a Python walker using `urllib`), and its IDs were kept.
- **The new path:** `serve` was then rebuilt from this branch (`make image`, commit 0fd3e0b) and recreated, which emptied its caches. Each list was walked the same way and compared with the old one, byte for byte.
- **Latency:** the walker's time for the first page, which includes the build. Warm times are `curl` `time_total` of a repeated first page.
- **Memory:** `podman stats` `MemUsage` of `serve`, as before.

| Request (`listCveIds?cpe=`) | IDs | Old first request | New first request | New warm | Same IDs |
|---|---|---|---|---|---|
| `cpe:/o:linux:linux_kernel` | 22,230 | 115.1 s | **0.41 s** | 3 ms | yes |
| `cpe:/o:linux:linux_kernel:6.1.10` | 9,998 | 114.2 s | **0.93 s** | 2 ms | yes |
| `cpe:/o:paloaltonetworks:pan-os` | 330 (SQL) | 2.62 s (`add-cursor-pagination`) | 0.020 s | 1 ms | first 300 yes; see below |
| `cpe:/o:paloaltonetworks:pan-os:10.2.0` | 103 | 2.31 s | 0.030 s | | yes |
| `cpe:/o:paloaltonetworks:pan-os:11.1.0` | 84 | 2.42 s | 0.041 s | | yes |
| `cpe:/a:apache:http_server` | 353 | 1.97 s | 0.025 s | | yes |
| `cpe:/a:apache:http_server:2.4.49` | 100 | 1.91 s | 0.030 s | | yes |

- **`listCvesByCpe`, warm, 25 details:** `linux_kernel` 0.17 s (168 kB), `pan-os` 0.20 s (418 kB). That is unchanged, as expected: pages still use `Get` and upstream's filter (design D4).
- **`serve` memory:**
  - 6.8 MB fresh;
  - 14.3 MB after the six cold builds above;
  - 30.1 MB with those lists, `pan-os` and two pages of details cached.

  The old path was at 40.2 MB after the same builds.
- **Projection against measurement:** `linux_kernel` takes 0.41 s, against the 3.9 s projected. The projection was an upper bound: with no version requested, the first verified row of each CVE matches, and the CVE's other rows skip `match`. The versioned request, 0.93 s, calls `match` on more rows.

### Found while measuring: non-CVE IDs in CPE lists

The unversioned `pan-os` list could not be walked past page 6, on the old path or the new one. Page 6 ends with `PAN-SA-2014-0001`; its `nextCursor` is then refused with 422 ("not a cursor this operation returned"), because the cursor check accepts CVE IDs only.

- **The cause:** upstream's `cve_id` column holds advisory IDs where an advisory has no CVE. In this load:
  - `paloaltos`: 111 of 601 rows;
  - `ciscos`: 267 of 7,132 rows;
  - the other four CPE-bearing tables: none.

  The CPE lists, old and new, take those values as they are. So the 330 IDs `add-cursor-pagination` recorded for `pan-os` are 299 CVEs plus 31 `PAN-SA-…` IDs. The full `listCveIds` is not affected, because it keeps only `CVE-` values (`ids.go`).
- **Origin:** this is `add-cursor-pagination` behaviour, already on `master`; the row path preserved it, as designed.
- **Decision:** the owner chose to fix it in this change (design O2, D7; task 3.3).

### After the fix (task 3.3)

`serve` was rebuilt again (commit 20996a4) and recreated on the same database, then every list was walked cold as above.

| Request (`listCveIds?cpe=`) | IDs | First request | Walk | Check |
|---|---|---|---|---|
| `cpe:/o:linux:linux_kernel` | 22,230 | 0.42 s | 0.63 s | same IDs as the old path |
| `cpe:/o:linux:linux_kernel:6.1.10` | 9,998 | 0.89 s | 1.00 s | same IDs as the old path |
| `cpe:/o:paloaltonetworks:pan-os` | **299** | 0.023 s | 0.03 s | walked to the end; equal to SQL's `CVE-` IDs with a `pan\-os` row: 330 less its 31 advisory IDs |
| `cpe:/o:paloaltonetworks:pan-os:10.2.0` | 103 | 0.034 s | | same IDs as the old path |
| `cpe:/o:paloaltonetworks:pan-os:11.1.0` | 84 | 0.042 s | | same IDs as the old path |
| `cpe:/a:apache:http_server` | 353 | 0.027 s | | same IDs as the old path |
| `cpe:/a:apache:http_server:2.4.49` | 100 | 0.032 s | | same IDs as the old path |

- **Warm requests:**
  - `listCveIds?cpe`: 2 to 3 ms.
  - `listCvesByCpe`, 25 details: `linux_kernel` 0.18 s, `pan-os` 0.19 s.
- **The lists this change does not touch, cold:**
  - the full `listCveIds`: 2.00 s;
  - `listCveAdvisories`: `euvd` 2.17 s, `cisco` 7 ms, `fortinet` 3 ms, `paloalto` 2 ms.

  As in `add-cursor-pagination`.
- **`serve` memory:**
  - 6.4 MB fresh;
  - 15.0 MB after the seven CPE builds;
  - **155.8 MB with every list cached** (seven CPE lists, the ID list and the four advisory lists).

  `add-cursor-pagination` measured 148 MB with two CPE lists.

## Summary

The first request for the largest CPE list, `linux_kernel`, drops from 114 s to 0.42 s, about 270× faster. A versioned `linux_kernel` request drops from 114 s to 0.9 s; the few-hundred-CVE products drop from about 2 s to 20 to 40 ms. Memory is unchanged in practice. The lists are the old path's, except the advisory IDs D7 removes. Q-010 (large-CPE latency) is answered.

The stack was removed with `down -v` afterwards.
