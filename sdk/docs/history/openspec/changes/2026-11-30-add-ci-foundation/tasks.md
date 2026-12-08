# Tasks

## 1. Repository files

- [x] 1.1 Add `LICENSE` (Apache License 2.0 text, unmodified), `VERSION` (`0.1.0` and a newline) and `.gitignore` (`build/`, `test/fixtures/*.dump`, `test/fixtures/snapshot.json`, `node_modules/`, `target/`, `dist/`, `.venv/`; design D8); verify with `cat VERSION` and `git check-ignore -v build/x node_modules/x`
- [x] 1.2 Add `tools/versions.env` with `OPENSPEC_VERSION=2.1.1` and the toolchain lines of `mise.toml` (`GO_VERSION`, `NODE_VERSION`, `JDK_VERSION`, `MAVEN_VERSION`, `PYTHON_VERSION`); verify every line parses as `KEY=value` with `make print-OPENSPEC_VERSION` once task 5.1 exists

## 2. sdktool skeleton and conventions

- [x] 2.1 Create `tools/sdktool/go.mod` (module `github.com/d-bryan/vulnfeed-sdk/tools/sdktool`, Go 1.27, `gopkg.in/yaml.v3`) and write `tools/sdktool/main_test.go` first: an unknown subcommand exits 2 with a usage line, `drift` and `workflow-lint` are dispatched; then `main.go` with the subcommand table (design D5); verify with `go test ./...` in `tools/sdktool`
- [x] 2.2 Write `tools/sdktool/internal/cli/cli_test.go` first: an error renders as exactly one stderr line `sdktool <subcommand>: <file>: <reason>` and exits 1 ("Tool errors name their cause", scenario "Missing input file" shape); then `internal/cli`; verify with `go test ./internal/cli`
- [x] 2.3 Add `tools/sdktool/internal/testutil/twice.go`, a helper that runs a subcommand twice on the same input and fails unless both outputs are byte identical ("Reproducible tool output"), with its own test; verify with `go test ./internal/testutil`

## 3. sdktool drift

- [x] 3.1 Write `tools/sdktool/internal/drift/drift_test.go` first, in a temporary git repository: a clean tree passes; an edited tracked file fails, prints its diff and names the path; a new untracked file fails and is named; two runs give identical output (scenarios "Hand edit to a generated file", "Generated files are current"); verify the tests fail before the implementation
- [x] 3.2 Implement `sdktool drift <path> [<path>]` per design D6; verify with `go test ./internal/drift`

## 4. sdktool workflow-lint

- [x] 4.1 Add fixtures under `tools/sdktool/testdata/workflowlint/`, each breaking one rule of design D7 exactly once (action by tag, `npm publish`, `git tag`, `gh release create`, a publishing action, `contents: write`, `runs-on: ubuntu-latest`) plus one clean workflow, and write `internal/workflowlint/workflowlint_test.go` asserting one finding per fixture naming the file, job and step (scenarios "Action referenced by tag", "Publish step added"); verify the tests fail first
- [x] 4.2 Implement `sdktool workflow-lint` (reads `.github/workflows/`, `-dir` flag for tests) per design D7; verify with `go test ./internal/workflowlint`

## 5. Makefile, pinned linters and the CI workflow

- [x] 5.1 Write the `Makefile`: `include tools/versions.env`, `ENGINE ?= podman`, `print-%`, `openspec-check` (`npx --yes @fission-ai/openspec@$(OPENSPEC_VERSION)` with `validate --all --strict` and `validate --archived`, then `sdktool workflow-lint`), `sdktool-check` (`go vet`, pinned `golangci-lint`, `go test ./...` in `tools/sdktool`), `CHECK_TARGETS := openspec-check sdktool-check` and `check: $(CHECK_TARGETS)`; verify `make print-ENGINE` prints `podman` (scenario "Local default") and `make openspec-check` passes
- [x] 5.2 Add `tools/golangci-lint/go.mod` and `go.sum` pinning golangci-lint as a Go tool (design D2); verify `go tool -modfile=tools/golangci-lint/go.mod golangci-lint version` prints the pinned version and `make sdktool-check` passes
- [x] 5.3 Write `.github/workflows/ci.yml` per design D3 and D4: triggers on push and pull request to `master` only, `permissions: contents: read`, `env: ENGINE: docker`, `runs-on: ubuntu-24.04`, jobs `openspec` and `sdktool`, each loading `tools/versions.env` into `$GITHUB_ENV` and calling only `make` targets, every action pinned by a full commit SHA looked up from its release with the tag in a comment; verify `sdktool workflow-lint` reports nothing
- [x] 5.4 Write `tools/sdktool/repocheck/ci_parity_test.go` first (the `make` targets of the CI jobs, in workflow order, equal `CHECK_TARGETS`; scenario "Local run before a pull request") and `tools/sdktool/repocheck/versions_test.go` (toolchain versions in `tools/versions.env` equal `mise.toml`), then make both pass; verify with `go test ./repocheck`

## 6. Documentation

- [x] 6.1 Update `README.md` (a "Checks" line: `make check` runs what CI runs), SPEC-005 section 4.2 (a `drift` row; `workflow-lint` row joined to the table) and section 4.5 (`ubuntu-24.04`, design D3), and `docs/PROJECT_STRUCTURE.md` (`tools/golangci-lint/`, `.gitignore`); verify with `grep -n ubuntu-latest docs/specs/SPEC-005-release-tooling-and-ci.md` returning nothing

## 7. Final checks

- [x] 7.1 Run `openspec validate add-ci-foundation --strict` and `make check`; verify both exit zero and `git status --porcelain` is empty afterwards

## Workflow follow-up

- Run `/opsx:verify add-ci-foundation`, then archive with `/opsx:archive add-ci-foundation` (capabilities `ci-pipeline` and `repo-tooling` move to `openspec/specs/`).
- The owner approves before the branch is merged into `master`.
- Once the GitHub remote exists, push `master`, confirm the first CI run is green, and make the `openspec` and `sdktool` jobs required checks.
