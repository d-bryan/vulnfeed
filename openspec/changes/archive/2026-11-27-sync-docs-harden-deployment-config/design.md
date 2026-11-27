# Design

## Context

`harden-deployment-config` is archived at `openspec/changes/archive/2026-11-27-harden-deployment-config/`. Its design ends with the doc-update list and the "Apply notes". What it built, from its commits (`git log --oneline --grep '^harden-deployment-config:'`, tasks 1.1 to 7.5, archived in `511bfbd`), checked against the code on `master` (`f3447a9`):

| Finding | What the code does now |
|---|---|
| CR-039: container privileges | `deploy/compose.yaml` gives `vulnfeed` (serve) and `ingest` `security_opt: [no-new-privileges:true]` and `cap_drop: [ALL]`, and `vulnfeed` `read_only: true`. `ingest` keeps a writable root filesystem and has a comment, not a `mem_limit`, saying why (owner decision O1 a). Podman 6.2.1 lists the dropped `ALL` as its eleven default capabilities in `HostConfig.CapDrop`, so the hand check (task 2.2) read the container: `EffectiveCaps` and `BoundingCaps` are `[]` for `vulnfeed`, and `CapEff` and `CapBnd` are zero with `NoNewPrivs: 1` in `ingest` (owner, 2026-11-27). `HostConfig.SecurityOpt` is `[no-new-privileges]` on Podman. The `postgres` service is unchanged. `deploy/README.md` "Container settings" says all of this |
| CR-040: role script | `deploy/sql/roles.sql` runs five session `SET`s (`log_statement = 'none'`, `log_min_error_statement = 'panic'`, `log_min_duration_statement = -1`, `log_min_duration_sample = -1`, `log_transaction_sample_rate = 0`), reads both passwords with `\getenv` (`VULNFEED_INGEST_PASSWORD`, `VULNFEED_SERVE_PASSWORD`), raises an exception naming an unset variable, and creates each role only when `\gset` found it missing (`\if :create_ingest`, `\if :create_serve`). The grants, `ALTER ROLE vulnfeed_serve SET default_transaction_read_only = on`, `CONNECTION LIMIT 50` and `statement_timeout = '60s'` stand outside the guards and run every time. `deploy/initdb/10-roles.sh` keeps its `:?` checks and passes no `-v` password argument. `deploy/README.md` "With your own PostgreSQL 18", step 1, gives the `read -rs` and `export` route, psql 15 or later, non-empty passwords, safe re-runs, `\password`, and `pg_stat_statements` as not covered. Tests (`internal/db/roles_integration_test.go`): `TestRolesScriptRerun`, `TestRolesScriptOneRoleMissing`, `TestRolesScriptPasswordUnset`, beside the existing `TestRolesScript` |
| CR-055: `GOMEMLIMIT` | `deploy/compose.yaml` sets `GOMEMLIMIT: ${VULNFEED_SERVE_GOMEMLIMIT:-1GiB}` on `vulnfeed` only; `deploy/.env.example` documents `VULNFEED_SERVE_GOMEMLIMIT` and `deploy/README.md` "Container settings" the value and the format (`off`, a malformed value stops `serve`). The measurement (task 4.2, `measurements.md`; Podman 6.2.1, 8 vCPUs, 12 GiB, PostgreSQL 18.7, a full default `ingest cpe`, 128 largest pair lists built): live heap 169 to 177 MB; container 504 to 528 MB after the warm searches; sampled maxima 509 MB with `1GiB` and 652 MB without; warm 128-character `searchCpes` 0.82 to 0.86 s with the limit. Stop condition met, accepted by the owner on 2026-11-27 (`harden-deployment-config` owner decision O6 at apply): the 512 MB budget and `1GiB` stay |
| CR-042: CI timeouts | `.github/workflows/ci.yml` has `timeout-minutes` on all six jobs: `lint` 20, `test` 20, `integration` 30, `e2e` 45, `spec` 15, `openspec` 10 (lines 18, 34, 47, 61, 74, 88). The action SHAs are unchanged. There is no CI history yet: the first run is the first push, in phase 4 |
| CR-045: licences | `third_party/` holds `go-cve-dictionary/`, `go-cpe-dictionary/`, `goval-dictionary/` and `windows-vuln-feed/`, each a `LICENSE` copied unchanged at the pinned ref and a `README.md` naming the version and the tag commit; none of the four has a NOTICE file. `.dockerignore` admits `!third_party/`, and both runtime stages of the `Dockerfile` run `COPY third_party /usr/share/doc/vulnfeed/third_party` (lines 30 and 57). The eight `glue_<distro>.go` files and `pages.go` carry the per-file Apache-2.0 notice, and `third_party/goval-dictionary/README.md` lists every copied file, `pages.go` and each glue file included. `TestCopiedFilesCarryNotice` (`internal/source/oval/notice_test.go`) checks the notices, the README listing and the pinned goval version; `TestThirdPartyLicences` (`internal/buildinfo/licences_test.go`) checks each `LICENSE` against the upstream blob SHA-1 and each README against the version in `go.mod`. Both images list the four `LICENSE` files (task 1.5, from the OCI layers, since the guard blocked `podman create`) |
| CR-057: TLS | `deploy/README.md` "With your own PostgreSQL 18", step 2, recommends `sslmode=verify-full` (with `sslrootcert`) for a database on another host and says the defaults leave `sslmode` unset, which pgx treats as `prefer`; TLS deployment stays out of scope (OOS-006). `TestSourceDSNKeepsTLSParameters` (`internal/db/dsn_test.go:60`) shows both parameters survive the per-source `search_path` |

