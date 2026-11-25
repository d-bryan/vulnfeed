# Design

## Context

See `proposal.md` for why. The repository has docs, spikes and OpenSpec config but no Go module. Spike S2 (`spikes/s2/`) already built a throwaway Huma API with the ADR-004 settings, so most Huma behaviour below is observed, not assumed. The behaviour is specified in `specs/service-cli`, `specs/service-config`, `specs/api-contract` and `specs/service-health`; this document covers how.

Constraints that shape the approach:
- **No database and no upstream import in this change.** `serve` opens no connection, and no vulsio module is imported, so no upstream function is called and no DB role is used. The read-only `serve` role and the migrating `ingest` role arrive with `add-local-deployment`.
- **Global viper belongs to the upstreams.** The pinned upstreams read package-level `viper.Get*`, and only `ingest` may set those keys (CLAUDE.md invariant). Our own configuration must never touch the global viper instance.
- **The spec must be finished before anything reads it.** Huma renders `/openapi.yaml` and `/openapi-3.0.yaml` on the first request and caches the bytes (`api.go:584-605` at v2.41.0, which call `OpenAPI().YAML()` and `OpenAPI().DowngradeYAML()`). Every change to the document must happen before `serve` accepts a request.

Versions, all checked on 2026-11-24:

| Item | Version | Source |
| --- | --- | --- |
| Go | `go 1.27` with `toolchain go1.27.4` | golang/go tags (go1.27.4 is the newest 1.27 patch); CON-001; go-cpe-dictionary v0.10.0 declares `go 1.27` (go-cve v0.16.2 and goval v0.15.3 declare `go 1.25.0`) |
| Huma | `github.com/danielgtaylor/huma/v2` v2.41.0 | CON-001; GitHub release 2026-11-17; used in spike S2 |
| cobra | `github.com/spf13/cobra` v1.10.2 | Latest release (2025-12-04); the version all three pinned upstreams require |
| viper | `github.com/spf13/viper` v1.21.0 | Latest release (2025-09-08); the version all three pinned upstreams require. `New`, `SetConfigFile`, `SetConfigType`, `SetEnvPrefix`, `SetEnvKeyReplacer`, `AutomaticEnv`, `SetDefault`, `ReadInConfig`, `UnmarshalExact` exist in `viper.go` at that tag |
| golangci-lint | v2.15.0 (`github.com/golangci/golangci-lint/v2/cmd/golangci-lint`) | Latest release (2026-10-16); matches the local binary the PostToolUse hook runs |
| actions/checkout | v7.0.1, `3d3c42e5aac5ba805825da76410c181273ba90b1` | GitHub tag ref |
| actions/setup-go | v7.1.0, `d8cbb8045d7f43706b9177cceb36c1f91a6644d5` | GitHub tag ref (released 2026-11-17) |
| actions/setup-node | v7.1.0, `949feb2413d6458794dcd2491c4babbbce0c15c1` | GitHub tag ref (released 2026-10-08); only for D13 |
| OpenSpec CLI | `@fission-ai/openspec` 2.1.1 (needs Node >= 22.20.0) | npm; matches the local CLI. 2.2.0 was published 2026-11-24 and is not adopted here |

## Goals / Non-Goals

**Goals:**
- Fix the module path, package layout and wiring pattern every later change follows: `cmd/vulnfeed` builds one Huma API from a list of module `Register` functions, and both `serve` and `spec` use the same builder.
- Make the ADR-004 and spike S2 contract conventions automatic and tested, so no module can drift from them.
- Make the CLAUDE.md invariants that can be checked mechanically fail in lint or tests, not in review.

**Non-Goals:**
- Any database, compose or role work (`add-local-deployment`).
- A `Store` abstraction for source modules: its shape is settled by the first module (`add-cve-module`). This change defines only `Register`'s Huma side.
- Release builds, images and versioning of the binary (`add-release-packaging`).

## Decisions

Each decision below was presented as a recommended default. The owner's answers (2026-11-24) are recorded here and override the recommendation where they differ:

