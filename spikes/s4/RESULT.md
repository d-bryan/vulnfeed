# Spike S4 result: `serve` reads through upstream drivers as a read-only role

Run 2026-11-24 on branch `spike/s4`. Throwaway module `spikes/s4/` (module `vulnfeed.spike/s4`). Full test output: `evidence/go-test-v.log`.

## Question

TEST-004 / EXP-004, assumption A-004, NFR-005, ADR-001, ADR-002: can `serve` construct each upstream `RDBDriver` and call only `OpenDB()`, never `NewDB()` or `MigrateDB()`, under a read-only database role, with queries succeeding and no write attempted?

Pass criterion (EXP-004): queries succeed and no write is attempted. Fallback (package snapshot, "Spikes (phase 0)"): grant `serve` a role limited to migrations, and document why.

## Method as run

Versions are the same as S1, re-checked 2026-11-24: go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, goval-dictionary v0.15.3 (CON-003 tags); gorm v1.25.7 and gorm postgres driver v1.5.7 (selected by MVS, as the upstreams require); pgx v5.9.2; testcontainers-go postgres v0.45.0; image `docker.io/library/postgres:18.7-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71` (D3 from S1); go1.27.4 darwin/arm64.

What the code says, at the pinned tags:
- In all three upstreams, `RDBDriver` is `struct { name string; conn *gorm.DB }`, with both fields unexported.
- `name` is set only by the unexported `newDB(dbType)`. The only exported constructor is `NewDB`, which always runs `OpenDB`, then the `IsGo*ModelV1` probe, then `MigrateDB`. Upstream `master` was checked on 2026-11-24 (go-cve 75fe888, go-cpe 4c08b72, goval 5e5e5a0) and has the same API.
- `OpenDB` does `switch r.name { case "postgres": … default: error }`.
- `r.name` is read only by `Name`, `OpenDB`, `CloseDB`, `MigrateDB` and the V1 probe. The query methods (`Get`, `GetByCveID`, `GetVendorProducts`, …) never read it.
- `viper.Get*` in `db/rdb.go` is called only from `Insert*` paths, so the read path needs no viper key.

Roles. These are created once by an admin step, which a superuser stands in for here:

```sql
CREATE ROLE vulnfeed_ingest LOGIN PASSWORD '…';
CREATE ROLE vulnfeed_serve  LOGIN PASSWORD '…';
GRANT CONNECT, CREATE ON DATABASE vulnfeed TO vulnfeed_ingest;
GRANT CONNECT ON DATABASE vulnfeed TO vulnfeed_serve;
ALTER ROLE vulnfeed_serve SET default_transaction_read_only = on;
ALTER ROLE vulnfeed_serve SET log_statement = 'all';   -- spike audit only
```

`ingest` then runs as `vulnfeed_ingest`, with no per-schema grants by an admin:

```sql
ALTER DEFAULT PRIVILEGES GRANT USAGE ON SCHEMAS TO vulnfeed_serve;
ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO vulnfeed_serve;
CREATE SCHEMA IF NOT EXISTS cve;  -- likewise cpe, oval (S1 consequence 1)
```

Next, `ingest` sets the viper keys `batch-size=50` and `threads=runtime.NumCPU()`, and sets each upstream's `config.Revision` from `debug.ReadBuildInfo()` (D2). Then, for each source, it runs `NewDB`, inserts one record through the upstream API (`InsertFortinet` for CVE-2099-0001, `InsertCpes` with one NVD CPE, `InsertOval` with one Red Hat 9 definition) and calls `UpsertFetchMeta`.

`serve` phases, all as `vulnfeed_serve` with `search_path=<schema>`. Each phase writes a marker into the server log:

| Test | What `serve` does |
| --- | --- |
| `TestMethodAsWritten` | EXP-004 literally: `(&db.RDBDriver{}).OpenDB("postgres", dsn, false, db.Option{})` for each upstream |
| `TestW2ReflectName` | W2: zero-value `RDBDriver`, write the unexported `name` field through `reflect` and `unsafe`, then `OpenDB()` only, then the reads |
| `TestW3Linkname` | W3: pull upstream's own `db.newDB` through `//go:linkname` (`linkname.go`, plus an empty `linkname.s`), then `OpenDB()` only, then the reads |
| `TestW1NewDBAsServe` | W1: `NewDB` as `serve` on an up-to-date schema, then the reads |
| `TestW1StaleSchemaAsServe` | W1 on a stale schema: `ingest` drops `categorized_cpes.other`, then `serve` calls `NewDB` |
| `TestZAudit` | Classifies every statement `vulnfeed_serve` sent, per phase, from the Postgres log |

