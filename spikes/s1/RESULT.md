# Spike S1 result: schema isolation through `search_path`

Run 2026-11-24 on branch `spike/s1`. Throwaway module `spikes/s1/` (module `vulnfeed.spike/s1`). Full test output: `evidence/go-test-v.log`.

## Question

TEST-001 / EXP-001, assumption A-001, ADR-002, CON-002: does `search_path=<schema>` in each upstream's DSN isolate that upstream's `AutoMigrate` into its own schema, so that the three dictionaries share one PostgreSQL database without table collisions and with no shared `fetch_meta`?

Pass criterion (EXP-001): each upstream's tables appear only in its schema. Expected result (TEST-001): no shared `fetch_meta`.

## Method as run

Versions, all verified on 2026-11-24 against the GitHub tags and the upstream `go.mod` files:

| Module | Version | Source |
| --- | --- | --- |
| github.com/vulsio/go-cve-dictionary | v0.16.2 (17c1697) | CON-003; tag exists, released 2026-05-11 |
| github.com/vulsio/go-cpe-dictionary | v0.10.0 (4c08b72) | CON-003; tag exists, released 2026-11-13; needs Go 1.27 |
| github.com/vulsio/goval-dictionary | v0.15.3 (2f5e347) | CON-003; tag exists, released 2026-05-11 |
| gorm.io/gorm / gorm.io/driver/postgres | v1.25.7 / v1.5.7 | Selected by MVS; all three upstreams require exactly these |
| github.com/jackc/pgx/v5 | v5.9.2 | Raised by MVS through testcontainers (not by the upstreams) |
| github.com/testcontainers/testcontainers-go/modules/postgres | v0.45.0 | Latest release, 2026-11-05 |
| PostgreSQL image | `docker.io/library/postgres:18.7-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71` | Docker Hub; the design names no Postgres version (see open questions) |
| Go | go1.27.4 darwin/arm64 | local toolchain |

The code path, read at the pinned tags: every upstream's `db.NewDB("postgres", dsn, false, db.Option{})` calls `OpenDB`, then its `IsGo*ModelV1` probe, then `MigrateDB()`. `OpenDB` passes the DSN through unchanged as `gorm.Open(postgres.Open(dbPath), ...)`, so pgx sends `search_path` as a startup parameter. gorm's postgres migrator (v1.5.7, `migrator.go` `CurrentSchema`) checks for existing tables with `table_schema = CURRENT_SCHEMA()`, so existence checks also follow `search_path`.

The DSN is the URL form from `06-ARCHITECTURE.md` with the parameter appended: `postgres://vulnfeed:…@host:port/<db>?sslmode=disable&search_path=<schema>`.

Commands:

```sh
cd spikes/s1
export DOCKER_HOST="unix://$(podman machine inspect "$(podman machine list --format '{{.Name}}' | head -n1 | tr -d '*')" --format '{{.ConnectionInfo.PodmanSocket.Path}}')" TESTCONTAINERS_RYUK_DISABLED=true
go vet ./...
go test -count=1 -v ./... > evidence/go-test-v.log 2>&1
```

Tests (`s1_test.go`), each in its own database on one Postgres 18.7 container:

1. **Baseline.** Each upstream is migrated alone into a fresh database's `public` schema. The snapshot records every table, every column with its data type, and every index (`information_schema.tables`, `information_schema.columns`, `pg_indexes`).
2. **`TestS1SchemaIsolation` (TEST-001 as written).** One database with `CREATE SCHEMA cve, cpe, oval`. `NewDB` runs for each upstream with `search_path` set to its schema, then `MigrateDB()` runs a second time on each driver, as a re-run of ingest would. Assertions: `public` is empty, and each schema's snapshot equals that upstream's solo baseline line for line. Then `UpsertFetchMeta` writes through each driver with a distinct `config.Revision` and `LastFetchedAt`, `GetFetchMeta` reads back through each driver, and the test counts the rows in `<schema>.fetch_meta`.
3. **`TestS1Concurrent`.** The same as step 2, but the three `NewDB` calls run concurrently, as a parallel `ingest all` might.
4. **`TestHazardMissingSchema`.** `search_path` names a schema that does not exist.
5. **`TestHazardPublicTable`.** The schemas exist, but `public` already holds an unrelated table.

## Evidence

From `evidence/go-test-v.log`:

