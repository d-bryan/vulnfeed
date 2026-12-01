# Proposal

## Why

The owner wants pnpm instead of npm as the JavaScript package manager. The switch also closes a drift review finding (2026-12-01, high): the two TypeScript build gates run `npm install --no-package-lock` against the caret ranges of the generated `package.json` files, so their build dependencies float between runs, against CLAUDE.md "Pin everything". Follow-up to milestone M2 (`add-sdk-generation`, which created capability `sdk-build-gates`).

## What Changes

- pnpm 12.22.0 (released 2026-11-17) is pinned in `tools/versions.env`, `mise.toml` and the root `package.json` `packageManager` field, and replaces npm and npx in the Makefile, `test/prism/with-mock.sh`, the TypeScript integration tests, `sdktool` (Spectral) and CI.
- A root pnpm workspace holds the two generated TypeScript SDKs, so one committed root `pnpm-lock.yaml` pins their build dependencies without a handwritten file inside `sdks/`. The gates install with `--frozen-lockfile` and fail when the lockfile does not match the generated `package.json`.
- The other JavaScript packages (`test/prism`, `tests/typescript-*`, `examples/typescript-*/kb-superseded`) keep a lockfile each: `pnpm-lock.yaml` imported from their `package-lock.json` (the same versions, except one patch release of `rollup` in the test packages, see design D2), with a small `pnpm-workspace.yaml` each that keeps them standalone and records which dependency install scripts stay off.
- One-off CLIs (OpenSpec, Spectral) run with `pnpm dlx` instead of `npx --yes`.
- ADR-0020 (Proposed) records the decision and amends ADR-0018 (Prism's lockfile becomes `pnpm-lock.yaml`).

Out of scope: pinning the OpenSpec and Spectral CLIs' own dependencies in a lockfile (they keep running as one-off downloads at a pinned version, as with npx); the remaining drift review items (a separate change); any change to the generated SDKs or their `package.json`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `sdk-build-gates`: adds the requirement "TypeScript gates install from the committed lockfile".

## Impact

New: `package.json`, `pnpm-workspace.yaml`, `pnpm-lock.yaml` at the root; `pnpm-lock.yaml` and `pnpm-workspace.yaml` in `test/prism`, `tests/typescript-*`, `examples/typescript-*/kb-superseded`; `docs/adr/0020-pnpm-instead-of-npm.md`. Removed: five `package-lock.json` files and `examples/typescript-angular/kb-superseded/.npmrc`. Changed: `Makefile`, `mise.toml`, `tools/versions.env`, `.github/workflows/ci.yml`, `test/prism/with-mock.sh`, `tests/typescript-*/integration/integration.test.ts`, `tools/sdktool/internal/subset/subset.go` and the repocheck tests, SPEC-003 sections 4.1 and 4.3, `docs/PROJECT_STRUCTURE.md`, `DEPENDENCIES.md`, `CLAUDE.md`. Design references: SPEC-003 section 4.1, SPEC-005 section 4.1, ADR-0018.
