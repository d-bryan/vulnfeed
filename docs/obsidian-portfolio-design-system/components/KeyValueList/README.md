# KeyValueList

Rows of facts with `divider-soft` borders: a `mute` key and a Geist Mono `code-md` `ink` value.

**Props**: `mode` (`split` | `stacked`), `alignKeys` (`right` default, `left` for short lists under their own heading), `items` (`[{key, value, href, extra, badges}]`).

- `split`: from 768px in landscape, keys right-aligned and values left-aligned on one shared gutter (subgrid); otherwise centred and stacked. Keys in Space Grotesk `body-sm`.
- `stacked` (the page rail): each key is a mono `caption` eyebrow above its value. `extra` adds `body-sm` `charcoal` lines; `badges` turns the value into a row of `Badge`s and belongs on the last row.
- A link value is `link`, always underlined; hover changes colour only (`link` beside `ink` is under 3.5:1, so colour alone cannot mark it).
