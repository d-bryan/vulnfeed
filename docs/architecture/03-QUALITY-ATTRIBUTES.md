# Quality Attribute Scenarios: vulnerability-feed

Ranked by importance. Contract stability comes first because every spec change ripples into five generated SDKs. Latency is unranked: there is one user and no SLA.

| NFR ID | Attribute | Stimulus | Environment | Response | Measure | Evidence status |
|---|---|---|---|---|---|---|
| NFR-001 | Contract stability | An automated bump moves go-cpe-dictionary to a release with a breaking model change | CI on a bump PR | Mapper golden tests or the spec diff fail; no SDK regenerates until a human changes a DTO on purpose | Zero unintended diffs in `api/` across bump PRs | proposed |
| NFR-002 | SDK generability | A PR adds an endpoint | CI | `openapi-3.0.yaml` regenerates; five SDKs generate and compile; the PR is blocked on any failure | 5 of 5 SDKs compile | proposed |
| NFR-006 | Resilience to missing data | Red Hat stops publishing the RHEL 8 file | `ingest oval` on a laptop | Other releases load; RHEL 8 keeps its old rows and is marked `unavailable`; the run exits with the partial-success code | Row counts for RHEL 8 unchanged; status correct | proposed |
| NFR-003, NFR-004 | Local operability | A new user clones the repo | Docker available | `docker compose up` then `ingest all` gives a working API with no manual DB setup | Full-ingest time, disk and peak ingest memory. CVE (2026-11-25, TEST-019): about 21 min, about 7.1 GiB, 6.3 GiB peak. CPE (2026-11-25): 392 s, 913 MB, 4.79 GiB peak (sampled). MSRC (2026-11-26): 3.1 s, 80 MB, 30.8 MB peak; an unchanged commit 0.2 s. OVAL: TBD (not invented) | partly measured (CVE, CPE, MSRC) |
| NFR-005 | Secure default | User starts `serve` on a laptop on public Wi-Fi | No auth (MVP), default configuration | The API binds 127.0.0.1 (the configurable default) and is unreachable from other hosts | Connection from another host refused | proposed |
| CON-005 | Upstream evolvability | goval-dictionary adds Ubuntu 26.04 | Bump PR | Support needs a version bump plus one config line; no code change | Lines of Go changed: 0 | proposed |
| NFR-007 | Observability | One feed fails during ingest | Laptop | The log line names source, feed, release, URL and error | User can tell a vendor outage from a bug without reading code | proposed |
| NFR-008 | Freshness visibility | Amazon Linux 2 data stops changing | After end of support (2026-06-30) | `/v1/sources` shows `stale` for AL2 | Status correct after the threshold | proposed |

## Explicitly unknown metrics

- Full-ingest wall time, disk and peak memory for OVAL (NFR-003). CVE, CPE and MSRC are measured: see NFR-003 above, `add-cve-module` `measurements.md`, `add-cpe-module` `measurements.md` and `add-msrc-module` `measurements.md`.
- In-memory size of the cached sorted sets (ADR-005), measured 2026-11-25 after a full `ingest cve` (`add-cursor-pagination` `measurements.md`): the 432,430 CVE IDs cost about 48 MB in `serve` (the estimate from counts was 13 MB) and EUVD's 430,284 advisories about 87 MB; with every CVE list cached, plus two CPE lists, `serve` holds about 148 MB. The ID list and the EUVD list each take about 2 s to build on its first request after a load, then about 1 ms per page. CPE lists, read from the CPE rows since `speed-up-cpe-matching` (`measurements.md`):
  - 0.42 s for `cpe:/o:linux:linux_kernel`, which took 114 s through per-CVE reads;
  - 0.89 s for a versioned `linux_kernel` request;
  - 20 to 40 ms for products with a few hundred CVEs.

  With every list and seven CPE lists cached, `serve` holds about 156 MB. Q-010 is answered.

  The `cpe` module's caches, measured after a full `ingest cpe` (`add-cpe-module` `measurements.md`): `serve` holds 379 to 424 MB with every CPE cache built, mostly the 2,093,696 distinct titles that `searchCpes` scores. That is within the owner's 512 MB budget for the CPE caches (`add-cpe-module` O6). The pair list takes 0.42 s on its first request; a search takes 1.42 to 1.44 s on its first request after a load, then at most 0.84 s warm with `title` capped at 128 characters (O7).
- First-page latency on a laptop.

Nothing here is estimated except where it says so. The rest is measured in phases 1 and 2. The stale threshold default is no longer unknown: 168h (Q-001).

## Proposed experiments

| ID | Hypothesis | Method | Pass/fail threshold | Owner |
|---|---|---|---|---|
| EXP-001 (S1) | `search_path` in the DSN isolates each upstream's migrations | Open the three upstream drivers against one Postgres with different `search_path` values; run `MigrateDB()`; list tables per schema | Pass if each upstream's tables appear only in its schema | Dylan |
| EXP-002 (S2) | Huma's generic page schemas and 3.0.3 output generate cleanly | Two paged endpoints, run `spec`, generate one SDK | Pass if schema names are readable and the generator succeeds without errors | Dylan |
| EXP-003 (S3) | SUSE and Fedora feeds load for the configured releases | Run the ported glue for SLES 15 and 12, Leap 16.0 and 15.6, Fedora 45 and 44 | Pass if definitions load for every release | Dylan |
| EXP-004 (S4) | `serve` can read through upstream drivers with a read-only role | Construct `RDBDriver`, call `OpenDB()` only | Pass if queries succeed and no write is attempted | Dylan |
| EXP-005 | Full ingest fits a laptop | Time and measure a full ingest per source | Record the values; replace the TBDs | Dylan |
