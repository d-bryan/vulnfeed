# Full real ingests: the `vulnfeed-test` project

`deploy/tests/` runs whole, real ingests (TEST-019's route) on a compose
project of their own, `vulnfeed-test`, so a change can confirm what only real
upstream data shows: every artifact unpacks, every item loads, and how much
time, memory and disk that takes. It never shares anything with
`vulnfeed-local` (your deployment) or `vulnfeed-e2e` (`make e2e`):

| | `vulnfeed-test` |
|---|---|
| Compose files | `deploy/compose.yaml` plus the override `deploy/tests/compose.yaml`, so every service setting, the container hardening included, is the deployment's |
| Images | `localhost/vulnfeed:test` and `localhost/vulnfeed-ingest:test`, built from the repository's `Dockerfile` (base images pinned by digest there) |
| API | `127.0.0.1:18080` only (`VULNFEED_TEST_PORT` changes the port; 8080 is refused) |
| Data | the volume `vulnfeed-test_vfdata` (`storage.dir`), removed at the end |
| Settings | no passwords: the deployment needs none. Only `compare.sh` writes throwaway `test-only-…` passwords, for an old ref's PostgreSQL, in a temporary env file |

**It reaches the real network.** The ingests download the upstream feeds
(GHCR artifacts, vendor files, GitHub), as `vulnfeed ingest` does in
production.

## Run it

From the repository root, with Podman (or Docker: `COMPOSE="docker compose"`):

```sh
make full-ingest                              # ingest cve, then cpe (every default feed)
make full-ingest SOURCES="oval msrc"          # other sources, in order
deploy/tests/full-ingest.sh "cve --feed nvd"  # one argument list per run, flags included
deploy/tests/full-ingest.sh --keep cve        # leave the stack up afterwards
deploy/tests/full-ingest.sh --down            # remove a kept stack and its volume
```

The script:

1. refuses to start if the project or its `vulnfeed-test_vfdata` volume
   already exists (a kept stack holds its own data and settings; remove it
   with `--down`) or if the port is taken;
2. builds the two `:test` images and starts `serve` only;
3. runs each ingest with `compose run --rm`, sampling the container's cgroup
   `memory.peak` and its `/tmp` use every 5 s (`--interval` changes it);
4. prints, per run, the exit code, the time, the peak `memory.peak` and
   `anon`, and the peak `/tmp`, one line per item (loaded with its duration,
   or failed with its error) and a warning if any archive entry was refused as an insecure file path;
5. prints the size under `storage.dir` of every source loaded (`cve`, `cpe`,
   `oval`, `msrc`), in all and per item (feed, release, or `msrc`), with `du`
   of the `vfdata` volume through a read-only container of the ingest image,
   then `GET /v1/sources`. An item's size includes the previous generation,
   if any, kept for readers still on it;
6. removes the project with its volume (`down -v`) and its two `:test`
   images, unless `--keep`; the build cache stays.

Logs, samples and the `/v1/sources` answer stay in a temporary directory whose
path it prints last. The settings file is `deploy/config.yaml` (the
defaults) unless `VULNFEED_CONFIG_FILE` names another, relative to `deploy/`.
`--keep` writes the run's env file to `deploy/tests/.env` (git-ignored), so the
stack can be reached with:

```sh
podman compose -p vulnfeed-test -f deploy/compose.yaml -f deploy/tests/compose.yaml \
  --env-file deploy/tests/.env ps
```

## What a full run costs

Measured on 2026-11-27 (`harden-ingest-fetch` `measurements.md`), on a
Podman machine with 8 vCPUs and 12 GiB of memory, with the default feeds:

| Run | Time | Peak memory (cgroup `memory.peak`) | Peak `/tmp` in the container | Database afterwards |
|---|---|---|---|---|
| `ingest cve` (7 feeds; `jvn` off) | about 22 min | 6.5 GiB | 10.2 GiB | 7.3 GB (`cve`) |
| `ingest cpe` (`nvd`, `vuls`; `jvn` off) | about 6.5 min | 8.7 GiB | 8.7 GiB | 0.9 GB (`cpe`) |
| build and start | about 30 s with a warm build cache | | | |

`memory.peak` also counts the page cache of what ingest writes under `/tmp`;
the process itself peaked at 4.8 GiB for `cpe` in `add-cpe-module`'s
measurement. The script prints the cgroup's anonymous memory (`anon`) beside
it. Earlier full runs of the other sources (TEST-019): `ingest oval` about
6.5 min, 3.8 GB and a 6.7 GiB peak; `ingest msrc` a few seconds and 80 MB.

Measured again on 2026-11-28 (`bound-ingest-memory` `measurements.md`), on
the same 8 vCPUs with 16 GiB, with `ingest`'s soft memory limit
(`GOMEMLIMIT=8GiB`) and the smaller SLES 15 load:

| Run | Time | Peak `anon` | Peak `memory.peak` | Peak `/tmp` | Database afterwards |
|---|---|---|---|---|---|
| `ingest oval` (18 releases) | about 6.5 min (380 s) | 4.9 GiB (6.8 GiB before) | 4.9 GiB | 0 | 3.8 GB (`oval`) |
| `ingest all` (cve, cpe, oval, msrc) | about 34.5 min (2,065 s) | 7.65 GiB, during SLES 15 | 9.5 GiB | 10.2 GiB | 12.1 GB in all |

Before the limit, a full `ingest all` was killed for memory at 10.4 GiB on a
12 GiB machine: Go let the heap grow toward twice its live data. With it,
`ingest all` stays under the 8 GiB limit, which then fit 12 GiB beside
PostgreSQL (phase 4 has no database; its figures are below). `VULNFEED_INGEST_GOMEMLIMIT` changes it (`deploy/README.md`).

Measured on 2026-12-05 (owned-sqlite-storage phase 2, `oval` on
`storage.dir`), on a Podman machine with 8 vCPUs and 14.9 GiB, with the
default 18 releases and `GOMEMLIMIT=8GiB` (`make full-ingest SOURCES=oval`):

| Run | Time | Peak `anon` | Peak `memory.peak` | Peak `/tmp` | `storage.dir` afterwards |
|---|---|---|---|---|---|
| `ingest oval` (18 releases) | about 5 min (301 s) | 4.98 GiB, during SLES 15 | 6.75 GiB | 0 | 3.2 GB (`oval`; SLES 15 1.1 GB, SLES 12 372 MB, each Debian 308 MB, Ubuntu 22.04 305 MB and 24.04 254 MB, Red Hat 9 166 MB, the other twelve 1.7 to 107 MB) |

Every item loaded. `memory.peak` is higher than `anon` because it also
counts the page cache of the SQLite files ingest writes; the process stays
under the 8 GiB limit. The capture of the published source records, which
the SUSE and Oracle builds now also hold while they run, left the peak
about where it was on PostgreSQL (4.9 GiB). Each item's size is one
generation, as this was its first load; after a reload the previous
generation stays beside the new one, for readers still on it, so plan for
up to twice these sizes.

Measured on 2026-12-05 (owned-sqlite-storage phase 3, `cpe` on
`storage.dir`), on the same Podman machine (8 vCPUs, 14.9 GiB), with the
default feeds and `GOMEMLIMIT=8GiB` (`deploy/tests/full-ingest.sh --keep cpe`,
which is `make full-ingest SOURCES=cpe` with the stack kept afterwards):

| Run | Time | Peak `anon` | Peak `memory.peak` | Peak `/tmp` | `storage.dir` afterwards |
|---|---|---|---|---|---|
| `ingest cpe` (`nvd`, `vuls`; `jvn` off) | 347 s, exit 3: `nvd` failed after 345 s, `vuls` loaded in 0.3 s | 0.93 GiB | 7.36 GiB | 8.71 GiB | 140 KB (`vuls` only) |

**This is not a full load, and today's 6.5 min, 4.8 GiB and 0.9 GB (above)
have no comparable figure yet.** `nvd` fetched in full (about 5 min 15 s,
the two GHCR artifacts), then failed about 30 s into conversion on one CPE
of 2,123,952: `cpe:2.3:a:hucommerce:magyar_kiegészítések_woocommerce_webáruházakhoz:…`.
go-cpe escapes a non-ASCII WFN value byte by byte, so its converted product
and formatted string are not valid UTF-8 (its title and URI are; earlier
text here said the title too), which the build measured here refused
(`the product is not valid UTF-8`). The pre-phase-3 build fails the same
feed on the same data and keeps its earlier rows, as PostgreSQL refuses the
row (`invalid byte sequence for encoding "UTF8": 0xc3 0x5c`; `compare.sh`'s
old-side ingests, below); the build measured here kept the earlier
generation. **Decided by the owner on 2026-12-05: skip and count.** The load
now skips a row whose converted values hold a NUL byte or are not valid
UTF-8, logs one warning with the count and up to three examples, and puts
the count in its `cpe rows stored` summary line (`skipped_unstorable`), as
oval's CVE-form check does; every other row loads, and an item whose every
row is skipped still fails. The count goes to the load log only, not to the
status record or `GET /v1/sources`: the owner deferred a status field on
2026-12-05, to a follow-up change covering every source's skip counts. This
departs from default A, since a load that failed
before now succeeds without that row. The run above predates the decision,
so a full `ingest cpe` measurement and a `compare.sh` with `nvd` on the
build that skips were still to be taken; phase 4's runs (below) took them:
`nvd` loads 2,124,047 rows with `skipped_unstorable` 1. A
count over the whole feed, with go-cpe's fetcher and converter outside the
container, found that one row and no other. The peak `anon` covers the
fetch and the first chunks only; the goroutine-leak reading (the earlier
4.8 GiB peak coming from upstream's 25-entry `ConvertToModels` calls) is
neither borne out nor refuted by this run, and stays UNVERIFIED.

An off-tree experiment, not this build: a scratch copy of the phase 3 code
in which that one refusal skips the row instead of failing the item, run
on the host (macOS, 18 threads, `GOMEMLIMIT=8GiB`) as `vulnfeed ingest cpe
--feed nvd`. It loaded the other 2,123,951 rows and published in 707 s
(11 min 47 s, most of it the two GHCR fetches over the host's network), at a
maximum resident set of 1.27 GiB (`/usr/bin/time -l`), into one 522 MiB
generation (`cpe/nvd`), against 0.9 GB in PostgreSQL before. Host RSS is not
the container's cgroup `anon`, so this is an indication only: the full load
stays far under the 8 GiB limit and under the earlier 4.8 GiB process peak,
which fits the goroutine-leak reading but does not prove it (no heap or
goroutine profile was taken).

Readiness cost, measured on the same kept stack (`vuls` published, `nvd`
never published, every other source never loaded), 500 sequential requests
each from the host:

| Configuration | `/readyz` median / p95 | `/v1/sources` median / p95 |
|---|---|---|
| `nvd` and `vuls` enabled, `jvn` off | 0.90 / 1.05 ms | 1.54 / 1.91 ms |
| all three enabled (a second `serve` with `VULNFEED_SOURCES_CPE_JVN=true`) | 0.94 / 1.16 ms | 1.54 / 1.88 ms |

Both open each configured item's `CURRENT` (and a published generation's
`meta`) on every request; with cpe's feeds added the cost stays about 1 ms
and 1.5 ms, and the third feed adds no measurable time. `jvn` itself could
not be loaded for this: its fetch from jvndb.jvn.jp timed out after 13.5 min
(`Timeout Fetching JVN`), so `jvn` was measured never published. `GET
/healthz` took 0.58 ms median on the same stack. This `SOURCES=cpe` run
printed no PostgreSQL schema sizes: it left no `cve` or `meta` schema to
size.

Measured on 2026-12-05 (owned-sqlite-storage phase 4: every source on
`storage.dir`, no PostgreSQL, `modernc.org/sqlite`; working tree on
`9ffca13`), on the same Podman machine (8 vCPUs, 14.9 GiB), with the
default feeds and releases and `GOMEMLIMIT=8GiB` (`make full-ingest
SOURCES=cve`, then `deploy/tests/full-ingest.sh --keep all`, TEST-019):

| Run | Time | Peak `anon` | Peak `memory.peak` | Peak `/tmp` | `storage.dir` afterwards |
|---|---|---|---|---|---|
| `ingest cve` (7 feeds; `jvn` off) | 476 s (7 min 56 s): `nvd` 2 min 4 s, `vulncheck` 3 min 11 s, `euvd` 1 min 12 s, `mitre` 1 min 21 s, the other three under 7 s each | 1.16 GiB | 12.11 GiB | 10.41 GiB | 8.1 GiB (`cve`) |
| `ingest all` (cve, cpe, 18 OVAL releases, msrc) | 1,158 s (19 min 18 s): `cve` about 478 s, `cpe` 369 s (`nvd` 6 min 9 s), `oval` 307 s (SLES 15 47 s, Debian 13 50 s), `msrc` 4 s | 5.70 GiB, during SLES 15 (`cve` 1.08 GiB, `cpe` 1.23 GiB) | 12.41 GiB | 10.41 GiB | 11.7 GiB in all (below) |

Every enabled item loaded in both runs. `ingest all`'s `cpe nvd` stored
2,124,047 rows and logged `skipped_unstorable` 1, the `hucommerce` CPE
(the owner's skip and count); `vuls` stored 506 rows, none skipped.
`memory.peak` is near the machine's size because it counts the page cache
of what ingest unpacks under `/tmp` and writes as SQLite files; the process
itself (`anon`) peaks at 5.70 GiB, against 7.65 GiB on PostgreSQL
(2026-11-28), and `cpe` at 1.23 GiB against 4.36 GiB.

`storage.dir` after `ingest all`, `du -sk` of the volume (one generation per
item, as each was a first load; after a reload the previous generation stays
beside the new one for readers still on it, so plan for up to twice these):

| Source | Size | Per item |
|---|---|---|
| `cve` | 8,446,304 KiB (8.1 GiB) | `nvd` 3.0 GiB, `vulncheck` 2.8 GiB, `mitre` 1.7 GiB, `euvd` 439 MiB, `cisco` 175 MiB, `fortinet` 5.5 MiB, `paloalto` 2.8 MiB |
| `oval` | 3,182,032 KiB (3.0 GiB) | SLES 15 1.1 GiB, Debian 13 445 MiB, SLES 12 372 MiB, Ubuntu 22.04 305 MiB and 24.04 254 MiB, Red Hat 9 168 MiB, openSUSE Leap 16.0 107 MiB, the other eleven 1.7 to 97 MiB |
| `cpe` | 534,552 KiB (522 MiB) | `nvd` 522 MiB, `vuls` 136 KiB |
| `msrc` | 110,828 KiB (108 MiB) | |
| in all (with `status/`) | 12,273,736 KiB: 11,986 MiB, 11.7 GiB | |

On PostgreSQL the four schemas held 12,071 MiB (2026-11-28: `cve` 7,289,
`cpe` 914, `oval` 3,788, `msrc` 80, as `pg_size_pretty` prints them, in
MiB), so the files take 85 MiB (0.7 %) less in all: `cve` more (8,248 MiB
against 7,289), `cpe` and `oval` less.

TEST-019 on the kept `ingest all` stack, from the host, one request at a
time (`deploy/tests/latency.sh`, nearest-rank percentiles of curl's
`time_total`):

| Measure | Target | Result | |
|---|---|---|---|
| `ingest cve` | under 11 min (half of 22) | 476 s (7 min 56 s) standalone; about 478 s inside `ingest all` | pass |
| `ingest cve` peak `anon` | under the 8 GiB `GOMEMLIMIT` | 1.16 GiB (`memory.peak` 12.11 GiB with the page cache) | pass |
| `storage.dir` in all | under 12.1 GB (12,071 MiB on PostgreSQL) | 11,986 MiB | pass, by 0.7 % |
| `getCve` p95, all feeds loaded | at most 10 ms | 2,000 IDs sampled (seed 5) from the 439,178 of `listCveIds`: p50 2.37 ms, p95 3.57 ms the first time; p50 1.44 ms, p95 2.09 ms repeated; every answer 200 | pass |
| `listOvalByPackage` p95 | at most 10 ms | 2,000 (release, package) pairs sampled (seed 5) from 8,915, across all 18 releases (from the `listOvalByCve` answers for 2,000 (release, CVE) pairs of the first 200 advisory pages of each release, and Alpine's secdb package names): p50 1.81 ms, p95 7.57 ms the first time; p50 1.83 ms, p95 7.51 ms repeated; every answer 200 | pass |
| `serve` peak memory after the latency runs and one build of every list | under 195 MB (156 MB plus 25 %) | **MISS, accepted by the owner** (2026-12-05): 294 MB on a fresh `serve` with the CVE lists and the latency runs, 737 MB with the CPE lists too; 3,370 MB cgroup `memory.peak` (1,651 MB process peak) on the stack's own `serve` (below). The baseline-equivalent set fits: 179.7 MB `podman stats`, 192.3 MB `memory.peak` | **MISS, accepted by the owner** |
| `/readyz`, 28 items enabled (`jvn` off for `cve` and `cpe`) | none (recorded) | p50 0.91 ms, p95 1.25 ms over 200 | |
| `/v1/sources`, 28 items enabled | none (recorded) | p50 4.35 ms, p95 4.73 ms over 200 | |
| `/readyz`, all 30 items (a second `serve` with `VULNFEED_SOURCES_CVE_JVN=true` and `VULNFEED_SOURCES_CPE_JVN=true`, both never loaded) | none (recorded) | p50 0.88 ms, p95 1.06 ms over 200 | |
| `/v1/sources`, all 30 items | none (recorded) | p50 4.38 ms, p95 4.93 ms over 200 | |

`serve` memory, read from the container's cgroup (`memory.peak`,
`memory.current` and `memory.stat` through `podman machine ssh`) and the
process's `/proc/<pid>/status` (`VmHWM`, `RssAnon`):

- **The stack's own `serve`**, after a full `listCveIds` walk (8,779 pages),
  the OVAL request-list walks (up to 200 advisory pages per release and
  2,000 `listOvalByCve`), both latency runs twice, every CVE list, seven
  CPE-matching lists, the CPE vendor/product, title and seven pair lists,
  and the readiness runs: cgroup `memory.peak` 3,370 MB, of which about
  2,480 MB is page cache of the SQLite files `serve` read (`file`,
  reclaimable); `anon` 966 MB after the walks, 350 MB after the latency
  runs, 434 MB after the CVE lists, 868 MB after the CPE lists; process
  `VmHWM` 1,651 MB. On PostgreSQL the files' pages were the database's, so
  this cache is new in `serve`'s cgroup.
- **A fresh `serve`** (`compose run` in the same project, on 18081, the same
  volume), in the order of the 155.8 MB figure (`speed-up-cpe-matching`:
  the seven CPE lists, then the ID list and the four advisory lists, read
  with `podman stats`): 179.7 MB `podman stats`, 192.3 MB `memory.peak`,
  so that set alone is within 195 MB. Then 2,000 `getCve`: 206.1 MB peak;
  then 2,000 `listOvalByPackage`: 294.0 MB peak (`anon` 274.9 MB); then the
  CPE vendor/product, title and three pair lists: 736.7 MB peak (`anon`
  586.1 MB). Its `file` stays at 12.5 MB only because the stack's `serve`
  had already been charged for the files' pages.
- **The same fresh run with `GOMEMLIMIT=192MiB`** (environment, this run
  only): 188.8 MB after the CVE lists, 279.7 MB after the OVAL latency run
  and 412.7 MB after the CPE lists. The OVAL run's growth (about 70 MB) is
  not Go garbage, which fits SQLite's per-connection page caches (default
  2 MiB, 4 connections per open generation, 18 OVAL releases) outside Go's
  limit; that reading is UNVERIFIED (no heap profile was taken).

The brief's one retry, the Reader's `_pragma=cache_size(-N)` lowered, could
not be run: the Reader's URI is fixed in code (`mode=ro&immutable=1`,
`internal/store/reader.go`) and no setting or environment variable reaches
it, and this measurement changes no Go code. The `serve` memory target is
missed. **The owner accepted it as measured on 2026-12-05:** "accept this
speed and the cache as it is; if it becomes a performance issue later, come
back to it." The baseline-equivalent set (the CVE ID list, the four
advisory lists and the seven CPE lists) is 179.7 MB `podman stats`,
192.3 MB `memory.peak`, which fits. There is no crash risk: `serve` has no
`mem_limit`, and its `GOMEMLIMIT` is a soft 1GiB. The specified follow-up,
for a deployment with a hard memory limit or a performance problem, is an
explicit smaller `cache_size` on the Reader's read-only open
(`internal/store/reader.go`), then this measurement again (the spec's
follow-ups after phase 4).

