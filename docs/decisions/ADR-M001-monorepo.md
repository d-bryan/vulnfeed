# ADR-M001: One monorepo for the five vulnfeed repositories

- Status: Accepted
- Date: 2026-12-14

## Context

vulnfeed was five repositories: the server (`d-bryan/vulnfeed`), the generated SDKs (`d-bryan/vulnfeed-sdk`), the React client (`d-bryan/vulnfeed-client`), the Helm charts and local stack (`d-bryan/vulnfeed-charts`) and the documentation site (`d-bryan/vulnfeed-docs`). One maintainer works on all of them.

They are coupled through the API contract and through published artifacts. The SDK pinned a server release and read its spec through `gh`; the client consumed the SDK as a vendored tarball and included the server's compose file from a sibling checkout; the charts pinned image digests by hand; the docs read every other repository from sibling checkouts. A change to the API therefore took at least four pull requests in four repositories, released in order, and CI checked each one alone: a contract change that broke a generator, a type in the client or a docs page was found only after the server was released.

## Options

**A. Keep five repositories (polyrepo).** Each repository keeps its own history, CI and release. Cross-repository changes stay sequential, and the sibling-checkout lookups stay (a variable naming the checkouts' root, paths derived from git's common directory, relative paths into a neighbouring clone, a vendored SDK tarball), with their failure mode: a stale sibling makes a check pass on code that is not the one being merged.

**B. An umbrella repository with git submodules.** One checkout holds all five at pinned commits. A cross-component change is still five commits in five repositories plus a submodule bump, CI still cannot test one pull request across components, and every clone and branch switch has to manage submodule state.

**C. One repository, full history imported.** Each repository becomes a top-level directory (`server/`, `sdk/`, `web/`, `deploy/`, `docs/`), its history imported with `git filter-repo` and its tags renamed into a per-component namespace. Components keep their own toolchains, Makefiles and checks.

## Decision

Option C, in the monorepo `d-bryan/vulnfeed`.

- The server moved into `server/` in place; the other four were imported with `git filter-repo --to-subdirectory-filter <dir> --tag-rename '':'<prefix>/'`, so every file keeps its history (`git log --follow`) and every old tag survives under a prefix (ADR-M003).
- Every cross-component reference is an in-repo path: the SDK reads `server/api/` (SDK ADR-0025), the client uses the SDK through the root pnpm workspace (SDK ADR-0026), the docs read the other directories, and the local stack and its compose files live in `deploy/`.
- Each component keeps its own tools and checks, run from its directory (`make check` and friends). The root adds mise monorepo tasks (ADR-M002), one pnpm workspace, root git hooks and Claude Code configuration, and one CI entry point that runs only what a change can affect (ADR-M005).
- Each releasable component (server, SDK, client, charts) still releases on its own, with its own version (ADR-M003). Published image and chart names do not change.

## Consequences

- One pull request can change the API, regenerate the SDKs, update the client, the charts and the docs, and CI checks all of it together (ADR-M005).
- The sibling-checkout lookups are gone; a grep for them is part of the final acceptance.
- The four other repositories are archived, with READMEs that point here. The docs site moves to `https://d-bryan.github.io/vulnfeed/`, with a redirect from the old URL.
- Commit history is one stream. Release-please reads only commits after its bootstrap commit, so the imported history does not reach any changelog (ADR-M003).
- Component ADRs stay where they are (`server/docs/`, `sdk/docs/adr/`, ...). Decisions that span components go in `docs/decisions/` as `ADR-Mnnn`.
