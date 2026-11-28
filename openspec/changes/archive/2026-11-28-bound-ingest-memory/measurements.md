# Measurements: bound-ingest-memory (TEST-019, NFR-003)

Design D5. Each run is `make full-ingest` on the `vulnfeed-test` project (`deploy/tests/full-ingest.sh`): its own `:test` images built from the worktree, PostgreSQL 18.7 and serve in the same project, the settings file `deploy/config.yaml` (as committed in `22e5e0f`: the default 18 oval releases, `jvn` off), cgroup `memory.peak` and `anon` sampled every 5 s.

- **Machine:** Podman machine `default-machine` on macOS, 8 vCPUs, **16 GiB** (14.9 GiB reported by `podman machine list`, 14,833 MiB by `free -m`). The owner resized it from 12 GiB on 2026-11-28 after the kill below; NFR-003's earlier figures are from the 12 GiB machine.
- **The kill this change answers:** 2026-11-27, `make sync` (`ingest all`) on `vulnfeed-local`, 12 GiB machine: `Out of memory: Killed process … (vulnfeed) total-vm:12215300kB, anon-rss:10858056kB`, global OOM, during the SLES 15 service pack inserts.

## 1.1 Baseline: before the change

Images built from `1506a2d` (planning only; code as `22e5e0f`), 2026-11-28 06:34 to 06:41 UTC. `make full-ingest SOURCES=oval`.

| What | Value |
|---|---|
| Exit | 0; all 18 items `ok`, `v0.15.3` |
| Whole run | 402 s |
| Peak `anon` | **6.84 GiB** |
| Peak `memory.peak` | 6.85 GiB |
| Peak `/tmp` | 0.00 GiB |
| `suse-enterprise-server/15` | 1 min 52.5 s |
| `suse-enterprise-server/12` | 34.6 s |
| `oval` schema | 3,788 MB |

Item times: debian/13 12.5 s, debian/12 12.6 s, ubuntu/24.04 36.8 s, ubuntu/22.04 22.5 s, alpine/3.24 1.8 s, alpine/3.23 1.6 s, redhat/9 33.6 s, redhat/8 16.9 s, oracle/10 9.4 s, oracle/9 8.1 s, amazon/2023 2.9 s, amazon/2 44.3 s, fedora/45 5.2 s, fedora/44 30.6 s, SLES 15 1 min 52.5 s, SLES 12 34.6 s, opensuse-leap/16.0 8.2 s, opensuse-leap/15.6 6.8 s.

As in TEST-019 (2026-11-26: 6.72 GiB, 6 min 29 s), a standalone `ingest oval` stays near 7 GiB; the 10.4 GiB of the kill came from `ingest all`.

## 5.1 After the change

Images built from `5e93265` (tasks 2.2, 3.2 and 4.2 in: roots dropped once stored, SUSE raw XML dropped once parsed, `GOMEMLIMIT=8GiB` from compose), 2026-11-28 06:42 to 07:22 UTC, same machine and settings file.

### Standalone `ingest oval` (`make full-ingest SOURCES=oval`)

| What | Before (1.1) | After |
|---|---|---|
| Exit | 0, 18 `ok` | 0, 18 `ok` |
| Whole run | 402 s | 380 s |
| Peak `anon` | 6.84 GiB | **4.90 GiB** (−1.94 GiB, −28 %) |
| Peak `memory.peak` | 6.85 GiB | 4.91 GiB |
| `suse-enterprise-server/15` | 1 min 52.5 s | 1 min 50.1 s |
| `suse-enterprise-server/12` | 34.6 s | 34.5 s |
| `oval` schema | 3,788 MB | 3,788 MB |

The SLES 15 peak is lower and the item no slower, so the D2 and D3 trims cost nothing measurable. The standalone run does not reach the 8 GiB limit, so the drop is the trims' alone.

### Full `ingest all` (`make full-ingest SOURCES=all`)

One `ingest all` container: 7 `cve` feeds (`jvn` off), 2 `cpe` feeds, 18 oval releases, `msrc`.

| What | Value |
|---|---|
| Exit | **0**; all 28 enabled items `ok` (`cve/jvn` and `cpe/jvn` `disabled`) |
| Whole run | 2,065 s (34 min 25 s) |
| Peak `anon` | **7.65 GiB**, at t = 1,908 s, inside the SLES 15 load |
| Peak `memory.peak` | 9.53 GiB (includes the page cache of `/tmp`) |
| Peak `/tmp` | 10.21 GiB (during `cve`) |
| Schemas | `cve` 7,289 MB, `cpe` 914 MB, `oval` 3,788 MB, `msrc` 80 MB |

Peak `anon` per source, from the 5 s samples split at the item boundaries: `cve` 1.41 GiB, `cpe` 4.36 GiB, `oval` 7.65 GiB (SLES 15), `msrc` within oval's tail.

Item times: cve nvd 4 min 56 s, vulncheck 6 min 32 s, euvd 1 min 48 s, cisco 13.5 s, paloalto 1.4 s, mitre 8 min 9 s, fortinet 1.8 s; cpe nvd 6 min 20 s, vuls 0.6 s; oval as standalone within a few seconds each, SLES 15 1 min 53.0 s, SLES 12 35.9 s; msrc 3.9 s (commit `51c370b13e4e`).

### Checks (spec scenarios)

- **"SLES 15 peak memory"** (oval-source): after 4.90 GiB, not above the 6.84 GiB before. Passes.
- **"Full sync fits the measured machine"** (local-deployment): exit 0, peak `anon` 7.65 GiB, at most 9 GiB. Passes. With PostgreSQL beside it, this fits the 12 GiB machine that the unbounded run (10.4 GiB `anon`) did not.

### Reading

Inside `ingest all`, SLES 15 peaks 2.75 GiB above its standalone 4.90 GiB, because the heap carries what `cve` and `cpe` left (cpe ended at 4.36 GiB). The peak stays under the 8 GiB soft limit: the limit made the collector work near it, and the SLES 15 item still took 1 min 53 s, as standalone. This is design D1's case, and it confirms the reading of the kill: the margin above the live heap was garbage the default pacer allowed.
