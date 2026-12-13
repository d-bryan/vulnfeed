# Design

## Context

M1 is archived: `spec/derived/openapi-3.0.yaml` holds `vulnfeed` v0.1.0's 3.0 file with its header, and `make spec` and `make spec-check` keep it honest. `mise.toml` pins the local toolchains; `tools/versions.env` the same versions for CI. Motivation: `proposal.md`. Requirements: `specs/sdk-generation/spec.md`, `specs/sdk-build-gates/spec.md`. Durable design: SPEC-002 sections 4.1 to 4.7 (targets, config shape, invocation, settings, the typed error helper in 4.6a, ignore files), SPEC-003 section 4.1 (gates); `docs/m0-findings.md` (what each generator does).

Facts from M0 and this change's probe of the generator output:

- All five targets generate and build from the 3.0 file. Java needs `hideGenerationTimestamp: true` to be deterministic; the Go module path needs the `--git-*` CLI flags.
- `typescript-fetch`, `go`, `java` and `python` write `docs/*.md`; `typescript-angular` writes no Markdown docs. "Generated API documentation" is therefore conditional, with Angular named in `README.md` (revised in this change).
- Error plumbing the helpers build on: fetch `ResponseError.response`; Angular `HttpErrorResponse` with `error` holding parsed JSON or text; Go `GenericOpenAPIError` with `Body()` and `Model()`; Java `ApiException` with `getCode()` and `getResponseBody()`, and the SDK's `JSON.getMapper()`; Python `ApiException` with `status`, `body`, `data` and `ErrorModel.from_json`.
- The Angular package has one ng-packagr entry point, `index.ts`, which a supporting file cannot extend without a template override.

## Goals / Non-Goals

**Goals:**
- `make generate` and `make build`, each for all targets or one with `LANG=`, deterministic and drift-checked.
- The typed error helper in all five SDKs, proven by a small test per SDK.
- The first slice of SPEC-003's test layout (`tests/<target>/`), so M3 adds contract tests to an existing harness.

**Non-Goals:**
- The operation filter, `enumUnknownDefaultCase`, the user agent and the spec version file (`add-sdk-customization`, M4). Until then the SDKs include `health` and `ready`.
- Contract tests and the mock server (M3).

## Decisions

### D1. Layered config rendered by `sdktool render-config`

`config/common.yaml`, `config/sdk-common.yaml` and `config/sdk-<target>.yaml` (SPEC-002 4.2) are merged in that order: maps merge key by key, later files win, lists replace. The placeholder `${VERSION}` is replaced with the content of `VERSION`. `sdktool render-config <target>` writes:

- `build/config/<target>.yaml`, the `-c` file: `additionalProperties`, plus `templateDir` and `files` when set;
- `build/config/<target>.args`, one generator CLI argument per line: `--global-property k=v,k=v`, `--openapi-normalizer k=v,k=v`, `--enum-name-mappings`, and `--git-host`, `--git-user-id`, `--git-repo-id` from the `git` key.

Output is sorted and reproducible; an unknown target or a config file that is not valid YAML fails naming the file. `excludeOperations` is accepted but not acted on until M4.

### D2. `make generate`

For each target (all five, or `LANG`): `render-config`; delete everything under `sdks/<target>/` except `.openapi-generator-ignore`; run the pinned generator image:

```
$(ENGINE) run --rm $(USER_FLAG) -v $(CURDIR):/local -w /local $(GENERATOR) generate \
  -i /local/spec/derived/openapi-3.0.yaml -g <generator> -o /local/sdks/<target> \
  -c /local/build/config/<target>.yaml $$(cat build/config/<target>.args)
```

`USER_FLAG` is `--user $(id -u):$(id -g)` for Docker (so CI files are not owned by root) and empty for Podman. A failed run prints `generate: <target> failed` and exits non-zero. An unknown `LANG` lists the valid targets. `GENERATOR` is `OPENAPI_GENERATOR_IMAGE@OPENAPI_GENERATOR_DIGEST` from `tools/versions.env`.

`make generate-check` runs `make generate` then `sdktool drift sdks` ("SDK drift is checked", "Reproducible SDKs").

### D3. Ignore files

`sdks/<target>/.openapi-generator-ignore` lists `git_push.sh`, `.travis.yml`, `.gitlab-ci.yml`, `.github/**` and, per target, the generator's own test folders (`test/**` for Python, `src/test/**` for Java, `test/**` for Go) and build-tool CI leftovers found when generating (for example Java's `gradle*`, `build.gradle`, `build.sbt`, `settings.gradle` and `.github/workflows/maven.yml`, as the `native` library writes Gradle and SBT files next to Maven). `apiTests: false` and `modelTests: false` stay set; the ignore entries guard against stubs the global properties miss. The list per target is settled when the first generation runs and is checked by a repository test that no CI file, `git_push.sh` or test stub exists under `sdks/`.

### D4. Typed error helper (SPEC-002 4.6a)

User defined templates in `templates/<target>/`, wired through each target config's `files`:

