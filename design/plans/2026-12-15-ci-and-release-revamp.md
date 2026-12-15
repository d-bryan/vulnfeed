# CI and release revamp Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace release-please and the per-component releases with one version, one `vX.Y.Z` tag and GoReleaser, run every check and real integration tests on every pull request, and build the docs site last.

**Architecture:** A test-only generator in `server/` writes an invented dataset through the real load code; the SDK suites and a new web suite run against a server built from the checkout. One `ci.yml` holds every check and calls `docs.yml` last. A root `VERSION` file drives every version, and a `v*` tag starts `release.yml`: CI, images, GoReleaser, charts, docs.

**Tech Stack:** GitHub Actions, GNU make 3.81, bash, Go 1.27.5, GoReleaser 2.20.6 (free), Docker Buildx, Helm, vitest, Node 24.

**Spec:** `design/specs/2026-12-15-ci-and-release-revamp-design.md`. Section numbers below refer to it.

## Global Constraints

- Task ID in every commit subject: `<type>(<scope>): <subject> (MONO-08)`. Generated files go in their own commit.
- Agents never push, tag, open pull requests or run `make release`. Scripts that push are tested with a stub `git` that records `push` and runs everything else.
- Pin everything: actions by 40-hex SHA (reuse the SHAs already in `.github/workflows/`), images by `@sha256:`, tools at exact versions, runner `ubuntu-24.04`, never `latest`.
- One exception (section 6): `ghcr.io/d-bryan/vulnfeed`, `vulnfeed-ingest` and `vulnfeed-client` may be named by tag, only at the current `VERSION`.
- No personal access token and no secret in CI. Workflow token `contents: read`, widened per job only.
- Every command works with rootless Podman and with Docker (`ENGINE`, `PODMAN`, `COMPOSE` variables as today). Makefiles work with GNU make 3.81.
- No ellipses in prose, ASCII only, `master` never `main`, shell scripts pass shellcheck and `shfmt -d`.
- Generated files are never hand-edited. ADRs, `docs/history/`, `server/docs/archive/` and old plans keep their text; only an ADR's status line changes.
- The first version is `0.4.0`.
- New third-party tools: `goreleaser` 2.20.6 (approved in the spec) and PyPA `build` (Task 7, needed for the Python sdist in section 8). Nothing else.

## Review Focus

1. Dataset files the container user (uid 65532) cannot read: the stack must start on Linux Docker, where the host user differs. Pinned in Task 1.
2. `make version` run twice, or with `v0.5.0`, `0.5` or a lower version: no duplicate changelog section; bad input changes no file. Pinned in Task 9.
3. `make sync` with a deleted, untracked or wrongly-cased file: it reads what is on disk, and a link whose case differs from the real path still fails on macOS. Pinned in Task 5.
4. `make release` while `ci-ok` is missing, running or failed, or when `origin/master` has moved: it refuses and pushes nothing. Pinned in Task 10.
5. A chart released without one of its digests: packaging fails instead of shipping a tag reference. Pinned in Task 7.

## Branches and pull requests

| Pull request | Branch | Tasks | Leaves `master` |
|---|---|---|---|
| 1 Integration tests | `feature/ci-release-revamp` (this branch, with the spec and plan) | 1 to 4 | today's CI plus two integration jobs |
| 2 CI | `feature/ci-one-workflow` | 5, 6 | one `ci.yml`; releases still work the old way |
| 3 Version and release | `feature/one-version-release` | 7 to 13 | the new release path, release-please gone |

Each branch starts from `master` after the owner has merged the one before. At each boundary, stop and report: the owner pushes and opens the pull request.

## File map

| File | Responsibility |
|---|---|
| `server/internal/source/{cve,cpe,oval}/{cve,cpe,oval}test/dataset.go`, `server/internal/source/msrc/msrctest/dataset.go` | each module's invented records |
| `server/cmd/synthdata/main.go` | writes the dataset directories |
| `sdk/test/stack.sh`, `sdk/test/compose.yaml` | SDK stack (existing, simplified) |
| `web/test/stack.sh`, `web/test/compose.yaml` | nginx client in front of the server |
| `web/integration/*.test.tsx`, `web/vitest.integration.config.ts` | web suite |
| `.github/workflows/{ci,release,docs,data-demo}.yml` | the only workflows |
| `VERSION`, `CHANGELOG.md` | the version and its history |
| `scripts/version-files.sh` | the one list of files that carry the version (sourced) |
| `scripts/set-version.sh`, `scripts/version-check.sh` | write it, check it |
| `scripts/changelog-section.sh` | prints one version's section |
| `scripts/stage-charts.sh`, `scripts/package.sh`, `.goreleaser.yaml` | packaging |
| `scripts/release.sh` | what `make release` runs |

---

## Pull request 1: integration tests

### Task 1: The synthetic dataset

**Files:**
- Create: `server/internal/source/cve/cvetest/dataset.go`, `server/internal/source/cpe/cpetest/dataset.go`, `server/internal/source/oval/ovaltest/dataset.go`, `server/internal/source/msrc/msrctest/dataset.go`, `server/cmd/synthdata/main.go`
- Modify: `server/internal/source/msrc/msrctest/upstream.go`, `server/CLAUDE.md`
- Test: `server/cmd/synthdata/main_test.go`

**Interfaces:**
- Consumes: `cve.WithFetchSteps`, `cpe.WithFetchSteps`, `oval.WithFetchSteps`, `msrc.WithBaseURLs`, `ingest.Run(ctx, src, items, ingest.Options)`, `config.Load(path)`.
- Produces: `cvetest.Steps() map[string]cve.FetchStep`, `cpetest.Steps() map[string]cpe.FetchStep`, `ovaltest.Steps() map[string]oval.FetchStep`, `msrctest.Start() *Upstream`, `(*Upstream).PublishDataset(ref string) error`; the command `go run ./cmd/synthdata --config FILE --out DIR`, which writes `DIR/full` and `DIR/partial`.

The records (all invented; every later task uses these values):

