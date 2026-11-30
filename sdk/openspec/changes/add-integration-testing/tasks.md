# Tasks

## 1. Settings and pins

- [ ] 1.1 Add `test/fixtures/vulnfeed-config.yaml` (design D1), `POSTGRES_IMAGE` and `POSTGRES_DIGEST` in `tools/versions.env`, and `test/fixtures/*.dump`, `test/fixtures/snapshot.json` in `.gitignore`; update SPEC-003 section 4.4 (the server's `postgres:18.7-trixie` image) and section 4.7 (the KB argument has no default); verify with `make print-POSTGRES_DIGEST` and `openspec validate --all --strict`

## 2. Lock and snapshot tooling

- [ ] 2.1 Write tests first in `tools/sdktool/internal/lock/lock_test.go` for `Image`: a release pin gives `name@digest`, a local pin the image ID, a missing entry fails naming the image (scenario "Local pin without an ingest image"); export the pull classification of `internal/images` with a test that an unauthorized pull names `ghcr.io` and prints `podman login ghcr.io`; then `sdktool lock image serve|ingest`; verify with `go test ./internal/lock ./internal/images`
- [ ] 2.2 Write `tools/sdktool/internal/fixtures/fixtures_test.go` first with `run.Fake` and a temporary root: an existing dump without `REBUILD` refuses and changes no file (scenario "Existing snapshot"); an edited `roles.sql` stops before any container and prints both hashes (scenario "Edited role file stops the build"); a local pin without an ingest image stops before any container; a missing image with no login names `ghcr.io` (scenario "No registry login for a private image"); a sources answer with one `unavailable` item exits non-zero, prints it and leaves no dump (scenario "Upstream download failed"); a good run calls the steps of design D2 in order, writes both dumps and `snapshot.json`, and removes its containers and network on success and on failure; then `internal/fixtures` and `sdktool fixtures`; verify with `go test ./internal/fixtures`
- [ ] 2.3 Write `tools/sdktool/internal/snapshot/snapshot_test.go` first: no dump says to run `make fixtures` (scenario "No snapshot yet"); a changed dump prints both hashes and says to refresh `expected.yaml` (scenario "Snapshot rebuilt since expected values were written"); matching hashes pass (scenario "Matching snapshot"); then `sdktool snapshot-check`; verify with `go test ./internal/snapshot`
- [ ] 2.4 Extend `tools/sdktool/internal/scenarios/scenarios_test.go` first: a test file holding the known CVE ID of a fixture `expected.yaml` fails with file and line (scenario "Hardcoded CVE identifier"), a KB number likewise, no `expected.yaml` checks nothing; then the check of design D8; verify with `go test ./internal/scenarios`

## 3. Snapshot

- [ ] 3.1 Add `make fixtures` (`ENGINE`, `REBUILD`) and run it; verify both dumps and `snapshot.json` exist and every item the settings enable is `ok` (scenario "First build"), that a second `make fixtures` refuses and changes no file, and record the wall time and dump sizes for `tests/README.md`
- [ ] 3.2 In a scratch copy, check the refusals against the real engine: edited `roles.sql`, a lock without an ingest entry, and (with `REGISTRY_AUTH_FILE` pointing at an empty file and the image renamed away) a missing login; each exits non-zero before any container starts; verify with `make fixtures` in the copy

## 4. Integration stack

- [ ] 4.1 Add `test/compose.yaml`, `test/postgres/init/20-fixtures.sh` and `test/stack.sh` (design D3); verify with `test/stack.sh curl -fsS http://127.0.0.1:8081/v1/sources` that the partial instance reports `debian` `12` `never-loaded` and the rest `ok` (scenario "Partial database"), that neither instance lists an `ubuntu` release (scenario "Disabled OVAL family"), that both run the lock's serve digest (scenario "New pin"), that only `127.0.0.1` is published (scenario "Port bindings"), that nothing of the stack runs afterwards, and record the restore time
- [ ] 4.2 In a scratch copy, give `api-partial` a wrong database password; verify `test/stack.sh true` waits, prints every service log after 120 seconds, stops the stack and exits non-zero (scenarios "Broken database connection", "One instance still starting")

## 5. Expected values and the suite runner

- [ ] 5.1 Write `test/fixtures/expected.yaml` (design D5) by querying the running stack, choosing a CPE and an OVAL package with a handful of results; verify `sdktool snapshot-check` passes
- [ ] 5.2 Add `make test-integration` (design D4) and the `integration` selection in each test project (Vitest `--exclude 'integration/**'` in `test-unit`, Go tag, Maven profile `integration`, pytest marker); verify `make test-unit` still passes and `make test-integration` without dumps stops before the stack
- [ ] 5.3 Write `tools/sdktool/repocheck/integration_test.go` first: `CHECK_TARGETS` and the CI workflow name neither `fixtures` nor `test-integration` (scenario "Check without a snapshot"); verify with `go test ./repocheck`

## 6. Scenarios and examples per SDK

- [ ] 6.1 Go: `tests/go/integration/integration_test.go` with every `sdk-scenarios` scenario marked by title, and `examples/go/kb-superseded/` with the three example tests; verify with `make test-integration LANG=go` (scenario "Single target" for Go)
- [ ] 6.2 Python: `tests/python/integration/test_integration.py` and `examples/python/kb-superseded/kb_superseded.py`, `PyYAML` pinned in `tools/versions.env` and installed by `make build LANG=python`; verify with `make test-integration LANG=python`
- [ ] 6.3 Java: `tests/java/src/test/java/io/github/dbryan/vulnfeed/tests/integration/IntegrationTest.java`, `jackson-dataformat-yaml` in `tests/java/pom.xml`, and `examples/java/kb-superseded/KbSuperseded.java`; verify with `make test-integration LANG=java`
- [ ] 6.4 typescript-fetch: `tests/typescript-fetch/integration/integration.test.ts` with `yaml` pinned in its `package.json`, and `examples/typescript-fetch/kb-superseded/`; verify with `make test-integration LANG=typescript-fetch`
- [ ] 6.5 typescript-angular: `tests/typescript-angular/integration/integration.test.ts` and `examples/typescript-angular/kb-superseded/`; verify with `make test-integration LANG=typescript-angular`
- [ ] 6.6 Run `make scenarios-check` and `make test-integration`; verify the table shows every scenario in all five targets, the full suite passes, and a test made to fail in a scratch copy leaves no stack container running (scenario "Failing test")

## 7. Documentation

- [ ] 7.1 Update `tests/README.md` (the integration layer, measured times, differences between targets), `README.md` (examples table links, `make fixtures` and `make test-integration`), SPEC-003 sections 4.4 to 4.7 where design D2 to D8 settled them, and `docs/PROJECT_STRUCTURE.md` (`test/stack.sh`, `examples/`); verify with `openspec validate --all --strict`

## 8. Final checks

- [ ] 8.1 Run `openspec validate add-integration-testing --strict`, `openspec validate --all --strict`, `make check` and `make test-integration`, and confirm `git status --porcelain` is empty afterwards

## Workflow follow-up

- Verify the change, archive it, run `make check`, and ask the owner to approve the merge into `master`. After the merge, copy the local dumps and `snapshot.json` into the owner's checkout so `expected.yaml` matches there.
