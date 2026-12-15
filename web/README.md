# vulnfeed-client

[![ci](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml?query=branch%3Amaster)
[![release](https://img.shields.io/github/v/release/d-bryan/vulnfeed?filter=web%2F*&sort=semver)](https://github.com/d-bryan/vulnfeed/releases?q=web%2F)
[![license](https://img.shields.io/github/license/d-bryan/vulnfeed)](LICENSE)

A React demo for [vulnfeed](../server), a service that serves CVE, CPE, OVAL and Microsoft (MSRC) vulnerability data through one REST API. The demo shows that API used through its generated TypeScript SDK, [vulnfeed-sdk](../sdk). Every screen calls the server through `@d-bryan/vulnfeed-sdk-fetch` and shows which SDK method it called and what came back.

The docs site, <https://d-bryan.github.io/vulnfeed/>, covers how the vulnfeed components fit together: the server ([`server/`](../server)), the SDKs ([`sdk/`](../sdk)), this client, the Helm charts and stack ([`deploy/`](../deploy)) and the site itself ([`docs/`](../docs)).

A working reference for consuming vulnfeed through the generated SDK: every operation, paging and error path, visible on screen.

![The CVE lookup screen for CVE-2023-38545](docs/screenshot.png)

React 19, TypeScript, Material UI, TanStack Query and React Router, built with Vite.

## What it shows

All 14 operations the SDK exposes, each on a screen of its own:

| SDK call                       | Screen                                                                                                                    |
| ------------------------------ | ------------------------------------------------------------------------------------------------------------------------- |
| `metaApi.listSources`          | **Sources** (`/`), and the server status dot in the app bar                                                               |
| `cveApi.getCve`                | **CVE → Lookup** (`/cves/CVE-2023-38545`): one tab per feed                                                               |
| `cveApi.getCvesBatch`          | **CVE → Batch** (`/cves/batch`): up to 50 IDs in one POST                                                                 |
| `cveApi.listCveIds`            | **CVE → Browse** (`/cves/browse`), optionally filtered by CPE                                                             |
| `cveApi.listCveAdvisories`     | **CVE → Advisories** (`/cves/advisories/paloalto`)                                                                        |
| `cpeApi.listCpeVendorProducts` | **CPE → Browse** (`/cpes`)                                                                                                |
| `cpeApi.listCpes`              | **CPE → Browse**, after picking a vendor/product pair (names come back WFN-escaped, `pan\-os`, and are passed back as is) |
| `cpeApi.searchCpes`            | **CPE → Search** (`/cpes?tab=search&q=Palo+Alto+Networks+PAN-OS`)                                                         |
| `cveApi.listCvesByCpe`         | **CPE → CVEs by CPE** (`/cpes?tab=cves&cpe=…`)                                                                            |
| `ovalApi.listOvalByPackage`    | **OVAL → By package** (`/oval?family=debian&release=12&name=openssl`)                                                     |
| `ovalApi.listOvalByCve`        | **OVAL → By CVE**                                                                                                         |
| `ovalApi.listOvalAdvisories`   | **OVAL → Advisories**                                                                                                     |
| `msrcApi.getMsrcVulnerability` | **MSRC → Vulnerability** (`/msrc?tab=vuln&cve=CVE-2024-38063`)                                                            |
| `msrcApi.getKbSupersedence`    | **MSRC → KB supersedence** (`/msrc?tab=kb&kb=5034441`)                                                                    |

How the SDK's other features show up:

- **The SDK call card.** Every screen shows its call as code, for example `cveApi.getCve({ cveId: "CVE-2023-38545" })`, followed by the request it made: `GET /v1/cves/CVE-2023-38545 → 200 · 41 ms`. An SDK middleware attached to each call through `api.withMiddleware(...)` records the request ([`src/sdk/callLog.ts`](src/sdk/callLog.ts)).
- **Cursor paging.** List screens load 25 or 50 items at a time. **Load more** passes the server's `nextCursor` back to the SDK until no cursor comes back. This is TanStack Query's `useInfiniteQuery` ([`src/query/useSdkInfiniteQuery.ts`](src/query/useSdkInfiniteQuery.ts)).
- **Errors.** Failed calls go through the SDK's `toProblem()` and show the server's RFC 9457 problem document: status, title, detail and field errors. If the server can't be reached, the screen says so. A 404 that means "nothing found" shows as an empty result, not an error. Examples are a CVE no loaded feed has, or a KB nothing supersedes ([`src/sdk/errors.ts`](src/sdk/errors.ts)).
- **Contract version.** The footer shows the SDK's `SDK_VERSION`, `SERVER_TAG`, `SPEC_SHA256` and `GENERATOR_VERSION`. `SERVER_TAG` links to the `server/vX.Y.Z` release when it is a release version, and to the spec's commit when it reads `vX.Y.Z+<sha>`.
- **Raw JSON.** Every result has a **Raw JSON** toggle that shows the typed model the SDK returned.

Every input lives in the URL, and IDs link across screens, so you can follow a CVE through the whole API. The Sources screen has a **Start the tour** link to `CVE-2023-38545` (curl's SOCKS5 overflow). From there you can open its Debian 12 OVAL fixes, its MSRC record, the KBs that fix it, and the updates that supersede those KBs.

## Run the full stack

The compose files that run this client together with the server, from the published images or built from source, are in [`deploy/compose/`](../deploy/compose), and its [README](../deploy/compose/README.md) covers running them and loading the data. For local UI development, `pnpm dev` with the Vite proxy to `127.0.0.1:18080` (see [Develop](#develop)) needs only a running server.

## Container

The client container is an unprivileged nginx on a read-only root filesystem. It serves the app and proxies `/v1` to the server, so the browser only ever talks to one origin (vulnfeed has no CORS). Like vulnfeed itself, it answers only to a `localhost`, `127.0.0.1` or `[::1]` `Host` and returns 421 to anything else. That keeps vulnfeed's protection against DNS rebinding.

Two environment variables change that for other deployments, such as a Kubernetes chart. Compose needs neither, since the image's defaults are its values:

| Variable                  | Default                     | What it sets                                                                                               |
| ------------------------- | --------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `NGINX_VULNFEED_UPSTREAM` | `http://vulnfeed:8080`      | The API `/v1` is proxied to: a URL with no path. Use a fully qualified name; nginx ignores search domains. |
| `NGINX_SERVER_NAMES`      | `localhost 127.0.0.1 [::1]` | The `Host` names nginx answers to (an nginx `server_name` list). Every other `Host` still gets 421.        |

`make nginx-test` builds the image and checks both, and the defaults (needs Podman; it isn't part of `make check`, but CI runs it).

## Develop

pnpm 12 is pinned in [`mise.toml`](mise.toml) and `package.json`'s `packageManager` (`mise trust && mise install` sets it up).

```sh
pnpm install
VULNFEED_URL=http://127.0.0.1:18080 pnpm dev   # http://localhost:5173, /v1 proxied to the server
```

| Script           | What it does                                                                           |
| ---------------- | -------------------------------------------------------------------------------------- |
| `pnpm dev`       | Vite dev server; `/v1` is proxied to `VULNFEED_URL` (default `http://127.0.0.1:18080`) |
| `pnpm test`      | Vitest and React Testing Library. Tests call the real SDK classes over a stub `fetch`  |
| `pnpm typecheck` | `tsc -b`                                                                               |
| `pnpm lint`      | oxlint                                                                                 |
| `pnpm build`     | type-check and production build into `dist/`                                           |

`make check` runs every CI check locally and `make ci` runs the CI workflow itself under act; [CONTRIBUTING.md](CONTRIBUTING.md) covers the branch flow (`feature/<name>` into `master`) and CI.

The SDK isn't published to a registry. `web/` depends on it as a workspace package (`"@d-bryan/vulnfeed-sdk-fetch": "workspace:*"`), so `node_modules/@d-bryan/vulnfeed-sdk-fetch` links to [`../sdk/typescript-fetch`](../sdk/typescript-fetch), and the repository root holds the one `pnpm-lock.yaml`. Install from the root; the SDK's `prepare` script builds its `dist/`, which `make install` also does for a clone whose `dist/` was deleted. After changing or regenerating the SDK, rebuild it with `pnpm --filter @d-bryan/vulnfeed-sdk-fetch run build`. The container image builds from the repository root (`docker build -f web/Dockerfile .`), because it needs the root workspace files and the SDK package.

## Layout

```
src/
  sdk/        SDK wiring: API instances, the call-recording middleware, error mapping, version constants
  query/      useSdkQuery / useSdkInfiniteQuery: TanStack Query over SDK calls
  components/ the SDK call card, Raw JSON, error and empty states, paging, links, the app shell
  features/   one folder per area: sources, cve, cpe, oval, msrc
  paths.ts    URL builders shared by every cross-link
  examples.ts the "Try" values, checked against the data set above
```

Design and plan: [`docs/superpowers/`](docs/superpowers).

## How this was built

I set the design before any code: the intent, the screens and the rules every screen follows in [`docs/superpowers/specs/`](docs/superpowers/specs/), approved on 2026-12-01, and the done gate each change had to pass. Coding agents (Claude Code) wrote the implementation, one change at a time, each planned as a Superpowers design and then a plan ([`docs/superpowers/`](docs/superpowers/)). The gate is `make check`, which CI runs too (typecheck, oxlint, the Vitest suite over the real SDK classes, Prettier, the repo's link and script checks, the production build), plus a look at each changed screen in a browser against the running server, which CI can't do. [`CLAUDE.md`](CLAUDE.md) holds the instructions the agents work from, and [`.claude/skills/`](.claude/skills/) holds two skills: one for adding a screen, one for running that gate. The commit history is the agents' task-level record, about 50 commits between 2026-12-01 and 2026-12-10.

## Data

The vulnerability data the app shows comes from third-party sources through vulnfeed; see the server's README for attribution and terms.

## License

Copyright 2026 Dylan Bryan. Licensed under the [Apache License, Version 2.0](LICENSE).
