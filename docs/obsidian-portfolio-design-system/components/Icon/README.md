# Icon

Inline SVG icons on a 24 grid, 1.5px stroke at 16px or 20px, drawn in `currentColor`.

**Props**: `name` (`mail`, `download`, `print`, `copy`, `globe`, `chevron-down`, `arrow-right`, `arrow-outward`, `monitor`, `sun`, `moon`, `menu`, `close`), `size` (16 or 20), `label` (only for a meaningful icon; decorative icons are hidden from assistive technology).

- An icon names an action or a destination, never decorates a link.
- `arrow-right` appears only in the `ArticleRow` circle; `arrow-outward` only after links that leave the site or open a new tab. A link whose icon already names an outside destination takes no arrow.
- LinkedIn and GitHub marks are not drawn here: pass the official SVGs as nodes.
