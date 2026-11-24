# Proposal

## Why

Phase 0 of `docs/architecture/08-IMPLEMENTATION-ROADMAP.md` gates all module work on a skeleton: one binary with `serve`, `ingest` and `spec`, a Huma app, and a CI spec diff with both spec files generated in CI. The spikes S1, S2 and S4 are finished and ADR-008 is accepted, so the skeleton is now the only thing left for the gate apart from local deployment. This change builds the parts that need no database, so every later change starts from a fixed contract, configuration and CLI.

## What Changes

- Create the Go module (`go.mod`, Go 1.27) and `tools/go.mod` for pinned tools (CON-001, CLAUDE.md pinning rule).
- Add `cmd/vulnfeed` with three subcommands (ADR-001):
  - `serve`: starts the Huma API on the configured listen address, default `127.0.0.1:8080` (ADR-008, NFR-005).
  - `spec [--out dir]`: writes `api/openapi.yaml` (3.1) and `api/openapi-3.0.yaml` (3.0.3) with no database (FR-012, ADR-004).
  - `ingest <source>`: registered and argument-checked only. With no source modules yet, every source is rejected with a usage error. Real ingest arrives with `add-ingest-framework` and the source modules.
- Add `internal/config`: defaults, an optional YAML config file and environment-variable overrides, validated at startup. The only setting this change uses is `server.listen` (ADR-008).
- Add `internal/api`: the Huma configuration every later module registers into:
  - `CreateHooks = nil`, an explicit `OperationID` and `Tags` on every operation, semver `info.version` (ADR-004, CLAUDE.md).
  - Every object schema says `additionalProperties: true` (spike S2 decision D1); arrays stay nullable (S2 D2).
  - The generic `Page[T]` response type (ADR-005 shape; the cursor mechanism itself is `add-cursor-pagination`).
  - RFC 9457 problem+json errors.
- Add `GET /healthz` (`health`, tag `meta`), the liveness half of FR-013.
- Add JSON structured logging (NFR-007) and process exit codes for success and failure. The partial-success code stays open (Q-002).
- Add a module-boundary test that `internal/source/*` packages never import each other (TEST-010), with depguard rules and goimports `local-prefixes` filled in `.golangci.yml`.
- Add a `Makefile` (`make build` gives one binary, NFR-004) and a GitHub Actions workflow on `master`: lint, test, and the spec diff (TEST-005).
- Commit the generated `api/openapi.yaml` and `api/openapi-3.0.yaml`.

New behaviour, not yet in `docs/architecture/` (each is a design decision for the owner; see `design.md`):

- `serve` logs a warning at startup when the listen address is not a loopback address (recommended in ADR-008's consequences).
- The environment-variable names and the `--config` flag.
- The `/healthz` response body.
- The name of the error schema (Huma's `ErrorModel` or the SDK repo's `Problem`).
- A `servers` entry in the spec.
- Huma's `/docs` and `/schemas` routes switched off.

## Capabilities

### New Capabilities

- `service-cli`: the `vulnfeed` binary, its `serve`, `ingest` and `spec` subcommands, their arguments, logging and exit codes.
- `service-config`: how settings are resolved (defaults, config file, environment), validated, and which settings exist; starts with `server.listen`.
- `api-contract`: the OpenAPI contract's generation and conventions: the two spec files, their equality with what `serve` serves, operation IDs and tags, schema conventions (`additionalProperties`, nullable arrays, `Page[T]`, error schema), `info.version`, and the CI spec diff.
- `service-health`: the liveness endpoint `/healthz`. Readiness (`/readyz`, the rest of FR-013) joins this capability in a later change.

### Modified Capabilities

None. No specs exist yet.

## Impact

- **Design IDs implemented or touched:** FR-012, FR-013 (liveness only), NFR-001 (TEST-005), NFR-002 (spec shape only; SDK compile is `add-contract-checks`), NFR-004 (`make build`; compose is `add-local-deployment`), NFR-005 (listen default), NFR-007, CON-001, CON-006, ADR-001, ADR-003 (DTO naming), ADR-004, ADR-005 (`Page[T]` shape only), ADR-008, TEST-005, TEST-010. TEST-018 is partly covered: a unit test checks the default bind; the end-to-end remote test needs compose.
- **Roadmap:** phase 0, "Skeleton and spikes". It moves the gate toward "Huma app with `serve`, `ingest`, `spec`; CI spec diff; both spec files generated in CI". The gate's compose item is `add-local-deployment`.
- **OpenAPI output:** yes. This change creates the first `api/openapi.yaml` and `api/openapi-3.0.yaml`, containing only `GET /healthz` and the shared schemas. Nothing has been published yet, so nothing breaks. The starting `info.version` is a design decision.
- **Code:** new `go.mod`, `tools/go.mod`, `cmd/vulnfeed/`, `internal/api/`, `internal/config/`, `api/`, `Makefile`, `.github/workflows/`; `.golangci.yml` gains depguard and `local-prefixes`.
- **Dependencies:** Huma v2.41.0 (CON-001); cobra v1.10.2 and viper v1.21.0, the versions all three pinned upstreams already require; golangci-lint through `tools/go.mod`. No upstream vulsio module is imported yet.

### Out of scope

- PostgreSQL, compose, database roles, schema creation, the upstream globals and `/readyz`: `add-local-deployment`.
- Real ingest, advisory locks, skip-and-flag, the status schema and `/v1/sources`: `add-ingest-framework`.
- The cursor and cache behind `Page[T]` (ADR-005, whose mechanism still needs sign-off): `add-cursor-pagination`.
- Breaking-change diff, SDK compile and additive-field checks (TEST-006, TEST-007, TEST-020): `add-contract-checks`.
- Any source module or `/v1` data endpoint.
- Authentication (OOS-002) and SDK generation (OOS-004).
