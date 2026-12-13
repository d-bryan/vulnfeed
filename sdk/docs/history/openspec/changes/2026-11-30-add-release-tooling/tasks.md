# Tasks

## 1. Version rules

- [x] 1.1 Write `tools/sdktool/internal/release/bump_test.go` first with a fake runner: no tag passes; `VERSION` equal to the tag passes; breaking change from `v1.2.0` to `1.3.0` fails requiring major (scenario "Breaking change after 1.0"); breaking change from `v0.2.0` to `0.2.1` fails requiring minor (scenario "Breaking change before 1.0"); a compatible spec change with a patch bump fails requiring minor (scenario "Compatible spec change"); a tooling-only change with a patch bump passes (scenario "Tooling only change"); then `bump-check` (design D1, D2); verify with `go test ./internal/release`

## 2. Changelog and release preparation

- [x] 2.1 Write `tools/sdktool/internal/release/changelog_test.go` first: a generator upgrade lists `openapi-generator 7.25.0 to 7.26.0` under `### Tooling` below `## Unreleased` (scenario "Generator upgrade"); no change leaves no Tooling section (scenario "No tooling change"); a digest change is listed; other subsections stay; a prepared, untagged release section is the target; then `changelog-tooling` (design D3); verify with `go test ./internal/release`
- [x] 2.2 Write `tools/sdktool/internal/release/prep_test.go` first: a local pin refuses and changes no file (scenario "Local pin at release time"); preparing `0.1.0` on `2026-12-01` renames or adds the heading and writes `VERSION` (scenario "Preparing 0.1.0"); no tag is created (scenario "After preparation"); then `release-prep` (design D4); verify with `go test ./internal/release`

## 3. Compatibility table

- [x] 3.1 Write `tools/sdktool/internal/release/compat_test.go` first with fixture SDK files: five rows with the versions (scenario "Table after a release prep"); Java 11 from `pom.xml` (scenario "Java minimum"); a missing end marker fails leaving `README.md` unchanged (scenario "End marker deleted"); a stale Python version fails naming `python` (scenario "Stale Python version"); then `compat` (design D5); verify with `go test ./internal/release`

## 4. Make, CI and documentation

- [x] 4.1 Add `make bump-check`, `make changelog`, `make compat`, `make release-prep` and `release-files` in `CHECK_TARGETS`, and CI job `release-files` with full history (design D6); verify with `go test ./repocheck`, `sdktool workflow-lint`, `make release-files`, and in a scratch copy that a hand edit to `CHANGELOG.md` or a `VERSION` change without regenerating the table makes `make release-files` fail with the diff (scenarios "Hand edited changelog", "Stale table"), and that `make release-prep` on a local pin changes nothing and prints the reminder otherwise (scenarios "Local pin at release time", "Reminder after preparation")
- [x] 4.2 Update `README.md` (how a release is prepared), SPEC-005 sections 4.3 and 4.4 where design D2 to D5 settled them, and `CLAUDE.md` commands if needed; verify with `openspec validate --all --strict`

## 5. Release commit and final checks

- [x] 5.1 Run `make release-prep VERSION=0.1.0`, commit the result as the release commit, then run `openspec validate add-release-tooling --strict`, `openspec validate --all --strict` and `make check`, and confirm `git status --porcelain` is empty and `git tag` lists no tag

## Workflow follow-up

- Verify the change, archive it, run `make check`, and ask the owner to approve the merge into `master`; the owner then tags `v0.1.0`.
