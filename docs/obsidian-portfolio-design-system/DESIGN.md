---
version: 1.0
name: Obsidian Portfolio
description: |
  Personal portfolio of a backend and platform engineer. A pure black canvas (pure white in light mode, following the visitor's system setting)
  with off-white type (near-black in light mode), at most one oversized editorial serif headline per page (most pages have none),
  Space Grotesk for reading, Inter for interface labels and Geist Mono for
  code and metadata. Depth comes from tonal surfaces, translucent hairline
  borders and soft atmospheric glows anchored at the top of sections. No
  drop shadows, no decorative chrome: type, code and quiet light.

colors:
  primary: "#fcfdff"
  primary-on: "#000000"
  ink: "#fcfdff"
  body: "rgba(252,253,255,0.86)"
  charcoal: "rgba(252,253,255,0.7)"
  mute: "#a1a4a5"
  ash: "#888e90"
  stone: "#464a4d"
  canvas: "#000000"
  surface-card: "#0a0a0c"
  surface-elevated: "#101012"
  surface-deep: "#06060a"
  surface-light: "#f1f7fe"
  hairline: "rgba(255,255,255,0.06)"
  hairline-strong: "rgba(255,255,255,0.14)"
  hairline-hover: "rgba(255,255,255,0.35)"
  divider-soft: "rgba(255,255,255,0.04)"
  accent-orange: "#ff801f"
  accent-orange-glow: "rgba(255,89,0,0.22)"
  accent-yellow: "#ffc53d"
  accent-blue: "#3b9eff"
  accent-blue-glow: "rgba(0,117,255,0.34)"
  accent-green: "#11ff99"
  accent-green-glow: "rgba(34,255,153,0.18)"
  accent-red: "#ff2047"
  accent-red-glow: "rgba(255,32,71,0.34)"
  link: "#3b9eff"
  status-glow: "rgba(34,255,153,0.4)"
  code-bg: "#1e1f22"
  code-ink: "#a9b7c6"
  code-kw: "#cc7832"
  code-fn: "#ffc66d"
  code-string: "#7c9b6a"
  code-value: "#6897bb"
  code-mute: "#8c8c8c"
  code-charcoal: "#8c8c8c"
  code-tab-active: "#2b2d30"
  code-hairline: "rgba(169,183,198,0.10)"
  code-hairline-strong: "rgba(169,183,198,0.22)"

colors-light:
  primary: "#0b0b0f"
  primary-on: "#fcfdff"
  ink: "#0b0b0f"
  body: "rgba(11,11,15,0.86)"
  charcoal: "rgba(11,11,15,0.7)"
  mute: "#55595c"
  ash: "#63676b"
  stone: "#c4c7ca"
  canvas: "#ffffff"
  surface-card: "#f7f7f8"
  surface-elevated: "#f0f0f2"
  surface-deep: "#06060a"
  surface-light: "#26262b"
  hairline: "rgba(0,0,0,0.08)"
  hairline-strong: "rgba(0,0,0,0.16)"
  hairline-hover: "rgba(0,0,0,0.45)"
  divider-soft: "rgba(0,0,0,0.05)"
  accent-orange: "#c95a00"
  accent-orange-glow: "rgba(255,89,0,0.11)"
  accent-yellow: "#a86f00"
  accent-blue: "#0a64c8"
  accent-blue-glow: "rgba(0,117,255,0.17)"
  accent-green: "#008f52"
  accent-green-glow: "rgba(34,255,153,0.09)"
  accent-red: "#d4072e"
  accent-red-glow: "rgba(255,32,71,0.17)"
  link: "#0a64c8"
  status-glow: "rgba(0,143,82,0.4)"
  code-bg: "#1e1f22"
  code-ink: "#a9b7c6"
  code-kw: "#cc7832"
  code-fn: "#ffc66d"
  code-string: "#7c9b6a"
  code-value: "#6897bb"
  code-mute: "#8c8c8c"
  code-charcoal: "#8c8c8c"
  code-tab-active: "#2b2d30"
  code-hairline: "rgba(169,183,198,0.10)"
  code-hairline-strong: "rgba(169,183,198,0.22)"

typography:
  display-xxl:
    fontFamily: Fraunces
    fontSize: clamp(44px, 1.2rem + 6.5vw, 96px)
    fontWeight: 400
    lineHeight: 1.0
    letterSpacing: -0.01em
    fontVariation: "'opsz' 144, 'SOFT' 0, 'WONK' 0"
  display-xl:
    fontFamily: Fraunces
    fontSize: clamp(40px, 1rem + 5vw, 76.8px)
    fontWeight: 400
    lineHeight: 1.0
    letterSpacing: -0.01em
    fontVariation: "'opsz' 144, 'SOFT' 0, 'WONK' 0"
  display-lg:
    fontFamily: Space Grotesk
    fontSize: clamp(32px, 1.2rem + 3vw, 56px)
    fontWeight: 400
    lineHeight: 1.2
    letterSpacing: -0.02em
  heading-md:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: 500
    lineHeight: 1.25
    letterSpacing: -0.0167em
  heading-sm:
    fontFamily: Inter
    fontSize: 20px
    fontWeight: 500
    lineHeight: 1.3
    letterSpacing: -0.015em
  subtitle:
    fontFamily: Space Grotesk
    fontSize: 20px
    fontWeight: 400
    lineHeight: 1.3
  body-lg:
    fontFamily: Space Grotesk
    fontSize: 18px
    fontWeight: 400
    lineHeight: 1.5
  body-md:
    fontFamily: Space Grotesk
    fontSize: 16px
    fontWeight: 400
    lineHeight: 1.5
    letterSpacing: -0.01em
  body-sm:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: 400
    lineHeight: 1.43
  button-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: 500
    lineHeight: 1.43
  button-sm:
    fontFamily: Space Grotesk
    fontSize: 14px
    fontWeight: 500
    lineHeight: 1.43
    letterSpacing: 0.025em
  caption:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: 400
    lineHeight: 1.5
  code-md:
    fontFamily: Geist Mono
    fontSize: 13px
    fontWeight: 400
    lineHeight: 1.6

rounded:
  none: 0px
  xs: 4px
  sm: 6px
  md: 8px
  lg: 12px
  xl: 16px
  full: 9999px

spacing:
  xxs: 2px
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  xxl: 32px
  xxxl: 48px
  section: 96px
  section-mobile: 64px
  band: 128px

components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-on}"
    typography: "{typography.button-md}"
    rounded: "{rounded.md}"
    padding: 8px 16px
    height: 36px
    heightTouch: 44px
  button-primary-pressed:
    backgroundColor: "{colors.surface-light}"
    textColor: "{colors.primary-on}"
  button-ghost:
    backgroundColor: "{colors.surface-elevated}"
    textColor: "{colors.ink}"
    border: "1px {colors.hairline-strong}"
    borderHover: "1px {colors.hairline-hover}"
    typography: "{typography.button-md}"
    rounded: "{rounded.md}"
    padding: 8px 16px
    height: 36px
  button-outline:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.ink}"
    border: "1px {colors.hairline-strong}"
    borderHover: "1px {colors.hairline-hover}"
    typography: "{typography.button-md}"
    rounded: "{rounded.md}"
    padding: 8px 16px
    height: 36px
  text-input:
    backgroundColor: "{colors.surface-card}"
    textColor: "{colors.ink}"
    border: "1px {colors.hairline-strong}"
    borderFocus: "1px {colors.ink}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.md}"
    padding: 10px 14px
    height: 40px
    heightMobile: 48px
  hero-stripe:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.ink}"
    typography: "{typography.display-xxl}"
    rounded: "{rounded.none}"
    padding: "128px 32px 96px"
    actions: "button-primary View projects; button-ghost Contact with the mail icon and the address as its label; the CV PDF text link; LinkedIn and GitHub icon links"
    headlineMaxWidth: 56rem
    subtitleMaxWidth: "36rem (max-w-measure) when every heroActionsAboveFold device keeps the action row on the first screen; otherwise 48rem (max-w-3xl) until the shorter subtitle copy lands"
  section-eyebrow:
    textColor: "{colors.mute}"
    typography: "{typography.caption}"
    fontFamily: Geist Mono
    textTransform: uppercase
    letterSpacing: 0.05em
  project-card:
    backgroundColor: "{colors.surface-card}"
    textColor: "{colors.body}"
    border: "1px {colors.hairline-strong}"
    borderHover: "1px {colors.hairline-hover}"
    typography: "{typography.body-md}"
    rounded: "{rounded.lg}"
    padding: 32px
  timeline-item:
    rail: "1px {colors.hairline-strong}"
    marker: "8px {colors.ink} {rounded.full}"
    dateTypography: "{typography.caption}"
    titleTypography: "{typography.heading-md}"
    padding: "0 0 48px 32px"
    highlightText: "home: each highlight's cv text, or its full text when cv is false; /resume: the full text"
    projectLink: "{colors.link}, always underlined, hover {colors.ink}, no icon"
  article-row:
    divider: "1px {colors.divider-soft}"
    order: "title, summary, meta; the source and reading order too"
    titleTypography: "{typography.heading-sm}"
    titleHover: "{colors.link}"
    summaryTypography: "{typography.body-md}"
    metaTypography: "{typography.caption}"
    metaColor: "{colors.mute}"
    typeLabel: "Geist Mono {typography.caption}, uppercase, {colors.ink}, first in the meta"
    tags: "one wrapped line after the meta, {colors.mute}, each tag unbroken"
    metaFromLg: "columns 9 to 11: at most three meta items, each starting its own line and wrapping inside the column, then the tags; never taller than the title and summary"
    arrow: "32px {rounded.full} circle with arrow-right, from 768px"
    padding: 32px 0
  faq-item:
    divider: "1px {colors.divider-soft}"
    questionTypography: "{typography.heading-sm}"
    questionColor: "{colors.ink}"
    chevron: "20px {colors.mute}; {colors.ink} on summary hover, 150ms colour only; turns over when open, no transition"
    answerTypography: "{typography.body-md}"
    answerMaxWidth: 36rem
    defaultOpen: "the first item, through the open attribute in the HTML"
  key-value-list:
    divider: "1px {colors.divider-soft}"
    keyTypography: "{typography.body-sm}"
    keyFontFamily: Space Grotesk
    keyColor: "{colors.mute}"
    valueTypography: "{typography.code-md}"
    valueColor: "{colors.ink}"
    linkValueColor: "{colors.link}"
    linkValueDecoration: "always underlined; hover changes the colour only"
    padding: 12px 0
    splitMode: "from 768px in landscape: keys right-aligned, values left-aligned, 24px shared gutter per list (subgrid); a short list under its own heading (the home Education, Certification and Languages) left-aligns its keys, flush with the heading; otherwise centred and stacked"
    stackedMode: "each key a {typography.caption} mono uppercase eyebrow above its value, left-aligned (the page rail); a value may add {typography.body-sm} {colors.charcoal} lines (the post author's title and location) or be a row of badge-pills (a project's Stack, a post's Tags)"
  page-rail:
    columns: "9 to 12 of 12 from 1024px; main column 1 to 7"
    gap: "32px between items"
    sticky: "short rails only, 96px from the top"
    narrow: "stacks between the title and the body (after the body on the FAQ)"
    headingTypography: "{typography.heading-sm} {colors.ink}, 8px above its list, no rule"
    post: "author (name linking the resume, then title and location), published date (and updated), reading time, tags"
  post-header:
    eyebrow: "section-eyebrow reading Blog / type; Blog links the blog index in {colors.link}, underlined"
    titleTypography: "{typography.display-lg}"
    subtitleTypography: "{typography.subtitle}"
  code-window:
    backgroundColor: "{colors.code-bg}"
    textColor: "{colors.code-ink}"
    border: "1px {colors.hairline-strong}"
    typography: "{typography.code-md}"
    rounded: "{rounded.lg}"
    padding: 24px
    headerHeight: 40px
    pips: "8px, 6px apart: {colors.code-kw} {colors.code-fn} {colors.code-string}"
    syntax:
      functions: "{colors.code-fn}"
      strings: "{colors.code-string}"
      values: "{colors.code-value}"
      comments: "{colors.code-mute}"
      keywords: "{colors.code-kw}"
  code-tab:
    backgroundColor: transparent
    activeBackgroundColor: "{colors.code-tab-active}"
    textColor: "{colors.code-charcoal}"
    activeTextColor: "{colors.code-ink}"
    activeUnderline: "1px {colors.code-hairline-strong}"
    typography: "{typography.code-md}"
    rounded: "{rounded.sm}"
    padding: 6px 12px
  inline-code:
    backgroundColor: "{colors.surface-card}"
    border: "1px {colors.hairline}"
    textColor: "{colors.ink}"
    rounded: "{rounded.xs}"
    padding: 2px 6px
  badge-pill:
    backgroundColor: "{colors.surface-elevated}"
    textColor: "{colors.body}"
    border: "1px {colors.hairline-strong}"
    typography: "{typography.caption}"
    rounded: "{rounded.full}"
    padding: 4px 10px
  status-dot:
    backgroundColor: "{colors.accent-green}"
    rounded: "{rounded.full}"
    size: 8px
    glow: "0 0 8px {colors.status-glow}"
  nav-bar:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.body}"
    activeTextColor: "{colors.ink}"
    activeUnderline: "2px {colors.ink}, 4px offset"
    links: "Projects, Resume, FAQ, Blog (only when posts exist)"
    border: "bottom 1px {colors.hairline}"
    typography: "{typography.button-sm}"
    rounded: "{rounded.none}"
    height: 64px
  nav-mobile-panel:
    backgroundColor: "{colors.canvas}"
    border: "top 1px {colors.hairline}"
    linkTypography: "{typography.heading-sm}"
    divider: "1px {colors.divider-soft}"
    breakpoint: "< 1024px with a mouse or trackpad, < 1440px on touch screens"
    activeUnderline: "2px {colors.ink}, 4px offset"
  theme-switch:
    textColor: "{colors.mute}"
    activeTextColor: "{colors.ink}"
    activeBorder: "1px {colors.ink}, inside the box"
    rounded: "{rounded.sm}"
    size: 32px
    sizeTouch: 44px
  skip-link:
    backgroundColor: "{colors.primary}"
    textColor: "{colors.primary-on}"
    typography: "{typography.button-md}"
    rounded: "{rounded.md}"
    padding: 8px 16px
    visibility: "visually hidden until focused"
  prose:
    textColor: "{colors.body}"
    typography: "{typography.body-lg}"
    maxWidth: 36rem
    headingTypography: "{typography.heading-md} / {typography.heading-sm}"
    linkColor: "{colors.link}"
    listMarkerColor: "{colors.mute}"
  footer:
    backgroundColor: "{colors.canvas}"
    textColor: "{colors.charcoal}"
    border: "top 1px {colors.hairline}"
    typography: "{typography.body-sm}"
    rounded: "{rounded.none}"
    padding: 64px 32px
