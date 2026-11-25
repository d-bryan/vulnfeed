# TEST-019 measurements: the CVE list cache (add-cursor-pagination task 11.1)

These are the figures ADR-005's reversal trigger needs (design D10): `serve`'s memory and first-request latency for each cached list, after a full default `ingest cve`.

## Setup

- **Date:** 2026-11-25.
- **Host:** Apple M5 Max, 18 cores, 128 GiB, macOS 27.2.1.
- **Container engine:** Podman machine with 8 vCPUs and 12 GiB memory (`podman stats` reports 12.5 GB).
- **Stack:** a fresh `vulnfeed-local` compose project, with images built from this branch (`make image`).
- **Ingest:** `compose run --rm ingest cve` with the default configuration: seven feeds, `jvn` off.
- **Method:**
  - **Memory:** `podman stats --no-stream` `MemUsage` of the `serve` container. That is its cgroup's usage, which includes Go heap not yet returned to the OS, so it is an upper bound on the cache.
  - **Latency:** `curl` `time_total` from the host, through the published port, one request at a time.
  - **Build time and size:** `serve`'s own build log lines (design D8).
- **Scripts:** kept outside the repository, in the job's scratch directory. The stack was removed with `down -v` afterwards.

## Full `ingest cve`

All seven feeds loaded, exit 0, in 1,236 s (20 min 36 s). The per-feed times were close to `add-cve-module`'s run:
- NVD: 4 min 44 s.
- VulnCheck: 6 min 06 s.
- EUVD: 1 min 29 s.
- Cisco: 13.5 s.
- Palo Alto: 1.4 s.
- MITRE: 7 min 59 s.
- Fortinet: 1.8 s.

## Run 1: as first implemented

`serve` started before the ingest, so its caches were empty.

| List | Items | Cold request (build) | Warm request | `serve` memory after |
|---|---|---|---|---|
| (baseline) | | | | 20.5 MB |
| `listCveIds` | 432,430 IDs | 2.36 s | about 1 ms | 68.6 MB |
| `listCveAdvisories` cisco | 5,417 advisories | 11 ms | about 1 ms | 75.6 MB |
| `listCveAdvisories` fortinet | 1,105 | 3 ms | about 1 ms | 75.2 MB |
| `listCveAdvisories` paloalto | 601 | 2.6 ms | about 1 ms | 75.4 MB |
| `listCveAdvisories` euvd | 430,284 | 2.27 s | about 1 ms | 162 MB |
| `listCvesByCpe` `cpe:/o:paloaltonetworks:pan-os` | 330 CVEs | 2.77 s | 0.18 to 0.20 s (25 details, 418 kB) | 164 MB |
| `listCveIds?cpe=cpe:/o:linux:linux_kernel` | 22,230 CVEs | **114.2 s** | about 1 ms | **5.2 GB** |
| `listCvesByCpe` linux_kernel | | | 0.14 s (25 details, 168 kB) | 5.2 GB |

**Finding, fixed in this change:** the per-CPE build kept every candidate's full upstream detail until the whole loop ended. Those details still hold their MITRE, EUVD and VulnCheck records, since the CPE filter only trims the CPE-bearing feeds, so one large CPE took `serve` to 5.2 GB. Commit "keep only match flags while building a CPE list" now drops each detail as soon as it is matched, keeping one flag per candidate. Design D4 always meant to cache IDs only; this was an implementation error, not a design change.

## Run 2: after the fix

`serve` was rebuilt and recreated on the same loaded database, so all its caches were empty again.

| Step | Result | `serve` memory after |
|---|---|---|
| Baseline (fresh `serve`) | | 7.1 MB |
| `listCveIds?cpe=cpe:/o:linux:linux_kernel`, cold | 22,230 CVEs in **113.9 s** | **28.3 MB** |
| The same, warm | about 2 ms | |
| `listCvesByCpe` linux_kernel, warm (25 details) | 0.13 s | 28.4 MB |
| `listCveIds`, cold | 432,430 IDs in 2.05 s | |
| `listCveAdvisories` euvd, cisco, fortinet, paloalto, cold | 2.13 s; 7 ms; 3 ms; 2 ms | |
| `listCvesByCpe` pan-os, cold | 330 CVEs in 2.62 s | |
| Every list above cached at once | | **148 MB** |

## Against ADR-005's reversal trigger

The trigger is "memory or first-page latency unacceptable on a laptop". The docs set no number for either, so this section states the facts and leaves the judgment to the owner.

- **Memory: comfortable.** With every CVE list cached, plus two CPE lists, `serve` uses about 148 MB. That is far below the 6.3 GiB the ingest itself needs on the same machine (`add-cve-module` `measurements.md`). The earlier estimate of 12.8 MB for the ID list alone was low: the list cost about 48 MB (heap and build garbage included). The EUVD advisory list is the largest entry, at about 87 MB.
- **First-page latency:**
  - **The full ID list and the advisory lists** take about 2 s on their first request after a load, then about 1 ms.
  - **A CPE list costs about 5 ms per candidate CVE** at concurrency 8. That is about 2.6 s for a product with a few hundred CVEs, and **114 s for `cpe:/o:linux:linux_kernel`** (22,230 matching CVEs), whose first request waits that long. After that it is warm until the next load, which invalidates every list.
  - **Pages of CPE details** take 0.13 to 0.20 s warm (25 full details each).
- **Status:** the trigger is not met on memory. Whether 114 s for the first request of the largest CPEs is acceptable is the owner's call; design D10 said it would be recorded, not fixed here.
- **If it is not acceptable, options for a later change:**
  - a higher CPE concurrency, cheap and bounded by the upstream pool;
  - warming chosen CPEs after an ingest;
  - keyset SQL for CPE matching (ADR-005 option 3).