| What | Value |
|---|---|
| CVEs in `nvd` | `CVE-2099-1001` to `CVE-2099-1004`, each naming `cpe:/a:examplecorp:widget_server` |
| Also in `paloalto` | `CVE-2099-1001`, advisory `EXAMPLE-SA-2099-0001` |
| CPE dictionary (`nvd`) | `Example Corp Widget Server 1.0` is `cpe:/a:examplecorp:widget_server:1.0`; decoys `Example Corp Widget Client 1.0` and `Sample Vendor Gadget 2.0` |
| OVAL | debian 12, package `widget-utils`, definitions `oval:org.debian:def:9001` to `:9003`; one more for package `gadget-utils` (`:9004`) |
| MSRC | `CVE-2099-2001`, product `Example OS 1 for x64-based Systems`, article `9000001` |
| KBs | `9000001` superseded by `9000002`, which is superseded by `9000003` |

- [ ] **Step 1: Write the failing test** in `main_test.go`. It writes a config file with the same switches as `sdk/test/fixtures/vulnfeed-config.yaml` and `msrc.ref: main`, then calls `run(ctx, configPath, outDir, slog.New(slog.DiscardHandler)) error`:

```go
func TestDatasetLoadsEveryEnabledItem(t *testing.T)
// status.Files{Dir: out+"/full/status"}.List() has a success and no error for exactly:
// cve/nvd, cve/paloalto, cpe/nvd, oval debian 12, msrc.
// out/partial holds the same files except oval/ and status/oval.json.

func TestDatasetIsReadableByOtherUsers(t *testing.T)
// every directory under out has mode&0o005 == 0o005, every file mode&0o004 != 0.

func TestDatasetRefusesAnExistingDirectory(t *testing.T)
// with out/full already present, run returns an error naming it and changes nothing.

func TestDatasetReportsAFailedItem(t *testing.T)
// with msrc.ref set to a ref the fake does not publish, run returns an error that contains "msrc".
```

