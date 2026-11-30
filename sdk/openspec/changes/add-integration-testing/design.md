# Design

## Context

See proposal.md for why. What this change builds on:

- SPEC-003 sections 4.4 to 4.7 describe the stack, the snapshot build and `expected.yaml`; ADR-0017 keeps the suite local. `docs/m0-findings.md` section 9 measured the trimmed snapshot (about 13.5 minutes, 4.4 GB peak, two dumps of about 300 MB) and found identifiers for every scenario, and its settings file is the starting point here.
- `spec/spec.lock` records the serve and ingest images (index digests for a release pin, local image IDs for a local pin, ADR-0014) and the two role files with their hashes. `lock.Verify` already reports a role file whose hash differs, with both hashes.
- The server's own deployment (`deploy/compose.yaml` at the pinned commit) runs `postgres:18.7-trixie` by digest, mounts `10-roles.sh` as an init script with `roles.sql` at `/vulnfeed/sql`, and passes settings through `--config` and the environment variables `VULNFEED_SERVER_LISTEN`, `VULNFEED_DATABASE_SERVE_DSN` and `VULNFEED_DATABASE_INGEST_DSN`. `roles.sql` grants on psql's built-in `DBNAME`, the database it is connected to, so running it once per database is enough.
- `add-contract-testing` gave each test project a `contract` folder and framework selection, `with-mock.sh` as the pattern for a service started and always stopped around a command, and `sdktool scenarios-check`.

## Goals / Non-Goals

**Goals:**

- One command for the snapshot and one for the suite, each checking everything it can before starting a container.
- The same settings file, role files and images for building the snapshot and for serving it.
- Every scenario in five languages reading identifiers and values only from `expected.yaml`.

**Non-Goals:**

- Running anything of this in CI or `make check` (ADR-0017).
- Keeping a restored database between runs: each stack start restores the dumps afresh, which costs time but leaves nothing to go stale.
- Supporting Docker's `docker compose` and Podman's `podman compose` differently: both read the same compose file.

## Decisions

### D1. Settings, images and versions

- `test/fixtures/vulnfeed-config.yaml` is M0's trimmed file: CVE feeds `nvd` and `paloalto`, CPE feed `nvd`, OVAL `debian: ["12"]` with every other family `[]`, MSRC `ref` pinned to commit `be0cda9a1595f6a83bfaa57ca6efa47dbc52a506`, `stale_after: 87600h`.
- `tools/versions.env` gains `POSTGRES_IMAGE=docker.io/library/postgres:18.7-trixie` and its `POSTGRES_DIGEST`, the server deployment's own image, instead of SPEC-003's `18-alpine`: the snapshot is a dump of the server's database, so it is built and restored on the server's PostgreSQL.
- `sdktool lock image serve|ingest` prints the runnable reference from the lock: `name@digest` for a release pin, the image ID for a local pin. It fails, naming the image, when the lock has no entry for it. The compose file reads the serve reference from `VULNFEED_SERVE_IMAGE`, which `make` sets from that command.

### D2. `sdktool fixtures` builds the snapshot

A Go subcommand (testable through the `run.Runner` seam, like `pin`), run by `make fixtures` with `ENGINE` and `REBUILD`. Checks before any container:

1. A dump exists and `REBUILD` is not `1`: exit non-zero, saying a snapshot exists and that `make fixtures REBUILD=1` replaces it; nothing changes.
2. `lock.Verify` (role files against the lock; prints both hashes on a mismatch).
3. `lock image ingest` and `lock image serve` (local pin without an entry: names the image).
4. Each image present in the local store, or, for a release pin, pulled now; a pull refused for want of a login names `ghcr.io` and prints `<engine> login ghcr.io` (the classification `pin` already uses, exported from `internal/images`).

Then, with every container and the network removed again on every exit path:

