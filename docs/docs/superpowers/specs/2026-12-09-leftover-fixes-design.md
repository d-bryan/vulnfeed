# Leftover fixes after the SQLite content update: design

- Date: 2026-12-09. Size: a small change.
- Base: `master` at `16b9021`, branch `worktree-leftover-fixes`.

## Intent

Close the leftovers from the SQLite content update. The main one: authored pages cite vulnfeed's owned-sqlite-storage design spec, a planning doc that still opens with a "Today (PostgreSQL)" table and that the owner means to delete. Once it is gone, the next sync and the provenance-pins test would leave those links pointing at a file that no longer exists. Pages should cite only what stays published: the READMEs.

## Goals, non-goals, anti-goals

- Goal: no authored page links a sibling repo's `docs/superpowers/` planning docs or `spikes/` (the owner is gitignoring `spikes/`). A test keeps it that way.
- Goal: no new links to server source code (owner, 2026-12-09). The code is a reference for writing accurate copy, not a citation. Where no README backs a sentence, the citation is dropped and the sentence stands on its own.
- Goal: fix the `meta` rowid sentence and the comment alignment in one code block.
- Non-goal: any layout, style or component change. The home card keeps its place in Key decisions; only its link and label change.
- Non-goal: edits to the sibling repos. Upstream gaps go back to the owner as paste-ready text.
- Anti-goal: a citation that does not say what the sentence claims. Each new target was checked at `bb5683e` (vulnfeed) for the specific claim.

## Approaches

- A. The owner writes an ADR upstream and all links point at it. Gives the Key decisions row a real decision record, but waits on upstream work.
- B. Cite what backs each claim, at the pinned SHA. Nothing waits; the link to the rationale is lost. **Picked by the owner**, then narrowed: READMEs only, no source code, no spike results.

## The how

### Storage spec links (vulnfeed, pinned `bb5683e4eb6188c646920223042456a925c2616e`)

Link text follows the existing style (`[README]`, `[deploy README]`). Each claim was checked against the code at `bb5683e`; the code is not linked. "Drop" means the parenthetical citation goes and the sentence stays, reworded only if it then reads badly.

| Page and line | Claim | New target |
|---|---|---|
| `index.mdx:95` (home card) | one file per item, replaced whole, no database server | `README.md#how-it-works`, meta label `README` (was `Design spec`) |
| `system/server.md:32` | spike: NVD write 47 s, `getCve` 0.29 ms p50 | drop; the figures stay (my call) |
| `system/server.md:50` | sorted sets cached against the generation read | drop |
| `server/database/index.mdx:24` | generations, `CURRENT`, a failed item keeps its previous load, old generations collected | `deploy/README.md#export-to-a-host-directory` (deploy README) |
| `server/database/meta.mdx:14` | the `meta` row's fields | drop; the diagram on the page shows them |
| `server/database/cve.mdx:10` | `ingest` skips and counts records outside the CVE form | `deploy/README.md#with-compose` (deploy README) |
| `server/database/cpe.mdx:12` | `cpe` has no natural key, two indexes | drop; the diagram on the page shows them |
| `server/database/oval.mdx:10` | a release is replaced whole; a failed root keeps the previous load | `deploy/README.md#with-compose` (deploy README) |
| `server/routes/index.mdx:21` | unreadable file, wrong schema or missing generation is a 503 | drop |

### Source-code links added last round (my call)

The SQLite update added two links to server internals, the same kind the owner ruled out. Replace or drop them by the same rule:

- `server/database/index.mdx:32`: `[cve schema.sql]` (`internal/source/cve/sql/schema.sql`). Drop; the Database pages draw every schema.
- `server/database/meta.mdx:26`: `internal/status/files.go`. Point at the deploy README if it backs the sentence, otherwise drop.

Older links to config files, the OpenAPI file, Makefiles, scripts and SDK models are the site's original design and stay.

### The two other planning-doc links (my call, the owner can drop it)

- `system/client.md:59` cites vulnfeed-client's `docs/superpowers/specs/2026-12-09-vulnfeed-v0.1.1-design.md`.
- `system/charts.md:62` cites vulnfeed-charts' `docs/superpowers/specs/2026-12-09-sqlite-data-image-design.md`.

Both break the same way if the owner deletes those specs. Retarget each to the README section that backs its sentence (the builder picks the section and checks the claim there). If the owner keeps these as they are, the guard test below only covers vulnfeed.

### Guard test

A new `scripts/test/` case: no authored page under `src/content/docs/` (excluding generated `reference/`) links `github.com/d-bryan/<repo>/blob/<sha>/docs/superpowers/` or `.../spikes/`, in any repo. It fails before the retargeting and passes after it.

### Small fixes

- `server/database/index.mdx:32`: `meta` has a key, but it is not `WITHOUT ROWID`, because `singleton INTEGER PRIMARY KEY` is the rowid itself. `cpe` is the only table with no key. New wording, roughly: "Every table with a natural key is keyed on it and declared `WITHOUT ROWID`. `meta` is the exception: its key, `singleton`, is an `INTEGER PRIMARY KEY` and so is the rowid itself. `cpe` has no natural key and keeps SQLite's rowid."
- `getting-started/server.md:76-77`: line both `#` comments up on one column.

### No change

- Contract page title "One server contract pins everything downstream" stays. It is accurate: v0.1.2 adds only the data image, and the SDK pins v0.1.1. It changes only if the SDK's pin moves upstream.

## Handed back to the owner (upstream, read-only from here)

- vulnfeed-charts `README.md`, "Data: the data image", step 1: add `scripts/verify-export-data.sh` (writes `SHA256SUMS`) between `make export` and `podman build`.
- vulnfeed `scripts/verify-export-data.sh`: `stat -c '%N'` is GNU only and fails on macOS when `data/` holds a symlink. `ingest` writes `CURRENT` as a plain file, so a real export never reaches it. `sha256sum` ships with macOS (`/sbin/sha256sum`), and the script ran clean on a fake export on macOS 27.2.1.

## Left to the builder

- Exact sentence wording, within the copy rules (first person, sentence case, no em or en dashes, no `%`).
- Which README section backs the client and charts sentences.

## Done when

`make test`, `make sync-check`, `make erd-check`, `make build`, `make test-site` and `make lint` pass, and `rg owned-sqlite-storage src/` finds nothing.