- [ ] **Step 2:** Run `go -C server test ./cmd/synthdata/`. Expected: FAIL, the package does not build.
- [ ] **Step 3: Refactor `msrctest`.** `Start()` holds the body of `New`; `New(t)` calls it and registers `t.Cleanup(u.Close)`. `PublishDataset(ref)` gzips the two JSON documents and points `ref` at a fixed 40-hex SHA. Existing signatures do not change.
- [ ] **Step 4: Write the three `Steps()` functions.** Build values of the upstream models (`fxNvd`, `fxPaloalto` and `currentCPEs` in the modules' tests show the shapes). OVAL returns one `fetchutil.FetchResult` with an XML body modelled on `internal/source/oval/testdata/feeds/debian/oval-definitions-bookworm.xml`, with invented content.
- [ ] **Step 5: Write `run` and `main`.** `run` loads the config, builds the four sources with the options above, checks that each `ingest.Result` has `Failed`, `Busy` and `Stopped` equal to 0, and builds `partial` by running every source but `oval`. Upstream types stay inside the source packages, so `internal/archtest` passes unchanged.
- [ ] **Step 6:** Run `go -C server test -race ./cmd/... ./internal/source/msrc/... ./internal/archtest/` and `make -C server lint`. Expected: PASS.
- [ ] **Step 7:** Check that the tool is in no image: `grep -n 'go build' server/Dockerfile` still names only `./cmd/vulnfeed`. Add one line on `cmd/synthdata` to `server/CLAUDE.md`.
- [ ] **Step 8: Commit** `test(server): generate an invented dataset through the real load code (MONO-08)`.

### Task 2: The SDK suites run on it

**Files:**
- Modify: `sdk/test/stack.sh`, `sdk/test/compose.yaml`, `sdk/test/fixtures/expected.yaml`, `sdk/test/fixtures/vulnfeed-config.yaml`, `sdk/Makefile`, `sdk/.gitignore`, `sdk/tools/sdktool/main.go`, `sdk/tools/sdktool/repocheck/{stack,integration,gitignore}_test.go`, `sdk/docs/requirements/integration-testing.md`, `sdk/docs/adr/README.md`, status line of `sdk/docs/adr/0017-*.md`, and the current docs that describe the snapshot: `sdk/CLAUDE.md`, `sdk/README.md`, `sdk/DEPENDENCIES.md`, `sdk/docs/PROJECT_STRUCTURE.md`, `sdk/docs/specs/SPEC-003-testing.md`, `sdk/tests/README.md`
- Create: `sdk/docs/adr/0028-one-version-and-synthetic-integration-data.md`
- Delete: `sdk/tools/sdktool/internal/fixtures/`, `sdk/tools/sdktool/internal/snapshot/`

**Interfaces:**
- Consumes: `synthdata --config FILE --out DIR` and the record table (Task 1).
- Produces: `make -C sdk test-integration [LANG=<target>]` with `SERVER_IMAGE` (default `localhost/vulnfeed:local`), `make -C sdk server-image`, `make -C sdk dataset` (writes `sdk/build/dataset/{full,partial}`).

- [ ] **Step 1: Rewrite the requirement first.** In `integration-testing.md`, remove every requirement about the snapshot, exports, published images and identities. Add "Dataset is generated" (each run builds it from this checkout), "Server is built from this checkout" and "Integration suite runs in CI, not in `make check`". Keep the port, readiness, stop, shared expected values and every-scenario requirements.
- [ ] **Step 2: Change the repocheck tests.** `TestComposeMountsTheDataDirectoriesReadOnly` expects `../build/dataset/full` and `../build/dataset/partial`; `TestStackStartsTheLocalServeImage` replaces the pinned-image and from-source tests; `TestIntegrationSuiteStaysOutOfCheck` asserts only `CHECK_TARGETS`; delete `TestOldSnapshotDumpsStayIgnored`.
- [ ] **Step 3:** Run `make -C sdk sdktool-check`. Expected: FAIL in `stack_test.go`.
- [ ] **Step 4: Implement.** `dataset` removes `build/dataset`, then runs `go -C $(SERVER_DIR) run ./cmd/synthdata --config $(CURDIR)/test/fixtures/vulnfeed-config.yaml --out $(CURDIR)/build/dataset`. `server-image` builds only target `serve`. `test-integration` depends on `check-lang server-image dataset`. `stack.sh` always runs `SERVER_IMAGE`. Remove `FROM_SOURCE`, `fixtures`, `snapshot-check`, `server-images`, `SERVER_INGEST_IMAGE`, and the `fixtures`, `snapshot-check` and `lock image` subcommands.
- [ ] **Step 5: Rewrite `expected.yaml`** with the same keys, without `snapshot:`, from Task 1's table. Also: `cve.unknown: CVE-2099-9999`, `cpe.known: cpe:/a:examplecorp:widget_server`, `cpe.title: Example Corp Widget Server 1.0`, `cpe.firstMatch: cpe:/a:examplecorp:widget_server:1.0`, `oval.unconfiguredRelease: "11"`, `kb.supersededBy: ["9000002", "9000003"]`, `kb.current: "9000003"`. Set `msrc.ref: main` in `vulnfeed-config.yaml`.
- [ ] **Step 6:** Run `make -C sdk build test-integration`. Expected: five lines `test-integration: <target>`, and no container left. If a scenario fails because a record is wrong, fix Task 1's record, not the suite.
- [ ] **Step 7: Prove that it catches a break.** Temporarily change one definition ID in `ovaltest` and run `make -C sdk test-integration LANG=go`. Expected: FAIL in the package scenario. Revert.
- [ ] **Step 8: Write ADR-0028** (supersedes 0017 now, and 0027 when pull request 3 lands; say so). Set 0017's status to superseded.
- [ ] **Step 9:** Run `make -C sdk sdktool-check scenarios-check`. Expected: PASS. **Commit** `test(sdk): run the integration suites on generated data (MONO-08)`.

### Task 3: The web suite

**Files:**
- Create: `web/test/compose.yaml`, `web/test/stack.sh`, `web/vitest.integration.config.ts`, `web/integration/{setup,stack}.tsx`, `web/integration/pages.test.tsx`, `web/integration/nginx.test.ts`
- Modify: `web/Makefile`, `web/vite.config.ts` (exclude `integration/**` from the unit run), `web/tsconfig.app.json` (include `integration`), `web/tsconfig.node.json` (include the new config), `web/CLAUDE.md`

**Interfaces:**
- Consumes: `make -C sdk server-image dataset`, `createApis(new Configuration({ basePath }))` from `web/src/sdk/client.ts`, `paths` from `web/src/paths.ts`.
- Produces: `make -C web test-integration` (variables `PODMAN`, `VULNFEED_CLIENT_TEST_PORT`, default 18090), image `localhost/vulnfeed-client:local`, `web/test/stack.sh <command>` which exports `VULNFEED_CLIENT_URL`.

- [ ] **Step 1: Write the stack.** Compose project `vulnfeed-web-test`: service `vulnfeed` (image `localhost/vulnfeed:local`, the settings and hardening of `sdk/test/compose.yaml`, data from `../../sdk/build/dataset/full`, no published port) and service `client` (published on `127.0.0.1` only). `stack.sh` follows `sdk/test/stack.sh`: refuse a port in use, wait up to 120 s for `GET /v1/sources` to return 200 through the client, print logs on failure, always stop.
- [ ] **Step 2: Write the tests.** `renderAt(route: string)` in `integration/stack.tsx` renders `<App />` with the providers of `src/test/render.tsx` and real APIs whose `basePath` is `VULNFEED_CLIENT_URL`. `pages.test.tsx` has one test per row, using `findByText` with a 10 s timeout:

| Route | Visible |
|---|---|
| `paths.sources()` | `paloalto` |
| `paths.cve('CVE-2099-1001')` | `EXAMPLE-SA-2099-0001` |
| `paths.cveBatch(['CVE-2099-1001', 'CVE-2099-9999'])` | `CVE-2099-1001` found, `CVE-2099-9999` reported missing |
| `paths.cveBrowse('cpe:/a:examplecorp:widget_server')` | `CVE-2099-1004` |
| `paths.cveAdvisories('paloalto')` | `EXAMPLE-SA-2099-0001` |
| `paths.cpeSearch('Example Corp Widget Server 1.0')` | `cpe:/a:examplecorp:widget_server:1.0` |
| `paths.oval({ family: 'debian', release: '12', tab: 'package', name: 'widget-utils' })` | `oval:org.debian:def:9001` |
| `paths.msrcVuln('CVE-2099-2001')` | `Example OS 1 for x64-based Systems` |
| `paths.kb('9000001')` | `9000003` |
| `paths.cve('CVE-2099-9999')` | the page's existing "not found" message |

Where a page shows a value in another form, assert what it shows and keep the record. `nginx.test.ts`: `/` returns 200 with `<div id="root">`; every `/assets/` URL in that HTML returns 200 with `immutable` in `cache-control`; `/cves/CVE-2099-1001` returns the same HTML; `/v1/sources` returns `application/json`.

- [ ] **Step 3:** Run `pnpm --dir web exec vitest run --config vitest.integration.config.ts` with no stack. Expected: FAIL with a message that names `VULNFEED_CLIENT_URL`.
- [ ] **Step 4: Add the make target.** `test-integration` builds the server image and dataset through `$(MAKE) -C ../sdk ENGINE=$(PODMAN) server-image dataset`, builds the client image from the repository root, then runs the suite through `test/stack.sh`.
- [ ] **Step 5:** Run `make -C web test-integration`. Expected: PASS, and no container with the project name left.
- [ ] **Step 6: Prove that it catches a break.** Temporarily change `location /v1/` to `/v2/` in `web/nginx/vulnfeed-client.conf.template` and rerun. Expected: FAIL. Revert.
- [ ] **Step 7:** Run `make -C web check`. Expected: PASS, with the integration files type checked but not run. **Commit** `test(web): test every screen through nginx against a real server (MONO-08)`.

### Task 4: Both suites in today's CI

**Files:** Modify `.github/workflows/ci.yml`, `sdk/docs/requirements/ci-pipeline.md`, `CONTRIBUTING.md`.

- [ ] **Step 1: Add two jobs to `ci.yml`**, both `needs: changes`, 20 minute timeout, and both in `ci-ok`'s `needs`:
  - `integration-sdk`, when `server` or `sdk` is true: the checkout, mise and Maven cache steps of `sdk.yml`'s `sdks` job, setup-go with `server/go.mod`, then `make -C sdk build test-integration ENGINE=docker`.
  - `integration-web`, when `server`, `sdk` or `web` is true: the setup steps of `web.yml`'s `check` job plus setup-go, then `make -C web test-integration PODMAN=docker`.
- [ ] **Step 2:** Run the repository's actionlint step (`mise exec -C docs -- actionlint` over `.github/workflows/*.yml`), `scripts/pin-check.sh` and `make -C sdk workflow-check`. Expected: no findings.
- [ ] **Step 3: Commit** `ci(monorepo): run the SDK and web integration suites (MONO-08)`.
- [ ] **Step 4: Stop for the owner** to open pull request 1. Once it has run, record both jobs' times in its description. If `integration-sdk` takes more than 8 minutes, split it into a matrix by language in Task 6.

---

## Pull request 2: one CI

### Task 5: `make sync` reads the checkout

**Files:**
- Modify: `docs/Makefile`, `docs/scripts/sync-docs.mjs`, `docs/scripts/sync-manifest.json` (drop `ref`), `docs/scripts/lib/{git,master-links}.mjs`, `docs/CLAUDE.md`
- Test: `docs/scripts/test/{git,sync,master-links}.test.mjs`, create `docs/scripts/test/makefile.test.mjs`

**Interfaces:**
- Produces, in `lib/git.mjs`: `listTree(repoDir, dir)`, `listFiles(repoDir, dir)`, `readFile(repoDir, path)`, `missingPaths(repoDir, paths)`, all without a commit argument; `resolveCommit` and `tagsMergedInto` stay. `linkProblems(repoRoot, pages)`.

- [ ] **Step 1: Write the failing tests**

```js
test('sync copies an uncommitted edit of server/deploy/config.yaml');
test('listTree includes an untracked file, and leaves out a deleted one and an ignored one');
test('missingPaths reports Server/README.md when only server/README.md exists');
test('missingPaths accepts a directory that holds a file');
test('make sync without node_modules/yaml exits non-zero and prints the pnpm install command');
```

The last one copies `docs/Makefile` into an empty directory, runs `make sync` there, and expects `pnpm install --frozen-lockfile --filter vulnfeed-docs...` and no `ERR_MODULE_NOT_FOUND` in stderr.

- [ ] **Step 2:** Run `make -C docs test`. Expected: those five FAIL.
- [ ] **Step 3: Implement.** List with `git ls-files -z --cached --others --exclude-standard -- <dir>`, dropping paths that are not on disk; read with `fs`. `missingPaths` compares with that list, so case matters on macOS too. Remove `--ref`. `provenance.json` keeps `HEAD`'s SHA. In the Makefile, `sync` depends on a `deps` target that tests for `node_modules/yaml`.
- [ ] **Step 4:** Run `make -C docs test lint build test-site`. Expected: PASS.
- [ ] **Step 5: Check by hand.** Append a comment line to `server/deploy/config.yaml`, run `make -C docs sync`, confirm it is in `docs/src/data/config.yaml`, then remove it.
- [ ] **Step 6: Commit** `fix(docs): sync from the checkout, not from the last commit (MONO-08)`.

### Task 6: One `ci.yml`, docs last

**Files:**
- Modify: `.github/workflows/{ci,docs}.yml`, `deploy/scripts/{parity-check,pin-check}.sh`, `deploy/Makefile`, `web/Makefile`, `sdk/Makefile`, `sdk/tools/sdktool/internal/workflowlint/`, `sdk/tools/sdktool/repocheck/{repo,ci_parity_test,workflow_shape_test,ci_integration_test}.go`, `deploy/scripts/tests/{parity,pin}-check.test.sh`, `.claude/hooks/test/run.sh`, `.claude/rules/build-ci.md`, `.github/act/`, `.github/pull_request_template.md`, `CONTRIBUTING.md`, `CLAUDE.md`, `sdk/docs/requirements/ci-pipeline.md`, `docs/decisions/README.md`, status lines of ADR-M005, M007 and M008
- Create: `docs/decisions/ADR-M009-one-version-one-release.md`
- Delete: `.github/workflows/{server,sdk,web,deploy,docs-pages}.yml`, `scripts/ci-paths.sh`, `scripts/contract-breaking.sh` and both `.test.sh` files

**Interfaces:**
- Produces: `ci.yml` with triggers `push` to `master`, `pull_request` to `master`, `workflow_call`, `workflow_dispatch`; `docs.yml` with `workflow_call` input `deploy` (boolean, default false) and `workflow_dispatch`; `parity-check.sh [--job NAME] [makefile [workflow...]]`.

- [ ] **Step 1: Write the failing checks.**
  - `workflow_shape_test.go`: `ci-ok` needs every job except `docs`; `docs` needs exactly `ci-ok`; the triggers are the four above; the jobs `sdk-checks`, `sdk-languages` and `sdk-docs` exist.
  - `ci_parity_test.go`: `ciMakeTargets` reads only the jobs of `ci.yml` whose name starts with `sdk-`.
  - `ci_integration_test.go`: `TestIntegrationSuiteIsAJobOfTheRootWorkflow` requires `outputs.server` and `outputs.sdk` in the `if` of `integration-sdk`, which Task 6 removes with every path condition. Drop that `if` assertion and the path-table wording of its comment, and keep the checks that `ci-ok` needs `integration-sdk` and that the job runs `make -C sdk build test-integration ENGINE=docker`.
  - The workflow test (`workflow_shape_test.go`, with `ci_integration_test.go`) also checks the commands of `integration-sdk` and `integration-web`: each runs its suite's `make` command (`make -C sdk build test-integration ENGINE=docker`, and the web suite's `make -C web test-integration` with `make -C web nginx-test PODMAN=docker` before it), and `ci-ok` needs both.
  - `workflowlint`: `-sdk sdk.yml` becomes `-readonly ci.yml`. Its rules apply to the whole file, and the only job that may hold a write permission is one that `uses: ./.github/workflows/docs.yml`.
  - `parity-check.test.sh`: with `--job deploy`, only that job's `run:` lines count; a missing job fails.
