# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this directory.

## What this directory is

`docs/` in the `d-bryan/vulnfeed` monorepo publishes one static docs site (Astro Starlight, skinned with the Obsidian design system, served from `gh-pages` at <https://d-bryan.github.io/vulnfeed/>) that explains how the monorepo's components fit together: `server/` (Go server), `sdk/` (generated SDKs), `web/` (React/Vite demo), `deploy/` (Helm charts, kind, Tilt). The root `README.md` has the component map. Audience: hiring managers and engineers.

The site lives in this directory: `src/` (pages, components, styles), `scripts/` (sync script, manifest, tests) and `astro.config.mjs`. Authored pages are in `src/content/docs/` (`system/`, `getting-started/`, `server/` and `sdk/`). `src/data/` and `public/openapi/` are generated: the sync writes `provenance`, `releases`, `api`, `sdk` and `schemas` JSON, `config.yaml` and the OpenAPI files, and `make erd` builds `db.json`, behind the Database pages, from the synced `src/data/schemas.json`. They are committed and never hand-edited. `examples/` holds the SDK snippets the SDK pages embed. Build output goes to `dist/`. The root `.github/workflows/docs.yml` (called from `ci.yml`) builds and checks it, and publishes it to `gh-pages` on every push to `master`; GitHub reads only the root `.github/`, so this directory has no workflows. The approved spec and plan are under `docs/superpowers/specs/` and `docs/superpowers/plans/`.

## Commands

Run through mise (`mise exec -- make <target>`) if the tools are not on your PATH. Run them from this directory, or with `make -C docs <target>` from the repository root.

- `make dev`: dev server.
- `make build`: build to `dist/`.
- `make preview`: serve the built site.
- `make sync`: refresh `src/data/{provenance,releases,api,sdk,schemas}.json`, `src/data/config.yaml` and `public/openapi/*` from `server/`, `sdk/`, `web/` and `deploy/` of the monorepo at `HEAD` (`--ref <ref>` for another commit). It also repoints the pinned GitHub links in the authored pages to the synced commit. `releases.json` holds each component's latest `vX.Y.Z` tag (`server/v*`, `sdk/v*`, `web/v*`, `charts/v*`) merged into `HEAD`, which the landing page badges read. It stops if the server's and the SDK's operations differ.
- `make sync-check`: fail if the committed synced output is stale. `provenance.json` and the pinned links name the last commit that touched the synced source paths, not `HEAD`, because a committed file cannot name its own commit. So an unrelated commit leaves the check green, a change to a synced source or a new release tag turns it red until the next `make sync`.
- `node scripts/repin-links.mjs --verify`: every pinned GitHub link in the authored pages names the commit in `src/data/provenance.json`, and its path exists there (`git cat-file -e`). `make sync` and `make sync-check` run the same check; `--legacy` was the one-time conversion of the links to the four old repositories.
- `make erd`: build `src/data/db.json` from the synced `src/data/schemas.json`; it fails when a template's header and the server's manifest disagree. `make erd-check` fails if `db.json` is stale.
- `make examples-check`: type-check or build every `examples/` snippet against the in-tree `sdk/` at `HEAD` (`git archive`, so commit SDK edits first). Local only; needs `MISE_ENV=examples mise install` once.
- `make test`: unit tests (sync, copy rules, tokens, provenance pins, and the 66-column limit, tab = 2, on lines in `examples/sdk/`, `examples/setup/` and `examples/patterns/`). The copy rules gate the authored pages, and after `make sync` the provenance-pins test flags authored pages that still link an old SHA.
- `make test-site`: tests on the built site; run `make build` first.
- `make lint`: actionlint on `../.github/workflows/docs.yml`.

Before upgrading `@astrojs/starlight`, read README § Upgrading Starlight: the skin depends on Starlight selectors, its `starlight-theme` localStorage key and four component overrides.

The site base is `/vulnfeed`, set in `astro.config.mjs` and mirrored in `scripts/sync-manifest.json`; change both together.

## Boundaries

The Claude Code guard blocks file-tool edits (Write and Edit) to `obsidian-portfolio-design-system/`. It does not see Bash, so never write there from the shell either.

- `obsidian-portfolio-design-system/` is read-only. Import its tokens, fonts and CSS; never copy or edit them. No React and no `components/bundle.js` at runtime.
- The other components (`server/`, `sdk/`, `web/`, `deploy/`) change in their own directories and flows, not from a docs change. Reference material is synced from a commit through `git show <commit>:<path>`, never from the working tree.
- Generated output (`src/data/`, `public/openapi/`, `sync-paths.txt`) is committed and never hand-edited. Treat it as a rule whether or not a Claude Code hook also blocks it.

## Conventions

- Pin exact dependency versions (no `^` or `~`) and commit the lockfile. Toolchain is pinned with mise.
- Site copy: draft with the `dylan-blog-voice` skill and follow the design system's content rules: first person, sentence case, no em/en dashes or `%` in long-form prose, date ranges as "2023 to 2026", no emoji.
- For styling and components, use the `obsidian-design` skill.

## Git

- Branch, commit and merge rules are the monorepo's: see the root `CLAUDE.md`. `master` is the trunk; there is no `main`.
- Conventional commits with the component as scope (`feat(docs):`, `fix(docs):`, `docs(docs):`, `chore(docs):`). Generated output goes in its own commit after the change that caused it.
- The remote is `github.com/d-bryan/vulnfeed`, and pushing to its `master` deploys the site. The owner pushes. Agents never push, add a remote, or change the GitHub repo.
