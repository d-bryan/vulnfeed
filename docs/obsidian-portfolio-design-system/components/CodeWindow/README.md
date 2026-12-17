# CodeWindow

A code well on `code-bg` (Darcula Darker), 1px `hairline-strong`, `radius-lg`, a 40px header with three 8px pips and either a file label or code tabs, then `code-md` at 24px padding.

**Props**: `label` (file label, or the tab list's accessible name), `code`, or `tabs` (`[{label, code}]`). `code` is a string or an array of strings and `[kind, text]` pairs, kind one of `kw`, `fn`, `str`, `val`, `com`.

- Syntax follows Darcula: plain text `code-ink` (grey-blue), keywords `code-kw` (orange), functions `code-fn` (gold), strings `code-string` (green), values `code-value` (muted blue, the only blue in the well), comments `code-mute` (grey).
- Every syntax colour holds 4.5:1 or more on `code-bg`, and plain text sits at 8.1:1 rather than near-white on black, so long blocks read without glare.
- The well and its syntax colours are the same in both themes; that is why the `code-*` tokens hold one value. Never put `ink` or `body` inside a well.
- Pips: `code-kw`, `code-fn`, `code-string`, 6px apart.
- Code tabs: Geist Mono, `code-charcoal`; the active tab gets `code-tab-active`, `code-ink` and a `code-hairline-strong` underline. ARIA tabs pattern: arrow keys, Home, End.
- Prose code blocks and the `AskAi` prompt use the same well.
