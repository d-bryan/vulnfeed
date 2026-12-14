# NavBar

The sticky 64px header: logo tile and name on the left, section links in the centre, `ThemeSwitch` and the outline Contact button on the right.

**Props**: `name`, `monogram` (text in the 32px logo tile until a real logo file is supplied), `homeHref`, `links` (`[{label, href, current}]`; Projects, Resume, FAQ, and Blog only when posts exist), `email`, `theme`, `onThemeChange`, `menuOpen`.

- `canvas` background, `hairline` bottom border, links in `button-sm` `body`; hover turns them `ink`.
- The current link gets the selected state: `ink` plus a 2px `ink` underline 4px below the text. Never a fill.
- Below 1024px wide (below 1440px on touch screens) the links move into `NavMobilePanel`, opened by a 44px menu button that reports `aria-expanded`. Theme and Contact join the header from 640px.
- The Contact button reads "Contact" with the address in visually hidden text.
- No Experience link: Resume covers it.
