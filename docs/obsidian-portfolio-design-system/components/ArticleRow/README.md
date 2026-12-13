# ArticleRow

A full-width row: `heading-sm` title, `body-md` summary, then a mono `caption` meta line in `mute`, then tags. The title link covers the whole row.

**Props**: `href`, `title`, `summary`, `type` (leads the meta in uppercase `ink`), `meta` (strings; at most three items counting the type), `tags`.

- `divider-soft` bottom border, 32px vertical padding. The title turns `link` on hover.
- Meta items join with " / " (hidden from screen readers); tags are a list labelled Tags, each unbroken.
- A 32px round `arrow-right` circle sits at the right from 768px: the only `arrow-right` in the system.
- From 1024px: title and summary in columns 1 to 7, meta stacked in 9 to 11, the circle in 12. The meta is never taller than the title and summary.
