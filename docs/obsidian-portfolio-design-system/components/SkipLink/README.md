# SkipLink

The first focusable element on every page: visually hidden until focused, then a `primary` button that jumps to `main`.

**Props**: `href` (default `#main`), `children` (default "Skip to content").

- Uses the `button-md` label and `radius-md`, like `button-primary`; it does not count against the one-primary-per-viewport rule because it only shows on focus.
