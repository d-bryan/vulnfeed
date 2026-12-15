# ADR-M005: The propagation matrix and the contract workflow

- Status: Accepted, amended by ADR-M008 and ADR-M009 (every check runs on every change, so the path table, `scripts/ci-paths.sh` and the `changes` job are gone, and so is the `breaking-api` label; the propagation matrix stands)
- Date: 2026-12-14
- Amended by: ADR-M008 (`contract.yml` and `branch-flow.yml` are gone: the path table has no contract column, the branch check and the gitleaks scan run in `repo-checks` on every change, so `.gitleaksignore` needs no row, and `ci-ok` is the one required check; a push to `master` runs every component; the docs column covers only the site's own inputs; the docs deploy daily, not on every merge)

## Context

The five components depend on each other in one direction (ADR-M001):

```mermaid
flowchart LR
  server["server/\n(API, spec, images)"]
  sdk["sdk/\n(5 generated SDKs)"]
  web["web/\n(React client, image)"]
  deploy["deploy/\n(charts, Tilt, stack compose)"]
  docs["docs/\n(Astro site)"]

  server -- "openapi-3.0.yaml, openapi.yaml" --> sdk
  server -- "serve/ingest image digests (integration stack)" --> sdk
  sdk -- "@d-bryan/vulnfeed-sdk-fetch + specVersion" --> web
  server -- "deploy/compose.yaml (drift check)" --> deploy
  server -- "images, Dockerfile, examples/check-sources.sh" --> deploy
  web -- "image, Dockerfile, nginx env contract" --> deploy
  sdk -- "examples/go/kb-superseded (smoke)" --> deploy
  server -- "spec, config.yaml, schemas, diagrams" --> docs
  sdk -- "derived spec, SDK metadata, Go module, TS packages" --> docs
  web -- "release tag, HEAD" --> docs
  deploy -- "release tag, HEAD" --> docs
```

An arrow reads "a change on the left can force a change on the right". Nothing points into `server/`, and nothing depends on `docs/`.

In one repository, a change and everything it forces can land in one pull request, but only if CI knows which checks a change can break and runs them. Running every check on every change wastes time; running only the changed component's checks misses the breakage downstream.

## Options

**A. Run everything on every pull request.** Simple and complete, slow for a docs typo.

**B. One workflow per component, each path-filtered.** Only affected workflows run, but a path-filtered workflow that does not run leaves its required check pending, and no single check can depend on jobs in other workflows.

**C. One entry workflow that decides what runs.** A `changes` job maps the changed files to the affected components with one table, then calls each component's workflow as a reusable workflow, and one `ci-ok` job depends on all of them.

## Decision

Option C.

- `.github/workflows/ci.yml` runs on every pull request and push. Its `changes` job runs `scripts/ci-paths.sh`, which holds the path table below. It then calls `branch-flow.yml` (always), and `server.yml`, `sdk.yml`, `web.yml`, `deploy.yml`, `docs.yml` and `contract.yml` when the table says so. `repo-checks` runs `scripts/toolchain-check.sh` and the root pin check. `ci-ok` depends on all of them with `if: always()` and fails if any of them failed or was cancelled; skipped jobs pass. Branch protection requires `ci-ok` and `branch-flow`.
- `contract.yml` makes a contract change fail fast, in order, each job needing the previous one:
  1. `spec-drift`: `go run ./cmd/vulnfeed spec` in `server/`, then `git diff --exit-code api/`.
  2. `breaking`: `make api-breaking` (oasdiff) against the merge base. A breaking change passes only with the `breaking-api` label on the pull request and a `!` in the commit type.
  3. `sdk-regen`: the in-tree spec intake, then `make generate-check docs-check` in `sdk/`.
  4. `sdk-build`: `make build test-unit test-contract` for each of the five SDK targets.
  5. `web`: `make typecheck test build` in `web/` against the workspace SDK.
  6. `docs`: `make sync-check erd-check build` in `docs/`.

### Which workflows a path triggers

| Paths | server | sdk | web | deploy | docs | contract |
|---|---|---|---|---|---|---|
| `server/**` | yes | | | | | |
| `server/api/**` | yes | yes | yes | | yes | yes |
| `server/Dockerfile`, `server/deploy/**` | yes | | yes | yes | | |
| `server/examples/check-sources.sh` | yes | | | yes | | |
| `server/docs/architecture/diagrams/**`, `server/schemas/**` | yes | | | | yes | |
| `sdk/**` | | yes | | | yes | yes |
| `sdk/typescript-fetch/**` | | yes | yes | | yes | yes |
| `sdk/go/**`, `sdk/examples/go/**` | | yes | | yes | yes | |
| `web/**` | | | yes | | | |
| `web/Dockerfile`, `web/nginx/**` | | | yes | yes | | |
| `deploy/**` | | | | yes | | |
| `docs/**` | | | | | yes | |
| `pnpm-lock.yaml`, `pnpm-workspace.yaml`, root `package.json` | | yes | yes | | yes | |
| `.release-please-manifest.json`, `release-please-config.json`, root `Tiltfile` | | | | yes | | |
| `.gitleaksignore` | yes | | | | | |
| `mise.toml`, `.github/**`, `scripts/**` | yes | yes | yes | yes | yes | yes |

The release-please rows exist because `deploy/scripts/version-check.sh` compares both chart versions with the manifest (ADR-M003); the root `Tiltfile` runs the local stack, and the server's `secret-scan` job reads `.gitleaksignore`. Any other path (root `README.md`, `CLAUDE.md`, `design/`, ...) runs only `branch-flow` and `repo-checks`.

### What a change forces (the propagation matrix)

"If you change the thing in the left column, the right columns must change in the same pull request, or the pull request must fail CI."

Changes in `server/`:

| Change | Server | SDK | Web | Deploy | Docs |
|---|---|---|---|---|---|
| Handler, DTO, route, query parameter or error shape | `go run ./cmd/vulnfeed spec` regenerates `api/`; `make api-breaking` passes or the break is intended | intake, `make generate`, `build`, `test-unit`, `test-contract`, `docs-check`; a new operation needs a scenario in all five targets | `make typecheck test build`; update screens using changed fields | none, unless ports, env or probes change | `make sync`, `make examples-check` for affected examples |
| Config keys or defaults | config tests | none | none | `charts/vulnfeed` configmap template, `values.yaml`, schema, unit tests | `make sync`, config pages |
| Listening port, health endpoints, run UID/GID, read-only root | compose files in `server/deploy/` | `test/compose.yaml` | nginx upstream and vite proxy defaults | probes, `securityContext`, Tilt port-forward, stack compose, `compose-drift` | deploy and run pages |
| Dockerfile targets or image names | Makefile image targets, release workflow | lock `images:`, `test/stack.sh` | none | Tiltfile, values, `scripts/bump-images.sh` | image pages |
| Data image layout or SQLite schema | `make schemas`, sqlc | fixtures if the snapshot format changes | none | `data.image` mount paths | `make sync`, then `make erd` |
| `examples/check-sources.sh` arguments or output | server tests | none | none | `scripts/smoke.sh` | none |
| Architecture diagrams | none | none | none | none | `make sync` |
| A server release | release pull request; images published | none | none | bump pull request: chart digests and `appVersion`, published compose files, Tilt default tag | `releases.json` after sync |

Changes in `sdk/`:

| Change | SDK | Web | Deploy | Docs |
|---|---|---|---|---|
| Generator version, templates, generator config | `generate-check`, `build`, all tests, `docs-check` | `typecheck test build` if `typescript-fetch` changed | `smoke.sh` if the Go SDK changed | `make sync`, `examples-check` |
| TS fetch package name, export paths, `specVersion.js` location | build | `src/sdk/versions.ts`, Vite chunk and inline rules | none | examples importing it |
| Go module path or package name | `replace` lines and imports in examples and tests | none | `smoke.sh` | imports in `docs/examples` |
| `specVersion` semantics | templates for go, python, java, typescript | footer text | none | SDK page rendering |
| An SDK release | `VERSION` and `CHANGELOG.md` via release-please | none | none | `releases.json` |

Changes in `web/`:

| Change | Web | Deploy | Docs |
|---|---|---|---|
| nginx template variables, port 8080, server names | `nginx-env-test.sh` | `charts/vulnfeed-client` templates, values, schema, tests; stack compose | client pages |
| Dockerfile or build context | `make build`, image build | Tiltfile client build | none |
| A web release | image published | bump pull request: chart digest and `appVersion`, published compose file | `releases.json` |

Changes in `deploy/` and shared tooling:

| Change | Affects |
|---|---|
| Chart values structure, chart names | docs install pages; `deploy/values/ci/*`; `scripts/bump-images.sh` |
| Any toolchain version | root `mise.toml`, component `mise.toml` files, `sdk/tools/versions.env`, Dockerfile base images |
| Root `pnpm-lock.yaml` | web, docs, docs examples, both TypeScript SDKs |

## Consequences

- A spec change cannot merge with stale SDKs, a client that no longer type-checks, or docs that no longer build.
- A docs-only change runs `changes`, `repo-checks`, `branch-flow`, `docs` and `ci-ok`; the other jobs show as skipped.
- The path table lives in one script with its own test. A new coupling means a new row here, in `scripts/ci-paths.sh`, and in its test.
- Releases follow the arrows: a server or web release opens a bump pull request in `deploy/`, whose merge leads to a charts release (ADR-M003). SDK releases need no bump, because the SDK is generated from the in-tree spec. The docs deploy on every merge to `master`.