The machine needs room for the largest of these at once: an ingest
container's peak memory beside `serve`, and `storage.dir` (with a second
generation of the item being reloaded) plus the largest unpacked artifact on
disk.

## Comparisons: `compare.sh`

`deploy/tests/compare.sh <old-git-ref> msrc|oval|cpe|cve` checks that the working
tree answers one source's operations byte for byte as an older build does,
on real data. It runs on the same `vulnfeed-test` project, sequentially, and
never touches the working tree or the branch. The old ref is the commit
before the source moved (for `oval`, `d10a3f3`, before
owned-sqlite-storage phase 2; for `cpe`, `64b8220`, before phase 3; for
`cve`, `dc6c406`, before phase 4, which is also the old ref
that re-checks `msrc`, `oval` and `cpe` across phase 4's driver switch), never a branch that already holds the move.
Every mode needs the owner's `vulnfeed-local` stack down, because
`deploy/compose.yaml` pins its container names.

### `msrc`

1. it extracts `<old-git-ref>` with `git archive` into a directory under
   `build/` and builds that tree's images as `:cmp-old`, and the working
   tree's as `:cmp-new` (a ref from before the monorepo migration is archived
   from the repository root, a later ref from `server/`);
2. it resolves `main` of windows-vuln-feed to a commit and pins
   `sources.msrc.ref` to it for both builds, through a settings file;