```text
baseline cve: 94 tables, 1014 snapshot lines
baseline cpe: 2 tables, 33 snapshot lines
baseline oval: 12 tables, 98 snapshot lines
schema cve tables (94): cisco_bug_ids … fetch_meta … nvds … vulnchecks
schema cpe tables (2): categorized_cpes fetch_meta
schema oval tables (12): advisories bugzillas components cpes cves debians definitions fetch_meta packages references resolutions roots
GetFetchMeta: cve="rev-cve"/2001 cpe="rev-cpe"/2002 oval="rev-oval"/2003
cve.fetch_meta rows: 1
cpe.fetch_meta rows: 1
oval.fetch_meta rows: 1
--- PASS: TestS1SchemaIsolation (1.13s)
--- PASS: TestS1Concurrent (0.50s)

NewDB cve with search_path=cve but no schema: err=… ERROR: no schema has been selected to create in (SQLSTATE 3F000)
  (same for cpe and oval; nothing leaked into public)
--- PASS: TestHazardMissingSchema (0.06s)

NewDB cve on a fresh schema with a table in public: err=Failed to NewDB. Since SchemaVersion is incompatible, delete Database and fetch again.
NewDB cpe on a fresh schema with a table in public: err=Failed to NewDB. Since SchemaVersion is incompatible, delete Database and fetch again.
NewDB oval on a fresh schema with a table in public: err=<nil>
NewDB cve on a migrated schema with a table in public: err=<nil>
NewDB cpe on a migrated schema with a table in public: err=<nil>
--- PASS: TestHazardPublicTable (0.73s)
ok  	vulnfeed.spike/s1	3.961s
```

What the evidence shows:

- All three schemas match their solo baselines exactly (tables, columns with types, and indexes), both after a second `MigrateDB()` and with concurrent migrations. `public` stays empty. If `fetch_meta` had been shared, the second migrator would have added its own revision column (`go_cpe_dict_revision` and so on) to the first one's table, and the snapshot comparison would have failed.
- Each `fetch_meta` holds one row, and each driver reads back its own revision and timestamp.
- The first run failed only because of a fault in my test, not in isolation. `UpsertFetchMeta` overwrites the revision with the upstream's `config.Revision`, an ldflags variable that is empty in an embedded build. The test now sets those variables. This is consequence 3 below.

## Verdict

**PASS.** Each upstream's tables appear only in its own schema, and no `fetch_meta` is shared (EXP-001, TEST-001).

The spike also found two preconditions that the design doesn't state yet (consequences 1 and 2). They don't change the verdict, but `ingest` has to meet them.

## Consequences

### For the linked IDs (proposed doc updates; nothing under `docs/` was edited)

| ID | Now | Proposed |
| --- | --- | --- |
| TEST-001 (`09-VALIDATION-PLAN.md`) | not-run | pass (2026-11-24, `spikes/s1/RESULT.md`) |
| A-001 (`02-REQUIREMENTS.md`) | assumption, risk high | validated by S1. The A table has no status column, so this needs one, or a note in the row |
| ADR-002 Status | Accepted (mechanism pending spike S1) | Accepted; mechanism validated by S1. The reversal trigger did not fire, so the one-database-per-source fallback is not needed |
| ADR-002 "New risks" | `search_path` might not isolate `AutoMigrate` | Retired. Replace it with consequences 1 and 2 below |
| `05-ARCHITECTURE-EVALUATION.md` | candidate A feasibility "provisional" until S1 | No longer provisional for CON-002 |
| Phase 0 gate (`08-IMPLEMENTATION-ROADMAP.md`) | S1, S2, S4 pass or fallback chosen | S1 done; S2 and S4 remain |

### New facts the design should record

1. **`ingest` must create the schema before `NewDB`.** If the schema named in `search_path` doesn't exist, `CURRENT_SCHEMA()` is NULL and every upstream migration fails with SQLSTATE 3F000. This failure is safe, since nothing leaks into `public`. Proposed default: `ingest` runs `CREATE SCHEMA IF NOT EXISTS <schema>` with its migrating role before it calls `NewDB`.
   - Alternative: a compose init script creates the schemas once. That breaks for users with their own Postgres (NFR-004).
   - The read-only `serve` role also needs `USAGE` on each schema. That belongs to S4.