- [ ] **Step 2:** Run `make -C sdk sdktool-check` and `make -C deploy script-test`. Expected: FAIL.
- [ ] **Step 3: Rewrite `ci.yml`.** Concurrency group `ci-${{ github.event.pull_request.number || github.run_id }}`, cancelled only on pull requests. No job has a path condition. Each job keeps the steps and the timeout it has today:

| Job | From |
|---|---|
| `repo` | `repo-checks` |
| `server-lint`, `server-test`, `server-checks` | `server.yml`; `server-checks` takes `checks` and the base and `api-breaking` steps of `history`, without the label step |
| `sdk-checks`, `sdk-languages`, `sdk-docs` | `sdk.yml` |
| `web` | `web.yml` `check` |
| `deploy` | `deploy.yml` |
| `integration-sdk` | Task 4; before the suite, also `make -C server image ENGINE=docker` and the two `version` runs of `server.yml`'s `image` job |
| `integration-web` | Task 4, plus `make -C web nginx-test PODMAN=docker` |
| `ci-ok` | `if: always()`; fails unless every result is `success` |
| `docs` | `needs: ci-ok`, `if: ${{ !startsWith(github.ref, 'refs/tags/') }}`, `permissions: contents: write`, calls `docs.yml` with `deploy: ${{ github.ref == 'refs/heads/master' }}` |

