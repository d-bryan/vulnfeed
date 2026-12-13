# FaqItem

A native `<details>` row: the question as an Inter `heading-sm` `ink` `<h2>`, a 20px `mute` chevron, and the answer in `body-md` at `measure`.

**Props**: `id` (on the `<details>`, for `/faq#id` links), `question`, `answer` (string or nodes), `related` (`[{href, label}]`, shown under a "Related projects" eyebrow, always underlined), `open`.

- Open the first item through the `open` attribute in the HTML; the others start closed.
- Hovering the summary turns the chevron `ink` over 150ms; it turns over when open with no transition.
- `divider-soft` bottom border; the section header rule is the line above the first item.
- Answers stay in the HTML so they read without JavaScript; the consumer opens a `#id` target on load and on `hashchange`.
