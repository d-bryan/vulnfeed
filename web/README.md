# vulnfeed-client

A React demo for [vulnfeed](../vulnfeed), a service that serves CVE, CPE, OVAL and Microsoft (MSRC) vulnerability data through one REST API. The demo shows that API used through its generated TypeScript SDK, [vulnfeed-sdk](../vulnfeed-sdk). Every screen calls the server through `@d-bryan/vulnfeed-sdk-fetch` and shows which SDK method it called and what came back.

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
- **Contract version.** The footer shows the SDK's `SDK_VERSION`, `SERVER_TAG`, `SPEC_SHA256` and `GENERATOR_VERSION`.
- **Raw JSON.** Every result has a **Raw JSON** toggle that shows the typed model the SDK returned.

Every input lives in the URL, and IDs link across screens, so you can follow a CVE through the whole API. The Sources screen has a **Start the tour** link to `CVE-2023-38545` (curl's SOCKS5 overflow). From there you can open its Debian 12 OVAL fixes, its MSRC record, the KBs that fix it, and the updates that supersede those KBs.

## Run it

You need sibling checkouts of the server and SDK next to this one, and Podman or Docker with Compose 2.20 or later:

```
lab/
  vulnfeed/          the server (the compose stack builds it from here)
  vulnfeed-sdk/      the SDK (only needed to refresh vendor/, see below)
  vulnfeed-client/   this repo
```

1. Give the server's database its passwords, in `../vulnfeed/deploy/.env`, as [vulnfeed's README](../vulnfeed/README.md#quick-start) shows. The compose stack here reuses that file:

   ```sh
   cat > ../vulnfeed/deploy/.env <<EOF
   POSTGRES_PASSWORD=$(openssl rand -hex 24)
   VULNFEED_INGEST_PASSWORD=$(openssl rand -hex 24)
   VULNFEED_SERVE_PASSWORD=$(openssl rand -hex 24)
   EOF
   ```

2. Build and start the client, the server and PostgreSQL:

   ```sh
   podman compose up --build -d      # or: docker compose up --build -d
   ```

3. Load the data (next section), then open <http://127.0.0.1:3000>.

[`compose.yaml`](compose.yaml) includes vulnfeed's own `deploy/compose.yaml`, so the database setup, hardening and ingest service are exactly the server's. [`compose.vulnfeed.yaml`](compose.vulnfeed.yaml) is merged over it so that this stack can run next to vulnfeed's own:

|                 | This stack                                        | vulnfeed's own `deploy/compose.yaml`               |
| --------------- | ------------------------------------------------- | -------------------------------------------------- |
| Compose project | `vulnfeed-client`                                 | `vulnfeed-local`                                   |
| Containers      | `vulnfeed-client-web`, `-serve`, `-db`, `-ingest` | `vulnfeed-serve`, `vulnfeed-db`, `vulnfeed-ingest` |
| App             | `127.0.0.1:3000` (`VULNFEED_CLIENT_PORT`)         | —                                                  |
| API             | `127.0.0.1:18080` (`VULNFEED_CLIENT_API_PORT`)    | `127.0.0.1:8080`                                   |
| Data volume     | `vulnfeed-client_pgdata`                          | `vulnfeed-local_pgdata`                            |

Set the two ports in a `.env` here (see [`.env.example`](.env.example)) or in the shell. Both ports are bound to loopback only; vulnfeed has no authentication. `podman compose down` stops the stack and keeps the data. `down -v` also deletes this stack's data volume, and never touches vulnfeed's own.

The client container is an unprivileged nginx on a read-only root filesystem. It serves the app and proxies `/v1` to the server, so the browser only ever talks to one origin (vulnfeed has no CORS). Like vulnfeed itself, it answers only to a `localhost`, `127.0.0.1` or `[::1]` `Host` and returns 421 to anything else. That keeps vulnfeed's protection against DNS rebinding.

Two environment variables change that for other deployments, such as a Kubernetes chart. Compose needs neither, since the image's defaults are its values:

| Variable                  | Default                     | What it sets                                                                                               |
| ------------------------- | --------------------------- | ---------------------------------------------------------------------------------------------------------- |
| `NGINX_VULNFEED_UPSTREAM` | `http://vulnfeed:8080`      | The API `/v1` is proxied to: a URL with no path. Use a fully qualified name; nginx ignores search domains. |
| `NGINX_SERVER_NAMES`      | `localhost 127.0.0.1 [::1]` | The `Host` names nginx answers to (an nginx `server_name` list). Every other `Host` still gets 421.        |

`make nginx-test` builds the image and checks both, and the defaults (needs Podman; it isn't part of `make check` or CI).

## Load the data

vulnfeed serves only what has been ingested. These six loads light up every screen and every link between them:

```sh
podman compose run --rm ingest cve --feed paloalto                  # Palo Alto advisories, ~2 MB, seconds
podman compose run --rm ingest cve --feed mitre                     # the CVE Program's records, ~210 MB, ~9 min
podman compose run --rm ingest oval --family debian --release 12    # Debian 12 advisories, ~15 s
podman compose run --rm ingest oval --family alpine --release 3.24  # Alpine 3.24, seconds
podman compose run --rm ingest msrc                                 # Microsoft, ~11 MB, seconds
podman compose run --rm ingest cpe --feed nvd                       # NVD CPE dictionary, ~7 min
```

Times are from one run on a laptop. **Sources** shows each feed's state as it loads. `ingest all` loads every feed instead, which is about 3 GB and takes 20 minutes or more; [vulnfeed's deploy README](../vulnfeed/deploy/README.md) covers every source.

Why these feeds:

- MITRE has a record for nearly every CVE ID. Without it, CVEs reached from OVAL or MSRC would return 404 in CVE lookup.
- Debian names advisories (DSA-…). Alpine names none, so its Advisories tab is always empty.
- Palo Alto's records carry CPE rows, which is what **CVEs by CPE** matches against. Try `cpe:/o:paloaltonetworks:pan-os`.

## Develop

pnpm 12 is pinned in [`mise.toml`](mise.toml) and `package.json`'s `packageManager` (`mise install` sets it up).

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
| `pnpm sdk:pack`  | refresh the vendored SDK from `../vulnfeed-sdk`                                        |

`make check` runs every CI check locally and `make ci` runs the CI workflow itself under act; [CONTRIBUTING.md](CONTRIBUTING.md) covers the branch flow (`staging`, then `master`) and CI.

The SDK isn't published to a registry. This repo vendors it as a `pnpm pack` tarball in [`vendor/`](vendor), and `package.json` depends on that file. The container build then needs nothing outside this repo, and works with any builder, including Podman's. After changing or regenerating the SDK, run `pnpm sdk:pack` (it builds the SDK, packs it, and reinstalls) and commit the new tarball.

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

## Data

The vulnerability data the app shows comes from third-party sources through vulnfeed; see the server's README for attribution and terms.