- [ ] **Step 4: Rewrite `docs.yml`.** Job `build` (permissions `contents: read`) is today's, and always uploads `docs-site`. Job `deploy` is `docs-pages.yml`'s, with the same concurrency group and `contents: write`, and runs when `inputs.deploy` is true or on a dispatch from `master`. It has no checkout.
- [ ] **Step 5: Update what names the old files:** the SDK's `workflow-check` target, deploy's `pin-check` default list and `ci` targets (`pull_request -W .github/workflows/ci.yml -j deploy`; `-j repo` for `ci-pr-master-bad`), web's `ci` target (`-j web`), the hook tests and the act event files. Then run `git grep -nE 'workflows/(server|sdk|web|deploy|docs-pages)\.yml|ci-paths|contract-breaking|breaking-api'`. Expected: only history, old ADRs and plans, `design/` and the release files that Task 12 deletes.
- [ ] **Step 6: Write ADR-M009** from sections 5 to 9: it supersedes M003 and M008 and amends M005 and M007; its release part takes effect with pull request 3. Mark M008 superseded, and M005 and M007 amended. Update `ci-pipeline.md` (no path condition, the job names, integration in CI) and the root `CLAUDE.md`.
- [ ] **Step 7:** Run actionlint over every workflow, `scripts/pin-check.sh`, `for t in scripts/*.test.sh; do bash "$t"; done`, `make -C sdk workflow-check sdktool-check`, `make -C deploy repo-check` and `make -C deploy ci`. Expected: all PASS.
- [ ] **Step 8: Commit** `ci(monorepo): one workflow for every check, with the docs site last (MONO-08)`.
- [ ] **Step 9: Stop for the owner.** On pull request 2's run, confirm that `docs / build` started after `ci-ok` finished, `docs / deploy` was skipped, and the whole run took under 10 minutes. After the merge, confirm that `docs / deploy` ran on `master`.

---

## Pull request 3: one version, one release

### Task 7: Packaging with GoReleaser

This is first because it tests the one unproven claim in the spec: that free GoReleaser writes archives without binaries.

**Files:**
- Create: `VERSION` (`0.4.0`), `.goreleaser.yaml`, `scripts/package.sh`, `scripts/stage-charts.sh`, `scripts/changelog-section.sh`, `scripts/stage-charts.test.sh`, `scripts/changelog-section.test.sh`, `scripts/check-package.sh`, `CHANGELOG.md`
- Modify: `mise.toml` (`goreleaser = "2.20.6"`), `.gitignore` (`/build/`, `/dist/`), `Makefile` (`package`), `scripts/root-makefile.test.sh`, `sdk/tools/versions.env` (`PYBUILD_VERSION`), `sdk/Makefile` (`package-python`), `web/Dockerfile`, `.github/workflows/ci.yml`

**Interfaces:**
- Produces:
  - `scripts/changelog-section.sh X.Y.Z`: prints the body under `## X.Y.Z - YYYY-MM-DD`; exits 1 when there is no section or it is empty.
  - `scripts/stage-charts.sh [--digests FILE] OUTDIR`: FILE has one line `<image name> sha256:<64 hex>` for each of the three images.
  - `scripts/package.sh [--release --digests FILE]`: output in `dist/`, staging in `build/package/`. Without `--release` it is a GoReleaser snapshot.

- [ ] **Step 1: Prove the archives.** Add the GoReleaser pin and write `.goreleaser.yaml` (version 2) with one build and one `meta: true` archive for the Go SDK. Run `goreleaser release --snapshot --clean`. Expected: `vulnfeed-sdk-go_0.4.0.tar.gz` and `.zip`, each with the tree under one top directory. Also check that `dir: server` builds although the root has no `go.mod`. If `meta` archives do not work, `package.sh` creates those archives itself into `build/package/extra/` and lists them under `checksum.extra_files` and `release.extra_files`. Record the result in the commit message.
- [ ] **Step 2: Write the failing script tests.** `stage-charts.test.sh`: with a full digest file, both packaged `values.yaml` files hold `<image>:0.4.0@sha256:<digest>`, and the working tree is unchanged; with one image missing from the file, exit 1 naming it and no `.tgz`; without `--digests`, references are unchanged. `changelog-section.test.sh`: the first, middle and last sections; a missing one fails; `0.4.0` does not match `0.4.01`. `check-package.sh DIST` is a check, not a `*.test.sh`, so `repo`'s test loop skips it: it takes a finished `dist/` and fails unless it holds exactly the files in section 8's table, `checksums.txt` verifies and covers every archive and chart, and each server archive contains `LICENSE`, `README.md`, `licences/` and the binary.
- [ ] **Step 3:** Run the two `*.test.sh` files. Expected: FAIL, the scripts do not exist.
- [ ] **Step 4: Finish `.goreleaser.yaml`.**
  - Build `vulnfeed`: `dir: server`, `main: ./cmd/vulnfeed`, `CGO_ENABLED=0`, `-trimpath`, ldflags `-s -w -X github.com/d-bryan/vulnfeed/server/internal/buildinfo.version={{ .Env.BINARY_VERSION }}`, linux, darwin and windows on amd64 and arm64, `mod_timestamp: "{{ .CommitTimestamp }}"`.
  - Archives: server `vulnfeed_{{ .Version }}_{{ .Os }}_{{ .Arch }}` (`tar.gz`, `zip` for Windows); six `meta` archives in both formats: `vulnfeed-sdk-{go,java,python,typescript-fetch,typescript-angular}_{{ .Version }}` and `vulnfeed-client_{{ .Version }}`.
  - `checksum`: `checksums.txt`, SHA-256, with the two charts as `extra_files`. `release`: the two charts, `CHANGELOG.md` and `build/package/release-notes.txt` as `extra_files`, and `replace_existing_artifacts: true`.
  - `snapshot.version_template: "{{ .Env.VERSION }}"`.
