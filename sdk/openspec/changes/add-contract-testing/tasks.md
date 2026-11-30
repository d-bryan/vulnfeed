# Tasks

## 1. Decision record

- [x] 1.1 Add `docs/adr/0018-prism-from-npm-pinned-by-lockfile.md` with status Proposed (design D1), its row in `docs/adr/README.md`, and an "amended by ADR-0018" note on ADR-0008; update SPEC-003 section 4.3 (Prism from npm, `with-mock.sh`, no compose) and the Prism lines of `DEPENDENCIES.md` and SPEC-005; verify with `openspec validate --all --strict`

## 2. Mock server

- [x] 2.1 Write `tools/sdktool/repocheck/prism_test.go` first: `tools/versions.env` has `PRISM_VERSION` equal to the exact `@stoplight/prism-cli` version in `test/prism/package.json`, and no `PRISM_IMAGE`; then add `test/prism/package.json`, `test/prism/package-lock.json` (from `npm install --package-lock-only`), `PRISM_VERSION=5.16.0` and `test/prism/node_modules/` in `.gitignore`; verify with `go test ./repocheck`
- [x] 2.2 Add `test/prism/with-mock.sh` (design D2); verify that `test/prism/with-mock.sh curl -fsS http://127.0.0.1:4010/v1/sources` prints a body and exits 0, that `with-mock.sh false` exits non-zero, that after each no process listens on port 4010 (scenarios "Passing run", "Failing run"), that `build/prism.log` shows `spec/upstream/openapi.yaml` loaded (scenario "Mock serves the 3.1 file"), and that a second run while a server holds port 4010 refuses and names the port

## 3. Coverage tooling

- [x] 3.1 Write `tools/sdktool/internal/markers/markers_test.go` first: `op:` and `scenario:` markers after `//` and `#`, file and line kept, `node_modules`, `target`, `build` and `dist` skipped, contract-only filter by a `contract` path segment; then `internal/markers`; verify with `go test ./internal/markers`
- [x] 3.2 Write `tools/sdktool/internal/contract/coverage_test.go` first with a fixture spec and test trees: a spec gaining `getAdvisory` with no Python contract test fails naming `getAdvisory` and `python` (scenario "New operation without a test"), `excludeOperations` removes an operation from the set, a marker outside `contract/` does not count, `--targets` limits the check; then `internal/contract` and `sdktool contract-coverage` (design D5); verify with `go test ./internal/contract`
- [x] 3.3 Write `tools/sdktool/internal/scenarios/scenarios_test.go` first with fixture `openspec/` and `tests/` trees: Java missing one title fails naming the title and `java` (scenario "Missing implementation"), all titles in all five targets passes (scenario "Full coverage"), an active change without `tasks.md` adds nothing (scenario "Planned change not started"), one with `tasks.md` applies ADDED, MODIFIED, REMOVED and RENAMED, a Go marker with an old title fails printing file and line (scenario "Renamed scenario"), the table is printed before the result (scenario "Table output"); then `internal/scenarios` and `sdktool scenarios-check` (design D7); verify with `go test ./internal/scenarios`

## 4. Contract tests

- [ ] 4.1 Move unit selection to design D3 (Vitest `--exclude 'contract/**'`, Go tag `contract`, surefire excludes and Maven profile `contract` in `tests/java/pom.xml`, pytest marker `contract` registered in `tests/python/pytest.ini`), add `make test-contract` (design D8: `contract-coverage`, then `with-mock.sh` around `test-contract-<target>`), and `test/contract/added-fields/list-cve-ids.json` and `get-cve.json` (design D6); verify `make test-unit` still passes and `make test-contract LANG=go` fails listing all 16 operations for `go`
- [x] 4.2 Write `tests/go/contract/contract_test.go`: one test per operation with its `op:` marker (design D4), the documented `404` test (scenario "Documented not found response"), and the two added-field tests (scenarios "Added page-level field is ignored", "Added item-level field is ignored"); fix any SDK failure through config in ADR-0007 order; verify with `make test-contract LANG=go`
- [x] 4.3 Same for Python in `tests/python/contract/test_contract.py`; verify with `make test-contract LANG=python`
- [x] 4.4 Same for Java in `tests/java/src/test/java/io/github/dbryan/vulnfeed/tests/contract/ContractTest.java`; verify with `make test-contract LANG=java`
- [x] 4.5 Same for typescript-fetch in `tests/typescript-fetch/contract/contract.test.ts`; verify with `make test-contract LANG=typescript-fetch`
- [x] 4.6 Same for typescript-angular in `tests/typescript-angular/contract/contract.test.ts`; verify with `make test-contract LANG=typescript-angular`
- [x] 4.7 In a scratch copy, check the failure paths: a `searchCpes` request without `title` is answered `422` by the mock and each SDK raises on it (scenario "Required parameter not sent"); a contract test made to fail exits `make test-contract` non-zero, names the operation and leaves no process on port 4010 (scenarios "Failing run", "Unparseable response"); the `listCveIds` test makes one request (scenario "Paged operation is called once", from the mock log); record any difference between targets in `tests/README.md`; verify with `make test-contract`

## 5. Scenario check, CI and documentation

- [x] 5.1 Add `make scenarios-check`; verify it prints an empty table and exits 0 on this tree, where `add-integration-testing` has no `tasks.md`
- [x] 5.2 Teach the CI parity test to compare targets in order of first appearance (test first in `tools/sdktool/repocheck/ci_parity_test.go`); set `CHECK_TARGETS := openspec-check sdktool-check spec-check generate-check build test-unit test-contract scenarios-check`; add CI jobs `contract` (matrix, `make build test-contract LANG=${{ matrix.target }}`, `jdx/mise-action`) and `scenarios` (`make scenarios-check`, `actions/setup-go`); verify with `go test ./repocheck` and `sdktool workflow-lint`
- [x] 5.3 Write `tests/README.md` (layout, markers, how to run each layer, differences between targets) and update `README.md` (testing commands), SPEC-003 sections 4.2 and 4.3a (contract folders, the stub and its bodies) and `docs/PROJECT_STRUCTURE.md` (`test/prism/`, `test/contract/`); verify with `openspec validate --all --strict`

## 6. Final checks

- [ ] 6.1 Run `openspec validate add-contract-testing --strict`, `openspec validate --all --strict` and `make check`, and confirm `git status --porcelain` is empty afterwards (no regeneration drift, no test leftovers)

## Workflow follow-up

- Verify the change with `/opsx:verify add-contract-testing`, archive it, run `make check`, and ask the owner to approve the merge into `master`.
