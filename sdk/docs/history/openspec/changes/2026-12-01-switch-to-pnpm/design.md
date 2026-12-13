# Design

## Context

See proposal.md (Why). Today npm is used in four ways:
- **Build gates.** `npm install --no-package-lock` and `npm run build` inside the generated `sdks/typescript-*` (Makefile).
- **Tests.** `npm install` and `npx vitest` in `tests/typescript-*`. `npm ci` for Prism in `test/prism/with-mock.sh`. `npm install` for the examples inside the integration tests.
- **One-off CLIs.** `npx --yes` for OpenSpec (Makefile) and Spectral (`tools/sdktool/internal/subset/subset.go`).
- **CI.** `actions/setup-node` with a `~/.npm` cache in the jobs `openspec` and `spec`.

Five handwritten packages carry a `package-lock.json`, and the Angular example has `.npmrc` `install-links=true`. Without it, a link to `sdks/typescript-angular/dist` loads a second `@angular/core`, which fails with NG0203 (`docs/m0-findings.md` 8a).

A spike with pnpm 12.22.0 (2026-12-01) established the following:
1. A pnpm workspace cannot contain a package that depends on `file:sdks/typescript-angular/dist`. Even a filtered install resolves every member and stops when `dist` does not exist yet.
2. A lockfile shared through `--lockfile-dir` without a workspace keeps only the last project installed.
3. `pnpm run` and `pnpm exec` install dependencies first unless `verifyDepsBeforeRun` is false. In a generated SDK, that install wrote a `pnpm-lock.yaml` into `sdks/`.
4. Under pnpm's isolated `node_modules`, the generated Angular SDK fails to compile ("module 'tslib' cannot be found"). Its `package.json` does not declare `tslib`; npm's flat tree had hoisted it from `ng-packagr`. Publicly hoisting only `tslib` fixes it, and `ng-packagr` then lists `tslib` in `dist/package.json`.
5. pnpm 12 fails an install whose dependencies have install scripts nobody decided on (`ERR_PNPM_IGNORED_BUILDS`): `esbuild` (from vitest) and `@scarf/scarf` (from Prism, an install telemetry ping).
6. A `file:` install of the built Angular SDK into a standalone project copies it and resolves its Angular peers from that project. The Angular unit tests pass with a single `@angular/core`, so `install-links` is not needed.
7. `pnpm dlx` writes its progress to stderr; Spectral's stdout is the same as under `npx`.

## Goals / Non-Goals

**Goals:**
- Every JavaScript install in `make check` and CI is lockfile-frozen, and npm and npx are no longer called.
- The generated SDKs stay untouched: nothing handwritten under `sdks/`.

**Non-Goals:**
- Locking the transitive dependencies of the OpenSpec and Spectral CLIs (see Risks).
- Changing what any test checks.

## Decisions

### D1: A root workspace for the two generated SDKs only

The root `pnpm-workspace.yaml` lists `sdks/typescript-fetch` and `sdks/typescript-angular`. The root `package.json` is private and has only `packageManager: pnpm@12.22.0`. The root `pnpm-lock.yaml` therefore pins the SDK build dependencies; `sdks/` holds no lockfile (finding 2 rules out `--lockfile-dir`).

The workspace settings are:
- `publicHoistPattern: [tslib]` (finding 4). The other option, `nodeLinker: hoisted`, would give up pnpm's strictness for every package.
- `verifyDepsBeforeRun: false` (finding 3).

Gate commands:
- `pnpm install --frozen-lockfile --ignore-scripts --filter ./sdks/<target>`. `--ignore-scripts` skips the SDK's own `prepare: npm run build`.
- Then `pnpm -C sdks/<target> exec tsc --noEmit` (fetch only) and `pnpm -C sdks/<target> run build`.

When a generator upgrade changes a generated `package.json`, the frozen install fails and names the target. The fix is `pnpm install --lockfile-only` and committing the new lockfile in the same change.