- **Owner decisions in the archived change:**
  - 2026-11-26, each as recommended: O1 `ingest` has no `mem_limit` (a); O2 `GOMEMLIMIT` default `1GiB` (a); O3 the role script turns off its session's logging (a).
  - 2026-11-27, at apply: **O6, memory**, the stop condition was met and the owner accepted it (figures above); **capabilities**, the spec scenarios and the hand check assert no effective and no bounding capabilities, because Podman reports `CapDrop` as its default list, and `harden-e2e-checks` is to check the same way; **logging**, `log_transaction_sample_rate = 0` is an owner-accepted addition beyond design D5, because a sampled transaction would log the `CREATE ROLE ... PASSWORD` statement whatever `log_statement` says (`TestRolesScriptOneRoleMissing` proves it).
- **Checks run there** (tasks 7.1 to 7.5, `da13ce4`, `3135cdb`): lint 0 issues, `go test -race ./...`, `hooks-test` 81 passed, `spec` with no `api/` diff, `make test-integration`, `make e2e`, and strict validation of the change. The apply notes record 37 PASS lines. The script holds 39 checks and skips the host-address check when the host has no non-loopback address, which that machine had, so it ran 38; the coordinator found that the 37 missed one PASS line that starts with a terminal escape code (see D10).
- **Merged with it, not documented here:** `guard-empty-loads`, `fix-api-data-edge-cases` and `harden-serve-http` (their docs are in), and `fix-oval-read-consistency` (its docs are not in yet; its topics are left alone).
- **Two questions the archived design defers to the owner** ("Open Questions"): whether the images should carry the licences of every statically linked Go module, and which licence this project is released under. The docs below state only what is shipped. They give neither a Q ID, and the owner may open one.
- **`harden-e2e-checks`** (a later change, phase 4) is to assert the container settings, `GOMEMLIMIT` and the licence files on running containers. The roadmap note says so; no doc claims they are checked yet.

**The docs as they stand on `master` (`f3447a9`):**
- **`06-ARCHITECTURE.md`:**
  - **Components table:** `deploy/` (line 36) names `compose.yaml`, `initdb/10-roles.sh`, `sql/roles.sql` (first-run roles), `e2e.sh` and the `Dockerfile`, and no container setting; `third_party/` (37) says "Upstream LICENSE and NOTICE files, including `goval-dictionary/` for the code the `oval` module copies (Apache-2.0)".
  - **Configuration** (line 205 on): the `database:` block (213 to 217) says the defaults carry no password; nothing on `sslmode`.
  - **Pagination, the `cpe` bullets:** "Memory" (line 192) says "`serve` holds 379 to 424 MB with every CPE cache built (7.9 MB fresh) ... within the owner's 512 MB budget for the CPE caches (O6)".
  - **Database setup, "Roles"** (278): "An admin step runs once and creates only the roles"; a SQL block with a plain `CREATE ROLE ... PASSWORD '...'`; the paragraph at 290 ends "The first-run script applies them; a volume or roles created before they were added need them once, as `deploy/README.md` describes".
  - **Local deployment:** the `vulnfeed` and `ingest` rows (386, 387) list the command, what each holds and the publish; "All three passwords are required" (389); "Images" (400 to 405) with the `serve` and `ingest` bullets; the e2e paragraph (407), "38 checks in all (37 when the host has no non-loopback address ...), which passed on 2026-11-26 at `1fc6c36` and again on 2026-11-27 at `5be0e54` ... and a third time at `9b53fb0` with the Host check, which reported 38 checks".
  - **Security** (line 428 on): loopback bind (430), the serve role's `CONNECTION LIMIT 50` bullet, `lastError`, "Licences are bundled." (440), the git bullets.