---

## Overview

The site belongs to a backend and platform engineer and reads like a well set technical publication. Every page sits on `{colors.canvas}`: `#000000` in dark mode and `#ffffff` in light mode. The site follows the visitor's system setting; a light, dark and system switch in the navigation overrides it. Fraunces is used only for `display-xxl` and `display-xl`, at most once per page: the home hero headline, the resume name and the 404 headline. Most pages have none; their titles are Space Grotesk `display-lg`. Where a Fraunces headline appears it is the loudest element on the page, louder than any button or logo, set large with the optical size axis pinned to 144 and the soft and wonky axes off. Everything else is quieter: Space Grotesk for reading, Inter for interface labels, Geist Mono for code, dates and metadata.

Depth comes from translucent ink rather than shadow: 6, 14 and 4 percent white for hairlines, structural borders and dividers in dark mode, and 8, 16 and 5 percent black in light mode, over surfaces a few steps above black. Soft radial glows in the accent colours sit at the top of some sections, never more than one per section and never in the hero.

**Key characteristics**
- A pure black canvas in dark mode and a pure white canvas in light mode; `{colors.ink}` carries headings, `{colors.body}` carries reading text.
- Fraunces only for `display-xxl` and `display-xl`, at most once per page; most pages have none and title in Space Grotesk `display-lg`. Space Grotesk, Inter and Geist Mono keep strict lanes.
- `{component.button-primary}` is the highest-contrast solid surface on the page (white in dark mode, near-black in light mode): at most one per viewport. The 32px logo tile is exempt.
- No drop shadows. The status-dot glow is the only exception.
- Accent colours are signals (status, syntax, links, glows), never fills for buttons or cards.

