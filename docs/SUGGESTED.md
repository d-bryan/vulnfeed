# Evaluation: `vulnfeed-parent` umbrella repo (git submodules + GitHub Pages docs)

## Context

Four repos under `~/dev/claude/lab/vf/` form one system but are only connected through an
unwritten convention: they must be checked out as siblings. The ask is a parent repo that pins
them together as submodules and publishes one GitHub Pages site explaining what each does, how
they fit, and how to clone/build/run them. `vulnfeed-parent/` is currently an empty, non-git dir.
**Evaluation only, nothing was changed.**

## What exists today (verified)

| Repo | Role | Remote (all PRIVATE) | Default / tags |
|---|---|---|---|
| `vulnfeed` | Go server: `ingest` 4 sources into PostgreSQL 18, `serve` REST API, `spec` emits OpenAPI 3.1 + 3.0.3 | `d-bryan/vulnfeed` | master, `v0.1.0` |
| `vulnfeed-sdk` | SDKs generated from the pinned server's 3.0.3 spec (TS fetch, Angular, Go, Java, Python) + API reference HTML/AsciiDoc | `d-bryan/vulnfeed-sdk` | master, `v0.1.0` |
| `vulnfeed-client` | React 19/Vite demo of all 14 SDK operations; consumes the vendored `@d-bryan/vulnfeed-sdk-fetch` tarball | `d-bryan/vulnfeed-client` | master, **no tag** |
| `vulnfeed-charts` | Helm charts (server + client), kind-on-Podman + Tilt local stack | `d-bryan/vulnfeed-charts` | master, `v0.1.0` (local checkout is on `staging`) |

Dependency flow: `vulnfeed` → (OpenAPI spec) → `vulnfeed-sdk` → (fetch SDK tarball) → `vulnfeed-client`;
`vulnfeed-charts` builds images from `vulnfeed` + `vulnfeed-client` and runs SDK smoke checks from `vulnfeed-sdk`.

Hard-coded sibling coupling:
- `vulnfeed-client/compose.yaml` `include`s `../vulnfeed/deploy/compose.yaml`; reuses `../vulnfeed/deploy/.env`.
- `vulnfeed-client/package.json` `sdk:pack` packs from `../vulnfeed-sdk/sdks/typescript-fetch`.
- `vulnfeed-charts/Makefile:9` and `Tiltfile` `vf_root()` find siblings via
  `dirname(dirname(git rev-parse --git-common-dir))`, overridable by `VF_ROOT` / `VULNFEED_SRC` / `CLIENT_SRC` / `SDK_SRC`.

Existing docs worth surfacing, not copying: `vulnfeed/docs/architecture/` (10 docs, ADR-001..008,
Mermaid diagrams), `vulnfeed-sdk/docs/api/html/index.html` (generated API reference) and its compat
matrix, `vulnfeed-client/docs/screenshot.png`, and the per-repo READMEs (already good quick-starts).

## Verdict

It's feasible and a good fit. Putting the submodules at `vulnfeed-parent/<name>/` keeps them siblings,
so the client's `../vulnfeed` paths work unchanged. There are **two blockers** and a few design
choices.

