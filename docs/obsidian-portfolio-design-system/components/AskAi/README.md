# AskAi

A level 1 card with a prompt visitors can hand to an assistant: an Inter `heading-sm` title, a `charcoal` explanation, the prompt in a `surface-deep` well, a ghost Copy button and outline buttons that open assistants in a new tab.

**Props**: `title`, `text`, `prompt` (points at `/llms-full.txt`), `targets` (`[{label, href}]` with the prompt prefilled).

- The well stays dark in both themes (`color-scheme: dark`, `code-ink` text) and the prompt is selectable.
- Lays out by its own width: under 24rem the prompt and Copy stack.
- Outward links carry `arrow-outward` after the label. No primary button: the page's one primary stays elsewhere.
- Hide Copy when JavaScript is off.