## Colors

### Brand
- **Primary** (`{colors.primary}`, `#fcfdff` dark, `#0b0b0f` light): `{component.button-primary}` background and the skip link. Scarce by design.
- **Primary on** (`{colors.primary-on}`, `#000000` dark, `#fcfdff` light): label colour on the primary surface.
- **Surface light** (`{colors.surface-light}`, `#f1f7fe` dark, `#26262b` light): hover and pressed state of the primary button.

### Surfaces
- **Canvas** (`#000000` dark, `#ffffff` light): page background. Never near-black or off-white.
- **Surface card** (`#0a0a0c` dark, `#f7f7f8` light): cards, inputs, inline code.
- **Surface elevated** (`#101012` dark, `#f0f0f2` light): badges, ghost buttons.
- **Surface deep** (`#06060a` in both themes): deep wells outside code. Code wells use `code-bg` (see Code wells).
- **Hairline** (6 percent white in dark mode, 8 percent black in light mode): nav and code-header borders.
- **Hairline strong** (14 percent white, 16 percent black): structural borders on cards, code wells, inputs, buttons.
- **Hairline hover** (35 percent white, 45 percent black): hover border for cards and outline or ghost buttons.
- **Divider soft** (4 percent white, 5 percent black): list rows, footer rule, section header rule.

