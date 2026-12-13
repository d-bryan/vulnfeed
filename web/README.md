# vulnfeed-client

[![ci](https://github.com/d-bryan/vulnfeed/actions/workflows/web.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/web.yml?query=branch%3Amaster)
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

The compose files that run this client together with the server, from published images or built from source, are in `deploy/compose/` (see [`deploy/`](../deploy)). For local UI development, `pnpm dev` with the Vite proxy to `127.0.0.1:18080` (see [Develop](#develop)) needs only a running server.

## Quick start

No clone and no build: [`compose.published.yaml`](compose.published.yaml) runs the published images of the client (`ghcr.io/d-bryan/vulnfeed-client` 0.1.0) and the server (`vulnfeed` and `vulnfeed-ingest` 0.1.3), pinned by digest, for `linux/amd64` and `linux/arm64`. You need Podman or Docker with Compose 2.20 or later, and network access; Docker users type `docker compose` where these say `podman compose`.

1. Download the compose file into an empty directory and start the app and the API:

   ```sh
   mkdir vulnfeed-client && cd vulnfeed-client
   curl -fsSLO https://raw.githubusercontent.com/d-bryan/vulnfeed/master/web/compose.published.yaml
   podman compose -f compose.published.yaml up -d
   ```

2. Load one CVE feed (Palo Alto, about 2 MB) and one OVAL release (Alpine 3.24):

   ```sh
   podman compose -f compose.published.yaml run --rm ingest cve --feed paloalto
   podman compose -f compose.published.yaml run --rm ingest oval --family alpine --release 3.24
   ```

3. Open <http://127.0.0.1:3000>. **Sources** lists both feeds as `ok`.

With only those two loaded, the CVE screens show Palo Alto's records, **CVEs by CPE** matches `cpe:/o:paloaltonetworks:pan-os`, and OVAL shows Alpine 3.24. CPE **Browse** and **Search** are empty (no CPE dictionary), and so are MSRC and Debian's OVAL, so the tour from `CVE-2023-38545` stops after its Palo Alto record. [Load the data](#load-the-data) lists the six loads that fill every screen; each one runs here as `run --rm ingest <source>`, for example `run --rm ingest cve --feed mitre`.

Or skip step 2 and start on a new volume with vulnfeed's demo data image, about 1 GB to pull and 2.7 GB on disk:

```sh
podman compose -f compose.published.yaml --profile demo up -d
```

It holds those six loads except Palo Alto, whose terms don't allow redistributing its data ([`DATA-SOURCES.md`](../server/DATA-SOURCES.md) lists each feed's terms), so every screen fills except **CVE → Advisories** and the PAN-OS example of **CVEs by CPE**. Its files are root-owned, so `ingest` can't add feeds to that volume.

`podman compose -f compose.published.yaml down` stops the stack; the data stays in the `vfdata` volume, and `-v` deletes it. The quick start uses the same container names and loopback ports (3000 and 18080) as the stack built from source below, so run one at a time.

Checked 2026-12-11 with Podman 6.2.1 (Compose 5.6.1) on an Apple silicon Mac, with the published images (the server's already pulled, the client's pulled on `up`): about 2 s from `up` to an answering app, under 2 s for each load in step 2, and 3 s for the demo profile to fill its volume and start.

## Run it

You need Podman or Docker with Compose 2.20 or later. The server is the monorepo's [`server/`](../server) directory, next to this one; the compose stack builds it from there.

1. Export vulnfeed's data to a host directory (next section). vulnfeed stores it as SQLite files; `make -C ../server export` fills `../server/data`.

2. Point `VULNFEED_DATA` at that directory, as an absolute path. Set it in the shell, in a `.env` here, or in `../server/deploy/.env`; that order wins.

   ```sh
   echo "VULNFEED_DATA=$(cd ../server/data && pwd)" >> .env
   ```

3. Build and start the client and the server, then open <http://127.0.0.1:3000>:

   ```sh
   podman compose up --build -d      # or: docker compose up --build -d
   ```

`VULNFEED_DATA` is required. Without it, compose stops with a message naming it, rather than starting on an empty volume. A relative path resolves against `../server/deploy`, not this directory, so use an absolute one. The directory must exist before `up`. On macOS it must be somewhere the Podman machine shares, such as under your home directory.

On Linux, `make export` maps the writer to your user and adds `:z` when SELinux is enforcing; vulnfeed's [export notes](../server/deploy/README.md#export-to-a-host-directory) explain how. `:z` labels the directory for shared container use, so this stack's read-only bind reads it with no option of its own. Results (`make -C ../server export SYNC="cve --feed paloalto"` into a new directory, then `up --build -d`: the app answered on port 3000, and `/v1/sources` and `/v1/cves/CVE-2024-3400`, through the client's nginx, returned the Palo Alto data):

- **Podman 6.2.1 on macOS 27 (Apple silicon), `applehv` machine:** works (2026-12-11).
- **Rootful Podman 6.2.1, Fedora CoreOS 45 (aarch64), SELinux enforcing:** works (2026-12-11).
- **Rootless Podman 6.2.1, Fedora CoreOS 45 (aarch64), SELinux enforcing:** works (2026-12-11). `make export` adds vulnfeed's `deploy/compose.rootless.yaml`; this stack needs nothing extra.
- **Docker on Linux:** not tested.

The Linux runs used the commands `make export` composes, not `make` itself, sent from macOS to the Podman sockets of a Fedora CoreOS VM through Docker Compose 5.6.1: the VM has no `make` and no compose provider. A directory filled some other way, such as by a host `vulnfeed ingest`, has no container label, and reading it under SELinux is unverified.

[`compose.yaml`](compose.yaml) includes vulnfeed's own `deploy/compose.yaml`, so the hardening and ingest service are exactly the server's. [`compose.vulnfeed.yaml`](compose.vulnfeed.yaml) is merged over it so that this stack can run next to vulnfeed's own:

|                 | This stack                                     | vulnfeed's own `deploy/compose.yaml`    |
| --------------- | ---------------------------------------------- | --------------------------------------- |
| Compose project | `vulnfeed-client`                              | `vulnfeed-local`                        |
| Containers      | `vulnfeed-client-web`, `-serve`, `-ingest`     | `vulnfeed-serve`, `vulnfeed-ingest`     |
| App             | `127.0.0.1:3000` (`VULNFEED_CLIENT_PORT`)      | —                                       |
| API             | `127.0.0.1:18080` (`VULNFEED_CLIENT_API_PORT`) | `127.0.0.1:8080`                        |
| Data            | `VULNFEED_DATA`, read-only                     | the `vfdata` volume, or `VULNFEED_DATA` |

Set the two ports in a `.env` here (see [`.env.example`](.env.example)) or in the shell. Both ports are bound to loopback only; vulnfeed has no authentication. The stack has no data volume of its own: `podman compose down` stops it and never touches the export.

The client container is an unprivileged nginx on a read-only root filesystem. It serves the app and proxies `/v1` to the server, so the browser only ever talks to one origin (vulnfeed has no CORS). Like vulnfeed itself, it answers only to a `localhost`, `127.0.0.1` or `[::1]` `Host` and returns 421 to anything else. That keeps vulnfeed's protection against DNS rebinding.

Two environment variables change that for other deployments, such as a Kubernetes chart. Compose needs neither, since the image's defaults are its values:

| Variable                  | Default                     | What it sets                                                                                               |
| ------------------------- | --------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `NGINX_VULNFEED_UPSTREAM` | `http://vulnfeed:8080`      | The API `/v1` is proxied to: a URL with no path. Use a fully qualified name; nginx ignores search domains. |
| `NGINX_SERVER_NAMES`      | `localhost 127.0.0.1 [::1]` | The `Host` names nginx answers to (an nginx `server_name` list). Every other `Host` still gets 421.        |

`make nginx-test` builds the image and checks both, and the defaults (needs Podman; it isn't part of `make check` or CI).

## Load the data

vulnfeed serves only what has been ingested, and this stack serves the export in `VULNFEED_DATA`. Load it with vulnfeed's Makefile, which needs no running stack. `make -C` runs it in `../server` and leaves you in `web/` for the next steps:

```sh
make -C ../server export     # every source into ../server/data
```

That downloads more than 3 GB and takes about 20 minutes; [vulnfeed's deploy README](../server/deploy/README.md#export-to-a-host-directory) has the figures and every source. These six loads are the minimum that lights up every screen and every link between them. Each run adds to the same directory:

```sh
make -C ../server export SYNC="cve --feed paloalto"                  # Palo Alto advisories
make -C ../server export SYNC="cve --feed mitre"                     # the CVE Program's records
make -C ../server export SYNC="oval --family debian --release 12"    # Debian 12 advisories
make -C ../server export SYNC="oval --family alpine --release 3.24"  # Alpine 3.24
make -C ../server export SYNC=msrc                                   # Microsoft
make -C ../server export SYNC="cpe --feed nvd"                       # NVD CPE dictionary
```

Rerun them to refresh the data; **Sources** shows each feed's state. Don't load data through this stack's `ingest` service: it binds the same directory and would write into your export.

Why these feeds:

- MITRE has a record for nearly every CVE ID. Without it, CVEs reached from OVAL or MSRC would return 404 in CVE lookup.
- Debian names advisories (DSA-…). Alpine names none, so its Advisories tab is always empty.
- Palo Alto's records carry CPE rows, which is what **CVEs by CPE** matches against. Try `cpe:/o:paloaltonetworks:pan-os`.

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