- [ ] **Step 5: Write the scripts.** `package.sh` in order: read `VERSION`; `make -C sdk build package-python`; stage each SDK's tracked files plus the Python wheel and sdist, the Java jar, or the TypeScript `dist/`; `make -C web install build` and stage `dist/` with the nginx template; `make -C server licences`; `stage-charts.sh`; write `release-notes.txt`; run GoReleaser with `GORELEASER_CURRENT_TAG=v$VERSION` and `--release-notes`. `BINARY_VERSION` is `VERSION` with `--release`, else `server/scripts/snapshot-version.sh`'s output. `--release` without `--digests` is refused. `package-python` uses PyPA `build`, pinned to its current release. `stage-charts.sh` packages from a copy and takes the chart version from `VERSION`.
- [ ] **Step 6: Write `CHANGELOG.md`:** a title, one line on where the older per-component history is, and `## 0.4.0 - 2026-12-15` by hand: one version for the repository, what a release now contains, the version jump, the end of `go install` for the server by version, and the integration tests. The owner corrects the date on release day.
- [ ] **Step 7:** Set `web/Dockerfile`'s first `FROM` to `--platform=$BUILDPLATFORM`. Run `make -C web nginx-test`. Expected: PASS.
- [ ] **Step 8:** From a fresh clone of the branch, run `make package` and then `scripts/check-package.sh dist`. Expected: PASS, and `git status --porcelain` prints nothing.
- [ ] **Step 9: Add the CI job `package`** (`fetch-depth: 0`, the SDK and web toolchains, Helm from `deploy/mise.toml`, 20 minute timeout): `make package`, then `scripts/check-package.sh dist`. Add it to `ci-ok`'s `needs`, and `goreleaser check` to `repo`.
- [ ] **Step 10: Commit** `build(monorepo): package every component with GoReleaser (MONO-08)`.

### Task 8: SDK version tooling

**Files:**
- Modify: `sdk/tools/sdktool/internal/source/workspace.go`, `internal/pin/pin.go`, `internal/lock/lock.go`, `internal/release/{release,bump}.go`, `main.go`, their tests, `sdk/Makefile`, `sdk/docs/requirements/{release-versioning,spec-pinning,spec-intake,changelog,README}.md`, `sdk/docs/specs/SPEC-001-spec-pipeline.md`, `sdk/docs/specs/SPEC-005-release-tooling-and-ci.md`
- Delete: `internal/release/changelog.go`, `internal/release/requirements.go` and their tests

**Interfaces:**
- Consumes: the root `VERSION` (Task 7).
- Produces: `Workspace.VersionFile string` (the Makefile passes `../VERSION`); `Snapshot.Version` is `v` plus its content; `Repo.latestTag()` as below.

- [ ] **Step 1: Edit the requirements:** the lock's version comes from `VERSION`, a workspace lock has no images, `bump-check` compares with `v*`. In `changelog.md`, replace every requirement with one: the changelog is the repository's root `CHANGELOG.md`.
- [ ] **Step 2: Write the failing tests** in `workspace_test.go`, for the label with `VERSION` 0.5.0:

| State | `Label()` |
|---|---|
| tag `v0.5.0` absent | `v0.5.0` |
| tag present, same spec files | `v0.5.0` |
| tag present, spec changed since in commit `abcdef1` | `v0.5.0+abcdef1` |
| uncommitted spec edit | the label above plus `-dirty`; with a plain label, `v0.5.0+<short commit>-dirty` |

Also: `VERSION` missing, or holding `v0.5.0` or `0.5`, is an error naming the file. `intake_test.go`: an intake calls no registry, writes no `images:`, and gives the same bytes before and after the tag is created. `tag_test.go`, `latestTag()`: `{sdk/v0.1.4, v0.1.3}` gives `sdk/v0.1.4`; adding `v0.4.0` gives `v0.4.0`; adding `sdk/go/v0.5.0` changes nothing.

- [ ] **Step 3:** Run `make -C sdk sdktool-check`. Expected: FAIL.
- [ ] **Step 4: Implement.** Remove `latestRelease` and `serverTag` from `workspace.go`. Unprefixed tags below `v0.4.0` are the server's old ones and are ignored by `latestTag`. `make pin` still records images. `bump.go`'s message says to run `make version` instead of naming release-please. Remove the `changelog` and `release-pr` subcommands and targets.
- [ ] **Step 5:** Run `make -C sdk sdktool-check spec-intake`. Expected: PASS, and `spec.lock` shows `tag: v0.4.0` and no `images:`. **Commit** the tooling as `feat(sdk): take the version from the root VERSION file (MONO-08)`; the lock and regenerated files go with Task 9's generated commit.

### Task 9: One version everywhere

**Files:**
- Create: `scripts/version-files.sh`, `scripts/set-version.sh`, `scripts/version-check.sh`, `scripts/set-version.test.sh`, `scripts/version-check.test.sh`
- Modify: `Makefile` (`version`, `version-check`), `.github/workflows/ci.yml` (`repo`), `deploy/Makefile`, `deploy/scripts/{render-check,pin-check}.sh` and their tests, both `Chart.yaml`, chart `values.yaml` comments and `README.md.gotmpl`, `deploy/README.md`, both `compose.published.yaml`, `sdk/CHANGELOG.md`, `web/CHANGELOG.md`
- Delete: `deploy/scripts/version-check.sh` and its test

**Interfaces:**
- Consumes: `changelog-section.sh`, sdktool from Task 8.
- Produces: `make version VERSION=X.Y.Z`; `scripts/version-check.sh [--tag TAG]`; `version-files.sh` defines `version_charts` (both `Chart.yaml`), `version_image_files` (every file section 6 lists for image references) and `version_images='vulnfeed vulnfeed-ingest vulnfeed-client'`.