### Text
- **Ink** (`#fcfdff` dark, `#0b0b0f` light): headings, active navigation, values.
- **Body** (86 percent ink; `rgba(252,253,255,0.86)` dark, `rgba(11,11,15,0.86)` light): reading text.
- **Charcoal** (70 percent ink; `rgba(252,253,255,0.7)` dark, `rgba(11,11,15,0.7)` light): subtitles, secondary lines, footer text.
- **Mute** (`#a1a4a5` dark, `#55595c` light): eyebrows, meta lines, keys, inactive labels.
- **Ash** (`#888e90` dark, `#63676b` light): copyright and tertiary text. The lowest-contrast colour allowed for readable text (the darkest on the dark canvas, the lightest on the light canvas).
- **Stone** (`#464a4d` dark, `#c4c7ca` light): disabled foregrounds only. Never for text someone needs to read.

### Accents
- **Green** (`#11ff99` dark, `#008f52` light): healthy status dots. Glow `{colors.accent-green-glow}` behind project sections. Status-dot glow `{colors.status-glow}`.
- **Blue** (`#3b9eff` dark, `#0a64c8` light): links. Glow `{colors.accent-blue-glow}` behind the experience section and the project page, blog post and FAQ headers.
- **Yellow** (`#ffc53d` dark, `#a86f00` light): warnings.
- **Red** (`#ff2047` dark, `#d4072e` light): errors.
- **Orange** (`#ff801f` dark, `#c95a00` light): reserved for a glow; never solid.

### Code wells
A Darcula Darker palette, the same in both themes, because a code well is dark on either canvas. The site's accents are not used inside a well: near-white text on near-black (19.9:1) and the neon accents glared on long blocks.
- **Code bg** (`#1e1f22`): the well, a step off the black canvas.
- **Code ink** (`#a9b7c6`, 8.1:1): plain code text.
- **Code kw** (`#cc7832`, 4.9:1): keywords.
- **Code fn** (`#ffc66d`, 10.6:1): functions, method calls, keys.
- **Code string** (`#7c9b6a`, 5.3:1): strings; Darcula's `#6a8759` lifted to pass 4.5:1.
- **Code value** (`#6897bb`, 5.3:1): numbers and constants, the only blue in a well.
- **Code mute** (`#8c8c8c`, 4.9:1): comments and the file label; Darcula's `#808080` lifted to pass 4.5:1. **Code charcoal** (same value): inactive code tabs.
- **Code tab active** (`#2b2d30`): the active tab; code ink on it is 6.8:1.
- **Code hairline** (10 percent code ink) and **code hairline strong** (22 percent): the header rule and the active-tab underline.

### Light mode
Every colour token also has a light value (`colors-light` above), declared together as `light-dark(<light>, <dark>)` in `src/styles/global.css`. Surfaces step down from white (`#ffffff`, `#f7f7f8`, `#f0f0f2`), ink is `#0b0b0f`, and hairlines are translucent black. Accents are darkened so text keeps 4.5:1 and status dots 3:1 on every surface; `tests/unit/theme-contrast.test.ts` enforces both. Code wells keep the `code-*` palette in both themes. Glows keep their hue at about half the dark opacity. The logo shows the black tile in light mode and the white tile in dark mode.

## Typography

### Families
- **Fraunces** (variable: wght, opsz 9 to 144, SOFT, WONK): only `{typography.display-xxl}` and `{typography.display-xl}`. Always `font-variation-settings: 'opsz' 144, 'SOFT' 0, 'WONK' 0`.
- **Space Grotesk** (variable wght 300 to 700): reading text, subtitles, `{typography.display-lg}` page titles, inline links.
- **Inter** (variable): buttons, card and list headings, captions, small UI text.
- **Geist Mono** (variable): code, dates, meta lines, eyebrows. Tabular figures, no ligatures.

Fallback stacks:
- Fraunces: `Fraunces, Georgia, "Times New Roman", serif`
- Space Grotesk: `"Space Grotesk", ui-sans-serif, system-ui, sans-serif`
- Inter: `Inter, ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, sans-serif`
- Geist Mono: `"Geist Mono", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace`

### Font loading
- Self-host every family through Fontsource variable packages. Never load fonts from Google Fonts or any other third-party host (visitor privacy, GDPR).
- Load the `latin` and `latin-ext` subsets, so accented names and terms render in the site's fonts.
- `font-display: swap`. Preload the Inter latin file on every page and the Fraunces latin file only on a page with a `display-xxl` or `display-xl` heading (the view passes `displayFont`); other pages never download Fraunces.

### Hierarchy

| Token | Size | Weight | Line height | Tracking | Use |
|---|---|---|---|---|---|
| `display-xxl` | 96 to 44px (clamp) | 400 | 1.0 | -0.01em | Landing hero headline. One per page. |
| `display-xl` | 76.8 to 40px (clamp) | 400 | 1.0 | -0.01em | Resume name, 404 headline. |
| `display-lg` | 56 to 32px (clamp) | 400 | 1.2 | -0.02em | Section and page titles (Space Grotesk). |
| `heading-md` | 24px | 500 | 1.25 | -0.0167em | Card titles, role titles, prose `h2`. |
| `heading-sm` | 20px | 500 | 1.3 | -0.015em | List titles, sub-headings, prose `h3`. |
| `subtitle` | 20px | 400 | 1.3 | 0 | Hero and post subtitles. |
| `body-lg` | 18px | 400 | 1.5 | 0 | Long-form prose. |
| `body-md` | 16px | 400 | 1.5 | -0.01em | Default reading text. |
| `body-sm` | 14px | 400 | 1.43 | 0 | Secondary lines, keys, footer. |
| `button-md` | 14px | 500 | 1.43 | 0 | Button labels. |
| `button-sm` | 14px | 500 | 1.43 | 0.025em | Nav links, inline text links. |
| `caption` | 12px | 400 | 1.5 | 0 | Meta lines, eyebrows, badges, copyright. |
| `code-md` | 13px | 400 | 1.6 | 0 | Code and key-value values. |

