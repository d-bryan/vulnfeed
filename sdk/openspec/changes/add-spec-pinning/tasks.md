# Tasks

## 1. Pins and command seam

- [x] 1.1 Add `SPECTRAL_VERSION=6.17.1`, `OASDIFF_IMAGE=docker.io/tufin/oasdiff:v1.41.0` and `OASDIFF_DIGEST=sha256:ea90f31bc5f17979c2774d8ae4205f3a280e7329c081464b23aa76e0769f340e` to `tools/versions.env`; verify with `make print-SPECTRAL_VERSION` and `go test ./repocheck` in `tools/sdktool`
- [x] 1.2 Write `tools/sdktool/internal/run/run_test.go` first (the fake runner returns canned output and errors keyed on the command line, and records calls), then `internal/run` with the real exec runner and the fake (design D11); verify with `go test ./internal/run`

## 2. Lock file

- [x] 2.1 Write `tools/sdktool/internal/lock/lock_test.go` first: a release lock and a local lock round-trip byte for byte in the SPEC-001 4.1 field order; `Verify` passes on matching files, and on an edited file fails naming the file and printing both hashes; `Source` with `CI=true` fails on `source: local` and passes on `release` or a missing lock (scenarios "Local lock in CI", "Release lock in CI", "Local lock on a development machine"); then `internal/lock` (design D8, D9); verify with `go test ./internal/lock`
- [x] 2.2 Add subcommands `lock verify` and `lock source` to `sdktool` with tests in `main_test.go` that they are dispatched and use the `cli` error format; verify with `go test ./...`

## 3. Subset rules

- [x] 3.1 Write `spec/rules/testdata/base.yaml` (a valid minimal OpenAPI 3.1 document) and one fixture per rule of design D4 that breaks it exactly once, named after the scenario it serves (`untagged-operation.yaml`, `unknown-tag.yaml`, `missing-operation-id.yaml`, `duplicate-operation-id.yaml`, `snake-case-operation-id.yaml`, `acronym-operation-id.yaml` (valid), `inline-response-object.yaml`, `inline-enum-parameter.yaml`, `upper-case-path-parameter.yaml`, `plain-json-error.yaml`, `null-in-one-of.yaml`, `conditional-schema.yaml`); then `tools/sdktool/internal/subset/rules_spectral_test.go` (build tag `spectral`) asserting exactly one error with the expected rule code per fixture, none on `base.yaml` and `acronym-operation-id.yaml`, and the messages the scenarios name (both duplicate operations; the `cveId` suggestion; the keyword); verify it fails before the ruleset exists with `make rules-check`
- [x] 3.2 Write `spec/rules/.spectral.yaml` and `spec/rules/functions/*.js` per design D4; verify with `make rules-check`
- [x] 3.3 Write `tools/sdktool/internal/subset/subset_test.go` first (with the fake runner: Spectral JSON with errors becomes one line per error, `<rule>: <JSON Pointer>: <message>`, and a failure; warnings only are printed and pass), then `internal/subset`, which runs Spectral through the runner; verify with `go test ./internal/subset`

## 4. Sources and images

- [x] 4.1 Write `tools/sdktool/internal/source/source_test.go` first: the local source against a temporary git repository with tag `v0.1.0` returns the committed file even with an uncommitted edit, fails on an unknown tag naming the tag and path, and fails on a non-repository naming the path; the release source with the fake runner maps `gh` answers to "Unknown release tag", "Tag without a release" and a missing file; then `internal/source` (design D2); verify with `go test ./internal/source`
- [x] 4.2 Write `tools/sdktool/internal/images/images_test.go` first: release digests from fake `pull` and `image inspect` output; the login failure message names `ghcr.io` and `podman login ghcr.io`; a missing manifest names the image and version; local image IDs, with a missing image left out and reported; then `internal/images` (design D3); verify with `go test ./internal/images`

## 5. Pin

- [x] 5.1 Write `tools/sdktool/internal/pin/pin_test.go` first, against a temporary repository with fake runner answers, one test per scenario of `spec-pinning` that `sdktool pin` serves: accepted release pin (lock fields, byte identical upstream and role files), version mismatch, rejected spec, missing role file, image missing, no registry login, local pin (source `local`, commit, local image IDs, missing ingest image line), first pin writes no breaking report or changelog, a second pin writes `build/breaking.txt` and a `### API changes (server <new>, from <old>)` block under `## Unreleased`; each failure case asserts every committed file is unchanged; then `internal/pin` (design D1, D5, D7) and the `pin` subcommand; verify with `go test ./internal/pin`

## 6. Makefile, CI and documentation

- [x] 6.1 Add Makefile targets `pin` (design D1, running `make spec` afterwards), `spec` (`sdktool lock verify`, design D6), `rules-check` (`go test -tags spectral ./internal/subset`), `lock-source`, and `spec-check` (`rules-check lock-source spec` then `sdktool drift spec CHANGELOG.md`); set `CHECK_TARGETS := openspec-check sdktool-check spec-check`; add CI job `spec` (Node and Go from `tools/versions.env`, `make spec-check`); verify `go test ./repocheck` (CI parity) and `sdktool workflow-lint` pass
- [x] 6.2 Update `docs/PROJECT_STRUCTURE.md` (`spec/rules/functions/`, `spec/rules/testdata/`), SPEC-005 4.1 (`SPECTRAL_VERSION`, oasdiff pins) and 4.2 (`lock source`, `pin` rows), SPEC-001 4.2 (rule codes `vf-*`), and the README "Checks" line if needed; verify with `openspec validate --all --strict`

## 7. Real pin and final checks

- [ ] 7.1 Run `make pin TAG=v0.1.0` against `d-bryan/vulnfeed` (needs `gh` and `podman login ghcr.io`); verify `spec/spec.lock` holds source `release`, commit `efc64b5`, the two spec hashes recorded in `docs/m0-findings.md`, both role file hashes and both image digests, and that `make spec` passed
- [ ] 7.2 Run `make pin TAG=v0.1.0 SERVER_REPO=../vulnfeed` in a scratch copy of the repository and check the local lock shape, then discard the copy; verify the lock records source `local` and the local image IDs
- [ ] 7.3 Run `openspec validate add-spec-pinning --strict` and `make check`; verify both exit zero and `git status --porcelain` is empty afterwards

## Workflow follow-up

- Run `/opsx:verify add-spec-pinning`, then archive with `/opsx:archive add-spec-pinning` (capabilities `spec-pinning` and `spec-subset-rules` move to `openspec/specs/`).
- The owner approves before the branch is merged into `master`.
