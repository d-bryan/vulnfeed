# Tasks

Every task is one commit whose message starts with `add-local-deployment:`. Within each task, write the named test first from its spec scenario, see it fail, then write the code. Integration tests carry `//go:build integration`, use testcontainers v0.45.0 with the PostgreSQL image pinned in the design, and run locally on Podman with the CLAUDE.md `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true` settings.

## 1. Database settings (spec `service-config`)

- [x] 1.1 Add pgx v5.13.0. Tests first in `internal/config`: `TestDatabaseDefaults`, `TestDatabaseEnvNames` (`VULNFEED_DATABASE_INGEST_DSN`, `VULNFEED_DATABASE_SERVE_DSN`, `VULNFEED_DATABASE_SERVE_ROLE`), `TestInvalidDSN` (`postgres://[bad` names `database.serve_dsn`, and a DSN with a password never shows it), `TestDSNWithSearchPathRejected` (URL and keyword forms), `TestServeRoleValidation` (`serve; drop`, upper case, 64 characters rejected). Implement the settings with `pgxpool.ParseConfig` validation; verify the tests pass and `cmd/vulnfeed` maps these errors to exit 2.

## 2. Connection helpers (spec `database-setup`)

- [x] 2.1 Tests first in `internal/db`: `TestSourceDSN` (URL and keyword forms gain `search_path=<schema>` and keep every other parameter; an unknown schema name is rejected) and `TestDescribeHidesPassword` (host, port, database and user, never the password). Implement `SourceDSN` and `Describe`; verify both pass.

## 3. Role setup script (specs `local-deployment`, `database-setup`)

- [x] 3.1 Write `deploy/sql/roles.sql` (the S4 admin step: the two roles, `CONNECT`/`CREATE` grants, `default_transaction_read_only` for serve; passwords as psql variables) and `deploy/initdb/10-roles.sh` (runs it with `ON_ERROR_STOP`, passwords from the environment). Add the integration test harness `internal/db/dbtest` that starts the pinned image with `deploy/initdb/` and `deploy/sql/` mounted as compose mounts them. Test first: `TestRolesScript` (both roles exist with those attributes; `public` is empty). Verify with `go test -tags integration ./internal/db/...`.

## 4. Preparation (spec `database-setup`, design D7)

- [x] 4.1 Integration tests first: `TestPrepareCreatesSchemas` (five schemas owned by the ingest role, nothing in `public`), `TestPrepareIdempotent`, `TestServeReadsTableCreatedAfter`, `TestServeReadsTableCreatedBefore`, `TestServeCannotWrite` (`CREATE TABLE` and `INSERT` on the serve connection are refused), `TestSourceSchemaIsolation` (an unqualified table through the `cpe` source DSN lands in `cpe` only). Verify they fail.
- [x] 4.2 Implement `db.Prepare` (one transaction as the ingest role: default privileges for the serve role, `CREATE SCHEMA IF NOT EXISTS` for `cve`, `cpe`, `oval`, `msrc`, `meta`, per-schema `USAGE` and `SELECT ON ALL TABLES` grants; the role name quoted with `pgx.Identifier{…}.Sanitize()`). Verify the 4.1 tests pass.
- [x] 4.3 Run `Prepare` in `ingest` after the source argument is accepted and before loading it. Tests first: `TestIngestPreparesBeforeSource` (a test-registered source and an unreachable ingest DSN: exit 1, the error names host and role, no password) and `TestIngestUnknownSourceSkipsDatabase` (an unknown source still exits 2 without connecting). Verify both pass.

## 5. Readiness (spec `service-health`, design D8)

- [x] 5.1 Tests first in `internal/api`: `TestReadyzReady` (a pinger that answers gives 200 `{"status":"ready"}`), `TestReadyzDown` (an erroring or slow pinger gives 503 problem+json within the 2-second timeout, with no host or password in `detail`), `TestReadyStatusSchema` (`ready`, tag `meta`, `ReadyStatus` with `enum: [ready]`, a documented 503 referencing `ErrorModel`), `TestReadyzRejectsPost`. Implement `api.Readiness(Pinger) Module`; verify the tests pass.
- [x] 5.2 Open the serve pool in `serve` with `pgxpool.NewWithConfig` from `database.serve_dsn`, pass it to `Readiness`, close it after shutdown; `spec` registers `Readiness(nil)`. Tests first: `TestServeStartsWithDatabaseDown` (an unreachable DSN: `serve` runs, `/healthz` 200, `/readyz` 503) and, with `-tags integration`, `TestServeReadyzFollowsDatabase` (200 against the container, 503 after it stops). Verify both pass and `TestSpecIgnoresConfig` still passes.
- [x] 5.3 Run `go run ./cmd/vulnfeed spec` and commit the regenerated `api/openapi.yaml` and `api/openapi-3.0.yaml`; verify a second run leaves `git diff --exit-code api/` clean.