| Target | Destination | API |
|---|---|---|
| `typescript-fetch` | `src/problem.ts` (built to `dist/problem.js`) | `async function toProblem(e: unknown): Promise<Problem>` where `Problem = { status: number; error?: ErrorModel }`; non-`ResponseError` values are rethrown |
| `typescript-angular` | `problem/index.ts` and `problem/ng-package.json`, an ng-packagr secondary entry point `@d-bryan/vulnfeed-sdk-angular/problem` | `function toProblem(e: HttpErrorResponse): Problem` |
| `go` | `problem.go` | `func AsProblem(err error, resp *http.Response) (status int, model *ErrorModel)` |
| `java` | `src/main/java/io/github/dbryan/vulnfeed/Problems.java` | `static int status(ApiException e)`, `static Optional<ErrorModel> errorModel(ApiException e)` |
| `python` | `vulnfeed_sdk/problem.py` | `def to_problem(e: ApiException) -> tuple[int, Optional[ErrorModel]]` |

Each decodes the body as `ErrorModel` only when it parses as a JSON object, and returns no model (never raises) for anything else ("Body that is not a problem"). The status always comes from the HTTP response, never from the body. Template file names do not match any default template name.

### D5. Build gates and `make build`

`make build` runs the SPEC-003 4.1 gate per target (all, or `LANG`), printing `build: <target> failed` on failure:

| Target | Gate |
|---|---|
| `typescript-fetch` | `npm install`, `npx tsc --noEmit`, `npm run build` in `sdks/typescript-fetch` |
| `typescript-angular` | `npm install`, `npm run build` |
| `go` | `go vet ./...`, `go build ./...` (no tidy check: the generated `go.mod` and `go.sum` carry stale entries the generator writes, and tidying would change generated files) |
| `java` | `mvn -B -q install -DskipTests` (install, so `tests/java` can depend on it) |
| `python` | a venv in `build/venv-python`, `pip install sdks/python mypy types-python-dateutil`, `mypy sdks/python/vulnfeed_sdk`, `python -c "import vulnfeed_sdk"` |

Locally, commands run through `mise exec --` when `mise` is on `PATH`; CI sets toolchains up from `tools/versions.env`. Build output stays git-ignored (`node_modules/`, `dist/`, `target/`, `build/`, `*.egg-info/`).

### D6. Helper tests: the first slice of `tests/<target>/`

Each SDK gets one small test file under `tests/<target>/` (layout of SPEC-003 4.2) that starts a local HTTP server answering `GET /v1/cves/{cveId}` with `404` (problem body), `418` (problem body, undeclared) and `502` (plain text), calls `getCve` through the SDK, and asserts the helper's status and model for each:

| Target | Framework | Local server |
|---|---|---|
| `typescript-fetch` | Vitest | `node:http` |
| `typescript-angular` | Vitest, `TestBed`, zoneless, `provideHttpClient(withFetch())`, dedupe config (`docs/m0-findings.md` 8a) | `node:http` |
| `go` | `go test` | `net/http/httptest` |
| `java` | JUnit 5 with Maven | `com.sun.net.httpserver.HttpServer` |
| `python` | pytest | `http.server` in a thread |

`make test-unit` (all, or `LANG`) runs them. Each test carries the marker `op: getCve` (SPEC-003 4.2) so M3's coverage check sees it.

### D7. Checks and CI

`CHECK_TARGETS := openspec-check sdktool-check spec-check generate-check build test-unit`. CI adds job `generate` (`make generate-check`) and job `build`, a matrix over the five targets calling `make build test-unit LANG=${{ matrix.target }}`. The build job installs its toolchains from `mise.toml` with `jdx/mise-action` (pinned by SHA, mise itself pinned by `MISE_VERSION`), because `actions/setup-java` cannot take mise's Temurin version string and four setup actions would duplicate `mise.toml`; the earlier jobs keep their setup actions (D2 of `add-ci-foundation`). The CI parity test ignores `NAME=value` arguments when it reads `make` calls, so a matrix job counts as its targets. `tools/versions.env` gains `OPENAPI_GENERATOR_IMAGE` and `OPENAPI_GENERATOR_DIGEST` (SPEC-005 4.1 values).

## Risks / Trade-offs

- [The Angular helper lives in a secondary entry point, so callers import from `@d-bryan/vulnfeed-sdk-angular/problem`, not the package root] → documented in `README.md`; the alternative, a template override of `index.ts`, is the last resort of ADR-0007.
- [Generated `docs/` and `README.md` files are large and churn on every generator upgrade] → committed generated output is ADR-0005's choice; drift checks keep them honest.
- [The build job installs four toolchains per matrix entry] → simple and pinned; caches keyed on lockless installs are left out until build times matter.
- [Docker's `--user` and Podman's rootless mapping differ] → `USER_FLAG` only for Docker; both verified by running `make generate` locally (Podman) and by the CI job (Docker).

## Migration Plan

None. The first `make generate` creates `sdks/`.
