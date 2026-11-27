# Tasks

Integration tests run through testcontainers on Podman (`make test-integration`, which sets `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED`; see CLAUDE.md). Before any `compose up`, check that ports 5432 and 8080 are free (`lsof -nP -iTCP:<port> -sTCP:LISTEN`). Use only the compose projects `vulnfeed-local` and `vulnfeed-e2e`. Commit each task as `harden-deployment-config: <step>`.

## 1. Licences in the source and the images (CR-045, CON-004; spec "Images carry the upstream licences")

- [x] 1.1 Add `TestCopiedFilesCarryNotice` to `internal/source/oval` (design D7). It checks three things: every non-test `glue_*.go` except `glue.go`, plus `pages.go`, `fedora.go` and `ubuntu.go`, has a header naming goval-dictionary and "Apache License 2.0"; each is listed in `third_party/goval-dictionary/README.md`; and the README names the goval version in `go.mod`. Verify that it fails on the eight glue files and `pages.go`.
- [x] 1.2 Add the per-file Apache-2.0 notice to the eight `glue_<distro>.go` files and to `pages.go` (`major`, `filterByRedHatMajor`, the release rules `normalizeRelease` restates), in the form `fedora.go:3-6` uses, and list `pages.go` in `third_party/goval-dictionary/README.md`. Verify that `TestCopiedFilesCarryNotice` passes and that `TestFedoraPortMatchesUpstream`, `TestUbuntuPortMatchesUpstream` and `TestReleaseRulesMatchUpstream` still pass (`go test ./internal/source/oval/...`).
- [x] 1.3 Add `TestThirdPartyLicences` to `internal/buildinfo` (design D7). It computes the git blob SHA-1 of `third_party/<module>/LICENSE` for the four upstreams and compares each with the upstream blob recorded in the test (go-cve-dictionary and go-cpe-dictionary `39b8a5580fdae008b6526be96b9b46bd07badee3`, goval-dictionary `8dada3edaf50dbc082c9a125058f25def75e625a`, windows-vuln-feed `3827b0031fea5083c5b142829c878ad7c45723a7`; re-check each with `gh api "repos/vulsio/<repo>/contents/LICENSE?ref=<ref>" --jq .sha`). It also checks that each folder's `README.md` names the version `go.mod` pins. Verify that it fails for the three missing folders and that `TestModuleBoundaries` (TEST-010) still passes.
- [x] 1.4 Add `third_party/go-cve-dictionary/`, `third_party/go-cpe-dictionary/` and `third_party/windows-vuln-feed/`. Each holds `LICENSE`, copied unchanged with `gh api … --jq .content | base64 -d` at v0.16.2, v0.10.0 and `eaf98924d2a7`, and a short `README.md` naming the version, the tag commit, the licence and "no NOTICE file". Update CLAUDE.md's `third_party/` row. Verify that `TestThirdPartyLicences` passes.
- [x] 1.5 Add `!third_party/` to `.dockerignore`, and `COPY third_party /usr/share/doc/vulnfeed/third_party` to the `ingest` and `serve` stages of `Dockerfile`. Add one `deploy/README.md` sentence saying where the licences are. Verify: `make image` succeeds, and for each image, `podman create` then `podman export <id> | tar -t | grep usr/share/doc/vulnfeed/third_party/` lists the four `LICENSE` files (then `podman rm` the created container). Record the listing in the commit message. Check the hooks' `pin-check` output: base digests unchanged.

## 2. Container privileges (CR-039, O1; specs "Vulnfeed containers run without extra privileges", "Serve has a read-only root filesystem")

- [x] 2.1 In `deploy/compose.yaml`, give `vulnfeed` and `ingest` `security_opt: [no-new-privileges:true]` and `cap_drop: [ALL]`, and give `vulnfeed` `read_only: true` (design D1, D2). Add a comment on `ingest` saying why it has no `mem_limit` (O1 a, design D3). Add a `deploy/README.md` paragraph on the settings. Verify: `podman compose -f deploy/compose.yaml --env-file <temp env with three dummy passwords> --profile ingest config` shows the keys on both services and `read_only: true` only on `vulnfeed`.
- [x] 2.2 Check by hand on a running stack (ports free; project `vulnfeed-local`): `podman compose -f deploy/compose.yaml up --build -d`. Then `podman inspect --format '{{.HostConfig.SecurityOpt}} {{.EffectiveCaps}} {{.BoundingCaps}} {{.HostConfig.ReadonlyRootfs}}'` on the `vulnfeed` container shows `no-new-privileges`, two empty capability sets and `true` (Podman lists a dropped `ALL` as the eleven default capabilities in `HostConfig.CapDrop`, so the empty sets are the check; for `ingest`, `grep ^Cap /proc/self/status` shows `CapEff` and `CapBnd` zero), and `curl` of `/healthz` and `/readyz` on 127.0.0.1:8080 returns 200 (spec scenarios "Serve container settings" and "Read-only serve root filesystem"). Record the output in the commit message. The automated check belongs to `harden-e2e-checks`.

## 3. Role script (CR-040, O3; specs "Role passwords stay off the command line", "Role script is safe to re-run")