- [ ] **Step 1: Write the failing tests**, on a copy of the listed files in a temporary repository, with `SET_VERSION_SKIP_GENERATE=1` to leave out the SDK and chart README generators:
  - `set-version.sh 0.5.0` changes `VERSION`, `sdk/VERSION`, `web/package.json`, chart `version` and `appVersion`, and all three image tags, dropping any `@sha256:` from them; `vulnfeed-data` and `localhost/` references are unchanged byte for byte.
  - It adds `## 0.5.0 - <today>` above the older sections, with subjects since the newest `v*` tag grouped under Features, Fixes and Other, without merge commits.
  - A second run changes nothing, and keeps the owner's edits to the section.
  - `v0.5.0`, `0.5`, an empty value and a version lower than `VERSION` exit 2 and change no file.
  - `version-check.sh` passes after it; then fails, naming the file, for each single listed file put back to the old version, for a missing changelog section, and for `--tag v0.5.1`.
  - `pin-check` and `render-check` accept `ghcr.io/d-bryan/vulnfeed:<VERSION>` and refuse any other tag of it, `vulnfeed-data:<VERSION>` without a digest, and `ghcr.io/other/vulnfeed:<VERSION>`.
- [ ] **Step 2:** Run both new tests and `make -C deploy script-test`. Expected: FAIL.
- [ ] **Step 3: Implement.** After the edits, `set-version.sh` runs `make -C sdk spec-intake generate docs compat` and `make -C deploy docs`. Check input before the first write. `deploy`'s `CHECK_TARGETS` loses `version-check`; the root check in `repo` replaces it, with `--tag "$GITHUB_REF_NAME"` and `git merge-base --is-ancestor HEAD origin/master` on a tag.
- [ ] **Step 4: Reword by hand**, so that no prose holds a version the script must change: chart comments say "the image of this chart's version", and the data image comments say "the same data schema" instead of "the same version as the server".
- [ ] **Step 5:** Run `make version VERSION=0.4.0` (equal to `VERSION`, so it is allowed), then `make version-check`, `make -C deploy check`, `make -C sdk check` and `make -C web check`. Expected: PASS.
- [ ] **Step 6:** Point `sdk/CHANGELOG.md` and `web/CHANGELOG.md` at the root file with one line under their title. **Commit** twice: `feat(monorepo): one version for every component (MONO-08)`, then the generated files as `chore(sdk): regenerate for 0.4.0 (MONO-08)`.

### Task 10: The release

**Files:**
- Create: `.github/workflows/release.yml`, `scripts/release.sh`, `scripts/release.test.sh`
- Modify: `sdk/tools/sdktool/repocheck/workflow_shape_test.go`, `Makefile` (`release`), `scripts/root-makefile.test.sh`, `.claude/settings.json` (deny `Bash(make release)` and `Bash(scripts/release.sh*)`)

**Interfaces:**
- Consumes: `version-check.sh`, `package.sh --release --digests`, `ci.yml` and `docs.yml` as reusable workflows.

- [ ] **Step 1: Write the failing test** `release.test.sh`, in a temporary repository with a local bare `origin`, a stub `gh`, and a stub `git` that logs `push` without running it:
  - all conditions hold: exactly one push, `push --atomic origin <sha>:refs/tags/v0.5.0 <sha>:refs/tags/sdk/go/v0.5.0`;
  - it pushes nothing and exits 1, naming the reason, for: a dirty tree, an untracked file, a branch other than `master`, `HEAD` behind or ahead of `origin/master` after a fetch, a failing `version-check`, either tag already on `origin`, and `ci-ok` absent, in progress or failed.
  - `workflow_shape_test.go` (a repocheck) pins `docs.yml`: its `build` job has `contents: read`, and its `deploy` job has no checkout step.
  - It also pins two facts of `release.yml`: its job that calls `ci.yml` does not use the concurrency group `ci-<run id>`, and the jobs that need that call run although its nested `docs` job is skipped on a tag.
- [ ] **Step 2:** Run it. Expected: FAIL. **Step 3:** Write `release.sh`. Read `ci-ok` with the `gh api` query now in `scripts/wait-ci-ok.sh`, once and without waiting. No local tag is created. Run the test again. Expected: PASS.
- [ ] **Step 4: Write `release.yml`:** on `push` of tags `v*`; concurrency `release-${{ github.ref_name }}`, never cancelled; `permissions: contents: read`. Jobs, each needing the one before:

| Job | Does | Permissions |
|---|---|---|
| `ci` | calls `ci.yml` | `contents: write`, which GitHub requires because of the nested `docs` call that a tag skips |
| `images` | matrix of section 8's three images; the QEMU, Buildx, login, metadata and build steps and build arguments of `images.yml`; tag `X.Y.Z` only | `packages: write` |
| `release` | writes the digest file with `docker buildx imagetools inspect --format '{{.Manifest.Digest}}'` for each image, runs `scripts/package.sh --release --digests`, uploads both charts as artifact `charts` | `contents: write` |
| `charts` | downloads `charts`, `helm registry login`, `helm push` each to `oci://ghcr.io/d-bryan/charts` | `packages: write` |
| `docs` | calls `docs.yml` with `deploy: true` | `contents: write` |

- [ ] **Step 5:** Run actionlint, `scripts/pin-check.sh` and `make -C sdk workflow-check`. Expected: PASS. Check the digest format string against a public image that is already published: `docker buildx imagetools inspect ghcr.io/d-bryan/vulnfeed:0.1.3 --format '{{.Manifest.Digest}}'` prints one `sha256:` line equal to the digest pinned today.
- [ ] **Step 6: Commit** `ci(monorepo): release everything from one tag (MONO-08)`.

### Task 11: The demo data image

**Files:**
- Modify: `.github/workflows/data-demo.yml`, `.github/workflows/ci.yml` (`integration-web`), `web/Makefile`, `server/deploy/README.md`
- Create: `web/test/demo-check.sh`, `web/test/demo-check.test.sh`, `web/test/compose.demo.yaml`

