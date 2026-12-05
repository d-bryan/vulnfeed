# Running vulnfeed locally

Two ways to run it (NFR-004): compose, which brings its own PostgreSQL, or the
`vulnfeed` binary against a PostgreSQL 18 you already have. Commands below run
from the repository root. Podman users type `podman compose`; Docker users
type `docker compose`.

## With compose

1. Set the passwords. Compose refuses to start while one is missing.

   ```sh
   cp deploy/.env.example deploy/.env
   # edit deploy/.env: POSTGRES_PASSWORD, VULNFEED_INGEST_PASSWORD, VULNFEED_SERVE_PASSWORD
   ```

   The passwords go into connection URLs, so use letters, digits, `-` and `_`
   only (for example `openssl rand -hex 24`).

2. Start PostgreSQL and the API:

   ```sh
   podman compose -f deploy/compose.yaml up --build -d
   ```

   On the first start, PostgreSQL creates the database `vulnfeed` and the
   roles `vulnfeed_ingest` and `vulnfeed_serve` (`deploy/sql/roles.sql`).

3. Check it:

   ```sh
   curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
   curl http://127.0.0.1:8080/readyz    # {"status":"ready"} once PostgreSQL answers
   ```

4. Load data. The `cve`, `cpe`, `oval` and `msrc` sources are available:

   ```sh
   podman compose -f deploy/compose.yaml run --rm ingest cve                   # every enabled CVE feed
   podman compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto   # one feed (about 2 MB)
   podman compose -f deploy/compose.yaml run --rm ingest cpe --feed vuls       # one CPE feed (one small file)
   podman compose -f deploy/compose.yaml run --rm ingest oval --family alpine --release 3.24   # one OVAL release
   podman compose -f deploy/compose.yaml run --rm ingest msrc                  # Microsoft data (about 11 MB)
   podman compose -f deploy/compose.yaml run --rm ingest all
   ```

   The CVE feeds are `nvd`, `vulncheck`, `euvd`, `cisco`, `paloalto`,
   `mitre`, `fortinet` and `jvn` (`jvn` is off by default). A full
   `ingest cve` downloads about 2.7 GB from GHCR plus the CVE Program's
   `cvelistV5` archive (about 210 MB), so it needs network access and takes a
   while: about 21 minutes on an 8-vCPU Podman machine, peaking at about
   6.3 GiB of memory in the ingest container and leaving about 7.1 GiB in
   PostgreSQL (measured 2026-11-25). Give the Podman machine enough memory
   and disk (`podman machine set --memory`). Then:

   ```sh
   curl http://127.0.0.1:8080/v1/cves/CVE-2024-3400
   curl -H 'Content-Type: application/json' -d '{"cveIds":["CVE-2024-3400"]}' \
        http://127.0.0.1:8080/v1/cves/batch
   ```

   `msrc` is one item, the whole feed, so `--feed`, `--family` and
   `--release` do not apply to it. It stores its data as a SQLite file under
   `storage.dir`, not in PostgreSQL. `storage.dir` (compose: the `vfdata`
   volume) must be on local disk, not a network filesystem: the ingest lock
   and SQLite's file locking are unreliable there. It downloads windows-vuln-feed's two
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
   `ingest`'s 8 GiB soft limit). Like `msrc`, each release is stored as a
   SQLite file under `storage.dir` (`oval/<family>-<release>/`), not in
   PostgreSQL, and every run reloads it. A release is replaced whole: if any
   part of it fails to load, such as one SLES service pack, the release
   keeps its whole previous load and shows as `unavailable`. A release only
   `sources.oval` lists is served; any other answers 404, even if its file
   remains from an earlier configuration. A configured SLES release such as
   `15` also serves its service packs (`15.7`); a service pack you also list
   on its own (`15.3`) answers from its own file. After upgrading from a
   version that kept OVAL in PostgreSQL, every OVAL lookup answers empty
   until `ingest oval` runs, and `GET /v1/sources` shows each release loaded
   before as `unavailable`, asking for that run; the old `oval` schema is
   left in place, unread. Package lookups and advisory lists come 25 at a
   time; follow `nextCursor` for the rest. Then:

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
   GitHub. Neither can be pinned to a revision. Like `oval`, each feed is
   stored as a SQLite file under `storage.dir` (`cpe/<feed>/`), not in
   PostgreSQL, and every run reloads it whole: a feed that fails to load
   keeps its previous load and shows as `unavailable`. On 2026-12-05 `nvd`
   cannot load at all: one NVD CPE with non-ASCII letters converts to a
   value that is not valid UTF-8, which the load refuses, as the PostgreSQL
   build did (`deploy/tests/README.md`). After upgrading from a version that
   kept CPE data in PostgreSQL, every CPE operation answers empty until
   `ingest cpe` runs, and `GET /v1/sources` shows each feed loaded before as
   `unavailable`, asking for that run; the old `cpe` schema is left in
   place, unread. Because `nvd` cannot load, an upgraded deployment loses
   the NVD CPEs it served from PostgreSQL (where the failed `nvd` load
   kept its earlier rows) and keeps only `vuls` (and `jvn` where
   enabled), until the feed or go-cpe changes. This version must not
   reach `master` before the owner's decision on that row (the design
   spec's phase 3 notes; recommended default: skip and count it). Then:

   ```sh
   curl 'http://127.0.0.1:8080/v1/cpes/vendor-products?limit=5'
   curl http://127.0.0.1:8080/v1/cpes/golang/go
   curl 'http://127.0.0.1:8080/v1/cpes/search?title=Go%20Programming%20Language&limit=3'
   ```

   `--feed`, or `--family` and `--release`, narrow one source to matching
   items. `ingest` is a separate one-shot service (compose profile
   `ingest`), the only one given the `vulnfeed_ingest` credentials; the
   long-running API holds only the read-only role's.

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

   - Environment variables win over the file. Compose sets the connection
     strings and the listen address inside the container from `deploy/.env`,
     so the file cannot change them.
   - Keep credentials out of the file: both containers read it.
   - `serve` reads it when it starts. After a change, recreate it:
     `podman compose -f deploy/compose.yaml up -d --force-recreate vulnfeed`.
     `ingest` reads it on every run.

   Before loading, `ingest` creates the schemas `cve` and
   `meta` and the status table `meta.source_status`, and grants
   `vulnfeed_serve` read access. It loads one item at a time; an item that
   fails is logged, flagged `unavailable` and skipped, and its old data is
   kept. A second `ingest` of a source that is already being ingested exits
   at once. Exit codes:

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

