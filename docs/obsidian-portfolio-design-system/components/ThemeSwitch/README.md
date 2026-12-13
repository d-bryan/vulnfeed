# ThemeSwitch

System, Light and Dark as three icon radios (monitor, sun, moon).

**Props**: `value` (`system` | `light` | `dark`; default `system`), `onChange`, `name`.

- Options are `mute`, 32px (44px on touch) `radius-sm` boxes. The checked option is `ink` with a 1px `ink` border inside the box, no fill, so nothing shifts.
- Keyboard focus adds the 2px `ink` outline 2px outside the box, so focus and selection never look alike.
- The consumer stores the choice in `localStorage` and applies it from an inline `<head>` script before first paint; hide the switch when JavaScript is off.
