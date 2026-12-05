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
5. prints each PostgreSQL schema's size, the size of `oval` (in all and per
   release) and `msrc` under `storage.dir` (`du` of the `vfdata` volume,
   through a read-only container of the ingest image), and
   `GET /v1/sources`. `oval` and `msrc` are SQLite files, so they have no
   schema size; an item's size includes the previous generation, which is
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

The machine needs room for the largest of these at once: an ingest
container's peak memory beside PostgreSQL, and the database plus the largest
unpacked artifact on disk.

## Comparisons: `compare.sh`

`deploy/tests/compare.sh <old-git-ref> msrc|oval` checks that the working
tree answers one source's operations byte for byte as an older build does,
on real data. It runs on the same `vulnfeed-test` project, sequentially, and
never touches the working tree or the branch. The old ref is the commit
before the source moved (for `oval`, `d10a3f3`, local `staging` before
owned-sqlite-storage phase 2), never a branch that already holds the move.
Both modes need the owner's `vulnfeed-local` stack down, because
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
