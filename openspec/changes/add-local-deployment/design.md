# Design

## Context

See `proposal.md` for why; the behaviour is in `specs/database-setup`, `specs/local-deployment`, and the additions to `specs/service-config` and `specs/service-health`.

What already exists:
- **Foundation:** `add-service-foundation` gave the binary (`serve`, `ingest`, `spec`), `internal/config` (private viper, `VULNFEED_` variables), `internal/api.New(modules...)` shared by `serve` and `spec`, and CI.
- **Proven database design:** spikes S1 and S4 proved it on PostgreSQL 18.7 with testcontainers v0.45.0 and pgx v5.9.2:
  - `search_path=<schema>` isolates each upstream's migrations;
  - a missing schema fails safely with SQLSTATE 3F000;
  - a `public` table confuses the cve and cpe V1 probes;
  - the S4 role recipe needs no per-schema admin step.

Roles and upstream functions:
- **`serve`:** connects as `vulnfeed_serve` (read-only) and only pings in this change.
- **`ingest`:** connects as `vulnfeed_ingest` and runs the preparation SQL below.
- **Upstreams:** no vulsio function is called in this change (D1).

Versions, checked on 2026-11-25:

| Item | Pin | Source |
| --- | --- | --- |
| PostgreSQL image (D2) | `docker.io/library/postgres:18.7-trixie@sha256:c699303802144847d238196173655dbbecf7a96aeca1565f2b02eb671a1f0b6b` (index) | Docker Hub tag API, last updated 2026-11-24. Alternatives: `18.7-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71` (S1/S4's image), `18.7-bookworm@sha256:e742a2668255221388004f3a42b6150a2103f5054ab3a4a93ae9e4f01e551c35` |
| Go build image | `docker.io/library/golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee` (index) | Docker Hub tag API; matches `toolchain go1.27.4` |
| Runtime image (D9) | `gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` (index; amd64 `89e00a7e…`, arm64 `1bc76f0b…`) | `podman pull` and `podman manifest inspect` |
| pgx | `github.com/jackc/pgx/v5` v5.13.0 | GitHub tag, commit 2026-11-11. `pgxpool.ParseConfig`, `NewWithConfig`, `(*Pool).Ping`, `pgconn.Config.RuntimeParams` at that tag. `NewWithConfig` connects in the background and returns no connection error (`pgxpool/pool.go:230-234`). gorm's postgres driver v1.5.7, which the upstreams use, requires pgx v5.4.3, so MVS will select v5.13.0 for them too |
| testcontainers | `github.com/testcontainers/testcontainers-go` and `.../modules/postgres` v0.45.0 | Latest release (2026-11-05); `postgres.Run`, `WithDatabase`, `WithUsername`, `WithPassword`, `BasicWaitStrategies`, `ConnectionString`, as used in `spikes/s1/s1_test.go` |
| Compose | Compose file format without a `version` key; `${VAR:?message}` interpolation; `depends_on.condition: service_healthy` | Compose specification. Run locally as `podman compose` with the Docker Compose v5.6.1 provider (`podman compose version`) |
| Postgres image behaviour | Postgres 18 images mount data at `/var/lib/postgresql` (PGDATA `/var/lib/postgresql/18/docker`); `/docker-entrypoint-initdb.d/*.sh` runs only on an empty data directory; `POSTGRES_PASSWORD_FILE` is supported | `docker-library/docs` `postgres/content.md` |

## Goals / Non-Goals

**Goals:**
- One shared code path for connections and preparation, so the source modules only add their `search_path` connection.
- The S4 role recipe as code and as a first-run script, with integration tests proving each guarantee on real PostgreSQL.
- A compose setup that is safe by default and needs no edit to run: published on loopback, database not published, passwords required.

**Non-Goals:**
- Importing vulsio modules or setting their globals (D1).
- The status table (`add-ingest-framework`); this change only creates its schema.
- A container healthcheck for `vulnfeed`: the distroless image has no shell or curl, and the spec allows exactly three subcommands. The PostgreSQL service has `pg_isready`.

## Decisions

Each decision below was presented as a recommended default. The owner accepted all nine recommendations on 2026-11-25. For D7, the owner first chose a compose init script, then returned to the recommendation: `ingest` prepares the database, and the compose init script creates only the roles.

| # | Decision | Owner's answer |
| --- | --- | --- |
| D1 | Upstream globals | (a) Left to `add-ingest-framework` and the modules |
| D2 | PostgreSQL image | (a) `18.7-trixie` |
| D3 | Status schema | `meta` |
| D4 | Database settings | (a) `database.ingest_dsn`, `database.serve_dsn`, `database.serve_role` |
| D5 | Passwords | (a) Required variables in a git-ignored `deploy/.env` |
| D6 | Publishing | `VULNFEED_PUBLISH_ADDR`, `VULNFEED_PUBLISH_PORT`; PostgreSQL not published |
| D7 | Where preparation runs | (a) `internal/db.Prepare`, run by `ingest` before any source |
| D8 | Readiness | (a) `/readyz` now, database half |
| D9 | Runtime image | (a) Distroless static, non-root |

### D1. Scope of the upstream globals

| Option | For | Against |
| --- | --- | --- |
| **a. Leave the viper keys and `config.Revision` to `add-ingest-framework` (viper keys) and each source module (its own `config.Revision`)** | They only matter when upstream code runs, which starts with the first module. Importing three upstream modules now adds a large dependency tree with no caller. Each module owns its upstream (CLAUDE.md invariant) | The ingest-only globals rule stays unimplemented for one more change |
| b. Set them in this change | Done early | Imports go-cve, go-cpe and goval only to set globals; nothing exercises them |

**Recommended: a.**

### D2. PostgreSQL image variant

| Option | Evidence |
| --- | --- |
| **a. `18.7-trixie` (Debian 13, glibc)** | The Debian images default to the `en_US.utf8` locale (docs: initdb scripts "executed in sorted name order as defined by the current locale, which defaults to `en_US.utf8`"), the same libc and locale behaviour as most users' own PostgreSQL. Newest Debian base |
| b. `18.7-alpine` | What S1 and S4 ran on. Smaller. Locales only through ICU (`POSTGRES_INITDB_ARGS`), per the image docs |
| c. `18.7-bookworm` | Debian 12; older base |

**Recommended: a.** S1 D3 decided the version (18.7) and left the variant to this change. The integration tests use the same pinned image, so the spikes' results are re-checked on it.

### D3. Status schema name

**Recommended: `meta`**, the working name since S1 D1: it already appears in `docs/architecture/` (ADR-002, `06-ARCHITECTURE.md`, `04-DOMAIN-MODEL.md`, the container diagram) and matches the API tag of `/v1/sources`. Alternatives: `vulnfeed`, `status`. The name is fixed by this change because preparation creates the schema.

### D4. Database settings

| Option | Meaning |
| --- | --- |
| **a. Two full connection strings, `database.ingest_dsn` and `database.serve_dsn`, plus `database.serve_role`** | Each command uses one string; passwords travel inside it or through libpq's `PGPASSWORD`/`.pgpass`, which pgx honours. `ingest` needs the serve role's name to grant to it, hence `serve_role` |
| b. One `database.dsn` plus `database.ingest_user`, `serve_user` and two password settings | Matches the single `dsn` in `06-ARCHITECTURE.md`, but splits one connection across four settings |
| c. Standard `PG*` environment variables only | No settings, but no per-command role and no validation |

**Recommended: a**, with the defaults in `specs/service-config`. Validation parses with `pgxpool.ParseConfig`. A string that already sets `search_path` is rejected, because vulnfeed sets it per source. Error messages print host, port, database and user, never the raw string. `06-ARCHITECTURE.md`'s single `dsn` becomes an owner doc update.

### D5. Passwords in compose

| Option | For | Against |
| --- | --- | --- |
| **a. A git-ignored `deploy/.env` with required variables (`${VAR:?…}`) and a committed `deploy/.env.example`** | No secret in the repo; compose fails early, naming the missing variable; standard for compose | Passwords sit in a local file |
| b. Compose secrets files with `POSTGRES_PASSWORD_FILE` and our own `*_FILE` support | Passwords never in the environment | Needs file-reading settings in `internal/config`, which no requirement asks for |
| c. Fixed local defaults such as `vulnfeed` | Zero setup | A known password, even on an unpublished database |

**Recommended: a.** Variables: `POSTGRES_PASSWORD` (superuser), `VULNFEED_INGEST_PASSWORD`, `VULNFEED_SERVE_PASSWORD`. Compose builds the two connection strings from them.

### D6. Publishing

**Recommended:** the API is published as `${VULNFEED_PUBLISH_ADDR:-127.0.0.1}:${VULNFEED_PUBLISH_PORT:-8080}:8080` (ADR-008 names the address variable as an open name; this fixes it). PostgreSQL is not published at all. Developers who want a host-side database use testcontainers (as the tests do) or their own PostgreSQL. Alternative: publish PostgreSQL on `127.0.0.1:5432`, which collides with a local PostgreSQL, the case CLAUDE.md warns about.

### D7. Where preparation runs

| Option | For | Against |
| --- | --- | --- |
| **a. `internal/db.Prepare`, called by `ingest` before loading any source** | Works on a user's own PostgreSQL with no admin step beyond the roles (S4); idempotent, so every run repairs missing grants | Nothing calls it from the CLI until a source exists; integration tests call it directly |
| b. A compose init script | Runs once | Compose-only; the binary-plus-own-PostgreSQL path (NFR-004) would need a manual step |

**Recommended: a.** Roles stay an admin step (`deploy/initdb/10-roles.sh` in compose, `deploy/roles.sql` documented for own PostgreSQL), as S4 found: creating roles needs a superuser.

Preparation, in one transaction as the ingest role:

```sql
ALTER DEFAULT PRIVILEGES GRANT USAGE ON SCHEMAS TO <serve_role>;
ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO <serve_role>;
CREATE SCHEMA IF NOT EXISTS cve;   -- and cpe, oval, msrc, meta
GRANT USAGE ON SCHEMA cve TO <serve_role>;               -- each schema; covers schemas made before
GRANT SELECT ON ALL TABLES IN SCHEMA cve TO <serve_role>; -- each schema; covers tables made before
```

`<serve_role>` comes from `database.serve_role`. It is validated as `[a-z_][a-z0-9_]*` and quoted with `pgx.Identifier{…}.Sanitize()`, so it never reaches SQL unchecked. The five schema names are constants.

### D8. Readiness now

| Option | Meaning |
| --- | --- |
| **a. Add `/readyz` now with the database half of FR-013** | `serve` gains a reason to hold its connection, compose users get a ready signal, and the read-only role is exercised end to end. Phase 4 adds the schema-version check to the same handler |
| b. Leave `/readyz` to phase 4 | `serve` would open a connection nothing uses |

**Recommended: a.** The readiness operation is a `Module` built in `cmd/vulnfeed` around a `Pinger` interface. `spec` registers it with a nil pinger, so the contract is identical with or without a database. The ping timeout is 2 seconds, an assumption since no requirement sets one.

### D9. Container image

| Option | For | Against |
| --- | --- | --- |
| **a. Distroless `static-debian13:nonroot`** | CA certificates and tzdata for `ingest`'s HTTPS fetches (CON-007); non-root user 65532; no shell | No in-container debugging |
| b. `alpine` | Shell for debugging | More packages to patch |
| c. `scratch` | Smallest | No CA certificates or user unless copied in |

**Recommended: a.** The build is multi-stage from `golang:1.27.4-trixie` with `CGO_ENABLED=0`, `-trimpath`. Risk: an upstream module may need cgo (for example a SQLite driver) when the modules arrive. It is checked then; the PostgreSQL path itself needs no cgo.

### D10. Tests

- **Integration** (`//go:build integration`, already in `.golangci.yml`'s build tags):
  - What they run on: testcontainers v0.45.0 with the pinned PostgreSQL image. The role script is mounted into the container, so the tests exercise the real first-run path.
  - What they cover: the `database-setup` scenarios, plus `/readyz` against a live and a stopped database.
  - Where they run: locally on Podman with the CLAUDE.md `DOCKER_HOST` and Ryuk settings, and in a new CI job `integration` on the Ubuntu runner's Docker.
- **End to end** (`deploy/e2e.sh`, TEST-018 and TEST-017 in part):
  - generates throwaway passwords into a temp env file and runs compose `up --build --wait`;
  - checks `/healthz` and `/readyz` on `127.0.0.1`, checks that no host port maps PostgreSQL, and checks that the host's own network address refuses port 8080;
  - runs `ingest cve` and expects exit 2;
  - tears down with `down -v`.
  It refuses to start when port 8080 is already in use (CLAUDE.md), and uses its own compose project name so it never touches other projects' containers. Locally it runs with `podman compose`; CI gets a new `e2e` job with `docker compose`.
- **Verification-report gaps** (from `add-service-foundation`): a test that `serve` binds the resolved default (an injected listen function records the address), a subprocess test that sends SIGTERM to the built binary and expects exit 0, and `serve --config <missing>` through `runCLI` expecting exit 2.

## Risks / Trade-offs

- [A first-run init script that fails leaves an initialised volume without roles; the image never re-runs it (image docs warning)] → The script uses `set -euo pipefail` and `ON_ERROR_STOP`, and the README says to `down -v` and retry.
- [Testcontainers on rootless Podman] → The CLAUDE.md environment (`DOCKER_HOST` from `podman machine inspect`, `TESTCONTAINERS_RYUK_DISABLED=true`) already worked for S1 and S4.
- [pgx v5.13.0 is newer than the v5.9.2 the spikes ran] → The integration tests rerun the S1 and S4 guarantees on it; v5.9.2 is the fallback pin.
- [Default privileges apply only to objects created by the role that ran `ALTER DEFAULT PRIVILEGES`] → Preparation always runs as the ingest role, the same role that runs every migration; the explicit per-schema grants cover anything created otherwise.
- [The e2e script's "host network address refused" check depends on the machine having a non-loopback address] → It skips that one check, saying so, when no such address exists (CI runners have one).
- [A connection string in an environment variable can leak through `docker inspect`] → Accepted for a single-user local tool (OOS-006); D5 option b is the upgrade path.

## Migration Plan

New deployment; nothing to migrate. Rollback is reverting the change. Users who already ran a spike container are unaffected: the compose project and volume names are new.

Doc updates for the owner after this change:
- `06-ARCHITECTURE.md`: the database settings (D4) replace the single `dsn`; the status schema is `meta` (D3); the compose variables (D6); preparation runs in `ingest` (D7).
- `09-VALIDATION-PLAN.md`: TEST-018 to pass, TEST-004 to pass for the role recipe (the driver half waits for the first module), TEST-017 partial.
- ADR-008: the publish variable names.
- `08-IMPLEMENTATION-ROADMAP.md`: the gate's compose item done.

## Open Questions

- No Q- ID is touched.
- D1 to D9 were answered by the owner on 2026-11-25 (table at the top of Decisions).
- Deferrable: whether `ingest` should also run preparation when invoked with no source (for example a future `ingest all`). That is decided in `add-ingest-framework`.
