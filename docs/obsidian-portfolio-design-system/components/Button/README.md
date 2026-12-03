# Button

Three variants: `primary` (the `primary` fill with a `primary-on` label), `ghost` (`surface-elevated`, `hairline-strong` border) and `outline` (`canvas`, `hairline-strong` border).

**Use** at most one `primary` per viewport, for the action the view exists for (View projects, Download PDF). Every other action is `ghost`, `outline` or a text link. The nav Contact button is `outline`.

**Props**: `variant` (`primary` | `ghost` | `outline`), `href` (renders an `a`), `icon` (an icon name such as `mail`, `download`, `copy`, or your own SVG node), `iconAfter` (`arrow-outward` only, for links that leave the site), `iconOnly` (round 36px icon button; `children` becomes its screen-reader label), `pressed`, plus any native button or anchor attribute.

- 36px tall with a fine pointer, 44px on touch (`control-height`, `control-height-touch`); 8px 16px padding; `radius-md`.
- Hover: `primary` turns `surface-light`; `ghost` and `outline` turn the border `hairline-hover`. 150ms, colour only, never a lift.
- Focus: 2px `ink` outline, 2px offset.
- Every `mailto:` action carries the address: as the visible label after the 16px `mail` icon when it has its own row; as visually hidden text after "Contact" in the header.
- Never fixed widths: labels are translated by the browser and run longer.
- Don't fill a button with an accent colour.
