# Tasks

## 1. The integration stack's control flow

- [x] 1.1 Add `tools/sdktool/repocheck/stack_test.go` with the fake-engine cases of design D1 (scenarios "Healthy stack", "One instance still starting", "Broken database connection", "Failing test", "New pin", "Moved ports"); verify the timeout case fails with `cd tools/sdktool && go test -run TestStack ./repocheck` because `stack.sh` ignores `STACK_READY_WITHIN`
- [x] 1.2 Read `STACK_READY_WITHIN` (default 120) in `test/stack.sh` and document it in the header; verify with `cd tools/sdktool && go test -run TestStack ./repocheck`

## 2. The integration stack's wiring and target selection

- [x] 2.1 Add the static checks of design D2 to `stack_test.go` (scenarios "Port bindings", "New pin", "Disabled OVAL family", "Partial database") and the "Single target" check to `lang_test.go`; verify with `cd tools/sdktool && go test -run 'TestStack|TestCompose|TestIntegrationSelects' ./repocheck`

## 3. The contract mock

- [x] 3.1 Add `tools/sdktool/repocheck/prism_mock_test.go` (build tag `prism`; scenarios "Mock serves the 3.1 file", "Passing run", "Failing run", "Required parameter not sent"; design D3); verify with `cd tools/sdktool && go test -count=1 -tags prism -run TestMock ./repocheck`
- [x] 3.2 Run it as the first step of `make test-contract`; verify with `make test-contract LANG=go`
- [x] 3.3 Split `ok` into `check` and add `TestUnparseableResponseNamesTheOperation` to `tests/go/contract/contract_test.go` (scenario "Unparseable response", design D4); record per target in `tests/README.md` how a decode error fails the contract test; verify with `make test-contract LANG=go`

## 4. Requirement text and markers

- [x] 4.1 Mark `TestPreparedReleaseIsTheTarget` with `// Scenario: Release prepared but not tagged`; verify with `cd tools/sdktool && go test ./internal/release`
- [x] 4.2 Update SPEC-003 section 4.3 (the mock test in `make test-contract`) and section 4.4 (the moved ports, `STACK_READY_WITHIN`, the stack test); verify by reading both sections

## 5. Integration checks

- [x] 5.1 `openspec validate fix-drift-review-medium-tests --strict` and `openspec validate --all --strict` pass
- [ ] 5.2 `make check` passes, and `git status --porcelain` shows no change after it
- [ ] 5.3 `make test-integration LANG=go` passes on the local snapshot with `VULNFEED_FULL_PORT=18080 VULNFEED_PARTIAL_PORT=18081`, if the snapshot is available

## Workflow follow-up

- Run `/opsx:verify fix-drift-review-medium-tests`, then archive the change on this branch.
- The owner approves before the branch is merged into `staging`.
