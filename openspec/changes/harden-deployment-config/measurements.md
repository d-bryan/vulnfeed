# Measurements: harden-deployment-config (TEST-019, CPE part; CR-055; task 4.2)

Status: **taken**. The stop condition of design D4 (CPE container memory with the full LRU above 512 MB) was met, and the owner accepted the result on 2026-11-27 (design.md, "Owner decisions at apply").

- **Date:** 2026-11-27.
- **Machine:** Podman 6.2.1 machine `default-machine`, 8 vCPUs, 12 GiB. PostgreSQL 18.7 (compose image). Images built from this branch.
- **Data:** a full default `ingest cpe` on compose project `vulnfeed-local` with a fresh data volume (a scratch override names it `vulnfeed-local-hdc_pgdata`; the existing `vulnfeed-local_pgdata` has other passwords and was left alone): `nvd` 6 min 50 s, `vuls` 0.6 s, exit 0; `/v1/sources` shows `cpe` `nvd` and `vuls` `ok`, `upstreamVersion` `v0.10.0`.
- **Runs:** a measurement-only compose override in the scratch directory (never committed) sets `GODEBUG=gctrace=1`. Each run restarts `serve` (every cache empty), then: `listCpeVendorProducts` (pair set), one `searchCpes` (title set), `listCpes limit=1` for the 128 pairs with the most rows among the enabled feeds (`SELECT vendor, product FROM cpe.categorized_cpes WHERE fetch_type IN ('nvd','vls') GROUP BY 1,2 ORDER BY count(*) DESC LIMIT 128`; all 128 answered 200), then three warm `searchCpes` with a 128-character title and `limit=50`.
- **Memory** is `podman stats --no-stream` (decimal MB, as O6's figures). A single snapshot is noisy because the Go runtime returns memory late; the sampled runs poll every 0.3 s and take the maximum.

## Results

| Run | GOMEMLIMIT | Fresh | Pair set | Title set | After the 128 lists | After the warm searches | Live heap (last gctrace line) | Max, sampled run |
|---|---|---|---|---|---|---|---|---|
| 1, snapshots | off | 34 MB | 69 MB | 427 MB | 344 MB | **528 MB** | 177 MB (`357->375->177 MB`) | |
| 2, snapshots | 1GiB | 7 MB | 53 MB | 396 MB | 292 MB | **504 MB** | 169 MB (`385->394->169 MB`) | |
| 3, sampled | off | | | 401 MB | 316 MB | 493 MB | | **652 MB** |
| 4, sampled | 1GiB | | | 398 MB | 317 MB | 414 MB | | **509 MB** |

| Time | off | 1GiB |
|---|---|---|
| `listCpeVendorProducts`, first | 1.91 s | 0.45 s |
| `searchCpes`, first (builds the title set) | 5.2 s (run 1, right after the ingest, cold PostgreSQL cache); 2.1 s (run 3, sampler running) | 1.45 s (run 2); 2.0 s (run 4, sampler running) |
| Warm `searchCpes`, 128 characters, three runs | 0.73 to 0.74 s | **0.82 to 0.86 s** (runs 3 and 4 are slower, 1.0 to 1.5 s, because the 0.3 s memory sampler competes for the CPUs; their latency is not comparable) |

## Reading

- The 128 largest pair lists add little: container memory is lower after the 128 lists (292 to 344 MB) than after the title set (396 to 427 MB), because the runtime gives memory back in between. The live heap at the end is 169 to 177 MB.
- The container figure peaks during the title scoring of a `searchCpes` (about 16 chunks of garbage on top of the live title set): 504 to 528 MB in a snapshot after the warm searches, and up to 652 MB (no limit) or 509 MB (`1GiB`) when sampled. `GOMEMLIMIT=1GiB` is far above the live heap, so it does not bind here; the differences between the `off` and `1GiB` runs are GC timing, not the limit.
- **Stop conditions (design D4):** CPE container memory with the full LRU above 512 MB: **met** (528 MB and 652 MB without the limit; 504 MB and 509 MB with it, which sits on the line). A warm `searchCpes` above 1 s with the limit set: not met (0.82 to 0.86 s in the unsampled run).