- [x] 3.1 In `internal/db/roles_integration_test.go`, add three tests on the `dbtest.Start` container. Each runs `psql --no-psqlrc -U postgres -d vulnfeed -f /vulnfeed/sql/roles.sql` through `Container.Exec` with `exec.WithEnv` (testcontainers-go v0.45.0):
  - `TestRolesScriptRerun`: different passwords in the environment; it exits 0, both roles still log in with their original passwords, and the container log holds no error from the script and neither password.
  - `TestRolesScriptOneRoleMissing`: after `REVOKE ALL ON DATABASE vulnfeed FROM vulnfeed_serve; DROP ROLE vulnfeed_serve`, it exits 0, `vulnfeed_serve` exists with `CONNECT` and `default_transaction_read_only = on`, and `vulnfeed_ingest` keeps its password.
  - `TestRolesScriptPasswordUnset`: without `VULNFEED_SERVE_PASSWORD`, after dropping `vulnfeed_serve`, it exits non-zero, its output names the variable, and it creates no role.

  Verify with `make test-integration` (or `go test -race -tags integration -run 'TestRolesScript' ./internal/db/` with the Podman environment) that they fail against today's script.
- [x] 3.2 Rewrite `deploy/sql/roles.sql` as design D5 outlines: the four session logging `SET`s (O3 a), `\getenv` for both passwords, a `RAISE EXCEPTION` naming an unset variable, `\gset` existence checks guarding each `CREATE ROLE`, and the grants and `ALTER ROLE … SET default_transaction_read_only = on` outside the guard. Update its header comment. Drop the two `-v …password` arguments from `deploy/initdb/10-roles.sh` and keep its `:?` checks. If `bound-serve-database-access` has landed, keep its `ALTER ROLE` statements outside the guard. Verify that the three new tests and `TestRolesScript` pass, and that `grep -n password deploy/initdb/10-roles.sh` shows no `-v` argument.
- [x] 3.3 Rewrite `deploy/README.md` "With your own PostgreSQL 18", step 1:
  - `read -rs` and `export` both variables, then `psql --dbname vulnfeed -f deploy/sql/roles.sql`;
  - psql 15 or later, and both passwords non-empty;
  - re-running is safe and changes no existing password; `\password` changes one;
  - the script keeps its own statements out of the server log, but `pg_stat_statements`, if installed, is not covered (O3).

  Verify that the documented variable names and command match what `TestRolesScriptRerun` runs.

## 4. Serve memory limit (CR-055, O2; spec "Serve has a soft memory limit")

- [x] 4.1 Add `GOMEMLIMIT: ${VULNFEED_SERVE_GOMEMLIMIT:-1GiB}` to the `vulnfeed` service's environment (design D4). Document `VULNFEED_SERVE_GOMEMLIMIT` in `deploy/.env.example` (format, `off`, a malformed value stops `serve`) and in `deploy/README.md`. Verify with `podman compose … config`: with no variable it shows `GOMEMLIMIT: 1GiB`, and with `VULNFEED_SERVE_GOMEMLIMIT=2GiB` in the temp env file it shows `2GiB` (both spec scenarios).
- [x] 4.2 Take the measurement in design D4 on `vulnfeed-local` (TEST-019, CPE part):
  - **Data:** a full default `ingest cpe`, unless `/v1/sources` already shows `cpe` `ok` at v0.10.0.
  - **Runs:** a measurement-only compose override in the scratch directory, never committed, with `GODEBUG=gctrace=1`. Build the pair set and the title set, then the `listCpes` lists of the 128 pairs with the most rows. Do it once without `GOMEMLIMIT` and once with `1GiB`.
  - **Record** in `openspec/changes/harden-deployment-config/measurements.md`: `podman stats --no-stream` memory, the live heap from the last gctrace line, and a warm 128-character `searchCpes` time.
  - **Stop for the owner** if CPE container memory with the full LRU exceeds 512 MB (O6), or if a warm `searchCpes` exceeds 1 s with the limit set.

## 5. CI timeouts (CR-042, CI part)

- [x] 5.1 Add `timeout-minutes` to every job in `.github/workflows/ci.yml` (design D6): `lint` 20, `test` 20, `integration` 30, `e2e` 45, `spec` 15, `openspec` 10. Verify: `grep -c 'timeout-minutes:' .github/workflows/ci.yml` prints 6, the action SHAs are unchanged, and the `pin-check` hook reports nothing.

## 6. Database TLS note (CR-057)

- [x] 6.1 In `deploy/README.md` "With your own PostgreSQL 18", step 2, recommend `sslmode=verify-full` (with `sslrootcert` when the CA is not in the system store) for a database on another host. Say that the defaults leave `sslmode` unset, which pgx treats as `prefer`, and that TLS deployment stays out of scope (OOS-006) (design D8). Verify that `TestSourceDSN` (`internal/db/dsn_test.go:11`) passes with an added case: the note's example URL with `sslmode=verify-full&sslrootcert=…` keeps both parameters after the per-source `search_path` is added (`go test ./internal/db/`).

## 7. Final checks

- [x] 7.1 `go tool -modfile=tools/go.mod golangci-lint run` and `go test ./...` pass.
- [x] 7.2 `make check` passes (lint, test, hooks-test, spec), and `go run ./cmd/vulnfeed spec` leaves `api/` with no diff.
- [x] 7.3 `make test-integration` passes, including the three new role-script tests.
- [x] 7.4 `make e2e` passes with the new compose settings (TEST-017 in part, TEST-018): `git` runs in the hardened `ingest`, and the read-only `serve` answers. Record the check count.
- [x] 7.5 `openspec validate harden-deployment-config --strict` and `openspec validate --all --strict` pass.

## Workflow follow-up

- The owner reviews, then archives the change. The archive hook scaffolds `sync-docs-harden-deployment-config`, which carries design.md's doc updates into `docs/architecture/`.
- `harden-e2e-checks` then asserts the container settings, `GOMEMLIMIT` and the licence files on running containers.
