# Design

## Context

The proposal (Why) lists the six review findings. The current state:

- **Compose** (`deploy/compose.yaml`): `vulnfeed` (serve, lines 35-60) and the one-shot `ingest` (lines 67-85) set no `security_opt`, `cap_drop`, `read_only`, memory setting or `GOMEMLIMIT`. Both images already run as UID 65532 (`Dockerfile:26-27,47,54`). `serve` writes no file: the only file writes in non-test code are `spec`'s (`cmd/vulnfeed/spec.go:51,56`) and `msrc` ingest's temporary files (`internal/source/msrc/fetch.go:129`, `load.go:58`). `ingest` writes a lot under `/tmp`: GHCR artifacts unpack there (8.68 GiB peak, `add-cpe-module` `measurements.md`), and `XDG_CACHE_HOME=/tmp/cache` (`Dockerfile:38`).
- **Role script**: `deploy/initdb/10-roles.sh:11-17` passes both passwords to psql as `-v ingest_password=… -v serve_password=…`, so they are in psql's argv. `deploy/sql/roles.sql:18,23` runs a plain `CREATE ROLE … PASSWORD :'…'`, and line 13 says the script cannot be re-run. `deploy/README.md:192-202` gives the same `-v` command for an existing PostgreSQL and says it must not be re-run. A re-run fails at `CREATE ROLE`, and with PostgreSQL's default `log_min_error_statement = ERROR` the failing statement is logged with its password.
- **CI** (`.github/workflows/ci.yml`): six jobs, `lint` (line 16), `test` (31), `integration` (42), `e2e` (55), `spec` (67) and `openspec` (81). None sets `timeout-minutes`, so each may run for GitHub's default of 360 minutes.
- **Licences**:
  - `third_party/` holds only `goval-dictionary/` (`LICENSE` and `README.md`).
  - `internal/source/oval/glue.go:3-16` carries the Apache-2.0 notice for all eight `glue_<distro>.go` files, but the files themselves carry none.
  - `pages.go:216-253` copies goval's `major` and `filterByRedHatMajor` (and `normalizeRelease` restates `formatFamilyAndOSVer`'s release rules) without a notice, and `third_party/goval-dictionary/README.md` does not list the file.
  - `.dockerignore` admits only `go.mod`, `go.sum`, `cmd/` and `internal/`, so neither image can carry `third_party/`.
  - CON-004 requires the LICENSE and NOTICE of the three Apache-2.0 upstreams and windows-vuln-feed's MIT licence. Checked at the pinned refs with `gh api repos/vulsio/<repo>/contents?ref=<ref>`, none of the four has a NOTICE file. Each has a `LICENSE`: go-cve-dictionary v0.16.2 (`17c1697f`) and go-cpe-dictionary v0.10.0 (`4c08b72e`) are both Apache-2.0 with blob `39b8a558`; goval-dictionary v0.15.3 (`2f5e347e`) is Apache-2.0 with blob `8dada3ed`, the same as `third_party/goval-dictionary/LICENSE` (`git hash-object`); windows-vuln-feed `eaf98924` is MIT with blob `3827b003`.
- **Memory**:
  - The CPE list cache keeps per-pair lists in an LRU bounded by count, 128 entries (`internal/source/cpe/lists.go:22`), not by bytes. The owner's 512 MB budget (`add-cpe-module` O6) was measured with ten pair lists built, not 128 of the largest.
  - The recorded `serve` figures: CVE caches about 156 MB of container memory (06 "Pagination"); CPE caches 379 to 424 MB, within O6's 512 MB; OVAL's 30 advisory lists about 111.4 MB of live data, under O10's 128 MB gate, with the container at about 640 MB once every list is built (recorded, not gated).
- **TLS**: `internal/config/config.go:193-194` defaults the DSNs to `postgres://vulnfeed_<role>@127.0.0.1:5432/vulnfeed`, with no `sslmode`. pgx v5.13.0 then defaults to `prefer` (`pgconn/config.go:111,711` at that tag). The compose DSNs set `sslmode=disable` on the compose network (`compose.yaml:52,80`).
- **Container engine**: locally Podman 6.2.1 drives compose through the external provider Docker Compose v5.6.1 (`podman compose version`), which talks to Podman's Docker-compatible API. CI uses Docker (`ci.yml:64`).

## Goals / Non-Goals

**Goals:**
- The settings in the spec delta (`specs/local-deployment/spec.md`), set so that both engines, Podman through its compat API and Docker in CI, apply them the same way, and the existing e2e checks (TEST-017, TEST-018) keep passing.
- Settings that `harden-e2e-checks` can assert on running containers with `inspect` (its proposal, "Container settings").
- A drift guard for the copied goval code's notices and for the licence files, so an upstream bump cannot leave them stale silently.

