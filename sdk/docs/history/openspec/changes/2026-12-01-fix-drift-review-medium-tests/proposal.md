# Proposal

## Why

The drift review of 2026-12-01 found medium-severity gaps between the requirements of record and the code and tests.

- **Requirement text behind intended behavior** (two cases):
  - `integration-testing` "Local ports only" names the fixed ports 8080 and 8081. `test/stack.sh` and `test/compose.yaml` also accept `VULNFEED_FULL_PORT` and `VULNFEED_PARTIAL_PORT`, and the owner relies on them, because 8080 is their own `vulnfeed` deployment.
  - `changelog` "Tooling changes in the changelog" says the Tooling lines go under `## Unreleased`. The code, by design and with a test (`TestPreparedReleaseIsTheTarget`), keeps them under the release heading that `make release-prep` wrote until that release is tagged.
- **Scenarios with no test:**
  - Integration stack: the wait for readiness, the readiness timeout, always stopping the stack, the pinned image, the port bindings, the partial database and settings wiring, and running a single target. `test/stack.sh` and `test/compose.yaml` have no test at all.
  - Contract mock: that it serves the 3.1 file, that it always stops, and that it rejects a non-conforming request.
  - "Unparseable response" (contract tests fail, naming the operation, when the SDK cannot decode a body).

Follow-up to milestones M3 (`add-contract-testing`), M3b (`add-integration-testing`) and M6 (`add-release-tooling`).

## What Changes

- The `integration-testing` requirement "Local ports only" allows the two port overrides, still on `127.0.0.1` only.
- The `changelog` requirement "Tooling changes in the changelog" names the prepared release heading as the target until its tag exists, with a scenario for it.
- A test runs the real `test/stack.sh` with a fake container engine and two local stand-in API servers, so the stack's control flow is checked in `make check` without containers. To cover the 120-second readiness timeout, `test/stack.sh` accepts `STACK_READY_WITHIN`, default 120, which only tests set.
- Static checks of `test/compose.yaml` and the fixture wiring, and a check that `make test-integration LANG=python` selects only Python.
- A test runs the real `test/prism/with-mock.sh` around a passing and a failing command and around requests to the live mock. It is tagged `prism`, and `make test-contract` runs it before the SDK contract tests.
- The Go contract tests gain a test showing that an undecodable body fails the contract check with the operation's name.

Out of scope: running containers in CI (the integration suite stays local, ADR-0017), and negative "Unparseable response" tests in the other four SDKs. Their contract tests fail on any thrown or returned error the same way; `tests/README.md` records this.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `integration-testing`: "Local ports only" covers the port overrides.
- `changelog`: "Tooling changes in the changelog" covers a prepared, untagged release.

## Impact

New: `tools/sdktool/repocheck/stack_test.go`, `tools/sdktool/repocheck/prism_mock_test.go` (build tag `prism`). Changed: `test/stack.sh` (`STACK_READY_WITHIN`), `Makefile` (`test-contract` runs the mock test first), `tests/go/contract/contract_test.go`, `tools/sdktool/internal/release/changelog_test.go` (scenario marker), `tools/sdktool/repocheck/lang_test.go`, `tests/README.md`, SPEC-003 sections 4.3 and 4.4. Design references: SPEC-003 sections 4.3 to 4.4a, ADR-0017, ADR-0018.
