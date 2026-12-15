# ADR-M007: The docs site is built from the repository and blocks nothing else, amending ADR-M003, ADR-M005 and ADR-M006

- Status: Accepted, amended by ADR-M008 and ADR-M009 (the site is built on every run of `ci.yml` after `ci-ok`, and deployed from `master`; the sync and its link check read the files on disk, not a commit)
- Date: 2026-12-14
- Amends: ADR-M003 (releases no longer end with a docs sync commit), ADR-M005 (the docs column of the path table, the docs step of the contract workflow, and the docs follow-ups in the change table), ADR-M006 (the list `check-docs` runs)
- Amended by: ADR-M008 (`docs-pages.yml` deploys on a daily schedule or by hand, not after each release-please run; `ci.yml` no longer builds the site on pushes to `master`, only on pull requests that change its own inputs)

## Context

The docs site reads the other components: the server's spec, config and schemas, the SDK's metadata, the release tags. Until now it committed what it read (`make -C docs sync`, `make -C docs erd`), pinned its links to GitHub to the last commit of those paths, and drift-checked both in CI (`sync-check`, `erd-check`, `docs/sync-paths.txt`). So any pull request that changed a path the site reads had to carry a docs sync commit, or the required `ci-ok` failed.

In the first releases from the monorepo that blocked:
- the web release pull request;
- the chart bump pull requests, which needed their own sync commits;
- every Dependabot pull request on those paths;
- the order of merges, because each release tag made the committed release list stale.

It also made the release jobs install the docs toolchain and commit docs syncs. Building documentation and Pages has nothing to do with building the images and packaging the software.

## Options

**A. Keep the committed sync and automate the sync commits** (workflows that add them to Dependabot and release-please pull requests). It keeps reviewable diffs of the synced data. But it adds privileged workflows that push to pull request branches, and it keeps the merge-order rules.

**B. Generate the site's data when the site is built, and commit none of it.** Nothing to drift, nothing to commit, and no other component's change waits on the docs.

## Decision

Option B (owner decision, 2026-12-14; migration deviation DEV-56):

- **Build time:** `make -C docs build` (and `dev`, `test`) runs `sync` and `erd` first. The reference pages, `src/data/*`, `public/openapi/*` are generated at build time and are git-ignored. `sync-check`, `erd-check` and `sync-paths.txt` are removed.
- **Links:** hand-written pages link to `blob/master/` and `tree/master/` (owner's choice over commit permalinks rewritten at build). The sync fails when such a link names a path that does not exist at the commit it reads.
- **CI:** `scripts/ci-paths.sh` runs the docs workflow only for `docs/**` and the root pnpm files (docs is a workspace member), and for the root tooling changes that run everything. `contract.yml` has no docs job. `ci.yml` also builds the site on every push to master, with a read-only token.
- **Releases and deploys:** `release.yml` has no docs steps. The site is deployed by `docs-pages.yml`, after each release-please run on master, so it includes the tags that run created.

## Consequences

- No pull request outside the docs site needs a docs commit, and no release job depends on the docs.
- A change elsewhere that the docs cannot render is found when the site is next built on master. Examples: an API change before the SDK is regenerated, a moved file a page links to, a new API tag without a page. It then stops only the Pages deploy. Fix it in a docs pull request.
- Links in hand-written pages follow master; they are not frozen to a commit.
- The docs build needs the full history and the tags (`releases.json` reads the tags merged into HEAD).
- Reviewers no longer see synced data in pull request diffs.
