---
name: obsidian-design
description: Obsidian design system rules for the vulnfeed-docs site. Use when writing or reviewing CSS, Starlight theme overrides, Astro components, layouts, colours, typography, code blocks, or any visual or interaction change to the site.
---

Monorepo: this skill came from the docs repository (MR-ROOT-050). Its paths are relative to `docs/`.

The site is skinned with `obsidian-portfolio-design-system/` (read-only; import, never copy or edit).

## Read first

1. `obsidian-portfolio-design-system/README.md`: the condensed rules (surfaces, text colour, primary, accents, code wells, typography, layout, interaction, do and don't).
2. `obsidian-portfolio-design-system/tokens.css`: the CSS custom properties. Themes key on `:root, [data-theme="dark"]` and `[data-theme="light"]`; map Starlight's theme attribute onto these rather than redefining colours.
3. For a specific component's look, its `components/<Name>/README.md`. Treat it as a spec to reimplement in Astro/CSS: no React and no `components/bundle.js` at runtime.
4. `DESIGN.md` only when the README is silent (responsive, print, share cards). Its "Iteration Guide" and `design-system.json`'s `docs.readme` point at files from the portfolio repo that don't exist here; ignore them.

## Rules most likely to be broken when restyling Starlight

- Every page on `canvas` (pure `#000`/`#fff`). Depth from surface + 1px `hairline-strong` border, never a box-shadow. The only shadow is `glow-status-dot`.
- Code blocks (Expressive Code, `ec.config.mjs`) and Mermaid diagrams (`astro.config.mjs`) sit on `code-bg` in both themes and use only `code-*` tokens inside: never `ink`, `body`, `surface-deep` or the accents. Keywords are `code-kw`, what is called or used as a key is `code-fn`, and objects, properties, variables, type names and import paths stay `code-ink`, so no one colour fills a block. `scripts/site-test/code-wells.test.mjs` checks this per language: add a case when a page brings in a new one.
- One `primary` solid per viewport. Accents are signals (status, links), never button or card fills.
- Fonts are self-hosted from the design system's `fonts/`; never Google Fonts. Fraunces at most once per page (most docs pages have none). Reading weight 400; no bold body text.
- Focus: 2px `ink` outline, 2px offset on `:focus-visible`. Hover: colour and border only, 150ms, no movement. Respect `prefers-reduced-motion`.
- Links beside body text are underlined.
- No horizontal scroll at 320px; 44px touch targets outside running text.

## Check before finishing

Compare the change against the README's "Do and don't" list, and view it in both light and dark themes.
