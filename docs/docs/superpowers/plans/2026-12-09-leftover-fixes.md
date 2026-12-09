# Leftover fixes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** No authored page links a sibling repo's planning docs, spikes or server source; fix the `meta` rowid sentence and one code block's comment alignment.

**Architecture:** Content edits to authored pages under `src/content/docs/`, plus one `node:test` guard in `scripts/test/` that walks the authored pages the way `scripts/test/stale-terms.test.mjs` does.

**Tech Stack:** Astro Starlight (MDX/Markdown pages), Node ESM tests with `node:test`, make targets run through mise.

**Spec:** `docs/superpowers/specs/2026-12-09-leftover-fixes-design.md`

## Global Constraints

- Copy rules: first person, sentence case, no em or en dashes, no `%` in long-form prose, no emoji.
- Content only: no layout, style or component change. The home card stays where it is in Key decisions.
- Sibling repos are read-only; never write to them, even from the shell. Read them only through `git show <sha>:<path>`.
- Generated output (`src/content/docs/reference/`, `src/data/`, `public/openapi/`) is never hand-edited.
- Links use the SHAs the site already pins: vulnfeed `bb5683e4eb6188c646920223042456a925c2616e`, vulnfeed-client `a4a29c131e6871932bbfe35ddf0f383ed820fc58`, vulnfeed-charts `cd14886a51538d5e5ce0b6f299e875c5b80e2af8`.
- No new links to server source code, spike results or planning docs (owner, 2026-12-09). Code is a reference for writing accurate copy only.
- Conventional Commits; commits end with the session's attribution trailers.

## Review Focus

1. A guard regex that matches nothing passes vacuously: the test file checks its own pattern against strings it must and must not match.
2. A new `#anchor` that does not exist on GitHub lands at the top of the README: every new fragment is checked against the target README's headings at the pinned SHA (GitHub slug: lowercase, spaces to `-`, punctuation dropped).
3. Dropping a parenthetical can leave broken punctuation (`load ():`, a doubled space, a sentence ending `, .`): read each edited sentence in full after the edit.
4. A new link pinned at a different SHA than the site's: `make test` (provenance pins) catches it.
5. A sentence whose citation is dropped must still be true at `bb5683e`; the implementer does not reword claims beyond what reads well without the citation.

---

### Task 1: Planning, spike and source links out, guarded by a test

**Files:**
- Create: `scripts/test/citation-targets.test.mjs`
- Modify: `src/content/docs/index.mdx:95-98`
- Modify: `src/content/docs/system/server.md:32,50`
- Modify: `src/content/docs/system/client.md:59`
- Modify: `src/content/docs/system/charts.md:62`
- Modify: `src/content/docs/server/database/index.mdx:24,32`
- Modify: `src/content/docs/server/database/meta.mdx:14,26`
- Modify: `src/content/docs/server/database/cve.mdx:10`
- Modify: `src/content/docs/server/database/cpe.mdx:12`
- Modify: `src/content/docs/server/database/oval.mdx:10`
- Modify: `src/content/docs/server/routes/index.mdx:21`

**Interfaces:**
- Consumes: nothing from other tasks.
- Produces: nothing; the test is self-contained. Banning `vulnfeed/blob/<sha>/internal/` goes one step past the spec's guard (planning docs and spikes) to hold its "no new links to server source code" goal.

- [ ] **Step 1: Write the failing test** in `scripts/test/citation-targets.test.mjs`

Walk `index.mdx`, `system`, `getting-started`, `server`, `sdk` under `src/content/docs/` (not `reference/`, which is generated), same walk as `stale-terms.test.mjs`. Header comment says why: planning docs and spikes are not kept upstream, and the owner does not cite server source.

```js
const FORBIDDEN =
  /github\.com\/d-bryan\/vulnfeed(?:-[a-z]+)?\/blob\/[0-9a-f]{7,40}\/(?:docs\/superpowers\/|spikes\/)|github\.com\/d-bryan\/vulnfeed\/blob\/[0-9a-f]{7,40}\/internal\//;

test('the pattern catches planning docs, spikes and server source', () => {
  for (const url of [
    'https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/superpowers/specs/x.md',
    'https://github.com/d-bryan/vulnfeed-charts/blob/cd14886a51538d5e5ce0b6f299e875c5b80e2af8/docs/superpowers/specs/x.md',
    'https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/spikes/s5-storage/RESULT.md',
    'https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/internal/store/build.go',
  ]) assert.match(url, FORBIDDEN);
  for (const url of [
    'https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/README.md#how-it-works',
    'https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/deploy/README.md',
    'https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/deploy/config.yaml',
    'https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/sdks/go/client.go',
    'https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/docs/adr/0005-commit-generated-output-with-drift-checks.md',
  ]) assert.doesNotMatch(url, FORBIDDEN);
});

test('no authored page cites a planning doc, a spike or server source', async () => {
  // collect `${rel}:${line}: ${match}` for every FORBIDDEN hit
  assert.deepEqual(await hits(), []);
});
```

