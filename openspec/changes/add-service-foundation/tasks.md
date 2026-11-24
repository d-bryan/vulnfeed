# Tasks

Every task is one commit whose message starts with `add-service-foundation:`. Within each task, write the named test first from its spec scenario, see it fail, then write the code. This change has no database, so it has no testcontainers tests.

## 1. Module and tooling

- [x] 1.1 Create `go.mod` with `module github.com/d-bryan/vulnfeed`, `go 1.27` and `toolchain go1.27.4` (design D1, version table), and add `bin/` to `.gitignore`; verify `go mod edit -json` shows that module, go and toolchain line, and `go build ./...` succeeds.
- [ ] 1.2 Create `tools/go.mod` with golangci-lint v2.15.0 as its only `tool` (design D12); verify `go tool -modfile=tools/go.mod golangci-lint --version` prints 2.15.0.
- [ ] 1.3 Fill `.golangci.yml`: goimports `local-prefixes: [github.com/d-bryan/vulnfeed]`; enable `depguard` with the per-source rules for `cve`, `cpe`, `oval`, `msrc` and the `internal/api` rule denying `github.com/vulsio/` and `gorm.io/` (design D11); enable `forbidigo` banning package-level viper calls (design D8); remove the TODO comments. Verify `go tool -modfile=tools/go.mod golangci-lint config verify` passes and `golangci-lint run` is clean.

## 2. CLI shell, logging and exit codes (spec `service-cli`)

- [ ] 2.1 Add cobra v1.10.2 and a root command in `cmd/vulnfeed` with `serve`, `ingest` and `spec` as placeholder subcommands, the global `--config` flag, `SilenceErrors` and `SilenceUsage` (design D7). Tests first: `TestHelpListsSubcommands` (`--help` lists the three, exit 0) and `TestUnknownSubcommand` (usage on stderr, exit 2).
- [ ] 2.2 Add the usage-error type and the exit-code mapping in `main` (0 success, 1 runtime failure, 2 usage error). Test first: `TestExitCodes` table-tests nil, a plain error and a usage error.
- [ ] 2.3 Install the `slog` JSON handler on stderr at INFO before any subcommand runs (design D10). Test first: `TestLogLineIsJSON` decodes a captured line and finds `time`, `level`, `msg`, and an `error` key on an error log.

## 3. Configuration (spec `service-config`)

- [ ] 3.1 Tests first in `internal/config`: `TestDefaultListen`, `TestFileOverridesDefault`, `TestEnvOverridesFile` (`VULNFEED_SERVER_LISTEN`), `TestMissingConfigFile` and `TestUnknownKey` (both usage errors naming the path or key), `TestListenValidation` (`[::1]:8080` and `localhost:8080` accepted; `127.0.0.1:70000`, `example.com:80` and `noport` rejected, naming `server.listen`). Verify they fail.
- [ ] 3.2 Implement `internal/config` with a private `viper.New()` instance: `SetDefault` per setting, `SetEnvPrefix("VULNFEED")`, `SetEnvKeyReplacer(strings.NewReplacer(".", "_"))`, `AutomaticEnv`, `SetConfigFile` and `ReadInConfig` only when `--config` is given, `UnmarshalExact` (design D8). Verify the 3.1 tests pass and `golangci-lint run` reports no forbidigo finding.
- [ ] 3.3 Prove the global-viper ban works: add a throwaway file calling `viper.GetString`, see forbidigo report it, delete the file. Verify by recording the lint output in the commit message.

## 4. API builder and contract conventions (spec `api-contract`)

