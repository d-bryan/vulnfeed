# Tasks

## 1. Rendering

- [x] 1.1 Extend `tools/sdktool/internal/genconfig/genconfig_test.go` first: the `FILTER` normalizer lists every operation of a fixture spec except the excluded ones, sorted, including `listMsrcKbs` added by a new pin (scenario "Operation added by a new pin"); `excludeOperations` naming `getMetrics` fails naming it (scenario "Exclusion names an unknown operation"); `excludeOperations` is not passed to the generator; the four `vulnfeed*` properties come from the lock, `VERSION` and `versions.env` (design D1, D2); then the code; verify with `go test ./internal/genconfig`

## 2. Configuration and templates

- [x] 2.1 Write the `repocheck` tests first in `tools/sdktool/repocheck/sdks_test.go`: no SDK contains `/healthz` or `/readyz` (scenario "Probes absent") and every SDK still has `listSources` (scenario "Source listing kept"); each SDK's spec version file holds `SERVER_TAG` `v0.1.0`, the lock's 3.0 hash, `SDK_VERSION` `0.1.0` and `GENERATOR_VERSION` `7.25.0` (scenario "Constants after a pin"); verify they fail with `go test ./repocheck`
- [x] 2.2 Add `excludeOperations`, `httpUserAgent`, `enumUnknownDefaultCase` and the spec version templates and `files` entries (design D1 to D4); delete the `health` and `ready` contract tests in five languages; regenerate; verify with `make generate`, `go test ./repocheck`, `make build` and `make test-contract`

## 3. Behaviour tests

- [x] 3.1 Write `tests/go/customization_test.go` and `tests/python/test_customization.py`: the request carries `User-Agent: vulnfeed-sdk-<target>/0.1.0` (scenario "Go SDK request"); write unknown-status tests for Java, Go, typescript-fetch and typescript-angular decoding a `listSources` item with status `paused` (scenario "New source status"); verify with `make test-unit`
- [x] 3.2 Record in `tests/README.md` the SDKs without a user agent option (fetch, Java, Angular) and Python rejecting unknown enum values (scenario "Generator without the option"); update SPEC-002 sections 4.4 to 4.6 (Angular secondary entry point, the constants' sources) and `README.md` (the version constants); verify with `openspec validate --all --strict`

## 4. Final checks

- [x] 4.1 Run `openspec validate add-sdk-customization --strict`, `openspec validate --all --strict`, `make check` and `make test-integration` (with the snapshot cloned from the main checkout), and confirm `git status --porcelain` is empty afterwards

## Workflow follow-up

- Verify the change, archive it, run `make check`, and ask the owner to approve the merge into `master`.
