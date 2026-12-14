# CodeWindow

A code well: `surface-deep`, 1px `hairline-strong`, `radius-lg`, a 40px header with three 8px pips (red, yellow, green, 6px apart) and either a file label or code tabs, then `code-md` at 24px padding.

**Props**: `label` (file label, or the tab list's accessible name), `code`, or `tabs` (`[{label, code}]`). `code` is a string or an array of strings and `[kind, text]` pairs, kind one of `kw`, `fn`, `str`, `val`, `com`.

- Syntax: functions and keys `code-fn`, strings `code-string`, values `code-value`, comments `code-mute`, keywords `code-ink`.
- The well and its syntax colours stay dark in both themes; that is why the `code-*` tokens hold one value.
- Code tabs: Geist Mono, `code-charcoal`; the active tab gets `code-tab-active`, `code-ink` and a `code-hairline-strong` underline. ARIA tabs pattern: arrow keys, Home, End.
- The pips are the only place red, yellow and green appear together.
