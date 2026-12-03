# NavMobilePanel

The full-height menu panel below the nav breakpoint: links in `heading-sm`, separated by `divider-soft`, then the Contact action with the address as its label and its own `ThemeSwitch`.

**Props**: `links`, `email`, `theme`, `onThemeChange`, `onClose` (called on Escape).

- `canvas` background, `hairline` top border; each link is a real 44px row.
- The current link carries the selected underline.
- The consumer traps focus inside while open and returns it to the menu button on close.
