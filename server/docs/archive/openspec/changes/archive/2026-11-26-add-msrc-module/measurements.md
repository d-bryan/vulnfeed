# MSRC measurement (TEST-019, NFR-003; design D15)

Measured 2026-11-26 on local compose, project `vulnfeed-local`, with throwaway passwords. The stack was removed afterwards with `down -v`.

- **Host:** Podman machine `default-machine` on macOS. PostgreSQL 18.7 (pinned by digest).
- **Binary:** branch `add-msrc-module` at commit 2036eae (task 9.1), images `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`.
- **Data commit:** `eaf98924d2a791efbf172a16fdf88bf20919e413`, resolved from `sources.msrc.ref` `main`. That commit was also the code pin.

| Figure | Value | How |
|---|---|---|
| First load: resolve, download and load | 3.08 s (item duration); 3.8 s wall for `compose run --rm ingest msrc`, container start included | ingest's `item loaded` log line; wall clock around `compose run` |
| Rows loaded | 40,496 vulnerabilities (574 without a CVE-form ID), 8,086 supersedence entries | `count(*)` |
| `msrc` tables, `pg_total_relation_size` | `vulnerabilities` 76 MB (79,200,256 bytes), `kb_supersedence` 4.9 MB (4,972,544 bytes), `load_meta` 32 kB, `schema_migrations` 24 kB; 80 MB in all | `pg_total_relation_size` per table |
| Ingest container peak memory, first load | 30.8 MB (30,752,768 bytes) | the container cgroup's `memory.peak`, read inside the container after `vulnfeed ingest msrc` exited |
| Second run, unchanged commit (O8) | 0.20 s item duration, 1.0 s wall; peak memory 10.4 MB (10,444,800 bytes); no file downloaded | as above |
| `getMsrcVulnerability` latency, largest record | CVE-2013-3129 (159 products, 67,972-byte response): median 1.4 ms, max 2.1 ms over 10 warm calls | `curl -w '%{time_total}'` against `127.0.0.1:8080`, after one warm-up call |

Notes:
- The resolve, download and load steps are not timed separately: `Load` logs one duration for the item. **UNVERIFIED:** the split between network and database time.
- A first attempt sampled `podman stats` every 0.5 s and read 17 MB. That was too coarse for a 3-second run, so the cgroup's `memory.peak` above replaces it.
- Memory stays bounded by streaming, as design D3 intends: 31 MB at peak for 244 MB of decompressed JSON.
- `/v1/sources` after the runs: `msrc` `ok`, `upstreamVersion` `eaf98924d2a791efbf172a16fdf88bf20919e413`.
