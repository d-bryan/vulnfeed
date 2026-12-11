# vulnfeed-docs

A static docs site (Astro Starlight) that explains how the four vulnfeed repos fit together: `vulnfeed` (Go server), `vulnfeed-sdk` (generated SDKs), `vulnfeed-client` (React/Vite demo) and `vulnfeed-charts` (Helm, kind, Tilt). It is written for hiring managers and engineers.

The authored pages live in `src/content/docs/`: `system/` and `getting-started/` explain how the repos fit together, `server/` is the server reference (feeds, routes, schemas, database, ingest config) and `sdk/` covers installing and calling the SDKs (overview, patterns, one page per tag of operations). The pages under `src/content/docs/reference/` are synced from each repo's `origin/master`.

`src/data/` and `public/openapi/` feed the `server/` and `sdk/` pages. They are generated and never hand-edited.

## Setup

```sh
mise trust && mise install && pnpm install
```

`mise` pins node, pnpm and actionlint (see `mise.toml`). The tools come from mise, so either activate mise in your shell or prefix commands with `mise exec --`, for example `mise exec -- make dev`.

`make sync` needs the four source repos checked out as siblings of this repo (`../vulnfeed`, `../vulnfeed-sdk`, `../vulnfeed-client`, `../vulnfeed-charts`), or `VF_ROOT` set to their parent directory.

## Commands

| Command | What it does |
| --- | --- |
| `make dev` | Start the dev server. |
| `make build` | Build the site into `dist/`. |
| `make preview` | Serve the built site. |
| `make sync` | Refresh the reference pages from the sibling repos. It also writes `src/data/{provenance,releases,api,sdk,schemas}.json`, `src/data/config.yaml` and `public/openapi/*` (`releases.json` is each repo's latest `vX.Y.Z` tag, for the landing page badges), and stops if the server's and the SDK's operations differ. |
| `make sync-check` | Fail if any of the synced output is stale. |
| `make erd` | Build `src/data/db.json` from the synced `src/data/schemas.json` (vulnfeed's schema templates). It fails when a template's header and vulnfeed's manifest disagree. |
| `make erd-check` | Fail if `src/data/db.json` is stale. |
| `make test` | Run the unit tests (sync, copy rules, tokens, provenance pins, examples coverage and the 66-column limit on example lines). The copy rules gate the authored pages. |
| `make test-site` | Run the checks on the built site. Run `make build` first, since they read `dist/`. |
| `make examples-check` | Compile every SDK example in `examples/` (TypeScript, Angular, Go, Java and Python), archiving the SDK at the commit pinned in `src/data/provenance.json` with `git archive`. It needs the sibling `../vulnfeed-sdk` checkout to contain that commit. If `origin/master` has moved past the pin it prints a note and still checks the pin; if the commit is missing it stops and tells you to fetch. Local only, because CI does not install the toolchains or `examples/node_modules`. Run `MISE_ENV=examples mise install` once first; the pins are in `mise.examples.toml`. `LANG=<group>` runs one group, for example `make examples-check LANG=go`. Angular is checked with `tsc` and `experimentalDecorators` against the archived SDK source; component templates are not type-checked. |
| `make lint` | Lint the workflow with actionlint. |

## Rules

- Never edit `src/content/docs/reference/`, `src/data/` or `public/openapi/`. They are generated: refresh them with `make sync` (and `make erd` for `src/data/db.json`) and check them with `make sync-check` and `make erd-check`. CI never runs the sync, it builds the committed content.
- The Database pages come from vulnfeed's `schemas/` templates: `make sync` copies them into `src/data/schemas.json`, then `make erd` builds `src/data/db.json` from that file. Run both after vulnfeed's schemas change.
- Every line in `examples/sdk/`, `examples/setup/` and `examples/patterns/` is at most 66 columns (tab = 2), the rendered code width. `make test` enforces it. `examples/package.json` has its own lockfile.
- Authored pages link their GitHub sources pinned to the commit each repo was synced from. After `make sync` moves a repo, `make test` flags every authored link that still pins the old SHA: recheck that copy against the new source, then update the links.
- The look comes from `obsidian-portfolio-design-system/`, which is read only. `DESIGN.md` there is the authority.
- The site is served under the `/vulnfeed-docs` base, and internal links include it. The base is set in `astro.config.mjs` and mirrored in `scripts/sync-manifest.json`; a test keeps the two equal, so change both together.

## Publishing

The site is live at <https://d-bryan.github.io/vulnfeed-docs/>. On every push to `master`, `.github/workflows/pages.yml` builds the site, runs the tests and pushes `dist/` to the `gh-pages` branch, which GitHub Pages serves.

### Open items

Last checked on 2026-12-10.

- [ ] None of the five vulnfeed repos has branch or tag rulesets yet. `system/branch-flow.md` describes the flow they should enforce.
- [ ] `system/sdk.md` says the server's images on `ghcr.io` are private, which is still true: GHCR refuses an anonymous pull token for `d-bryan/vulnfeed`. Change that line once the packages are public.
- [ ] The vulnfeed OpenAPI document has no top-level schema descriptions (none of its 65 schemas at `4e8bc7d` has one), so each schema's summary line on the Schemas page shows only its name, until the server adds doc tags upstream. Property descriptions do render.
- [ ] Resolve each "I have not run it" hedge, by running the step or keeping the wording:
  - `sdk/overview.mdx`: the `pnpm add` of a local tarball (checked on a dummy package only), the Angular `npm link` route, and the README's `npm install` and `npm run build` route in the Angular folder. None was run against the SDK.
  - `sdk/patterns/service.mdx`: both versions ran against a stub server, not a loaded vulnfeed.
  - `sdk/patterns/ui-component.mdx`: the component is type-checked but was not rendered in a browser.
  - `getting-started/client.md`: reading the export directory from the client stack on Linux.
- [ ] The owner has reviewed all the copy written for the site.

## Upgrading Starlight

`@astrojs/starlight` is pinned, and parts of the skin lean on its internals, which a minor release can rename. After an upgrade, check these and rerun `make build` and `make test-site`:

- Selectors and attributes in `src/styles/obsidian-starlight.css` and the overrides: `.content-panel:has(> .sl-container:empty)`, `.content-panel:has(.ob-home)`, `.header .right-group`, `.social-icons:empty`, `.main-pane` (in `PageTitle.astro`), and the `data-has-sidebar` attribute (also in `SiteTitle.astro`). The same file also restyles `.sl-menu-button`, `.sl-badge`, `.sidebar-pane`, `starlight-toc`, `.starlight-aside` and the `--sl-*` variables.
- The `starlight-theme` localStorage key and its values, which `ThemeSelect.astro` reads and writes.
- The four component overrides in `src/components/overrides/`: `Head`, `PageTitle`, `SiteTitle` and `ThemeSelect`. `Head` and `PageTitle` wrap Starlight's own components and read `Astro.locals.starlightRoute`.
- The reference-diagram legibility script in `PageTitle.astro`. It rides on the `PageTitle` override to reach reference pages only, and it reads astro-mermaid's `pre.mermaid[data-processed]` output.

## License

Copyright 2026 Dylan Bryan. Licensed under the [Apache License, Version 2.0](LICENSE).
