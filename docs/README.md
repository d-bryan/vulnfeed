# docs

The docs site of the vulnfeed monorepo (Astro Starlight). It explains how the components fit together: `server/` (Go server), `sdk/` (generated SDKs), `web/` (React/Vite demo) and `deploy/` (Helm charts, kind, Tilt). It is written for hiring managers and engineers. The root [`README.md`](../README.md) has the component map and the dependency graph.

The authored pages live in `src/content/docs/`: `system/` and `getting-started/` explain how the components fit together, `server/` is the server reference (feeds, routes, schemas, database, ingest config) and `sdk/` covers installing and calling the SDKs (overview, patterns, one page per tag of operations).

`src/data/` and `public/openapi/` feed the `server/` and `sdk/` pages. They are generated from the other components at build time, never committed and never hand-edited (they are git-ignored). The site has no checked-in copy of anything the other components own.

## Setup

```sh
mise trust && mise install && pnpm install
```

`mise` pins node, pnpm and actionlint (see `mise.toml`). The tools come from mise, so either activate mise in your shell or prefix commands with `mise exec --`, for example `mise exec -- make dev`.

A fresh clone builds with `pnpm install` and then `make build`: the build runs `make sync` and `make erd` first. `make sync` reads `server/`, `sdk/`, `web/` and `deploy/` of this repository as they are on disk, so it needs the checkout and its release tags (`releases.json` reads the tags merged into `HEAD`, so clone with full history and tags). An uncommitted edit in another component shows up at once. A file counts when git tracks it, or when it is untracked and not ignored, and it is still on disk. Without `node_modules`, `make sync` (and every target that runs it) stops and prints `pnpm install --frozen-lockfile --filter vulnfeed-docs...`, to run from the repository root. `REPO_ROOT` points it at another checkout.

## Commands