3. it downloads the two data files at that commit and samples 2,000 CVE IDs
   and 2,000 KB IDs with seed 5 (a Park-Miller generator written out in awk,
   so the sample depends on the commit only), from the IDs in the API's
   forms only, since any other ID is 422 on both sides;
4. for the old build, then the new one, it starts the stack, runs
   `ingest msrc`, requests `getMsrcVulnerability` for the CVE IDs and
   `getKbSupersedence` for the KB IDs, keeps each response's status and
   body, and runs `down -v`;
5. it counts the requests whose status or body differ, and exits 0 only when
   none does.

It reaches the real network (GitHub's API and raw files, and the ingests).
`COMPARE_SAMPLE` changes the sample size, for a quick trial.

```sh
deploy/tests/compare.sh 960d501 msrc
```

| Date | Old ref | New | MSRC commit | CVE IDs | KB IDs | Requests that differ |
|---|---|---|---|---|---|---|
| 2026-12-04 | `960d501` | local `staging` with phase 1, from a worktree (commit not recorded) | `d51f68b63d527efff30c8b9e55873ee3e25d7841` | 2,000 | 2,000 | 0 of 4,000 |
| 2026-12-05 (ingests at 10:42Z, old, and 10:43Z, new) | `dc6c406` | working tree on `9ffca13` (phase 4: no PostgreSQL, `modernc.org/sqlite`) | `816692a6978a0136c954091c1f371bf8d7be1055` | 2,000 | 2,000 | 0 of 4,000 |

### `oval`

1. as `msrc`, it extracts and builds both trees;
2. a settings file pins `sources.oval` to one release per family, from
   `COMPARE_OVAL_RELEASES` (default `debian=12 ubuntu=24.04 alpine=3.24
   redhat=9 oracle=9 amazon=2023 fedora=45 suse.suse-enterprise-server=15
   suse.opensuse-leap=16.0`); a family it leaves out is off;
3. the old build starts and runs `ingest oval`. From its answers the script
   writes the request list once:
   - `listOvalAdvisories` for each release, every page (`limit=25`, the
     largest page the API allows);
   - 2,000 (release, CVE) pairs, sampled with the same seeded generator from
     the CVE IDs of those pages and, for Alpine, which names no advisories,
     from Alpine's two secdb files;
   - 2,000 (release, package) pairs, sampled from the package names
     (`affectedPackages[].name`) of the old build's `listOvalByCve` answers
     for those CVEs;
   - for a dotless SLES release such as `15`, each request is also made for
     `15.1` to `15.7`. A service pack with no root answers empty on both
     sides;
4. it replays the list on the old build, runs `down -v`, then starts the new
   build, runs `ingest oval` and replays the same list. A package or
   advisories request follows `nextCursor` and is kept as all its pages;
5. it counts the requests whose status or body differ. A package or CVE body
   that differs is compared again after a `jq` canonicalization that sorts,
   by their JSON, the arrays inside a definition whose order is unspecified
   today (`affectedPackages`, `references`, and the advisory's `cves`,
   `bugzillas`, `affectedResolutions` with their `components`, and
   `affectedCpes`), as the parity tests do. The last line is
   `compare: <d> of <n> requests differ (...)`.

OVAL feeds cannot be pinned to a revision, so the two ingests run back to
back and a feed can move between them. On any difference the script lists
every differing request and keeps both sides' responses, the request list,
both ingest logs (with each ingest's start time) and each side's
`GET /v1/sources` in a directory it names. **Before counting a difference,
check it against the feed:** compare the feed file's own timestamp (its
`Last-Modified`, or the generation date inside it) with the two ingest
times. A difference explained by a feed change between the two ingests is
recorded as such in the table; any other difference is a behaviour change
and stops the phase for the owner.

It reaches the real network (Alpine's secdb, and every configured release's
feeds through the ingests).

```sh
deploy/tests/compare.sh d10a3f3 oval
```

| Date | Old ref | New | Releases | Requests | Requests that differ |
|---|---|---|---|---|---|
| 2026-12-05 (ingests at 2026-12-04T23:36Z, old, and 2026-12-05T00:20Z, new) | `d10a3f3` | `7d36e6c` working tree (Go code as `84b8aec`) | the default `COMPARE_OVAL_RELEASES` | 12,892: 16 advisory lists (SLES 15 and 15.1 to 15.7 included), then CVE and package requests from 2,000 (release, CVE) pairs of 109,884 and 2,000 (release, package) pairs of 6,028 | 0; no triage needed |
| 2026-12-05 (ingests at 10:44Z, old, and 11:11Z, new) | `dc6c406` | working tree on `9ffca13` (phase 4: `modernc.org/sqlite`) | the default `COMPARE_OVAL_RELEASES` | 12,157: 16 advisory lists, then CVE and package requests from 2,000 (release, CVE) pairs of 110,379 and 2,000 (release, package) pairs of 5,559 | 0; no triage needed |

Add one row per run, with the date, both refs as commits, the releases, the
count, and the triage of every difference.

### `cpe`

1. as `msrc`, it extracts and builds both trees;
2. a settings file sets `sources.cpe` to the default feeds, `nvd` and
   `vuls` on and `jvn` off, for both builds;
3. right before and right after each side's `ingest cpe`, it records and
   prints the feeds (`<side>-feeds-before.txt`, `<side>-feeds-after.txt`):
   the time, the manifest digests of the two GHCR tags
   go-cpe's `nvd` fetcher reads (`vuls-data-db:vuls-data-raw-nvd-api-cpe`
   and `…-cpematch`) and the SHA-256 of `annotation/vuls.json` on `master`,
   which the `vuls` fetcher reads;