| # | Decision | Owner's answer |
| --- | --- | --- |
| D1 | Module path | **`github.com/d-bryan/vulnfeed`** (option b, not the recommendation) |
| D2 | Error schema name | **Keep Huma's `ErrorModel` and `ErrorDetail`** (option a, not the recommendation) |
| D3 | Health tag and ID | Follow `06-ARCHITECTURE.md`: `health`, `meta` |
| D6 | `info.version` | `0.1.0`, unchanged until the v0.1.0 tag |
| D8 | Configuration | Private viper instance; **ban global viper** with forbidigo |
| D11 | Module wiring | Option a: `cmd/vulnfeed` wires modules into `internal/api.New` |
| D13 | CI | Include the `openspec` job |

All other decisions (D4, D5, D7, D9, D10, D12, D14) stand as recommended.

### D1. Go module path

| Option | For | Against |
| --- | --- | --- |
| **a. `github.com/d-bryan/vulnerability-feed`** | The rewrite replaces `../vulnerability-feed` (CLAUDE.md). The SDK repo's README, pins and image name (`ghcr.io/d-bryan/vulnerability-feed`) already point at that repository, so pushing this repo there keeps them valid | The local directory is `vulnfeed`, a different name |
| b. `github.com/d-bryan/vulnfeed` | Matches the directory and binary name | A new GitHub repository; the SDK repo's pins, image name and docs would all change |

Recommended was a. **Owner chose b: `github.com/d-bryan/vulnfeed`.** The binary is `vulnfeed`. The module path sets goimports `local-prefixes` and every depguard rule. Consequence for the owner: the SDK repo's pins, image name (`ghcr.io/d-bryan/vulnerability-feed`) and README links point at the old repository and need updating there.

### D2. Error schema name

Huma names its RFC 9457 model `ErrorModel` (and `ErrorDetail`); the SDK repo's `DEPENDENCIES.md` expects a `Problem` schema (spike S2 finding 5).

| Option | Cost |
| --- | --- |
| a. Keep `ErrorModel` and `ErrorDetail` | None here; the SDK repo changes its expectation |
| **b. Rename in the schema namer: `huma.ErrorModel` → `Problem`, `huma.ErrorDetail` → `ProblemDetail`** | A two-entry table in a custom namer passed to `huma.NewMapRegistry`; the JSON on the wire is unchanged. The old repo used the same mechanism (`../vulnerability-feed/internal/api/huma_schemas.go`) |
| c. Own error type, replacing `huma.NewError` (a package variable in `error.go:243`) | More code to keep in step with Huma |

Recommended was b. **Owner chose a: keep `ErrorModel` and `ErrorDetail`.** The registry therefore uses `huma.DefaultSchemaNamer` unchanged (`Page[T]` becomes `PageT`), and no custom namer is written. The SDK repo's `DEPENDENCIES.md` expectation of `Problem` is updated there by the owner.

### D3. Health operation's tag and ID

`06-ARCHITECTURE.md` names it `health` with tag `meta`. The SDK repo's `DEPENDENCIES.md` lists tags `cves`, `cpes`, `oval`, `windows`, `feeds`, `service` and acronym IDs such as `getCVE`, written for the old server (spike S2 finding 6).

**Recommended: follow `06-ARCHITECTURE.md` (`health`, `meta`).** `docs/architecture/` is canonical for this repo, and the owner updates the SDK repo's list. The same rule then governs every later module. Only `/healthz` is affected in this change; the module names (`cve` vs `cves`) are confirmed in `add-cve-module`.

### D4. `additionalProperties: true` mechanism

| Option | Evidence |
| --- | --- |
| **a. A finalize step after all `Register` calls: set `AdditionalProperties = true` on every object schema in `OpenAPI().Components.Schemas.Map()`** | Spike S2 `open` variant: all five SDK targets generate; the Go SDK tolerates added fields. Covers Huma's own schemas (`ErrorModel`, `ErrorDetail`) too |
| b. A blank field `_ struct{} \`additionalProperties:"true"\`` in every DTO | Huma reads the tag from the field named `_` (`schema.go:1165-1169`). Cannot reach Huma's own error types; relies on every author remembering |
| c. A wrapping `huma.Registry` | Huma reads the registry's config through an unexported type, so a wrapper can't carry it (UNVERIFIED in detail; not pursued) |