### Principles
- Display sizes keep `lineHeight: 1.0`; never loosen Fraunces.
- Reading weight stays 400. Hierarchy comes from family and size, not bold.
- Letter-spacing is in `em` so it scales with clamped sizes.
- Line height falls as size rises: 1.0 for display, 1.2 for `display-lg`, 1.25 for `heading-md`, 1.3 for `heading-sm` and `subtitle`, 1.43 to 1.6 for small and reading text. Prose headings use the tokens' line heights, never a literal.

### Language and text
- Content ships in English only, with `lang="en"` on `<html>`; a reader who wants another language uses the browser's translator, so never fix widths on buttons, pills or nav items: translated text runs longer.
- Headings use `overflow-wrap: break-word` and no automatic hyphenation (`hyphens: manual`): automatic hyphenation split short words and product names ("PowerS-hell"), and every heading fits at 320px without it.
- Long-form prose avoids em and en dashes and the `%` sign, and writes date ranges as "X to Y".

## Layout

### Spacing
- 4px base unit. Tokens: xxs 2, xs 4, sm 8, md 12, lg 16, xl 24, xxl 32, xxxl 48, section 96 (64 on mobile), band 128.
- Sections: `{spacing.section}` vertical padding from 768px, `{spacing.section-mobile}` below it and on short screens (under 480px tall, such as a phone in landscape). The hero uses `{spacing.band}` at the top from 768px on screens at least 800px tall.
- Card padding 32px; code window padding 24px.

### Grid and container
- Content max width 1200px with 32px side margins on desktop, 24px on tablet, 16px on mobile.
- Columns: 12 from 1024px, with 24px gutters (32px from 1280px). Below 1024px pages are one column. Long-form pages (project, post, resume, FAQ) use `page-rail`: the title across all 12 columns, the main column in 1 to 7, column 8 as a gap and the rail in 9 to 12, so the page reaches both edges of the 1200px container like the nav above it. Timeline entries and article rows use the same columns. Never leave a `max-w-measure` column alone at the left of the container: at 1440px that left 370 to 560px empty beside the text.
- Card grids: 3 columns from 1024px, 2 from 768px, 1 below.
- Long-form text is capped at about 70 characters per line: `max-w-measure` is 36rem (576px), about 71 characters of 18px Space Grotesk and 79 at 16px. It is in rem, not ch, so every block in the main column (prose, related links, the prev/next cards) ends at one right edge; the main column (559 to 649px) holds it with at most 73px to spare. In Space Grotesk 70ch would be about 100 characters, and Tailwind's `max-w-prose` (65ch) about 93, so neither is used.

## Elevation & Depth

| Level | Treatment | Use |
|---|---|---|
| 0, flat | Canvas, no border | Page, hero, bands |
| 1, card | `surface-card` + 1px `hairline-strong` | Project cards, contact panel, inputs |
| 2, elevated | `surface-elevated` + 1px `hairline-strong` | Badges, ghost buttons, notices |
| 3, code well | `code-bg` + 1px `hairline-strong` | Code windows, prose code blocks, the ask-ai prompt |
| Glow | Radial accent glow at the section top, fading to transparent within about 600px | Experience (blue), projects (green), project pages (blue), blog posts (blue), FAQ (blue) |

There is no shadow language. Never two glows in one section, never a glow in the hero.

## Shapes

| Token | Value | Use |
|---|---|---|
| `none` | 0 | Bands, nav, footer |
| `xs` | 4px | Inline code |
| `sm` | 6px | Code tabs, theme switch options |
| `md` | 8px | Buttons, inputs, skip link |
| `lg` | 12px | Cards, code windows, notices |
| `xl` | 16px | Large panels (contact) |
| `full` | 9999px | Badges, status dots, icon buttons |

## Components

### Buttons
- **`button-primary`**: the `primary` surface with a `primary-on` label (white with a black label in dark mode, near-black with a white label in light mode), 8px radius, 36px tall with a mouse or trackpad, 44px on touch screens. One per viewport. Hover and pressed: `surface-light`.
- **`button-ghost`**: elevated surface, ink label, strong hairline; hover border `hairline-hover`.
- **`button-outline`**: canvas, ink label, strong hairline; hover border `hairline-hover`. Used for the nav Contact button.
- **Contact actions**: every `mailto:` action carries the address. Where it has a row of its own (the hero, the home contact panel, the mobile menu panel, the footer), the address is the visible label, after the 16px mail icon. The header's outline Contact button, which from 640px shares its row with the 44px language and theme controls, shows "Contact" with no icon; the address follows in visually hidden text, so its accessible name is "Contact contact@dylanbryan.net".
- Icons inside buttons are 16px, 8px from the label.

### Navigation
- **`nav-bar`**: 64px, canvas, hairline bottom border, sticky. Left: logo and name. Centre: Projects, Resume, FAQ, Blog (only when posts exist) in `button-sm`; the link for the current section has the selected state (Interaction). Right: `theme-switch` and the outline Contact button (Contact actions). There is no Experience link: Resume covers it, and the home section is titled Work history.
- **`nav-mobile-panel`**: below 1024px with a mouse or trackpad, and below 1440px on touch screens (where the 44px header controls would push the links off centre), the centre links move into a full-height panel opened by a 44px menu button. The button reports `aria-expanded`; Escape closes the panel; focus stays inside while it is open and returns to the button when it closes. The current link has the selected state. Below 640px the panel also holds the Contact button, with the address as its label, and its own `theme-switch`.
- **`theme-switch`**: System, Light and Dark as three icon radios (monitor, sun, moon), `mute`. The checked option has the selected state: an `ink` icon and a 1px `ink` border inside its `rounded-sm` box (32px with a mouse or trackpad, 44px on touch screens), with no fill, so nothing moves when the choice changes. Keyboard focus adds the 2px `ink` outline 2px outside the box, so focus and selection never look alike. Each option has a screen-reader label. System is the default. A choice is stored in `localStorage` and applied by an inline script in `<head>` before first paint. Hidden when JavaScript is off. The mobile panel has its own copy, kept in sync.
- **`skip-link`**: first focusable element, visually hidden until focused, jumps to `main`.

