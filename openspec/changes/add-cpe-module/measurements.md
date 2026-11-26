# Measurements: add-cpe-module (TEST-019 for `cpe`, NFR-003)

Task 13.1, design D15. One full default `ingest cpe` (`nvd`, then `vuls`; `jvn` off) on `vulnfeed-local`, then `serve` against the loaded schema.

- **Date:** 2026-11-25, 21:57 to 22:15 UTC.
- **Machine:** Podman machine `default-machine` on macOS, 8 vCPUs, 12 GiB memory. PostgreSQL 18.7 (compose image, pinned by digest). Images built from branch `add-cpe-module` at `6a4d98a`.
- **Measurement-only build:** the ingest image printed one line after each feed step, with `runtime.NumGoroutine()`. The line was never committed; `load.go` was restored right after the build.
- **Sampling:** `podman stats` (memory) and `du -sk /tmp` inside the ingest container, about every 4.5 s (86 samples). A spike shorter than that can be missed.

## Ingest

| What | Value |
|---|---|
| Wall time, whole run | 392 s, exit 0 |
| `nvd` | 6 min 28 s; 2,117,728 CPE strings fetched |
| `vuls` | 0.5 s; 506 CPE strings |
| Peak memory, ingest container | **4.79 GiB** (5.138 GB as `podman stats` prints it), 188 s into the run, during the first artifact's insert |
| Goroutines after the `nvd` load | **677,682**, as predicted by the `ConvertToModels` leak (design, Risks): 2,117,728 / 25 per chunk × 8 workers ≈ 677,700. Held until the process exits |
| Peak `/tmp` in the ingest container | **8.68 GiB**, 106 s in: the first GHCR artifact (`vuls-data-raw-nvd-api-cpe`) unpacked and checked out with `git restore`. The second peaked at about 7 GiB. Each is removed before the next |
| Upstream warnings | One `Failed to unbind` for `cpe:2.3:a:oracle:mysql:8.0:*:*:*:community_server:*:*:*:*` (a 14-component string in NVD's data); the load continued |
| `cpe.fetch_meta` | revision `v0.10.0`, schema version 2 |

Memory over the run: 1.1 GiB at 52 s, 3.5 GiB at 106 s, 4.8 GiB at 182 s, 0.6 GiB between the two artifacts, 3.1 GiB at 277 s, 4.1 GiB at the end.

## The `cpe` schema after the load

| What | Value |
|---|---|
| Total size (`pg_total_relation_size`) | 913 MB |
| Rows, `nvd` | 2,014,993 current, 102,735 deprecated |
| Rows, `vls` | 506 current |
| Distinct pairs (enabled feeds) | 204,421 |
| Distinct titles (enabled feeds) | **2,093,696**; the design's estimate, "about 1.4 million", was UNVERIFIED |
| Title length | median 32, p90 54, p99 79, p99.9 105, max 194 characters; 119 titles longer than 128, 21 longer than 150 |
| Largest pairs | `vim/vim` 16,402 rows, `google/chrome` 10,052, `ggml/llama\.cpp` 7,971; `linux/linux_kernel` has 6,971 distinct entries |

## Serve

`serve` restarted before the run, so every cache starts empty.

| Request | First | Warm |
|---|---|---|
| `listCpeVendorProducts` (builds the pair set) | 0.42 s | 1.2 ms; 1.0 ms deep in the list |
| `listCpes` `linux/linux_kernel` | 33 ms | 0.8 ms |
| `listCpes` `vim/vim` | 111 ms | 1.1 ms |
| `searchCpes` `limit=50`, first after a load (builds the title set) | **1.44 s** | n/a |
| `searchCpes` `limit=50`, typical titles (`Linux Kernel 6.1`, `Google Chrome 120.0`, `Microsoft Windows 10 22H2`, `Go Programming Language`) | n/a | 0.18 to 0.22 s |
| `searchCpes` `limit=50` by query length (3 runs each) | n/a | 32 chars 0.26 to 0.30 s; 64: 0.47 to 0.51 s; 96: 0.62 to 0.65 s; 128: 0.77 to 0.84 s; 192: 1.09 to 1.11 s; **256: 1.28 to 1.35 s** |
| `searchCpes`, a realistic 92-character title | n/a | 0.60 to 0.64 s |

Search time grows about linearly with query length: Jaro's matching window is proportional to the longer string, and every request scores all 2.09 million titles, in 8 chunks at once.

| `serve` memory (container) | Value |
|---|---|
| Fresh | 7.9 MB |
| Pair set built | 43 MB |
| Pair set and title set built | 409 MB |
| Pair set, title set and ten pair lists built | 379 MB; 424 MB after the length runs |

The title set dominates: 2.09 million strings averaging 34 bytes, plus Go's per-string headers and the garbage collector's headroom (`GOGC` 100) on top of the live heap.

## Gates (design D15, owner decision O4)

| Gate | Measured | Result |
|---|---|---|
| Peak ingest memory at most 6.3 GiB | 4.79 GiB | **pass** |
| First `searchCpes` after a load at most 10 s | 1.44 s | **pass** |
| Warm `searchCpes` at most 1 s | 0.18 to 0.84 s for queries up to 128 characters, which covers every title but 119; **1.28 to 1.35 s** at the 256-character limit | **fail** at the upper part of the allowed `title` length |
| CPE caches in `serve` at most 256 MB | **379 to 424 MB** of container memory with every CPE cache built (7.9 MB fresh) | **fail** |

Two gates fail, so apply stopped for the owner (task 13.1). Both failures follow from 2.09 million titles, half again the design's estimate.

## Owner decisions and re-check (2026-11-26)

- **O6:** the cache gate is now 512 MB, and the design is kept. D15's written fallback (no title cache) would read about 70 MB of titles from PostgreSQL per search and break the search gate.
- **O7:** `searchCpes` takes a `title` of 1 to 128 characters (it was 256). Only 119 of the 2.09 million titles are longer.

Re-checked on `serve` rebuilt with the cap, against the same loaded schema:

| Check | Value |
|---|---|
| A 129-character `title` | 422 |
| First `searchCpes` after `serve` starts (builds the title set) | 1.42 s |
| Warm `searchCpes` `limit=50`, 128-character `title`, 5 runs | 0.81 to 0.84 s |
| `serve` memory with the pair and title sets built | 399 MB |

| Gate (amended) | Measured | Result |
|---|---|---|
| Peak ingest memory at most 6.3 GiB | 4.79 GiB | pass |
| First `searchCpes` after a load at most 10 s | 1.42 to 1.44 s | pass |
| Warm `searchCpes` at most 1 s (`title` at most 128 characters, O7) | at most 0.84 s | pass |
| CPE caches in `serve` at most 512 MB (O6) | 379 to 424 MB | pass |
