# ADR-0020: pnpm instead of npm

- Status: Accepted, amended by ADR-0021 and ADR-0026
- Date: 2026-12-01
- Amends: ADR-0018

## Context

The owner chose pnpm as the JavaScript package manager. A drift review (2026-12-01) also found that the TypeScript build gates install the generated SDKs' build dependencies with `npm install --no-package-lock` against caret ranges, so those versions float between runs. The generated `sdks/typescript-*` directories cannot hold a handwritten lockfile, and the Angular test and example packages depend on the built `sdks/typescript-angular/dist`.

## Options

1. **npm, with a lockfile for the SDKs kept outside `sdks/`.** npm has no supported way to keep a project's lockfile in another directory.
2. **pnpm, one workspace for every JavaScript package.** Fails: a workspace member that depends on `file:sdks/typescript-angular/dist` cannot be resolved before the SDK is built.
3. **pnpm, a root workspace for the two generated SDKs and a standalone project for every other package.**

## Decision

Option 3 (`switch-to-pnpm`, 2026-12-01).

- pnpm 12.22.0 is pinned in `tools/versions.env`, `mise.toml` and the root `package.json` `packageManager`.
- The root `pnpm-workspace.yaml` lists `sdks/typescript-fetch` and `sdks/typescript-angular`. The root `pnpm-lock.yaml` pins their build dependencies. The gates install with `--frozen-lockfile`.
- The workspace hoists `tslib` publicly, because the generated Angular `package.json` does not declare it. It sets `verifyDepsBeforeRun: false`, so `pnpm run` never writes a lockfile into `sdks/`.
- `test/prism`, `tests/typescript-*` and `examples/typescript-*/kb-superseded` each keep a `pnpm-lock.yaml`, imported from their `package-lock.json`, and a `pnpm-workspace.yaml` that keeps them standalone. Dependency install scripts are off unless listed (`esbuild` and `@scarf/scarf` are listed as off).
- OpenSpec and Spectral run with `pnpm dlx` at their pinned versions.
- Amends ADR-0018: Prism is pinned by `test/prism/pnpm-lock.yaml` instead of `package-lock.json`.

## Consequences

- A generator upgrade that changes a generated `package.json` fails the TypeScript gates until the root lockfile is refreshed (`pnpm install --lockfile-only`) in the same change.
- npm is no longer called by any target, script or CI step. It still ships with Node.
- The Angular example no longer needs `.npmrc` `install-links=true`: pnpm installs a `file:` directory as a copy whose peers resolve in the consuming project.
