# Section

A page band: `canvas`, section padding, an optional radial glow anchored at the top, and a header with a `SectionEyebrow` over a `display-lg` title and a `divider-soft` rule.

**Props**: `id`, `eyebrow`, `title`, `glow` (`blue` | `green` | `orange` | `red`), `children`.

- Padding `space-section` (96px) from 768px, `space-section-mobile` (64px) below it and under 480px tall.
- Glows: `accent-blue-glow` behind Work history, project pages, blog posts and the FAQ header; `accent-green-glow` behind projects. Never two in one section, never in the hero; the glow fades within `glow-fade` and keeps its opacity at every width.
