# vulnfeed-docs: a showcase documentation site for the vulnfeed system

Status: for owner approval · 2026-12-03 (builder check done; owner answered publish gating and ADR status)

## Intent

vulnfeed is four repos that form one system: a Go server (`vulnfeed`), generated SDKs (`vulnfeed-sdk`),
a React demo client (`vulnfeed-client`) and Helm charts with a kind + Tilt stack (`vulnfeed-charts`).
Today the only way to understand how they fit together, and why they were built this way, is to read
four repos' worth of ADRs, specs and OpenSpec changes.

This repo, `vulnfeed-docs`, publishes one static site that tells that story.

**Who it's for (owner's words):** hiring managers and engineers seeing how the system fits together.
**The goal:** showcase system-design skill quickly for people skimming, while anyone who wants detail
can read the full documentation and actually build and run the application.

## Goals

- **The skimmer gets it in about two minutes.** From the home page alone they can say what the system
  does, name the four parts and how data flows between them, and cite a few key decisions with their reasons.
- **The engineer can go as deep as they like.** That covers the architecture docs, every ADR (including
  superseded ones, which show how decisions changed), and the client and charts design specs.
- **Anyone can build and run it from the site.** Getting-started paths run from smallest to largest:
  server only, then server plus client, then the full kind + Tilt stack.
- **Copied docs stay honest.** Each one shows where it came from (repo and commit), and refreshing
  them is one command.
- **Readers get a light/dark/auto theme toggle.**

## Non-goals

- Embedding the SDK's generated API reference (`vulnfeed-sdk/docs/api/html`). It's a later phase.
- Copying the OpenSpec change history (325 files). It's linked, not copied.
- Versioned docs, i18n, a blog, analytics, or multiple selectable colour themes.
- The git-submodule parent repo. That's a separate, later piece of work.

## Anti-goals (a failure even if it builds)

- A home page that reads like an index of files instead of a system explanation.
- Copied docs that silently go stale, or site claims that contradict the source ADRs.
- Any change to the four project repos. The site only reads from them.
- A site that needs ongoing hand-maintenance to stay correct.

## Constraints (verified 2026-12-03)

- **Layout:** `vulnfeed-docs` is a fifth sibling under `~/dev/claude/lab/vf/`, a fresh git repo on
  `master` with no remote. The four source repos are siblings: `../vulnfeed`, `../vulnfeed-sdk`,
  `../vulnfeed-client` and `../vulnfeed-charts`.
- **Visibility:** all four source repos are **private**, and the account is on **GitHub Free**.
  - GitHub Pages therefore needs `vulnfeed-docs` itself to be public.
  - Links from the site to source files on GitHub only resolve for readers once the source repos are
    public too. Making them public is under consideration. The pre-public checklist from the 2026-12-03
    evaluation:
    - commits already use the GitHub noreply email;
    - no secrets are tracked;
    - CI is safe for fork PRs;
    - **to do:** a gitleaks full-history scan of all four repos;
    - **to do:** a LICENSE for client and charts;
    - **to do:** a `v0.1.0` tag on the client;
    - **to do:** check GHCR image visibility;
    - **to do:** review the committed `.claude/` and `.agents/` tooling.
- **Source refs:** `vulnfeed-charts` is checked out on `staging`, while the others are on `master`.
  Server, SDK and charts are tagged `v0.1.0`; the client has no tag.
