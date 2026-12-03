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
| `make test` | Run the sync script tests. |
| `make test-site` | Run the checks on the built site. Run `make build` first, since they read `dist/`. |
| `make lint` | Lint the workflow with actionlint. |

## Rules

- Never edit `src/content/docs/reference/`. It is generated; refresh it with `make sync` and check it with `make sync-check`. CI never runs the sync, it builds the committed content.
- The look comes from `obsidian-portfolio-design-system/`, which is read only. `DESIGN.md` there is the authority.
- The site is served under the `/vulnfeed-docs` base, and internal links include it. The base is set in `astro.config.mjs` and mirrored in `scripts/sync-manifest.json`; a test keeps the two equal, so change both together.

## Publishing

`.github/workflows/pages.yml` builds the site, runs the tests and pushes `dist/` to the `gh-pages` branch. It is written but not published: there is no remote, and nothing is pushed until all the vulnfeed repos are public. Then set the repo's Pages source to the `gh-pages` branch.