The reads:
- cve: `Get`, `GetCveIDs`, `CountFortinet`, `GetFetchMeta`
- cpe: `GetVendorProducts`, `GetCpesByVendorProduct`, `IsDeprecated`, `GetFetchMeta`
- oval: `GetByCveID`, `CountDefs`, `GetLastModified`, `GetFetchMeta`

Each read must return the inserted row.

Command:

```sh
cd spikes/s4
export DOCKER_HOST="unix://$(podman machine inspect "$(podman machine list --format '{{.Name}}' | head -n1 | tr -d '*')" --format '{{.ConnectionInfo.PodmanSocket.Path}}')" TESTCONTAINERS_RYUK_DISABLED=true
go vet ./... && go test -count=1 -timeout 180s -v ./... > evidence/go-test-v.log 2>&1
```

## Evidence

From `evidence/go-test-v.log`, with progress-bar noise trimmed:

```text
&cve.RDBDriver{}.OpenDB("postgres", ...): err=Not Supported DB dialects. r.name:
&cpe.RDBDriver{}.OpenDB("postgres", ...): err=Not Supported DB dialects. r.name:
&oval.RDBDriver{}.OpenDB("postgres", ...): err=Not Supported DB dialects. r.name:
--- PASS: TestMethodAsWritten

reads OK: cve Get(CVE-2099-0001) fortinets=1, GetCveIDs=[CVE-2099-0001], CountFortinet=1; cpe vendorProducts=1, cpes=[cpe:/a:spikevendor:spikeproduct:1.0], deprecated=false; oval GetByCveID defs=1, CountDefs=1
fetch_meta revisions (D2): cve="v0.16.2" cpe="v0.10.0" oval="v0.15.3"
--- PASS: TestW2ReflectName
linkname newDB types: *db.RDBDriver *db.RDBDriver *db.RDBDriver
reads OK: (same as above)
--- PASS: TestW3Linkname
NewDB as vulnfeed_serve: cve err=<nil>; cpe err=<nil>; oval err=<nil>
reads OK: (same as above)
--- PASS: TestW1NewDBAsServe
NewDB cpe as vulnfeed_serve on a stale schema: err=Failed to migrate db. err: Failed to migrate. err: ERROR: cannot execute ALTER TABLE in a read-only transaction (SQLSTATE 25006)
--- PASS: TestW1StaleSchemaAsServe

phase as-written  statements=0    kinds=map[]                    writes=0 errors=0
phase W2-reflect  statements=43   kinds=map[--:6 SELECT:37]      writes=0 errors=0
phase W3-linkname statements=43   kinds=map[--:6 SELECT:37]      writes=0 errors=0
phase W1-newdb    statements=1731 kinds=map[--:6 SELECT:1725]    writes=0 errors=0
phase W1-stale    statements=41   kinds=map[--:2 ALTER:1 SELECT:38] writes=1 errors=1
  write attempted: ALTER TABLE "categorized_cpes" ADD "other" varchar(255)
  server error: cannot execute ALTER TABLE in a read-only transaction
ok  	vulnfeed.spike/s4	2.384s
```

The `--` statements are pgx's connection ping: `pgconn.go:2030` in pgx v5.9.2 sends `-- ping`, and gorm pings when it opens a connection.

Faults in my first runs, kept here because two of them are findings:
1. **The first run hung for over 10 minutes inside `ingest`, not `serve`.** `go-cpe` `models.ConvertToModels` sizes its worker pool from `viper.GetInt("threads")`. Unset, that is 0, so `util.GenWorkers(0, 0)` starts no workers and the first task send blocks forever. Postgres showed the session `idle in transaction`, waiting on the client. Upstream's CLI defaults `threads` to `runtime.NumCPU()` (`commands/fetch.go:20`). See consequence 2.
2. **The second run failed one assertion.** go-cpe stores and returns the URI binding (`cpe:/a:spikevendor:spikeproduct:1.0`) even when given the 2.3 formatted string. That was my test's mistake, but it bears on FR-006 DTOs (consequence 5).

