# vulnfeed-client Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Status:** executed 2026-12-01, Tasks 1 to 12 in commits `2a88021` to `9890c2f`, then a final-review fix (`2ff0c69`) and the switch to pnpm (`d270ae4`). Every step is ticked. Commands are updated to pnpm so they can be rerun. Where the build departed from the plan, an _As built_ note says how; the spec's [Changes since approval](../specs/2026-12-01-vulnfeed-client-design.md#changes-since-approval) table explains why.

**Goal:** A React + TypeScript + MUI demo app that exercises all 14 operations of `@d-bryan/vulnfeed-sdk-fetch` against a local vulnfeed server, plus a `compose.yaml` stack (`vulnfeed-client`) that builds and runs client and server together.

**Architecture:** Vite SPA. Every API request goes through an SDK `*Api` instance; a per-call SDK middleware records label, URL, status and timing for the on-screen "SDK call" card. TanStack Query hooks wrap the calls (`useInfiniteQuery` for cursor paging); React Router keeps every input in the URL. The app reaches the server through a same-origin `/v1` proxy: Vite in dev, nginx in the compose stack, which `include:`s vulnfeed's own `deploy/compose.yaml`.

**Tech Stack:** Vite 8, React 19, TypeScript 7 (strict), MUI 9 (`@mui/material`, `@mui/icons-material`, `@emotion/react`, `@emotion/styled`), React Router 8 (`react-router`), TanStack Query 5, Vitest 5 + React Testing Library 16 + jsdom, oxlint, Prettier, pnpm 12. nginx (unprivileged) and Node 24 images for the container.

**Spec:** `docs/superpowers/specs/2026-12-01-vulnfeed-client-design.md`

## Global Constraints