### Content
- **`hero-stripe`**: badges, one `display-xxl` headline capped at 56rem (display text: two even lines at 96px, never held to the measure), a `subtitle` at `max-w-measure` (36rem, about 64 characters of 20px Space Grotesk), then the actions: the `button-primary` View projects, a `button-ghost` Contact action with the mail icon and the address as its label (Contact actions), a text link that downloads the CV PDF (with a download icon), and round 44px (36px with a mouse or trackpad) LinkedIn and GitHub icon links with `rel="me"`. The measure holds only while every device that must show the hero's actions on the first screen (`heroActionsAboveFold` in `tests/e2e/devices.ts`; Responsive Behavior, "Short screens") still shows them. If any of them fails, the subtitle stays at `max-w-3xl` (48rem, about 85 characters) until the shorter subtitle copy lands, then moves to the measure. No Resume button: the nav and the CV link cover the resume. No glow.
- **`section-eyebrow`**: Geist Mono caption, uppercase, `mute`, above every section title.
- **`timeline-item`**: a 1px rail with an 8px ink marker; date range in mono caption, role in `heading-md`, company line in `body-sm`, highlights in `body-md`. On the home page each highlight shows its shorter `cv` text, or its full `text` when `cv` is false; `/resume` shows the full text. A highlight may link its project page on its own line under it, in `link`, always underlined and with no icon (Icons); a run of highlights sharing a project links it once. From 1024px the date, role and company sit in columns 1 to 4 and the highlights in 6 to 12.
- **`project-card`**: level 1 card with date, `heading-md` title (the whole card is one link), summary, up to five stack badges and a "read" label in `link`. Hover changes the border only.
- **`article-row`**: a full-width row separated by `divider-soft`; the title's link covers the whole row. In source, reading and visual order: the `heading-sm` title, which turns `link` on hover; the `body-md` summary; then the meta. The meta is a mono `caption` line in `mute`, its items joined by " / " (hidden from screen readers) and wrapping like a sentence. On the blog the post type leads it, in uppercase `ink` (the label the `post-header` eyebrow shows), then the date; the tags follow as one wrapped line of their own, a list labelled Tags for screen readers, each tag unbroken. A 32px circle with `arrow-right` sits at the right from 768px. From 1024px the title and summary take columns 1 to 7 and the meta moves to 9 to 11: at most three meta items, each starting its own line and wrapping inside the column, then the tags. The meta is never taller than the title and summary. The circle sits in 12.
- **Blog index note**: the line stating that not every post is available in every language (`.claude/rules/blog-content.md`) follows the list, or the empty-state line, 32px (`mt-8`) below it to match the `article-row` vertical padding, in `body-sm` `mute`, on every blog index.
- **`key-value-list`**: rows with a `divider-soft` bottom border; Space Grotesk `mute` key on the left, Geist Mono `ink` value on the right. In split mode, on screens at least 768px wide in landscape, keys are right-aligned and values left-aligned at one shared gutter per list (CSS subgrid); otherwise keys and values are centred and stacked. The home Skills and credentials section uses split mode. Its Education, Certification and Languages lists have one to three rows, too few for a right edge to read as a column, so their keys are left-aligned instead, flush with each list's heading; Core technologies keeps the right-aligned keys. In stacked mode (the page rail) each key is a mono caption eyebrow above its value, both left-aligned. In stacked mode a value may add `body-sm` `charcoal` lines under it (the post author's title and location), or be a row of `badge-pill`s (a project's Stack, a post's Tags). A value that is a link (the post author's name) is `link` and always underlined, and hover changes its colour only: beside the `ink` values in the same list, `link` is 2.74:1 in dark and 3.43:1 in light, so colour alone cannot mark it. The `post-header` eyebrow link follows the same rule.
- **`badge-pill`**: elevated pill, strong hairline, caption text, optional `status-dot`.
- **`status-dot`**: 8px circle. Green with a soft glow and a slow pulse for healthy, yellow for warning, red for error. The pulse stops under reduced motion.
- **`faq-item`**: a native `<details>` row with a `divider-soft` bottom border (the section header's rule is the line above the first row). The `<summary>` holds the question as an Inter `heading-sm` `ink` `<h2>` and a 20px `mute` chevron that turns over when open, with no transition. Hovering the summary turns the chevron `ink` over 150ms, colour only; the question is already `ink`. The first item is open on load through the `open` attribute in the HTML, so it needs no JavaScript and shifts nothing; the others start closed. The answer is Space Grotesk `body-md` at `max-w-measure`, followed by a mono caption "Related projects" and `link` rows to the write-ups, always underlined (Icons). Answers are in the HTML while closed, so they are readable without JavaScript: each question shows and its answer opens on click. The `id` sits on the `<details>`, and a small script in the view opens it on load and on `hashchange`, so a link to `/faq#<id>` opens its answer only when JavaScript runs (the first stays open as well); without it the page scrolls to the question, which stays closed.
- **`ask-ai`**: a level 1 card in the `/faq` rail (below the questions on phones) and in the `/resume` main column (after Professional experience, so the first screen is the resume itself). It lays out by its own width (a CSS container query), not the viewport's: under 24rem the prompt and the Copy button stack. It holds:
  - an Inter `heading-sm` title and a `charcoal` line of explanation;
  - the prompt in a `code-bg` well with `color-scheme: dark`, so the well stays dark in both themes like a code well; the prompt is Geist Mono, selectable, and points at `/llms-full.txt`;
  - a ghost Copy button, hidden without JavaScript;
  - outline buttons that open ChatGPT, Claude and Perplexity in a new tab with the prompt prefilled.
  No primary button, so the resume rail's Download PDF stays the one primary action on the page.
- **`page-rail`**: from 1024px, a column beside a long-form page's body (columns 9 to 12) holding the page's facts: role, dates and stack on a project; the author (the name, linking to the resume, over the resume title and location), the date, reading time and tags on a post (the type is in the `post-header` eyebrow); contacts, the CV PDF, core technologies and languages on the resume; `ask-ai` on the FAQ. Facts are one stacked `key-value-list` per group; a fact whose value is a set (a project's Stack, a post's Tags) is the list's last row, with `badge-pill`s as its value. A rail section with a list of its own (the resume's Core technologies and Languages) is headed by an Inter `heading-sm` `ink` `h2`, as the `ask-ai` title is, 8px above the list and with no rule, so a heading never looks like the mono keys below it. Section heads in the resume's main column keep the mono eyebrow with its rule. A short rail (project, post) stays in view 96px below the top while the body scrolls; a tall one (resume, FAQ) scrolls with the page. Below 1024px it stacks between the title and the body (after the body on the FAQ). Its top lines up with the body's first line.
- **`post-header`**: a `section-eyebrow` line reading Blog / type. Blog links the blog index, in `link` and always underlined (beside `mute` text, colour alone cannot mark it), with a `tap-target`; the type label follows in `mute`. Then the `display-lg` title and the `subtitle`.
- **`prose`**: long-form wrapper for Markdown bodies: `body-lg`, at `max-w-measure` (36rem), Inter headings, no top margin on the first element, blue underlined links, `mute` list markers, code blocks styled as code wells, inline code on `surface-card`.

### Code
- **`code-window`**: code well on `code-bg` with a 40px header holding three 8px pips (`code-kw`, `code-fn`, `code-string`, 6px apart) and either a file label or a tab list. Syntax follows Darcula: plain text `code-ink`, keywords `code-kw`, functions and keys `code-fn`, strings `code-string`, values `code-value`, comments `code-mute`.
- **`code-tab`**: Geist Mono, `code-charcoal`; active tab gets `code-tab-active`, `code-ink` and a `code-hairline-strong` underline. Tabs follow the ARIA tabs pattern (arrow keys, Home, End).
- **`inline-code`**: `surface-card` chip with a hairline border.

### Inputs
- **`text-input`**: `surface-card`, strong hairline, 8px radius, 40px tall (48px on mobile). Focus turns the border `ink`; no ring.

### Footer
- **`footer`**: canvas, hairline top border, charcoal `body-sm`. Columns for identity, pages and external profiles, then a `divider-soft` rule above the copyright line.

## Interaction

- **Focus**: every interactive element shows a 2px `ink` outline with a 2px offset on `:focus-visible`. Inputs show focus through their border instead.
- **Selected state**: the current or chosen item in a set (the nav link for the current section, the current language, the checked theme) is `ink` plus a mark that does not depend on colour: a 2px `ink` underline 4px below the text for a text item, a 1px `ink` border inside the box for an icon item (20.6:1 on the dark canvas, 19.6:1 on the light one). Never a fill alone (`surface-elevated` is 1.1:1 on canvas) and never `hairline-hover` (2.998:1 on black). Hover changes the colour only and never adds the mark. An inline selected text item (a nav link, a language pill) is `inline-block` with 4px of vertical padding, so its 2px underline 4px below the text stays visibly apart from the 2px focus outline 2px outside the box: focus and selection never merge.
- **Hover**: colour and border changes only, 150ms. No translation, scaling or lift.
- **Motion**: the status-dot pulse is the only animation. Under `prefers-reduced-motion: reduce` all animation and transitions stop.
- **Icons**: inline SVG at 16px or 20px, 1.5px stroke, `currentColor`. Decorative icons are hidden from assistive technology. No icon fonts. An icon names an action or a destination (mail, download, print, copy, globe, a brand mark, a chevron), never decorates a link. Arrows are rationed:
  - `arrow-right` appears only in the `article-row` circle.
  - `arrow-outward` (north-east) appears only on a link that leaves the site or opens a new tab, after its label (the `ask-ai` buttons). A link whose icon already names an outside destination (LinkedIn, GitHub, mail) takes no arrow.
  - Every other link, button and card has no arrow. An internal text link set beside `body` text (a timeline or resume project link, an FAQ related project) is always underlined, and hover changes its colour to `ink`: `link` against `body` is 1.99:1 in dark and 2.39:1 in light, so colour alone cannot mark it. Other standalone text links ("View all", "All projects") are `link` and underline on hover.
- **Contrast**: reading text uses `ash` or stronger on canvas and both surfaces, in both themes.

## Do's and Don'ts

### Do
- Keep every page on `canvas`.
- Use one `button-primary` per viewport and make every other action ghost, outline or a text link.
- Set a `display-xxl` or `display-xl` heading in Fraunces with its variation settings, at most one per page; every other title is Space Grotesk `display-lg`.
- Keep the type lanes strict: Space Grotesk to read, Inter for UI, Geist Mono for code and metadata.
- Build depth from surfaces and hairlines.
- Self-host fonts.
- State facts plainly; every number on the site comes from the resume or a write-up.

### Don't
- Don't use near-black or off-white page backgrounds.
- Don't add drop shadows to cards, buttons or code wells.
- Don't use accent colours as button or card fills.
- Don't loosen Fraunces line height or use its default soft and wonky shapes.
- Don't use bold body text for emphasis.
- Don't put a glow in the hero or two glows in one section.
- Don't load fonts or icons from third-party hosts.
- Don't lead with photography.

## Responsive Behavior

Mobile first: base styles are for phones, and each breakpoint adds to them with `min-width`. Breakpoints are Tailwind's, all in rem (one unit keeps them in order, and they follow the reader's font size). They sit where the layout needs them; the devices below test them.

