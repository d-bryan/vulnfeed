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

4. Load data. Each source arrives with its module; until then `ingest`
   rejects every source name, and `ingest all` prepares the database and
   finds nothing to load:

   ```sh
   podman compose -f deploy/compose.yaml run --rm ingest all
   podman compose -f deploy/compose.yaml run --rm ingest <source>
   podman compose -f deploy/compose.yaml run --rm ingest <source> --feed <feed>
   ```

   `--feed`, or `--family` and `--release`, narrow one source to matching
   items. `ingest` is a separate one-shot service (compose profile
   `ingest`), the only one given the `vulnfeed_ingest` credentials; the
   long-running API holds only the read-only role's.

   Before loading, `ingest` creates the schemas `cve`, `cpe`, `oval`, `msrc`
   and `meta` and the status table `meta.source_status`, and grants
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

5. Stop it. Data stays in the `vulnfeed-local_pgdata` volume; add `-v` to
   delete it.

   ```sh
   podman compose -f deploy/compose.yaml down
   ```

### Where the API is published

The API is published on `127.0.0.1:8080` only. `VULNFEED_PUBLISH_ADDR` and
`VULNFEED_PUBLISH_PORT` in `deploy/.env` change that (ADR-008).

**The API has no authentication.** Publishing it on `0.0.0.0` or a network
address makes it readable by anyone who can reach that address; `serve` logs
a warning when that happens. PostgreSQL is never published to the host.

### If the first start fails

The role script runs only on an empty data volume. If it failed (for example
because a password was wrong), fix `deploy/.env` and start again from an
empty volume:

```sh
podman compose -f deploy/compose.yaml down -v
podman compose -f deploy/compose.yaml up --build -d
```

## With your own PostgreSQL 18

1. As a superuser, create the database and the roles once:

   ```sh
   createdb vulnfeed
   psql --dbname vulnfeed \
        -v ingest_password='…' -v serve_password='…' \
        -f deploy/sql/roles.sql
   ```

   The script stops on the first error and is not meant to be rerun: it
   fails if the roles already exist.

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
