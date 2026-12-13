# TimelineItem

One role: a 1px `hairline-strong` rail with an 8px `ink` marker, the date range in mono `caption`, the role in `heading-md`, the company in `body-sm` `charcoal`, highlights in `body-md`.

**Props**: `dates` ("X to Y", no dashes), `role`, `company`, `highlights` (`[{text, project: {href, label}}]`).

- Home shows each highlight's shorter cv text; `/resume` shows the full text. The consumer picks which.
- A highlight's project link sits on its own line, `link`, always underlined, no icon; a run of highlights sharing one project links it once (handled for you).
- 48px below each item.
