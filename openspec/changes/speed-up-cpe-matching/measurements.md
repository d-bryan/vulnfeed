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

To be filled in after the build.