### D2: Every other JavaScript package is its own pnpm project

`test/prism`, `tests/typescript-fetch`, `tests/typescript-angular` and the two examples cannot join the root workspace (finding 1; the Angular ones depend on `dist`). Each gets:
- **`pnpm-lock.yaml`:** made by `pnpm import` from its `package-lock.json`, then the `package-lock.json` is deleted. Found while applying: every resolved version stayed the same except `rollup` and its 26 `@rollup/rollup-<platform>` packages in `tests/typescript-*`, which went from 4.69.1 to 4.69.0. Both were released on 2026-11-29 and 2026-11-30. The unit, contract and integration tests pass on 4.69.0. Prism's and the examples' lockfiles are identical to the npm ones.
- **`pnpm-workspace.yaml`:** `packages: ['.']`, so pnpm treats the directory as its own root and never as an unlisted member of the root workspace. Where finding 5 applies, it also has `allowBuilds` with `false` for `esbuild` or `@scarf/scarf`, so the decision is explicit and the install exits zero. A comment states why.

Installs run `pnpm -C <dir> install --frozen-lockfile`. The Angular example's `.npmrc` is removed (finding 6).

### D3: One-off CLIs through `pnpm dlx`

- `OPENSPEC := pnpm dlx @fission-ai/openspec@$(OPENSPEC_VERSION)`.
- `subset.go` runs `pnpm dlx @stoplight/spectral-cli@<version> lint ...`, so `validate30`, `pin` and `rules-check` follow, and the command strings in their tests change.

Output parsing is unchanged (finding 7).

### D4: pnpm is pinned in three places, kept equal by tests

- `tools/versions.env` `PNPM_VERSION=12.22.0`.
- `mise.toml` `pnpm = "12.22.0"`, which gives local runs and the mise-based CI jobs pnpm.
- The root `package.json` `packageManager`. pnpm 12 also records its own binaries in the first document of `pnpm-lock.yaml`.

`repocheck` already keeps `mise.toml` equal to `versions.env` (`TestVersionsEnvMatchesMise`; `pnpm` joins `miseKeys`). A new check keeps `packageManager` equal to `pnpm@$PNPM_VERSION`. 12.22.0 is the newest release at least two weeks old (12.23.0 is from 2026-11-22).

### D5: CI

- Jobs `openspec` and `spec`: `actions/setup-node` and the `~/.npm` cache steps are replaced by `jdx/mise-action` (already pinned and used by `build` and `contract`) with `install_args: node pnpm`. It installs only those two tools from `mise.toml`.
- Jobs `build` and `contract` get pnpm from their existing full `mise.toml` install. Every `contract` target needs it for Prism.

No new third-party action is added.

### D6: Integration tests and Prism

- **Integration tests:** `tests/typescript-*/integration/integration.test.ts` install the example with `pnpm install --frozen-lockfile --silent` instead of `npm install`.
- **Prism:** `test/prism/with-mock.sh` installs with `pnpm install --frozen-lockfile` when `pnpm-lock.yaml` is newer than `node_modules`, and still starts Prism with `node .../dist/index.js`.

The integration suite is local only (ADR-0017), so its change is exercised by `make test-integration`, not by `make check`.

## Risks / Trade-offs

- [`pnpm dlx` resolves the CLIs' transitive dependencies on every run, as `npx --yes` did] → Unchanged exposure; locking them is a later option (root devDependencies run with `pnpm exec`), out of scope here.
- [A generated `package.json` that later declares `tslib` itself] → Harmless: the hoist pattern then hoists a declared dependency.
- [pnpm 12 is a major version line newer than most documentation] → Every gate, unit test and contract test runs under it in `make check`; the spike covered both SDK builds and the Angular single-instance case.
- [Lockfile churn when the generator changes an SDK `package.json`] → The frozen install fails loudly, and the fix is one command (D1).
