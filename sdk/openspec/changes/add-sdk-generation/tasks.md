# Tasks

## 1. Config rendering

- [x] 1.1 Add `OPENAPI_GENERATOR_IMAGE` and `OPENAPI_GENERATOR_DIGEST` to `tools/versions.env`, and `config/common.yaml`, `config/sdk-common.yaml` and `config/sdk-<target>.yaml` for the five SDKs with the SPEC-002 4.4 and 4.5 values that belong to M2 (design D1; no filter, user agent or enum option yet); verify with `make print-OPENAPI_GENERATOR_DIGEST`
- [x] 1.2 Write `tools/sdktool/internal/genconfig/genconfig_test.go` first: layered merge (later wins, lists replace), `${VERSION}` substitution, the `-c` file and the `.args` lines for `go` (including `--git-host`, `--git-user-id`, `--git-repo-id`) and `java`, an unknown target and invalid YAML fail naming the file, output reproducible; then `internal/genconfig` and `sdktool render-config` (design D1); verify with `go test ./internal/genconfig`

## 2. Generation

- [x] 2.1 Add the five `sdks/<target>/.openapi-generator-ignore` files and `make generate` with `LANG` (design D2, D3), run it, and extend the ignore files with any CI file, test stub or build leftover the generators still write; verify with `make generate` and `make generate LANG=rust` failing with the list of targets
- [ ] 2.2 Write `tools/sdktool/repocheck/sdks_test.go` first: each SDK folder has no CI file, `git_push.sh` or generated test stub (scenarios "Generator default files", "Python SDK"); one API class or module per tag `cve`, `cpe`, `oval`, `msrc`, `meta`, with `getKbSupersedence` and `getMsrcVulnerability` under MSRC and `listSources` under meta (scenarios "MSRC operations", "Meta operations"); `VERSION` in every package manifest and the Go README (scenario "Version 0.1.0"); `docs/ErrorModel.md` in fetch, Go, Java and Python (scenario "Model docs"); no OkHttp, Apache HttpClient or `jackson-databind-nullable` in `sdks/java/pom.xml`; `go.mod` declares `module github.com/d-bryan/vulnfeed-sdk/sdks/go` and no file mentions `GIT_USER_ID` (scenario "Module line after generation"); then make them pass through config and ignore files only; verify with `go test ./repocheck`
- [ ] 2.3 Add `make generate-check` (`make generate`, then `sdktool drift sdks`); verify it passes on a clean tree and fails, printing the diff, after a hand edit to a file under `sdks/go/` (scenario "Hand edited SDK file")

## 3. Typed error helper

- [ ] 3.1 Write the helper tests first (design D6): `tests/typescript-fetch/problem.test.ts`, `tests/typescript-angular/problem.test.ts` with its Vitest dedupe config, `tests/go/problem_test.go`, `tests/java/src/test/java/io/github/dbryan/vulnfeed/tests/ProblemTest.java` with `tests/java/pom.xml`, `tests/python/test_problem.py`; each covers scenarios "Declared not found", "Undeclared status" and "Body that is not a problem" with the marker `op: getCve`; add `make test-unit` with `LANG`; verify the tests fail before the helpers exist
- [ ] 3.2 Add the helper templates under `templates/<target>/` and their `files` entries in the target configs (design D4), regenerate, and make the tests pass; verify with `make generate` and `make test-unit`

## 4. Build gates

- [ ] 4.1 Add `make build` with `LANG` running the gates of design D5 and naming a failing target, and extend `.gitignore` with `*.egg-info/`; verify `make build` passes for all five SDKs, `make build LANG=java` runs only the Java gate, and a deliberate type error in a scratch copy of the fetch SDK makes `make build LANG=typescript-fetch` fail naming `typescript-fetch` (scenarios "All gates pass", "Type error in one SDK", "Only Java", "Python type check with third party stubs")
- [ ] 4.2 Write a `repocheck` test first that `make` targets `generate`, `build` and `test-unit` reject an unknown `LANG` and accept each of the five targets (scenarios "Unknown target", "Only Go"), then make it pass; verify with `go test ./repocheck`

## 5. CI and documentation

- [ ] 5.1 Set `CHECK_TARGETS := openspec-check sdktool-check spec-check generate-check build test-unit`; teach the CI parity test to ignore `NAME=value` arguments (test first); add CI jobs `generate` and `build` (matrix over the five targets, `make build test-unit LANG=${{ matrix.target }}`, toolchains from `tools/versions.env`, actions pinned by SHA); verify `go test ./repocheck` and `sdktool workflow-lint`
- [ ] 5.2 Update `README.md` (the SDK table, how to import each typed error helper, Angular has no Markdown docs and points to the API reference), SPEC-002 4.6a (the Angular secondary entry point and final helper signatures), SPEC-003 4.1 (`mvn install`) and `docs/PROJECT_STRUCTURE.md` (`templates/`, `tests/<target>/`); verify with `openspec validate --all --strict`

## 6. Final checks

- [ ] 6.1 Run `openspec validate add-sdk-generation --strict` and `make check`; verify both exit zero and `git status --porcelain` is empty afterwards (scenario "Regeneration from a clean checkout")

## Workflow follow-up

- Run `/opsx:verify add-sdk-generation`, then archive with `/opsx:archive add-sdk-generation` (capabilities `sdk-generation` and `sdk-build-gates` move to `openspec/specs/`).
- The owner approves before the branch is merged into `master`.
