# vulnfeed-docs

A static docs site (Astro Starlight) that explains how the four vulnfeed repos fit together: `vulnfeed` (Go server), `vulnfeed-sdk` (generated SDKs), `vulnfeed-client` (React/Vite demo) and `vulnfeed-charts` (Helm, kind, Tilt). It is written for hiring managers and engineers.

The authored pages live in `src/content/docs/`. The reference pages under `src/content/docs/reference/` are synced from each repo's `origin/master`.

## Setup

```sh
mise install && pnpm install
```

`mise` pins node, pnpm and actionlint (see `mise.toml`). The tools come from mise, so either activate mise in your shell or prefix commands with `mise exec --`, for example `mise exec -- make dev`.

`make sync` needs the four source repos checked out as siblings of this repo (`../vulnfeed`, `../vulnfeed-sdk`, `../vulnfeed-client`, `../vulnfeed-charts`), or `VF_ROOT` set to their parent directory.

## Commands

| Command | What it does |
| --- | --- |
| `make dev` | Start the dev server. |
| `make build` | Build the site into `dist/`. |
| `make preview` | Serve the built site. |
| `make sync` | Refresh the reference pages from the sibling repos. |
| `make sync-check` | Fail if the committed reference pages are stale. |
| `make test` | Run the unit tests (sync, copy rules, tokens, provenance pins). The copy rules gate the authored pages. |
| `make test-site` | Run the checks on the built site. Run `make build` first, since they read `dist/`. |
| `make examples-check` | Compile every SDK example in `examples/` against the SDK at its synced commit (TypeScript, Angular, Go, Java and Python). Local only, because CI does not install the toolchains. Run `MISE_ENV=examples mise install` once first. `LANG=<group>` runs one group, for example `make examples-check LANG=go`. |
| `make lint` | Lint the workflow with actionlint. |

## Rules

- Never edit `src/content/docs/reference/`. It is generated; refresh it with `make sync` and check it with `make sync-check`. CI never runs the sync, it builds the committed content.
- Authored pages link their GitHub sources pinned to the commit each repo was synced from. After `make sync` moves a repo, `make test` flags every authored link that still pins the old SHA: recheck that copy against the new source, then update the links.
- The look comes from `obsidian-portfolio-design-system/`, which is read only. `DESIGN.md` there is the authority.
- The site is served under the `/vulnfeed-docs` base, and internal links include it. The base is set in `astro.config.mjs` and mirrored in `scripts/sync-manifest.json`; a test keeps the two equal, so change both together.

## Publishing

`.github/workflows/pages.yml` builds the site, runs the tests and pushes `dist/` to the `gh-pages` branch. It is written but not published: there is no remote, and nothing is pushed until all the vulnfeed repos are public.

### Before publishing

- [ ] GitHub rulesets exist on `vulnfeed` and `vulnfeed-client`. `system/branch-flow.md` describes them, and GitHub Free allows no rulesets on private repos, so they can only be created once the repos are public.
- [ ] The "images on `ghcr.io` are private" wording in `system/sdk.md` and `system/client.md` still matches the packages' actual visibility on GHCR.
- [ ] The first CI run shows `pnpm` on PATH after `jdx/mise-action`.
- [ ] The repo's Pages source is set to the `gh-pages` branch.
- [ ] Signed out, an anonymous reader can open the provenance links (the pinned `github.com/d-bryan/...` links) and run the HTTPS clones on the getting-started pages.
- [ ] The owner has reviewed all the copy written for the site.

## Upgrading Starlight

`@astrojs/starlight` is pinned, and parts of the skin lean on its internals, which a minor release can rename. After an upgrade, check these and rerun `make build` and `make test-site`:

- Selectors and attributes in `src/styles/obsidian-starlight.css` and the overrides: `.content-panel:has(> .sl-container:empty)`, `.content-panel:has(.ob-home)`, `.header .right-group`, `.social-icons:empty`, `.main-pane` (in `PageTitle.astro`), and the `data-has-sidebar` attribute (also in `SiteTitle.astro`). The same file also restyles `.sl-menu-button`, `.sl-badge`, `.sidebar-pane`, `starlight-toc`, `.starlight-aside` and the `--sl-*` variables.
- The `starlight-theme` localStorage key and its values, which `ThemeSelect.astro` reads and writes.
- The four component overrides in `src/components/overrides/`: `Head`, `PageTitle`, `SiteTitle` and `ThemeSelect`. `Head` and `PageTitle` wrap Starlight's own components and read `Astro.locals.starlightRoute`.
- The reference-diagram legibility script in `PageTitle.astro`. It rides on the `PageTitle` override to reach reference pages only, and it reads astro-mermaid's `pre.mermaid[data-processed]` output.