5. With `REBUILD=1`, delete the old dumps and `snapshot.json` first, so a failed rebuild leaves no snapshot (requirement "Failed ingest keeps no snapshot").
6. Network `vulnfeed-sdk-fixtures`; PostgreSQL with throwaway passwords, the pinned `roles.sql` at `/vulnfeed/sql/roles.sql` as in the server's deployment, and the pinned `10-roles.sh` at `/vulnfeed/initdb/10-roles.sh`. The init script is the committed, executable `test/postgres/init/10-roles.sh`, which runs the pinned script with `bash`: the pin writes role files with mode 644, and the PostgreSQL entrypoint would source a non-executable script into its own shell, `set -u` included. Wait until `pg_isready -h 127.0.0.1` succeeds (TCP, so the init phase is over).
7. `ingest cve`, `ingest cpe`, `ingest msrc` with the settings file, the ingest DSN and `GOMEMLIMIT=8GiB`; a non-zero exit stops the build with the container log's tail.
8. `pg_dump --format=custom` of `vulnfeed` to `build/fixtures/fixtures-partial.dump`.
9. `ingest oval`.
10. The serve image on the same network and settings, published on a free `127.0.0.1` port; read `/v1/sources` once `/readyz` answers. Every item whose status is neither `ok` nor `disabled` is a failure: print each with its status and exit non-zero.
11. `pg_dump` to `build/fixtures/fixtures.dump`.
12. Move both dumps to `test/fixtures/` and write `test/fixtures/snapshot.json` (SHA-256 of both dumps, the sources answer). Dumps reach `test/fixtures/` only after every check passed.

### D3. The integration stack

`test/compose.yaml`, project name `vulnfeed-sdk-test`:

- `postgres`: `${POSTGRES_IMAGE}@${POSTGRES_DIGEST}`, not published. Init scripts: `test/postgres/init/10-roles.sh` (runs the pinned `10-roles.sh`, as in D2: roles and grants on `vulnfeed`) and the handwritten `test/postgres/init/20-fixtures.sh`, which creates `vulnfeed_partial`, runs the pinned `roles.sql` on it, and restores `fixtures.dump` into `vulnfeed` and `fixtures-partial.dump` into `vulnfeed_partial` with `pg_restore --exit-on-error`. Its health check is `pg_isready -h 127.0.0.1`, which passes only after the init scripts, with enough retries for the restore.
- `api` and `api-partial`: `${VULNFEED_SERVE_IMAGE}`, `--config=/etc/vulnfeed/config.yaml serve`, the shared settings file mounted read-only, `VULNFEED_SERVER_LISTEN=0.0.0.0:8080`, the serve DSN for their database, the server deployment's hardening (`read_only`, `cap_drop: ALL`, `no-new-privileges`), published on `127.0.0.1:8080` and `127.0.0.1:8081`, starting once `postgres` is healthy.