### Blocker 1: everything is private, which collides with GitHub Pages
- Pages on a private repo needs GitHub Pro (I couldn't read the account plan via `gh`). **The site is
  public on the internet anyway**; only Enterprise Cloud offers access-controlled Pages.
- Readers without repo access can't `git clone --recurse-submodules`, so the "how to clone" guide only
  works for collaborators.
- The Pages build in Actions can't check out private submodules without a deploy key or
  fine-grained PAT secret. To avoid this, the first version doesn't build from submodule content.
- **Decision needed:** make the four repos (and the parent) public, or keep them private and accept a
  public site describing private code (needs Pro), or skip Pages and keep the docs in-repo only.

### Blocker 2: the charts repo can't find its siblings inside a submodule
In a submodule, `--git-common-dir` is `vulnfeed-parent/.git/modules/vulnfeed-charts`, so `dirname`×2
resolves to `vulnfeed-parent/.git`. `make up`, `make e2e`, `make sync` and `sync-check` would then fail
with "checkout not found".
- Fix in `vulnfeed-charts` (Makefile + Tiltfile `vf_root()`): try
  `git rev-parse --show-superproject-working-tree` first; if it's non-empty, that superproject
  directory is the root. Otherwise fall back to the current common-dir logic, which keeps standalone
  and worktree checkouts working. Ship it through the charts
  feature → staging → master flow, and add a `scripts/tests` case for it.
- Stopgap with no charts change: the parent Makefile passes `VF_ROOT=$(CURDIR)`. This only helps when
  you run from the parent, not after `cd vulnfeed-charts`.

## Recommended design

**Layout**
```
vulnfeed-parent/
  .gitmodules            # relative URLs, branch = master
  vulnfeed/ vulnfeed-sdk/ vulnfeed-client/ vulnfeed-charts/   (submodules)
  Makefile               # init / update / status / docs-serve / docs-build / up / e2e / down
  mise.toml              # pinned python (+ node only if needed); matches "pin everything" convention
  docs/                  # site source (MkDocs)
  mkdocs.yml
  requirements-docs.txt  # pinned with hashes (mkdocs-material, plugins)
  .github/workflows/pages.yml
  .github/dependabot.yml # package-ecosystem: gitsubmodule → PRs bumping pins
  README.md  CLAUDE.md
```

- **Relative submodule URLs** (`url = ../vulnfeed.git`) resolve against the parent's own remote, so
  SSH and HTTPS clones both work. Absolute `git@github.com:` URLs would break HTTPS/CI clones.
- **Pin to tagged `master` commits.** The pins act as a compatibility manifest (server v0.1.0 ↔
  SDK v0.1.0 ↔ charts v0.1.0). `vulnfeed-client` has no tag yet, so tag it `v0.1.0` first. Dependabot
  `gitsubmodule` opens pointer-bump PRs. A CI check could verify that the SDK's pinned `SERVER_TAG`
  matches the `vulnfeed` submodule's tag.
- **Docs generator: MkDocs + Material.** All source docs are Markdown with Mermaid (built-in support
  via `pymdownx.superfences`), it's simple to deploy, and the SDK repo already has Python tooling. Deploy
  with the official `actions/configure-pages` → `upload-pages-artifact` → `deploy-pages`, with
  `submodules: false` in checkout, and actions pinned by SHA to match the existing repos' practice.

**Site structure (`docs/`)**
1. `index.md`: what vulnfeed is, the four repos in one table, and the dependency diagram (Mermaid).
2. `architecture.md`: the data flow (feeds → ingest → PostgreSQL → serve → OpenAPI → SDKs → client → Helm),
   the contract-version story (`SERVER_TAG` / `SPEC_SHA256`), and links into `vulnfeed/docs/architecture` and ADRs.
3. `projects/{server,sdk,client,charts}.md`: one page each covering purpose, key commands and a link to that repo's
   README at the pinned commit. Summarize and link; don't copy, to avoid drift.
4. `getting-started/clone.md`: `git clone --recurse-submodules`, `make init`, prerequisites
   (Podman/Docker + Compose ≥2.20, mise; Go/Node/pnpm/Java/Python pinned per repo).
5. `getting-started/run.md`: three paths, smallest first:
   a) server only (`vulnfeed/deploy/compose.yaml`, `.env`, a small ingest, curl);
   b) server + client demo (`vulnfeed-client` compose, `make` targets);
   c) full stack on kind + Tilt (`make up` / `make e2e` from charts, via the parent Makefile).
6. `getting-started/sdk-examples.md`: the `kb-superseded` example in each language.
7. `compatibility.md`: the version matrix taken from the pins and the SDK compat table.
8. *(Phase 2)* embed the SDK's generated API reference (`vulnfeed-sdk/docs/api/html`). This needs
   submodule checkout in the Pages job, so it's public repos only, or a token secret.

**Parent Makefile** (thin delegation, no new logic): `init` (`git submodule update --init`),
`update` (`--remote`, then show the diff for review), `status` (`git submodule status` + tags),
`docs-serve` / `docs-build` (`mkdocs build --strict` so broken links fail), and `up` / `e2e` / `down` →
`$(MAKE) -C vulnfeed-charts <t> VF_ROOT=$(CURDIR)`.

## Workflow caveats
- In submodules you work on a detached HEAD. Do feature work in the individual repos (or check out a
  branch inside the submodule) and bump the pin in the parent afterwards. Document this in the parent `CLAUDE.md`.
- `vulnfeed-client` worktrees under `.claude/worktrees/` already break `../vulnfeed`. Nesting doesn't change that.
- Moving to a submodule-based checkout means re-cloning into `vulnfeed-parent/` (or `git submodule
  absorbgitdirs` after moving the dirs). Then decide whether the old top-level `vf/*` checkouts stay
  or go, since duplicate checkouts drift.
- Charts' `sync-check` copies `vulnfeed/deploy/sql/roles.sql` and friends. Once the parent exists, the
  parent CI could run `sync-check` against the pinned `vulnfeed`, which is a real cross-repo consistency win.

## Implementation order (when approved)
1. Decide visibility (Blocker 1); tag `vulnfeed-client` `v0.1.0`.
2. Fix charts `vf_root()` / `VF_ROOT` superproject detection (Blocker 2) via its normal PR flow.
3. `git init` the parent, `gh repo create d-bryan/vulnfeed-parent`, add the 4 submodules with relative URLs, pin to tags.
4. Add the Makefile, mise.toml, MkDocs scaffold and pages; enable Pages (source: GitHub Actions).
5. Add Dependabot `gitsubmodule` and an optional pin-consistency CI check.

## Verification
- `git clone --recurse-submodules <parent>` into a temp dir, then `make status` shows 4 pinned tags.
- `make docs-build` (`mkdocs build --strict`) passes; `make docs-serve` renders the Mermaid diagrams.
- From the fresh clone, the server-only and client quick-starts work as documented
  (`curl 127.0.0.1:8080/healthz`, client at its port).
- `cd vulnfeed-charts && make sync-check` and `make e2e` pass *without* `VF_ROOT` (proves the Blocker 2 fix).
- The Pages workflow deploys and the site URL loads.
