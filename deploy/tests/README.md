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
| Data | the volumes `vulnfeed-test_pgdata` and `vulnfeed-test_vfdata`, removed at the end |
| Passwords | new throwaway `test-only-…` values for every run, in a temporary env file |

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

1. refuses to start if the project or its volume already exists (a kept stack
   has other passwords; remove it with `--down`) or if the port is taken;
2. builds the two `:test` images and starts PostgreSQL and `serve`;
3. runs each ingest with `compose run --rm`, sampling the container's cgroup
   `memory.peak` and its `/tmp` use every 5 s (`--interval` changes it);
4. prints, per run, the exit code, the time, the peak memory and `/tmp`, one
   line per item (loaded with its duration, or failed with its error) and a
   warning if any archive entry was refused as an insecure file path;
5. prints each PostgreSQL schema's size (`cve` and `meta`), the size of
   `oval` and `cpe` (in all and per release or feed) and `msrc` under
   `storage.dir` (`du` of the `vfdata` volume, through a read-only container
   of the ingest image), and `GET /v1/sources`. `oval`, `msrc` and `cpe` are
   SQLite files, so they have no schema size; an item's size includes the
   previous generation, if any, kept for readers still on it;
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
`ingest all` stays under the 8 GiB limit, which fits 12 GiB beside
PostgreSQL. `VULNFEED_INGEST_GOMEMLIMIT` changes it (`deploy/README.md`).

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
build that skips are still to be taken. A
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

The machine needs room for the largest of these at once: an ingest
container's peak memory beside PostgreSQL, and the database plus the largest
unpacked artifact on disk.

## Comparisons: `compare.sh`

`deploy/tests/compare.sh <old-git-ref> msrc|oval|cpe` checks that the working
tree answers one source's operations byte for byte as an older build does,
on real data. It runs on the same `vulnfeed-test` project, sequentially, and
never touches the working tree or the branch. The old ref is the commit
before the source moved (for `oval`, `d10a3f3`, local `staging` before
owned-sqlite-storage phase 2; for `cpe`, `64b8220`, before phase 3), never a branch that already holds the move.
Every mode needs the owner's `vulnfeed-local` stack down, because
`deploy/compose.yaml` pins its container names.

### `msrc`

1. it extracts `<old-git-ref>` with `git archive` into a directory under
   `build/` and builds that tree's images as `:cmp-old`, and the working
   tree's as `:cmp-new`;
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
