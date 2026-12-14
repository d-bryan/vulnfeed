# ADR-M002: No Bazel; mise monorepo tasks and each language's own tools

- Status: Accepted
- Date: 2026-12-14

## Context

The monorepo (ADR-M001) holds five small components on different stacks: Go (server, SDK tooling, Go SDK), Java with Maven and Python (SDK targets), Node with pnpm, React, Angular and Astro (client, TypeScript SDKs, docs), and Helm (charts). Each component already has a Makefile whose targets its CI calls one by one, and pins its tools with mise and per-tool Go module files.

A monorepo needs a way to run every component's checks from the root and to run only what a change affects.

## Options

**A. Bazel (or another hermetic build system such as Pants or Buck2).** Content-addressed caching and exact dependency graphs. It needs BUILD files and rules for every stack; Bazel's Angular and Astro support is thin and its Helm support is community-maintained. The gains come from caching at a scale this repository does not have (five components, one maintainer, CI runs measured in minutes), and every contributor would have to learn it.

**B. A root Makefile that delegates to the component Makefiles.** Works everywhere, but the root file restates each component's targets and the tool pins live elsewhere.

**C. mise monorepo tasks plus each language's tools.** The root `mise.toml` sets `monorepo_root = true` and lists the five components as `config_roots`; each component's `mise.toml` pins its tools and defines its tasks; `mise run check` runs every component's check with that component as the working directory. Go, pnpm, Maven, uv and Helm stay the build tools.

## Decision

Option C. A spike on the pinned mise version confirmed that `mise run check` from the root runs all five component checks, each in its own directory, and that `mise run //docs:check` and `mise run :check` inside a component work. Monorepo tasks are marked experimental in mise; the root `mise.toml` enables them with `[settings] experimental = true`.

- Component Makefiles stay the source of every check. The mise tasks call them; CI calls the same make targets.
- Selecting what to build is done by path rules in CI (ADR-M005), not by a build graph.
- Tool versions stay pinned per component, with the shared ones also at the root; `scripts/toolchain-check.sh` fails when two pins of the same tool disagree.

## Consequences

- No BUILD files and no remote cache. A full `mise run check` runs every component; CI runs only the affected ones.
- If mise monorepo tasks change incompatibly while experimental, the fallback is option B: a root Makefile with one target per component check. The component Makefiles do not change either way.
- Revisit if the repository grows to a size where CI time is dominated by work a cache would skip.
