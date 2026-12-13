---
name: new-sdk-screen
description: Recipe for adding or extending a screen (or tab) that calls a vulnfeed SDK operation — hook, components, URL state, paths/examples, nav, and tests. Use when adding a page, tab or lookup to this app, or wiring a new SDK operation into the UI.
---

Monorepo: this skill came from the client repository (MR-ROOT-050). Its paths are relative to `web/`, and its commands run there.

Model screen: `src/features/cve/CveBrowsePage.tsx` (paged) and `src/features/cve/CveLookupPage.tsx` (single result). Copy their shape; don't invent a new one.

## 1. URL first

- Add a builder to `src/paths.ts` (use `withQuery`; empty values are dropped). Every link and Try chip to the screen goes through it.
- Add a known-good value to `src/examples.ts`. It must exist in the README's data set (Palo Alto, MITRE, Debian 12, Alpine 3.24, MSRC, NVD CPE) — check it against the running stack.
- Route in `src/App.tsx`; nav item in `src/components/Layout.tsx` (`NavItem` groups) if it's a new top-level screen.

## 2. Form

- Read inputs with `useSearchParams` / `useParams`. Submitting `navigate(paths.x(...))`s; it never sets query state directly.
- Render the form as its own component keyed on the URL value (`<XForm key={value ?? ''} initial={value ?? ''} />`) so Try chips and Back/Forward refill it.
- Normalise before navigating: CVE IDs with `normalizeCveId` (`src/features/cve/cveId.ts`), KB IDs with `normalizeKbId` (`src/features/msrc/kb.ts`); both return `null` for invalid input. Validate and disable submit for bad input rather than calling the API with it.
- Put a `<TryChip label={...} to={paths.x(examples.y)} />` next to the form.

## 3. The call

```tsx
const { cveApi } = useApis(); // src/sdk/client.ts
const params = { cpe, limit: 50 }; // shown in the call card AND the query key
const paged = useSdkInfiniteQuery({
  api: cveApi,
  label: 'CveApi.listCveIds', // `Class.method`, exactly
  params,
  run: (api, cursor) => api.listCveIds({ ...params, cursor }),
});
// single result:
const q = useSdkQuery({ api, label, params, run: (api) => api.getX(params) }, { enabled: !!id });
```

- Always call through the `api` passed to `run` — it carries the call-recording middleware that feeds `SdkCallCard`. Never `fetch`.
- Page size: 50 for CPE lists/search and CVE IDs, 25 otherwise.
- `notFoundAsEmpty: true` only where a 404 means "not in the loaded feeds" (today: `getCve`, `getMsrcVulnerability`, `getKbSupersedence`). Otherwise 404s are errors.
- Treat `T[] | null` as empty (`?? []`).

## 4. Render

```tsx
<Page title="..." subtitle="...">
  <XForm ... />
  <SdkCallCard label="CveApi.listCveIds" params={params} />
  <PagedResults paged={paged} empty="...">{(items) => ...}</PagedResults>
  {/* or */}
  <QueryState query={q} empty="...">{(data) => <>...<RawJson value={data} /></>}</QueryState>
</Page>
```

- `PagedResults` adds Load more and Raw JSON itself; with `QueryState` you must render `<RawJson value={data} />` yourself. Every result offers Raw JSON.
- Link entities with `src/components/EntityLinks.tsx` (`CveLink`, `KbLink`, `CpeLink` with the 2.2 `uri`). OVAL links go through `paths.oval` with a release that has data loaded (`preferredOvalRelease` in `src/features/oval/ovalReleases.ts`). WFN-escaped CPE names go to the SDK unchanged; `unescapeWfn` is for display only.
- Untrusted HTML (MSRC) → `htmlToText`, never `dangerouslySetInnerHTML`.

## 5. Tests (write first, colocated `*.test.tsx`)

```tsx
const fetchApi = vi.fn<typeof fetch>(async (url) =>
  String(url).startsWith('/v1/cves') ? json(page(['CVE-2024-3400'])) : json({ items: [] }),
);
renderWithProviders(<App />, { route: paths.cveBrowse('cpe:/o:...'), fetchApi });
expect(await screen.findByRole('link', { name: 'CVE-2024-3400' })).toBeInTheDocument();
expect(requestedUrls(fetchApi)).toContain('/v1/cves/ids?cpe=...&limit=50');
```

Helpers: `src/test/render.tsx` (`renderWithProviders`, `requestedUrls`), `src/test/fixtures.ts` (`json`, `problem`, `page`, `cveDetail`). Cover: the request sent (URL/method/body), empty state, a problem-document error, the Try chip refilling the form, and invalid input not calling the API.

Then run `/verify-change`, and update the README's "What it shows" section and examples if the screen is user-visible.
