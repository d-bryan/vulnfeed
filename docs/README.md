# vulnfeed-docs

A static docs site (Astro Starlight) that explains how the four vulnfeed repos fit together: `vulnfeed` (Go server), `vulnfeed-sdk` (generated SDKs), `vulnfeed-client` (React/Vite demo) and `vulnfeed-charts` (Helm, kind, Tilt). It is written for hiring managers and engineers.

The authored pages live in `src/content/docs/`: `system/` and `getting-started/` explain how the repos fit together, `server/` is the server reference (feeds, routes, schemas, database, ingest config) and `sdk/` covers installing and calling the SDKs (overview, patterns, one page per tag of operations). The pages under `src/content/docs/reference/` are synced from each repo's `origin/master`.

`src/data/` and `public/openapi/` feed the `server/` and `sdk/` pages. They are generated and never hand-edited.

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
| `make sync` | Refresh the reference pages from the sibling repos. It also writes `src/data/{provenance,api,sdk}.json`, `src/data/config.yaml` and `public/openapi/*`, and stops if the server's and the SDK's operations differ. |
| `make sync-check` | Fail if any of the synced output is stale. |
| `make erd` | Regenerate `src/data/db.json` from the schema dump in `data/`. |
| `make erd-check` | Fail if `src/data/db.json` is stale. |
| `make test` | Run the unit tests (sync, copy rules, tokens, provenance pins, examples coverage and the 66-column limit on example lines). The copy rules gate the authored pages. |
| `make test-site` | Run the checks on the built site. Run `make build` first, since they read `dist/`. |
| `make examples-check` | Compile every SDK example in `examples/` (TypeScript, Angular, Go, Java and Python), archiving the SDK at the commit pinned in `src/data/provenance.json` with `git archive`. It needs the sibling `../vulnfeed-sdk` checkout to contain that commit. If `origin/master` has moved past the pin it prints a note and still checks the pin; if the commit is missing it stops and tells you to fetch. Local only, because CI does not install the toolchains or `examples/node_modules`. Run `MISE_ENV=examples mise install` once first; the pins are in `mise.examples.toml`. `LANG=<group>` runs one group, for example `make examples-check LANG=go`. Angular is checked with `tsc` and `experimentalDecorators` against the archived SDK source; component templates are not type-checked. |
| `make lint` | Lint the workflow with actionlint. |

## Rules

- Never edit `src/content/docs/reference/`, `src/data/` or `public/openapi/`. They are generated: refresh them with `make sync` (and `make erd` for `src/data/db.json`) and check them with `make sync-check` and `make erd-check`. CI never runs the sync, it builds the committed content.
- `data/vulnfeed-db-schema.sql` is the one hand-supplied input: a schema-only dump of a full ingest. `data/README.md` says where it came from and how to refresh it. Do not edit the dump by hand.
- Every line in `examples/sdk/`, `examples/setup/` and `examples/patterns/` is at most 66 columns (tab = 2), the rendered code width. `make test` enforces it. `examples/package.json` has its own lockfile.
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
- [ ] Once this repo has a remote, link `data/vulnfeed-db-schema.sql` and `data/README.md` from the Database overview. They are cited by name only today.
- [ ] The vulnfeed OpenAPI document has no top-level schema descriptions, so each schema's summary line on the Schemas page shows only its name, until the server adds doc tags upstream. Property descriptions do render.
- [ ] Resolve each "I have not run it" hedge on the SDK pages, by running the step or keeping the wording:
  - `sdk/overview.mdx`: the `pnpm add` of a local tarball (checked on a dummy package only), the Angular `npm link` route, and the README's `npm install` and `npm run build` route in the Angular folder. None was run against the SDK.
  - `sdk/patterns/service.mdx`: both versions ran against a stub server, not a loaded vulnfeed.
  - `sdk/patterns/ui-component.mdx`: the component is type-checked but was not rendered in a browser.
- [ ] The owner has reviewed all the copy written for the site.

## Upgrading Starlight

`@astrojs/starlight` is pinned, and parts of the skin lean on its internals, which a minor release can rename. After an upgrade, check these and rerun `make build` and `make test-site`:

- Selectors and attributes in `src/styles/obsidian-starlight.css` and the overrides: `.content-panel:has(> .sl-container:empty)`, `.content-panel:has(.ob-home)`, `.header .right-group`, `.social-icons:empty`, `.main-pane` (in `PageTitle.astro`), and the `data-has-sidebar` attribute (also in `SiteTitle.astro`). The same file also restyles `.sl-menu-button`, `.sl-badge`, `.sidebar-pane`, `starlight-toc`, `.starlight-aside` and the `--sl-*` variables.
- The `starlight-theme` localStorage key and its values, which `ThemeSelect.astro` reads and writes.
- The four component overrides in `src/components/overrides/`: `Head`, `PageTitle`, `SiteTitle` and `ThemeSelect`. `Head` and `PageTitle` wrap Starlight's own components and read `Astro.locals.starlightRoute`.
- The reference-diagram legibility script in `PageTitle.astro`. It rides on the `PageTitle` override to reach reference pages only, and it reads astro-mermaid's `pre.mermaid[data-processed]` output.