| Command | What it does |
| --- | --- |
| `make dev` | Generate the synced data (`make erd`), then start the dev server. |
| `make build` | Generate the synced data, then build the site into `dist/`. |
| `make preview` | Serve the built site. |
| `make sync` | Generate `src/data/{provenance,releases,api,sdk,schemas}.json`, `src/data/config.yaml` and `public/openapi/*` from the monorepo's components as they are on disk, uncommitted edits included. `provenance.json` is the SHA of `HEAD`, with no mark for an uncommitted edit, and `releases.json` is the highest plain `vX.Y.Z` tag merged into `HEAD`, for the landing page badge. It stops if the server's and the SDK's operations differ, and when a GitHub link in an authored page names a commit, a ref other than `master`, or a path that does not exist in the checkout (see Rules). Nothing it writes is committed. |
| `make erd` | Run `make sync`, then build `src/data/db.json` from the generated `src/data/schemas.json` (the server's schema templates). It fails when a template's header and the server's manifest disagree. |
| `make test` | Generate the synced data, then run the unit tests (sync, link check, copy rules, tokens, examples coverage and the 66-column limit on example lines). The copy rules gate the authored pages. |
| `make test-site` | Build the site, then run the checks on the built site, which read `dist/`. |
| `make examples-check` | Compile every SDK example in `examples/` (TypeScript, Angular, Go, Java and Python), checking them against the in-tree `sdk/` (`git archive HEAD sdk/<lang>` into a temp dir, so commit SDK changes first; it prints a note when `sdk/` has uncommitted changes). The Go examples import `github.com/d-bryan/vulnfeed/sdk/go`, which the temp module replaces with the unpacked `sdk/go`. `examples/` is not a workspace member: its install runs with `--ignore-workspace`. Local only, because CI does not install the toolchains or `examples/node_modules`. Run `MISE_ENV=examples mise install` once first; the pins are in `mise.examples.toml`. `LANG=<group>` runs one group, for example `make examples-check LANG=go`. Angular is checked with `tsc` and `experimentalDecorators` against the archived SDK source; component templates are not type-checked. |
| `make lint` | Lint the docs workflow, `../.github/workflows/docs.yml`, with actionlint. |

## Rules

- Never edit `src/data/` or `public/openapi/`, and never commit them: they are generated at build time by `make sync` and `make erd` and git-ignored (DEV-56). There is no drift check and no step to refresh them in a pull request; a change in `server/`, `sdk/`, `web/` or `deploy/` shows up on the next build.
- The Database pages come from the server's `schemas/` templates: `make sync` copies them into `src/data/schemas.json`, then `make erd` builds `src/data/db.json` from that file. `make build` runs both.
- Every line in `examples/sdk/`, `examples/setup/` and `examples/patterns/` is at most 66 columns (tab = 2), the rendered code width. `make test` enforces it. `examples/package.json` has its own lockfile.
- Authored pages link their GitHub sources on the branch, as `github.com/d-bryan/vulnfeed/blob/master/<component>/<path>` (or `tree/master/`), never pinned to a commit. `make sync` checks every such link against the checkout and fails the docs build, and only the docs build, when a link pins a commit or another ref or names a path that is gone (`scripts/lib/master-links.mjs`; the `linkCheck` section of `scripts/sync-manifest.json` names the pages). A link follows `master`, so recheck the copy beside it when its source changes.
- The look comes from `obsidian-portfolio-design-system/`, which is read only. `DESIGN.md` there is the authority.
- The site is served under the `/vulnfeed` base, and internal links include it. The base is set in `astro.config.mjs` and mirrored in `scripts/sync-manifest.json`; a test keeps the two equal, so change both together.

## Publishing

The site is live at <https://d-bryan.github.io/vulnfeed/>. The root `.github/workflows/docs.yml`, called by `ci.yml` after every other check has passed, builds the site and runs the checks (`make test lint build test-site`, which generates the synced data first) on every pull request and every push to `master`. The site build does not depend on the other components' CI, images or packaging. The `gh-pages` branch, which GitHub Pages serves, is pushed from `dist/` by the same workflow's `deploy` job, which runs on `master` only. To deploy by hand: `gh workflow run docs.yml --ref master`.

### Open items

Last checked on 2026-12-11.

- [ ] The vulnfeed OpenAPI document has no top-level schema descriptions (none of its 65 schemas at `4e8bc7d` has one), so each schema's summary line on the Schemas page shows only its name, until the server adds doc tags upstream. Property descriptions do render.
- [ ] The owner has reviewed all the copy written for the site.

## Upgrading Starlight

`@astrojs/starlight` is pinned, and parts of the skin lean on its internals, which a minor release can rename. After an upgrade, check these and rerun `make build` and `make test-site`:

- Selectors and attributes in `src/styles/obsidian-starlight.css` and the overrides: `.content-panel:has(> .sl-container:empty)`, `.content-panel:has(.ob-home)`, `.header .right-group`, `.social-icons:empty`, `.main-pane` (in `PageTitle.astro`), and the `data-has-sidebar` attribute (also in `SiteTitle.astro`). The same file also restyles `.sl-menu-button`, `.sl-badge`, `.sidebar-pane`, `starlight-toc`, `.starlight-aside` and the `--sl-*` variables.
- The code theme in `ec.config.mjs`. It colours words by TextMate scope, and the Shiki grammars Starlight brings in can rename one. `scripts/site-test/code-wells.test.mjs` checks the colours in each snippet language.
- The `starlight-theme` localStorage key and its values, which `ThemeSelect.astro` reads and writes.
- The four component overrides in `src/components/overrides/`: `Head`, `PageTitle`, `SiteTitle` and `ThemeSelect`. `Head` and `PageTitle` wrap Starlight's own components and read `Astro.locals.starlightRoute`.
- The database-diagram legibility script in `PageTitle.astro`. It rides on the `PageTitle` override to reach the database pages only, and it reads astro-mermaid's `pre.mermaid[data-processed]` output.

## License

Copyright 2026 Dylan Bryan. Licensed under the [Apache License, Version 2.0](LICENSE).