- [ ] **Step 1: Write the failing test** `demo-check.test.sh` for the function that judges a `/v1/sources` answer: the five demo items (`cve/mitre`, `cpe/nvd`, `oval/debian/12`, `oval/alpine/3.24`, `msrc`) as `ok` or `stale` pass; any of them `never-loaded` or `unavailable` fails and is named; any other item `never-loaded` passes.
- [ ] **Step 2: Implement.** `compose.demo.yaml` overrides the `vulnfeed` and `client` images of `deploy/compose/compose.published.yaml` with `localhost/vulnfeed:local` and `localhost/vulnfeed-client:local`, under its own project name and container names, with the `demo` profile. `demo-check.sh` exits 0 with a message when the tag `v<VERSION>` exists; otherwise it starts that stack, runs `server/examples/check-sources.sh` through the client's URL and the function above, and always removes its own containers and volume. Make target: `demo-check`, after `test-integration`. Add `bash test/demo-check.test.sh` to web's `scripts-test`.
- [ ] **Step 3:** Run `make -C web demo-check`. Expected: PASS against the pinned `0.1.3-demo` image (about a 1 GB download).
- [ ] **Step 4:** `data-demo.yml`: the input becomes `version` (`X.Y.Z`); the job refuses any ref but `master`, builds the ingest image with `make image ENGINE=docker` instead of pulling it, and publishes `vulnfeed-data:<version>-demo`. It refuses a version whose image already exists. Update the demo section of `server/deploy/README.md`.
- [ ] **Step 5:** Add `make -C web demo-check PODMAN=docker` to `integration-web`, with `fetch-depth: 0`. Run actionlint. **Commit** `ci(web): check the demo data image on a version pull request (MONO-08)`.

### Task 12: Remove release-please and the old release code

**Files:**
- Delete: `release-please-config.json`, `.release-please-manifest.json`; workflows `release-please`, `release-gate`, `images`, `release-server`, `release-sdk`, `release-web`, `release-charts`; root scripts `bump-images`, `open-bump-pr`, `release-gate`, `wait-ci-ok`, `sdk-go-tag` with their tests; `server/scripts/{release-archives,release-images}.sh`, `deploy/scripts/release.sh` and its test, `web/scripts/release-check.sh` and its test
- Modify: `scripts/branch-check.sh` and its test, `Makefile`, the three component Makefiles, `server/scripts/{latest-version.sh,release.test.sh}`, `docs/scripts/lib/releases.mjs`, `docs/scripts/sync-manifest.json`, `docs/src/lib/badges.mjs` and their tests, and the pages and docs found in Step 4

**Interfaces:**
- Produces: `latestRelease(tags: string[]): string | null`, the highest plain `vX.Y.Z`; `releases.json` is `{ "version": "vX.Y.Z" | null }`; `heroBadges` shows `<version> released`.

- [ ] **Step 1: Change the tests first.** `releases.test.mjs`: `['server/v9.0.0', 'sdk/go/v0.5.0', 'v0.4.0', 'v0.10.0', 'v0.11.0-rc1']` gives `v0.10.0`; no tag gives `null`. `badges.test.mjs`: `{ version: 'v0.4.0' }` gives `v0.4.0 released`. `branch-check.test.sh`: the branch `release-please--branches--master--components--server` is refused. `root-makefile.test.sh`: no `release-<component>` target exists.
- [ ] **Step 2:** Run them. Expected: FAIL. Then implement until they pass.
- [ ] **Step 3: Delete the files above.** Keep `server/scripts/release.test.sh`'s cases for `latest-version.sh` and `snapshot-version.sh` as `snapshot-version.test.sh`, behind the make target `version-test`; `latest-version.sh` matches only `v[0-9]*`. Remove the targets `release-snapshot`, `release-test` (from `check` and CI), `ci-release`, deploy's `release`, the root `release-*` ones, and `gh` from `deploy/mise.toml`. Check first that nothing else calls `release-images.sh`.
- [ ] **Step 4: Update the prose.** Run `git grep -lE 'release-please|RELEASE_TOKEN|release-(server|sdk|web|charts|gate)|images\.yml|bump-images|charts/v|server/v'` and fix every hit outside `docs/history`, `archive`, old ADRs, `superpowers/`, `design/` and the component changelogs. That includes the root and component `CLAUDE.md` and `CONTRIBUTING.md`, the two skills under `.claude/skills/`, `.gitattributes`, `web/.prettierignore`, and the docs pages `system/{branch-flow,charts,client,contract,sdk}.md`, `sdk/overview.mdx` and `getting-started/full-stack.md`, whose links to SDK ADR-0027 move to ADR-0028. `CONTRIBUTING.md` gets the three-line release procedure of section 4 and the failure rules of section 8.
- [ ] **Step 5:** Set ADR-M003 and SDK ADR-0027 to superseded, and update both ADR indexes.
- [ ] **Step 6:** Repeat the `git grep` for `release-please`. Expected: only history, old ADRs and plans, `design/`, ADR-M009, SDK ADR-0028 and the old changelogs. **Commit** `chore(monorepo): remove release-please and the per-component releases (MONO-08)`.

### Task 13: Verify the whole and hand over

- [ ] **Step 1:** From a fresh clone with the pinned tools, run `make check`, `make -C sdk build test-integration`, `make -C web test-integration demo-check`, `make package` and `scripts/check-package.sh dist`. Expected: all PASS, and `git status --porcelain` prints nothing.
- [ ] **Step 2:** `ls .github/workflows` prints `ci.yml data-demo.yml docs.yml release.yml`.
- [ ] **Step 3:** Build all three images for `linux/amd64` and `linux/arm64` without pushing. Expected: PASS.
- [ ] **Step 4:** Go through section 13 of the spec line by line and write, for each, the command and its result, or "only the first release can show this".
- [ ] **Step 5: Stop for the owner.** The pull request description lists the owner's steps:
  1. Merge, and wait for `ci-ok` on `master`.
  2. Close pull requests #25 and #28 and delete their branches.
  3. Run `make release`. Watch `release.yml`.
  4. Check that the release has every file in section 8's table, `docker run --rm --platform linux/arm64 ghcr.io/d-bryan/vulnfeed:0.4.0 version` (and `linux/amd64`) prints `0.4.0`, the chart from `oci://ghcr.io/d-bryan/charts/vulnfeed` 0.4.0 names its images by digest, and the docs site shows `v0.4.0 released`.
  5. Delete the `release` environment and revoke the token behind `RELEASE_TOKEN`.

## What only the first real release proves

Pushing images and charts to GHCR, GoReleaser's upload to GitHub, and the nested permissions of `release.yml` cannot be tested locally. If a publishing job fails, fix it and re-run the failed jobs; if the fix needs a commit, release 0.4.1. The old release path is gone by then, so the owner should plan to be at the keyboard for it.
