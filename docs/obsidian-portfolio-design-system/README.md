The portfolio of a backend and platform engineer, set like a technical publication: a pure black canvas (pure white in light mode, following the visitor's system setting), off-white type, at most one oversized Fraunces headline per page, and depth from tonal surfaces, translucent hairlines and soft glows at the top of sections. No drop shadows, no decorative chrome: type, code and quiet light.

## Content fundamentals

- State facts plainly. Every number comes from the resume or a write-up; never a filler stat.
- First person, sentence case, short declaratives: "I build the systems other systems lean on."
- Long-form prose avoids em and en dashes and the `%` sign; date ranges read "2023 to 2026".
- English only, `lang="en"`. Readers translate with the browser, so never fix widths on buttons, pills or nav items.
- No emoji. No photography leading a page.

## Using the tokens

Two themes: `dark` (the default and first theme) and `light`. Every colour token has both values; the page follows `prefers-color-scheme` unless `ThemeSwitch` overrides it.

### Surfaces and depth

- Put every page on `canvas`: `#000000` dark, `#ffffff` light. Never near-black or off-white.
- Step depth with surfaces plus a 1px border, never a shadow:
  - Level 0, flat: `canvas`, no border (page, hero, bands).
  - Level 1, card: `surface-card` + `hairline-strong` (project cards, contact panel, inputs, `AskAi`).
  - Level 2, elevated: `surface-elevated` + `hairline-strong` (badges, ghost buttons, notices).
  - Level 3, code well: `code-bg` + `hairline-strong` (code windows, prose code blocks, the `AskAi` prompt).
- Borders: `hairline` for the nav and footer rules, `hairline-strong` for structure, `hairline-hover` for hover, `divider-soft` between list rows.
- Glows: one radial accent glow anchored at a section top, fading within `glow-fade`. `accent-blue-glow` behind Work history, project pages, blog posts and the FAQ header; `accent-green-glow` behind projects. Never two in a section, never in the hero.
- The only shadow is `glow-status-dot`.

### Text colour

- `ink` for headings, values, active navigation and selected marks; `body` for reading text; `charcoal` for subtitles, secondary lines and the footer; `mute` for eyebrows, meta, keys and inactive labels; `ash` for copyright and tertiary text.
- `ash` is the floor for readable text on `canvas` and both surfaces in both themes. `stone` is for disabled foregrounds only.
- `link` for links. Beside `body` or `ink` text it is under 3.5:1 against them, so a link set among them is always underlined; standalone links ("View all") underline on hover.

### Primary

- `primary` with a `primary-on` label is the highest-contrast solid on the page: white in dark mode, near-black in light mode. Use it once per viewport (`Button` `primary`, `SkipLink`). Hover and pressed: `surface-light`.

### Accents

- Accents are signals, never fills for buttons or cards. `accent-green` healthy status, `accent-yellow` warning, `accent-red` error, `link` / `accent-blue` links, `accent-orange` only ever as a glow.
- Light-mode accents are darkened so text keeps 4.5:1 and status dots 3:1 on every surface.

### Code wells

- Code wells use a Darcula Darker palette, the same in both themes: `code-bg` ground, `code-ink` grey-blue text, `code-kw` keywords, `code-fn` functions, `code-string` strings, `code-value` values, `code-mute` comments and labels, `code-charcoal` inactive tabs. Plain text sits at 8.1:1, not near-white on black, so long blocks read without glare; every syntax colour holds 4.5:1 or more.
- Never put `ink`, `body` or the brand accents inside a well: in light mode `ink` is near-black, and the neon accents glare at length.

## Typography

Four families with strict lanes, self-hosted (never from Google Fonts or another third-party host):

- **Fraunces** (`--font-display`): only `display-xxl` and `display-xl`, at most once per page (home hero, resume name, 404), always `font-variation-settings: 'opsz' 144, 'SOFT' 0, 'WONK' 0`, line height 1.0. Most pages have none.
- **Space Grotesk** (`--font-sans`): reading text, subtitles, `display-lg` page titles, nav and inline links.
- **Inter** (`--font-ui`): buttons, card and list headings, captions, small UI text.
- **Geist Mono** (`--font-mono`): code, dates, meta lines, eyebrows; tabular figures, no ligatures.

Rules:

- Display sizes are fluid: `display-xxl` clamp(44px, 1.2rem + 6.5vw, 96px), `display-xl` clamp(40px, 1rem + 5vw, 76.8px), `display-lg` clamp(32px, 1.2rem + 3vw, 56px). The tokens store the maximums; the components (`.ob-display-xxl`, `.ob-display-xl`, `.ob-title`) apply the clamps.
- Reading weight stays 400. Hierarchy comes from family and size, never bold body text.
- Line height falls as size rises: 1.0 display, 1.2 `display-lg`, 1.25 `heading-md`, 1.3 `heading-sm` and `subtitle`, 1.43 to 1.6 small and reading text.
- Headings use `overflow-wrap: break-word` and `hyphens: manual`.
- Preload Inter on every page and Fraunces only on a page with a display heading.

## Layout

- 4px base unit: `space-xxs` 2 through `space-band` 128. Sections pad `space-section` (96px) from 768px and `space-section-mobile` (64px) below it or under 480px tall; the hero tops out at `space-band`.
- Content max width `container-max` (1200px); side margins 16px mobile, 24px tablet, 32px from 1280px.
- 12 columns from 1024px with 24px gutters (32px from 1280px). Long-form pages use `PageRail`: title across 12, body 1 to 7, rail 9 to 12.
- Long-form text at `measure` (36rem, about 70 characters). Never `ch` units, never a lone measure column at the left of the container.
- Card grids: 3 columns from 1024px, 2 from 768px, 1 below.
- Radii: `radius-xs` inline code, `radius-sm` tabs and theme options, `radius-md` buttons and inputs, `radius-lg` cards and code windows, `radius-xl` large panels, `radius-full` badges, dots and icon buttons, `radius-none` bands, nav and footer.
- Touch: with a coarse pointer every control outside running text has a 44px hit area (`control-height-touch`). No page scrolls horizontally at 320px.

## Interaction

- Focus: every interactive element shows a 2px `ink` outline at 2px offset on `:focus-visible`; inputs show focus through an `ink` border instead.
- Selected (current nav link, checked theme): `ink` plus a mark that does not rely on colour: a 2px `ink` underline 4px below text, or a 1px `ink` border inside an icon box. Never a fill alone and never `hairline-hover`. Hover never adds the mark.
- Hover: colour and border changes only, 150ms. No translation, scale or lift.
- Motion: the healthy `StatusDot` pulse is the only animation; under `prefers-reduced-motion` all animation and transitions stop.

## Iconography

- Inline SVG via `Icon`, 16px or 20px, 1.5px stroke, `currentColor`; decorative icons are hidden from assistive technology. No icon fonts, no third-party icon hosts.
- An icon names an action or destination (mail, download, print, copy, globe, chevron), never decorates a link.
- `arrow-right` only in the `ArticleRow` circle. `arrow-outward` only after a link that leaves the site or opens a new tab. A link whose icon already names the destination (LinkedIn, GitHub, mail) takes no arrow.
- The icon set here is drawn to these rules rather than copied from the site's source. LinkedIn and GitHub marks are not included: supply the official SVGs.
- Logo: a 32px tile, white in dark mode and black in light mode (`ink` fill, `canvas` mark). No logo file is part of this system yet; `NavBar` sets a monogram in Geist Mono until one is added.

## Do and don't

- Do keep every page on `canvas`, one `primary` per viewport, one Fraunces display heading at most per page, depth from surfaces and hairlines, and self-hosted fonts.
- Don't use near-black or off-white page backgrounds, drop shadows on cards, buttons or code wells, accent fills on buttons or cards, loosened Fraunces line height or its soft and wonky shapes, bold body text, a glow in the hero or two in a section, or third-party font and icon hosts.

## Components

`components/bundle.js` assigns `window.Obsidian` and expects React 18 on the page; `components/bundle.css` styles it with the `ob-` prefix on top of the tokens. Components: `Button`, `SkipLink`, `TextInput`, `NavBar`, `NavMobilePanel`, `ThemeSwitch`, `Hero`, `Section`, `SectionEyebrow`, `PostHeader`, `ProjectCard`, `Timeline`, `TimelineItem`, `ArticleList`, `ArticleRow`, `FaqItem`, `KeyValueList`, `PageRail`, `AskAi`, `Badge`, `StatusDot`, `CodeWindow`, `InlineCode`, `Prose`, `Footer`, `Icon`. Each has a README with its props and rules.