**Recommended: a**, in `internal/api`'s builder, so `serve` and `spec` share it. A test asserts the property over both generated files. One consequence carries over from S2: Huma validates request bodies against the same schemas, so unknown request fields are accepted. No operation in this change has a body.

### D5. API builder and wiring

`internal/api.New(modules ...Module) (huma.API, error)` builds the API on a fresh `http.ServeMux`:
1. `huma.DefaultConfig(title, Version)`, then `CreateHooks = nil`, `DocsPath = ""`, `SchemasPath = ""`, `OpenAPIPath` left at `/openapi` (Huma then serves `.yaml`, `.json`, `-3.0.yaml`, `-3.0.json`), `Servers = []*huma.Server{{URL: "http://127.0.0.1:8080"}}`, and Huma's default registry and namer (D2).
2. `humago.New(mux, cfg)`.
3. Registers `/healthz`, then calls each module's `Register(api)`.
4. Validates every operation: a non-empty `OperationID`, unique, lower camel case, and exactly one tag. Huma's `Register` does not check these (`huma.go:858-` panics only on missing method, path or non-struct input and output), so the builder returns an error naming the method and path.
5. Finalizes the schemas (D4).
6. Wraps the mux so the mux's own plain-text 404 and 405 become `application/problem+json`, keeping the `Allow` header on 405.

Duplicate schema names already panic in the registry (`registry.go:137`, "duplicate name"); the builder recovers that panic into an error so `spec` and `serve` exit 1 with the message.

`spec` and `serve` both call `New` with the same module list. `spec` then writes `OpenAPI().YAML()` and `OpenAPI().DowngradeYAML()`; `serve` serves the mux. Because both run the same code, the byte-equality requirement holds by construction, and a test checks it over HTTP.

`Page[T]` lives in `internal/api` so every module returns the same generic type. Arrays stay nullable: `huma.DefaultArrayNullable` is left at its default, `true` (S2 D2).

### D6. `info.version` starting value

| Option | Meaning |
| --- | --- |
| **a. `0.1.0`, unchanged until the v0.1.0 tag** | Matches the roadmap's first tag; semver's suggested starting point. Bump rules (minor for additive, major for breaking) apply from the tag on |
| b. `0.1.0-dev`, changed to `0.1.0` at the tag | Signals "unreleased" in specs the SDK repo pins locally (its ADR-0014) |
| c. `0.0.1`, bumped on every contract change from now | Bumps before anyone consumes the spec carry no information |

**Recommended: a.** Nothing consumes the spec before v0.1.0 except the SDK repo's local pin mode.

### D7. CLI library

| Option | For | Against |
| --- | --- | --- |
| **a. cobra v1.10.2** | Subcommands, help and a global `--config` flag for free; already in the module graph at this exact version through all three upstreams, so no new module | Its default error output and exit handling must be silenced (`SilenceErrors`, `SilenceUsage`) so our exit codes (spec `service-cli`) hold |
| b. Standard library `flag` with one `FlagSet` per subcommand | No dependency | Hand-written dispatch, help and usage |

**Recommended: a.** Usage errors (unknown command, flag or argument, invalid config) are wrapped in one error type that `main` maps to exit code 2; everything else maps to 1.

### D8. Configuration library

| Option | For | Against |
| --- | --- | --- |
| **a. A private viper instance (`viper.New()`)** | Already in the graph (v1.21.0); YAML, env prefix and key replacer, `UnmarshalExact` rejects unknown file keys | Easy to misuse the global functions by accident |
| b. koanf | Clean API | A new dependency |
| c. `gopkg.in/yaml.v3` plus hand-written env lookups | No new dependency | More code per setting |

