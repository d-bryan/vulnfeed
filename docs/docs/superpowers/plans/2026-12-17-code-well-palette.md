# Code Well Palette Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Code blocks and diagrams on the docs site use the design system's Darcula code wells, with each kind of word in its own colour.

**Architecture:** `ec.config.mjs` builds the Expressive Code theme from `tokens.css`, and `astro.config.mjs` builds the Mermaid theme the same way. Both change their token names; the code theme also gets new scope rules. Tests read the built site, because that is where a grammar or a contrast setting can change a colour.

**Tech Stack:** Astro, Starlight, Expressive Code (Shiki), Mermaid, `node --test`.

**Spec:** `docs/superpowers/specs/2026-12-17-code-well-palette-design.md`

## Global Constraints

- Paths are relative to `docs/`. Run `make` through `mise exec --`.
- Never edit `obsidian-portfolio-design-system/`. Read colours with `readTokens`, never as literals.
- No new dependency. Conventional commits with scope `docs`.

## Review Focus

- A grammar that files many words under one scope (Java import paths, shell arguments): they stay plain. Task 1.
- Expressive Code changing a token's colour for contrast: every colour on the page is a token. Task 1.
- A later palette change that drops below 4.5:1, now that nothing corrects it: a token test fails. Task 1.
- Mermaid deriving a near-black shade for table rows or groups: both are pinned. Task 2.
- Narrow screens and light mode: no sideways page scroll at 320px, same well in both themes. Task 3, in a browser.

---

### Task 1: Code blocks

**Files:**
- Modify: `ec.config.mjs`
- Test: `scripts/test/tokens.test.mjs`, create `scripts/site-test/code-wells.test.mjs`

- [ ] **Step 1: Write the tests.** In `tokens.test.mjs`: `code-bg` is the same in both themes, and `code-ink`, `code-kw`, `code-fn`, `code-string`, `code-value`, `code-mute` and `code-charcoal` are each at least 4.5:1 on it. In `code-wells.test.mjs`, from the `<pre data-language>` blocks in `dist/`: every colour is one of the six syntax tokens, and these words have only the listed token:

| Language | `code-kw` | `code-fn` | `code-ink` |
|---|---|---|---|
| ts | `const`, `import`, `return`, `await` | `writeHead`, `getCve`, `CveApi` after `new` | `res`, `console`, `basePath` in `const basePath` |
| go | `func`, `return`, `string` | `ListCvesByCpe`, `Println` | `fmt`, `defaultURL` |
| java | `import`, `public`, `new`, `var` | `getItems`, `println` | `io`, `github`, `dbryan`, `?` |
| python | `import`, `if`, `else` | `list_cpes`, `print` | `page`, `os` |
| sh | | `curl`, `podman` | `compose`, `run` |

- [ ] **Step 2: Run them on the current build.** `node --test scripts/site-test/code-wells.test.mjs`. Expected: FAIL.
- [ ] **Step 3: Change the theme.** `surface-deep` becomes `code-bg`; pips use `code-kw`, `code-fn`, `code-string`; the copy tooltip uses `code-tab-active`; `minSyntaxHighlightingColorContrast: 0`; scope rules as the table says.
- [ ] **Step 4: Run `make test test-site`.** Expected: PASS.
- [ ] **Step 5: Commit** `feat(docs): use the Darcula code wells in code blocks`.

### Task 2: Diagrams

**Files:**
- Modify: `astro.config.mjs`, `src/styles/obsidian-starlight.css`
- Test: `scripts/site-test/code-wells.test.mjs`

- [ ] **Step 1: Write the test.** The built Mermaid config has `background`, `clusterBkg`, `edgeLabelBackground`, `rowOdd` and `rowEven` equal to `code-bg`, and `primaryColor`, `secondaryColor`, `tertiaryColor` and `noteBkgColor` equal to `code-tab-active`. No built rule for `pre.mermaid` uses `surface-deep`. `code-mute` is at least 3:1 on `code-bg` and on `code-tab-active`.
- [ ] **Step 2: Run it.** Expected: FAIL.
- [ ] **Step 3: Change the theme variables and the well's background**, and the contrast figures in the comment (4.90:1 on the well, 4.11:1 on boxes).
- [ ] **Step 4: Run `make test test-site`.** Expected: PASS.
- [ ] **Step 5: Commit** `feat(docs): put diagrams on the code well background`.

### Task 3: Guidance and the final check

**Files:**
- Modify: `../.claude/skills/obsidian-design/SKILL.md`, `README.md`

- [ ] **Step 1:** The skill's code block rule names `code-bg` and the `code-*` tokens, and bans the accents in a well. README's "Upgrading Starlight" list says the code theme depends on grammar scopes, and which test checks them.
- [ ] **Step 2:** Run `make test lint build test-site`. Expected: PASS.
- [ ] **Step 3:** In a browser, look at TypeScript, Go, Java, Python, terminal, flow diagram and database pages at 1280px in both themes, and at 320px: no sideways page scroll.
- [ ] **Step 4: Commit** `docs(docs): describe the new code wells`.