`test/stack.sh <command>` is the counterpart of `with-mock.sh`. The published ports are `8080` and `8081` unless `VULNFEED_FULL_PORT` and `VULNFEED_PARTIAL_PORT` move them, for a machine that already serves something there (this one runs the server's own deployment on `8080`); the command gets `VULNFEED_URL` and `VULNFEED_PARTIAL_URL` for the ports in use. It refuses if either port already answers, runs `compose up -d`, waits up to 120 seconds for `/readyz` to answer `200` on both instances, prints every service log and exits non-zero on timeout or on a failed `up`, runs the command, and always runs `compose down --volumes`.

### D4. `sdktool snapshot-check` and `make test-integration`

`snapshot-check` reads `snapshot:` (`fixtures` and `partial`, each a SHA-256) from `test/fixtures/expected.yaml` and hashes the local dumps: no dump, it says `make fixtures` builds the snapshot; a mismatch, it prints both hashes per dump and says to refresh `expected.yaml`, values and `snapshot:` together, from the local snapshot. `make fixtures` never writes `expected.yaml`.

`make test-integration` (with `LANG`) runs `snapshot-check`, then `stack.sh` around a loop of `test-integration-<target>`. `make check` does not depend on any of this, and a repocheck test keeps `fixtures` and `test-integration` out of `CHECK_TARGETS` and the CI workflow.

### D5. `expected.yaml`

Written by hand from the local snapshot after `make fixtures`, by querying the running stack, and committed with the dumps' hashes under `snapshot:`:

```yaml
snapshot: {fixtures: <sha256>, partial: <sha256>}
sources: {enabled: [<source/feed/release>], disabled: [<feed>]}
cve: {known: <id>, feeds: [nvd, paloalto], unknown: <well formed id no feed has>}
cpe: {known: <cpe uri>, title: <full product title>, cveIds: [<ids>]}
oval: {family: debian, release: "12", package: <name>, definitionIds: [<ids>], unconfiguredRelease: "11"}
kb: {known: <digits>, supersededBy: [<digits ascending>], current: <digits>}
msrc: {cve: <id>, product: <name>, article: <kb>}
```

The known CPE is one matched by a handful of CVEs (at least three, so `limit=2` pages), not PAN-OS with its 50 and more, so the expected list stays short; the known OVAL package likewise. Field names in the tests follow this file.

### D6. Integration tests

Each test project gains an `integration` folder (Java: package `io.github.dbryan.vulnfeed.tests.integration`), selected the way D3 of `add-contract-testing` selects `contract`: Vitest `vitest run integration/` and `--exclude 'integration/**'` for unit runs, Go build tag `integration`, Maven profile `integration`, pytest marker `integration`. Each test of a scenario carries `scenario: <exact title>`. Each project reads `expected.yaml` with a test-only YAML library, pinned: Go `gopkg.in/yaml.v3`, Java `jackson-dataformat-yaml` at the SDK's Jackson version, Python `PyYAML` in the build venv (`tools/versions.env`), TypeScript `yaml`. The API URLs come from `VULNFEED_URL` (default `http://127.0.0.1:8080`) and `VULNFEED_PARTIAL_URL` (default `http://127.0.0.1:8081`).

"Raw response access" uses each SDK's raw method: Go's `*http.Response`, Python `list_sources_with_http_info`, Java `listSourcesWithHttpInfo`, fetch `listSourcesRaw`, Angular `observe: 'response'`. Where a generator validates on the client side (M0: Python checks `maxItems`; none checks patterns), the test asserts that SDK's validation error, as the scenario allows, and `tests/README.md` records it.

### D7. Examples

`examples/<target>/kb-superseded/`, each under about 40 lines, taking the KB number as its one argument (no default, so no example repeats a value from `expected.yaml`; without an argument it prints usage and exits 2). Each language's integration tests run its example as a child process three times (the known KB, the current KB, `KBabc`) with `VULNFEED_URL` set, compare the output and exit code with the `sdk-examples` scenarios, and mark each test `sdk-examples: <title>`:

| Target | Example | Run by the test as |
|---|---|---|
| `go` | `main.go`, own `go.mod` with a `replace` to `sdks/go` | `go run .` |
| `python` | `kb_superseded.py` | the build venv's `python` |
| `java` | `KbSuperseded.java` | `java -cp <the test JVM's class path> KbSuperseded.java` (single-file source launch) |
| `typescript-fetch` | `main.ts`, own `package.json` and lockfile | `node main.ts` (Node 24 strips types) |
| `typescript-angular` | `main.ts`, own `package.json` and lockfile | `node main.ts`; it imports `@angular/compiler` first and gets `KbService` from `createEnvironmentInjector` with `provideHttpClient(withFetch())` and `BASE_PATH` |

The Angular SDK cannot be used without Angular and RxJS (its `package.json` declares `@angular/core` and `rxjs` as peers, and needs `@angular/common` and `@angular/compiler` too), so the `sdk-examples` delta now allows "the framework the SDK requires to run" next to the SDK and the standard library (requirement "Minimal dependencies").

### D8. Hardcoded fixture values

`scenarios-check` also reads `expected.yaml` (when it exists) and flags, in the source files under `tests/`, any literal equal to one of its CVE IDs, CPE URIs or KB numbers, printing `file:line` and the value (requirement "Shared expected values"). Contract tests use other identifiers and are not affected.

## Risks / Trade-offs

- [Every rebuild gives different dumps, so another machine's `make fixtures` invalidates the committed `expected.yaml`] → accepted by ADR-0017; `snapshot-check` stops the suite with the instruction. After the merge, the dumps built here are copied to the owner's checkout so its first run matches.
- [Restoring two 300 MB dumps on every stack start takes minutes] → the health check waits for the restore; the 120 second readiness limit starts after `up`. Measured during apply and written in `tests/README.md`.
- [An upstream feed is down while `make fixtures` runs] → step 10 refuses the snapshot and names the item; run again later.
- [Rolling CVE and CPE data change which identifiers meet the scenario needs] → identifiers are chosen when `expected.yaml` is written, from the snapshot it describes, never from memory.
- [The private images need a login on a fresh machine] → checked first, with the fix printed (D2 step 4).