4. the old build starts and runs `ingest cpe`. From its answers the script
   writes the request list once:
   - the walk of `listCpeVendorProducts` at `limit=50`, the largest page;
   - `COMPARE_SAMPLE` (2,000) (vendor, product) pairs sampled with the same
     seeded generator from the distinct pairs of that walk, each a walk of
     `listCpes` at `limit=50`;
   - `COMPARE_SEARCH` (200) `searchCpes` requests at `limit=50`, whose
     title is `"<vendor> <product>"` of the first sampled pairs with the WFN
     backslashes removed (a title over 128 characters is 422 on both sides);
   - `/v1/cpes/nosuch/pair` (an empty page) and
     `/v1/cpes/vendor-products?cursor=!!` (422);
5. it replays the list on the old build, runs `down -v`, then starts the new
   build, runs `ingest cpe` and replays the same list, one request at a
   time, so the two-slot search gate never answers busy. A paged request
   follows `nextCursor` and is kept as all its pages;
6. it counts the requests whose status or body differ, byte for byte, with
   no canonicalization: no CPE array has unspecified order. The last line is
   `compare: <d> of <n> requests differ (...)`, ending with the feeds
   compared (ok on both sides) and those that failed on both, such as
   `CPE feeds compared: vuls (nvd failed on both sides)`. An old side that
   lists no vendor/product pair ends the run with exit 1, since nothing
   would be compared.