5. Stop it. Data stays in the `vulnfeed-local_pgdata` and
   `vulnfeed-local_vfdata` volumes; add `-v` to delete them.

   ```sh
   podman compose -f deploy/compose.yaml down
   ```

### With make

The `Makefile` wraps the steps above for the same `vulnfeed-local` project. It still needs `deploy/.env` (step 1).

```sh
make up      # build both images, start PostgreSQL and the API, wait until PostgreSQL is healthy
make sync    # full synchronization from the feeds: compose run --rm ingest all
make down    # stop; the data volume is kept
```

- `make up` loads no data. On a running stack it removes and rebuilds the
  images, which recreates the API container; the data volume is kept.
- `make sync` loads every source, feed and release the settings file and
  `deploy/.env` enable, from their upstream feeds. The first full sync takes
  about 35 minutes on an 8-vCPU Podman machine and downloads more than 3 GB
  (step 4 has the figures per source). `SYNC` narrows it: `make sync
  SYNC=msrc`, or `make sync SYNC="oval --family alpine"`.
- When some items fail (`ingest` exit 3), `make sync` prints a warning and
  still succeeds: those items keep their previous data and show as
  `unavailable` in `GET /v1/sources` (or run `examples/check-sources.sh`).
  Any other failure fails `make sync`; make prints the `ingest` exit code as
  `Error N` (the table in step 4).
- `make clean` also deletes the data volumes (`pgdata` and `vfdata`), with
  every loaded source and the roles, and `bin/`. That is also the way out when the volume's
  roles were created with passwords that are no longer in `deploy/.env`
  (`make sync` then fails with "password authentication failed"); putting
  the old passwords back keeps the data instead.
- `ENGINE=docker` uses Docker for every target.

### Where the API is published

The API is published on `127.0.0.1:8080` only. `VULNFEED_PUBLISH_ADDR` and
`VULNFEED_PUBLISH_PORT` in `deploy/.env` change that (ADR-008).

**The API has no authentication.** Publishing it on `0.0.0.0` or a network
address makes it readable by anyone who can reach that address; `serve` logs
a warning when that happens. PostgreSQL is never published to the host.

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
Podman machine's own memory is the bound (see above). The `postgres` service
is the official image, unchanged by these settings.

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

### If the first start fails

The role script runs only on an empty data volume. If it failed (for example
because a password was wrong), fix `deploy/.env` and start again from an
empty volume:

```sh
podman compose -f deploy/compose.yaml down -v
podman compose -f deploy/compose.yaml up --build -d
```

### Serve's connection limit and statement timeout