- **`02-REQUIREMENTS.md`:** NFR-003 (line 33) ends with OVAL's figures and "recorded, not gated"; NFR-004 (34); NFR-005 (35) ends with the Host check sentence; CON-004 (56) is "Ship LICENSE and NOTICE for three Apache-2.0 modules; MIT for windows-vuln-feed. | LICENSE files at HEAD | Adds a `third_party/` bundle".
- **`03-QUALITY-ATTRIBUTES.md`:** line 25, the `cpe` caches paragraph under the NFR table.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the phase 4 row (line 11) lists "bundled LICENSE and NOTICE" among its items; the last update is `harden-serve-http` (line 153), before the closing estimates paragraph (166). Line 89 already says the change "covers the row's bundled LICENSE and NOTICE".
- **`09-VALIDATION-PLAN.md`:** the header paragraph (line 3) ends its change list with `harden-serve-http`; TEST-004 (line 10) ends with the serve role's limits (2026-11-27); TEST-017 (23) and TEST-018 (24) end with `harden-serve-http`'s notes; TEST-019 (25) ends "Every gate passes".
- **`CLAUDE.md`:** the `third_party/` row (line 28) is already updated by the archived change (its task 1.4); the `Dockerfile, deploy/` row (33) says nothing of the container settings or the role script; the loopback invariant is at line 133.
- **`openspec/config.yaml`:** the invariant "The serve image stays distroless" (lines 66 to 68).
- **ADRs:** ADR-005 line 64 repeats the 2026-11-25 CPE memory figure; ADR-006 and ADR-008 are as in the "ADR check" below.

## Goals / Non-Goals

**Goals:**
- Every doc statement about the compose container settings, the role script, `serve`'s `GOMEMLIMIT` and its CPE memory figures, the bundled licences and the database TLS default matches the code on `master`.
- The three owner decisions at apply are recorded where the design states the thing they changed: the memory result with the NFR-003 and TEST-019 figures, the capability check with the container settings, and the fifth logging setting with the role script.

**Non-Goals:**
- Restating the requirements. The synced `local-deployment` spec holds them, and the docs point there.
- The sibling changes merged beside it, and `fix-oval-read-consistency`.
- Re-deciding O1 to O3 or the three decisions at apply, or editing `deploy/` (see "Findings outside the docs").
- Opening a question for the two deferred ones.
- The `harden-e2e-checks` assertions, which do not exist yet.

## Decisions

### Owner decisions

None. Every item follows from what was built and from the owner's decisions O1 to O3 (2026-11-26) and the three at apply (2026-11-27), which the archived change records. Choices that are this follow-up's own follow a convention, so they are not stops:
- No ADR gets a note (see "ADR check").
- The two deferred questions are stated as facts about what is shipped, and given no Q ID, as `sync-docs-harden-serve-http` did for its deferred NUL question.
- The `03` pointer and the `06` Memory sentence (D6) go beyond the archived design's list. They keep two documents from saying "within the 512 MB budget" with no pointer to the figure that came later.
- Two short statements of the design invariants in `CLAUDE.md` and `openspec/config.yaml` (D9) go beyond the list too. Both files "describe the design where they state invariants", and the next change that touches compose or the role script should meet them.

### D1. `06`, Components table: two rows appended in place

Each edit appends a clause to the row's existing first cell; no row is rewritten and no column is added.
- **`deploy/`** (line 36), after "built from the root `Dockerfile`": "; the compose services run with `no-new-privileges` and no capability, `serve` also with a read-only root filesystem and `GOMEMLIMIT`, and `sql/roles.sql` takes its passwords from the environment and is safe to run again (`harden-deployment-config` D1, D2, D4, D5)".
- **`third_party/`** (line 37), after "(Apache-2.0)": "; the `LICENSE` files of the four upstreams, copied unchanged at the pinned refs (none has a NOTICE file), each folder with a `README.md` naming the pinned version, and both images carry the folder under `/usr/share/doc/vulnfeed/third_party`. Each copied goval file carries an Apache-2.0 notice, and `TestThirdPartyLicences` (`internal/buildinfo`) and `TestCopiedFilesCarryNotice` (`internal/source/oval`) fail when a bump or a new copied file leaves them stale (`harden-deployment-config` D7; CON-004)".