## Verdict

**PARTIAL.**

- **The property EXP-004 tests holds.** Through upstream drivers opened with `OpenDB()` only, all 12 reads succeed against real rows, under a role that can only `SELECT` and that runs read-only transactions, and the server log shows zero write attempts (W2 and W3).
- **The method as written does not work.** "Construct `RDBDriver`, call `OpenDB()` only" can't be done through the upstreams' public API. A driver constructed from outside the package has an empty dialect name, and `OpenDB` rejects it. Every path that meets the criterion either reaches an unexported symbol (W2, W3) or goes through `NewDB`, which runs `MigrateDB` (W1).

The snapshot fallback (a role limited to migrations) is **not needed**. Even W1 runs under the fully read-only role, because on an up-to-date schema `MigrateDB` only introspects (1,725 SELECTs, no DDL).

## Consequences

### The mechanism decision (owner)

What `serve` uses to get a driver, with evidence from this run:

| Option | Meets EXP-004 | Fits ADR-001 and the CLAUDE.md invariant | Break mode on an upstream bump | Cost |
| --- | --- | --- | --- | --- |
| **O1. `//go:linkname` to upstream `db.newDB`, then `OpenDB()` only (W3)** | yes: 43 statements, 0 writes | yes: `OpenDB()` only, no `MigrateDB` | Loud, at link time, if `newDB` is renamed or its signature changes. Go 1.23+ restricts linkname only for standard-library internals (go1.23 release notes); third-party pulls still link, as shown on go1.27.4 | Three bodyless declarations, an empty `.s` file and `import _ "unsafe"` in the module that owns each driver |
| O2. `reflect` and `unsafe` write to `RDBDriver.name` (W2) | yes: 43 statements, 0 writes | yes | Runtime panic, at `serve` start, if the field is renamed. Silent if its meaning changes | Smaller code, but the failure only shows when `serve` starts, not at build time |
| O3. `NewDB` in `serve` under the read-only role (W1) | Queries succeed with no write on an up-to-date schema. On a stale schema it fails closed with SQLSTATE 25006 | **No.** It contradicts ADR-001 ("`serve` must skip `MigrateDB()`"), `06-ARCHITECTURE.md` ("drivers opened with `OpenDB()` only") and the CLAUDE.md invariant, so it needs a superseding ADR | None from upstream API changes | About 0.6 s and 1,725 catalog queries per `serve` start. S1's `public`-table V1 probe hazard also applies to `serve` |
| O4. Upstream PR: an exported, non-migrating constructor, for example `db.NewRDBDriver(dbType)` (UNVERIFIED: not proposed upstream yet) | not testable now | yes | None once merged | Depends on upstream review and a release, and needs a CON-003 re-pin |
| O5. Our own gorm reads over upstream `models`, without the upstream `db` package | likely | Partly: same models, but we would reimplement upstream query logic (for example `GetByCveID`'s preloads and per-family filtering) | Query drift on every bump | Largest |

**Recommended default: O1 now, O4 in parallel.**
- **O1** keeps every accepted ADR and invariant intact. It calls upstream's own constructor, so any future setup `newDB` gains comes along. It fails at build time on the weekly bump PR, not in production.
- **O4** removes the hack once upstream ships an exported constructor.
- A unit test per source module should assert that `newDB("postgres")` returns a driver whose `Name()` is `"postgres"`. That makes the dependency visible to the bump PR.
- **O3** is the fallback if you'd rather avoid linkname. It needs a superseding ADR.

### Proposed doc updates (nothing under `docs/` was edited)

| ID | Now | Proposed |
| --- | --- | --- |
| TEST-004 (`09-VALIDATION-PLAN.md`) | not-run | partial (2026-11-24, `spikes/s4/RESULT.md`); becomes pass once the mechanism is chosen and implemented with the role setup below |
| A-004 (`02-REQUIREMENTS.md`) | assumption, medium | Validated with a caveat: true for the read path and the role, but `OpenDB()` alone needs a driver built by upstream's unexported `newDB` |
| ADR-001 Consequences | "`serve` must skip `MigrateDB()`" | Add: "`serve` builds drivers through the unexported `newDB` (go:linkname) until upstream exports a constructor" (O1). Under O3, supersede this line |
| NFR-005 | `serve` uses a read-only DB role | Holds. Record the role recipe below as the implementation |
| `06-ARCHITECTURE.md` roles | "read-only" and "can migrate and write" | Add the grant recipe and the "ingest-only upstream globals" list below |
| Phase 0 gate (`08-IMPLEMENTATION-ROADMAP.md`) | S1, S2, S4 pass or fallback chosen | S1 done. S4 needs your mechanism choice. S2 remains |

### New facts the design should record

1. **The role recipe works with no per-schema admin step.**
   - **Admin, once:** two roles, `CONNECT` (and `CREATE` for ingest) on the database, and `default_transaction_read_only = on` for `serve`.
   - **`ingest`, as its own role:** `ALTER DEFAULT PRIVILEGES GRANT USAGE ON SCHEMAS` and `GRANT SELECT ON TABLES` to `serve`, then `CREATE SCHEMA IF NOT EXISTS`.
   - **Effect:** every schema and table `ingest` creates later, including the D1 status schema, is readable by `serve` with no further grants.
   - **Two layers stop writes:** `default_transaction_read_only` (it stopped the stale `ALTER` with 25006) and the missing privileges.
2. **The CLAUDE.md "ingest-only viper keys" list is wrong.** It names `batch-size`, `log-json` and `debug-sql`.
   - **`debug-sql` is not a viper key** in any library path at these tags; it is `OpenDB`'s `debugSQL` argument.
   - **Keys library code (outside `commands/` and `server/`) actually reads:**

     | Key | Read in | Upstream CLI default |
     | --- | --- | --- |
     | `batch-size` | all three, `db/` | cve 5, cpe 100, goval 25 |
     | `log-json` | all three, `db/` | false |
     | `http-proxy` | all three, fetchers | "" |
     | `threads` | go-cpe `models.ConvertToModels`, `fetcher/jvn` | `runtime.NumCPU()`. **Unset it deadlocks silently** |
     | `wait` | go-cpe `fetcher/jvn` | 0 |
     | `full` | go-cve `fetcher/nvd` | false |
     | `without-jvncert` | go-cve `fetcher/jvn` | false |
     | `no-details` | goval `models/<distro>` (whether OVAL details are kept) | false |

   - **Proposed default:** `ingest` sets every key in this table explicitly, at startup, to upstream's CLI default (with `http-proxy` from our config). A startup test should assert they are set.
   - **`batch-size` is one global with three different upstream defaults.** Either pick one value, or set it per source and run sources one at a time. Concurrent per-source values would race. This needs your choice. The recommended default is one value, 25, the smallest default among the sources `ingest` writes in bulk (UNVERIFIED for performance; NFR-003 measures it).
   - **`serve` needs none of these keys:** `viper.Get*` in `db/rdb.go` is called only from `Insert*` paths.
3. **D2 works.** `ingest` set `config.Revision` from build info, and `fetch_meta` holds `v0.16.2`, `v0.10.0` and `v0.15.3`.
4. **`MigrateDB` on a stale schema fails closed under `serve`.** This doesn't argue for O3. But `/readyz` (phase 4) gets the same signal far more cheaply by comparing `fetch_meta.SchemaVersion` with each upstream's `models.LatestSchemaVersion`.
5. **go-cpe normalizes CPEs.** It stores and returns the CPE 2.2 URI binding (`cpe:/…`) as `CpeURI`, with the 2.3 formatted string in `CpeFS`, whichever form the feed gave. FR-006's DTO should choose which form it exposes, or expose both. This belongs to phase 2 design.

### Not covered by this spike

- Only one row per table, so no performance claims.
- The JVN, NVD and other fetchers were not run. Inserts went through the upstream `Insert*` methods with hand-built records.
- MSRC (own code, own migrations) was not part of this spike.
- Connection poolers: as in S1, untested.

## Open questions

No existing Q- ID is touched: S4 was gated by A-004. New, for the owner:

- **Mechanism for `serve` drivers:** O1 (linkname) plus O4 (upstream PR), or O3 (`NewDB` in `serve` with a superseding ADR), or another option from the table. Recommended default: O1 plus O4.
- **`batch-size` policy:** one global value or per source with serialized ingest. Recommended default: one value.
- **Upstream PR (O4):** do you want one proposed to vulsio? It would be outward-facing, so it's yours to open.
