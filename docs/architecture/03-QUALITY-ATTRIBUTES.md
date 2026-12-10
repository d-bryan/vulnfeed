# Quality Attribute Scenarios: vulnerability-feed

Ranked by importance. Contract stability comes first because every spec change ripples into five generated SDKs. Latency is unranked: there is one user and no SLA.

| NFR ID | Attribute | Stimulus | Environment | Response | Measure | Evidence status |
|---|---|---|---|---|---|---|
| NFR-001 | Contract stability | An automated bump moves go-cpe-dictionary to a release with a breaking model change | CI on a bump PR | Mapper golden tests or the spec diff fail; no SDK regenerates until a human changes a DTO on purpose | Zero unintended diffs in `api/` across bump PRs | proposed |
| NFR-002 | SDK generability | A PR adds an endpoint | CI | `openapi-3.0.yaml` regenerates; five SDKs generate and compile; the PR is blocked on any failure | 5 of 5 SDKs compile | proposed |
| NFR-006 | Resilience to missing data | Red Hat stops publishing the RHEL 8 file | `ingest oval` on a laptop | Other releases load; RHEL 8 keeps its old rows and is marked `unavailable`; the run exits with the partial-success code | Row counts for RHEL 8 unchanged; status correct | proposed |
| NFR-003, NFR-004 | Local operability | A new user clones the repo | Docker available | `docker compose up` then `ingest all` gives a working API with no manual DB setup | Full-ingest time, disk and peak ingest memory. CVE (2026-11-25, TEST-019): about 21 min, about 7.1 GiB, 6.3 GiB peak. CPE (2026-11-25): 392 s, 913 MB, 4.79 GiB peak (sampled). MSRC (2026-11-26): 3.1 s, 80 MB, 30.8 MB peak; an unchanged commit 0.2 s. OVAL (2026-11-26): 6 min 29 s for 18 releases, 3,771 MB, 6.72 GiB peak (sampled). CVE and CPE again (2026-11-27, `harden-ingest-fetch`): 1,315 s and 393 s, 6.53 and 8.71 GiB peak by the cgroup's `memory.peak`, which counts page cache. OVAL and `ingest all` (2026-11-28, `bound-ingest-memory`, 16 GiB machine, `ingest`'s soft `GOMEMLIMIT` 8GiB): `ingest oval` 380 s, 4.90 GiB `anon` peak (6.84 GiB before); `ingest all` exit 0 in 2,065 s, 7.65 GiB `anon` peak, where it was killed at 10.4 GiB on 12 GiB the day before. On SQLite files (2026-12-05, ADR-009, 8 vCPUs, 14.9 GiB): `ingest cve` 476 s, 1.16 GiB `anon` peak; `ingest all` 1,158 s, 5.70 GiB `anon` peak; `storage.dir` 11,986 MiB in all (`02-REQUIREMENTS.md` NFR-003) | measured (CVE, CPE, MSRC, OVAL, all; again on SQLite) |
| NFR-005 | Secure default | User starts `serve` on a laptop on public Wi-Fi | No auth (MVP), default configuration | The API binds 127.0.0.1 (the configurable default) and is unreachable from other hosts | Connection from another host refused | proposed |
| CON-005 | Upstream evolvability | goval-dictionary adds Ubuntu 26.04 | Bump PR | Support needs a version bump plus one config line; no code change | Lines of Go changed: 0 | proposed |
| NFR-007 | Observability | One feed fails during ingest | Laptop | The log line names source, feed, release, URL and error | User can tell a vendor outage from a bug without reading code | proposed |
| NFR-008 | Freshness visibility | A source's load stops succeeding | After the stale threshold | `/v1/sources` shows `stale` for that item. `stale` is measured from the last successful load (`lastSuccessAt`), so data that still loads but no longer changes, such as Amazon Linux 2 after its end of support (2026-06-30), stays `ok` (`add-oval-module` O6; Q-008 open) | Status correct after the threshold | proposed |

## Explicitly unknown metrics

- In-memory size of the cached sorted sets (ADR-005), measured 2026-11-25 after a full `ingest cve` (`add-cursor-pagination` `measurements.md`): the 432,430 CVE IDs cost about 48 MB in `serve` (the estimate from counts was 13 MB) and EUVD's 430,284 advisories about 87 MB; with every CVE list cached, plus two CPE lists, `serve` holds about 148 MB. The ID list and the EUVD list each take about 2 s to build on its first request after a load, then about 1 ms per page. CPE lists, read from the CPE rows since `speed-up-cpe-matching` (`measurements.md`):
  - 0.42 s for `cpe:/o:linux:linux_kernel`, which took 114 s through per-CVE reads;
  - 0.89 s for a versioned `linux_kernel` request;
  - 20 to 40 ms for products with a few hundred CVEs.

  With every list and seven CPE lists cached, `serve` holds about 156 MB. Q-010 is answered.

  The `cpe` module's caches, measured after a full `ingest cpe` (`add-cpe-module` `measurements.md`): `serve` holds 379 to 424 MB with every CPE cache built, mostly the 2,093,696 distinct titles that `searchCpes` scores. That is within the owner's 512 MB budget for the CPE caches (`add-cpe-module` O6). The pair list takes 0.42 s on its first request; a search takes 1.42 to 1.44 s on its first request after a load, then at most 0.84 s warm with `title` capped at 128 characters (O7). A later run with the 128 largest pair lists built, and the container's peak while a search scores the titles, is in `02-REQUIREMENTS.md` NFR-003 (`harden-deployment-config`).

  The `oval` module's advisory lists, measured after a full `ingest oval` (`add-oval-module` `measurements.md`, 2026-11-26): the 30 lists hold 368,143 advisories, about 111.4 MB of live data, under the 128 MB gate (O10); `serve`'s container reaches about 640 MB once every list is built (recorded, not gated). The package pages cache nothing (O9). SLES 15.7's list takes 0.62 s on its first request, then 0.8 to 1.2 ms per page.
- First-page latency on a laptop.

Nothing here is estimated except where it says so. Full-ingest time, disk and peak memory are measured for every source (NFR-003). The rest is measured in phases 1 and 2. The stale threshold default is no longer unknown: 168h (Q-001).

## Proposed experiments

| ID | Hypothesis | Method | Pass/fail threshold | Owner |
|---|---|---|---|---|
| EXP-001 (TEST-001; ran 2026-11-24, retired with PostgreSQL, ADR-009) | `search_path` in the DSN isolates each upstream's migrations | Open the three upstream drivers against one Postgres with different `search_path` values; run `MigrateDB()`; list tables per schema | Pass if each upstream's tables appear only in its schema | Dylan |
| EXP-002 (TEST-002) | Huma's generic page schemas and 3.0.3 output generate cleanly | Two paged endpoints, run `spec`, generate one SDK | Pass if schema names are readable and the generator succeeds without errors | Dylan |
| EXP-003 (TEST-003) | SUSE and Fedora feeds load for the configured releases | Run the ported glue for SLES 15 and 12, Leap 16.0 and 15.6, Fedora 45 and 44 | Pass if definitions load for every release | Dylan |
| EXP-004 (TEST-004; ran 2026-11-24, retired with the last upstream driver, ADR-009) | `serve` can read through upstream drivers with a read-only role | Construct `RDBDriver`, call `OpenDB()` only | Pass if queries succeed and no write is attempted | Dylan |
| EXP-005 | Full ingest fits a laptop | Time and measure a full ingest per source | Record the values; replace the TBDs | Dylan |
