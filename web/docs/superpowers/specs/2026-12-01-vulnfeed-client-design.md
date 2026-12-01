# vulnfeed-client: design

Date: 2026-12-01
Status: approved 2026-12-01; built and updated the same day to match the code. [Changes since approval](#changes-since-approval) lists what moved and why.

## Intent

A portfolio piece that shows off `vulnfeed-sdk`. A reviewer runs a small React app on their machine against a local vulnfeed server and sees every part of the API working through the generated TypeScript SDK: every SDK operation, the cursor paging, the typed error helper, and the contract version constants.

The SDK is the star. A plain vulnerability browser would hide it, so every screen says which SDK method it called and what came back.

## Goals

- Exercise all 14 operations the TypeScript (fetch) SDK exposes (the server's `health` and `ready` probes are not in the SDK and are out of scope):
  - Meta: `listSources`
  - CVE: `getCve`, `getCvesBatch`, `listCveIds`, `listCvesByCpe`, `listCveAdvisories`
  - CPE: `listCpeVendorProducts`, `listCpes`, `searchCpes`
  - OVAL: `listOvalByPackage`, `listOvalByCve`, `listOvalAdvisories`
  - MSRC: `getMsrcVulnerability`, `getKbSupersedence`
- Show the SDK's cross-cutting features: cursor paging (`nextCursor`), errors through `toProblem()`, and `SERVER_TAG` / `SPEC_SHA256` / `SDK_VERSION` / `GENERATOR_VERSION`.
- Read as clean, idiomatic React + TypeScript to someone reviewing the code.
- Be runnable from a clone in a few commands, with a README that says which ingests to run so every screen has data.

## Non-goals

- Hosting. It runs locally only (via compose or dev mode); the portfolio gets screenshots or a GIF. No static build with recorded data, no public server.
- Authentication, user accounts, saved state.
- Changing the vulnfeed server or the SDK (no CORS added to the server, no edits to generated code).
- The `health` and `ready` probes.

## Anti-goals (would make this a failure even if it works)

- Calling the API with hand-written `fetch` instead of the SDK anywhere. Every request goes through an SDK `*Api` class.
- Screens that only show "no data" on a fresh setup with no hint of what to load. Each screen offers a one-click example that works with the README's ingest set.
- Leaking raw stack traces or `[object Object]` for errors; failures render the problem document.

## Constraints (from the existing projects)

- **SDK source.** `@d-bryan/vulnfeed-sdk-fetch` 0.1.0 is not on a registry, and its `dist/` is not committed. The client vendors it: `pnpm sdk:pack` builds and packs `../vulnfeed-sdk/sdks/typescript-fetch` into `vendor/d-bryan-vulnfeed-sdk-fetch-0.1.0.tgz`, `package.json` depends on `file:vendor/…tgz`, and the tarball is committed. A fresh clone and the container build need nothing outside this repo; `../vulnfeed-sdk` is needed only to refresh it. The package has CJS `main` and ESM `module` entries; the error and version helpers are imported from the ESM build, `@d-bryan/vulnfeed-sdk-fetch/dist/esm/problem.js` and `.../dist/esm/specVersion.js`.
- **No CORS on the server.** The browser cannot call vulnfeed from another origin. Whatever serves the app also proxies `/v1` to the server (nginx in the compose stack, Vite in dev mode), and the SDK is configured with `basePath: ''` so requests are same-origin.
- **Host check.** vulnfeed answers 421 to a `Host` that is not `localhost`, an IP, or an allowed name, which stops DNS-rebinding pages from reading the API. nginx sends `Host: localhost` upstream, so it must keep that guarantee itself: it serves only the loopback names it is published on (`localhost`, `127.0.0.1`, `[::1]`) and answers 421 to any other `Host`. Vite's proxy uses `changeOrigin: true`, so `Host` becomes the target's `127.0.0.1:<port>`. Both pass.
- **Port.** vulnfeed publishes on `127.0.0.1:8080` by default, which is taken on the author's machine by another stack. This repo's compose stack publishes the server on `127.0.0.1:18080` instead (see Running it), and dev mode's `VULNFEED_URL` defaults to that.
- **Data is whatever was ingested.** The README lists an ingest set that lights up every screen _and_ lets the cross-screen tour work end to end (decided with the author: a longer one-time setup is worth a tour with no dead ends):
  - `cve --feed paloalto` (~2 MB): vendor-advisory CVEs with CPE rows, and the `paloalto` advisories feed.
  - `cve --feed mitre` (~210 MB, cvelistV5): so nearly any CVE ID reached from OVAL or MSRC resolves in `getCve`. Without it, `getCve` answers 404 for CVEs no loaded feed has.
  - `oval --family debian --release 12`: Debian names advisories (DSA-…), so the OVAL Advisories tab has data; alpine answers an empty page by contract. Debian 12 is vulnfeed's own README example. Loads in about 15 s.
  - `oval --family alpine --release 3.24`: kept as the small second family the quick start already uses.
  - `msrc` (~11 MB).
  - `cpe --feed nvd` (the NVD CPE dictionary, ~7 min; feeds the CPE tab only).

  The full `ingest all` (~3 GB, ~20 min) is not required; the README mentions it as optional. Cross-links can still land on genuinely empty results (e.g. a Palo Alto CVE has no Debian package); those show an empty state saying the loaded data has nothing for it, not an error. Note: `listCvesByCpe` matches against the CVE feeds' own CPE rows, not the CPE dictionary, so the CPE ingest only feeds the CPE Browse/Search tab.

- **Contract limits** (from `api/openapi-3.0.yaml`): CPE lists and search, CVE ID list: page size up to 50. CVE by CPE, advisories, OVAL package and advisory lists: up to 25. Batch: 1 to 50 IDs matching `^CVE-\d{4}-\d{4,}$`. Advisory feeds: `euvd`, `fortinet`, `paloalto`, `cisco`. OVAL families: `debian`, `ubuntu`, `alpine`, `redhat`, `oracle`, `amazon`, `fedora`, `suse-enterprise-server`, `opensuse-leap`. `arch` applies only to amazon, oracle, fedora.
- **Toolchain.** Node 24 in the container (matches the SDK's `mise.toml`). pnpm 12, pinned in this repo's `mise.toml` and `package.json`'s `packageManager`.

## Approaches

Decided with the author: React, TypeScript, Material UI, Vite, the SDK used from a local build (first a `file:../` link, now a vendored tarball), and the Vite proxy for CORS. The open choice was how screens load data:

- **A. TanStack Query + React Router (chosen).** SDK calls live in query hooks; loading, error and caching come built in; `useInfiniteQuery` maps directly onto vulnfeed's cursor paging. Each area has its own URL, so screenshots and links land on a specific view. Two well-known dependencies.
- **B. Plain hooks.** No extra libraries, but loading, error and paging state hand-written across 14 operations: more code and more room for inconsistency in a code-review showcase.
- **Next.js (ruled out).** Server-side calls would sidestep CORS but hide the SDK on the server, which defeats the point, and SSR is more than a local demo needs.

For the compose file (requested by the author: one `compose.yaml` that builds client and server), Claude's call is to `include:` vulnfeed's `deploy/compose.yaml` and add a `client` service. Copying vulnfeed's services into the client repo was rejected: it duplicates the database roles, init scripts and hardening, and drifts the moment the server repo changes them. Pulling the published `ghcr.io` images instead of building was rejected: the author asked for a build, and those images are private.

Also decided: plain MUI tables with a "Load more" button, not MUI X DataGrid, whose numbered pages fit cursor paging poorly.

Where it runs, also decided: local only (option 1). A hosted build with recorded responses and a public server were considered and dropped.

## Design

### Stack

Vite, React, TypeScript (strict), MUI (`@mui/material`, `@mui/icons-material`), React Router, TanStack Query. The app lives at the root of `vulnfeed-client/`.

### SDK wiring

- One shared `Configuration` with `basePath: ''` and a post-request **middleware** (the SDK's `Configuration.middleware` supports `pre`/`post` hooks) that records each call: SDK method, HTTP method, URL, status, duration. Records go into a small in-memory store the UI reads.
- One instance per API class (`MetaApi`, `CveApi`, `CpeApi`, `OvalApi`, `MsrcApi`), exported from one module.
- Query hooks per operation wrap the SDK calls. Paged operations use `useInfiniteQuery` with `getNextPageParam: page => page.nextCursor ?? undefined`.
- The middleware cannot see which SDK method made a request, so each query hook passes its own label (e.g. `CveApi.getCve`) into the call record. (Builder's call.)
- One error component: given a thrown error, it calls `toProblem()` and renders an MUI `Alert` with status, `title`, `detail`, `type`, `instance` and any `errors[]` details (vulnfeed's `ErrorModel` has no trace ID). Behind a proxy a stopped server comes back as a 5xx with no problem document rather than a network error (an empty 500 from Vite, an HTML 502 from nginx), so any 5xx with no problem document, or a thrown non-response error, is shown as "server could not be reached" with the configured `VULNFEED_URL`. A proxy `error` handler may make this cleaner. (Builder's call.)

### Showing the SDK

- Every screen has an **SDK call** card above its results: the call as code (for example `cveApi.getCve({ cveId: "CVE-2024-3400" })`) and, from the middleware, `GET /v1/cves/CVE-2024-3400 → 200 · 41 ms`.
- Every result has a **Raw JSON** toggle that shows the typed model the SDK returned.
- A footer shows `SDK_VERSION`, `SERVER_TAG`, `SPEC_SHA256` (shortened, full on hover) and `GENERATOR_VERSION`.
- The app bar shows a server status dot from `listSources` (green when reachable).

### Layout

```
┌ vulnfeed explorer ──────────────────────────────── [● server] [☾] ┐
│ Sources     │  CVE lookup                                          │
│ CVE         │  [ CVE-2024-3400          ] [Look up]   Try: CVE-2024-3400
│   Lookup    │  ┌ SDK call ───────────────────────────────────────┐ │
│   Batch     │  │ cveApi.getCve({ cveId: "CVE-2024-3400" })        │ │
│   Browse    │  │ GET /v1/cves/CVE-2024-3400 → 200 · 41 ms         │ │
│   Advisories│  └──────────────────────────────────────────────────┘ │
│ CPE         │  [NVD] [MITRE] [Palo Alto] …   one tab per source    │
│ OVAL        │  summary · CVSS · CWE · references   [Raw JSON]       │
│ MSRC        │  Also: OVAL for this CVE → · MSRC for this CVE →      │
├─────────────┴──────────────────────────────────────────────────────┤
│ SDK 0.1.0 · server v0.1.0 · spec 21d03a1a… · openapi-generator 7.25.0│
└────────────────────────────────────────────────────────────────────┘
```

A permanent left drawer on desktop, temporary on narrow screens. Light/dark follows the system with a toggle.

### Screens and routes

| Route                     | Screen                                                                                                                                                                                                                                                                                              | SDK operations                                                     |
| ------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| `/`                       | **Sources**: table of every configured item, grouped by source, status chip (`ok`, `stale`, `unavailable`, `never-loaded`, `disabled`), last success, last error, upstream version                                                                                                                  | `listSources`                                                      |
| `/cves/:cveId?`           | **CVE lookup**: header with ID and the best available summary, then one tab per source record present (`nvd`, `mitre`, `vulncheck`, `euvd`, `cisco`, `paloalto`, `fortinet`, `jvn`); links to OVAL-by-CVE in every loaded release, and to MSRC, for the same ID                                     | `getCve`                                                           |
| `/cves/batch`             | **Batch**: textarea of up to 50 IDs, client-side pattern check, results table marking which IDs were found and which were left out                                                                                                                                                                  | `getCvesBatch`                                                     |
| `/cves/browse`            | **Browse IDs**: paged list of CVE IDs, optional CPE filter, each ID links to lookup                                                                                                                                                                                                                 | `listCveIds`                                                       |
| `/cves/advisories/:feed?` | **Advisories**: feed select (euvd, fortinet, paloalto, cisco), paged advisory → CVE IDs table                                                                                                                                                                                                       | `listCveAdvisories`                                                |
| `/cpes`                   | **CPE**: two tabs. _Browse_: paged vendor/product pairs → a pair's CPEs → a CPE's CVEs. _Search_: title search with scored matches; each CPE links to its CVEs                                                                                                                                      | `listCpeVendorProducts`, `listCpes`, `searchCpes`, `listCvesByCpe` |
| `/oval`                   | **OVAL**: family and release pickers filled from `listSources` (OVAL items that are enabled; defaulting to one with data loaded, and warning when the URL names one the server lacks), then three tabs: _By package_ (name, optional arch for amazon/oracle/fedora), _By CVE_, _Advisories_ (paged) | `listOvalByPackage`, `listOvalByCve`, `listOvalAdvisories`         |
| `/msrc`                   | **MSRC**: two tabs. _Vulnerability_ by CVE (title, products, KBs, revisions). _KB supersedence_: the full set of KBs that supersede a KB (the server returns the whole transitive set, not a chain), the highest KB number highlighted as newest, each clickable                                    | `getMsrcVulnerability`, `getKbSupersedence`                        |

Inputs live in the URL (path or query string), so every view is linkable and the back button works. Each form is keyed on the URL value, so a Try chip or Back/Forward refills it. CVE IDs, CPEs, KBs and advisories link across screens wherever they appear, so the demo can be walked as a tour (CPE → its CVEs → CVE detail → OVAL fix → MSRC KB).

Each input screen has a "Try" chip with a known-good example for the README's ingest set (e.g. `CVE-2024-3400`, debian 12 `openssl`, a KB from the msrc data). The examples were checked against the loaded data (`src/examples.ts`); the tour starts at `CVE-2023-38545` (curl's SOCKS5 overflow), which has CVE, Debian 12 OVAL and MSRC data.

A 404 for "nothing found" (for example a KB nothing supersedes, which the SDK example treats as "current") is shown as an empty state, not an error, wherever the contract means it that way.

### Running it

Two ways, both documented in the README.

**Compose (the main way; requested by the author).** A `compose.yaml` at the client repo root builds and starts the client and the server together: `docker compose up --build -d` (or `podman compose`), then open `http://127.0.0.1:3000`.

- It **includes** vulnfeed's own `../vulnfeed/deploy/compose.yaml` (Compose `include:`; the author's provider is Docker Compose v5) and adds one `client` service. The server, PostgreSQL and the `ingest` service (profile `ingest`) come from vulnfeed, so their roles, init scripts, hardening and image builds never drift from the server repo. Paths in the included file resolve relative to it, and its variables (the three passwords) come from `../vulnfeed/deploy/.env`.
- **Its own stack, no conflicts (decided with the author).** The project is named `vulnfeed-client`, so it gets its own network and its own `vulnfeed-client_pgdata` volume, and can run alongside vulnfeed's own `vulnfeed-local` stack. Renaming alone isn't enough, because vulnfeed's file hard-codes container names and the 8080 port, so the include lists a second file, `compose.vulnfeed.yaml`, that Compose merges over it:

  ```yaml
  # compose.yaml
  name: vulnfeed-client
  include:
    - path:
        - ../vulnfeed/deploy/compose.yaml
        - ./compose.vulnfeed.yaml
  services:
    client: { ... }

  # compose.vulnfeed.yaml
  services:
    postgres: { container_name: vulnfeed-client-db }
    vulnfeed:
      container_name: vulnfeed-client-serve
      ports: !override
        - '127.0.0.1:${VULNFEED_CLIENT_API_PORT:-18080}:8080'
    ingest: { container_name: vulnfeed-client-ingest }
  ```

  Verified with `docker compose --profile ingest config` on the author's machine: the containers are renamed, the only published server port is `127.0.0.1:18080`, and the volume is `vulnfeed-client_pgdata`. In-network hostnames (`vulnfeed-db`, `vulnfeed-serve`) stay as vulnfeed sets them; they're scoped to each stack's own network, so they don't clash. Consequences: the data set is ingested separately into this stack; both stacks tag their server images `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`, which is harmless since they're built from the same source.

- The ingest set is loaded through the same file: `docker compose run --rm ingest cve --feed mitre`, and so on.
- **`client` service:** built from a multi-stage `Dockerfile` with this repo as the only build context. Stage 1 (Node 24) enables the pinned pnpm through corepack, runs `pnpm install --frozen-lockfile` (the SDK comes from the vendored tarball) and `vite build`. Stage 2 is an unprivileged nginx serving `dist/` with an SPA fallback to `index.html` and proxying `/v1/` to `http://vulnfeed:8080` (the service name) with `Host: localhost` (to pass vulnfeed's Host check), for loopback `Host`s only (see Host check). It joins the included `vulnfeed` network and depends on the `vulnfeed` service.
- **Proxy survives a server restart.** nginx resolves `vulnfeed` per request (`resolver` with the container's DNS, `valid=10s`, and `proxy_pass` through a variable), so a restarted server with a new address is found again instead of every call getting a 504. The config is a template (`nginx/vulnfeed-client.conf.template`) that the image's entrypoint renders into `/tmp` at start, substituting only `NGINX_*` variables.
- The client is published on `127.0.0.1:${VULNFEED_CLIENT_PORT:-3000}`, loopback only like the server.
- Hardening matches vulnfeed's services where nginx allows it: `cap_drop: ALL`, `no-new-privileges`, read-only root with a `tmpfs` on `/tmp` for nginx's temp paths and the rendered config. Base images pinned by digest, as vulnfeed does (`node:24-alpine`, `nginxinc/nginx-unprivileged:stable-alpine`).
- Behind nginx a stopped server comes back as a 502 with nginx's HTML body, not a problem document; the error component treats any 5xx without a problem document as "server could not be reached".

**Dev mode (for working on the UI).** With the server up (via compose or vulnfeed's own), `pnpm dev` starts Vite with the `/v1` proxy to `VULNFEED_URL` (default `http://127.0.0.1:18080`, this stack's published server port). `pnpm build && pnpm preview` serves the built app with the same proxy.

README: prerequisites (sibling checkouts: `vulnfeed`, and `vulnfeed-sdk` only to refresh `vendor/`; Podman or Docker with Compose v2.20+ for `include`), the `.env` note, `compose up`, the ingest set, dev mode, and a screenshot.

### Quality

- `tsc -b`, oxlint (the linter the Vite `react-ts` template now ships, kept instead of ESLint), Prettier (`pnpm exec prettier --check .`).
- Vitest + React Testing Library for the pieces with logic: the paging hook, the error component (problem document, non-problem body, network failure), the call-recording middleware, and batch ID validation. SDK calls in tests use a stub `fetchApi` on the `Configuration`, so the SDK code path still runs. Every screen is also tested through the real route table (`renderWithProviders`): the request it sends, empty and error states, and Try chips refilling forms.
- No end-to-end suite; a manual walkthrough against the real server before taking screenshots.

## Left to the builder

- Folder layout inside `src/`, component breakdown, and naming.
- Exact MUI theme (palette, typography); keep it restrained.
- Which fields each source tab shows beyond the obvious ones; Raw JSON covers the rest.
- Exact example values for the "Try" chips, and the CPE ingest choice, after loading data. (Done: `src/examples.ts`, `cpe --feed nvd`.)
- Whether the SDK needs `optimizeDeps` / `server.fs.allow` tweaks in Vite for the symlinked `file:` dependency. (Moot: the SDK is a vendored tarball; Vite needed nothing beyond inlining it for Vitest.)

## Changes since approval

What the build changed, in commit order. The sections above already describe the result.

| Change                                                                                                                                       | Why                                                                                                                                       | Commit               |
| -------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------- | -------------------- |
| oxlint and TypeScript 7 instead of ESLint and an older TypeScript                                                                            | That is what the current Vite `react-ts` template ships; nothing needed ESLint                                                            | `2a88021`            |
| Retries live in the app's `QueryClient` (`retryUnlessClientError`: 5xx and network failures twice, never a 4xx) rather than per hook         | One policy for every query                                                                                                                | `589ec4f`, `86bc1b6` |
| SDK vendored as a packed tarball in `vendor/`, not a `file:../vulnfeed-sdk` link built through a Compose `additional_contexts` entry         | Podman's classic builder can't take a second build context; vendoring makes this repo the whole build context                             | `e31a4ac`            |
| nginx answers only loopback `Host`s and returns 421 to the rest                                                                              | Rewriting every `Host` to `localhost` let a DNS-rebinding page read the API through port 3000, bypassing vulnfeed's own check             | `1095701`            |
| OVAL pickers and links default to a release with data loaded; CVE lookup links to every loaded release                                       | An enabled but never-ingested release (alpine 3.23) sorted first and opened on empty data; the tour CVE is fixed in Debian 12, not Alpine | `1cf450e`, `5bf241f` |
| nginx config became a template rendered at start, resolving `vulnfeed` per request                                                           | After a server restart nginx kept the old address and every `/v1` call got a 504                                                          | `66759ba`            |
| CPE vendor/product names go back to the SDK WFN-escaped (`pan\-os`) and are unescaped only for display                                       | The dictionary stores them escaped; unescaping before the call finds nothing                                                              | `9890c2f`            |
| Forms keyed on the URL; a stale `/oval` release warns and lists the enabled ones; Raw JSON on every paged result, CPE search and OVAL-by-CVE | Final review: Try chips and Back/Forward didn't refill forms, and some results lacked Raw JSON                                            | `2ff0c69`            |
| pnpm 12 instead of npm                                                                                                                       | Author's choice; pinned in `mise.toml` and `packageManager`, used by the Dockerfile through corepack                                      | `d270ae4`            |
