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
5. prints each PostgreSQL schema's size and `GET /v1/sources`. `msrc` is a
   file under `storage.dir`, so it has no schema size; `/v1/sources` shows
   its commit and state;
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

The machine needs room for the largest of these at once: an ingest
container's peak memory beside PostgreSQL, and the database plus the largest
unpacked artifact on disk.

## Comparisons: `compare.sh`

`deploy/tests/compare.sh <old-git-ref> msrc` checks that the working tree
answers the MSRC operations byte for byte as an older build does, on real
data. It runs on the same `vulnfeed-test` project, sequentially, and never
touches the working tree or the branch:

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
deploy/tests/compare.sh staging msrc
```

| Date | Old ref | New | MSRC commit | CVE IDs | KB IDs | Requests that differ |
|---|---|---|---|---|---|---|
| pending the owner's run | `staging` | `owned-sqlite-storage` working tree | | 2,000 | 2,000 | |

The first row is pending: it needs a machine where the `vulnfeed-test`
project can start, and is added by the owner after the run. Add one row per
run, with the date, both refs as commits, the pinned MSRC commit and the
count.