**Recommended: a**, with a guard against the accident: a forbidigo rule bans package-level viper calls (`viper.Get*`, `viper.Set*`, `viper.Bind*`, `viper.AutomaticEnv`, `viper.ReadInConfig`, `viper.Unmarshal*`, `viper.IsSet`, `viper.Reset`) everywhere. `add-local-deployment` excludes only the one file that sets the upstream globals. Each setting gets a `SetDefault`, which also makes `AutomaticEnv` see it. Environment names are `VULNFEED_` plus the upper-case key with `.` replaced by `_` (`SetEnvPrefix("VULNFEED")`, `SetEnvKeyReplacer(strings.NewReplacer(".", "_"))`), so `server.listen` is `VULNFEED_SERVER_LISTEN`.

`spec` never loads configuration (spec `service-config`, "Spec ignores configuration").

### D9. `serve` runtime

- `http.Server` with `ReadHeaderTimeout` (gosec G112) and the handler from D5; `net.Listen` on `server.listen` first, so a bind failure exits 1 before logging "listening".
- `signal.NotifyContext` for SIGINT and SIGTERM, then `Server.Shutdown` with a 10-second deadline (an assumption; no requirement sets one).
- The non-loopback warning: the host is parsed with `net.SplitHostPort`; `localhost`, `127.0.0.0/8` and `::1` count as loopback (`net.IP.IsLoopback`). Anything else, including `0.0.0.0` and `::`, logs the WARN from spec `service-cli`.

### D10. Logging

`log/slog` with `slog.NewJSONHandler(os.Stderr, …)` as the default logger, level INFO, created in `main` before any subcommand runs. The existing sloglint setting (`forbidden-keys: [err]`) enforces the `error` key. A log-level setting is not added until something needs it.

### D11. Module boundaries (TEST-010)

Where the modules are wired:

| Option | Meaning |
| --- | --- |
| **a. `cmd/vulnfeed` imports each module and passes its `Register` into `internal/api.New`; `internal/api` imports no module** | The dependency points one way (modules depend on `internal/api` for `Page[T]` and the API type; nothing in `internal/` depends on a module), which a test can check simply. It refines the wording of `06-ARCHITECTURE.md` ("`internal/api` knows each module only through its `Register(api, store)` function") and of the CLAUDE.md invariant ("`internal/api` imports only each module's `Register`") |
| b. `internal/api` imports each module's root package and calls its `Register` | The literal reading of both texts. `internal/api` and the modules then import each other's packages in opposite directions, so `Page[T]` must live in a third package to avoid an import cycle |

**Recommended: a.** If accepted, the CLAUDE.md invariant and `06-ARCHITECTURE.md` get the refined wording (owner doc updates).

How the boundary is enforced:
- **Test:** a Go test parses every non-test file under `internal/source/` with `go/parser` (imports only) and fails when `internal/source/<a>/…` imports `<module>/internal/source/<b>` for any `b ≠ a`. Under option a, it also fails when `internal/api` imports anything under `internal/source/`. A fixture under `testdata/` proves the test catches a violation, because no source module exists yet.
- **Lint:** depguard rules per source module (`files: ["**/internal/source/cve/**"]`, `deny: [{pkg: "<module>/internal/source/", …}]`, `allow: ["<module>/internal/source/cve"]`, `list-mode: lax`, and likewise for `cpe`, `oval`, `msrc`), plus a rule denying `github.com/vulsio/` and `gorm.io/` in `internal/api/**` (upstream structs never leave their module). goimports `local-prefixes: [<module>]`.

### D12. Tools and golangci-lint

| Option | For | Against |
| --- | --- | --- |
| **a. golangci-lint v2.15.0 in `tools/go.mod`, run as `go tool -modfile=tools/go.mod golangci-lint`, locally and in CI** | The CLAUDE.md pinning rule; golangci-lint's docs accept a dedicated module file as the way to use `go tool` | golangci-lint's docs "don't recommend" `go tool` (`docs/content/docs/welcome/install/local.md` at v2.15.0): the binary is built with the local Go version, and other tools in the same module could shift its dependencies |
| b. CI uses `golangci/golangci-lint-action` with the v2.15.0 binary; locally the Homebrew binary | Their recommended binary install | Two sources for one version; another action to pin |

