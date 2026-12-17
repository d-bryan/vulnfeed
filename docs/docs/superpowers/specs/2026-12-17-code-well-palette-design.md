# Code well palette: design

Date: 2026-12-17. Status: approved by the owner after a preview of the built site.

## Why

Long code blocks on the docs site were hard to read. The owner's screenshots showed three causes: near-white text and neon accents on near-black, one colour on too many words (in `server.ts` objects, properties and calls were all blue, and nearly every `const` name yellow), and keywords that looked like plain text. The design system now has a Darcula palette for code wells (`code-bg`, `code-kw` and new values for the other `code-*` tokens). The site has to use it.

## Goals

- Every code block matches the design system's `CodeWindow` spec, in both themes: the exact token colours, on `code-bg`.
- Keywords and built-in types are `code-kw`. Function names, method calls and keys are `code-fn`. Strings, values and comments take their tokens. Objects, properties, variables, type names, package paths, operators and punctuation are `code-ink`.
- Mermaid diagrams use the same well.

## Not in scope

Page layout, snippet text, `web/` (it does not use the design system) and the files in `obsidian-portfolio-design-system/`, which stay read only.

## Constraints

- Colours are read from `tokens.css` through `readTokens`, never copied.
- No new dependency.
- Expressive Code raises any syntax colour below 5.5:1 by default, which would change strings, values, keywords and comments. That is turned off, so a test has to hold the palette at 4.5:1.

## Approaches

- **A. Swap the colours only.** Smallest change, but the wall of blue becomes gold and keywords stay plain.
- **B. Swap the colours and correct the highlighting rules.** Picked by the owner. The rules need a check per language.
- **C. Build a `CodeWindow` component for the site.** Copy button, file tabs and wrapping would have to be rebuilt, and it still needs B's rules.

## Decided with the owner

- Diagrams move to `code-bg`. Boxes are `code-tab-active`, because the old near-black fill reads as a hole in the lighter well.
- In Java, only `import` is a keyword in an import line; the package path is plain.
- Approved in the preview: in terminal blocks the command is `code-fn`, flags are `code-value` and unquoted words are plain; table rows in database diagrams share the well's background; grouped boxes are an outline with no fill.

## Left to the builder

The exact TextMate scopes, and how the tests read the built site.
