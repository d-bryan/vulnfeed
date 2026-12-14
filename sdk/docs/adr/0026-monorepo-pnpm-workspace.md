# ADR-0026: One pnpm workspace for the monorepo, amending ADR-0020

- Status: Accepted
- Date: 2026-12-13
- Amends: ADR-0020 (the root workspace is the monorepo's, and it also holds the SDK tooling package, `web` and `docs`)

## Context

ADR-0020 put the two generated TypeScript SDKs in a pnpm workspace at the SDK repository's root, with that root's `pnpm-lock.yaml` pinning their build dependencies, and made every other JavaScript package its own pnpm project. In the monorepo the SDK is the `sdk/` directory beside `server/`, `web/`, `deploy/` and `docs/`. The web client depended on the SDK through a `pnpm pack` tarball vendored into its own tree (`web/vendor/`), and `web` and `docs` each had their own lockfile, so three lockfiles pinned overlapping dependency graphs and the web client could not use the SDK it was built beside.

pnpm finds the workspace from the nearest `pnpm-workspace.yaml` going up from the current directory, so a workspace file under `sdk/` and one at the repository root cannot both hold the generated SDKs.

## Options

1. **Keep the SDK workspace under `sdk/`, and separate `web` and `docs` projects.** The web client keeps consuming the SDK as a vendored tarball refreshed by hand. Three lockfiles keep drifting apart.
2. **One workspace at the monorepo root** for the SDK tooling package, both generated TypeScript SDKs, `web` and `docs`, with one root `pnpm-lock.yaml`. The web client depends on the SDK with `workspace:*`.

## Decision

Option 2 (monorepo migration, MR-ROOT-030).

- The root `pnpm-workspace.yaml` lists `sdk`, `sdk/typescript-fetch`, `sdk/typescript-angular`, `web` and `docs`. The root `pnpm-lock.yaml` is the only lockfile for them. `sdk/pnpm-workspace.yaml` and the `sdk`, `web` and `docs` lockfiles are removed.
- ADR-0020's workspace settings carry over unchanged: `publicHoistPattern: [tslib]` and `verifyDepsBeforeRun: false`. Dependency build scripts stay off, with `esbuild` and `@parcel/watcher` listed as off (`allowBuilds`), because the merged graph includes both and neither needs its install script.
- The TypeScript build gates still install with `--frozen-lockfile --ignore-scripts --filter ./<target>` from `sdk/`. pnpm resolves the filter from the current directory and the lockfile from the workspace root.
- These still keep their own `pnpm-lock.yaml` and a `pnpm-workspace.yaml` that keeps them standalone, as ADR-0020 set out: `test/prism`, `tests/typescript-*` and `examples/typescript-*/kb-superseded`. So does `docs/examples`, which `make -C docs examples-check` installs with `--ignore-workspace`.
- pnpm stays at 12.22.0, pinned in the root `mise.toml`, the root `package.json` `packageManager` and `tools/versions.env`.

## Consequences

- A generator upgrade that changes a generated `package.json` fails the TypeScript gates until the root lockfile is refreshed in the same change: `pnpm install --lockfile-only` at the repository root.
- Any change to the root `pnpm-lock.yaml` can affect `web`, `docs`, `docs/examples` and both TypeScript SDKs, so their checks all run when it changes (monorepo peer-dependency rules).
- The web client builds against the SDK in the same commit; the vendored tarball and its refresh script go away with the web client's switch to `workspace:*`.
- The first root lockfile was built by merging the three component lockfiles and letting pnpm reconcile them, so no dependency version changed in the move.