`deploy/sql/roles.sql` gives `vulnfeed_serve` two limits:

```sql
ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;
ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';
```

`serve` holds at most 16 connections itself, so the limit only matters if
something goes wrong. It keeps the rest of PostgreSQL's connections for
`ingest` and administrators. A serve statement that runs past 60 seconds is
cancelled and its request answers 503; the slowest normal read takes about
2 seconds.

The init script runs once, on an empty volume. A volume created before these
limits were added, or roles you created by hand on your own PostgreSQL,
need the two statements once, run as a superuser. Each one is safe to run
again:

```sh
podman compose -f deploy/compose.yaml exec postgres psql -U postgres -d vulnfeed \
  -c "ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50;" \
  -c "ALTER ROLE vulnfeed_serve SET statement_timeout = '60s';"
```

On your own PostgreSQL, run the same two `-c` statements with
`psql --dbname vulnfeed`, or run the role script again (it applies them and
is safe to run again). Both take effect for new sessions, so restart
`serve` afterwards.

To undo them:

```sh
podman compose -f deploy/compose.yaml exec postgres psql -U postgres -d vulnfeed \
  -c "ALTER ROLE vulnfeed_serve CONNECTION LIMIT -1;" \
  -c "ALTER ROLE vulnfeed_serve RESET statement_timeout;"
```

Two `serve` processes using the same role share the limit. If a restart
overlaps the old process, the new one can answer 503 until the old one exits.

## With your own PostgreSQL 18

1. As a superuser, create the database and the roles. The role script reads
   both passwords from the environment, so they never appear in a command
   line (`ps`, shell history):

   ```sh
   createdb vulnfeed
   printf 'ingest role password: '; read -rs VULNFEED_INGEST_PASSWORD; echo
   printf 'serve role password: '; read -rs VULNFEED_SERVE_PASSWORD; echo
   export VULNFEED_INGEST_PASSWORD VULNFEED_SERVE_PASSWORD
   psql --dbname vulnfeed -f deploy/sql/roles.sql
   ```

   - `psql` must be version 15 or later (the script uses `\getenv`), and both
     passwords must be non-empty; PostgreSQL treats an empty password as
     none, and the script cannot check for it without sending it. It stops
     with a message naming the variable if one is not set.
   - Running it again is safe. A role that exists keeps its password and is
     not altered, and no password is sent for it; a missing role is created.
     Every run applies the grants, `default_transaction_read_only = on`
     and serve's connection limit and statement timeout, so it also brings
     older roles up to date (see
     [Serve's connection limit and statement timeout](#serves-connection-limit-and-statement-timeout)).
     To change a password, use `psql`'s `\password vulnfeed_serve`, which
     never sends the clear text.
   - The script's own session turns off statement logging
     (`log_statement`, `log_min_error_statement`, `log_min_duration_statement`,
     `log_min_duration_sample` and `log_transaction_sample_rate`), so the
     first run's `CREATE ROLE ... PASSWORD` stays out of the server log
     whatever the server's logging is set to. It does not cover
     `pg_stat_statements`, if you have installed it: that extension may record
     the statement.

2. Build and point the binary at it, one connection string per role
   (`internal/config`; a config file works too, see `--config`):

   ```sh
   make build
   export VULNFEED_DATABASE_SERVE_DSN='postgres://vulnfeed_serve:…@127.0.0.1:5432/vulnfeed'
   export VULNFEED_DATABASE_INGEST_DSN='postgres://vulnfeed_ingest:…@127.0.0.1:5432/vulnfeed'
   bin/vulnfeed serve
   ```

   The defaults are those strings without passwords; libpq's `PGPASSWORD`
   and `~/.pgpass` also work. `vulnfeed` sets `search_path` for each source
   itself, so the strings must not set it.

   For a database on another host, add `sslmode=verify-full` to both strings,
   and `sslrootcert=/path/to/ca.pem` when the server certificate's CA is not
   in the system store:

   ```sh
   export VULNFEED_DATABASE_SERVE_DSN='postgres://vulnfeed_serve:…@db.example:5432/vulnfeed?sslmode=verify-full&sslrootcert=/etc/ssl/db-ca.pem'
   ```

   The defaults leave `sslmode` unset, which pgx treats as `prefer`: TLS if
   the server offers it, plain text otherwise, and no check of the
   certificate. Only `verify-full` also checks that the certificate is
   valid and names the host, which is what stops a machine in the middle.
   `vulnfeed` keeps both parameters when it adds `search_path`. Setting up TLS
   on the server is not part of this project (OOS-006).
