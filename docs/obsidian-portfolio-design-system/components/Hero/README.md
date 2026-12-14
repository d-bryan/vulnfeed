# Hero

The home page opener: badges, one `display-xxl` Fraunces headline, a `subtitle`, then the action row.

**Props**: `badges` (`[{label, status}]`), `headline`, `headingLevel` (`xxl` default, `xl` for the resume name or 404), `subtitle`, `projectsHref`, `email`, `cvHref`, `cvLabel`, `socials` (`[{label, href, icon}]`; pass the official LinkedIn and GitHub SVG marks as `icon`, the fallback is a mono abbreviation).

- The headline is the loudest thing on the page and the only Fraunces on it; capped at `headline-max` (56rem), two even lines at 96px.
- The subtitle sits at `measure` (36rem) in `charcoal`.
- Actions: the one `primary` (View projects), a `ghost` Contact with the `mail` icon and the address, a text link that downloads the CV PDF, and round icon links with `rel="me"`. No Resume button.
- Padding `space-band` on top from 768px on screens 800px tall or more, `space-section` below.
- Never a glow in the hero.