- **Where to work:** app code works in any checkout, including a worktree under `.claude/worktrees/` (run `pnpm install` there first). The compose stack and `pnpm sdk:pack` use `../vulnfeed` and `../vulnfeed-sdk`, so run those from a checkout whose parent holds them: the main checkout `lab/vulnfeed-client`. _As built:_ the plan ran in a sibling worktree (`git worktree add ../vulnfeed-client-impl`), because the SDK was then a `file:../` link.
- Every request goes through an SDK `*Api` class; no hand-written `fetch` to the API anywhere.
- SDK dependency: `"@d-bryan/vulnfeed-sdk-fetch": "file:vendor/d-bryan-vulnfeed-sdk-fetch-0.1.0.tgz"`, a packed build of `../vulnfeed-sdk/sdks/typescript-fetch` committed in `vendor/`. `pnpm sdk:pack` refreshes it (packing runs the SDK's `prepare` → `build`). _As built:_ Tasks 1 to 5 used a `file:../vulnfeed-sdk/sdks/typescript-fetch` link; Task 6 replaced it.
- Import helpers from the ESM build: `@d-bryan/vulnfeed-sdk-fetch/dist/esm/problem.js` (`toProblem`) and `@d-bryan/vulnfeed-sdk-fetch/dist/esm/specVersion.js` (`SERVER_TAG`, `SPEC_SHA256`, `SDK_VERSION`, `GENERATOR_VERSION`).
- SDK `Configuration` uses `basePath: ''` (same-origin `/v1/...`).
- Page sizes: CPE lists and search, CVE ID list: `limit: 50`. CVE by CPE, CVE advisories, OVAL package and advisory lists: `limit: 25`. Batch: 1 to 50 IDs matching `^CVE-\d{4}-\d{4,}$`.
- Advisory feeds: `euvd`, `fortinet`, `paloalto`, `cisco`. `arch` applies only to `amazon`, `oracle`, `fedora`.
- `listCvesByCpe` takes a CPE **2.2 URI** (`cpe:/a:paloaltonetworks:pan-os`), so CPE links pass `CpeEntry.uri` / `CpeMatch.uri`, not `formattedString`.
- "Nothing found" 404s render as an empty state, not an error: `getCve`, `getMsrcVulnerability`, `getKbSupersedence`. All other 404s (e.g. an unconfigured OVAL family/release) are errors.
- Every model array is `T[] | null`; treat `null` as empty everywhere.
- MSRC text fields may hold HTML: render as plain text, never with `dangerouslySetInnerHTML`.
- Compose: project `vulnfeed-client`; containers `vulnfeed-client-db`, `vulnfeed-client-serve`, `vulnfeed-client-ingest`, `vulnfeed-client-web`; server published only on `127.0.0.1:${VULNFEED_CLIENT_API_PORT:-18080}`; client on `127.0.0.1:${VULNFEED_CLIENT_PORT:-3000}`. nginx proxies `/v1/` to `http://vulnfeed:8080` with `Host: localhost`, answers only loopback `Host`s (421 for any other, keeping vulnfeed's DNS-rebinding protection), and resolves `vulnfeed` per request so a server restart doesn't break it.
- Dev proxy target: `VULNFEED_URL`, default `http://127.0.0.1:18080`, with `changeOrigin: true`.
- Node 24 in the container; pnpm 12 everywhere (pinned in `mise.toml` and `package.json`'s `packageManager`). Base images pinned by digest.
- Package versions: latest within the majors listed in Tech Stack. TypeScript and the linter: whatever `create-vite`'s `react-ts` template installs (TypeScript 7 and oxlint).

## Review Focus

1. **`null` arrays from the server** (every list field is nullable): pages and helpers must render them as empty, never crash. Tests: Task 3 (`items: null` page), Task 7 (`summarizeCve` with all sources `null`), Task 10 (`ovalReleases` with `items: null`).
2. **Lowercase or padded CVE IDs** typed or linked (`" cve-2024-3400 "`): the server wants upper case, so normalize before calling. Test: Task 7 (`normalizeCveId`, and the lookup page hitting `/v1/cves/CVE-2024-3400` from `/cves/cve-2024-3400`).
3. **KB entered with a prefix** (`KB5034441`): the server wants digits only. Test: Task 11 (`normalizeKbId`, and the KB tab hitting `/v1/msrc/kbs/5034441/supersedence`).
4. **CPE strings with reserved characters** (`:`, `/`, `*`, `\`) in links and query strings: they must survive a round trip into the SDK call unchanged. Test: Task 4 (`paths.cpeCves` round trip).
5. **A stale URL naming an unconfigured OVAL release** (`/oval?family=debian&release=11`): show the server's 404 problem and keep the pickers usable. Test: Task 10.

---

## File Structure

```
vulnfeed-client/
  package.json, pnpm-lock.yaml, mise.toml, index.html, vite.config.ts, tsconfig*.json,
  .oxlintrc.json, .prettierrc.json, .prettierignore
  Dockerfile, .dockerignore, compose.yaml, compose.vulnfeed.yaml, .env.example
  nginx/                     default.conf, vulnfeed-client.conf.template (rendered at start)
  vendor/                    the packed SDK tarball
  README.md, docs/screenshot.png
  src/
    main.tsx                 providers: QueryClient, theme, SdkProvider, router
    App.tsx                  route table
    theme.ts                 MUI theme (light + dark color schemes)
    examples.ts              "Try" example values
    paths.ts                 URL builders for cross-links
    sdk/
      client.ts              createApis(), Apis type, ApisContext, useApis()
      SdkProvider.tsx        SdkProvider
      callLog.ts             call records store + per-call middleware
      formatCall.ts          "cveApi.getCve({ cveId: \"…\" })" text
      errors.ts              describeError() → UiError
      versions.ts            re-exports SDK version constants
    query/
      useSdkQuery.ts         SdkCallSpec, useSdkQuery()
      useSdkInfiniteQuery.ts SdkPageSpec, useSdkInfiniteQuery()
      queryClient.ts         createQueryClient()
      retry.ts               retryUnlessClientError()
    components/
      Layout.tsx, Page.tsx, ServerStatus.tsx, VersionFooter.tsx, ColorModeToggle.tsx
      SdkCallCard.tsx, RawJson.tsx, ErrorAlert.tsx, EmptyState.tsx, LoadMore.tsx,
      TryChip.tsx, EntityLinks.tsx, QueryState.tsx, PagedResults.tsx, dates.ts
    features/
      sources/  useSources.ts, SourcesPage.tsx
      cve/      cveId.ts, summarizeCve.ts, CveLookupPage.tsx, CveSourceTabs.tsx,
                batch.ts, CveBatchPage.tsx, CveBrowsePage.tsx, CveAdvisoriesPage.tsx
      cpe/      wfn.ts, CpePage.tsx, CpeBrowse.tsx, CpeSearch.tsx, CpeCves.tsx
      oval/     ovalReleases.ts, OvalPage.tsx, OvalByPackage.tsx, OvalByCve.tsx, OvalAdvisories.tsx
      msrc/     kb.ts, htmlToText.ts, MsrcPage.tsx, MsrcVulnerabilityView.tsx, KbSupersedenceView.tsx
    test/
      setup.ts               jest-dom, cleanup, clearCallLog()
      fixtures.ts            json(), problem(), cveDetail(), page() helpers
      render.tsx             renderWithProviders(ui, { route, fetchApi })
```

Tests sit next to the file they test (`foo.ts` → `foo.test.ts`).

---

### Task 1: Scaffold the app and link the SDK

**Files:**

- Create: the Vite `react-ts` scaffold at repo root (keep `docs/`, `.gitignore`), `vite.config.ts`, `src/test/setup.ts`, `src/sdk/sdkLink.test.ts`, `.prettierrc.json`
- Modify: `package.json` (deps, scripts), `.gitignore` (keep `node_modules/`, `dist/`, `.env`, `.remember/`; add `.claude/worktrees/`)

**Interfaces:**

- Produces: `package.json` scripts `dev`, `build`, `preview`, `test` (`vitest run`), `typecheck` (`tsc -b`), `lint` (`oxlint`), `format`. A global `__VULNFEED_PROXY_TARGET__: string` (Vite `define`) declared in `src/vite-env.d.ts`.

- [x] **Step 1: Build the SDK.** Run `cd ../vulnfeed-sdk/sdks/typescript-fetch && npm install && ls dist/esm/problem.js dist/esm/specVersion.js` (the SDK repo uses npm). Expected: both files listed. _As built:_ no longer needed for the client; `pnpm sdk:pack` builds it when refreshing `vendor/`.
- [x] **Step 2: Scaffold.** `pnpm create vite@latest` with template `react-ts` into a temp dir, then move its files into the repo root (the root already holds `docs/` and `.gitignore`). Delete the template's demo content (`App.css`, counter, logos). _As built:_ the template ships oxlint and TypeScript 7; both were kept.
- [x] **Step 3: Install** (`pnpm add`). Runtime: `@d-bryan/vulnfeed-sdk-fetch@file:../vulnfeed-sdk/sdks/typescript-fetch` (since Task 6, the `vendor/` tarball), `@mui/material@9`, `@mui/icons-material@9`, `@emotion/react`, `@emotion/styled`, `@tanstack/react-query@5`, `react-router@8`. Dev: `vitest@5`, `jsdom`, `@testing-library/react@16`, `@testing-library/user-event`, `@testing-library/jest-dom`, `prettier`.
- [x] **Step 4: Configure `vite.config.ts`.** `server.proxy` and `preview.proxy`: `'/v1': { target: process.env.VULNFEED_URL ?? 'http://127.0.0.1:18080', changeOrigin: true }`. `define: { __VULNFEED_PROXY_TARGET__: JSON.stringify(<same target>) }`. `test: { globals: true, environment: 'jsdom', setupFiles: ['src/test/setup.ts'], server: { deps: { inline: [/vulnfeed-sdk-fetch/] } } }`. Add `optimizeDeps.include: ['@d-bryan/vulnfeed-sdk-fetch']` and `server.fs.allow: ['..']` only if Step 8 shows they're needed. _As built:_ neither was needed.
- [x] **Step 5: Write the failing smoke test** `src/sdk/sdkLink.test.ts`:

```ts
import { Configuration, MetaApi } from '@d-bryan/vulnfeed-sdk-fetch';
import { SDK_VERSION } from '@d-bryan/vulnfeed-sdk-fetch/dist/esm/specVersion.js';

it('calls the API through the linked SDK with a same-origin base path', async () => {
  const fetchApi = vi.fn(
    async () =>
      new Response(JSON.stringify({ items: [] }), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
  );
  const api = new MetaApi(new Configuration({ basePath: '', fetchApi }));
  await expect(api.listSources()).resolves.toEqual({ items: [] });
  expect(fetchApi.mock.calls[0][0]).toBe('/v1/sources');
  expect(SDK_VERSION).toMatch(/^\d+\.\d+\.\d+$/);
});
```

- [x] **Step 6: Run** `pnpm exec vitest run src/sdk/sdkLink.test.ts`. Expected: FAIL until `src/test/setup.ts` exists. Create it, importing `@testing-library/jest-dom/vitest`, then rerun. Expected: PASS.
- [x] **Step 7: Verify the toolchain.** Run `pnpm typecheck && pnpm lint && pnpm build`. Expected: all exit 0.
- [x] **Step 8: Verify the dev proxy.** `pnpm dev`, then `curl -s -o /dev/null -w '%{http_code}' http://localhost:5173/v1/sources`. Expected: `500` or `502` while no server runs (proxy error, not 404 from Vite). Open the page in a browser and check the console for SDK import errors; add the Step 4 fallbacks only if there are any.
- [x] **Step 9: Commit** `chore: scaffold Vite React app and link vulnfeed SDK`.

---

### Task 2: SDK plumbing: APIs, call log, call text, errors

**Files:**

- Create: `src/sdk/client.ts`, `src/sdk/callLog.ts`, `src/sdk/formatCall.ts`, `src/sdk/errors.ts`, `src/sdk/versions.ts`, `src/test/fixtures.ts`
- Test: `src/sdk/callLog.test.ts`, `src/sdk/formatCall.test.ts`, `src/sdk/errors.test.ts`

**Interfaces:**

- Produces:
  - `interface Apis { metaApi: MetaApi; cveApi: CveApi; cpeApi: CpeApi; ovalApi: OvalApi; msrcApi: MsrcApi }`
  - `createApis(config?: Configuration): Apis` (default `new Configuration({ basePath: '' })`)
  - `SdkProvider({ apis?: Apis; children })` and `useApis(): Apis` (React context; default = `createApis()`)
  - `interface CallRecord { id: number; key: string; label: string; method: string; url: string; status: number | null; durationMs: number; at: Date }`
  - `callKey(label: string, params: Record<string, unknown>): string` = `` `${label}(${JSON.stringify(params)})` ``
  - `recordCall(key: string, label: string): Middleware` (`pre` starts a timer; `post` records the status; `onError` records `status: null`)
  - `useLatestCall(key: string): CallRecord | undefined` (via `useSyncExternalStore`), `latestCall(key)`, `clearCallLog(): void` (called from `setup.ts` `afterEach`)
  - `formatCall(label: string, params: Record<string, unknown>): string`
  - `type UiError = { kind: 'problem'; status: number; error?: ErrorModel } | { kind: 'unreachable'; status?: number } | { kind: 'unknown'; message: string }`
  - `describeError(e: unknown): Promise<UiError>`
  - `versions.ts`: re-export the four constants from `dist/esm/specVersion.js`
  - `fixtures.ts`: `json(body, status = 200): Response`, `problem(status, model: Partial<ErrorModel>): Response` (content-type `application/problem+json`), `cveDetail(cveId, overrides?): object` (every source array `[]`), `page(items, nextCursor?)`

- [x] **Step 1: Write the failing tests.**

`formatCall.test.ts`:

```ts
expect(formatCall('CveApi.getCve', { cveId: 'CVE-2024-3400' })).toBe(
  'cveApi.getCve({ cveId: "CVE-2024-3400" })',
);
expect(formatCall('MetaApi.listSources', {})).toBe('metaApi.listSources()');
expect(formatCall('CveApi.getCvesBatch', { cveBatchRequest: { cveIds: ['CVE-2024-3400'] } })).toBe(
  'cveApi.getCvesBatch({ cveBatchRequest: {"cveIds":["CVE-2024-3400"]} })',
);
```

`callLog.test.ts`: build `new CveApi(new Configuration({ basePath: '', fetchApi }))`, call `api.withMiddleware(recordCall(key, 'CveApi.getCve')).getCve({ cveId: 'CVE-2024-3400' })`, then:

- `it('records method, url, status and duration')`: `latestCall(key)` matches `{ label: 'CveApi.getCve', method: 'GET', url: '/v1/cves/CVE-2024-3400', status: 200 }` and `durationMs >= 0`.
- `it('records the status of a failed response')`: stub returns `problem(404, { title: 'Not Found' })`; the call rejects; record `status: 404`.
- `it('records status null when the network fails')`: stub rejects with `new TypeError('Failed to fetch')`; record `status: null`.
- `it('keeps only the latest record per key')`: two calls; `latestCall(key).id` is the second.

`errors.test.ts`: each case drives a real SDK call with a stub `fetchApi` and passes the rejection to `describeError`:

- problem 404 `{ title: 'Not Found', detail: 'no enabled CVE feed has CVE-2099-0001' }` → `{ kind: 'problem', status: 404, error: { title: 'Not Found', detail: … } }`
- problem 400 with `errors: [{ location: 'body.cveIds[0]', message: 'expected pattern' }]` → `error.errors[0].message === 'expected pattern'`
- 502 with body `<html>Bad Gateway</html>` → `{ kind: 'unreachable', status: 502 }`
- 500 with empty body → `{ kind: 'unreachable', status: 500 }`
- network `TypeError` → `{ kind: 'unreachable' }`
- 404 with a plain-text body → `{ kind: 'problem', status: 404 }` and `error` undefined
- `describeError(new Error('boom'))` → `{ kind: 'unknown', message: 'boom' }`

- [x] **Step 2: Run** `pnpm exec vitest run src/sdk`. Expected: FAIL (modules missing).
- [x] **Step 3: Implement** the Produces list. `describeError`: if the error's `name` is `'FetchError'` → unreachable. Otherwise try `toProblem(e)` (it rethrows non-response errors → `unknown` with `message`). `status >= 500` with no `error` → `unreachable` with `status`; anything else → `problem`. The call-log store is a module-level `Map<string, CallRecord>` plus a listener set and an incrementing id.
- [x] **Step 4: Run** `pnpm exec vitest run src/sdk`. Expected: PASS.
- [x] **Step 5: Commit** `feat: SDK client, call log middleware, call formatting and error mapping`.

---

### Task 3: Query hooks

**Files:**

- Create: `src/query/useSdkQuery.ts`, `src/query/useSdkInfiniteQuery.ts`
- Test: `src/query/useSdkQuery.test.tsx`, `src/query/useSdkInfiniteQuery.test.tsx`

**Interfaces:**

- Consumes: `callKey`, `recordCall`, `describeError` (Task 2).
- Produces:
  - `interface SdkCallSpec<TApi extends BaseAPI, TResult> { api: TApi; label: string; params: Record<string, unknown>; run: (api: TApi) => Promise<TResult> }`
  - `useSdkQuery<TApi extends BaseAPI, TResult>(spec, options?: { enabled?: boolean; notFoundAsEmpty?: boolean }): UseQueryResult<TResult | null>`. Query key `[spec.label, spec.params]`. The `run` receives `spec.api.withMiddleware(recordCall(callKey(label, params), label))`. With `notFoundAsEmpty`, a 404 (via `describeError`) resolves to `null`.
  - `interface SdkPageSpec<TApi extends BaseAPI, TItem> { api: TApi; label: string; params: Record<string, unknown>; run: (api: TApi, cursor: string | undefined) => Promise<{ items: TItem[] | null; nextCursor?: string }> }`. `params` excludes the cursor; the call-log key uses `params`.
  - `interface SdkPaged<TItem> { items: TItem[]; hasNextPage: boolean; fetchNextPage: () => void; isFetchingNextPage: boolean; isPending: boolean; error: unknown }`
  - `useSdkInfiniteQuery<TApi extends BaseAPI, TItem>(spec, options?: { enabled?: boolean }): SdkPaged<TItem>`. `getNextPageParam: p => p.nextCursor ?? undefined`; `items` is every page's `items ?? []`, flattened.
  - A 4xx is never retried. _As built:_ the policy lives in the app's `QueryClient` (`retryUnlessClientError` in `src/query/retry.ts`, wired up in Task 5): 5xx and network failures are retried twice, so the hooks set no `retry` of their own.

- [x] **Step 1: Write the failing tests.** Use `renderHook` with a `QueryClientProvider` wrapper (`retry: false`) and APIs built on a stub `fetchApi`.
  - `useSdkQuery`: `it('returns the SDK result')`. `it('resolves a 404 to null when notFoundAsEmpty')`: `result.current.data === null`, `isError === false`. `it('reports a 404 as an error without notFoundAsEmpty')`. `it('does not call when enabled is false')`: `fetchApi` not called.
  - `useSdkInfiniteQuery`: `it('follows nextCursor and flattens items')`: page 1 `page(['CVE-1','CVE-2'], 'c1')`, page 2 `page(['CVE-3'])`; after `fetchNextPage()`, `items` equals the three IDs, `hasNextPage === false`, and the second request URL contains `cursor=c1`. `it('treats items: null as an empty page')`: `items` equals `[]`.
- [x] **Step 2: Run** `pnpm exec vitest run src/query`. Expected: FAIL.
- [x] **Step 3: Implement** both hooks per the Interfaces block.
- [x] **Step 4: Run** `pnpm exec vitest run src/query`. Expected: PASS.
- [x] **Step 5: Commit** `feat: TanStack Query hooks over SDK calls with cursor paging`.

---

### Task 4: Result components and cross-links

**Files:**

- Create: `src/paths.ts`, `src/components/SdkCallCard.tsx`, `RawJson.tsx`, `ErrorAlert.tsx`, `EmptyState.tsx`, `LoadMore.tsx`, `TryChip.tsx`, `EntityLinks.tsx`, `QueryState.tsx`, `src/test/render.tsx`
- Test: `src/paths.test.ts`, `src/components/SdkCallCard.test.tsx`, `src/components/ErrorAlert.test.tsx`, `src/components/results.test.tsx` (as built)

**Interfaces:**

- Consumes: Tasks 2 and 3.
- Produces:
  - `paths`: `cve(id)` → `/cves/${id}`; `cveBatch(ids: string[])` → `/cves/batch?ids=…`; `cveBrowse(cpe?)`; `cveAdvisories(feed)`; `cpeProduct(vendor, product)` → `/cpes?tab=browse&vendor=…&product=…`; `cpeSearch(q)`; `cpeCves(uri)` → `/cpes?tab=cves&cpe=…`; `oval({ family, release, tab: 'package'|'cve'|'advisories', name?, arch?, cve? })`; `msrcVuln(cveId)` → `/msrc?tab=vuln&cve=…`; `kb(kbId)` → `/msrc?tab=kb&kb=…`. Query strings are built with `URLSearchParams`.
  - `SdkCallCard({ label, params })`: shows `formatCall(label, params)` in monospace and, from `useLatestCall(callKey(label, params))`, `GET /v1/... → 200 · 41 ms` (status `null` → `→ network error`). With no record: `not called yet`.
  - `RawJson({ value })`: a "Raw JSON" toggle button revealing `<pre>{JSON.stringify(value, null, 2)}</pre>`.
  - `ErrorAlert({ error })`: runs `describeError` and renders an MUI `Alert`. For `problem`: `${status} ${title}`, `detail`, `type`, `instance`, and one list item per `errors[]` (`location: message`). For `unreachable`: exact copy `The vulnfeed server could not be reached.` plus `The app proxies /v1 to ${__VULNFEED_PROXY_TARGET__}; check that it is running.`. For `unknown`: the message.
  - `EmptyState({ message })`, `LoadMore({ paged: SdkPaged<unknown> })` (a "Load more" button while `hasNextPage`, with a spinner while fetching), `TryChip({ label, to })`.
  - `CveLink({ cveId })`, `KbLink({ kbId })`, `CpeLink({ uri, label? })` (to `paths.cpeCves`).
  - `QueryState({ query, empty?: string, children: (data) => ReactNode })`: spinner while pending, `ErrorAlert` on error, `EmptyState(empty)` when data is `null`, otherwise `children(data)`.
  - `renderWithProviders(ui, { route?: string; fetchApi?: FetchAPI }): RenderResult & { fetchApi: Mock }`: wraps the UI in `QueryClientProvider` (`retry: false`), `SdkProvider` with `createApis(new Configuration({ basePath: '', fetchApi }))`, the theme, and a memory router at `route`. Page tests pass `<App />` to render the real route table.

- [x] **Step 1: Write the failing tests.**
  - `paths.test.ts`: `it('round-trips a CPE URI with reserved characters')`: `const uri = 'cpe:/a:foo\\/bar:baz*:1.0'`; `new URLSearchParams(paths.cpeCves(uri).split('?')[1]).get('cpe')` equals `uri`. `it('builds an OVAL path')`: `paths.oval({ family: 'debian', release: '12', tab: 'package', name: 'openssl' })` equals `/oval?family=debian&release=12&tab=package&name=openssl`.
  - `SdkCallCard.test.tsx`: renders `not called yet`. After a recorded call for the same key it shows `cveApi.getCve({ cveId: "CVE-2024-3400" })` and text matching `/GET \/v1\/cves\/CVE-2024-3400 → 200 · \d+ ms/`.
  - `ErrorAlert.test.tsx`: a problem 404 shows `404 Not Found` and the detail. A 400 with `errors[]` shows `body.cveIds[0]: expected pattern`. A 502 HTML response shows `The vulnfeed server could not be reached.`.
- [x] **Step 2: Run** `pnpm exec vitest run src/paths.test.ts src/components`. Expected: FAIL.
- [x] **Step 3: Implement** the Produces list.
- [x] **Step 4: Run** the same command. Expected: PASS.
- [x] **Step 5: Commit** `feat: SDK call card, error alert, paging and link components`.

---

### Task 5: App shell, routes, theme, status and version footer

**Files:**

- Create: `src/theme.ts`, `src/App.tsx`, `src/components/Layout.tsx`, `ServerStatus.tsx`, `VersionFooter.tsx`, `ColorModeToggle.tsx`, `src/features/sources/useSources.ts`, `src/examples.ts`, and one page component per route that renders only its `<h1>` (later tasks fill each in)
- Modify: `src/main.tsx`
- Test: `src/App.test.tsx`, `src/components/VersionFooter.test.tsx`

**Interfaces:**

- Consumes: Tasks 2 to 4.
- Produces:
  - Routes and headings: `/` "Sources", `/cves/:cveId?` "CVE lookup", `/cves/batch` "CVE batch", `/cves/browse` "Browse CVE IDs", `/cves/advisories/:feed?` "CVE advisories", `/cpes` "CPE", `/oval` "OVAL", `/msrc` "MSRC".
  - `useSources(): UseQueryResult<SourceList | null>`: `useSdkQuery` with label `MetaApi.listSources` and params `{}`, shared by `ServerStatus`, the Sources page and the OVAL pickers.
  - `examples`: `{ cveId: 'CVE-2024-3400', batch: ['CVE-2024-3400', 'CVE-2024-38063', 'CVE-2099-0001'], advisoryFeed: 'paloalto', cpeSearch: 'pan-os', cpeVendor: 'paloaltonetworks', cpeProduct: 'pan-os', oval: { family: 'debian', release: '12', package: 'openssl' }, msrcCveId: 'CVE-2024-38063', kbId: '5034441', tourCveId: 'CVE-2024-3400' }`. Task 12 verifies and replaces these against loaded data. _As built:_ the final values are in `src/examples.ts` (tour CVE `CVE-2023-38545`, CPE `cpe:/o:paloaltonetworks:pan-os`, WFN-escaped product `pan\-os`).
  - Layout: an `AppBar` titled "vulnfeed explorer" with `ServerStatus` (green dot when `useSources` succeeds, red with tooltip otherwise) and `ColorModeToggle`. A left nav (permanent `Drawer` at `md`+, temporary with a menu button below) with items Sources; CVE: Lookup, Batch, Browse, Advisories; CPE; OVAL; MSRC. Footer `VersionFooter`.
  - `VersionFooter`: `SDK ${SDK_VERSION} · server ${SERVER_TAG} · spec ${SPEC_SHA256.slice(0, 8)}… · openapi-generator ${GENERATOR_VERSION}`, with the full SHA in a `Tooltip`.
  - Theme: `createTheme({ colorSchemes: { light: true, dark: true } })`, following the system; the toggle uses `useColorScheme`.

- [x] **Step 1: Write the failing tests.**
  - `VersionFooter.test.tsx`: renders text containing `SDK ${SDK_VERSION}`, `server ${SERVER_TAG}`, `SPEC_SHA256.slice(0, 8)` and `GENERATOR_VERSION` (imported from `src/sdk/versions.ts`).
  - `App.test.tsx`: `it.each` over the eight routes. `renderWithProviders(undefined, { route })` shows the heading. Stub `fetchApi` answers `json({ items: [] })`.
- [x] **Step 2: Run** `pnpm exec vitest run src/App.test.tsx src/components/VersionFooter.test.tsx`. Expected: FAIL.
- [x] **Step 3: Implement** the shell per the Interfaces block.
- [x] **Step 4: Run** the tests. Expected: PASS. Then `pnpm typecheck && pnpm lint`. Expected: exit 0.
- [x] **Step 5: Commit** `feat: app shell with navigation, server status and contract version footer`.

---

### Task 6: Compose stack (client + server) and data load

**Files:**

- Create: `Dockerfile`, `.dockerignore`, `nginx/default.conf`, `nginx/vulnfeed-client.conf.template` (as built; planned as one `nginx.conf`), `compose.yaml`, `compose.vulnfeed.yaml`, `.env.example`, `vendor/` (as built)
- Modify: `package.json` (`sdk:pack` script and the `vendor/` dependency, as built)

**Interfaces:**

- Consumes: `pnpm build` output (`dist/`); `../vulnfeed/deploy/compose.yaml` and its `.env`.
- Produces: `docker compose up --build -d` (or `podman compose`) → app at `http://127.0.0.1:3000`, server at `http://127.0.0.1:18080`; `docker compose run --rm ingest …` loads data into `vulnfeed-client_pgdata`.

- [x] **Step 1: Write `compose.vulnfeed.yaml`** exactly as the spec shows: container names `vulnfeed-client-db`, `vulnfeed-client-serve`, `vulnfeed-client-ingest`; `ports: !override ["127.0.0.1:${VULNFEED_CLIENT_API_PORT:-18080}:8080"]` on `vulnfeed`.
- [x] **Step 2: Write `compose.yaml`.** `name: vulnfeed-client`. `include: - path: [../vulnfeed/deploy/compose.yaml, ./compose.vulnfeed.yaml]`. Service `client`:
  - `build: { context: . }`. _As built:_ planned with `additional_contexts: { sdk: ../vulnfeed-sdk/sdks/typescript-fetch }`, but Podman's classic builder can't take a second build context, so the SDK is vendored (`npm pack`, now `pnpm sdk:pack`) and this repo is the only context.
  - `image: localhost/vulnfeed-client:local`, `container_name: vulnfeed-client-web`
  - `ports: ["127.0.0.1:${VULNFEED_CLIENT_PORT:-3000}:8080"]`, `networks: [vulnfeed]`, `depends_on: [vulnfeed]`, `restart: unless-stopped`
  - hardening: `read_only: true`, `tmpfs: [/tmp]`, `cap_drop: [ALL]`, `security_opt: [no-new-privileges:true]`
- [x] **Step 3: Verify config.** Run `docker compose --profile ingest config | grep -E 'container_name|published|name: vulnfeed-client'`. Expected: the four `vulnfeed-client-*` container names, published `18080` and `3000` only (no `8080`), and volume `vulnfeed-client_pgdata`. Then run `VULNFEED_CLIENT_API_PORT=18181 docker compose config | grep published`. Expected: `18181`. If the override doesn't pick up the variable, document that it must be set in the shell, not in `.env`.
- [x] **Step 4: Write `Dockerfile`.**
  - Stage `build` (`node:24-alpine@sha256:<digest>`): `WORKDIR /src`; `corepack enable pnpm` (the version `packageManager` names); copy `package.json`, `pnpm-lock.yaml` and `vendor/`; `RUN pnpm install --frozen-lockfile`; `COPY . .`; `ENV VULNFEED_URL=http://vulnfeed:8080` (only shown in the "could not be reached" message); `RUN pnpm exec vite build`. _As built:_ planned as an SDK build from a second context followed by `npm ci`; see the `build:` note above.
  - Stage `web` (`nginxinc/nginx-unprivileged:stable-alpine@sha256:<digest>`): copy `nginx/vulnfeed-client.conf.template` to `/etc/nginx/templates/`, `nginx/default.conf` to `/etc/nginx/conf.d/default.conf` and `dist/` to `/usr/share/nginx/html`. Set `NGINX_ENTRYPOINT_LOCAL_RESOLVERS=1`, `NGINX_ENVSUBST_OUTPUT_DIR=/tmp` and `NGINX_ENVSUBST_FILTER=^NGINX_`, so the entrypoint renders the template into `/tmp` (the root is read-only) with the container's DNS servers and leaves nginx's own `$variables` alone.
  - Resolve both digests with `docker buildx imagetools inspect`.
  - `.dockerignore`: `node_modules`, `dist`, `.git`, `.env`, `.remember`, `.claude`, `.superpowers`, `.playwright-mcp`, `docs`, `*.log`.
- [x] **Step 5: Write the nginx config.** `listen 8080`. `location / { try_files $uri /index.html; }`. `location /v1/ { proxy_set_header Host localhost; … }`. _As built_ (`nginx/vulnfeed-client.conf.template`):
  - A `default_server` that returns 421, and the app's `server` block only for `server_name localhost 127.0.0.1 [::1]`. Rewriting every `Host` to `localhost` would otherwise let a DNS-rebinding page read the API through port 3000 (`1095701`).
  - `resolver ${NGINX_LOCAL_RESOLVERS} valid=10s ipv6=off;` and `set $vulnfeed http://vulnfeed:8080; proxy_pass $vulnfeed;`, so the name is resolved per request and a restarted server is found again instead of every call getting a 504 (`66759ba`).
  - `/assets/` cached as immutable; the app routes (`index.html`) `no-cache`.
- [x] **Step 6: Write `.env.example`** with commented `VULNFEED_CLIENT_PORT=3000` and `VULNFEED_CLIENT_API_PORT=18080`, plus a note that the database passwords live in `../vulnfeed/deploy/.env`.
- [x] **Step 7: Build and start.** Run `docker compose up --build -d`, then:
  - `curl -s 127.0.0.1:18080/healthz` → `{"status":"ok"}`
  - `curl -s 127.0.0.1:3000/v1/sources | head -c 200` → JSON starting `{"items":`
  - `curl -s 127.0.0.1:3000/cves/CVE-2024-3400 | grep -c '<div id="root">'` → `1`
  - `docker inspect vulnfeed-client-web --format '{{.HostConfig.ReadonlyRootfs}}'` → `true`
- [x] **Step 8: Start the data load** (long; it runs while Tasks 7 to 11 proceed). Run in order:
  - `docker compose run --rm ingest cve --feed paloalto`
  - `docker compose run --rm ingest cve --feed mitre`
  - `docker compose run --rm ingest oval --family debian --release 12`
  - `docker compose run --rm ingest oval --family alpine --release 3.24`
  - `docker compose run --rm ingest msrc`
  - `docker compose run --rm ingest cpe --feed nvd`

  Record the wall time and download size of the Debian 12 and CPE loads for the README. _As built:_ Debian 12 ~15 s, NVD CPE ~7 min, MITRE ~9 min (the README has the full list). Expected: each exits 0; `curl -s 127.0.0.1:18080/v1/sources` then shows `ok` for each loaded item. (`podman compose` works the same as `docker compose` throughout.)

- [x] **Step 9: Commit** `feat: compose stack building client and vulnfeed server`.

---

### Task 7: Sources page and CVE lookup

**Files:**

- Create: `src/features/cve/cveId.ts`, `summarizeCve.ts`, `CveSourceTabs.tsx`; fill in `src/features/sources/SourcesPage.tsx`, `src/features/cve/CveLookupPage.tsx`
- Test: `cveId.test.ts`, `summarizeCve.test.ts`, `SourcesPage.test.tsx`, `CveLookupPage.test.tsx`

**Interfaces:**

- Consumes: Tasks 2 to 5.
- Produces:
  - `normalizeCveId(input: string): string | null`: trim, upper-case, then match `^CVE-\d{4}-\d{4,}$`. Reused by Tasks 8, 10, 11.
  - `CVE_SOURCES = ['nvd', 'mitre', 'vulncheck', 'euvd', 'cisco', 'paloalto', 'fortinet', 'jvn'] as const`, with display names `NVD`, `MITRE`, `VulnCheck`, `EUVD`, `Cisco`, `Palo Alto`, `Fortinet`, `JVN`.
  - `interface CveSummary { description?: string; cvss?: { score: number; severity?: string; vector: string; source: string }; cwes: string[]; published?: Date }`
  - `summarizeCve(d: CveDetail): CveSummary`:
    - description: the first English (`lang` `en` or missing) NVD description, else the Palo Alto record's `title`
    - cvss: the first `cvss3` entry, trying `nvd`, `vulncheck`, `paloalto`, `fortinet`, `jvn` in that order
    - cwes: NVD CWE IDs
    - published: NVD `publishedDate`, else MITRE `datePublished`
- **Sources page:** `SdkCallCard` (`MetaApi.listSources`, `{}`) and a table grouped by `source`. Columns: feed/release, status chip, last success, last attempt, last error, upstream version. Chip colors: `ok` success, `stale` warning, `unavailable` error, `never-loaded` and `disabled` default (outlined).
- **CVE lookup page:**
  - A form whose input normalizes and navigates to `paths.cve(id)`. Invalid input shows helper text `Use the form CVE-2024-3400`. A `TryChip` uses `examples.cveId`.
  - The `:cveId` route param is normalized before the call. `useSdkQuery` with `CveApi.getCve` and `notFoundAsEmpty`; the empty message is `No loaded CVE feed has ${id}.`
  - Header: ID, description, CVSS chip, CWEs, published date.
  - `CveSourceTabs`: one tab per source with a non-empty array. Each record shows its title or description, dates and reference links where present, plus `RawJson`.
  - "Also" links: `paths.msrcVuln(id)`, and `paths.oval({ …release…, tab: 'cve', cve: id })`. _As built:_ one link per OVAL release with data loaded (falling back to `preferredOvalRelease`), because the tour CVE is fixed in Debian 12, not in the first release (`1cf450e`, `5bf241f`).

- [x] **Step 1: Write the failing tests.**
  - `cveId.test.ts`: `normalizeCveId(' cve-2024-3400 ')` → `'CVE-2024-3400'`; `'CVE-2024-123456'` → itself; `'CVE-24-1'` → `null`; `''` → `null`.
  - `summarizeCve.test.ts`:
    - NVD with `cvss3` `{ baseScore: 9.8, baseSeverity: 'CRITICAL', vectorString: 'CVSS:3.1/…' }` → `cvss.source === 'nvd'`
    - only Palo Alto with `cvss3` → `cvss.source === 'paloalto'`
    - every source array `null` → `{ cwes: [] }` with no `cvss` and no throw
  - `SourcesPage.test.tsx`: stub `{ items: [{ source: 'cve', feed: 'paloalto', status: 'ok', enabled: true }, { source: 'oval', feed: 'debian', release: '12', status: 'unavailable', enabled: true, lastError: 'download stalled' }] }`. Shows `paloalto`, `ok`, `unavailable` and `download stalled`.
  - `CveLookupPage.test.tsx`:
    - route `/cves/cve-2024-3400`: the request URL is `/v1/cves/CVE-2024-3400`; tab `NVD` and score `9.8` are shown
    - a 404 problem shows `No loaded CVE feed has CVE-2024-3400.`
    - typing `nope` and submitting shows `Use the form CVE-2024-3400` and makes no request
- [x] **Step 2: Run** `pnpm exec vitest run src/features/cve src/features/sources`. Expected: FAIL.
- [x] **Step 3: Implement** per the Interfaces block.
- [x] **Step 4: Run** the same command. Expected: PASS.
- [x] **Step 5: Commit** `feat: sources page and CVE lookup with per-feed tabs`.

---

### Task 8: CVE batch, browse and advisories

**Files:**

- Create: `src/features/cve/batch.ts`; fill in `CveBatchPage.tsx`, `CveBrowsePage.tsx`, `CveAdvisoriesPage.tsx`
- Test: `batch.test.ts`, `CveBatchPage.test.tsx`, `CveBrowsePage.test.tsx`, `CveAdvisoriesPage.test.tsx`. _As built:_ the three page tests share `CveListPages.test.tsx`.

**Interfaces:**

- Consumes: `normalizeCveId`, `summarizeCve` (Task 7); hooks and components.
- Produces:
  - `parseCveIdList(text: string): { ids: string[]; invalid: string[]; tooMany: boolean }`: split on whitespace and commas, normalize, de-duplicate keeping first order, collect invalid tokens as typed; `tooMany` when `ids.length > 50`.
  - **Batch:** a textarea seeded from `?ids=` and keyed on it, so a Try chip or Back/Forward refills it; invalid IDs in the URL are shown, not dropped (as built, `2ff0c69`). "Look up" is disabled when the list is empty, has invalid tokens, or is `tooMany`; helper text names the invalid tokens or says `At most 50 IDs.` Submitting navigates to `paths.cveBatch(ids)`. The call is `CveApi.getCvesBatch({ cveBatchRequest: { cveIds } })`. Results table: one row per requested ID with `CveLink` and the summary description if found, else `Not in the loaded feeds`.
  - **Browse:** an optional CPE filter (`?cpe=`, the form keyed on it) and `useSdkInfiniteQuery` with `CveApi.listCveIds({ cpe, limit: 50, cursor })`; a list of `CveLink`s plus `LoadMore`.
  - **Advisories:** a feed `Select` over `ADVISORY_FEEDS = ['euvd', 'fortinet', 'paloalto', 'cisco']` that navigates to `paths.cveAdvisories(feed)`; `CveApi.listCveAdvisories({ feed, limit: 25, cursor })`; a table of `advisoryId` → `CveLink`s, plus `LoadMore`.

- [x] **Step 1: Write the failing tests.**
  - `batch.test.ts`: `parseCveIdList('cve-2024-3400, CVE-2024-3400\nbad')` → `{ ids: ['CVE-2024-3400'], invalid: ['bad'], tooMany: false }`. 51 distinct valid IDs → `tooMany: true`.
  - `CveBatchPage.test.tsx`: route `/cves/batch?ids=CVE-2024-3400,CVE-2099-0001`, stub `{ cves: [cveDetail('CVE-2024-3400')] }`. The request body equals `{"cveIds":["CVE-2024-3400","CVE-2099-0001"]}`; `CVE-2099-0001` shows `Not in the loaded feeds`.
  - `CveBrowsePage.test.tsx`: two pages; clicking "Load more" sends `cursor=c1` and shows the third ID.
  - `CveAdvisoriesPage.test.tsx`: route `/cves/advisories/paloalto` requests `/v1/cves/advisories/paloalto?limit=25` and renders `PAN-SA-2024-0015` with `CVE-2024-3400` linked.
- [x] **Step 2: Run** `pnpm exec vitest run src/features/cve`. Expected: the new tests FAIL.
- [x] **Step 3: Implement.**
- [x] **Step 4: Run** the same command. Expected: PASS.
- [x] **Step 5: Commit** `feat: CVE batch, ID browsing and feed advisories`.

---

### Task 9: CPE screen

**Files:**

- Fill in: `src/features/cpe/CpePage.tsx`; create `CpeBrowse.tsx`, `CpeSearch.tsx`, `CpeCves.tsx`
- Test: `src/features/cpe/CpePage.test.tsx`

**Interfaces:**

- Consumes: hooks, components, `paths`, `summarizeCve`.
- Produces: tabs driven by `?tab=browse|search|cves`.
  - **Browse:** `CpeApi.listCpeVendorProducts({ limit: 50, cursor })` as a vendor/product table with `LoadMore`. _As built:_ the names come back WFN-escaped (`pan\-os`); they go back to `listCpes` unchanged and are shown through `unescapeWfn` (`src/features/cpe/wfn.ts`, `9890c2f`). Selecting a row navigates to `paths.cpeProduct`. With `vendor` and `product` set, `CpeApi.listCpes({ vendor, product, limit: 50, cursor })` lists each `formattedString`, with a "deprecated" chip and a `CpeLink` on `uri`.
  - **Search:** an input seeded from `?q=` and a `TryChip` for `examples.cpeSearch`. `CpeApi.searchCpes({ title: q, limit: 50 })` gives a table of score (2 decimals), title and `formattedString` with a `CpeLink` on `uri`.
  - **CVEs** (`?cpe=`): a note that matches come from the CVE feeds' CPE rows. `CveApi.listCvesByCpe({ cpe, limit: 25, cursor })` gives a list of `CveLink` + summary description, with `LoadMore`.

- [x] **Step 1: Write the failing tests** in `CpePage.test.tsx`:
  - `/cpes?tab=browse&vendor=paloaltonetworks&product=pan-os` requests `/v1/cpes/paloaltonetworks/pan-os?limit=50`; a `CpeLink` `href` decodes back to the entry's `uri`
  - `/cpes?tab=search&q=pan-os` requests `title=pan-os` and shows the score `0.93`
  - `/cpes?tab=cves&cpe=cpe%3A%2Fa%3Apaloaltonetworks%3Apan-os` requests `/v1/cves/by-cpe?cpe=cpe%3A%2Fa%3Apaloaltonetworks%3Apan-os&limit=25` and shows `CVE-2024-3400`
- [x] **Step 2: Run** `pnpm exec vitest run src/features/cpe`. Expected: FAIL.
- [x] **Step 3: Implement.**
- [x] **Step 4: Run** the same command. Expected: PASS.
- [x] **Step 5: Commit** `feat: CPE browse, search and CVEs by CPE`.

---

### Task 10: OVAL screen

**Files:**

- Create: `src/features/oval/ovalReleases.ts`, `OvalByPackage.tsx`, `OvalByCve.tsx`, `OvalAdvisories.tsx`; fill in `OvalPage.tsx`
- Test: `ovalReleases.test.ts`, `OvalPage.test.tsx`

**Interfaces:**

- Consumes: `useSources` (Task 5), `normalizeCveId` (Task 7), hooks, components.
- Produces:
  - `ovalReleases(list: SourceList | null): OvalRelease[]`: items with `source === 'oval'`, `enabled`, and both `feed` (the family) and `release`, sorted by family then release; `null` gives `[]`. _As built:_ `OvalRelease` also carries `loaded` (status `ok` or `stale`), and `preferredOvalRelease(releases)` picks the first loaded one, else the first (`1cf450e`).
  - `ARCH_FAMILIES = ['amazon', 'oracle', 'fedora']`.
  - Page: family and release `Select`s from `ovalReleases`. The URL (`family`, `release`, `tab`, `name`, `arch`, `cve`) wins; otherwise `preferredOvalRelease`. _As built:_ a URL naming a release the server lacks shows a warning listing the enabled ones, before any call (`2ff0c69`). Tabs:
    - **By package:** name input (`TryChip` `examples.oval.package`), plus an `arch` input only for `ARCH_FAMILIES`. `OvalApi.listOvalByPackage({ family, release, name, arch, limit: 25, cursor })` gives a definitions table: `definitionId`, `title`, the affected packages named `name` (`version`, or `not fixed yet` when `notFixedYet`), `advisory.severity`, `advisory.cves` as `CveLink`s. Plus `LoadMore`.
    - **By CVE:** a CVE input normalized with `normalizeCveId`. `OvalApi.listOvalByCve({ family, release, cveId, arch })` (not paged) uses the same table.
    - **Advisories:** `OvalApi.listOvalAdvisories({ family, release, limit: 25, cursor })` gives `advisoryId` → `CveLink`s, plus `LoadMore`.
    - Errors render through `ErrorAlert` below the pickers, so the pickers stay usable.

- [x] **Step 1: Write the failing tests.**
  - `ovalReleases.test.ts`: from a mix of cve/oval items (one oval item `enabled: false`) it returns the enabled oval pairs sorted; `ovalReleases({ items: null })` → `[]`.
  - `OvalPage.test.tsx`:
    - `/oval?family=debian&release=12&tab=package&name=openssl` requests `/v1/oval/debian/12/packages/openssl?limit=25` and shows the definition's CVE link
    - `/oval?family=debian&release=11&tab=advisories`, where the advisories stub returns `problem(404, { title: 'Not Found', detail: 'release 11 is not configured' })`, shows `404 Not Found` and the release picker still lists `12`
    - the `arch` input appears for `amazon` and not for `debian`
- [x] **Step 2: Run** `pnpm exec vitest run src/features/oval`. Expected: FAIL.
- [x] **Step 3: Implement.**
- [x] **Step 4: Run** the same command. Expected: PASS.
- [x] **Step 5: Commit** `feat: OVAL lookups by package, CVE and advisory`.

---

### Task 11: MSRC screen

**Files:**

- Create: `src/features/msrc/kb.ts`, `htmlToText.ts`, `MsrcVulnerabilityView.tsx`, `KbSupersedenceView.tsx`; fill in `MsrcPage.tsx`
- Test: `kb.test.ts`, `htmlToText.test.ts`, `MsrcPage.test.tsx`

**Interfaces:**

- Consumes: `normalizeCveId`, hooks, components, `paths.kb`.
- Produces:
  - `normalizeKbId(input: string): string | null`: trim, strip a leading `KB`/`kb` and spaces; digits only, else `null`.
  - `newestKb(ids: string[] | null): string | null`: the numerically highest.
  - `htmlToText(html: string): string`: `new DOMParser().parseFromString(html, 'text/html').body.textContent ?? ''`, trimmed.
  - Tabs from `?tab=vuln|kb`:
    - **Vulnerability:** CVE input (`TryChip` `examples.msrcCveId`). `MsrcApi.getMsrcVulnerability({ cveId })` with `notFoundAsEmpty` (empty message `Microsoft's data has no record of ${id}.`). Shows `title`, `htmlToText(description)`, `exploitStatus`, a link to `url`, a products table (name, severity, impact, KBs as `KbLink`s on `article`), and revisions. Plus `RawJson`.
    - **KB supersedence:** KB input (`TryChip` `examples.kbId`). `MsrcApi.getKbSupersedence({ kbId })` with `notFoundAsEmpty` (empty message `Nothing supersedes KB${id}: it has no supersedence entry, so it is current or not in the loaded data.`). Lists every `supersededBy.kbIds` entry as a `KbLink`, with the `newestKb` one marked "newest", and the note `The server returns every superseding KB, directly or through others.`

- [x] **Step 1: Write the failing tests.**
  - `kb.test.ts`: `normalizeKbId('KB5034441')` → `'5034441'`; `' kb 5034441 '` → `'5034441'`; `'abc'` → `null`. `newestKb(['5034441', '5040442', '503'])` → `'5040442'`; `newestKb(null)` → `null`.
  - `htmlToText.test.ts`: `htmlToText('<p>Remote <b>code</b> execution<script>alert(1)</script></p>')` contains `Remote code execution`. Rendered in `MsrcVulnerabilityView`, the container has no `script` element.
  - `MsrcPage.test.tsx`:
    - `/msrc?tab=kb&kb=KB5034441` requests `/v1/msrc/kbs/5034441/supersedence`; with `{ kbId: '5034441', supersededBy: { kbIds: ['5035845', '5040442'] } }` it marks `5040442` as newest
    - a 404 shows the "Nothing supersedes KB5034441" message
    - `/msrc?tab=vuln&cve=CVE-2024-38063` shows the product name and a `KbLink` for its KB
- [x] **Step 2: Run** `pnpm exec vitest run src/features/msrc`. Expected: FAIL.
- [x] **Step 3: Implement.**
- [x] **Step 4: Run** the same command. Expected: PASS.
- [x] **Step 5: Commit** `feat: MSRC vulnerability and KB supersedence`.

---

### Task 12: Verify examples against real data, README, screenshot

**Files:**

- Modify: `src/examples.ts`, `src/features/sources/SourcesPage.tsx` (tour chip)
- Create: `README.md`, `docs/screenshot.png`

**Interfaces:**

- Consumes: the running compose stack with the Task 6 data load finished.

- [x] **Step 1: Confirm the data.** `curl -s 127.0.0.1:18080/v1/sources | jq -r '.items[] | select(.enabled) | "\(.source) \(.feed // "") \(.release // "") \(.status)"'`. Expected: `ok` for cve paloalto, cve mitre, oval debian 12, oval alpine 3.24, msrc, cpe nvd.
- [x] **Step 2: Check each example** with `curl -s -o /dev/null -w '%{http_code}'` against `127.0.0.1:18080`:
  - `/v1/cves/CVE-2024-3400` → 200
  - `/v1/oval/debian/12/packages/openssl?limit=1` → 200 with non-empty `items`
  - `/v1/msrc/vulnerabilities/CVE-2024-38063` → 200
  - `/v1/msrc/kbs/5034441/supersedence` → 200
  - `/v1/cpes/search?title=pan-os&limit=1` → non-empty `matches`
  - `/v1/cpes/paloaltonetworks/pan-os?limit=1` → 200

  Replace any value in `src/examples.ts` that fails with one taken from a list endpoint's first page.

- [x] **Step 3: Pick the tour CVE.** It needs a 200 from `getCve`, a non-empty `listOvalByCve` for debian 12, and a 200 from `getMsrcVulnerability`. Try `CVE-2023-38545` (curl) first. Otherwise loop over the CVE IDs from the first pages of `/v1/oval/debian/12/advisories` and stop at the first that also returns 200 from `/v1/msrc/vulnerabilities/{id}`. Set `examples.tourCveId`. Add a "Start the tour" `TryChip` to the Sources page linking `paths.cve(examples.tourCveId)`.
- [x] **Step 4: Manual walkthrough** at `http://127.0.0.1:3000`, ticking off each SDK operation in the call card:
  - `listSources`
  - CVE: `getCve`, `getCvesBatch`, `listCveIds`, `listCveAdvisories`
  - CPE: `listCpeVendorProducts`, `listCpes`, `searchCpes`, `listCvesByCpe`
  - OVAL: `listOvalByPackage`, `listOvalByCve`, `listOvalAdvisories`
  - MSRC: `getMsrcVulnerability`, `getKbSupersedence`

  Then do the tour from the tour CVE, and `docker compose stop vulnfeed` to see the "could not be reached" alert and the red status dot; then `docker compose start vulnfeed`. Expected: all 14 operations seen, no console errors.

- [x] **Step 5: Screenshot** the CVE lookup page for the tour CVE (Playwright MCP, 1440×900) to `docs/screenshot.png`.
- [x] **Step 6: Write `README.md`.**
  - What it is: a vulnfeed-sdk showcase, with the screenshot
  - Prerequisites: sibling checkouts `vulnfeed`, `vulnfeed-sdk`, `vulnfeed-client`; Podman or Docker with Compose v2.20+; `../vulnfeed/deploy/.env` with the three passwords (link vulnfeed's README)
  - Run: `podman compose up --build -d`, then open `http://127.0.0.1:3000`; the ports and how to change them; the `vulnfeed-client` project and its separate data volume; `down` vs `down -v`
  - Load data: the six ingest commands with the sizes and times measured in Task 6, and `ingest all` as optional (~3 GB, ~20 min)
  - Dev mode: `pnpm install`, `VULNFEED_URL=http://127.0.0.1:18080 pnpm dev`; `pnpm sdk:pack` to refresh the vendored SDK
  - A table mapping each SDK operation to the screen that calls it
  - How errors, paging and versions are shown
  - Scripts: `test`, `lint`, `typecheck`
- [x] **Step 7: Final checks.** `pnpm typecheck && pnpm lint && pnpm test && pnpm exec prettier --check . && pnpm build`, then `docker compose up --build -d`. Expected: every step exits 0, and the app answers at `127.0.0.1:3000`.
- [x] **Step 8: Commit** `docs: README, verified examples and screenshot`.
