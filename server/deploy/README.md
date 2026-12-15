# Running vulnfeed locally

Two ways to run it (NFR-004): compose, or the `vulnfeed` binary on its own.
Neither needs a database server: all data is SQLite files under one
directory, `storage.dir`, which `ingest` writes and `serve` reads. Commands
below run from the repository root. Podman users type `podman compose`;
Docker users type `docker compose`.

`storage.dir` (compose: the `vfdata` volume) must be on local disk, not a
network filesystem: the ingest lock and SQLite's file locking are unreliable
there. Upgrading from a release that kept data in PostgreSQL? See
[Upgrading from PostgreSQL](#upgrading-from-postgresql).

Without a checkout, `compose.published.yaml` runs the released images
(`ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest`, at the
release's tag) with the same services, settings and variables as `compose.yaml`,
but no settings file and no build; the README's quick start uses it. From a
checkout, `VULNFEED_IMAGE` and `VULNFEED_INGEST_IMAGE` point
`deploy/compose.yaml` at other images, such as those; unset, it builds and
runs `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`.

## With compose

1. Start the API. Every setting has a default, so no `deploy/.env` is needed;
   copy `deploy/.env.example` to `deploy/.env` only to change one (the
   publish address and port, `stale_after`, the memory limits, the proxy or
   the settings file).

   ```sh
   podman compose -f deploy/compose.yaml up --build -d
   ```

2. Check it:

   ```sh
   curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
   curl http://127.0.0.1:8080/readyz    # {"status":"ready"} once serve reads storage.dir
   ```

3. Load data. The `cve`, `cpe`, `oval` and `msrc` sources are available:

   ```sh
   podman compose -f deploy/compose.yaml run --rm ingest cve                   # every enabled CVE feed
   podman compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto   # one feed (about 2 MB)
   podman compose -f deploy/compose.yaml run --rm ingest cpe --feed vuls       # one CPE feed (one small file)
   podman compose -f deploy/compose.yaml run --rm ingest oval --family alpine --release 3.24   # one OVAL release
   podman compose -f deploy/compose.yaml run --rm ingest msrc                  # Microsoft data (about 11 MB)
   podman compose -f deploy/compose.yaml run --rm ingest all
   ```

   The CVE feeds are `nvd`, `vulncheck`, `euvd`, `cisco`, `paloalto`,
   `mitre`, `fortinet` and `jvn` (`jvn` is off by default). Each feed is
   stored as a SQLite file under `storage.dir` (`cve/<feed>/`), and every run
   reloads it whole: a feed that fails to load keeps its previous load and
   shows as `unavailable`. A full `ingest cve` downloads about 2.7 GB from
   GHCR plus the CVE Program's `cvelistV5` archive (about 210 MB), so it
   needs network access and takes a while: 476 s (7 min 56 s) on a Podman
   machine with 8 vCPUs and 14.9 GiB, peaking at 1.16 GiB of anonymous memory
   in the ingest container (12.11 GiB cgroup `memory.peak`, which also counts
   the page cache of what it unpacks and writes) and leaving 8.1 GiB
   (8,248 MiB) under `storage.dir` (measured 2026-12-05). Give the Podman
   machine enough memory and disk (`podman machine set --memory`). Records,
   CPE rows and advisory pairs outside the API's forms (an ID that is not a
   CVE ID, such as EUVD's other aliases, or a CPE part other than `a`, `o`
   and `h`) are skipped and counted in the log (`skipped records and CPE
   rows outside the API's forms`), never served. Then:

   ```sh
   curl http://127.0.0.1:8080/v1/cves/CVE-2024-3400
   curl -H 'Content-Type: application/json' -d '{"cveIds":["CVE-2024-3400"]}' \
        http://127.0.0.1:8080/v1/cves/batch
   ```

   `msrc` is one item, the whole feed, so `--feed`, `--family` and
   `--release` do not apply to it. It stores its data as a SQLite file under
   `storage.dir` (`msrc/msrc/`). It downloads windows-vuln-feed's two
   published files (about 11 MB gzipped) from `raw.githubusercontent.com`,
   at the commit that `sources.msrc.ref` (default `main`) names when the run
   starts. One anonymous `api.github.com` call resolves that commit; GitHub
   allows 60 per hour per address. `GET /v1/sources` shows that commit as
   the `msrc` entry's `upstreamVersion`. A run whose commit is already loaded
   records success without downloading. Then:

   ```sh
   curl http://127.0.0.1:8080/v1/msrc/vulnerabilities/CVE-2024-38063
   curl http://127.0.0.1:8080/v1/msrc/kbs/4503327/supersedence
   ```

   To roll MSRC data back, set `sources.msrc.ref` to an earlier commit SHA
   of windows-vuln-feed and run `ingest msrc`. To force a reload of the
   same commit, delete the published item first. `serve` answers 404 for MSRC
   lookups until the next `ingest msrc` publishes again:
   `podman compose -f deploy/compose.yaml run --rm --entrypoint rm ingest -rf /var/lib/vulnfeed/msrc/msrc`.

   `oval` has one item per configured family and release, 18 by default:
   Debian 13 and 12, Ubuntu 24.04 and 22.04, Alpine 3.24 and 3.23, RHEL 9
   and 8, Oracle 10 and 9, Amazon 2023 and 2, Fedora 45 and 44, SLES 15 and
   12, openSUSE Leap 16.0 and 15.6. `--family` and `--release` pick some of
   them. Each release downloads its vendor's own feed: Oracle's is one file
   of about 288 MB for every release, and SLES 15's peaks near 5 GiB of
   memory while it loads on its own (near 7.7 GiB inside `ingest all`, under
   `ingest`'s 8 GiB soft limit). Each release is stored as a SQLite file
   under `storage.dir` (`oval/<family>-<release>/`), and every run reloads
   it. A release is replaced whole: if any
   part of it fails to load, such as one SLES service pack, the release
   keeps its whole previous load and shows as `unavailable`. A release only
   `sources.oval` lists is served; any other answers 404, even if its file
   remains from an earlier configuration. A configured SLES release such as
   `15` also serves its service packs (`15.7`); a service pack you also list
   on its own (`15.3`) answers from its own file. Package lookups and
   advisory lists come 25 at a time; follow `nextCursor` for the rest.
   Then:

   ```sh
   curl http://127.0.0.1:8080/v1/oval/alpine/3.24/packages/openssl
   curl http://127.0.0.1:8080/v1/oval/redhat/9/cves/CVE-2024-6387
   curl http://127.0.0.1:8080/v1/oval/debian/12/advisories
   ```

   - Amazon Linux 2's extras catalog is fetched over plain HTTP
     (`http://amazonlinux.default.amazonaws.com/2/extras-catalog.json`; the
     host has no HTTPS endpoint), and its size is not capped. Someone on the
     network path could hide extras topics from the load, though not change
     advisory data, which comes over HTTPS. Drop `"2"` from
     `sources.oval.amazon` to avoid it. Amazon Linux 1 is refused when the
     settings load: goval fetches its mirror list, mirrors and advisory data
     over plain HTTP.
   - For Ubuntu, `notFixedYet` also marks packages Canonical says "might be
     affected", which includes ones it is still triaging.
   - To turn a family off, set its list to `[]` in the settings file. An
     empty environment variable counts as unset, so the environment cannot
     empty a list; `VULNFEED_SOURCES_OVAL_UBUNTU=24.04` (comma-separated
     for several) can replace one.

   `cpe` has one item per enabled feed: `nvd` and `vuls`, and `jvn`, which
   is off by default. `nvd` downloads two GHCR artifacts and unpacks about
   8.7 GiB into the container's `/tmp`; `vuls` is one small JSON file from
   GitHub. Neither can be pinned to a revision. Each feed is stored as a
   SQLite file under `storage.dir` (`cpe/<feed>/`), and every run reloads it
   whole: a feed that fails to load
   keeps its previous load and shows as `unavailable`. A converted CPE
   that holds a NUL byte or is not valid UTF-8 is skipped, not stored: on
   2026-12-05 one NVD CPE with non-ASCII letters converts that way, which
   failed the whole `nvd` feed in the PostgreSQL build. `nvd` now loads
   without it. Each load that skips a row logs one warning with the count
   and up to three examples, and its `cpe rows stored` line carries
   `skipped_unstorable`; the count is in the log only, not in
   `GET /v1/sources` (owner decision 2026-12-05; the design spec's phase 3
   notes, `deploy/tests/README.md`). A feed whose every row is skipped
   fails. Then:

   ```sh
   curl 'http://127.0.0.1:8080/v1/cpes/vendor-products?limit=5'
   curl http://127.0.0.1:8080/v1/cpes/golang/go
   curl 'http://127.0.0.1:8080/v1/cpes/search?title=Go%20Programming%20Language&limit=3'
   ```

   `--feed`, or `--family` and `--release`, narrow one source to matching
   items. `ingest` is a separate one-shot service (compose profile
   `ingest`), the only one that mounts `storage.dir` read-write; the
   long-running API mounts it read-only and opens every file read-only.

   The two services use two images built from the same `Dockerfile`. The
   API runs `localhost/vulnfeed:local`, a distroless image with the binary
   and CA certificates only. `ingest` runs `localhost/vulnfeed-ingest:local`,
   which adds `git`: the embedded upstream libraries unpack their GHCR feeds
   with it. `make image` builds both; `up --build` builds the API's and
   `run` builds the ingest image the first time.
   Both images carry this project's licence at
   `/usr/share/doc/vulnfeed/LICENSE` and the licence of every module linked
   into the binary, generated at build time (`make licences`), under
   `/usr/share/doc/vulnfeed/third_party/<module path>/`.

   Feed switches and other settings go in a settings file that compose
   mounts read-only into both services and passes with `--config`, so `serve`
   and `ingest` see the same settings. By default that is `deploy/config.yaml`,
   which lists the `sources.*` switches with their defaults, all commented
   out. Uncomment a line to change it, or point `VULNFEED_CONFIG_FILE` in
   `deploy/.env` at another file (a relative path is relative to `deploy/`):

   ```yaml
   sources:
     cpe:
       jvn: true
   ```

   - Environment variables win over the file. Compose sets `storage.dir`
     and the listen address inside the container, so the file cannot change
     them.
   - A `database` block, from a release that used PostgreSQL, is refused:
     `serve` and `ingest` exit 2 naming the key.
   - Keep credentials out of the file: both containers read it.
   - `serve` reads it when it starts. After a change, recreate it:
     `podman compose -f deploy/compose.yaml up -d --force-recreate vulnfeed`.
     `ingest` reads it on every run.

   `ingest` loads one item at a time into a new file, which it publishes
   only once the item has loaded completely; `serve` switches to it on the
   next request. An item that fails is logged, flagged `unavailable` and
   skipped, and its old data is kept. Each outcome goes to
   `status/<source>.json` under `storage.dir`, which `GET /v1/sources`
   reads. A second `ingest` of a source that is already being ingested
   exits at once (a file lock, `<source>/.lock`). Exit codes:

   | Code | Meaning |
   | --- | --- |
   | 0 | Every selected item loaded, or there was nothing to load |
   | 1 | Nothing loaded (every item failed, or the source was busy), or another failure |
   | 2 | Bad argument, flag or configuration |
   | 3 | Partial success: some items loaded, others failed or were busy |

   Data is refreshed only when you run `ingest`; nothing runs on a timer.
   `GET /v1/sources` reports each item's state, and an item whose last
   successful load is older than `VULNFEED_STALE_AFTER` (default `168h`,
   7 days) shows as `stale`. `VULNFEED_INGEST_HTTP_PROXY` sets a proxy for
   ingest's downloads. Both can go in `deploy/.env`.

4. Stop it. Data stays in the `vulnfeed-local_vfdata` volume; add `-v` to
   delete it.

   ```sh
   podman compose -f deploy/compose.yaml down
   ```

### With make

The `Makefile` wraps the steps above for the same `vulnfeed-local` project.

```sh
make up      # build both images, start the API, and return once it is running
make sync    # full synchronization from the feeds: compose run --rm ingest all
make down    # stop; the data volume is kept
```

- `make up` loads no data. On a running stack it removes and rebuilds the
  images, which recreates the API container; the data volume is kept.
- `make image` builds the two images alone. It removes and rebuilds only
  `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`, never
  another tag or a pulled `ghcr.io` image. `IMAGE_TAG` picks another tag
  (`make image IMAGE_TAG=0.1.2`, what the Helm charts' stack loads), and
  `make image-version` takes it from the latest git tag (`v0.1.2` builds
  `:0.1.2`). Compose runs `:local`.
- `make image-data` builds `localhost/vulnfeed-data:$(IMAGE_TAG)` from an
  export ([Export to a host directory](#export-to-a-host-directory)): it
  copies the `DEST` directory into the image, and stops with a pointer to
  `make export` when `DEST` is missing or empty. The `Dockerfile`'s `data`
  stage copies every item of a full `make export` (all sources) and the
  `SHA256SUMS` that `scripts/verify-export-data.sh` writes, so a partial
  export fails at the first missing item. `make image` never builds it.
- `make sync` loads every source, feed and release the settings file and
  `deploy/.env` enable, from their upstream feeds. The first full sync takes
  1,158 s (19 min 18 s) on the same 8-vCPU, 14.9 GiB machine (2026-12-05)
  and downloads more than 3 GB
  (step 3 has the figures per source). `SYNC` narrows it: `make sync
  SYNC=msrc`, or `make sync SYNC="oval --family alpine"`.
- When some items fail (`ingest` exit 3), `make sync` prints a warning and
  still succeeds: those items keep their previous data and show as
  `unavailable` in `GET /v1/sources` (or run `examples/check-sources.sh`).
  Any other failure fails `make sync`; make prints the `ingest` exit code as
  `Error N` (the table in step 3).
- `make clean` also deletes the data volume (`vfdata`), with every loaded
  source, and `bin/`.
- `make down` and `make clean` pass `--remove-orphans`, so they also remove
  the `vulnfeed-local` containers of services no longer in
  `deploy/compose.yaml`, such as an older release's `postgres`
  ([Upgrading from PostgreSQL](#upgrading-from-postgresql)).
- `ENGINE=docker` uses Docker for every target.

### Export to a host directory

`make export` runs the same `ingest` as `make sync`, through the ingest image,
but writes into a directory on the host instead of the `vfdata` volume. The
result is a complete `storage.dir` tree (each item's generations and
`CURRENT`, plus `status/`). It needs no running stack.

```sh
make export                                  # ingest all into ./data
make export SYNC=msrc DEST=/srv/vulnfeed     # one source, another directory
```

- `DEST` defaults to `./data`, the binary's default `storage.dir` (git-ignored).
  It must not contain spaces or start with `~` (zsh leaves `DEST=~/x`
  unexpanded); `make export` refuses both. Use `$HOME/x` instead. A relative
  `DEST` is made absolute.
- `SYNC` and the exit codes work as for `make sync`: a partial run (exit 3)
  warns and succeeds, and the failed items keep any earlier generation in
  `DEST`.
- Running it again into the same directory is incremental: an unchanged
  `msrc` load is skipped, and old generations are collected as in any ingest.

Use the export in either of two ways:

- **A host `serve`:** `bin/vulnfeed serve` (or `go run ./cmd/vulnfeed serve`)
  from the repository root reads `./data` by default; for another `DEST`, set
  `VULNFEED_STORAGE_DIR` or `storage.dir` ([Without compose](#without-compose)).
- **The compose stack:** `VULNFEED_DATA=/abs/path make up`, or set
  `VULNFEED_DATA` in `deploy/.env`. Both services then bind that directory in
  place of the `vfdata` volume, the API's still read-only. Unset, the stack
  uses `vfdata` as before.

`VULNFEED_DATA` must be an absolute path: compose resolves a relative one
against `deploy/`, so `./data` would bind `deploy/data`. Run `make export`
before `make up`: Podman refuses a missing bind directory, and Docker creates
it itself, owned by root under a rootful daemon (UNVERIFIED). An empty directory serves every item as `never-loaded`,
like a fresh volume.

The directory must be on local disk (see the top of this file). Don't run a
host `vulnfeed ingest` and `make export` into the same directory at once: on
macOS the container's file lock and a host process's lock may not see each
other across the Podman machine's share (UNVERIFIED). On macOS the directory
must also be under a path the Podman machine shares, such as your home
directory; `/tmp` is not shared (checked with Podman 6.2.1 on `applehv`,
2026-12-05).

The image writes as UID 65532, into a directory `make export` creates as your
user. On its own, UID 65532 cannot write a directory your user owns with mode
0755 on Linux, so on Linux `make export` maps the writer to you:

- **Rootful engine** (`podman info` does not report rootless): `ingest` runs as
  your UID and GID, through `VULNFEED_UID` and `VULNFEED_GID` in
  `deploy/compose.yaml`. Under `sudo make export` it takes `SUDO_UID` and
  `SUDO_GID`, and a `DEST` it creates is handed to you (only `make
  export-test` checks the `sudo` path; it was not run as root).
- **Rootless Podman:** a plain UID override would still land on a subordinate
  UID, so `make export` adds `deploy/compose.rootless.yaml`, whose
  `userns_mode: keep-id:uid=65532,gid=65532` maps your UID and GID to the
  image's user. `ingest` keeps UID 65532 inside the container, and the files
  are yours on the host.
- **SELinux enforcing** (`getenforce`): the bind also gets `:z`
  (`VULNFEED_DATA_MOUNT_OPTS`), without which neither of the above can write.
  `:z` relabels `DEST` for shared container use, so `serve` can read it too.

Anything you set yourself (`VULNFEED_UID`, `VULNFEED_GID`,
`VULNFEED_DATA_MOUNT_OPTS`) wins. `serve`'s user does not change: it stays UID
65532 and read-only, and reads the export because `ingest` writes its files
0644 and its directories 0755.

Results (`cve --feed paloalto` into a 0755 directory owned by the user; files
owned by that user afterwards; `serve` then answered `/healthz` and
`GET /v1/cves/CVE-2024-3400` from it, read-only):

- **Podman 6.2.1 on macOS (Apple silicon), `applehv` machine:** works with no
  mapping. The files show as owned by your user and you can remove them
  without root (2026-12-05).
- **Rootful Podman 6.2.1, Fedora CoreOS 45 (aarch64), SELinux enforcing:**
  works with your UID and `:z` (2026-12-10). Without the mapping, or without
  `:z`, `ingest` fails with `permission denied`.
- **Rootless Podman 6.2.1, Fedora CoreOS 45 (aarch64), SELinux enforcing:**
  works with `keep-id:uid=65532,gid=65532` and `:z` (2026-12-10), both
  through `podman run` and through Docker Compose 5.6.1 against Podman's API.
  With the default user, `--user` your UID, or `keep-id` without `:z`, it
  fails with `permission denied`.
- **Docker on Linux:** not tested (no Docker engine on the test host). A
  rootful Docker should behave like rootful Podman. Rootless Docker is
  expected to fail: `make export` treats it as rootful, and Docker has no
  `keep-id` (UNVERIFIED).

The Linux runs used the commands `make export` composes (its logic is checked
by `make export-test` with a stub engine), not `make` itself: the test host
has no `make` and no compose provider of its own, so the compose runs went
from macOS to the VM's Podman sockets.

### Where the API is published

The API is published on `127.0.0.1:8080` only. `VULNFEED_PUBLISH_ADDR` and
`VULNFEED_PUBLISH_PORT` in `deploy/.env` change that (ADR-008).

**The API has no authentication.** Publishing it on `0.0.0.0` or a network
address makes it readable by anyone who can reach that address; `serve` logs
a warning when that happens.

`serve` also checks the `Host` header of every request, on every address, and
answers 421 to a name that is not `localhost`, an IP address or listed in
`server.allowed_hosts`. This keeps a web page in your browser from reaching the
API through a DNS name it controls. Reaching the API by IP address, as the
published default does, needs nothing. To reach it by a DNS name, such as
`vulnfeed.lan`, list the name in `deploy/config.yaml` (uncomment
`allowed_hosts`), then recreate the `vulnfeed` service. Under compose the
settings file is the only way: `deploy/compose.yaml` passes the container a
fixed set of variables, which does not include `VULNFEED_SERVER_ALLOWED_HOSTS`,
so setting it on the host does nothing. Running the binary yourself, the variable
works too (comma-separated).

### Container settings

Both vulnfeed services (`vulnfeed`, the API, and `ingest`) run with
`no-new-privileges` and with every Linux capability dropped (`cap_drop:
[ALL]`); they run as UID 65532 and need none. The API's root filesystem is
read-only (`read_only: true`), because it writes no file; the settings file is
mounted read-only as well. `ingest` keeps a writable root filesystem, because
it unpacks several GiB of feed data under `/tmp`. `ingest` also has no hard
memory limit: its measured peaks are 4.8 to 6.7 GiB, a limit near them would
end a run with an out-of-memory kill instead of flagging the item, and the
Podman machine's own memory is the bound (see above).

`ingest` does set Go's soft memory limit, `GOMEMLIMIT`, to `8GiB`. Without it
Go lets the heap grow toward twice its live data between collections: a full
`make sync` was killed for memory at 10.4 GiB on a 12 GiB machine while the
SLES 15 OVAL release, about 7 GiB of live data, loaded. With the limit the
garbage collector works harder near 8 GiB; if a run's live data goes above
it, ingest slows down and goes on, it is not stopped. Set
`VULNFEED_INGEST_GOMEMLIMIT` in `deploy/.env` to change it, in the same format
as the API's below, or `off`. A malformed value stops `ingest` at start. The
limit is set by compose: a `vulnfeed ingest` run outside compose has none
unless `GOMEMLIMIT` is set in its environment.

The API container sets Go's soft memory limit, `GOMEMLIMIT`, to `1GiB`. The
caches `serve` builds in memory (CVE, CPE and OVAL lists) add up to about
800 MB when full, and the limit leaves headroom for the garbage their builds
create. The garbage collector works harder as memory nears the limit; above
it `serve` keeps answering. Set `VULNFEED_SERVE_GOMEMLIMIT` in `deploy/.env`
to change it: a number of bytes with an optional unit (`B`, `KiB`, `MiB`,
`GiB`, `TiB`, for example `2GiB`), or `off`. A malformed value stops `serve`
at start. `deploy/.env.example` shows the line.

The live caches stay well under 512 MB (the full set of CPE lists and titles
measured about 170 to 180 MB of live heap). The container's memory, as
`podman stats` shows it, peaks at about 0.5 to 0.65 GB while a `searchCpes`
scores the titles, because the garbage that scoring creates is returned to
the system late (measured 2026-11-27 after a full `ingest cpe`, with the 128
largest pair lists built). That is expected with the default limit.

With every source loaded (2026-12-05, `deploy/tests/README.md`), a fresh
`serve` held 294 MB after the CVE lists and 2,000 `getCve` and 2,000
`listOvalByPackage` requests, and 737 MB with every CPE list too. A
long-running `serve`'s cgroup `memory.peak` reached 3,370 MB, about 2.5 GB of
it page cache of the SQLite files it read (reclaimable; process peak
1,651 MB). Against the 195 MB target (the earlier 156 MB CVE-lists figure
plus 25%) that is a MISS, accepted by the owner as measured on 2026-12-05. The set
the 156 MB figure measured (the CVE ID list, the four advisory lists and
seven CPE lists) takes 179.7 MB (`podman stats`), 192.3 MB `memory.peak`.
`serve` has no hard memory limit and `GOMEMLIMIT` is soft, so this is not a
crash risk.

### Demo data image

`ghcr.io/d-bryan/vulnfeed-data:X.Y.Z-demo` is a small `storage.dir` for
trying the API without a sync (the Helm charts can mount it as an image
volume). It holds five items under `/var/lib/vulnfeed` and, at
`/usr/share/doc/vulnfeed/DATA-SOURCES.md`, the terms and notice of each feed
([`DATA-SOURCES.md`](../DATA-SOURCES.md)). Its data is not Apache-2.0.

```sh
make data-demo IMAGE_TAG=0.1.3    # a fresh export into build/data-demo, then localhost/vulnfeed-data:0.1.3-demo
```

`make data-demo-export` alone assembles the build context: it empties
`DEMO_DIR` (default `build/data-demo`), runs `make export` for each entry of
`DEMO_SYNC` into `DEMO_DIR/data`, fails if any item reports a `lastError`,
and copies `DATA-SOURCES.md` beside the data. The `Dockerfile`'s `data-demo`
stage copies both into a busybox image.

Measured 2026-12-10 (Podman 6.2.1 on an Apple silicon Mac, one export into an
empty directory):

| Item | Command | Time | On disk |
| --- | --- | --- | --- |
| `cve/mitre` | `cve --feed mitre` | 157 s | 1.8 GB |
| `oval/debian-12` | `oval --family debian --release 12` | 31 s | 320 MB |
| `oval/alpine-3.24` | `oval --family alpine --release 3.24` | 1 s | 7.3 MB |
| `msrc/msrc` | `msrc` | 7 s | 128 MB |
| `cpe/nvd` | `cpe --feed nvd` | 631 s | 528 MB |
| **all** | | 13 min 47 s | 2.7 GiB; 994 MB gzip-compressed (`cve/mitre` 671 MB, `cpe/nvd` 166 MB) |

At 1.0 GB compressed it is under the 2 GB limit set for the demo (SRV-05), so
`cve/mitre` and `cpe/nvd` stay. The image is 2.9 GB unpacked. Mounted read-only
as an image volume under the 0.1.1 `serve` image, `/healthz`, `getCve`,
`listOvalByPackage` (Debian 12), `searchCpes` and `getMsrcVulnerability` all
answered 200.

The set is the client's minimal set (its README) less `cve --feed paloalto`:
Palo Alto's terms forbid redistributing its advisories without written
permission (`DATA-SOURCES.md`). Against this image the client's **CVE >
Advisories** screen and its PAN-OS **CVEs by CPE** example come back empty,
since both read Palo Alto data. Every other screen has data. Load Palo Alto
yourself with `ingest cve --feed paloalto`.

The image has its own version, not the repository's: publish a new one only
when the data schema changes or the data should be refreshed. Most releases keep
the pinned image (its digest is in `deploy/compose/compose.published.yaml` and
the server chart's `values.yaml`).
It is published by hand with the manual workflow
`.github/workflows/data-demo.yml`, from `master` only (it refuses any other
ref): the `version` input is `X.Y.Z`, the job builds the ingest image from that
commit with `make image ENGINE=docker` (no published release is needed, so a
schema change does not wait for one), exports the demo feeds, and pushes
`ghcr.io/<owner>/vulnfeed-data:X.Y.Z-demo` for `linux/amd64` and `linux/arm64`
(the data is the same for both; the stage has no `RUN`). The image's revision
label and build arguments name that commit. A version whose image exists is
refused, and so is a run that could not find out whether it exists (a network
or token error); an image is never replaced. The job stops at the start when `/`
has less than 10 GiB free: a GitHub-hosted `ubuntu-latest` runner documents
14 GB of SSD. If it does not fit, the owner builds and pushes it from a
workstation instead (`podman build --platform linux/amd64,linux/arm64
--manifest ... --target data-demo build/data-demo`, then `podman manifest
push`).

After a schema change, run the workflow first and put the new digest in the
version pull request. While the tag `vX.Y.Z` of the repository's `VERSION` does
not exist, which is the case on a version pull request, the root `ci.yml`'s
`integration-web` job also runs `make -C web demo-check`: the server and client
images built from the checkout start on the pinned demo image and
`examples/check-sources.sh` runs through the client. The five items in the
image must be `ok` or `stale`; `never-loaded` or `unavailable` fails the job,
because the server refuses data of another schema version. Run it locally with
`make -C web images demo-check` (about 1 GB to pull the first time).

## Without compose

1. Build the binary and load data. `ingest` writes under `storage.dir`,
   `./data` by default; `VULNFEED_STORAGE_DIR` or `storage.dir` in a settings
   file (`--config`) moves it:

   ```sh
   make build
   export VULNFEED_STORAGE_DIR=/var/lib/vulnfeed   # optional; default ./data
   bin/vulnfeed ingest cve --feed paloalto
   ```

2. Serve it, on `127.0.0.1:8080` by default:

   ```sh
   bin/vulnfeed serve
   ```

`serve` only reads `storage.dir`: it may run as another user with read access
only, or over a read-only mount, since every file is opened read-only and
immutable. `ingest` creates the directories 0755 and the files 0644 for that
reason. A second `ingest` of a source that is already running exits at once.
The binary sets no memory limit of its own: set `GOMEMLIMIT` in `ingest`'s
environment, as compose does (`8GiB`).

## Upgrading from PostgreSQL

Releases before this one kept `cve` (and, earlier, `cpe`, `oval` and `msrc`)
in PostgreSQL. That data is not migrated: each source is loaded again from its
feeds.

1. Under compose, stop the old stack first, from the new release's checkout:
   `make down`, or `podman compose -f deploy/compose.yaml down --remove-orphans`
   (or `docker compose`). The old file's `postgres` service is not in the new
   one, so its container, `vulnfeed-db` (`restart: unless-stopped`), is an
   orphan of the `vulnfeed-local` project: `make up` only warns about it and
   leaves it running, and so does a `down` without `--remove-orphans`, which
   also leaves the project network behind, since `vulnfeed-db` is still
   attached to it. `--remove-orphans` removes the container before the
   network, so the same command works whether the old or the new release is
   running, and after an earlier plain `down`.
2. Remove the database settings: the `database` block of your settings file
   and every `VULNFEED_DATABASE_*` variable (`VULNFEED_DATABASE_INGEST_DSN`,
   `VULNFEED_DATABASE_SERVE_DSN`, `VULNFEED_DATABASE_SERVE_ROLE`). While one
   is set, `serve` and `ingest` exit 2 with
   `<key>: PostgreSQL is no longer used; vulnfeed keeps all data in storage.dir. Remove the database settings and run vulnfeed ingest for each source`.
   The passwords in an old `deploy/.env` (`POSTGRES_PASSWORD`,
   `VULNFEED_INGEST_PASSWORD`, `VULNFEED_SERVE_PASSWORD`) are no longer read
   and can go.
3. Start the new release and run `ingest` for each source (`make sync`, or
   `ingest <source>`). Until a source has loaded, its operations answer empty
   or 404. In `GET /v1/sources`, an item whose last load this deployment
   recorded in its status files reads `unavailable`: with
   `the data now lives in storage.dir; run vulnfeed ingest <source>` when
   that run succeeded, or with that run's own error, kept until the item's
   next ingest, when it failed. An item recorded only in PostgreSQL's
   `meta.source_status` reads `never-loaded`.
4. The old database is left as it was; nothing reads or drops it. Under
   compose, the `postgres` service and its `vulnfeed-local_pgdata` volume are
   no longer in `deploy/compose.yaml`, so `make clean` does not delete the
   volume with docker compose (podman-compose's `down -v` removes every
   volume labelled with the project, which can include it). Remove it
   yourself once you no longer need it, after step 1 has removed `vulnfeed-db`
   (`podman volume rm vulnfeed-local_pgdata`, or `docker volume rm`).