- **ADR statuses:** all server ADRs are `Accepted`. SDK ADR-0014 to 0020 were `Proposed`, and became
  `Accepted` on 2026-12-03 (`vulnfeed-sdk` `origin/master` `9a2f9e0`; 0018 is "Accepted, amended by
  ADR-0020"). No ADR on either `origin/master` is still Proposed. The renderer keeps its Proposed badge for
  future ADRs.
- **Deployment:** the site is served by GitHub Pages from a **`gh-pages` branch** (owner's choice).
- **Pinning:** the existing repos pin everything, so this repo must too:
  - toolchains via `mise.toml`;
  - dependencies via a lockfile, with pnpm as the package manager, as in the client and SDK;
  - GitHub Actions by commit SHA, with the release noted in a comment.
- **Source doc shapes:**
  - ADRs have no frontmatter. They start with `# ADR-NNN: Title`, followed by a `- Status: …` line;
    some SDK ADRs say "Superseded by ADR-00NN".
  - Cross-doc links are mostly same-folder relative (`ADR-004-….md`).
  - Mermaid appears inline only in `vulnfeed/README.md`. Four standalone `.mmd` files live in
    `vulnfeed/docs/architecture/diagrams/`.
  - `vulnfeed/docs/architecture/machine-readable/decisions.json` maps the server ADRs to requirement IDs.
- **Existing `.gitignore`:** it is a copy of the Go server's. It ignores `dist/` and `.claude/worktrees/`,
  but not `node_modules/` or `.astro/`.

## Approaches considered

| Approach | Trade-off | Outcome |
|---|---|---|
| **Astro Starlight** (Node/pnpm) | The splash home page (hero, cards, call-to-action links) suits the skimmer layer. It's mature and actively maintained, with built-in Pagefind search and light/dark/auto. Every page needs `title` frontmatter, so synced docs must be transformed. Mermaid needs a plugin. | **Chosen by owner** |
| VitePress (Node/pnpm) | Similar home hero, and no frontmatter needed. Mermaid relies on a community plugin, and the long-running 2.0 alpha makes the future path less clear. | Not chosen |
| Zensical (Python) | Material's successor, with native Mermaid. About a year old, and custom landing pages, the page that matters most here, are its weakest area. | Not chosen |
| MkDocs + Material | Material's maintenance period ended 2026-11-05, and MkDocs 2.0 drops plugins and breaks Material. | Dropped |
| Hugo / Docusaurus | Hugo's toggle and layout depend on a third-party theme. Docusaurus is heavier than needed. | Dropped |

## Decided by the owner

- The audience and goal, as stated in Intent.
- Theme selection means a **light/dark/auto toggle**. Starlight's built-in toggle covers it.
- **Starlight** is the generator.
- Publishing from a **`gh-pages` branch**.
- Building it **before** the submodule parent repo, in **this repo** (`vulnfeed-docs`). The parent dir `vf/`
  stays untouched.
- **Publishing waits until the source repos are public.** The site is built and run locally first, so the
  owner can see it rendered and review it. Nothing goes to GitHub Pages until all four source repos and
  `vulnfeed-docs` are public. So the site is written for the public: outbound links are real GitHub links,
  and the getting-started pages assume anyone can clone.
- **The site reflects the owner's portfolio design**, the Obsidian Portfolio design system vendored at
  `obsidian-portfolio-design-system/`. It replaces the earlier "Starlight default plus an accent colour".
  Light/dark/auto stays, now through Obsidian's System/Light/Dark switch.
- **SDK ADR-0014 to 0020 become `Accepted`** in `vulnfeed-sdk` before the first sync, because the code
  already does what they describe. The change is a status-line edit to the ADR documents only, made
  through the SDK repo's own staging → master flow. It is the single exception to "the site never changes
  the source repos", and the owner approved it. After it, ADR-0001 and 0003 are superseded by Accepted ADRs.

## Design

### Three layers of content

```
Layer 1  Home (splash)       one-line pitch · system diagram · "Key decisions" table
                             · [Run it]  [How it fits together]
Layer 2  How it fits together  data flow · contract versioning · one page per repo
Layer 3  Reference           synced architecture docs, ADRs, design specs, getting started
```

**Layers 1 and 2 are written new for this site.** The source docs are written for people working on the
code, not for skimmers. Every claim links to its source ADR or doc.

1. **Home.** It has the following parts:
   - A one-line pitch.
   - A system diagram: four repos, plus the flow feeds → ingest → PostgreSQL → serve → OpenAPI → SDKs →
     client, with Helm/kind around them.
   - A **Key decisions** table with about 8–10 rows: decision, why in one line, and a link to its ADR.
     Draft candidates (the builder finalises the list and the owner reviews it):
     - server ADR-001, one binary embedding upstream libraries;
     - ADR-002, PostgreSQL schema per source;
     - ADR-004 together with SDK ADR-0016, the server emits OpenAPI 3.0 and the SDKs generate from it;
     - ADR-005, cursor pagination;
     - ADR-006, skip and flag unavailable feeds;
     - ADR-008, no-auth MVP on loopback;
     - SDK ADR-0005, committing generated output with drift checks;
     - SDK ADR-0015, the server taken as published, pinned by `SERVER_TAG`;
     - SDK ADR-0019, a staging branch before master, a flow every repo uses;
     - the client consuming a vendored SDK tarball;
     - the charts' kind + Tilt local-first CI.
   - Two calls to action: "Run it" and "How it fits together".
2. **How it fits together.** It covers:
   - The end-to-end data flow.
   - The cross-repo contract: the server tag, its OpenAPI spec and `SPEC_SHA256`, then the SDK pin, then
     the client's vendored tarball, then the chart image digests.
   - The staging → master flow shared by all repos.
   - One page per repo: purpose, its main design choices with trade-offs, and links into Reference.
3. **Reference.** This holds the synced documents listed below, plus getting-started pages written new
   from the READMEs:
   - server only: `vulnfeed/deploy/compose.yaml`, then `curl /healthz`;
   - server plus client demo: `vulnfeed-client/compose.yaml`;
   - full stack: `vulnfeed-charts`, with `make up` and `make e2e`.

   Each getting-started page lists its prerequisites (Podman or Docker with Compose 2.20 or later, and mise).

### Sync (Layer 3 copies)

The sync script lives in `scripts/` and runs on Node. It has no runtime dependencies beyond what the
site already installs. Make targets: `make sync` and `make sync-check`.

**Finding the source repos.** It uses the same convention as `vulnfeed-charts`: `VF_ROOT` if set,
otherwise two levels up from `git rev-parse --git-common-dir`. That resolves to `vf/` from both the main
checkout and worktrees. Per-repo override variables are optional.

**What it copies.** A manifest in the repo lists the sources:
- `vulnfeed/docs/architecture/*.md` (01–10 and the README);
- `vulnfeed/docs/architecture/adr/*.md`;
- `vulnfeed/docs/architecture/diagrams/*.mmd`;
- `vulnfeed-sdk/docs/adr/*.md`;
- `vulnfeed-sdk/docs/specs/*.md`;
- `vulnfeed-client/docs/superpowers/specs/*-design.md`;
- `vulnfeed-charts/docs/superpowers/specs/*-design.md`.

**How it transforms each file:**
- The first `# H1` becomes frontmatter `title`, and the H1 is removed. Starlight renders the title itself.
- `- Status:` becomes a status badge. Superseded ADRs show what superseded them and link to it.
- Each page gets a provenance line: source repo, path, the short commit SHA it was synced from, and a link
  to that file on GitHub at that commit.
- Relative `.md` links that point at synced files become site links. Links to anything not synced become
  GitHub links at the synced commit.
- Each `.mmd` file becomes a page or section with a mermaid code block.
- Output carries a "generated, edit the source repo instead" marker.

**Behaviour:**
- Output lands in a dedicated subtree of the content collection and is **committed**, so CI only builds
  and never needs to reach the private source repos.
- **It reads from each source repo's `origin/master`, not the working tree.** The script runs
  `git fetch origin master`, then reads each file with `git show origin/master:<path>`. So it doesn't
  matter which branch is checked out (charts is on `staging`). Every provenance SHA is a pushed commit,
  and local uncommitted edits can't leak in. *(Claude's call: the architecture README says these docs
  describe `master`.)*
- `sync-check` re-runs the sync into a temporary directory and fails on any difference.

### Site configuration

- Pagefind search (built in).
- A link validator integrated into the build, so broken internal links fail `astro build`.
- `site` and `base` set for a project Pages URL (`https://d-bryan.github.io/vulnfeed-docs/`).

### Look: the Obsidian Portfolio design system (owner's request, 2026-12-03)

The site looks like the owner's portfolio. The design system is vendored at `obsidian-portfolio-design-system/`
on `master`. It is **read only** and is imported from that directory, not copied.
- `DESIGN.md` is the authority.
- `tokens.css` holds the colour, space, radius and font tokens for `[data-theme="dark"|"light"]`.
- `fonts/` holds four self-hosted variable woff2 files.
- `components/bundle.css` holds the `ob-` classes.
- `components/*/README.md` documents each component.
- `components/bundle.js` is the React 18 reference implementation.

**Approach: Starlight skinned with Obsidian, not replaced.** Starlight keeps the sidebar, search, table of
contents, pagination and link validation. Obsidian supplies everything visual.

1. **Tokens drive Starlight.** Import `tokens.css` and `bundle.css` through `customCss`, plus one mapping file
   that sets Starlight's `--sl-*` variables from the tokens:
   - background, nav and sidebar → `canvas`;
   - hairlines → `hairline` / `hairline-strong`;
   - text → `body`;
   - headings and strong text → `ink`;
   - links → `link`;
   - `--sl-font` → `--font-sans`, and `--sl-font-mono` → `--font-mono`.

   Starlight already switches themes with `data-theme` on `<html>`, the attribute the tokens key on, so
   both themes follow automatically.
2. **Theme switch.** Override Starlight's `ThemeSelect` with Obsidian's `ThemeSwitch`: System, Light and Dark
   as three icon radios (monitor, sun, moon). It reads and writes the same `localStorage` key and values as
   Starlight's own theme script, so the choice applies before first paint and holds across pages. System
   means "auto" and follows `prefers-color-scheme`.
3. **Header.** Override `SiteTitle` with the 32px monogram tile (Geist Mono, `ink` fill, `canvas` mark) and
   the name "vulnfeed". The header is `canvas` with a `hairline` bottom border. Starlight's search stays.
4. **Type.**
   - Reading text: Space Grotesk.
   - UI text (sidebar, buttons, table headers, h2 and h3): Inter.
   - Code, meta, eyebrows and provenance: Geist Mono.
   - Page titles: Space Grotesk `display-lg`.
   - **Fraunces appears only once**, in the home page hero.
   - Font preloading: Inter on every page, Fraunces only on the home page. This is done by overriding
     Starlight's `Head` component.
5. **Depth, never shadows.**
   - **Asides** (`:::note`, `:::caution`) are level 2: `surface-elevated` with a `hairline-strong` border. The
     accent colour appears only on the icon and title, never as a fill.
   - **Sidebar status badges** become Obsidian `Badge` pills with a `StatusDot`. Proposed is warning,
     Superseded is warning, and Deprecated is error. Accepted has no badge.
6. **Code wells.** Expressive Code uses one theme, built from the `code-*` tokens, in both modes:
   - keywords `code-ink`, functions and keys `code-fn`, strings `code-string`, values `code-value`,
     comments `code-mute`;
   - background `surface-deep`, a `hairline-strong` border, `radius-lg`;
   - the terminal frame shows the three pips.

   Wells stay dark in light mode, as `DESIGN.md` requires.
7. **Diagrams.** Mermaid diagrams are treated as code wells: one dark Mermaid `base` theme whose variables
   come from the dark token values, on a `surface-deep` well, in both modes. Theme-following is turned off.
8. **Glows.**
   - Home: none in the hero. A `accent-green-glow` behind the four-repo section, matching how projects are
     treated on the portfolio.
   - System pages: `accent-blue-glow` at the top, matching project pages and posts.
   - Reference pages: none.
   - Never two in one section.
9. **Width.** Reading text sits at `measure` (36rem). Tables and code wells may run wider and scroll
   horizontally inside their own box. No page scrolls horizontally at 320px.
10. **Home components.** These are Astro components that reproduce the DOM structure and `ob-` classes of
    Obsidian's `Hero`, `Section`, `SectionEyebrow`, `ProjectCard`, `Badge`, `StatusDot` and `ArticleRow`, as
    found in `bundle.js`. They are static HTML with no React at runtime.
    - The **Key decisions** are a list of `ArticleRow`s: the decision as the title, the why as the summary,
      and the meta `<repo> / ADR-<n>`. Each row links to its ADR page.
    - The **four repos** are `ProjectCard`s, with their stack as badges.

Mermaid's client-side integration is still used, to render diagrams, but with the fixed dark theme above
instead of following the page theme.

### Repo layout

```
vulnfeed-docs/
  astro.config.mjs  package.json  pnpm-lock.yaml  mise.toml  Makefile  README.md
  src/content/docs/
    index.mdx                 # Layer 1 (splash)
    system/…                  # Layer 2, written new
    getting-started/…         # written new
    reference/…               # Layer 3, generated by sync (do not edit)
  src/components/overrides/     # Starlight overrides: ThemeSelect, SiteTitle, Head, PageTitle
  src/components/obsidian/      # static Astro ports: Hero, Section, ProjectCard, ArticleRow, Badge, …
  src/styles/obsidian-starlight.css   # --sl-* → Obsidian token mapping
  obsidian-portfolio-design-system/   # vendored, read only (owner's)
  scripts/sync-docs.mjs  scripts/sync-manifest.json
  .github/workflows/pages.yml
  docs/superpowers/…          # this design and its plan
```

`SUGGESTED.md` stays where the owner put it, at the repo root.

### Build and deploy

- `make dev`, `make build` and `make preview` wrap pnpm.
- `.github/workflows/pages.yml` runs on push to `master`:
  1. check out;
  2. set up mise tools;
  3. `pnpm install --frozen-lockfile`;
  4. `astro build`;
  5. publish `dist/` to the `gh-pages` branch using a SHA-pinned action;
  6. leave the Pages source set to the `gh-pages` branch.
- CI never runs the sync.

### Writing

Layer 1 and 2 copy, and the getting-started pages, are public writing under the owner's name. Draft them
with the `dylan-blog-voice` skill and have the owner review them before publishing.

They also follow `DESIGN.md`'s content rules:
- first person, sentence case, short declaratives;
- no em or en dashes and no `%` sign in prose;
- date ranges written "X to Y";
- no emoji;
- every number comes from a source doc.

Synced reference copies are exempt, because they're copies of the source.

## Phases

0. **Prerequisite, done 2026-12-03.** In `vulnfeed-sdk`, ADR-0014 to 0020 were marked `Accepted`
   (status line only), through feature → staging → master (PRs #1 and #2, `origin/master` `9a2f9e0`).
1. **Local site.** Scaffold, sync, Layer 1 and 2 content, getting started.
   - The owner reviews the rendered site with `make dev` or `make preview`.
   - The Pages workflow file can be written and the build checked locally, but no GitHub repo is created and
     nothing is pushed.
   - **Exit:** the owner has seen the site rendered and is happy with it.
2. **Publish.** Gated on all four source repos being public, after the pre-public checklist.
   - Create the `vulnfeed-docs` GitHub repo as public.
   - Push, and enable Pages from the `gh-pages` branch.
   - Confirm that the provenance links and the getting-started clones work for an anonymous reader.
3. **Later.** Switch the sync to read from submodule checkouts once the parent repo exists; the relative
   paths are expected to stay the same. Embed the SDK API reference. Add a CI sync-check once the sources
   are reachable.

## Calls made by Claude (owner to check)

- The three-layer structure. It was played back to the owner, who didn't correct it.
- Synced copies are committed, so CI only builds.
- The sync script is Node-based, has `sync-check`, and reads `origin/master` via `git show`, so it
  never reads working trees.
- Key decisions with no ADR (the client's vendored tarball, the charts' local-first CI) link to the
  client and charts design specs instead.
- OpenSpec changes are linked, not copied. The SDK API reference HTML is deferred.
- Outbound GitHub links point at the synced commit, not at `master`.
- The `dylan-blog-voice` skill is used for written-new copy.
- **Obsidian is a skin over Starlight, not a replacement.** A hand-built Astro site like the portfolio would
  lose Starlight's search, sidebar, link validation and table of contents, and would mean rebuilding them.
- **No React or `bundle.js` at runtime.** The home components are static Astro ports of the Obsidian markup.
- **Mermaid diagrams are dark wells in both themes**, like code, instead of following the page theme.
- **Reading width is `measure` (36rem).** Wide tables and code scroll inside their own box.
- **Glows:** green behind the home repo cards, blue at the top of system pages, none on reference pages.
- **Status badges:** Proposed and Superseded use the warning dot, Deprecated the error dot, and Accepted
  has no badge.
- **The Key decisions are `ArticleRow`s, not a table**, and each row links to its ADR.

## Left to the builder

- Exact package and plugin choices and their versions (Mermaid integration, link validator), pinned.
- Sidebar order and page slugs.
- The exact `--sl-*` → token mapping, within the rules in "Look".
- The final Key decisions list, within the draft above.
- Sync script internals, and how the status badge is rendered.
- `.gitignore` additions (`node_modules/`, `.astro/`).