### D2. `06`, "Database setup", "Roles"

- **Line 278:** "An admin step runs once and creates only the roles" is not rewritten. It still states the intent, and the new paragraph below says the script is also safe to run again.
- **Paragraph at line 290** ("`serve` holds at most 44 connections ..."): its last sentence gains: "; running the script again applies them too (`harden-deployment-config` D5)".
- **A new paragraph after it**, "**Passwords and re-runs**" (`harden-deployment-config` D5; CR-040):
  - the script reads both passwords from the environment of the psql process (`VULNFEED_INGEST_PASSWORD`, `VULNFEED_SERVE_PASSWORD`, with `\getenv`, so psql 15 or later), never from its command line, and stops with a message naming the variable if one is unset; an empty password passes that check and PostgreSQL treats it as none, so both must be non-empty;
  - it creates a role only when it is missing, using `\gset` and `\if`, because psql neither expands nor sends the lines of a false branch: on a re-run no password reaches the server, an existing role keeps its password and is not otherwise altered, and the grants, `default_transaction_read_only`, the connection limit and the statement timeout apply every time; psql's `\password` changes a password;
  - the session sets `log_statement = 'none'`, `log_min_error_statement = 'panic'`, `log_min_duration_statement = -1`, `log_min_duration_sample = -1` and `log_transaction_sample_rate = 0`, so the first run's `CREATE ROLE ... PASSWORD` stays out of the server log whatever the server's logging is (owner decision O3 a; the fifth setting is the owner's addition at apply, 2026-11-27, because a sampled transaction would log the statement); `pg_stat_statements`, if the user's own server has it, is not covered;
  - tests (`internal/db`): `TestRolesScriptRerun`, `TestRolesScriptOneRoleMissing` and `TestRolesScriptPasswordUnset`.
- The SQL block stays as it is: it shows what the script executes for a missing role.

### D3. `06`, "Configuration"

- **The YAML block**, under the `# a DSN without connect_timeout ...` comment (line 214), a new comment line: "no `sslmode` in the defaults, which pgx treats as `prefer` (TLS if the server offers it, no certificate check): for a database on another host use `sslmode=verify-full` (`deploy/README.md`; `harden-deployment-config` D8; TLS deployment is OOS-006)".
- No sentence is added: the comment carries the whole rule.

### D4. `06`, "Pagination", the `cpe` Memory bullet

The bullet (line 192) gains: "A later run on 2026-11-27 with the 128 largest pair lists built too (`harden-deployment-config` `measurements.md`, TEST-019) shows a live heap of 169 to 177 MB, and the container reaches 504 to 528 MB after warm searches, because title scoring leaves garbage that the runtime returns late; the owner kept the 512 MB budget (`harden-deployment-config` owner decision O6 at apply; NFR-003)." This goes beyond the archived design's list (see "Owner decisions").

### D5. `06`, "Local deployment"

- **The service rows:**
  - `vulnfeed` ("Runs" cell), after "listening on `0.0.0.0:8080` inside the container": "; `no-new-privileges`, no capability, a read-only root filesystem and `GOMEMLIMIT` 1GiB (see below)".
  - `ingest` ("Runs" cell), after "(CON-007)": "; `no-new-privileges`, no capability, a writable root filesystem and no memory limit (see below)".
- **A new paragraph after "All three passwords are required ...":** "**Container settings** (`harden-deployment-config` D1 to D4; CR-039, CR-055):"
  - **Privileges:** both vulnfeed services have `security_opt: no-new-privileges:true` and `cap_drop: [ALL]`. Both run as UID 65532 and need no capability: `serve` listens on 8080, and `git` in `ingest` needs none.
  - **How to check:** the container, not the dropped list. Podman reports `cap_drop: [ALL]` as its eleven default capabilities in `HostConfig.CapDrop`, so the check is that the container has no effective and no bounding capabilities (`EffectiveCaps` and `BoundingCaps` empty in `podman inspect`, or `CapEff` and `CapBnd` zero with `NoNewPrivs: 1` in `/proc/self/status` of `ingest`), which holds on Podman and Docker (owner, 2026-11-27). Checked by hand on a running stack (task 2.2); `harden-e2e-checks` is to assert it the same way.
  - **Read-only `serve`:** `vulnfeed` has `read_only: true`: it writes no file, and its settings file is mounted read-only. Podman adds writable tmpfs mounts under a read-only root where Docker adds none, and `serve` behaves the same on both because it writes nothing. If it ever needs a scratch directory, it gets an explicit `tmpfs:` entry.
  - **`ingest`:** it keeps a writable root filesystem, since GHCR artifacts unpack under `/tmp` (8.68 GiB peak), and has no memory limit (owner decision O1 a, 2026-11-26). Its measured peaks are 4.8 to 6.7 GiB, and a limit near them would turn feed growth into an out-of-memory kill, which skips skip-and-flag (ADR-006), though the interrupted transaction rolls back and the run lock is released when its connection closes. The Podman machine's own memory is the bound.
  - **`postgres`:** the official image, unchanged by these settings: its entrypoint starts as root and needs capabilities to prepare the data directory.
  - **`GOMEMLIMIT`:** `serve` gets `${VULNFEED_SERVE_GOMEMLIMIT:-1GiB}` (O2 a). It is Go's soft limit: the garbage collector works harder near it and `serve` keeps answering above it. `1GiB` is the sum of the recorded cache figures (CVE 156 MB, CPE 512 MB, OVAL 128 MB; 796 MB) plus about 35 % for the garbage that cache builds create. `off` disables it, an empty variable gives the default, and a malformed value stops `serve` at start.
  - **Measured** (2026-11-27, TEST-019, CPE part; `harden-deployment-config` `measurements.md`): after a full `ingest cpe` and the 128 largest pair lists built, the live heap is 169 to 177 MB; the container is at 504 to 528 MB after warm searches, with sampled maxima of 509 MB with the limit and 652 MB without; a warm 128-character `searchCpes` takes 0.82 to 0.86 s with the limit. The limit does not bind. The owner accepted the result: the 512 MB budget (`add-cpe-module` O6) and `1GiB` stay (`harden-deployment-config` owner decision O6 at apply).
- **"Images":** a third bullet after `ingest`: "**Licences** (both images; `harden-deployment-config` D7): `.dockerignore` admits `third_party/`, and both runtime stages copy it to `/usr/share/doc/vulnfeed/third_party`, so the four upstreams' `LICENSE` files are at `.../<project>/LICENSE` (CON-004). The `serve` image gains no shell and no `git`."
- **The e2e paragraph (line 407):**
  - "and a third time at `9b53fb0` with the Host check, which reported 38 checks" gains ", and a fourth time with the container settings of `harden-deployment-config` (task 7.4, recorded at `da13ce4`), which passed 38 checks because that host had no non-loopback address (the apply notes' 37 PASS lines missed one, D10)";
  - "38 checks in all (37 when ..." becomes "39 checks in all (38 when ..." (D10); no check is added by this change.

### D6. `06`, "Security"

After the serve role's `CONNECTION LIMIT 50` bullet, three new bullets:
- **Container settings** (`harden-deployment-config` D1, D2; CR-039; NFR-005): the two vulnfeed services run with `no-new-privileges` and no capability, and `serve`'s root filesystem is read-only ("Local deployment"); the `postgres` service is the official image, unchanged.
- **The role script** (D5; CR-040): both passwords come from the environment, never a command line, and the script's own statements stay out of the server log; it is safe to run again ("Database setup").
- **Database TLS** (CR-057): the default DSNs leave `sslmode` unset, which pgx treats as `prefer`, so a database on another host should use `sslmode=verify-full` (`deploy/README.md`); setting up TLS is out of scope (OOS-006).

"Licences are bundled." gains, after the sentence: "The `LICENSE` files of the four upstreams (none has a NOTICE file) are in `third_party/` and in both images under `/usr/share/doc/vulnfeed/third_party`, and each copied goval file carries an Apache-2.0 notice (`harden-deployment-config` D7; CON-004). The licences of the other Go modules the binary links, and a licence of this project's own, are not shipped."

### D7. `02`

Each addition goes at the end of the cell named, before the status column.
- **NFR-003** (measure cell, after OVAL's "recorded, not gated; `add-oval-module` O10)."): "The CPE caches were measured again on 2026-11-27 with the 128 largest pair lists built (`harden-deployment-config` `measurements.md`, TEST-019): the live heap is 169 to 177 MB, the container reaches 504 to 528 MB after warm searches (sampled maxima 509 MB with `GOMEMLIMIT=1GiB` and 652 MB without, the garbage of title scoring), and a warm 128-character `searchCpes` takes 0.82 to 0.86 s with the limit. The owner accepted it: the 512 MB budget and compose's `GOMEMLIMIT` of 1GiB stay (`harden-deployment-config` owner decision O6 at apply)."
- **NFR-005** (measure cell, after the Host check sentence): "Compose runs both vulnfeed services with `no-new-privileges` and no capability, and `serve` with a read-only root filesystem; the role script takes its passwords from the environment, never a command line, and is safe to run again (`harden-deployment-config` D1, D2, D5)."
- **CON-004** ("Candidate impact" cell, after "Adds a `third_party/` bundle"): ". Met 2026-11-27 (`harden-deployment-config` D7): `third_party/` holds the four upstreams' `LICENSE` files, copied unchanged at the pinned refs (none has a NOTICE file), both images carry them under `/usr/share/doc/vulnfeed/third_party`, and each copied goval file has an Apache-2.0 notice. CON-004 names only the four upstreams: the licences of the other Go modules the binary links, and a licence of this project's own, are not shipped."
- **NFR-004:** unchanged (see "Items checked").

### D8. `03`

Line 25, the `cpe` caches paragraph, gains a last sentence: "A later run with the 128 largest pair lists built, and the container's peak while a search scores the titles, is in `02-REQUIREMENTS.md` NFR-003 (`harden-deployment-config`)." Beyond the archived design's list (see "Owner decisions").

### D9. `08`, `09`, `CLAUDE.md`, `openspec/config.yaml`

- **`08`, the phase 4 row (line 11):** "bundled LICENSE and NOTICE" gains "(done, `harden-deployment-config`, 2026-11-27)". The other items are untouched.
- **`08`, a new "Update 2026-11-27, `harden-deployment-config`"** after `harden-serve-http`'s, before the closing estimates paragraph:
  - the findings are fixed (review CR-039, CR-040, CR-042 CI part, CR-045, CR-055, CR-057; NFR-003, NFR-005, CON-004), each in one bullet: container privileges and the read-only `serve`; the role script; `GOMEMLIMIT` and the measurement; the CI timeouts (`lint` 20, `test` 20, `integration` 30, `e2e` 45, `spec` 15, `openspec` 10 minutes, bounds on a hung job that run with the first push); the licences, which deliver phase 4's "bundled LICENSE and NOTICE" item; the `sslmode` note;
  - the owner's decisions: no `mem_limit` for `ingest` (O1 a), `1GiB` (O2 a), the session's logging settings (O3 a); at apply, the memory result accepted (O6), the capability check, and `log_transaction_sample_rate = 0`;
  - a user of their own PostgreSQL now passes the passwords through the environment, and `harden-e2e-checks` is to assert the container settings (on the container's capabilities, not `HostConfig.CapDrop`), `GOMEMLIMIT` and the licence files;
  - two questions are the owner's before v0.1.0 and are not open questions yet: the licences of the other linked Go modules, and this project's own licence;
  - no OpenAPI change; `make e2e` passed (38 checks, the address check skipped); "No gate moves."
- **`09`, the header:** after the `harden-serve-http` sentence, a new one: `harden-deployment-config` (2026-11-27; review findings CR-039, CR-040, CR-042, CR-045, CR-055 and CR-057) added the role script's re-run tests (`TestRolesScriptRerun`, `TestRolesScriptOneRoleMissing`, `TestRolesScriptPasswordUnset`), the licence drift tests (`TestCopiedFilesCarryNotice`, `TestThirdPartyLicences`) and a DSN test (`TestSourceDSNKeepsTLSParameters`), measured TEST-019's CPE caches with the 128 largest pair lists, and checked the container settings by hand on a running stack. Lint, `make check`, `make test-integration`, `make e2e` (37 PASS lines, the address check skipped) and strict validation passed; the CI job timeouts first run with the first push.
- **`09`, TEST-004:** append: 2026-11-27 (`harden-deployment-config` D5): the role script reads its passwords from the environment and runs again with no error and no password sent for an existing role; the serve role keeps its read-only default, connection limit and statement timeout after a re-run and when one role is missing (`internal/db` `TestRolesScriptRerun`, `TestRolesScriptOneRoleMissing`, `TestRolesScriptPasswordUnset`).
- **`09`, TEST-017:** append: 2026-11-27 (`harden-deployment-config` task 7.4): `make e2e` passed with the container settings, with 38 checks because the host had no non-loopback address (the apply notes' 37 PASS lines missed one, D10); `git` runs in the hardened `ingest` and the read-only `serve` answers. The script is unchanged by that change; `harden-e2e-checks` adds the assertions on the settings.
- **`09`, TEST-018:** append: the same run skipped the host-address check, so TEST-018's address refusal was not exercised in it; PostgreSQL's missing host port and the loopback listener were (NFR-005, ADR-008).
- **`09`, TEST-019:** append: 2026-11-27 (`harden-deployment-config` `measurements.md`; CR-055): the CPE caches with the 128 largest pair lists built, after a full `ingest cpe` (`nvd` 6 min 50 s): live heap 169 to 177 MB; container 504 to 528 MB after warm searches, sampled maxima 509 MB with `GOMEMLIMIT=1GiB` and 652 MB without; warm 128-character `searchCpes` 0.82 to 0.86 s with the limit. The container passed 512 MB during a search; the owner accepted it and kept the budget and the limit, and `deploy/README.md` says the container peaks at about 0.5 to 0.65 GB during a search while the live caches stay well under 512 MB. The other sources are not remeasured.
- **`CLAUDE.md`, the `Dockerfile, deploy/` row:** "`compose.yaml` (project `vulnfeed-local`)" gains ", which runs both vulnfeed services with `no-new-privileges` and `cap_drop: [ALL]`, `serve` also with `read_only: true` and `GOMEMLIMIT` from `VULNFEED_SERVE_GOMEMLIMIT` (default 1GiB), and `ingest` with no memory limit"; "`sql/roles.sql` and `initdb/` first-run roles" becomes "`sql/roles.sql` (passwords from the environment through `\getenv`, safe to run again) and `initdb/` first-run roles".
- **`CLAUDE.md`, design invariants:** a new bullet after the loopback one: "Compose runs both vulnfeed services with `no-new-privileges` and `cap_drop: [ALL]`, and `serve` with a read-only root filesystem, so `serve` must write no file; `ingest` unpacks several GiB under `/tmp`, keeps a writable root and has no memory limit, because an out-of-memory kill would skip skip-and-flag (ADR-006). Check the capabilities on the container (`EffectiveCaps` and `BoundingCaps` empty, or `CapEff` and `CapBnd` zero in `ingest`), never `HostConfig.CapDrop`, which Podman fills with its default list. The role passwords reach `deploy/sql/roles.sql` through the environment (`\getenv`), never as a `psql -v` argument, and the script stays safe to run again (`harden-deployment-config` D1, D2, D5)."
- **`openspec/config.yaml`:** the "serve image stays distroless" bullet gains a sentence: "Both vulnfeed compose services run with no-new-privileges and cap_drop ALL, serve with a read-only root filesystem, and the role passwords reach deploy/sql/roles.sql through the environment, never psql's argv." It states a rule, no status or count, so the file's "short and stable" comment holds.

### D10. Correction to `sync-docs-harden-serve-http`: the e2e count

`sync-docs-harden-serve-http`'s last commit (`f3447a9`) changed the e2e count in `06` ("Local deployment") and in `09` TEST-017 from 39 and 38 to 38 and 37. The managing session now reports that count was a miscount: `deploy/e2e.sh` holds 39 checks and runs 38 when the host has no non-loopback address, because the address check is skipped. One PASS line in the log begins with a terminal escape code, and an anchored `grep` missed it; a later run on the `harden-ingest-fetch` branch reported all 39 passing. This change restores both places to "39 checks in all (38 when the host has no non-loopback address ...)" and "the script now holds 39 checks, 38 when ...", in one commit, `e2e count is 39 checks, 38 when the address check is skipped`. The "38 checks reported" in the `09` header and the `08` note for `harden-serve-http` (a run that skipped the address check) and in `06` ("a third time at `9b53fb0` ... reported 38 checks") are correct as they stand. The apply notes of `harden-deployment-config` record 37 PASS lines for its run; the docs here say 38 checks, the address check skipped, and name the miscount only in this design. Not an owner decision: it corrects a number to the verified value.

### Items checked that need no change

- **`01`, `04`, `05`, `07`, `10`, `README.md` and the diagrams:** nothing they state changed. `04` holds DTOs and the status states; the API surface is untouched. `10` holds no question this change answers, and the two deferred ones are not given IDs here.
- **`02`, NFR-001 and ADR-004:** `api/` is untouched.
- **`02`, NFR-004:** "`docker compose up` gives the API plus PostgreSQL" holds as written; a new user's first run is unchanged.
- **`02`, CON-001 to CON-003, CON-005 to CON-007:** their text holds. CON-006 ("CI triggers on `master`") is unaffected by the job timeouts, and CON-007 (`ingest` needs `git`) by the hardened `ingest` image, whose `git` still runs (the e2e run).
- **`02`, FR-001 to FR-013, BR-001 to BR-004:** no behaviour of the API changed.
- **`06`, the commands table and the `serve` row:** they state the listen address and the driver construction, no container setting.
- **`06`, "Serve's connection bounds", "Pagination" other than the one bullet, "Release matrix" and the Observability list:** unchanged. The 44-connection ceiling and the serve role's limits are not touched (the role script only moved how it runs them).
- **`06`, the images' git bullets and `ingest`'s environment:** unchanged; the base digests and pinned packages are as before (the archived apply notes).
- **`09`, TEST-005, TEST-006, TEST-010, TEST-021:** `api/` is unchanged, and the new tests import no upstream and no module (`TestModuleBoundaries` still passes: archived task 1.3).
- **ADR-005 line 64:** it states the 2026-11-25 measurement, which still holds; the later figure is in NFR-003 and TEST-019, and an ADR gets no note for a measurement that moves no decision.
- **The OpenAPI contract:** unchanged.
- **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

### ADR check

- **ADR-008:** the publish address, the publish port and `server.listen` inside the container are unchanged, and TEST-018 still applies. The container settings and the role script are not part of the decision, so the ADR stands, and no dated note is added.
- **ADR-006:** the archived design chose "no `ingest` memory limit" partly so skip-and-flag stays the way an item fails. The decision stands; the docs record the reason in "Local deployment".
- **ADR-001 to ADR-005 and ADR-007:** not touched. No upstream function, GORM type, schema or load behaviour changed, and no pin moved.
- **Status lines:** no owner decision of this change amends an ADR, so no Status line is edited, and no ADR file changes.

No decision or Status changes.

### Findings outside the docs

- **None that need a fix.** Checked: `deploy/README.md` "Container settings" and the own-PostgreSQL steps match `compose.yaml`, `roles.sql` and `10-roles.sh` on every setting, test name and number this follow-up cites; `deploy/.env.example` documents `VULNFEED_SERVE_GOMEMLIMIT`.
- **For the owner:** the two deferred questions in the archived design (the licences of the other linked Go modules; this project has no `LICENSE` of its own) are open until the owner answers them; the docs state only what is shipped.

### Sources

- The archived change's design (D1 to D8, O1 to O3, Risks, "Doc updates this change implies", Apply notes), `measurements.md`, specs and tasks.
- Its commits (`git log --oneline --grep '^harden-deployment-config:'`) and the archive commit `511bfbd`.
- The code on `master` (`f3447a9`):
  - `deploy/{compose.yaml,sql/roles.sql,initdb/10-roles.sh,README.md,.env.example,e2e.sh}`, `Dockerfile`, `.dockerignore`, `.github/workflows/ci.yml`;
  - `third_party/*/{LICENSE,README.md}`;
  - `internal/db/{roles_integration_test.go,dsn_test.go}`, `internal/buildinfo/licences_test.go`, `internal/source/oval/notice_test.go`.

## Risks / Trade-offs

- **[Siblings edit the same text.]** The earlier follow-ups edited the Components table, the "Local deployment" section, the Security list and the 09 header. → Each edit here appends a clause to a cell or adds a bullet or sentence, and the later follow-up rebases.
- **[The memory figures are easy to misread.]** The 512 MB budget bounds the live caches, while the container's peak is higher. → The text gives the live heap and the container figure side by side, with the owner's acceptance and the README's wording.
- **[The e2e count depends on the machine.]** → The docs state 39 and 38 (D10) and say the fourth run skipped the address check.
- **[The Security bullet on unshipped licences reads like a finding.]** → It states what is shipped, as CON-004 words it, and gives no Q ID; the owner may open one.
- **[`fix-oval-read-consistency` edits the same files later.]** → This change does not describe its effects.

## Migration Plan

None: documentation only.

## Open Questions

None for this change. No Q ID is touched, and none is added. The two questions the archived design defers (the licences of the other linked Go modules, and this project's own licence) stay with the owner, and the docs state only what is shipped.