**Non-Goals:**
- **The `postgres` service.** CR-039 names the two vulnfeed services. The official PostgreSQL entrypoint starts as root and needs capabilities such as `CHOWN`, `SETUID` and `SETGID` to prepare the data directory and drop to `postgres`. Hardening that third-party image is not in this change.
- **A read-only root filesystem for `ingest`.** It writes several GiB under `/tmp`. A tmpfs would hold that in memory, and a volume would change the deployment's storage. It stays writable, as the spec says.
- **Licence texts for every statically linked Go module** (Huma, pgx, gorm, viper, log15 and others). CON-004 names the four upstreams, and the proposal follows it. Raised as a new question below.
- **TLS to PostgreSQL** (OOS-006). CR-057 gets a README note only.
- **Automated e2e assertions** of the new settings and of the licence files in the images. `deploy/e2e.sh` belongs to `harden-e2e-checks`, which comes after this change (its proposal, "Depends on"). This change verifies the settings once by hand (tasks) and keeps `make e2e` green.
- **`make check` and the lint-job additions of CR-042** (`go mod tidy -diff`, `go mod verify`): `strengthen-test-suite`.
- **New configuration keys** from `harden-serve-http` or `bound-serve-database-access`: `deploy/config.yaml` is not touched here.

## Decisions

### Owner decisions

