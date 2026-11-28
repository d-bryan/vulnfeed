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
