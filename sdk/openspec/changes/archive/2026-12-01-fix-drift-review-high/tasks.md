# Tasks

## 1. Go formatting is checked

- [x] 1.1 Add `TestGolangciEnablesGofmt` to `tools/sdktool/repocheck/spec005_test.go` (requirement "Go code is formatted"); verify it fails without `tools/sdktool/.golangci.yml` with `cd tools/sdktool && go test -run TestGolangci ./repocheck`
- [x] 1.2 Add `tools/sdktool/.golangci.yml` (design D1) and confirm scenario "Unformatted file": `make sdktool-check` exits non-zero naming `internal/intake/check30.go:83` and `gofmt`
- [x] 1.3 Format `tools/sdktool/internal/intake/check30.go` with `gofmt -w` (scenario "Formatted tree"); verify with `make sdktool-check` passing and `gofmt -l tools/sdktool` printing nothing

## 2. SPEC-005 is complete and correct

- [x] 2.1 Add `TestSpec005NamesEveryPinSubcommandAndJob` to `tools/sdktool/repocheck/spec005_test.go` (scenarios "New pinned tool", "New CI job", "Reference in step with the tooling"; design D4) with a unit test of its section matching on a small in-memory document; verify it fails on the current SPEC-005 with `cd tools/sdktool && go test -run TestSpec005 ./repocheck`, naming the missing keys, subcommands and jobs
- [x] 2.2 Rewrite SPEC-005 section 4.1 as a key table (design D2); verify the 4.1 part of the test passes
- [x] 2.3 Update SPEC-005 section 4.2 and its notes (design D3); verify the 4.2 part of the test passes
- [x] 2.4 Rewrite SPEC-005 section 4.5 from `.github/workflows/ci.yml`, and correct the Related line and section 2 (design D3); verify with `cd tools/sdktool && go test -run TestSpec005 ./repocheck` passing
- [x] 2.5 Note `tools/sdktool/.golangci.yml` in `docs/PROJECT_STRUCTURE.md`; verify with `grep -n golangci docs/PROJECT_STRUCTURE.md`

## 3. Integration checks

- [x] 3.1 `openspec validate fix-drift-review-high --strict` and `openspec validate --all --strict` pass
- [x] 3.2 `make check` passes, and `git status --porcelain` shows no change after it

## Workflow follow-up

- Run `/opsx:verify fix-drift-review-high`, then archive the change on this branch.
- The owner approves before the branch is merged into `staging` (after `switch-to-pnpm`, which it is stacked on).
