# ADR-M006: A root Makefile beside the mise tasks, amending ADR-M002

- Status: Accepted
- Date: 2026-12-14
- Amends: ADR-M002 (option B, the root Makefile, is added beside the mise tasks instead of being kept as a fallback only)

## Context

ADR-M002 chose mise monorepo tasks plus each language's own tools, and kept a root Makefile (its option B) only as the fallback if mise's experimental monorepo tasks changed incompatibly. Each component already has a Makefile, and the repository's habits are make targets: CI calls them one by one, the READMEs and CONTRIBUTING name them, and `make -C <component> <target>` works with no tool beyond make.

A root Makefile cannot include the component Makefiles. They collide on target names (every component but docs defines `check`; four define `build`, `lint` or `help`; three define `test`), and each assumes its own directory as the working directory.

## Options

**A. Keep ADR-M002 as it is.** mise tasks only; `make -C <component> <target>` from the root for anything else.

**B. A root Makefile that restates each component's targets.** One root target per component target. Every new component target needs a root edit, and the two lists drift.

**C. A root Makefile that delegates by pattern.** `make <target>-<component>` runs `make -C <component> <target>`, for any target, with a few aggregates and a guarded release mapping.

## Decision

Option C (owner decision, 2026-12-14). The root `Makefile` defines no build steps of its own:

- `make <target>-<component>` runs `make -C <component> <target>` for `server`, `sdk`, `web`, `deploy` and `docs`; `charts` is an alias for `deploy`.
- `make check`, `build`, `test` and `lint` run that target in every component whose Makefile defines it. docs has no `check` target, so `check-docs` runs the list its CI job runs (`test lint build sync-check erd-check`).
- `make release-<component>` runs that component's local dry run only (server `release-snapshot`, sdk `release-files`, web `ci-release`, deploy `ci-release`); docs refuses. Publishing stays in the release workflows. A plain `make release-deploy` can therefore never reach deploy's publishing `release` target.
- GNU make 3.81 compatible, so it runs with the make macOS ships.

The mise tasks of ADR-M002 stay unchanged, and so do the component Makefiles, which remain the source of every target.

## Consequences

- Two root entry points call the same component targets: `mise run check` and `make check`. Neither installs dependencies; on a fresh clone run `make install-web` and `make tools-deploy` (or `mise run check`, whose web and docs tasks install first).
- `scripts/root-makefile.test.sh`, run by `ci.yml`, checks every delegation with a stubbed `$(MAKE)`. It also fails when a component Makefile gains or loses one of the aggregated targets, so the root lists cannot drift silently.
- If mise monorepo tasks change incompatibly, the root Makefile already covers what ADR-M002's fallback described.