The proposal expected none. Planning raised three, each a tradeoff that no document settles. The owner answered all three on 2026-11-26, each with the recommended option. The settled items (D4's placement in compose, D6's CI timeouts, D7's licence path, the two drift tests, the `.dockerignore` and `.env.example` edits and the three new `third_party/` folders) were shown to the owner at the same time and stand.

| ID | Question | Options | Status |
|---|---|---|---|
| O1 | Does the `ingest` service get a hard `mem_limit` (CR-039's "optionally")? | a. None. b. `mem_limit: ${VULNFEED_INGEST_MEM_LIMIT:-10g}`. c. An opt-in variable with no default limit | **a**, no limit (owner, 2026-11-26; D3) |
| O2 | `serve`'s `GOMEMLIMIT` default (CR-055)? | a. `1GiB`. b. `768MiB`. c. Measure every module's caches full, then set the measured peak | **a**, `1GiB`, with D4's CPE-cache measurement and stop conditions (owner, 2026-11-26) |
| O3 | Does the role script also turn off statement logging for its own session? | a. Yes. b. No: the proposal's two items only, plus a README warning | **a**, the four session `SET`s; the README says `pg_stat_statements` is not covered (owner, 2026-11-26; D5) |

### D1. Privileges: `no-new-privileges` and `cap_drop: [ALL]` on `vulnfeed` and `ingest`

Both services get:

```yaml
security_opt:
  - no-new-privileges:true
cap_drop:
  - ALL
```

- **Syntax.** The compose reference allows `no-new-privileges`, `no-new-privileges=true` or `no-new-privileges:true` (docker/docs `content/reference/compose-file/container-spec.md`, `security_opt`). The `:true` form matches CR-039's wording. Podman v6.2.1's compat create passes `HostConfig.SecurityOpt` to `FillOutSpecGen`, whose `CutSecurityOpt` splits on `=` or `:` and accepts `no-new-privileges` with a boolean value (`pkg/specgenutil/createparse.go:327-332`, `pkg/specgenutil/specgen.go:793-801` at tag `v6.2.1`). `cap_drop` is a list of capability names (compose-spec `container_spec.md`); Podman passes `HostConfig.CapDrop` through (`pkg/api/handlers/compat/containers_create.go:496`).
- **Why it holds.** Both processes already run as UID 65532. A non-root process has no effective capabilities, so dropping them shrinks only the bounding set, and `no-new-privileges` stops any setuid binary from raising privileges. `serve` listens on 8080, above 1024, so it needs no `NET_BIND_SERVICE`. `git restore` in `ingest` needs no capability or setuid. `make e2e` is the proof: it runs `git` through the GHCR feed (`compose run --rm ingest cve --feed paloalto`) and serves on the published port.
- **Alternatives.** Drop a named list instead of `ALL`: weaker, and a list has to be maintained. Set `USER` and caps in the Dockerfile: Dockerfiles cannot drop capabilities; that is a runtime setting.

### D2. `read_only: true` on `vulnfeed` only

- `serve` writes nothing (Context), and its settings file is already mounted `:ro` (`compose.yaml:46`).
- **Engine difference.** Podman's compat create sets `ReadWriteTmpFS: true` (`containers_create.go:547`, "podman default"). For a read-only container, `specgen.go:724-728` then adds writable tmpfs mounts, as `podman run --read-only` does. Which paths it mounts (`/tmp`, `/var/tmp`, `/run` and others) is UNVERIFIED in detail and does not matter here. Docker adds none. Since `serve` writes nothing, it behaves the same on both. No `tmpfs:` key is added, because nothing needs one.
- **Alternative:** also `read_only` on `ingest`, with a volume for `/tmp`. Out of scope (Non-Goals).

### D3. No hard memory limit on `ingest` (O1: a, owner decision)

- **Evidence.** Measured ingest peaks: CVE 6.3 GiB (`add-cve-module`), OVAL 6.72 GiB during SLES 15 (`add-oval-module` `measurements.md:37`; spike S3 measured 6,979 MiB of heap for SLES 15 alone), CPE 4.79 GiB. All were taken on a 12 GiB Podman machine.
- **a. None (recommended; chosen by the owner).** A limit that fits a developer machine sits close to those peaks. Feed growth would then end in an OOM kill. The kernel kills the whole process, so `ingest` never records the item `unavailable` (ADR-006 skip-and-flag does not run). The interrupted transaction rolls back, so the old data stays. The run lock is released when its connection closes. Unbounded reads, the real denial-of-service vector, are fixed in code (`harden-ingest-fetch`). The README already tells users to size the Podman machine (`deploy/README.md:52-53`).
- **b. `mem_limit: ${VULNFEED_INGEST_MEM_LIMIT:-10g}`.** This caps runaway growth at about 1.5 times the largest peak, and an override is possible. On a Podman machine smaller than 10 GiB the VM limit is reached first, so it does nothing there. It still has the OOM-kill drawback when SLES grows. The compose `mem_limit` key takes a byte value (compose-spec `container_spec.md`).
- **c. An opt-in variable that defaults to unlimited.** It needs compose interpolation to produce a value that means "no limit" (for example `0`). That is UNVERIFIED for Docker Compose v5.6.1 against Podman's API, and it would need a check at apply.
- No `GOMEMLIMIT` for `ingest` under any option: its heap is live data, so a soft limit would only add GC work.

### D4. `GOMEMLIMIT` for `serve`, set in compose (O2: a, owner decision)

**Where.** Compose, not the Dockerfile:

```yaml
GOMEMLIMIT: ${VULNFEED_SERVE_GOMEMLIMIT:-1GiB}
```

- Compose already sets every runtime setting of `serve` from `deploy/.env` with a default (`VULNFEED_STALE_AFTER`, the publish address), and the image is run only through compose (06 "Local deployment").
- The Dockerfile's `ENV` lines are image properties that correctness depends on (`ingest`'s git hardening, its cache directory).
- `${VAR:-default}` uses the default when the variable is empty too, so an empty `.env` line cannot leave `serve` with no limit.
- `deploy/.env.example` documents the variable.

**Format.** "a numeric value in bytes with an optional unit suffix … B, KiB, MiB, GiB, and TiB"; `off` or empty disables it; a malformed value stops the program at start ("malformed GOMEMLIMIT") (`runtime/debug.SetMemoryLimit` and `runtime/mgcpacer.go` `readGOMEMLIMIT`). The limit is soft: the GC collects more often near it, and above it the GC may run almost continuously, but the program keeps working. It counts all memory the Go runtime maps, not only live heap.

**Value (O2):**
- **a. `1GiB` (recommended; chosen by the owner).** The sum of `serve`'s recorded cache figures is 796 MB: CVE 156 MB (06 "Pagination"), the CPE budget of 512 MB (O6) and the OVAL lists' 128 MB gate (O10). `1GiB` (1,074 MB) adds about 35 % on top for the garbage that cache builds create: OVAL's container alone reached about 640 MB while building its lists. It is far below any machine that can ingest (12 GiB measured), so it limits runaway growth without making the GC work hard on legitimate data.
- **b. `768MiB` (805 MB).** The sum alone. It is tighter, but the GC works harder once every cache is built, and builds run close to the limit.
- **c. Measure first.** Run full `cve`, `cpe` and `oval` ingests (about 35 minutes and about 3.5 GB of downloads), build every module's caches, and set the limit to the measured container peak rounded up. This gives the most evidence and costs the most at apply.

**The measurement the proposal requires** (CR-055; TEST-019, CPE part), recorded in this change's `measurements.md`:
- **Setup.** On `vulnfeed-local`, after a full default `ingest cpe` (or on data already loaded, if `/v1/sources` shows `cpe` `ok` at v0.10.0), restart `serve` with `GODEBUG=gctrace=1`. That goes in a measurement-only compose override file in the scratch directory, never committed. Then build the pair set (`listCpeVendorProducts`) and the title set (one `searchCpes`), then call `listCpes` for the 128 pairs with the most rows among the enabled feeds (`SELECT vendor, product, count(*) FROM cpe.categorized_cpes WHERE fetch_type IN ('nvd','vls') GROUP BY 1,2 ORDER BY 3 DESC LIMIT 128`, as the superuser through `compose exec postgres psql`).
- **Record** `podman stats --no-stream` container memory and the live heap: the third figure of `#->#-># MB` in the last gctrace line (`runtime/extern.go:119,125` at go1.27.4). Do this once without `GOMEMLIMIT`, which is comparable to O6's figures, and once with the chosen value, and also record a warm 128-character `searchCpes` (O7 gate: at most 1 s).
- **Stop conditions:** CPE container memory with the full LRU above 512 MB, which breaks the O6 budget, the owner's; or a warm `searchCpes` above 1 s with the limit set. Either one stops apply for the owner.

### D5. Role script: passwords from the environment, guarded creates, quiet session (O3: a, owner decision)

`deploy/sql/roles.sql` becomes, in outline:

```sql
\set ON_ERROR_STOP on
-- O3 (a): nothing this session runs is written to the server log.
SET log_statement = 'none';
SET log_min_error_statement = 'panic';
SET log_min_duration_statement = -1;
SET log_min_duration_sample = -1;
\getenv ingest_password VULNFEED_INGEST_PASSWORD
\getenv serve_password VULNFEED_SERVE_PASSWORD
\if :{?ingest_password}
\else
DO $$ BEGIN RAISE EXCEPTION 'VULNFEED_INGEST_PASSWORD is not set'; END $$;
\endif
-- (same for serve_password)
SELECT NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'vulnfeed_ingest') AS create_ingest,
       NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'vulnfeed_serve')  AS create_serve \gset
\if :create_ingest
CREATE ROLE vulnfeed_ingest LOGIN PASSWORD :'ingest_password';
\endif
GRANT CONNECT, CREATE ON DATABASE :"DBNAME" TO vulnfeed_ingest;
\if :create_serve
CREATE ROLE vulnfeed_serve LOGIN PASSWORD :'serve_password';
\endif
ALTER ROLE vulnfeed_serve SET default_transaction_read_only = on;
GRANT CONNECT ON DATABASE :"DBNAME" TO vulnfeed_serve;
```

- **`\getenv psql_var env_var`** assigns an environment variable to a psql variable. If the environment variable is not defined, the psql variable is not changed (PostgreSQL docs, `app-psql`). It exists from psql 15: `exec_command_getenv` is in `src/bin/psql/command.c` on `REL_15_STABLE` and not on `REL_14_STABLE`. The compose image runs psql 18.7. The README's route already requires PostgreSQL 18 (`deploy/README.md:4`); it will say the psql client must be 15 or later.
- **The guard.** `\if :create_…` on a `\gset` result, instead of `\gexec` or a `DO` block. psql does not expand variables in lines it skips and does not send them to the server (`app-psql`, `\if`). So a re-run sends neither password, even in a statement text. With `\gexec`, the password would be part of the generating `SELECT` on every run. psql does not interpolate variables inside a dollar-quoted `DO` body. `:{?name}` tests whether a variable is defined (`app-psql`, Meta-Commands). The `RAISE EXCEPTION` under `ON_ERROR_STOP` makes psql exit non-zero with a message that names the variable and holds no secret.
- **Outside the guard.** The grants and `ALTER ROLE … SET default_transaction_read_only = on` stay outside it. They are idempotent, and a re-run puts back the read-only default if someone removed it. A role that exists keeps its password. Changing one is psql's `\password`, which never sends the clear text (PostgreSQL docs, `ALTER ROLE` notes); the README says so.
- **`deploy/initdb/10-roles.sh`** keeps its `:?` checks, which reject an unset or empty variable before psql runs, and drops the two `-v …password` arguments. psql inherits `VULNFEED_INGEST_PASSWORD` and `VULNFEED_SERVE_PASSWORD` from the PostgreSQL container's environment (`compose.yaml:20-21`). The script can only check that a variable is defined, not that it is non-empty, without sending it to the server. The README therefore says both must be non-empty. PostgreSQL treats an empty password as none (`CREATE ROLE`).
- **O3, the session `SET`s.** The proposal's two items stop the argv exposure and the re-run error. The first run still sends `CREATE ROLE … PASSWORD '…'` in clear text, which a server with `log_statement = ddl` or `all`, or a low `log_min_duration_statement`, writes to its log on the README's route.
  - **a. Recommended, and chosen by the owner:** set the four logging parameters for this session only. Each is superuser-settable ("Only superusers and users with the appropriate SET privilege can change this setting", `runtime-config-logging`), and the script runs as a superuser by definition. That closes the log path whatever the server's configuration, at the cost of four lines beyond the proposal.
  - **b.** Keep to the proposal and warn in the README.
  - Neither option covers `pg_stat_statements`, which may record utility statements when it is installed on the user's server. That is a residual risk, stated in the README.
- **Alternatives considered:** keep `-v` and read the values from a file (`psql -v x="$(cat f)"`), which still puts them in argv; compute a SCRAM verifier on the client, which psql can do only interactively (`\password`).

### D6. CI job timeouts (CR-042, CI part)

`jobs.<job_id>.timeout-minutes`, default 360 (GitHub docs, workflow syntax). The values are bounds on a hung job, not targets:

| Job | Minutes | Basis |
|---|---|---|
| `lint` | 20 | builds golangci-lint from `tools/go.mod` uncached, then lints; plus the hook tests |
| `test` | 20 | `go test -race ./...` |
| `integration` | 30 | the test budget is `-timeout 15m` (`ci.yml:52-53`; `fix-integration-test-budget` D3), plus the toolchain, the build under `-race` and the image pulls |
| `e2e` | 45 | two image builds, then four networked ingests (GHCR, GitHub, secdb); CR-042's case is a stalled fetch here |
| `spec` | 15 | `go run ./cmd/vulnfeed spec` and a diff |
| `openspec` | 10 | `npx @fission-ai/openspec@2.1.1 validate` |

There is no CI history to size them from: the first CI run is the first push, in phase 4 (`08-IMPLEMENTATION-ROADMAP.md`, `sync-docs-defer-ci-gates`). They are deliberately generous. A job that hits one fails visibly and can be raised. This is not raised as an owner decision because a wrong value fails loudly in CI and changes no behaviour of the service.

### D7. Licences (CR-045, CON-004)

- **Notices in the copied files.**
  - Each `glue_<distro>.go` (eight files) gets its own short Apache-2.0 notice above `package oval`, in the form `fedora.go:3-6` uses: what it copies (goval-dictionary v0.15.3, tag commit `2f5e347e8c3a`, `commands/fetch-<distro>.go`), "Copyright the goval-dictionary authors, Apache License 2.0 (third_party/goval-dictionary)", and "changed: see glue.go", where the list of changes stays. That meets Apache-2.0 §4(b), modified files carrying a notice, file by file. `glue.go`'s shared header stays.
  - `pages.go` gets the same kind of notice for `major`, `filterByRedHatMajor` and the release rules that `normalizeRelease` restates (`db/db.go` at v0.15.3).
  - `third_party/goval-dictionary/README.md` lists `pages.go`.
  - Only the header comments change, so the code does not, and the hashing tests (`TestFedoraPortMatchesUpstream`, `TestUbuntuPortMatchesUpstream`, `TestReleaseRulesMatchUpstream`) hash upstream's code, not ours.
  - The `cve` and `cpe` modules call upstream's exported API in the order its commands do (`internal/source/cve/load.go:23-26`, `internal/source/cpe/load.go:22-23`) but copy no code, so they get no notice.
- **Drift guard for the notices.** A unit test in `internal/source/oval`, `TestCopiedFilesCarryNotice`, checks three things: that every non-test `glue_*.go` except `glue.go`, plus `pages.go`, `fedora.go` and `ubuntu.go`, has a header naming goval-dictionary and "Apache License 2.0"; that each of those files is listed in `third_party/goval-dictionary/README.md`; and that the README names the goval version in `go.mod`.
- **The licence bundle.**
  - `third_party/` gains `go-cve-dictionary/`, `go-cpe-dictionary/` and `windows-vuln-feed/`, each with `LICENSE` copied unchanged at the pinned ref (`gh api repos/vulsio/<repo>/contents/LICENSE?ref=<ref>`) and a short `README.md` naming the version, the tag commit, the licence and "no NOTICE file".
  - A unit test, `TestThirdPartyLicences`, computes each `LICENSE`'s git blob SHA-1 (`blob <len>\0<content>`) and compares it with the upstream blob SHA recorded in the test (the values in Context). It also checks that each `README.md` names the version `go.mod` pins.
  - On an upstream bump the README check fails until the licence is checked again. That is the CON-004 drift guard.
  - Recommended home: `internal/buildinfo`, the shared package that already deals in the upstream module versions (`ModuleVersion`). It is a test only, reading files with no upstream import, so TEST-010 still holds.
- **In the images.**
  - `.dockerignore` gains `!third_party/`.
  - Both runtime stages get `COPY third_party /usr/share/doc/vulnfeed/third_party`. `/usr/share/doc/<package>/` is where Debian and distroless keep copyright files.
  - `debian:trixie-slim` excludes `/usr/share/doc` only from `dpkg` installs, which does not affect `COPY` (UNVERIFIED in detail; the manual image check in tasks settles it).
  - The files are root-owned and world-readable, and the `serve` image gains no shell or `git`.
  - This delivers phase 4's "bundled LICENSE and NOTICE" (`08-IMPLEMENTATION-ROADMAP.md:11,89`).

### D8. README notes (CR-040 route, CR-057, the settings)

`deploy/README.md`:
- **"With your own PostgreSQL 18", step 1:**
  - the new command (`read -rs` both variables, `export`, then `psql --dbname vulnfeed -f deploy/sql/roles.sql`);
  - psql 15 or later;
  - both passwords non-empty;
  - re-running is safe and changes no existing password; `\password` changes one;
  - the logging note (D5).
- **Step 2:** for a database on another host, use `sslmode=verify-full` with `sslrootcert` when the CA is not in the system store. The defaults (`internal/config/config.go:193-194`) leave `sslmode` unset, which pgx treats as `prefer`: TLS when the server offers it, plain text otherwise, and no certificate check. libpq documents `verify-full` as the only mode that protects against a man in the middle (PostgreSQL docs, `libpq-ssl` table 32.1). pgx supports `verify-full` (`pgconn/config.go:270-273`, v5.13.0). TLS deployment itself stays OOS-006.
- **The compose section:**
  - one paragraph on the container settings (D1, D2);
  - `VULNFEED_SERVE_GOMEMLIMIT` (D4);
  - where the licences are in both images (D7);
  - the reason `ingest` has no memory limit, per O1.

### ADR and invariant check

- **ADR-008:** unchanged. The publish address, the publish port and `server.listen` inside the container stay as they are. TEST-018 still applies.
- **ADR-006:** O1 (a) is chosen partly so that skip-and-flag stays the way an item fails.
- **ADR-001 to ADR-005 and ADR-007:** not touched.
- **Upstream code and roles.** No upstream (vulsio) function is called, added or changed. The database roles are unchanged: `serve` stays read-only, `ingest` keeps `CONNECT` and `CREATE`, and the role script runs as a PostgreSQL superuser, as before.
- **The images.** The `serve` image stays distroless with no shell and no `git`. The `ingest` image's git hardening is unchanged.
- **OpenAPI:** no change; `api/` is untouched.

### Sources

- **Compose keys:**
  - compose-spec `container_spec.md` (`cap_drop`, `read_only`, `mem_limit`, `security_opt`), via Context7 `/compose-spec/compose-spec`;
  - docker/docs `content/reference/compose-file/container-spec.md` (the three equivalent `no-new-privileges` forms), via Context7 `/docker/docs`.
- **Podman v6.2.1** (tag commit `3e3bd6f8`), read with `gh api`:
  - `pkg/specgenutil/specgen.go:707-728,748-801`;
  - `pkg/specgenutil/createparse.go:327-332`;
  - `pkg/api/handlers/compat/containers_create.go:496,546-549`.
- **Docker Compose v5.6.1 and Podman 6.2.1:** `podman compose version`, `podman version`.
- **PostgreSQL docs** (current), via Context7 `/websites/postgresql`:
  - `app-psql` (`\getenv`, `\if`, `\gset`, `:{?name}`);
  - `runtime-config-logging` (`log_statement`, `log_min_error_statement` with default `ERROR`, `log_min_duration_statement`, `log_min_duration_sample`, each superuser-settable);
  - `sql-alterrole` (clear-text passwords, `\password`);
  - `libpq-ssl` and `libpq-connect` (`sslmode`).
- **psql 15 for `\getenv`:** `postgres/postgres` `src/bin/psql/command.c` on `REL_14_STABLE` and `REL_15_STABLE`.
- **Go** (go1.27.4, tag commit `7b2881024c95`):
  - `runtime/debug.SetMemoryLimit` and `runtime/mgcpacer.go` `readGOMEMLIMIT`, via Context7 `/golang/go`;
  - `runtime/extern.go:119,125`, the gctrace format, via `gh api`.
- **GitHub Actions:** `jobs.<job_id>.timeout-minutes`, default 360 (docs.github.com, workflow syntax), via Context7.
- **Upstream licences:** `gh api repos/vulsio/<repo>/contents?ref=<ref>`, `/license?ref=<ref>` and `/commits/<ref>` for go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, goval-dictionary v0.15.3 and windows-vuln-feed `eaf98924d2a7` (the pseudo-version in `go.mod:21`).
- **pgx v5.13.0** (`go.mod:11`): `pgconn/config.go` at that tag.
- **testcontainers-go v0.45.0:** `exec.WithEnv` (`exec/processor.go:58`), for the re-run test.

### Doc updates this change implies (for `sync-docs-harden-deployment-config`)

- **`06-ARCHITECTURE.md`:**
  - **"Local deployment (compose)":** the services table gains the privilege settings (D1), `serve`'s read-only root filesystem (D2) and `GOMEMLIMIT` with its variable (D4), and the O1 outcome for `ingest`. "Images" gains the licence path (D7).
  - **"Database setup", the roles recipe:** passwords from `VULNFEED_INGEST_PASSWORD` and `VULNFEED_SERVE_PASSWORD` via `\getenv`; guarded creates, safe to re-run; the O3 outcome.
  - **"Security":** "Licences are bundled" names the four upstreams and the path. A bullet covers the container privileges.
  - **The repository table** (lines 36-37): `third_party/` holds all four upstreams' licences.
- **`02-REQUIREMENTS.md`:**
  - NFR-003: the CPE figure with an LRU full of the 128 largest pairs (D4 measurement) and `serve`'s `GOMEMLIMIT`;
  - CON-004: met by `third_party/` and the images.
- **`08-IMPLEMENTATION-ROADMAP.md`:** phase 4's "bundled LICENSE and NOTICE" is done (`harden-deployment-config`), and an update note covers the CI timeouts.
- **`09-VALIDATION-PLAN.md`:** TEST-019's CPE part gains the full-LRU measurement. TEST-017 and TEST-018 still pass under the new settings (`make e2e`).

## Risks / Trade-offs

- **[Engines differ on `read_only`]** Podman adds writable tmpfs mounts and Docker does not → `serve` writes nothing, so both behave the same. If `serve` ever needs a scratch directory, add an explicit `tmpfs:` entry rather than relying on Podman's default.
- **[`cap_drop: [ALL]` breaks a future need]** For example, a port below 1024 inside the container → the port is 8080 and is configuration (ADR-008). A future need adds back one named capability, never `ALL`.
- **[`GOMEMLIMIT` too low for the data]** The GC then runs almost continuously and requests slow down, though `serve` keeps answering → D4's measurement records the live heap. The variable lets an operator raise the limit without a rebuild, and `off` disables it.
- **[A malformed `VULNFEED_SERVE_GOMEMLIMIT`]** The Go runtime stops `serve` at start → the failure is immediate and visible in `compose up`. `.env.example` shows the format.
- **[The role script runs against a pre-existing role it did not create]** For example, one without `LOGIN` → it is left as it is, and only the grants and the read-only default are applied. The README states that existing roles are not altered.
- **[Merge overlap with `bound-serve-database-access`]**
  - That change also edits `deploy/sql/roles.sql` (a connection limit and a `statement_timeout` for the serve role) and plans a spec change to the requirement "First run creates the roles".
  - This delta deliberately only adds requirements and leaves that one unmodified, so the two deltas do not collide at archive.
  - Code: that change adds its own idempotent statements outside the `\if` guard (`ALTER ROLE vulnfeed_serve CONNECTION LIMIT 50` and `ALTER ROLE vulnfeed_serve SET statement_timeout = '60s'`, per the coordinator, 2026-11-26), like `default_transaction_read_only`. That is compatible with D5: they apply on every run, including a re-run. Whichever lands second rebases the few lines of `roles.sql`, and the re-run test (task 3.1) then also covers them.
- **[Merge overlap with `strengthen-test-suite`]** Both edit `.github/workflows/ci.yml`: this change adds one `timeout-minutes:` line per job under `runs-on`, and that one adds steps to `lint` → the hunks are separate lines of the same jobs, and the second to land rebases.
- **[Merge overlap with `harden-serve-http` and `bound-serve-database-access` in `deploy/README.md` and `.env.example`]** → separate sections; the second to land rebases.
- **[`harden-e2e-checks` depends on these settings]** → its checks can read them with `inspect`: `HostConfig.SecurityOpt` (Podman keeps what the client sent), `HostConfig.CapDrop` and `HostConfig.ReadonlyRootfs`, plus `Config.Env` for `GOMEMLIMIT`. The licence files can be listed from an exported container filesystem, since the `serve` image has no shell. Recommended for that change: also assert the licence files.
- **[Licences for the other linked modules are not shipped]** → recorded as a new question. The images are built locally by each user and never published by this project.

## Migration Plan

- **Compose users** recreate the containers (`podman compose -f deploy/compose.yaml up -d --build --force-recreate`). The data volume is untouched, and the role script does not run again on an initialised volume.
- **Users of their own PostgreSQL** need do nothing. Re-running the new script is safe.
- **Rollback:** revert the commit. No data or schema changes.

## Open Questions

- **Q IDs touched:** none. Q-009 (the settings file) is unaffected: `GOMEMLIMIT` is a Go runtime environment variable, not a `vulnfeed` setting.
- **New, deferrable, not part of this change:**
  - Should the images also carry the licences of every statically linked Go module (Huma, pgx, gorm, viper, log15, `golang.org/x/*` and others), for example a generated bundle? CON-004 names only the four upstreams. The question matters once images are published, which no current phase does.
  - The repository has no `LICENSE` of its own, so the images carry third-party licences but no project licence. Which licence vulnfeed is released under is the owner's to decide before v0.1.0.

## Apply notes

Recorded at apply, 2026-11-27. No new tool, image, action or package was pinned: the work uses the digests, SHAs and versions already in the repository (testcontainers-go v0.45.0 `exec.WithEnv` and `exec.Multiplexed`, pgx v5.13.0, PostgreSQL 18.7 image). Base image digests in the `Dockerfile` are unchanged.

### Owner decisions at apply

- **O6, memory (owner, 2026-11-27):** design D4's stop condition was met, and the owner accepted the result: the 512 MB budget and `GOMEMLIMIT=1GiB` stay as they are. After a full `ingest cpe` (`nvd` 6 min 50 s, `vuls` 0.6 s) and the 128 largest pair lists, `podman stats` shows 504 to 528 MB after the warm searches, with sampled maxima of 509 MB (limit `1GiB`) and 652 MB (no limit). The live heap is 169 to 177 MB, and a warm 128-character `searchCpes` takes 0.82 to 0.86 s with the limit set. The peaks come from the garbage of title scoring, and `1GiB` does not bind. `deploy/README.md` says the container peaks at about 0.5 to 0.65 GB during a search while the live caches stay well under 512 MB. Full figures: `measurements.md`.
- **Capabilities (owner, 2026-11-27):** Podman 6.2.1 reports `cap_drop: [ALL]` as the eleven default capabilities in `HostConfig.CapDrop`, not as `ALL`. The delta spec scenarios "Serve container settings" and "Ingest container settings" now assert that the container has no effective and no bounding capabilities (true on Podman and Docker). Checked on a running stack: `podman inspect` shows `EffectiveCaps` and `BoundingCaps` as `[]` for `vulnfeed`, and `CapEff` and `CapBnd` are `0000000000000000` with `NoNewPrivs: 1` in the `ingest` container. Task 2.2's wording was changed to match. **`harden-e2e-checks` should check the same way:** read `EffectiveCaps` and `BoundingCaps` (empty), or `/proc/self/status` in `ingest`, and not `HostConfig.CapDrop`. `HostConfig.SecurityOpt` is `[no-new-privileges]` on Podman (without `:true`).
- **Role script, scope addition (owner, 2026-11-27):** `deploy/sql/roles.sql` sets `log_transaction_sample_rate = 0` in addition to design D5's four logging `SET`s, because a sampled transaction would log the `CREATE ROLE ... PASSWORD` statement whatever `log_statement` says. The README lists it with the other four. `TestRolesScriptOneRoleMissing` proves the set: it makes the server log every statement, runs the script, and fails when the new role's password is in the log (it does fail with the `SET` lines removed).

### Choices and deviations

- **Test names and homes:** `TestCopiedFilesCarryNotice` in `internal/source/oval/notice_test.go`; `TestThirdPartyLicences` in `internal/buildinfo/licences_test.go`; `TestSourceDSNKeepsTLSParameters` in `internal/db/dsn_test.go` (a separate test, not a case in `TestSourceDSN`, because pgx reads the `sslrootcert` file when it parses: the test writes a throwaway CA and checks the parsed TLS config uses it).
- **`TestCopiedFilesCarryNotice`** requires each copied file to be named in `third_party/goval-dictionary/README.md`, so that README now lists the eight `glue_<distro>.go` files one by one (it listed the pattern `glue_*.go`).
- **Per-file notices** say "Changed from upstream: see glue.go" for the glue files, because `glue.go` keeps the shared list of changes. `pages.go` says `normalizeRelease` restates the release rules for this module's families only.
- **`TestRolesScriptPasswordUnset`** removes the variable with `env -u` instead of omitting it from `exec.WithEnv`, because `Container.Exec` inherits the container's environment, which holds both passwords. `TestRolesScriptRerun` also checks the server log for `ERROR` and for both passwords, as the spec scenario says. `TestRolesScript` is unchanged and passes.
- **Role script:** `roles.sql` keeps `bound-serve-database-access`'s `CONNECTION LIMIT 50` and `statement_timeout = '60s'` as separate statements outside the guard. The re-run and one-role-missing tests check them with the existing `checkServeLimits`. The README's "Serve's connection limit and statement timeout" section now also says a re-run of the script applies them.
- **Task 1.5 listing:** the guard blocks removing a created container, so the licence files were listed from `podman save --format oci-dir` layers instead of `podman create` and `podman export`. Both images list the four `LICENSE` files and READMEs.
- **Hand check (2.2) and measurement (4.2) ran on a fresh volume.** The existing `vulnfeed-local_pgdata` has passwords nobody has, so a scratch compose override (kept in `/tmp`, never committed) names the volume `vulnfeed-local-hdc_pgdata`; serve was published on 18080 during the measurement. The existing volume was not touched.
- **`harden-serve-http` and `bound-serve-database-access`** left `deploy/config.yaml` and the serve pool bounds alone here, as the design says.

### Final checks (section 7)

- `make check`: lint 0 issues, `go test -race ./...`, `hooks-test` 81 passed, `spec` with no `api/` diff.
- `make test-integration` passes. Per package: cmd/vulnfeed 69.7 s, internal/db 21.4 s, internal/ingest 25.7 s, source/cpe 24.9 s, source/cve 40.9 s, source/msrc 40.0 s, source/oval 36.2 s, status 8.8 s, the rest under 5 s. The three new role tests are in `internal/db`.
- `make e2e`: exit 0, 37 PASS lines, "all checks passed" (`git` runs in the hardened `ingest`; the read-only `serve` answers).
- `openspec validate harden-deployment-config --strict`: valid. `openspec validate --all --strict` reports 17 passed and 5 failed; the five are other changes whose planning is unfinished (`fix-api-data-edge-cases`, `fix-oval-read-consistency`, `guard-empty-loads`, `harden-ingest-fetch`, `harden-serve-http` have only `proposal.md` on this base, and this change does not touch them). Task 7.5 stays unticked for that reason.
- **7.5, ticked by the coordinator (2026-11-27):** `openspec validate --all --strict` fails only on the five proposal-only copies of other in-flight changes, which fail the same way on master and on every branch until those changes merge. This change and all 13 main specs validate. The e2e count of 37 is one environment skip: "API refused on the host's network address" is skipped when the machine has no non-loopback address.