| Tier | Width | Devices (CSS px, October 2026) | Changes |
|---|---|---|---|
| Base | below 640px | All phones in portrait: Galaxy S26 360, iPhone 18 Pro 402, Pixel 11 about 412, Galaxy S26+ and Ultra 412, iPhone 18 Pro Max 440 | Everything 1-up; menu button; 16px margins; section padding 64px; hero headline clamps toward 44px |
| `sm` | 640 to 767px | iPad mini 744, narrow windows | Language, theme and Contact move into the header; footer 2-up |
| `md` | 768 to 1023px | iPad Air and Pro 11 in portrait (820, 834), phones in landscape (874 to 956) | Card grids 2-up; 24px margins; section padding 96px (64px when under 480px tall) |
| `lg` | 1024 to 1279px | iPad Air and Pro 13 in portrait (1024, 1032), 11-inch iPads in landscape (1180, 1210), a 1200px or 1280px laptop (1263px with a Windows scrollbar) | Inline nav with a mouse or trackpad (touch screens keep the menu button until 1440px); card grids 3-up; contact panel beside its text; the 12-column grid: long-form pages put a `page-rail` beside the body, and timeline entries and article rows split into columns |
| `xl` | 1280 to 1439px | 1366x768 laptops, 13-inch iPads in landscape (1366, 1376) | Margins 32px |
| `2xl` | 1440px and up | 1536x864 laptops, 1920x1080 and 1920x1200 screens | Inline nav on touch screens too; the 1200px column stays centred; nothing widens |