- [ ] 4.1 Add Huma v2.41.0 and `internal/api.New(modules ...Module)` on a fresh `http.ServeMux` with `CreateHooks = nil`, `DocsPath = ""`, `SchemasPath = ""`, `OpenAPIPath = "/openapi"`, title `vulnfeed`, `info.version` `0.1.0`, and `Servers` `http://127.0.0.1:8080` (design D5, D6). Tests first: `TestInfoVersionSemver`, `TestServersEntry`, `TestFrameworkRoutesOff` (`GET /docs` and `GET /schemas/HealthStatus.json` return 404).
- [ ] 4.2 Validate every registered operation: non-empty, unique, lower-camel-case `OperationID` and exactly one tag; return an error naming method and path. Tests first: `TestOperationIDRequired`, `TestOperationIDUnique`, `TestOperationIDLowerCamel`, `TestExactlyOneTag`, each with a test-only module.
- [ ] 4.3 Turn Huma's duplicate-schema-name panic into an error from `New`. Test first: `TestDuplicateSchemaName` registers two types named `Reference` from two test packages and expects an error naming `Reference`.
- [ ] 4.4 Add the finalize step that sets `additionalProperties: true` on every object schema (design D4). Test first: `TestObjectSchemasAllowAdditionalProperties` renders both `OpenAPI().YAML()` and `OpenAPI().DowngradeYAML()` and checks every object component, `ErrorModel` and `ErrorDetail` included.
- [ ] 4.5 Add the generic `Page[T]` type (`items` required, `nextCursor` optional with `omitempty`), leaving `huma.DefaultArrayNullable` at `true`. Tests first: `TestPageSchemaName` (a test module returning `Page[string]` references `PageString`) and `TestArraysNullable` (`items` is `nullable: true` in 3.0.3 and has `"null"` in its 3.1 type list).
- [ ] 4.6 Wrap the mux so its plain-text 404 and 405 become `application/problem+json`, keeping `Allow` on 405 (design D5). Tests first: `TestUnknownPathIsProblem` (`GET /v1/does-not-exist` → 404 with `status` and `title`) and `TestWrongMethodIsProblem` (a test module's GET route answered to POST → 405 problem+json with `Allow`).
- [ ] 4.7 Test `TestNoSchemaFieldOrLinkHeader` against a test module's JSON response: no `$schema` property, no `Link` header. Verify it passes with the 4.1 configuration (no code change expected; fix the configuration if it fails).

## 5. Health endpoint (spec `service-health`)

- [ ] 5.1 Tests first: `TestHealthz` (`GET /healthz` → 200, `application/json`, body `{"status":"ok"}`), `TestHealthStatusSchema` (operation `health`, tag `meta`, 200 references `HealthStatus` with required `status`, `enum: [ok]`), `TestHealthzRejectsPost` (405 problem+json).
- [ ] 5.2 Register `health` in `internal/api.New` with the `HealthStatus` DTO (design D3, D14); verify the 5.1 tests pass.

## 6. `spec` subcommand (specs `service-cli`, `api-contract`, `service-config`)

- [ ] 6.1 Tests first: `TestSpecDefaultOut` (writes `api/openapi.yaml` and `api/openapi-3.0.yaml` in a temp working directory, exit 0), `TestSpecCustomOut` (creates a nested `--out` directory), `TestSpecUnwritableOut` (exit 1, error logged), `TestSpecVersions` (`openapi: 3.1.0` and `openapi: 3.0.3`, same paths and operation IDs), `TestSpecIgnoresConfig` (byte-identical output with `VULNFEED_SERVER_LISTEN=0.0.0.0:9999` set), `TestServedSpecEqualsWritten` (`GET /openapi.yaml` and `GET /openapi-3.0.yaml` from an `httptest` server over `api.New` equal the written bytes).
- [ ] 6.2 Implement `spec` with `--out` (default `api`), calling `api.New` with the module list shared with `serve` and never loading configuration; verify the 6.1 tests pass.
- [ ] 6.3 Run `go run ./cmd/vulnfeed spec` and commit `api/openapi.yaml` and `api/openapi-3.0.yaml`; verify a second run leaves `git diff --exit-code api/` clean.

## 7. `serve` subcommand (spec `service-cli`)

- [ ] 7.1 Tests first: `TestServeDefaultListen` (with no config the resolved address is `127.0.0.1:8080`), `TestServeAnswersHealthz` (starts on `127.0.0.1:0`, `GET /healthz` → 200, an INFO line names the address), `TestServeGracefulShutdown` (cancelling the signal context returns nil within the 10-second deadline, so exit 0), `TestServeInvalidListen` (exit 2 before listening), `TestServeBindFailure` (port already in use → exit 1), `TestNonLoopbackWarning` (`0.0.0.0:0` logs the WARN; `127.0.0.1:0` and `[::1]:0` do not).
- [ ] 7.2 Implement `serve`: load config, `net.Listen` first, `http.Server` with `ReadHeaderTimeout`, `signal.NotifyContext` for SIGINT and SIGTERM, `Shutdown` with a 10-second deadline, the loopback check with `net.IP.IsLoopback` plus `localhost` (design D9); verify the 7.1 tests pass.

## 8. `ingest` subcommand (spec `service-cli`)

- [ ] 8.1 Tests first: `TestIngestUnknownSource` (`ingest cve` → stderr names `cve`, exit 2) and `TestIngestMissingSource` (usage, exit 2). Implement `ingest` with an empty known-source list; verify both pass.

## 9. Module boundaries (TEST-010, design D11)

- [ ] 9.1 Tests first: `TestModuleBoundaries` parses imports under `internal/source/` and `internal/api/` with `go/parser`, and `TestModuleBoundariesCatchesViolation` runs the same check over a `testdata/` fixture where `internal/source/a` imports `internal/source/b` and `internal/api` imports `internal/source/a`, expecting both violations. Implement the check; verify both tests pass on the real tree.
- [ ] 9.2 Prove the depguard rules from 1.3 fire: add a throwaway `internal/source/cve` file importing `github.com/d-bryan/vulnfeed/internal/source/cpe`, see depguard report it, delete both. Verify by recording the lint output in the commit message.
- [ ] 9.3 Update the module-wiring invariant in `CLAUDE.md` and `openspec/config.yaml`: `cmd/vulnfeed` passes each module's `Register` into `internal/api.New`, and `internal/api` imports no module (design D11, owner decision). Also drop CLAUDE.md's note that depguard and `local-prefixes` are TODO. Verify `openspec validate --all --strict` passes.

## 10. Build and CI (NFR-004, CON-006, TEST-005)

- [ ] 10.1 Add a `Makefile` with `build` (`bin/vulnfeed`), `test`, `lint` (through `tools/go.mod`), `spec` and `check` (all of them); verify `make check` passes and `bin/vulnfeed --help` lists the three subcommands.
- [ ] 10.2 Add `.github/workflows/ci.yml` (design D13): `push` and `pull_request` on `master`, `permissions: contents: read`, `actions/checkout` and `actions/setup-go` pinned by the SHAs in the design's version table with `go-version-file: go.mod`, and jobs `lint`, `test` (`go test -race ./...`), `spec` (`go run ./cmd/vulnfeed spec` then `git diff --exit-code api/`) and `openspec` (`actions/setup-node` pinned by SHA, Node 24, `npx --yes @fission-ai/openspec@2.1.1 validate --all --strict`). Verify the file parses as YAML and every `uses:` line carries a 40-character SHA with the version in a comment. The first real run happens when the owner pushes.

## 11. Final checks

- [ ] 11.1 Run `go tool -modfile=tools/go.mod golangci-lint run`, `go test -race ./...`, `openspec validate --all --strict`, then `go run ./cmd/vulnfeed spec` and `git diff --exit-code api/`; verify all four are clean.

## Workflow follow-up

- Owner doc updates this change implies (the change does not edit `docs/`): `06-ARCHITECTURE.md` (module wiring through `cmd/vulnfeed`, error schema `ErrorModel`, `/docs` and `/schemas` off, the `servers` entry, `VULNFEED_` environment names and `--config`, module path `github.com/d-bryan/vulnfeed`); `09-VALIDATION-PLAN.md` (TEST-005 and TEST-010 to pass after the first CI run); `02-REQUIREMENTS.md` CON-001 (only go-cpe declares `go 1.27`).
- Owner updates in `../vulnerability-feed-sdk`: module path and image name, `ErrorModel` instead of `Problem`, and the `meta`/`health` naming.
- Verify with `/openspec-verify-change`, then archive with `/openspec-archive-change` after review.