An `ingest cpe` that exits 3 (a feed failed, the others loaded) does not end
the run: a feed can hold data that neither build can store. What loaded is
compared, and one more request compares the outcome, the exit code and each
cpe feed's status in `GET /v1/sources`, so a feed that fails on one side only
is a difference, and so is a `/v1/sources` answer that cannot be read on
either side. The failed feed's error is printed for each side. Any other
non-zero exit ends the run.

go-cpe's feeds cannot be pinned (`nvd` fetches GHCR tags by name, `vuls`
the `master` branch), so the two ingests run back to back and a feed can
move between them. On any difference the script keeps the same evidence as
`oval`, plus the four feed records. **Before counting a difference, check
it against the feed:** a digest or SHA-256 that differs between the
records means the feed moved, and the difference is recorded as such if the
moved feed explains it (for example, a pair or entry only one side holds);
any other difference is a behaviour change and stops the phase for the
owner.

It reaches the real network (ghcr.io, raw.githubusercontent.com, and the
ingests' feeds).

```sh
deploy/tests/compare.sh 64b8220 cpe
```

| Date | Old ref | New | Feeds | Requests | Requests that differ |
|---|---|---|---|---|---|
| 2026-12-05 (ingests at 2026-12-05T03:24Z, old, and 03:30Z, new; a first run at 02:55Z stopped when the old ingest exited 3, which led to the partial-ingest rule above) | `64b8220` | working tree on `9880b6f` (phase 3 Go code) | `nvd` and `vuls` | 6: the `vuls` walk (1 page, 1 pair, `golang`/`go`), its `listCpes` walk, 1 search, the 2 bad requests and the outcome | 0. Thin: `nvd` failed on both sides on the same CPE (old: PostgreSQL `invalid byte sequence for encoding "UTF8": 0xc3 0x5c`; new: `the product is not valid UTF-8`, `hucommerce`), so only `vuls`, one pair, was compared; the outcome (exit 3, `nvd` unavailable, `vuls` ok, `jvn` disabled) matched. No triage needed. A comparison with `nvd` waits for the owner's open decision on that row (recommended default: skip and count such rows; spec, phase 3 notes) |
| 2026-12-05 (ingests at 03:45Z, old, and 03:51Z, new), re-run after the feed records and the last line were added | `64b8220` | working tree on `ac71c49` | `nvd` and `vuls` | 6, as above | 0; last line `CPE feeds compared: vuls (nvd failed on both sides)`. Feed records before and after both ingests all equal: `vuls-data-raw-nvd-api-cpe` `sha256:35abe3ef…a839`, `…-cpematch` `sha256:e927e22f…caae`, `vuls.json` `7cdda09b…c27c` |
| 2026-12-05 (ingests at 11:35Z, old, and 11:41Z, new), with `nvd` after the owner's skip-and-count decision | `dc6c406` | working tree on `9ffca13` (phase 4) | `nvd` and `vuls` | 6: the old side's `vuls` walk (1 page, 1 pair, `golang`/`go`), its `listCpes` walk, 1 search, the 2 bad requests and the outcome | 4, the expected, owner-decided departure (skip and count, 2026-12-05), not counted. `nvd` failed on the old side only (exit 3, `the product is not valid UTF-8`, the `hucommerce` CPE) and loaded on the new (exit 0, 2,124,047 rows, `skipped_unstorable` 1, that CPE), so the outcome differs (old `nvd unavailable`, new `nvd ok`; `vuls` ok and `jvn` disabled on both), and the three requests that read `nvd`'s rows on the new side differ: the vendor/product walk (1 pair old, 205,289 new), the `golang`/`go` walk (506 entries old, 895 new) and its search (the new side ranks NVD's titles first). Both walks hold every old entry. The 2 bad requests matched. Feed records before and after both ingests all equal: `vuls-data-raw-nvd-api-cpe` `sha256:e7e361c1…83a5`, `…-cpematch` `sha256:493a6c4b…5878`, `vuls.json` `7cdda09b…c27c`. Last line `CPE feeds compared: vuls` |

