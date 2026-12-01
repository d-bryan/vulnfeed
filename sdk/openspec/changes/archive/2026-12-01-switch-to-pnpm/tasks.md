# Tasks

## 1. pnpm pinned

- [x] 1.1 Add `pnpm` to `miseKeys` in `tools/sdktool/repocheck/versions_test.go` and add `TestPackageManagerMatchesPnpmVersion` (root `package.json` `packageManager` equals `pnpm@$PNPM_VERSION`); verify both fail with `cd tools/sdktool && go test -run 'TestVersionsEnvMatchesMise|TestPackageManager' ./repocheck`
- [x] 1.2 Pin pnpm 12.22.0 in `tools/versions.env` (`PNPM_VERSION`), `mise.toml` and the root `package.json` (design D4); verify with the same command

## 2. SDK build gates from the root lockfile

- [x] 2.1 Add `TestTypeScriptGatesUseTheRootLockfile` to `tools/sdktool/repocheck/sdks_test.go` (scenarios "Locked versions", "No lockfile inside the generated SDK"): the root `pnpm-workspace.yaml` lists exactly the two TypeScript SDKs, the root `pnpm-lock.yaml` has an importer for each, no lockfile is tracked under `sdks/`, and the Makefile gates use `--frozen-lockfile` and no `npm`; verify it fails with `cd tools/sdktool && go test -run TestTypeScriptGates ./repocheck`
- [x] 2.2 Add the root `pnpm-workspace.yaml` (`publicHoistPattern: [tslib]`, `verifyDepsBeforeRun: false`), the root `pnpm-lock.yaml`, and change `build-typescript-fetch` and `build-typescript-angular` in the `Makefile` (design D1); verify with `cd tools/sdktool && go test -run TestTypeScriptGates ./repocheck` and `make build LANG=typescript-fetch` and `make build LANG=typescript-angular`, then `git status --porcelain sdks` is empty
- [x] 2.3 Scenario "Lockfile out of date": add a dependency to a scratch copy of the root `package.json` importer for `sdks/typescript-fetch` (by editing the generated manifest in a throwaway worktree only), run `make build LANG=typescript-fetch`, and confirm a non-zero exit naming `typescript-fetch` and an unchanged `pnpm-lock.yaml`; restore with `git checkout -- sdks`

## 3. Standalone JavaScript packages

- [x] 3.1 Change `TestPrismVersionMatchesPackageJSON` in `tools/sdktool/repocheck/prism_test.go` to require `test/prism/pnpm-lock.yaml` and no `package-lock.json`, and add `TestNoNpmLockfiles` (no tracked `package-lock.json` or `.npmrc`; every directory with a tracked `package.json` outside `sdks/` and the root has a `pnpm-lock.yaml` and a `pnpm-workspace.yaml`); verify both fail with `cd tools/sdktool && go test -run 'TestPrism|TestNoNpm' ./repocheck`
- [x] 3.2 Import `pnpm-lock.yaml` in `test/prism`, `tests/typescript-*` and `examples/typescript-*/kb-superseded`, add their `pnpm-workspace.yaml` files, delete the five `package-lock.json` files and the Angular example's `.npmrc` (design D2); verify with `cd tools/sdktool && go test ./repocheck` and `pnpm -C <dir> install --frozen-lockfile` exiting zero in each directory
- [x] 3.3 Switch the `test-unit-typescript-*`, `test-contract-typescript-*` and `test-integration-typescript-*` targets to pnpm, `test/prism/with-mock.sh` to `pnpm install --frozen-lockfile` keyed on `pnpm-lock.yaml`, and the two integration tests to `pnpm install --frozen-lockfile` for the example (design D2, D6); verify with `make test-unit LANG=typescript-angular`, `make test-unit LANG=typescript-fetch` and `make test-contract LANG=typescript-fetch`

## 4. One-off CLIs

- [x] 4.1 Change the expected Spectral command strings in `tools/sdktool/internal/subset/subset_test.go`, `internal/intake/validate_test.go` and `internal/pin/pin_test.go` to `pnpm dlx @stoplight/spectral-cli@6.17.1 lint`; verify they fail with `cd tools/sdktool && go test ./internal/subset ./internal/intake ./internal/pin`
- [x] 4.2 Run Spectral through `pnpm dlx` in `internal/subset/subset.go` and OpenSpec through `pnpm dlx` in the `Makefile` (design D3); verify with `cd tools/sdktool && go test ./...`, `make rules-check` and `make openspec-check`

## 5. CI

- [x] 5.1 Replace `actions/setup-node` and the `~/.npm` cache in jobs `openspec` and `spec` with `jdx/mise-action` installing `node pnpm` (design D5); verify with `build/sdktool workflow-lint` and `cd tools/sdktool && go test ./repocheck` (CI parity)

## 6. Decision and documents

- [x] 6.1 Add ADR-0020 and its row in `docs/adr/README.md`, and mark ADR-0018's index row as amended by ADR-0020; verify by reading both
- [x] 6.2 Update SPEC-003 sections 4.1 and 4.3, SPEC-005 section 4.1 (`PNPM_VERSION`), `docs/PROJECT_STRUCTURE.md` (root workspace and lockfiles), `DEPENDENCIES.md` (pnpm) and `CLAUDE.md` (`mise install` lists pnpm); verify with `git grep -n -P '\bnpm (install|ci|run)\b|\bnpx\b' -- ':!openspec/changes/archive' ':!docs/history' ':!docs/superpowers' ':!docs/m0-findings.md' ':!sdks' ':!docs/api'` printing nothing

## 7. Integration checks

- [x] 7.1 `openspec validate switch-to-pnpm --strict` and `openspec validate --all --strict` pass
- [x] 7.2 `make check` passes, and `git status --porcelain` shows no change after it
- [x] 7.3 If the local fixture snapshot is available, `make test-integration LANG=typescript-angular` and `LANG=typescript-fetch` pass with `VULNFEED_FULL_PORT=18080`; otherwise record that they were not run

## Workflow follow-up

- Run `/opsx:verify switch-to-pnpm`, then archive the change on this branch.
- The owner approves before the branch is merged into `staging`.
