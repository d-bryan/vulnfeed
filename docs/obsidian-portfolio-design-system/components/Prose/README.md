# Prose

The wrapper for Markdown bodies: `body-lg` in `body` at `measure` (36rem), Inter `heading-md` for `h2` and `heading-sm` for `h3`, no top margin on the first element.

**Props**: `children` (the rendered Markdown).

- Links `link`, underlined; hover `ink`. List markers `mute`.
- Code blocks render as code wells; inline code on `surface-card` with a `hairline` border.
- Copy rules: no em or en dashes, no `%` sign, date ranges as "X to Y".