2. **Nothing may live in `public` before cve and cpe have migrated.** When their own `fetch_meta` is absent, `IsGoCVEDictModelV1` and `IsGoCPEDictModelV1` count *any* table in `public` as a v1 database. `NewDB` then refuses with "SchemaVersion is incompatible, delete Database and fetch again", which is misleading. goval is not affected, because its probe is `HasColumn`. Once a schema has migrated, the probe passes and the hazard is gone.
   - This bears on where the service's own status table goes (FR-011, BR-004). `02-REQUIREMENTS.md` mentions "its status table", but no doc places it yet.
   - Options:
     - (a) a dedicated schema, for example `vulnfeed` or `meta`;
     - (b) `public`, created only after every upstream has migrated;
     - (c) `public`, with the probe worked around.
   - **Recommended default: (a).** It keeps `public` empty by construction, and it matches the schema-per-owner pattern of ADR-002. (b) depends on ordering and breaks the first time someone enables cve after another source has run. (c) means patching around upstream.
   - This is your decision.
3. **Embedded builds leave the upstream revision empty.** `UpsertFetchMeta` stamps `fetch_meta.*_revision` from each upstream's `config.Revision`, which upstream sets through ldflags. When the module is imported, that is the empty string unless we set it.
   - Options:
     - (a) `ingest` sets `config.Revision` at startup from `runtime/debug.ReadBuildInfo()`, using the module version, for example `v0.16.2`. No build flags needed.
     - (b) the build passes `-ldflags -X github.com/vulsio/<repo>/config.Revision=…`.
     - (c) leave it empty, and report versions only from our own status table.
   - **Recommended default: (a),** because the value then can't drift from `go.mod`.
   - This matters for the `/readyz` schema-version check and `/v1/sources` (phase 4, FR-011). It is a setter of upstream globals of the same kind as the viper keys, so under the CLAUDE.md invariant it should also happen in `ingest` only.

### Doc drift found along the way

- **ADR-002's Context says go-cve and goval both define `Reference` (table `references`).** At go-cve v0.16.2 that is not true. `models.Reference` is an embedded struct (`NvdReference` embeds it, as do `JvnReference` and others), and no bare `references` table is created. Only goval creates `references`. At the pinned versions, the only table-name collision is `fetch_meta`, which is present in all three. The decision still holds, because the `fetch_meta` collision alone forces it. The API-level DTO naming rule (`CveReference` and `OvalReference`) is unaffected.
- **The design never names a PostgreSQL version.** CON-002 says only "PostgreSQL". This spike used 18.7. Compose has to pin an image by digest, so the major version needs choosing.

### Not covered by this spike

- No data was loaded; only migrations and `fetch_meta` were exercised. Reads through `OpenDB()` alone, as a read-only role, are S4 (TEST-004).
- Only the URL DSN form was tested, not the keyword form (`host=… search_path=cve`), and not a connection pooler such as PgBouncer in transaction mode, which can drop startup parameters. Neither appears in the design.
- MSRC (`msrc` schema) is our own code with our own migrations, so it wasn't part of this spike.
- `TEST-001` ran against Postgres 18 only.

## Open questions

No existing Q- ID is touched: S1 was gated by A-001, not by an open question. The spike raised three new questions, and the owner settled all three on review.

## Owner decisions (2026-11-24, on review of this result)

| # | Question | Decision | Doc updates it implies (owner) |
| --- | --- | --- | --- |
| D1 | Home of the service's status table (consequence 2) | (a) A dedicated schema of its own, never `public`. Working name `meta`; the final name is set when the status table is designed. | ADR-002 Decision: add the status schema next to `cve`, `cpe`, `oval` and `msrc`. CON-002: list it. `06-ARCHITECTURE.md`: give the status table a home. |
| D2 | Upstream revision in `fetch_meta` (consequence 3) | (a) At startup, `ingest` sets each upstream's `config.Revision` from the Go module version in `runtime/debug.ReadBuildInfo()`. It is a write to upstream globals, so it happens in `ingest` only, like the viper keys. | CLAUDE.md and `openspec/config.yaml` invariants: extend the "ingest only" rule from the viper keys to `config.Revision`. `06-ARCHITECTURE.md` ingest section. |
| D3 | PostgreSQL major version | 18.7, the version this spike ran on. The spike used `docker.io/library/postgres:18.7-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71`. The image variant (alpine or Debian) and the digest compose pins are still to be chosen in the phase 0 skeleton. | CON-002: name PostgreSQL 18. `06-ARCHITECTURE.md` and compose: pin 18.7 by digest. |

Consequence 1 (`CREATE SCHEMA IF NOT EXISTS` in `ingest` before `NewDB`) applies to the status schema too.