### `cve`

As `cpe`, with `ingest cve` and the seven default feeds (`jvn` off); the
script's header has the request list. Right before each side's ingest it
records the five GHCR manifest digests (`nvd`, `vulncheck`, `euvd`, `cisco`,
`paloalto`) and the head commits of `CVEProject/cvelistV5` (`mitre`) and
`vulsio/vuls-data-raw-fortinet` (`fortinet`) in `<side>-feeds.txt`. go-cve's
`mitre` fetcher downloads `main` of cvelistV5 as a tarball, and cvelistV5
moves every few minutes, so the two sides usually load different `mitre`
data. **Before counting a difference, check it against the feed:** a
difference in a CVE whose file (`cves/<year>/<n>xxx/<id>.json`) a cvelistV5
commit between the two recorded heads touched is `mitre` drift (the GitHub
compare endpoint lists the commits, and each commit lists its files; never
clone the repository); a difference on a GHCR feed whose digest differs
between the records is that feed's drift unless shown otherwise. Any other
difference is a behaviour change and stops the phase for the owner.

```sh
deploy/tests/compare.sh dc6c406 cve
```

| Date | Old ref | New | Feeds | Requests | Requests that differ |
|---|---|---|---|---|---|
| 2026-12-05 (ingests at 07:06Z, old, 23 min 21 s, and 08:51Z, new, 8 min 20 s) | `dc6c406` (cve on PostgreSQL) | working tree on `9ffca13` (phase 4) | the seven default feeds, `ok` on both sides | 2,816: the `listCveIds` walk (8,779 pages, 438,937 IDs on the old side), 2,000 `getCve` sampled from it, 40 `getCvesBatch` of 50, 768 `listCveIds?cpe=` and `listCvesByCpe` walks for 200 CPE URIs sampled of 10,931 (each also without its version), the 4 advisory walks, the 2 bad requests and the outcome | 1, `mitre` drift, not counted: the `listCveIds` walk, in which the new side lists 25 IDs more (438,962), every old ID included and none removed. All 25 (`CVE-2026-…`) are among the 32 CVE files that the 9 cvelistV5 commits between the recorded heads touched, `e6a64bb5` (old, 07:06Z) to `e043afa8` (new, 08:51Z). The `paloalto` digest moved too (`sha256:7504196c…089e` to `sha256:7b65a0f6…06a9`), with no `paloalto` request differing; the other four digests and the fortinet head (`d16c8d77`) were equal. Every other request matched, the outcome (exit 0, seven feeds `ok`, `jvn` disabled) included. Last line `CVE feeds compared: cisco euvd fortinet mitre nvd paloalto vulncheck` |
