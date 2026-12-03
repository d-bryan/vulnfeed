# vulnfeed-docs revamp implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the copied ADR, architecture and spec pages with a practical Server section and SDK section built from the server's OpenAPI document, the SDKs, the ingest config and the owner's schema dump.

**Architecture:** The sync script grows from "copy Markdown" to "copy Markdown and generate data". It also writes `src/data/{provenance,api,sdk}.json`, `src/data/config.yaml` and `public/openapi/*`, all-or-nothing, and `sync-check` covers them. A separate `make erd` parses the committed dump into `src/data/db.json`. Static Astro components render that data, and the Routes and SDK Operations pages share one `<Operation>`. Examples are real files under `examples/`, imported raw into Starlight's `<Code>`, and type-checked locally against a temporary copy of the SDK repo.

**Tech Stack:**
- site: Astro 7.4.14, @astrojs/starlight 0.43.2, astro-mermaid 2.2.1, mermaid 12.4.1;
- tooling: Node 24.22.3, pnpm 12.22.0, `node --test`, `yaml` 2.9.1;
- examples-check only: Go 1.27.4, Temurin 21, Maven 3.10.2, Python 3.13.18 with mypy 2.4.1, TypeScript 6.0.3.

**Spec:** `docs/superpowers/specs/2026-12-03-vulnfeed-docs-revamp-design.md` (amends `docs/superpowers/specs/2026-12-03-vulnfeed-docs-site-design.md`).

## Global Constraints

- The four source repos are read-only. Read them only through `git` at `origin/master` (`git show`, `git ls-tree`, `git archive`), never through their working trees. Never write into `../vulnfeed*` or `vf/`. Synced output is committed and never hand-edited.
- `obsidian-portfolio-design-system/` is read-only: import its tokens and CSS, never copy or edit them. No React and no `components/bundle.js` at runtime. Components are static Astro with no client JS.
- Style with design-system tokens only (`var(--…)`); no hex, `rgb(` or `hsl(` literals in new component styles. Use the `obsidian-design` skill for markup and CSS.
- Site copy:
  - draft with the `dylan-blog-voice` skill;
  - first person, sentence case;
  - no em dash, en dash, `%` or emoji in prose or in the frontmatter `title`/`description`;
  - date ranges as "2023 to 2026";
  - every number comes from a linked source.
- GitHub links are pinned: `https://github.com/d-bryan/<repo>/blob/<40-hex sha>/<path>` (or `/tree/` for directories), using the SHA in `src/data/provenance.json`.
- Internal links are site-absolute: `/vulnfeed-docs/<slug>/`. Build them in components with `siteHref(base, slug, anchor)` from `scripts/lib/routes.mjs`, passing `import.meta.env.BASE_URL`.
- Pin exact dependency versions (no `^`/`~`) and commit every lockfile. Use conventional commits (`feat:`, `feat(sync):`, `fix:`, `docs:`, `test:`, `chore:`). End every commit message with the attribution lines your own harness gives you (the `Co-Authored-By` line names the model that wrote the commit), keeping:
  ```
  Claude-Session: https://claude.ai/code/session_01LhKTzvFqEv9eBEBoX73dtz
  ```
- Never `git push`, add a remote, or merge. Work on branch `worktree-docs-site-design` in this worktree.
- Run tools through mise if they are not on PATH: `mise exec -- make <target>`. `examples-check` needs `MISE_ENV=examples` (Task 10).
- Every task ends green:
  - `make test`;
  - `make sync-check`, from Task 1 on;
  - `make build`, then `make test-site`;
  - `make lint` if the workflow changed.

### Fixed values