Input and height decide some things that width cannot:
- **Touch:** with a coarse pointer (phones and tablets, at any width) every control outside running text has a 44px hit area. Buttons, icon links and theme options are 44px and shrink to 36 or 32px only with a fine pointer. Standalone links get an invisible 44px hit area (`tap-target`) that leaves the layout as it is; links stacked in a list get a real 44px row (`tap-row`); the language pills get a real 44px box (`tap-size`). With a mouse or trackpad, everything meets WCAG 2.5.8 through size or spacing. Links inside sentences are exempt.
- **Short screens:** under 480px tall (a phone in landscape), sections keep the 64px mobile padding; the hero's 128px band needs at least 800px of height. The hero headline is on the first screen on every tested device, and its links on every tablet and desktop from 720px tall; at 600px tall the sticky header carries the same links.

- No page may scroll horizontally at 320px (WCAG 1.4.10 reflow, which is also 200 percent zoom at 640px) in any language. `tests/e2e/breakpoints.spec.ts` checks the device matrix in `tests/e2e/devices.ts`.
- Glows keep their opacity at every width.

## Print

The resume prints as a CV document, not as the screen layout. `src/components/ResumeDocument.astro` renders it from the resume YAML. It is hidden on screen and is the only visible content in print. Its layout follows the evidence ledger's one-page CV (the stylesheet in the ledger's `tools/check_cv_length.py`): A4 with 14mm top and bottom and 16mm side margins, Helvetica Neue, a 10pt body at 1.32 line height in `#111` on white in either theme. The 20pt bold name has no title line under it, only two `#333` contact lines joined by middle dots: location, email and website, then LinkedIn and GitHub. Section headings are bold, uppercase and slightly tracked, over a 0.6pt `#888` rule. Each role is a bold "Role, Company" line over a `#444` date and location line. Sections, in order: Profile, Core technologies, Professional experience, Selected projects (one "Name: sentence" bullet per project), Education and certification (one plain line each), Languages (one line). Heading and header sizes scale with the body size. Contact links show in display form, with no scheme, and the phone number never appears.

`pnpm resume:pdf` renders `public/downloads/dylan-bryan-resume.pdf`. It tries 10pt, then 9.5pt, then 9pt for one page, and otherwise uses 10pt over two pages. It records the result in `src/data/resume-print.json`, which also sets the density the browser's Print uses. Headings never end a page, a role's header stays with its first bullet, and bullets do not split. On `/resume`, Download PDF is the page's `button-primary` and Print is ghost.

## Share cards

Every indexable page has a 1200 by 630 PNG share card (`og:image`), rendered at build time by `src/lib/og-render.ts` from the registry in `src/lib/og-cards.ts`. Cards are dark in both themes, because a link preview cannot follow the reader's theme: `{colors.canvas}` black, with the page's section glow anchored at the top (none on the home, resume and blog cards, as on their pages).

- **Header:** a Geist Mono uppercase eyebrow in `{colors.mute}` (location, employer and dates, or the page eyebrow).
- **Title:**
  - Page titles are Space Grotesk 400 at 64px, -0.02em, at most three lines.
  - A title over 60 characters steps down to 52px and four lines.
  - The name on the home and resume cards is Fraunces 400 at 128px.
- **Subtitle:** Space Grotesk in `{colors.body}`, two lines at most.
- **Pills:** up to five pills (stack or tags), Geist Mono, `{rounded.full}`, with a 1px `{colors.hairline-strong}` border.
- **Footer:** the white logo tile, the name in Inter 500 (left out when the name is already the title), and the domain in Geist Mono on the right.

There are no shadows and no `button-primary` surface. The renderer (satori) cannot set variable font axes, so cards use the static Fontsource cuts (`@fontsource/fraunces`, `space-grotesk`, `inter`). Fraunces 400 is close to, but not exactly, the site's `'opsz' 144, 'SOFT' 0, 'WONK' 0` setting.

## Iteration Guide

1. Change one component at a time and reference tokens by name (`{colors.surface-card}`, `{rounded.lg}`).
2. Add variants as separate entries (`-pressed`, `-active`, `-disabled`).
3. Keep `{colors.primary}` scarce.
4. Mirror every token change in `src/styles/global.css` and keep `tests/unit/design-tokens.test.ts` passing.

## Known Gaps

- The web manifest stays black, and the browser `theme-color` follows the system setting, not a choice made with the theme switch.
- Form components beyond the text input are not specified; add them when a form exists.
- Glow shapes are standardised only by colour, anchor and fade distance.
