# Tasks

## 1. Triggers on staging and master

- [x] 1.1 Rename `TestCIRunsOnlyForMaster` to `TestCIRunsForStagingAndMaster` in `tools/sdktool/repocheck/workflow_shape_test.go` (scenarios "Pull request to staging", "Pull request to master", "Push to staging", "Push to another branch without a pull request"), expecting exactly `push` and `pull_request` with branches `[staging, master]`; verify it fails with `cd tools/sdktool && go test -run TestCIRuns ./repocheck`
- [x] 1.2 Set both triggers in `.github/workflows/ci.yml` to `[staging, master]` (design D1); verify with `cd tools/sdktool && go test -run TestCIRuns ./repocheck`

## 2. Branch flow check

- [x] 2.1 Add the table test `tools/sdktool/internal/branchflow/branchflow_test.go` (scenarios "Feature branch targets master", "Staging promoted to master", "Feature branch targets staging", "No pull request to judge"); verify it fails with `cd tools/sdktool && go test ./internal/branchflow`
- [x] 2.2 Implement `tools/sdktool/internal/branchflow/branchflow.go` (design D2); verify with `cd tools/sdktool && go test ./internal/branchflow`
- [x] 2.3 Add `TestBranchCheckRejectsAFeatureBranchIntoMaster` to `tools/sdktool/main_test.go`: `branch-check --base master --head add-feature` exits 1 with the stderr line naming `add-feature -> master`, and a missing flag is a usage error with exit 2; verify it fails with `cd tools/sdktool && go test -run TestBranchCheck .`
- [x] 2.4 Register the subcommand `branch-check` in `tools/sdktool/main.go`; verify with `cd tools/sdktool && go test -run TestBranchCheck .`
- [x] 2.5 Add `branch-check` to the `Makefile` as the first entry of `CHECK_TARGETS`, reading `BASE_REF` and `HEAD_REF` through the shell, and the first CI job `branch-flow` in `.github/workflows/ci.yml` with the two refs in step `env` (design D2); verify with `cd tools/sdktool && go test ./repocheck` (CI parity) and `make branch-check`, `make branch-check BASE_REF=master HEAD_REF=add-feature` (exits 2 from make after sdktool exits 1) and `make branch-check BASE_REF=master HEAD_REF=staging`

## 3. Decision and documents

- [x] 3.1 Add `docs/adr/0019-staging-branch-before-master.md` (status Proposed) and its row in `docs/adr/README.md` (design D3); verify by reading the index row and the file
- [x] 3.2 Update `CLAUDE.md` (hard rule on branches, milestones line, owner approval) and `openspec/config.yaml` (context line, apply guidance) for the flow (design D4); verify with `grep -n staging CLAUDE.md openspec/config.yaml`
- [x] 3.3 Update SPEC-005 section 1 and section 4.5 (triggers, `branch-flow` row); verify with `grep -n staging docs/specs/SPEC-005-release-tooling-and-ci.md`

## 4. Integration checks

- [x] 4.1 `openspec validate add-staging-branch --strict` and `openspec validate --all --strict` pass
- [x] 4.2 `make check` passes, and `git status --porcelain` shows no change after it

## Workflow follow-up

- Run `/opsx:verify add-staging-branch`, then archive the change on this branch.
- Create the `staging` branch from `master`; merge this change into `staging`, then promote `staging` to `master`.
- Owner settings once the branches are on GitHub: `master` stays the default branch; required pull requests and CI checks on `staging` and `master`; only maintainers merge into `master`; after each promotion, fast-forward `staging` to `master`.
