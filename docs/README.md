# docs

The docs site of the vulnfeed monorepo (Astro Starlight). It explains how the components fit together: `server/` (Go server), `sdk/` (generated SDKs), `web/` (React/Vite demo) and `deploy/` (Helm charts, kind, Tilt). It is written for hiring managers and engineers. The root [`README.md`](../README.md) has the component map and the dependency graph.

The authored pages live in `src/content/docs/`: `system/` and `getting-started/` explain how the components fit together, `server/` is the server reference (feeds, routes, schemas, database, ingest config) and `sdk/` covers installing and calling the SDKs (overview, patterns, one page per tag of operations). The pages under `src/content/docs/reference/` are synced from this repository at `HEAD`.

`src/data/` and `public/openapi/` feed the `server/` and `sdk/` pages. They are generated and never hand-edited.

## Setup

```sh
mise trust && mise install && pnpm install
```

`mise` pins node, pnpm and actionlint (see `mise.toml`). The tools come from mise, so either activate mise in your shell or prefix commands with `mise exec --`, for example `mise exec -- make dev`.

`make sync` reads `server/`, `sdk/`, `web/` and `deploy/` of this repository through git, so it needs nothing beyond the checkout and its component tags (`releases.json` reads them). `REPO_ROOT` points it at another checkout.

## Commands

| Command | What it does |
| --- | --- |
| `make dev` | Start the dev server. |
| `make build` | Build the site into `dist/`. |
| `make preview` | Serve the built site. |
| `make sync` | Refresh the reference pages from the monorepo's components at `HEAD` (`--ref <ref>` for another commit). It also repoints the pinned GitHub links in the authored pages to the synced commit, and writes `src/data/{provenance,releases,api,sdk,schemas}.json`, `src/data/config.yaml` and `public/openapi/*` (`releases.json` is each component's latest `vX.Y.Z` tag, for the landing page badges), and stops if the server's and the SDK's operations differ. |
| `make sync-check` | Fail if any of the synced output is stale. `provenance.json` and the pinned links name the last commit that touched the synced source paths, so an unrelated commit does not turn the check red; a change to a synced source, or a new release tag, does until the next `make sync`. |
| `node scripts/repin-links.mjs --verify` | Check that every pinned GitHub link in the authored pages names the commit in `src/data/provenance.json` and that its path exists at that commit (`git cat-file -e`). `make sync` and `make sync-check` run the same check. |
| `make erd` | Build `src/data/db.json` from the synced `src/data/schemas.json` (the server's schema templates). It fails when a template's header and the server's manifest disagree. |
| `make erd-check` | Fail if `src/data/db.json` is stale. |
| `make test` | Run the unit tests (sync, copy rules, tokens, provenance pins, examples coverage and the 66-column limit on example lines). The copy rules gate the authored pages. |
| `make test-site` | Run the checks on the built site. Run `make build` first, since they read `dist/`. |
| `make examples-check` | Compile every SDK example in `examples/` (TypeScript, Angular, Go, Java and Python), checking them against the in-tree `sdk/` (`git archive HEAD sdk/<lang>` into a temp dir, so commit SDK changes first; it prints a note when `sdk/` has uncommitted changes). The Go examples import `github.com/d-bryan/vulnfeed/sdk/go`, which the temp module replaces with the unpacked `sdk/go`. `examples/` is not a workspace member: its install runs with `--ignore-workspace`. Local only, because CI does not install the toolchains or `examples/node_modules`. Run `MISE_ENV=examples mise install` once first; the pins are in `mise.examples.toml`. `LANG=<group>` runs one group, for example `make examples-check LANG=go`. Angular is checked with `tsc` and `experimentalDecorators` against the archived SDK source; component templates are not type-checked. |
| `make lint` | Lint `.github/workflows/*.yml` with actionlint. The files are passed explicitly because actionlint finds workflows from the git root, which is the monorepo root. |

## Rules

- Never edit `src/content/docs/reference/`, `src/data/` or `public/openapi/`. They are generated: refresh them with `make sync` (and `make erd` for `src/data/db.json`) and check them with `make sync-check` and `make erd-check`. CI never runs the sync, it builds the committed content.
- The Database pages come from the server's `schemas/` templates: `make sync` copies them into `src/data/schemas.json`, then `make erd` builds `src/data/db.json` from that file. Run both after the server's schemas change.
- Every line in `examples/sdk/`, `examples/setup/` and `examples/patterns/` is at most 66 columns (tab = 2), the rendered code width. `make test` enforces it. `examples/package.json` has its own lockfile.
- Authored pages link their GitHub sources pinned to the commit the sync used, as `github.com/d-bryan/vulnfeed/blob/<sha>/<component>/<path>`. `make sync` moves those links to the new commit; recheck the copy beside any link whose source changed. `make test` flags a link that pins another SHA.
- The look comes from `obsidian-portfolio-design-system/`, which is read only. `DESIGN.md` there is the authority.
- The site is served under the `/vulnfeed` base, and internal links include it. The base is set in `astro.config.mjs` and mirrored in `scripts/sync-manifest.json`; a test keeps the two equal, so change both together.

## Publishing

The site is live at <https://d-bryan.github.io/vulnfeed/>. On every push to `master`, `.github/workflows/pages.yml` (which moves to the monorepo's root workflows, the only place GitHub reads) builds the site, runs the tests and pushes `dist/` to the `gh-pages` branch, which GitHub Pages serves.

### Open items

Last checked on 2026-12-11.

- [ ] The vulnfeed OpenAPI document has no top-level schema descriptions (none of its 65 schemas at `4e8bc7d` has one), so each schema's summary line on the Schemas page shows only its name, until the server adds doc tags upstream. Property descriptions do render.
- [ ] The owner has reviewed all the copy written for the site.

## Upgrading Starlight

`@astrojs/starlight` is pinned, and parts of the skin lean on its internals, which a minor release can rename. After an upgrade, check these and rerun `make build` and `make test-site`:

- Selectors and attributes in `src/styles/obsidian-starlight.css` and the overrides: `.content-panel:has(> .sl-container:empty)`, `.content-panel:has(.ob-home)`, `.header .right-group`, `.social-icons:empty`, `.main-pane` (in `PageTitle.astro`), and the `data-has-sidebar` attribute (also in `SiteTitle.astro`). The same file also restyles `.sl-menu-button`, `.sl-badge`, `.sidebar-pane`, `starlight-toc`, `.starlight-aside` and the `--sl-*` variables.
- The `starlight-theme` localStorage key and its values, which `ThemeSelect.astro` reads and writes.
- The four component overrides in `src/components/overrides/`: `Head`, `PageTitle`, `SiteTitle` and `ThemeSelect`. `Head` and `PageTitle` wrap Starlight's own components and read `Astro.locals.starlightRoute`.
- The reference-diagram legibility script in `PageTitle.astro`. It rides on the `PageTitle` override to reach reference pages only, and it reads astro-mermaid's `pre.mermaid[data-processed]` output.

## License

Copyright 2026 Dylan Bryan. Licensed under the [Apache License, Version 2.0](LICENSE).