**Recommended: a**, with golangci-lint as the only tool in `tools/go.mod`. A later tool gets its own module file if it would share dependencies. The PostToolUse hook keeps calling the local `golangci-lint fmt` (also v2.15.0).

### D13. CI workflow

`.github/workflows/ci.yml`, on `push` and `pull_request` to `master` (CON-006), `permissions: contents: read`, actions pinned by SHA (table above), `actions/setup-go` with `go-version-file: go.mod`:
- `lint`: `go tool -modfile=tools/go.mod golangci-lint run`.
- `test`: `go test -race ./...`.
- `spec`: `go run ./cmd/vulnfeed spec`, then `git diff --exit-code api/` (TEST-005).
- `openspec`: `npx --yes @fission-ai/openspec@2.1.1 validate --all --strict` on Node 24 via `actions/setup-node`. Optional; recommended, because CLAUDE.md requires that check before any PR. Node 24 satisfies `>=22.20.0` (UNVERIFIED that `node-version: 24` resolves to a release at least that new; checked when the workflow first runs).

A `Makefile` gives the same commands locally: `build` (to `bin/vulnfeed`, NFR-004), `test`, `lint`, `spec`, `check` (all of them).

### D14. Health response

**Recommended: 200 with `{"status":"ok"}`, schema `HealthStatus`**, rather than 204 with no body: SDK methods then return a typed value, and `/readyz` can reuse the shape later. The schema name follows the unique-name rule (ADR-003).

## Risks / Trade-offs

- [The `additionalProperties` finalize step (D4) runs after registration; a module registered later than the finalize step would escape it] → The builder owns the only registration path, and the test checks the generated files, not the code.
- [Huma caches the served spec on first request] → All document changes happen inside `New`, before `serve` builds its `http.Server`.
- [A Huma upgrade changes `DefaultSchemaNamer`, the registry panic text, or the downgrade output] → The committed spec diff (TEST-005) shows any change; the namer and duplicate-name behaviour have their own tests.
- [`go tool` builds golangci-lint with the local Go version (D12)] → The toolchain line pins Go 1.27.4 everywhere; if lint misbehaves, switch to option b.
- [The SDK repo's expectations (module path and image in D1, `Problem` in D2, tags in D3) diverge] → The owner updates `../vulnerability-feed-sdk`; this change never edits that repo.
- [cobra's own error messages for unknown commands may vary by version] → Tests assert exit codes and that the unknown name appears, not exact wording.

## Migration Plan

None: this is the first code in the repository. Rollback is reverting the change's commits.

Doc updates for the owner after this change (the change itself does not edit `docs/`):
- `06-ARCHITECTURE.md`: modules are wired from `cmd/vulnfeed` into `internal/api.New` (D11); the error schema is Huma's `ErrorModel` (D2); the module path `github.com/d-bryan/vulnfeed` (D1); `/docs` and `/schemas` are off; the `servers` entry; the `VULNFEED_` environment names and `--config` flag.
- `09-VALIDATION-PLAN.md`: TEST-005 and TEST-010 move to pass once CI runs them.
- `02-REQUIREMENTS.md` CON-001: only go-cpe declares `go 1.27`; the other two declare `go 1.25.0`.

## Open Questions

- **Q-002** (partial-success exit code) is touched but not answered: this change defines 0, 1 and 2 only, so the partial-success code must be another value. It is answered in `add-ingest-framework`.
- New, deferrable: the SDK repo alignment for the source modules' tags and operation IDs (`cve` vs `cves`, `getCve` vs `getCVE`). D3 sets the rule; each module's change confirms its names.
- D1, D2, D3, D6, D8, D11 and D13 were answered by the owner on 2026-11-24 (table at the top of Decisions).