## 6. Container image (spec `local-deployment`, design D9)

- [x] 6.1 Add the multi-stage `Dockerfile` (`golang:1.27.4-trixie` and `distroless/static-debian13:nonroot`, both by digest; `CGO_ENABLED=0`, `-trimpath`; entry point `vulnfeed`, default command `serve`) and `.dockerignore`. Verify `podman build` succeeds, `podman image inspect` shows user `nonroot` (65532), and running the image with `--help` lists the three subcommands.

## 7. Compose (spec `local-deployment`, designs D5 and D6)

- [x] 7.1 Add `deploy/compose.yaml` (PostgreSQL 18.7-trixie by digest with `POSTGRES_DB=vulnfeed`, a named volume at `/var/lib/postgresql`, the init script and `roles.sql` mounted, a `pg_isready` healthcheck, no published port; `vulnfeed` built from the `Dockerfile`, `VULNFEED_SERVER_LISTEN=0.0.0.0:8080`, both connection strings built from the passwords, published on `${VULNFEED_PUBLISH_ADDR:-127.0.0.1}:${VULNFEED_PUBLISH_PORT:-8080}:8080`, `depends_on` the healthy database), `deploy/.env.example`, and `deploy/.env` in `.gitignore`. Verify `podman compose -f deploy/compose.yaml config` fails naming `VULNFEED_SERVE_PASSWORD` when it is unset, and with throwaway passwords shows the `127.0.0.1` publish and no database port.
- [x] 7.2 Write `deploy/README.md`: compose up, `ingest` through `compose run --rm`, the publish variables with the no-authentication warning, `down -v` after a failed first run, and the own-PostgreSQL path (`createdb vulnfeed`, then `psql … -f deploy/sql/roles.sql`). Verify every command in it runs as written in task 8.1's environment.

## 8. End to end (TEST-018, TEST-017 in part, design D10)

- [x] 8.1 Add `deploy/e2e.sh`: refuse to start if port 8080 is in use; generate throwaway passwords into a temporary env file; `compose -p vulnfeed-e2e up --build --wait`; check `/healthz` and `/readyz` on `127.0.0.1:8080`; check no host port maps PostgreSQL; check the host's network address refuses port 8080 (skip, saying so, if there is none); check `compose run --rm ingest cve` exits 2; check the `vulnfeed` container's environment holds no ingest credentials; always `down -v`. Verify it passes with `podman compose` locally.

## 9. Test gaps from the `add-service-foundation` verification

- [ ] 9.1 Add `TestServeBindsResolvedDefault` (an injected listen function records `127.0.0.1:8080` with no config), `TestServeSIGTERMExitsZero` (builds the binary, starts `serve` on a free port, sends SIGTERM, expects exit 0), and `TestServeMissingConfigFile` (`runCLI(t, "serve", "--config", <missing>)` exits 2 naming the path). Verify all three pass.

## 10. Build, CI and project notes

- [ ] 10.1 Add Makefile targets `test-integration` (`go test -race -tags integration ./...`), `image` (`podman build`) and `e2e` (`deploy/e2e.sh`); verify each runs.
- [ ] 10.2 Add CI jobs `integration` (`go test -race -tags integration ./...` on the runner's Docker) and `e2e` (`deploy/e2e.sh` with `docker compose`), using the SHA-pinned actions already in `ci.yml`. Verify the file parses and every `uses:` line carries a SHA; the first run happens on the owner's push.
- [ ] 10.3 Update `CLAUDE.md`: the repo map gains `deploy/`, `Dockerfile` and `internal/db/`; the command block gains `make test-integration` and `make e2e`. Verify `openspec validate --all --strict` passes.

## 11. Final checks

- [ ] 11.1 Run `go tool -modfile=tools/go.mod golangci-lint run`, `go test -race ./...`, `go test -race -tags integration ./...`, `openspec validate --all --strict`, `go run ./cmd/vulnfeed spec` with `git diff --exit-code api/`, and `make e2e`; verify all six are clean.

## Workflow follow-up

- Owner doc updates this change implies (the change does not edit `docs/`):
  - `06-ARCHITECTURE.md`: the database settings replace the single `dsn`; the status schema is `meta`; the compose variables; `ingest` prepares the database.
  - `09-VALIDATION-PLAN.md`: TEST-018 to pass; TEST-004 role recipe; TEST-017 partial.
  - ADR-008: the publish variable names.
  - `08-IMPLEMENTATION-ROADMAP.md`: the gate's compose item.
- Verify with `/openspec-verify-change`, then archive with `/openspec-archive-change` after review.