| What | Value |
|---|---|
| Synced SHAs today | vulnfeed `efc64b598de8c5bff0836d06195494d6bfb46018`, vulnfeed-sdk `9a2f9e0f6f71325413ef6c9f9aaccf8d9ffa3993`, vulnfeed-client `bcea6eb076560b82a65c5947797c841b9c934113`, vulnfeed-charts `4de5a3ab0792135097d306f2347765bb6bf4d078` |
| Tags (= page dirs) | `cpe`, `cve`, `meta`, `msrc`, `oval` (lowercase in the spec) |
| Operations | cpe: `listCpeVendorProducts`, `listCpes`, `searchCpes` · cve: `getCve`, `getCvesBatch`, `listCveAdvisories`, `listCveIds`, `listCvesByCpe` · meta: `health`, `listSources`, `ready` · msrc: `getKbSupersedence`, `getMsrcVulnerability` · oval: `listOvalAdvisories`, `listOvalByCve`, `listOvalByPackage` |
| Operation anchor | `## <operationId>` heading, so the anchor is `operationId.toLowerCase()` (`#getcve`) |
| SDK languages (tab order, `syncKey="sdk-lang"`) | `typescript-fetch` "TypeScript" `.ts` · `typescript-angular` "Angular" `.ts` · `go` "Go" `.go` · `java` "Java" `.java` · `python` "Python" `.py` |
| Snippet file | `examples/sdk/<lang>/<operationId>.<ext>`; Java uses PascalCase (`GetCve.java`, `public class GetCve`) |
| curl file | `examples/curl/<operationId>.sh` |
| Default base URL | `VULNFEED_URL`, default `http://127.0.0.1:8080` (as in the SDK's `kb-superseded` examples) |

## Review Focus

1. **OpenAPI 3.1 type arrays.** `type: [array, "null"]` with `$ref` items should render as `CveCpe[]` marked nullable, not "array,null". Tested in Task 3.
2. **Quoted identifiers and defaults in the dump.** `CREATE TABLE oval."references"`, columns like `"user"` and `"timestamp"`, `text DEFAULT ''::text` and the composite key `meta.source_status (source, feed, release)` should all parse, so the ERD has all 113 tables. Tested in Task 5.
3. **Fragment links from components** (`#getcve`, `#schema-cvedetail`) must land on an element with that id, or readers clicking a schema name land at the top of the page. Covered by the site test added in Task 6.
4. **A failed sync writes nothing.** When the server's and the SDK's operations differ, `make sync` must stop before touching `src/content/docs/reference` or `src/data`. Tested in Task 3.
5. **Mermaid ERD syntax.** Postgres types like `character varying(255)` and `timestamp with time zone` must become single-word attribute types, or the diagram fails to render with no build error. Tested in Task 7, and checked in the browser in Task 9.

---

## Phase 1: provenance and removal

### Task 1: Sync writes data files and `provenance.json`

**Files:**
- Modify: `scripts/sync-docs.mjs`, `scripts/sync-manifest.json`, `scripts/lib/provenance-pins.mjs`
- Modify: `scripts/test/sync.test.mjs`, `scripts/test/provenance-pins.test.mjs`
- Create: `src/data/provenance.json`, `src/data/config.yaml`, `public/openapi/openapi.yaml`, `public/openapi/openapi-3.0.yaml` (all generated by `make sync`)

**Interfaces:**
- Produces:
  - manifest key `data`:
    ```json
    "data": {
      "provenance": { "out": "src/data/provenance.json", "repos": ["vulnfeed", "vulnfeed-sdk", "vulnfeed-client", "vulnfeed-charts"] },
      "copies": [
        { "repo": "vulnfeed", "path": "api/openapi.yaml",     "out": "public/openapi/openapi.yaml" },
        { "repo": "vulnfeed", "path": "api/openapi-3.0.yaml", "out": "public/openapi/openapi-3.0.yaml" },
        { "repo": "vulnfeed", "path": "deploy/config.yaml",   "out": "src/data/config.yaml" }
      ]
    }
    ```
    Tasks 3 and 4 add `api` and `sdk` keys to it.
  - The site root is derived from `outDir`: `outDir` minus the `src/content/docs/reference` suffix that `assertOutDir` already guarantees. Every `data` output is resolved against it.
  - `assertDataPath(out)` throws unless `out` is relative, has no `..` segment, and starts with `src/data/` or `public/openapi/`.
  - `src/data/provenance.json`: `{ "<repo>": "<40-hex sha>" }` with keys sorted, then `JSON.stringify(v, null, 2) + '\n'`. It covers the union of `data.provenance.repos` (the repos authored pages pin, listed explicitly) and every repo that the sources or data entries read. The explicit list is what keeps `vulnfeed-sdk` pinned in Task 2, after its pages are removed and before Task 3 reads its spec.
  - `renderToTemp` renders the reference pages to `<tmp>/reference/` and each data output to `<tmp>/files/<out>`, before anything is written.
  - `sync()` replaces `outDir`, then writes each data file. `checkSync()` also compares each data file, reporting `changed: <out>` or `added: <out>`.
  - The plan's repos are the union of `sources[].repo` and `data.copies[].repo`, plus any repo named by `data.api` or `data.sdk` (Tasks 3 and 4).
  - `scripts/lib/provenance-pins.mjs`: delete `syncedShas` (and its test); `pinMismatches` is unchanged.

- [ ] **Step 1: Write the failing tests** in `scripts/test/sync.test.mjs`. Reuse `setup()`, give the `alpha` fixture repo a file `conf/app.yaml`, and add `data: { provenance: { out: 'src/data/provenance.json', repos: ['epsilon'] }, copies: [{ repo: 'alpha', path: 'conf/app.yaml', out: 'src/data/app.yaml' }] }` to a copy of the fixture manifest, and add a fixture repo `epsilon` that no source reads.
  - `'sync writes provenance for every repo it read or was told to pin'`: `JSON.parse(provenance.json)` deep-equals `{ alpha, beta, delta, epsilon, gamma }`, each mapped to its fixture SHA, with keys in sorted order.
  - `'sync copies data files verbatim under the site root'`: `<root>/site/src/data/app.yaml` equals the fixture text.
  - `'checkSync reports a stale data file'`: edit `src/data/app.yaml` after a sync; `checkSync` returns `{ ok: false }` with a diff containing `'changed: src/data/app.yaml'`.
  - `'refuses a data output outside src/data or public/openapi'`: `out: '../escape.txt'` and `out: 'src/content/x.md'` each reject with `/must start with src\/data\/ or public\/openapi\//`.

- [ ] **Step 2: Run it to make sure it fails.** Run `node --test 'scripts/test/sync.test.mjs'`. Expected: the 4 new tests fail and the old ones pass.

- [ ] **Step 3: Implement** the Interfaces above in `scripts/sync-docs.mjs`. Keep the all-or-nothing order: plan, render all to temp, then write. `main()` also prints `<n> data files written`.

- [ ] **Step 4: Point the provenance-pins test at `provenance.json`.** In `scripts/test/provenance-pins.test.mjs`:
  - replace the marker-reading test with one that reads `src/data/provenance.json`;
  - extend `AUTHORED` to `['index.mdx', 'system', 'getting-started', 'server', 'sdk']`, since missing dirs are skipped;
  - delete the `syncedShas` unit test.

  In `scripts/test/copy-rules.test.mjs`, extend `TARGETS` the same way.

- [ ] **Step 5: Add the `data` key to `scripts/sync-manifest.json`** (exact JSON above), then run `make sync`.
  - Expected output: the four repos at the SHAs in Fixed values, `53 pages written`, and `4 data files written`.
  - If any SHA differs from Fixed values, stop and report NEEDS_CONTEXT: the authored copy has to be rechecked against the new source first.

- [ ] **Step 6: Verify.**
  - `make test`: all pass.
  - `make sync-check`: `reference docs are up to date`.
  - `make build && make test-site`: pass.
  - `git status` shows only the files listed in this task.

- [ ] **Step 7: Commit.** `feat(sync): write provenance.json and verbatim data files`

### Task 2: Remove the heavy reference sections and repoint links

**Files:**
- Modify: `scripts/sync-manifest.json`, `astro.config.mjs`, `scripts/site-test/links.test.mjs`
- Modify: `src/content/docs/index.mdx`, `src/content/docs/system/{branch-flow,contract,overview,sdk,server}.md`
- Delete (by `make sync`): `src/content/docs/reference/server/{architecture,adr}/`, `src/content/docs/reference/sdk/`

**Interfaces:**
- Produces: the manifest `sources` keep only these entries:
  - `server/diagrams`
  - `client`
  - `charts`

  The sidebar keeps "How it fits together", "Getting started", and "Reference" with three children: "Server diagrams", "Client design" and "Charts design".

- [ ] **Step 1: Remove the four sources.** Delete the `server/architecture`, `server/adr`, `sdk/adr` and `sdk/specs` source entries from `scripts/sync-manifest.json`. Run `make sync`. Expected: `7 pages written` (the server diagrams and the client and charts designs), with SHAs unchanged. The built site drops from 65 pages to 19.

- [ ] **Step 2: Trim the sidebar.** In `astro.config.mjs`, delete the "Server architecture", "Server ADRs", "SDK ADRs" and "SDK specs" sidebar entries.

- [ ] **Step 3: Repoint the 47 links.** Rewrite every authored link in `index.mdx`, `system/*` and `getting-started/*` that matches `/vulnfeed-docs/reference/(server/(architecture|adr)|sdk/(adr|specs))`. Map each one to its pinned GitHub URL:

  | Site link | GitHub target |
  |---|---|
  | `/vulnfeed-docs/reference/server/adr/adr-00N-<rest>/` | `https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-00N-<rest>.md` |
  | `/vulnfeed-docs/reference/server/architecture/06-architecture/` | `…/vulnfeed/blob/efc64b5…46018/docs/architecture/06-ARCHITECTURE.md` |
  | `/vulnfeed-docs/reference/server/architecture/` | `…/vulnfeed/blob/efc64b5…46018/docs/architecture/README.md` |
  | `/vulnfeed-docs/reference/sdk/adr/<slug>/` | `https://github.com/d-bryan/vulnfeed-sdk/blob/9a2f9e0f6f71325413ef6c9f9aaccf8d9ffa3993/docs/adr/<slug>.md` |
  | `/vulnfeed-docs/reference/sdk/adr/` | `…/vulnfeed-sdk/blob/9a2f9e0…a3993/docs/adr/README.md` |
  | `/vulnfeed-docs/reference/sdk/specs/` | `…/vulnfeed-sdk/blob/9a2f9e0…a3993/docs/specs/README.md` |

  In the table, `…` stands for the full SHA and prefix shown in the rows above it; always write the full 40-hex SHA. Server filenames are upper-case (`ADR-001-…`, `06-ARCHITECTURE.md`), and SDK filenames are lower-case and match the slug exactly. No link has an anchor. Afterwards this grep must print nothing:

  `grep -rnE '/vulnfeed-docs/reference/(server/(architecture|adr)|sdk/)' src/content/docs/index.mdx src/content/docs/system src/content/docs/getting-started`

- [ ] **Step 4: Reword the three sentences that describe the removed sections**, using `dylan-blog-voice`:
  - `system/overview.md:59` ("synced into the Reference section");
  - `system/sdk.md:66-67` ("All 20 SDK ADRs … The five specs");
  - `system/server.md:61` ("Architecture: problem statement…").

  Each should now say the record lives in the repo on GitHub, and link it as in Step 3. On the home page, Key decisions rows that now point off-site keep their text; check that `ArticleRow` renders an external `href` correctly.

- [ ] **Step 5: Lower the dist link-test floors.** In `scripts/site-test/links.test.mjs`, change both floors (`pages.length > 50` and `urls.size > 50`) to `>= 15`, and add a comment that Task 14 raises them.

- [ ] **Step 6: Verify.**
  - `make test`, including provenance pins and copy rules: pass.
  - `make sync-check`: pass.
  - `make build`: the links validator passes and 19 pages are built.
  - `make test-site`: pass.

- [ ] **Step 7: Commit.** `docs: drop copied ADRs, architecture and specs; link them on GitHub`

---

## Phase 2: data

### Task 3: `api.json` from the OpenAPI document, with the server/SDK check

**Files:**
- Create: `scripts/lib/openapi.mjs`, `scripts/test/openapi.test.mjs`, `scripts/test/fixtures/openapi-mini.yaml`
- Modify: `scripts/sync-docs.mjs`, `scripts/sync-manifest.json`, `package.json`, `pnpm-lock.yaml`
- Create (generated): `src/data/api.json`

**Interfaces:**
- Produces:
  - **Manifest:**
    ```json
    "api": {
      "repo": "vulnfeed",
      "spec": "api/openapi.yaml",
      "sdkRepo": "vulnfeed-sdk",
      "sdkSpec": "spec/derived/openapi-3.0.yaml",
      "out": "src/data/api.json"
    }
    ```
  - **`buildApi(specText: string): Api`**, where:
    ```
    Api = {
      info: { title, version },
      tags: [{ name, operations: string[] }],        // tags sorted by name; operationIds sorted
      operations: { [operationId]: Operation },
      schemas: { [name]: { description, properties: Property[] } }   // names sorted
    }
    Operation = { id, tag, method /* upper-case */, path, summary, description,
                  parameters: Param[], requestBody: { type, ref, required } | null,
                  responses: [{ status, description, contentType, type, ref }] }   // sorted by status
    Param = { name, in, required /* false if absent */, description, type, ref, example /* schema.examples?.[0] ?? null */ }
    Property = { name, required, description, type, ref, nullable }
    ```
  - **`typeOf(schema): { type: string, ref: string | null, nullable: boolean }`**:
    - `$ref` gives the last path segment as both `type` and `ref`;
    - `type: [T, "null"]` gives T with `nullable: true`;
    - `array` gives `<items type>[]`, with `ref` taken from the items;
    - `format` is appended as `string<date-time>`;
    - `additionalProperties` alone gives `map<string, T>`.
  - **`compareOperations(serverSpecText, sdkSpecText): { serverOnly: string[], sdkOnly: string[] }`**, each list sorted.
  - **Sync:** if either list is non-empty, it throws before writing anything:
    ```
    operations differ between <api.repo> and <api.sdkRepo>: server only: <ids or (none)>; sdk only: <ids or (none)>. Release the SDK, then re-sync.
    ```
    With the real manifest, that reads "between vulnfeed and vulnfeed-sdk"; the fixture test below sees "between alpha and beta".
  - **Output:** `src/data/api.json` is written as `JSON.stringify(api, null, 2) + '\n'`.

- [ ] **Step 1: Add `yaml` as an exact dependency:** `pnpm add -D yaml@2.9.1`. Check that `package.json` says `"yaml": "2.9.1"`.

- [ ] **Step 2: Write the fixture.** Create `scripts/test/fixtures/openapi-mini.yaml`, an OpenAPI 3.1 document with:
  - two tags, `alpha` and `beta`, and three operations: `getThing` (GET `/v1/things/{id}`, with a path param carrying `examples: [t1]` and an optional `limit` integer query param with format int64), `listThings`, and `makeThing` (POST, request body `$ref: '#/components/schemas/NewThing'`, required);
  - responses `200 → $ref Thing` and `404 → application/problem+json $ref ErrorModel`;
  - schemas `Thing` (`id` string required, `tags` with `type: [array, "null"]` and items `$ref: Tag`, `seen` with string format date-time), `Tag`, `NewThing` and `ErrorModel`.

- [ ] **Step 3: Write the failing tests** in `scripts/test/openapi.test.mjs`:
  - `'groups operations by tag, sorted'`: `api.tags` deep-equals `[{ name: 'alpha', operations: ['getThing', 'listThings'] }, { name: 'beta', operations: ['makeThing'] }]`.
  - `'reads parameters with type, required and example'`: `getThing`'s params deep-equal `[{ name: 'id', in: 'path', required: true, …, type: 'string', ref: null, example: 't1' }, { name: 'limit', in: 'query', required: false, type: 'integer<int64>', … }]`.
  - `'resolves $ref to names in bodies and responses'`: `makeThing.requestBody` deep-equals `{ type: 'NewThing', ref: 'NewThing', required: true }`, and the `404` response has `contentType: 'application/problem+json'` and `ref: 'ErrorModel'`.
  - `'renders 3.1 nullable arrays of refs'`: `Thing.tags` has `{ type: 'Tag[]', ref: 'Tag', nullable: true }`, and `Thing.seen` has `type: 'string<date-time>'`.
  - `'compareOperations names both sides'`: a fixture without `listThings` gives `{ serverOnly: ['listThings'], sdkOnly: [] }`.
  - `'sync stops before writing when operations differ'`, in `sync.test.mjs`: make the fixture repos `alpha` (server spec) and `beta` (SDK spec) disagree, set `data.api`, and pre-create `outDir/keep.md`. `sync()` rejects with `/operations differ between alpha and beta: server only: listThings/`, `outDir/keep.md` still exists, and `src/data/api.json` doesn't. The message names the manifest repos.
  - `'api.json from the real spec has 16 operations in 5 tags'`, against the committed `src/data/api.json`: `Object.keys(api.operations).length === 16`, `api.tags.map(t => t.name)` deep-equals `['cpe','cve','meta','msrc','oval']`, each tag's operations equal the Fixed values, and `Object.keys(api.schemas).length === 65`.

- [ ] **Step 4: Run them to make sure they fail.** Run `node --test 'scripts/test/openapi.test.mjs' 'scripts/test/sync.test.mjs'`. Expected: the new tests fail.

- [ ] **Step 5: Implement `scripts/lib/openapi.mjs`** and wire `data.api` into the sync plan and render (`yaml`'s `parse`). Add the `api` key to the manifest.

- [ ] **Step 6: Run `make sync`, then `make test`.** Both pass, and `src/data/api.json` is created.

- [ ] **Step 7: Verify.** `make sync-check`, `make build` and `make test-site` all pass.

- [ ] **Step 8: Commit.** `feat(sync): generate api.json and refuse a server/SDK operation mismatch`

### Task 4: `sdk.json` from the SDK packages

**Files:**
- Create: `scripts/lib/sdk-meta.mjs`, `scripts/test/sdk-meta.test.mjs`
- Modify: `scripts/lib/git.mjs` (add `listTree`), `scripts/test/git.test.mjs`, `scripts/sync-docs.mjs`, `scripts/sync-manifest.json`
- Create (generated): `src/data/sdk.json`

**Interfaces:**
- Produces:
  - **Manifest:** `"sdk": { "repo": "vulnfeed-sdk", "out": "src/data/sdk.json" }`.
  - **`listTree(repoDir, sha, dir): Promise<string[]>`**: a recursive `git ls-tree -r -z --name-only`, sorted, blobs only.
  - **`buildSdkMeta(read: (path) => string, paths: string[]): Sdk[]`**. `read` returns the file text at the synced SHA; `paths` is `listTree(…, 'sdks/java/src/main/java')`. It returns entries in the Fixed values language order:
    ```
    Sdk = { id, label, package, version /* string | null */, import }
    typescript-fetch:   package.json name, version; import = name
    typescript-angular: package.json name, version; import = name
    go:     module line of go.mod; version null (Go takes the repo tag); import = module
    java:   "<groupId>:<artifactId>" and <version> from pom.xml's project-level elements
            (ignore <parent>, <dependencies>, <build>, <plugins>); import = dirname of
            the path ending /ApiClient.java, relative to sdks/java/src/main/java, with / → .
    python: [project] name and version from pyproject.toml; import = name
    ```
    `label` is the Fixed values label.

- [ ] **Step 1: Write the failing tests.**
  - `git.test.mjs` `'listTree lists nested blobs'`: a fixture with `a/b/c.txt` and `a/d.txt` gives `['a/b/c.txt', 'a/d.txt']`.
  - `sdk-meta.test.mjs` `'reads each package'`: inline fixture texts (a pom with a `<parent>` whose `<version>9</version>` comes first, to prove project-level parsing) give:
    ```js
    [
      { id: 'typescript-fetch', label: 'TypeScript', package: '@d-bryan/vulnfeed-sdk-fetch', version: '0.1.0', import: '@d-bryan/vulnfeed-sdk-fetch' },
      { id: 'typescript-angular', label: 'Angular', package: '@d-bryan/vulnfeed-sdk-angular', version: '0.1.0', import: '@d-bryan/vulnfeed-sdk-angular' },
      { id: 'go', label: 'Go', package: 'github.com/d-bryan/vulnfeed-sdk/sdks/go', version: null, import: 'github.com/d-bryan/vulnfeed-sdk/sdks/go' },
      { id: 'java', label: 'Java', package: 'io.github.dbryan:vulnfeed-sdk', version: '0.1.0', import: 'io.github.dbryan.vulnfeed' },
      { id: 'python', label: 'Python', package: 'vulnfeed_sdk', version: '0.1.0', import: 'vulnfeed_sdk' },
    ]
    ```
  - `'the committed sdk.json matches the real SDKs'`: `src/data/sdk.json` deep-equals the same array.

- [ ] **Step 2: Run them to make sure they fail.** Run `node --test 'scripts/test/git.test.mjs' 'scripts/test/sdk-meta.test.mjs'`. Expected: FAIL.

- [ ] **Step 3: Implement** `listTree`, `buildSdkMeta` and the sync wiring, then add the `sdk` manifest key.

- [ ] **Step 4: Run `make sync`, then `make test` and `make sync-check`.** All pass.

- [ ] **Step 5: Commit.** `feat(sync): generate sdk.json from the SDK packages`

### Task 5: Commit the schema dump; `make erd` writes `db.json`

**Files:**
- Move: `vulnfeed-db-schema.sql` (worktree root, untracked) to `data/vulnfeed-db-schema.sql`, byte for byte (`git mv` can't be used, so use `mv` and then `git add`)
- Create: `data/README.md`, `scripts/erd.mjs`, `scripts/lib/pgdump.mjs`, `scripts/test/pgdump.test.mjs`, `src/data/db.json`
- Modify: `Makefile` (targets `erd`, `erd-check`; add both to `.PHONY`)

**Interfaces:**
- Produces:
  - **`parseDump(sql: string): Db`**:
    ```
    Db = { source: 'data/vulnfeed-db-schema.sql', postgres: '18.7',
           schemas: { [schema]: { owner, usage: string[], tables: { [table]: Table }, relations: Relation[] } } }
    Table = { columns: [{ name, type, nullable, default /* string | null */ }], primaryKey: string[] }
    Relation = { from: table, column, to: table, inferred: true }   // sorted by from, column
    ```
    - Schema, table and column names come unquoted (`"references"` becomes `references`).
    - `type` excludes `NOT NULL` and the `DEFAULT …` clause.
    - `owner` comes from `ALTER SCHEMA <s> OWNER TO`, and `usage` from `GRANT USAGE ON SCHEMA <s> TO`.
    - `postgres` comes from the `-- Dumped from database version` line.
  - **`pluralize(word: string): string`**: English plural as GORM's inflection gives it, so `advisory` becomes `advisories`, `nvd` becomes `nvds`, `package` becomes `packages`, `bugzilla` becomes `bugzillas`, and a word ending in `s`, `x`, `z`, `ch` or `sh` takes `es`.
  - **Inference:** a column ending `_id` with type `bigint`, `integer` or `smallint`, whose `pluralize(stem)` names a table in the same schema, gives a `Relation`. Text `_id` columns (`cve_id character varying(255)`) never do.
  - **Commands:**
    - `node scripts/erd.mjs` writes `src/data/db.json` (`JSON.stringify(db, null, 2) + '\n'`);
    - `node scripts/erd.mjs --check` exits 1 with `src/data/db.json is out of date; run make erd` when it differs;
    - `make erd` and `make erd-check` run them.

- [ ] **Step 1: Write the failing tests** in `scripts/test/pgdump.test.mjs`. Use an inline SQL fixture in the real pg_dump shape (`CREATE TABLE s.t (\n    col type,\n…\n);`, `ALTER TABLE ONLY s.t\n    ADD CONSTRAINT t_pkey PRIMARY KEY (id);`):
  - `'parses columns, nullability and defaults'`: `feed text DEFAULT ''::text` gives `{ name: 'feed', type: 'text', nullable: true, default: "''::text" }`, and `id bigint NOT NULL` gives `nullable: false`.
  - `'unquotes identifiers'`: `CREATE TABLE oval."references"` with a column `"user" character varying(255)` gives table `references` and column `user` of type `character varying(255)`.
  - `'reads single and composite primary keys'`: `['id']`, and `['source', 'feed', 'release']`.
  - `'infers relations by English plural, integers only'`: in schema `oval`, with tables `advisories`, `definitions` and `advisory_cves (id bigint, advisory_id bigint, cve_id character varying(255))`, the relations deep-equal `[{ from: 'advisory_cves', column: 'advisory_id', to: 'advisories', inferred: true }]`.
  - `'pluralize'`: `advisory → advisories`, `nvd → nvds`, `match → matches`, `key → keys`.
  - `'reads owner and usage'`: `{ owner: 'vulnfeed_ingest', usage: ['vulnfeed_serve'] }`.
  - `'the real dump'`, reading `data/vulnfeed-db-schema.sql`:
    - table counts are `{ cpe: 2, cve: 94, meta: 1, msrc: 4, oval: 12 }`;
    - `oval.tables.references` exists;
    - `meta.tables.source_status.primaryKey` deep-equals `['source', 'feed', 'release']`;
    - the total relation count is `95` (cve 85, oval 10; the quoted `oval."references"` table carries one);
    - every schema's owner is `vulnfeed_ingest` and its usage is `['vulnfeed_serve']`;
    - `postgres === '18.7'`.
  - `'db.json is fresh'`: `JSON.parse(src/data/db.json)` deep-equals `parseDump(dump)`.

- [ ] **Step 2: Move the dump** to `data/vulnfeed-db-schema.sql` and confirm it's unchanged by comparing `shasum -a 256` before and after. Then write `data/README.md`, which records:
  - the file's origin: the owner's full ingest, `pg_dump` 18.7, `--schema-only`, 2026-12-03;
  - that it holds no data;
  - that foreign keys are absent upstream;
  - that `make erd` regenerates `src/data/db.json`;
  - that refreshing it means a new dump from a fresh ingest, then `make erd`.

- [ ] **Step 3: Run the tests to make sure they fail.** Run `node --test 'scripts/test/pgdump.test.mjs'`. Expected: FAIL.

- [ ] **Step 4: Implement** `scripts/lib/pgdump.mjs` and `scripts/erd.mjs`, and add the Makefile targets with `##` help text.

- [ ] **Step 5: Run `make erd`, then `make test` and `make erd-check`.** All pass.

- [ ] **Step 6: Commit.** `feat: commit the schema dump and generate db.json with inferred relations`

---

## Phase 3: shared components

### Task 6: `RouteTable`, `Operation` and `SchemaList`

**Files:**
- Create:
  - `src/lib/api.mjs`, `scripts/test/api-lib.test.mjs`
  - `src/components/vulnfeed/RouteTable.astro`, `src/components/vulnfeed/Operation.astro`, `src/components/vulnfeed/SchemaList.astro`
  - `src/content/docs/server/schemas.mdx` (stub: title, description, `<SchemaList />`; Task 8 writes the copy)
- Modify: `src/styles/obsidian-starlight.css` (component styles, if not scoped in the components), `scripts/site-test/links.test.mjs`, `scripts/site-test/obsidian.test.mjs`

**Interfaces:**
- Consumes: `src/data/api.json` (Task 3).
- Produces, from `src/lib/api.mjs` (pure; imports `siteHref` from `../../scripts/lib/routes.mjs` and the JSON):
  - `operationsFor(tag: string): Operation[]` (in `api.tags` order) and `operation(id): Operation` (throws `unknown operation <id>`);
  - `anchorFor(id) = id.toLowerCase()`;
  - `routeHref(base, id)`, which gives `/vulnfeed-docs/server/routes/<tag>/#<anchor>`;
  - `sdkHref(base, id)`, which gives `/vulnfeed-docs/sdk/operations/<tag>/#<anchor>`;
  - `schemaHref(base, name)`, which gives `/vulnfeed-docs/server/schemas/#schema-<name lowercased>`.
- Produces, components:
  - `<RouteTable tag="cve" />`: a table of method badge, path (`<code>`), summary. Each path links to `#<anchor>` on the current page.
  - `<Operation id="getCve" link?: 'sdk' | 'route' />`:
    - method and path, then the description;
    - a Parameters table (name, in, type, required, description), omitted when empty;
    - a Request body line when present;
    - a Responses table (status, content type, type, description);
    - every `ref` rendered as a link via `schemaHref`;
    - `link="sdk"` adds "Call it from an SDK" linking `sdkHref`, and `link="route"` adds "HTTP reference" linking `routeHref`.
  - `<SchemaList />`: one `<details id="schema-<lowercased>">` per schema, in name order, with `<summary>` showing the name and description, then a property table (name, type with ref links, required, nullable, description).
- Styling: tables and `<details>` reuse the existing `.sl-markdown-content` table and details styles. A method badge uses the existing `obsidian/Badge.astro` if its variants fit; otherwise add a scoped class that uses only tokens.

- [ ] **Step 1: Write the failing unit tests** in `scripts/test/api-lib.test.mjs`:
  - `operationsFor('meta').map(o => o.id)` deep-equals `['health', 'listSources', 'ready']`;
  - `routeHref('/vulnfeed-docs', 'getCve')` gives `'/vulnfeed-docs/server/routes/cve/#getcve'`;
  - `sdkHref('/vulnfeed-docs/', 'listOvalByCve')` gives `'/vulnfeed-docs/sdk/operations/oval/#listovalbycve'`;
  - `schemaHref('/vulnfeed-docs', 'CveDetail')` gives `'/vulnfeed-docs/server/schemas/#schema-cvedetail'`;
  - `operation('nope')` throws `/unknown operation nope/`.

- [ ] **Step 2: Write the failing site tests.**
  - In `scripts/site-test/links.test.mjs`, add `'every internal fragment lands on an id'`. For each internal `href` with `#frag`, the target HTML (or the same page for `#frag` alone) contains `id="frag"`. Report failures as `page → url`.
  - In `scripts/site-test/obsidian.test.mjs`, add `'vulnfeed components use tokens only'`. Read `src/components/vulnfeed/*.astro` and assert that none matches `/#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(/` inside `<style>`.

- [ ] **Step 3: Run them to make sure they fail.** Run `make test`, then `make build && make test-site`. Expected: the new unit tests fail. The site tests may pass trivially until the stub page exists; that's fine.

- [ ] **Step 4: Implement** `src/lib/api.mjs` and the three components, plus the stub `server/schemas.mdx`, so the build exercises `SchemaList`.

- [ ] **Step 5: Verify.**
  - `make test` passes.
  - `make build && make test-site` passes, including the fragment test.
  - Open `dist/server/schemas/index.html` in the browser (`make preview`) in light and dark, and check that the tables and summaries are legible.

- [ ] **Step 6: Commit.** `feat: route, operation and schema components from api.json`

### Task 7: `Erd` component and the legibility floor on database pages

**Files:**
- Create: `src/lib/erd.mjs`, `scripts/test/erd-lib.test.mjs`, `src/components/vulnfeed/Erd.astro`
- Modify: `src/components/overrides/PageTitle.astro`

**Interfaces:**
- Consumes: `src/data/db.json` (Task 5).
- Produces, from `src/lib/erd.mjs`:
  - `CVE_GROUPS = ['mitre', 'paloalto', 'nvd', 'vulncheck', 'jvn', 'fortinet', 'cisco', 'euvd', 'fetch_meta']`;
  - `groupOf(table)`: the first `CVE_GROUPS` entry that `table` starts with;
  - `tablesFor(db, schema, group?) : string[]`, sorted;
  - `shortType(pgType)`:
    - `character varying(…)` becomes `varchar`;
    - `timestamp with time zone` becomes `timestamptz`;
    - `timestamp without time zone` becomes `timestamp`;
    - `double precision` becomes `double`;
    - anything else becomes its first word with non-`\w` characters removed;
  - `erDiagram(db, schema, group?) : string`, Mermaid source:
    ```
    erDiagram
      <table> {
        <shortType> <pk column> PK
        <shortType> <x_id column> FK
      }
      <to> ||..o{ <from> : "<column>"
    ```
    - It lists entities in `tablesFor` order.
    - An entity shows only its primary-key and integer `_id` columns. A table with neither shows its first column.
    - It draws a relation only when both ends are in the selection.
- Produces, the component: `<Erd schema="oval" group?="nvd" />` renders `<pre class="mermaid">{source}</pre>` (Astro escapes it), then a `<details>` per table titled `<table> (<n> columns)` with a column table (name, type, nullable, default).

  astro-mermaid injects its renderer on every page and renders every `pre.mermaid`, so no extra wiring is needed.
- `PageTitle.astro`: the legibility floor applies when `id.startsWith('reference/') || id.startsWith('server/database')`. Update the header comment to say so.

- [ ] **Step 1: Write the failing tests** in `scripts/test/erd-lib.test.mjs`, against the real `db.json`:
  - The `tablesFor(db, 'cve', g).length` counts per group deep-equal `{ mitre: 43, paloalto: 12, nvd: 10, vulncheck: 9, jvn: 6, fortinet: 5, cisco: 5, euvd: 3, fetch_meta: 1 }`, and they sum to 94.
  - `shortType('character varying(255)') === 'varchar'` and `shortType('timestamp with time zone') === 'timestamptz'`.
  - `erDiagram(db, 'oval')` starts with `'erDiagram\n'`, contains `'definitions ||..o{ advisories : "definition_id"'` (`oval.advisories.definition_id bigint` in the dump), and contains no `(`. The no-parenthesis rule is what keeps the Mermaid syntax valid.
  - Every attribute line of every schema's diagram matches `/^    \w+ \w+( PK| FK)?$/`.

- [ ] **Step 2: Run them to make sure they fail.** Run `node --test 'scripts/test/erd-lib.test.mjs'`. Expected: FAIL.

- [ ] **Step 3: Implement** `src/lib/erd.mjs`, `Erd.astro` and the `PageTitle.astro` change.

- [ ] **Step 4: Verify.** Run `make test`, then `make build`. The component renders in Task 9; the build here only proves it compiles.

- [ ] **Step 5: Commit.** `feat: Mermaid ERD component from db.json`

---

## Phase 4: Server section

### Task 8: Feeds, Routes and Schemas pages

**Files:**
- Create:
  - `src/content/docs/server/feeds.mdx`
  - `src/content/docs/server/routes/{cpe,cve,meta,msrc,oval}.mdx`
  - `examples/curl/<operationId>.sh` (16 files)
  - `src/lib/examples.mjs`, `src/components/vulnfeed/CurlExample.astro`, `scripts/test/examples.test.mjs`
- Modify: `src/content/docs/server/schemas.mdx` (full copy), `astro.config.mjs` (sidebar)

**Interfaces:**
- Consumes: `RouteTable`, `Operation` and `SchemaList` (Task 6), and `api.json`.
- Produces:
  - **`src/lib/examples.mjs`** (pure):
    - `LANGS`: the Fixed values table as `[{ id, label, ext, lang /* expressive-code lang: ts, ts, go, java, python */ }]`;
    - `snippetPath(langId, op)`, giving `examples/sdk/<lang>/<file>`, where the file is PascalCase for Java;
    - `curlPath(op)`, giving `examples/curl/<op>.sh`.
  - **`<CurlExample op="getCve" />`**: loads `import.meta.glob('/examples/curl/*.sh', { query: '?raw', import: 'default', eager: true })` and renders `<Code lang="sh" code=… />`. It throws at build time if the file is missing.
  - **Route page shape** (`server/routes/<tag>.mdx`):
    - frontmatter `title` (for example "CVE routes"), `description`, and `sidebar.order` (cpe 1, cve 2, meta 3, msrc 4, oval 5);
    - a short intro;
    - `<RouteTable tag="<tag>" />`;
    - then per operation, in `api.tags` order:
      ```mdx
      ## getCve

      <Operation id="getCve" />

      <CurlExample op="getCve" />
      ```
      Task 12 adds `link="sdk"` to every `<Operation>` here.
  - **Shared intro:** goes on `server/routes/meta.mdx` only if it fits better there; otherwise put it on the first route page and link it from the others. It covers:
    - cursor paging (`limit`, `cursor`, `nextCursor`);
    - RFC 9457 problem details (`application/problem+json`, `ErrorModel`);
    - 404 versus an empty page;
    - the `127.0.0.1:8080` default.

    Cite the pinned GitHub sources: ADR-005, ADR-008 and the vulnfeed README.
  - **curl files:**
    - one command each, `curl -sS "${VULNFEED_URL:-http://127.0.0.1:8080}/v1/…"`;
    - use the parameter's `example` from `api.json` where there is one, and otherwise a real value from the README;
    - `getCvesBatch` posts `-H 'content-type: application/json' -d '{"cveIds":["CVE-2024-3094","CVE-2021-44228"]}'` (check the body field names against the `CveBatchRequest` schema).
  - **Sidebar:** insert a "Server" group after "Getting started":
    ```js
    { label: 'Server', items: [
      'server/feeds',
      { label: 'Routes', items: [{ autogenerate: { directory: 'server/routes' } }] },
      'server/schemas',
    ] },
    ```
    Task 9 appends Database and Ingest config.

- [ ] **Step 1: Write the failing tests** in `scripts/test/examples.test.mjs`:
  - `'every operation has a curl example'`: for each id in `api.operations`, `examples/curl/<id>.sh` exists. Every `.sh` in `examples/curl/` names a known operation.
  - `'every operation is documented on its routes page'`: for each tag, `src/content/docs/server/routes/<tag>.mdx` contains, for each of its operations, the line `## <id>` followed (after blank lines) by `<Operation id="<id>"`, plus `<CurlExample op="<id>" />`.
  - `'snippetPath'`: `snippetPath('java', 'getCve') === 'examples/sdk/java/GetCve.java'` and `snippetPath('go', 'getCve') === 'examples/sdk/go/getCve.go'`.

- [ ] **Step 2: Run them to make sure they fail.** Run `node --test 'scripts/test/examples.test.mjs'`. Expected: FAIL.

- [ ] **Step 3: Write the 16 curl files and `CurlExample`.** Then write the five route pages, the Feeds page and the Schemas page copy with `dylan-blog-voice`.
  - **Feeds** covers:
    - the four sources and their upstream feeds: CVE 8 feeds, CPE 3, OVAL 9 families and 18 releases, MSRC. The counts come from `src/data/config.yaml` and the vulnfeed README;
    - the vulsio library each loads (go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, goval-dictionary v0.15.3) and vulnfeed's own MSRC loader;
    - the feed states `ok`, `stale`, `unavailable`, `never-loaded` and `disabled`, and that a failed feed is skipped and flagged (ADR-006);
    - that data changes only when `ingest` runs.

    Link each fact to its pinned source.
  - **Schemas** covers:
    - why there are two files: 3.1 is the source, and 3.0.3 feeds the generators (ADR-004);
    - download links `/vulnfeed-docs/openapi/openapi.yaml` and `/vulnfeed-docs/openapi/openapi-3.0.yaml`;
    - then `<SchemaList />`.

- [ ] **Step 4: Verify.**
  - `make test` passes, including copy rules over `server/**`.
  - `make build` passes, with the links validator.
  - `make test-site` passes, with the fragment test.
  - In `make preview`, check one route page in both themes.

- [ ] **Step 5: Commit.** `docs: server feeds, routes and schemas`

### Task 9: Database and Ingest config pages

**Files:**
- Create:
  - `src/content/docs/server/database/index.mdx` and `src/content/docs/server/database/{cve,cpe,oval,msrc,meta}.mdx`
  - `src/content/docs/server/config.mdx`
  - `scripts/lib/config-keys.mjs`, `scripts/test/config-keys.test.mjs`
- Modify: `astro.config.mjs`

**Interfaces:**
- Consumes: `<Erd>` (Task 7), `db.json`, `src/data/config.yaml` (Task 1).
- Produces:
  - **`configKeys(yamlText): string[]`**:
    - takes the dotted paths of every leaf key in a YAML file whose settings are all commented out, in file order;
    - a key line is `#` followed by an indent and then `key:`;
    - a line whose text after the first `#` starts (after spaces) with `#` is a comment and is skipped;
    - nesting comes from indentation;
    - a leaf is a key with an inline value.
  - **Database overview** (`server/database/index.mdx`, slug `server/database`, `sidebar.order: 0`) covers:
    - one schema per source (ADR-002);
    - roles: `vulnfeed_ingest` owns every schema and writes; `vulnfeed_serve` has `USAGE` and `SELECT` only. Cite `db.json`'s owner and usage, and the dump in `data/`;
    - why there are no foreign keys: upstream GORM models, so relations are inferred by name and drawn dashed;
    - where the dump came from (`data/README.md`);
    - an index linking the five schema pages with their table counts (cpe 2, cve 94, meta 1, msrc 4, oval 12).
  - **`server/database/cve.mdx`:** one `## <group>` section per `CVE_GROUPS` entry, each `<Erd schema="cve" group="<g>" />` with a one-line note on the feed. The other four pages each have one `<Erd schema="<s>" />` and a short intro. Their `sidebar.order` values are cve 1, cpe 2, oval 3, msrc 4, meta 5.
  - **`server/config.mdx`:**
    - the synced file in a code block, imported raw from `src/data/config.yaml`;
    - a breakdown table with one row per leaf key, written as the literal dotted path in inline code (`` `sources.cve.nvd` ``), giving meaning, default and effect;
    - prose on environment variable precedence (names from the vulnfeed README), that `serve` reads the file at start (recreate the container after a change), and keeping credentials out.
  - **Sidebar:** the Server group becomes:
    ```js
    'server/feeds', Routes, 'server/schemas',
    { label: 'Database', items: [{ autogenerate: { directory: 'server/database' } }] },
    'server/config',
    ```

- [ ] **Step 1: Write the failing tests** in `scripts/test/config-keys.test.mjs`:
  - `'reads leaf keys from a commented-out file'`: an inline fixture
    ```
    #server:
    #  # a comment
    #  allowed_hosts: []
    #sources:
    #  oval:
    #    suse:
    #      opensuse-leap: ["16.0"]
    ```
    gives `['server.allowed_hosts', 'sources.oval.suse.opensuse-leap']`.
  - `'the real config has 27 leaf keys'`: `configKeys(src/data/config.yaml).length === 27`, and the result includes `sources.msrc.ref` and `sources.oval.suse.suse-enterprise-server`.
  - `'every config key is explained'`: each key appears in `src/content/docs/server/config.mdx` as `` `<key>` ``.

- [ ] **Step 2: Run them to make sure they fail.** Run `node --test 'scripts/test/config-keys.test.mjs'`. Expected: FAIL.

- [ ] **Step 3: Implement** `configKeys`, then write the six database pages and the config page with `dylan-blog-voice`.

- [ ] **Step 4: Verify.**
  - `make test`, `make build` and `make test-site` all pass.
  - In `make preview`, open `server/database/cve/` and `server/database/oval/` in a browser (Playwright). Every diagram renders, the browser console shows no Mermaid parse error, and the smallest label is at least 10px, with sideways scrolling where needed.
  - Take dark and light screenshots of `oval` and of the `mitre` group for the final review, and save them under `.superpowers/sdd/<this plan>/screens/`.

- [ ] **Step 5: Commit.** `docs: database ERDs and the ingest config breakdown`

---

## Phase 5: SDK section

### Task 10: Example harness, `make examples-check`, and the Meta operations page

**Files:**
- Create:
  - `mise.examples.toml`, `examples/package.json`, `examples/pnpm-lock.yaml`
  - `scripts/examples-check.mjs`
  - `src/components/vulnfeed/SdkExample.astro`
  - `examples/sdk/<lang>/{health,listSources,ready}.<ext>` (15 files)
  - `examples/setup/<lang>/…` (5 files)
  - `src/content/docs/sdk/operations/meta.mdx`
- Modify: `Makefile`, `astro.config.mjs`, `scripts/test/examples.test.mjs`, `README.md` (Commands)

**Interfaces:**
- Consumes: `LANGS`, `snippetPath` (Task 8), `operationsFor` (Task 6), `Operation` with `link="route"`.
- Produces:
  - **`mise.examples.toml`:** `go = "1.27.4"`, `java = "temurin-21.0.13.1+2.0.LTS"`, `maven = "3.10.2"`, `python = "3.13.18"`. These are the SDK's `tools/versions.env` pins. CI's `jdx/mise-action` doesn't set `MISE_ENV`, so it never installs them.
  - **`examples/package.json`:** private, `"type": "module"`, exact devDependencies:
    - `typescript` 6.0.3, `@types/node` 26.6.11;
    - `@angular/core` and `@angular/common` 22.3.0, `rxjs` 7.8.2;
    - `react` 19.3.1, `@types/react` 19.3.3, `@tanstack/react-query` 5.108.4.

    It has its own `pnpm-lock.yaml`, and it isn't a workspace of the root package. The root `pnpm install` and CI don't install it.
  - **`make examples-check`:** `MISE_ENV=examples mise exec -- node scripts/examples-check.mjs`, with optional `LANG=<id|react>` passed as `--lang`. Add it to `.PHONY` with `##` help that marks it local only.
  - **`scripts/examples-check.mjs`:**
    1. `findVfRoot()`, then `resolveCommit(<vf>/vulnfeed-sdk, 'origin/master')`.
    2. `git -C <sdk> archive <sha> sdks` piped into `tar -x -C <tmp>`, where `tmp` comes from `mkdtemp(os.tmpdir())`. Never touch the sibling working tree.
    3. `pnpm -C examples install --frozen-lockfile`.
    4. Run each group, printing `examples-check: <group> ok (<n> files)`; on the first failure, print the tool output and exit 1.
    5. Remove `tmp` in `finally`.

    The groups:

    | Group | Files | Check |
    |---|---|---|
    | `typescript-fetch` | `examples/sdk/typescript-fetch/*.ts`, `examples/setup/typescript-fetch/*.ts`, `examples/patterns/*/typescript-fetch/*.ts` | a temp tsconfig (`strict`, `noEmit`, `module: esnext`, `moduleResolution: bundler`, `target: es2024`, `types: ['node']`, `typeRoots` → `examples/node_modules/@types`, `skipLibCheck`) with `paths` `@d-bryan/vulnfeed-sdk-fetch` → `<tmp>/sdks/typescript-fetch/src/index.ts`; run `examples/node_modules/.bin/tsc -p` |
    | `typescript-angular` | `examples/sdk/typescript-angular/*.ts`, `examples/setup/typescript-angular/*.ts` | the same, plus `experimentalDecorators: true`, with `paths` `@d-bryan/vulnfeed-sdk-angular` → `<tmp>/sdks/typescript-angular/index.ts` |
    | `react` | `examples/patterns/ui-component/*.tsx` | the same as fetch, plus `jsx: react-jsx` |
    | `go` | `examples/sdk/go/*.go`, `examples/setup/go/*.go`, `examples/patterns/*/go/*.go` | copy each file to `<tmp>/gocheck/<name>/main.go`, using a unique dir per file (`<group>-<base>`); one `go.mod` (`module vulnfeed-docs/examples`, `go 1.27`, `require github.com/d-bryan/vulnfeed-sdk/sdks/go v0.0.0`, `replace … => <tmp>/sdks/go`); then `go mod tidy`, `go vet ./...` and `go build ./...` |
    | `java` | `examples/sdk/java/*.java`, `examples/setup/java/*.java` | `mvn -B -q -f <tmp>/sdks/java/pom.xml package -DskipTests`, then `mvn -B -q -f … dependency:build-classpath -Dmdep.outputFile=<tmp>/cp.txt`, then `javac -d <tmp>/javaout -cp <tmp>/sdks/java/target/classes:<cp> <files>` |
    | `python` | `examples/sdk/python/*.py`, `examples/setup/python/*.py` | `python -m venv <tmp>/venv`, then `<tmp>/venv/bin/pip install --quiet <tmp>/sdks/python mypy==2.4.1 types-python-dateutil==2.9.0.20261122`, then `<tmp>/venv/bin/mypy <files>` |

    `--lang=<group>` runs one group. A group with no files is skipped with `examples-check: <group> skipped (no files)`.
  - **Snippet shape:**
    - Each snippet is 5 to 15 lines, and starts with one comment line saying what it prints.
    - It builds the client from `VULNFEED_URL` with the `http://127.0.0.1:8080` default, makes one call to its operation, and prints one field.
    - Follow the client construction in the SDK's `examples/<lang>/kb-superseded/` at the synced SHA:
      - fetch: `new XApi(new Configuration({ basePath }))` with top-level await;
      - Go: `vulnfeed.NewConfiguration()`, `cfg.Servers`, then `NewAPIClient(cfg).XAPI.Op(ctx, …).Execute()`;
      - Java: `new ApiClient().setScheme/Host/Port/BasePath("")`, in a `public class <PascalOp>` with `main`;
      - Python: `vf.Configuration(host=…)`, then `vf.XApi(vf.ApiClient(config)).op(...)`.
    - Angular snippets are a standalone `@Component` class named `<PascalOp>Component`. It uses `inject(XService)` and exposes the call's observable, with a one-line template.
  - **Setup files:** `examples/setup/<lang>/client.<ext>` (Java `Client.java`; Angular `app.config.ts` exporting an `ApplicationConfig` with `provideHttpClient(withFetch())` and `{ provide: BASE_PATH, useValue: … }`). Each builds the client and calls `listSources` (the SDKs exclude `health` and `ready`). The SDK Overview (Task 13) renders these.
  - **`<SdkExample op="health" />`:** `import.meta.glob('/examples/sdk/*/*.{ts,go,java,py}', { query: '?raw', import: 'default', eager: true })`, then `<Tabs syncKey="sdk-lang">` with one `<TabItem label={lang.label}>` per `LANGS` entry, each holding `<Code code lang title={file name} />`. It throws at build time if a file is missing. `<SdkSetup />` is the same over `examples/setup/*/*`; put it in the same file or a sibling component.
  - **SDK operations page shape** (`sdk/operations/<tag>.mdx`, `sidebar.order` as in Task 8, title for example "Meta operations"): a short intro, then per operation:
    ```mdx
    ## health

    <Operation id="health" link="route" />

    <SdkExample op="health" />
    ```
  - **Sidebar:** add an "SDK" group after "Server": `{ label: 'SDK', items: [{ label: 'Operations', items: [{ autogenerate: { directory: 'sdk/operations' } }] }] }`.

- [ ] **Step 1: Write the failing tests.** Extend `scripts/test/examples.test.mjs`:
  - `'snippets exist for every operation on a written SDK page'`: for each `src/content/docs/sdk/operations/<tag>.mdx` that exists, every operation of that tag has a `## <id>` heading, `<Operation id="<id>" link="route" />` and `<SdkExample op="<id>" />`, and a file at `snippetPath(lang, id)` for all 5 langs.
  - `'no snippet for an unknown operation'`: every file under `examples/sdk/<lang>/` maps back to an operation in `api.json` (Java via de-PascalCase).
  - `'every setup file exists'`: one setup file per lang.

- [ ] **Step 2: Run them to make sure they fail.** Run `node --test 'scripts/test/examples.test.mjs'`. Expected: FAIL.

- [ ] **Step 3: Build the harness.** Write `mise.examples.toml` and `examples/package.json`, then run `pnpm -C examples install` to create the lockfile. Write `scripts/examples-check.mjs` and the Makefile target.

- [ ] **Step 4: Write the content.** Write the 5 setup files, the 15 Meta snippets, `SdkExample`, the Meta page and the sidebar entry.

- [ ] **Step 5: Run `MISE_ENV=examples mise install`, then `make examples-check`.** Expected: `ok` for `typescript-fetch`, `typescript-angular`, `go`, `java` and `python`, and `react` skipped (no files).

  Then prove the check bites:
  1. Rename the call in `examples/sdk/go/health.go` to a method that doesn't exist.
  2. Run `make examples-check LANG=go`; it must fail.
  3. Revert the change and run it again; it must print `ok`.

  Do the same once for `python`.

- [ ] **Step 6: Verify.**
  - `make test`, `make build` and `make test-site` pass.
  - The SDK checkout is untouched: `cd ~/dev/claude/lab/vf/vulnfeed-sdk && git status --porcelain` prints nothing. Run it as one plain command; the worktree guard refuses compound git forms.
  - In `make preview`, choosing Go on the Meta page keeps Go selected after reloading.

- [ ] **Step 7: Document.** Under README "Commands", add `make examples-check`: what it checks, that it's local only, and `MISE_ENV=examples mise install` once.

- [ ] **Step 8: Commit.** `feat: checked SDK examples, examples-check, and the Meta operations page`

### Task 11: CVE and CPE operations

**Files:**
- Create:
  - `examples/sdk/<lang>/{getCve,getCvesBatch,listCveAdvisories,listCveIds,listCvesByCpe,listCpeVendorProducts,listCpes,searchCpes}.<ext>` (40 files)
  - `src/content/docs/sdk/operations/{cve,cpe}.mdx`

**Interfaces:**
- Consumes: the snippet shape, `SdkExample` and the page shape from Task 10.
- Produces:
  - Paged operations (`listCpeVendorProducts`, `listCpes`, `searchCpes`, `listCveAdvisories`, `listCveIds`, `listCvesByCpe`) show one page with `limit` set, and print the first item's key field plus `nextCursor`. The full paging loop belongs to the patterns (Task 13).
  - Argument values come from `api.json` parameter `example`s.

- [ ] **Step 1: Write the 40 snippets and the two pages** in the Task 10 shapes.
- [ ] **Step 2: Run `make examples-check`.** Every group prints `ok`, with the snippet counts grown by 8 per language.
- [ ] **Step 3: Run `make test`, `make build` and `make test-site`.** All pass.
- [ ] **Step 4: Commit.** `docs: CVE and CPE SDK operations with checked examples`

### Task 12: MSRC and OVAL operations; full coverage; Routes link to the SDK

**Files:**
- Create:
  - `examples/sdk/<lang>/{getKbSupersedence,getMsrcVulnerability,listOvalAdvisories,listOvalByCve,listOvalByPackage}.<ext>` (25 files)
  - `src/content/docs/sdk/operations/{msrc,oval}.mdx`
- Modify: `src/content/docs/server/routes/*.mdx` (`link="sdk"`), `scripts/test/examples.test.mjs`

**Interfaces:**
- Consumes: the Task 10 shapes, and `Operation`'s `link="sdk"`.

- [ ] **Step 1: Write the failing test.** Add `'every operation is on its SDK page with all five languages'` to `examples.test.mjs`. For every SDK operation (every operation in `api.json` minus `sdk.json`'s excluded operations, `health` and `ready` today), `src/content/docs/sdk/operations/<tag>.mdx` exists and passes the Task 10 checks, and there are exactly 70 files under `examples/sdk/*/` (14 × 5). Also add `'routes link to the SDK'`: each routes page has `<Operation id="<id>" link="sdk" />` for each of its SDK operations, and no `link="sdk"` on an excluded one.

- [ ] **Step 2: Run it to make sure it fails.** Run `node --test 'scripts/test/examples.test.mjs'`. Expected: FAIL (msrc and oval missing).

- [ ] **Step 3: Write the content.** Write the 25 snippets and two pages, and add `link="sdk"` to the 14 SDK operations' `<Operation>` tags on the routes pages (not `health` or `ready`, which the SDKs exclude). For `getKbSupersedence`, keep it trivial and link the SDK's `kb-superseded` example on GitHub, pinned, for the full program.

- [ ] **Step 4: Verify.**
  - `make examples-check`: every group `ok`.
  - `make test`, `make build` and `make test-site` pass, including the fragment test across Routes and SDK pages.

- [ ] **Step 5: Commit.** `docs: MSRC and OVAL SDK operations; routes link to the SDK`

### Task 13: SDK overview and patterns

**Files:**
- Create:
  - `src/content/docs/sdk/overview.mdx`
  - `src/content/docs/sdk/patterns/{cli,service,ui-component}.mdx`
  - `examples/patterns/cli/typescript-fetch/main.ts`, `examples/patterns/cli/go/main.go`
  - `examples/patterns/service/go/main.go`, `examples/patterns/service/typescript-fetch/server.ts`
  - `examples/patterns/ui-component/CveCard.tsx`
- Modify: `astro.config.mjs`, `scripts/test/examples.test.mjs`

**Interfaces:**
- Consumes: `src/data/sdk.json` (Task 4), `<SdkSetup />` (Task 10), and Starlight `<Code>`.
- Produces:
  - **Overview** (`sidebar.order` 0) covers:
    - the five SDKs in a table built from `sdk.json`'s `sdks` array (Task 10 changed the shape to `{ sdks, excludedOperations }`): label, package, version (Go: "repo tag"), import;
    - that the SDKs leave out `health` and `ready` (`sdk.json` `excludedOperations`, from the pinned `config/sdk-common.yaml`), so the setup calls `listSources`;
    - how to get each, as the SDK README describes it at the pinned SHA: local checkout, packed tarball for TypeScript (as `vulnfeed-client` does), Go `replace`, `mvn install`, `pip install -e`;
    - `<SdkSetup />`;
    - common concerns: the cursor paging loop, 404 versus empty, problem details errors per language, timeouts.
  - **CLI pattern:** `cves-for-cpe <cpe name>` pages through `listCvesByCpe` with the cursor loop until `nextCursor` is empty, and prints each CVE ID with its NVD CVSS v3 base score, when present. It follows `kb-superseded`'s conventions: usage on stderr with exit 2, bad input with exit 1, a lookup failure with exit 1, and `VULNFEED_URL` with the default. TypeScript fetch and Go versions; the page shows both in `<Tabs syncKey="sdk-lang">` with the TypeScript and Go labels.
  - **Service pattern:** an HTTP middleware `enrich(next)` that reads the `cve` query parameter and calls `getCve`.
    - It attaches the result to the request (Go: `context.WithValue` with an unexported key type; Node: a `WeakMap<IncomingMessage, CveDetail>`).
    - A vulnfeed 404 becomes a 404 JSON reply, any other SDK error a 502, and a 5-second timeout applies to the call.
    - A handler `GET /triage?cve=` replies with `{ cve, summary, published }` from the attached value. Check the field names against `CveDetail`.
    - It uses Go `net/http` and Node `node:http`, with no new dependencies.
  - **UI component pattern:** `CveCard.tsx` exports `useCve(id)`, which is `useQuery` with `queryKey: ['getCve', id]` and turns a 404 into `null`, and `CveCard({ id })`, which renders loading, not found, error and the summary. It uses plain JSX with no MUI. The page links the client's real hooks on GitHub, pinned: `src/query/useSdkQuery.ts`.
  - **Sidebar:** the SDK group becomes `['sdk/overview', { label: 'Patterns', items: [{ autogenerate: { directory: 'sdk/patterns' } }] }, Operations]`.
  - Each pattern page imports its files raw into `<Code>` and explains the program in short sections.

- [ ] **Step 1: Write the failing test.** Add `'every pattern file is shown on its page'`: each file under `examples/patterns/<name>/` is referenced by an import in `src/content/docs/sdk/patterns/<name>.mdx`.

- [ ] **Step 2: Run it to make sure it fails.** Run `node --test 'scripts/test/examples.test.mjs'`. Expected: FAIL.

- [ ] **Step 3: Write the content.** Write the five pattern files, then the four pages with `dylan-blog-voice`. Update the sidebar.

- [ ] **Step 4: Verify.**
  - `make examples-check`: all six groups `ok`, with `react` no longer skipped.
  - `make test`, `make build` and `make test-site` pass.

- [ ] **Step 5: Commit.** `docs: SDK overview and CLI, service and UI component patterns`

---

### Task 13b: Snippets fit the rendered code column (added during execution)

At 1440x900 the `<Code>` block shows 66 monospace columns (Expressive Code renders a tab as 2). In Task 13, 32 of the 70 operation snippets and the Go setup file scrolled sideways. The pattern files were already reflowed to fit.

**Files:**
- Modify: `examples/sdk/**`, `examples/setup/**`, `scripts/test/examples.test.mjs`

**Interfaces:**
- Produces:
  - every line in `examples/sdk/**` and `examples/setup/**` is at most 66 columns, with a tab counted as 2;
  - the line caps rise as the reflow needs; pick the smallest caps that fit, per language, and state them in the test's comment;
  - the patterns get the same 66-column rule in the test.

- [ ] **Step 1: Update the test first.** Change the column rule to 66 (tab = 2), cover `examples/patterns/**` too, and set the new line caps. Run `node --test 'scripts/test/examples.test.mjs'` and expect it to FAIL, listing the overflowing files.
- [ ] **Step 2: Reflow every overflowing file.** Use idiomatic breaks: argument lists, builder chains, and comments on their own line. Keep the same argument values and printed fields, and keep the cross-language consistency.
- [ ] **Step 3: Verify.**
  - `make examples-check`: all six groups `ok`.
  - `make test`, `make build` and `make test-site` pass.
  - At 1440x900, no code block on any `sdk/**` page scrolls sideways. Check with a Playwright script that compares `scrollWidth` to `clientWidth` on every `pre`, and report the count.
- [ ] **Step 4: Commit.** `fix: SDK snippets fit the page's code column`

## Phase 6: review

### Task 14: Home page, docs, floors and final checks

**Files:**
- Modify:
  - `src/content/docs/index.mdx`, `src/content/docs/system/overview.md`
  - `scripts/site-test/links.test.mjs`
  - `README.md`, `CLAUDE.md`

**Interfaces:**
- Consumes: everything above.

- [ ] **Step 1: Raise the floors.** In `scripts/site-test/links.test.mjs`, raise the floors to `pages.length >= 40` and `urls.size >= 50`. Raise the page floor in `scripts/site-test/obsidian.test.mjs`, which Task 2 also lowered to `>= 15`, to `>= 40`. Remove the Task 2 comments. Run `make build && make test-site` and expect a pass. The site has about 42 pages; report the real number.

- [ ] **Step 2: Add the entry points.**
  - On the home page, add a section after "How it fits together" with two `ProjectCard`s: "Server reference" → `/vulnfeed-docs/server/feeds/` and "Using the SDKs" → `/vulnfeed-docs/sdk/overview/`, each with a one-line description in the owner's voice. Use the existing `Section` and `ProjectCard` components.
  - Check every Key decisions row still reads well now that it links GitHub.
  - In `system/overview.md`, mention the Server and SDK sections where the old Reference sentence was.

- [ ] **Step 3: Update `README.md` and `CLAUDE.md`.**
  - What `make sync` now writes (`src/data/*`, `public/openapi/*`).
  - The `data/` dump and `make erd` / `erd-check`.
  - `make examples-check` and `MISE_ENV=examples`.
  - That `src/data/` and `public/openapi/` are generated and never hand-edited.
  - CLAUDE.md's "Commands" and "What this repo is" paragraphs must match: authored pages now include `server/` and `sdk/`.

- [ ] **Step 4: Run the full verification.** All of these must pass, with their output in the report:
  - `make test`
  - `make sync-check`
  - `make erd-check`
  - `make build`
  - `make test-site`
  - `make lint`
  - `make examples-check`

  Then confirm the source repos have no local changes from this work: `git status --porcelain` in each sibling repo, run as a plain command per repo.

- [ ] **Step 5: Take screenshots** (Playwright, `make preview`, 1440x900, light and dark) of the home page, `server/routes/cve/`, `server/schemas/`, `server/database/oval/`, `server/config/`, `sdk/overview/`, `sdk/operations/cve/` and `sdk/patterns/service/`. Save them under the plan workspace's `screens/` for the owner.

- [ ] **Step 6: Commit.** `docs: home entry points to the Server and SDK sections; docs and floors`
