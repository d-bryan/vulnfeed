# ProjectCard

A level 1 card: date, `heading-md` title, summary, up to five stack badges and a "Read" label. The whole card is one link.

**Props**: `href`, `date`, `title`, `summary`, `stack` (strings; the first five show), `readLabel`.

- `surface-card`, 1px `hairline-strong`, `radius-lg`, 32px padding, `body-md` in `body`.
- Hover changes the border to `hairline-hover` only; no lift, no shadow, no arrow.
- Grids: 3 columns from 1024px, 2 from 768px, 1 below (`.ob-grid`).