- [ ] **Step 2: Run it to verify it fails**

Run: `mise exec -- node --test scripts/test/citation-targets.test.mjs`
Expected: the pattern test passes; the pages test FAILS listing 13 hits: the 9 storage-spec links, `system/client.md:59`, `system/charts.md:62`, `server/database/index.mdx:32` (`internal/source/cve/sql/schema.sql`) and `server/database/meta.mdx:26` (`internal/status/files.go`).

- [ ] **Step 3: Retarget or drop each link**

"Drop" removes the parenthetical citation and leaves the sentence; fix the punctuation around it. vulnfeed links use `bb5683e4eb6188c646920223042456a925c2616e`.

| Page | Change |
|---|---|
| `index.mdx` home card "SQLite files the server owns" | `href` to vulnfeed `README.md#how-it-works`; `meta={['vulnfeed', 'README', 'GitHub']}`. Title and summary unchanged. |
| `system/server.md:32` | drop; keep the 47 s and 0.29 ms figures |
| `system/server.md:50` | drop |
| `server/database/index.mdx:24` | `[deploy README]` to vulnfeed `deploy/README.md#export-to-a-host-directory` |
| `server/database/index.mdx:32` | drop `[cve schema.sql]` |
| `server/database/meta.mdx:14` | drop; the sentence ends `The rest describe the load:` |
| `server/database/meta.mdx:26` | drop `[status files]`; the paragraph's `[deploy README]` stays |
| `server/database/cve.mdx:10` | `[deploy README]` to vulnfeed `deploy/README.md#with-compose` |
| `server/database/cpe.mdx:12` | drop |
| `server/database/oval.mdx:10` | `[deploy README]` to vulnfeed `deploy/README.md#with-compose` |
| `server/routes/index.mdx:21` | drop |
| `system/client.md:59` | `[Loading the data](<client README>#load-the-data), how the client runs on a vulnfeed export.` at `a4a29c1…` |
| `system/charts.md:62` | `[The data image](<charts README>#data-the-data-image)`, then a clause the README backs, e.g. `how serve reads its data and how new data rolls out.` at `cd14886…` |

Check each new fragment exists against the README's headings at the pinned SHA: in `/Users/dylan/dev/claude/lab/vf/<repo>`, run `git show <sha>:<path>` and look for the heading (read only; never write there).

- [ ] **Step 4: Run the test to verify it passes**

Run: `mise exec -- node --test scripts/test/citation-targets.test.mjs`
Expected: PASS, 2 tests.
Run: `rg -n 'owned-sqlite-storage|docs/superpowers/specs|/spikes/|/internal/' src/content/docs --glob '!reference/**'`
Expected: no output.

- [ ] **Step 5: Run the unit suite**

Run: `mise exec -- make test`
Expected: all pass (copy rules, provenance pins, stale terms, Database pages included).

- [ ] **Step 6: Commit**

```bash
git add scripts/test/citation-targets.test.mjs src/content/docs
git commit -m "fix: cite READMEs, not planning docs, spikes or server source"
```

### Task 2: The rowid sentence and the export comments

**Files:**
- Modify: `src/content/docs/server/database/index.mdx:32` (last sentence)
- Modify: `src/content/docs/getting-started/server.md:76-77`

**Interfaces:**
- Consumes: Task 1 has already removed the `[cve schema.sql]` citation from the same paragraph.
- Produces: nothing.

- [ ] **Step 1: Replace the rowid sentence**

Replace `Every table with a natural key is keyed on it and declared \`WITHOUT ROWID\`; only \`cpe\` and \`meta\` keep a rowid.` with:

```
Every table with a natural key is keyed on it and declared `WITHOUT ROWID`. `meta` is the exception: its key, `singleton`, is an `INTEGER PRIMARY KEY` and so is the rowid itself. `cpe` has no natural key and keeps SQLite's rowid.
```

- [ ] **Step 2: Line up the comments**

In the `make export` block, pad so both `#` start in the same column, one space after the longer command:

```sh
make export                                    # ingest all into ./data
make export SYNC=msrc DEST=$HOME/vulnfeed-data # one source, another directory
```

- [ ] **Step 3: Run the checks**

Run: `mise exec -- make test`
Expected: all pass.
Run: `mise exec -- make build && mise exec -- make test-site`
Expected: build succeeds; site tests pass.

- [ ] **Step 4: Commit**

```bash
git add src/content/docs/server/database/index.mdx src/content/docs/getting-started/server.md
git commit -m "docs: meta's rowid and the export comment column"
```

### Final gate

Run, in order: `make sync-check`, `make test`, `make erd-check`, `make build`, `make test-site`, `make lint` (each through `mise exec --`). All pass.
