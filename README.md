# vulnfeed

vulnfeed collects public vulnerability data from four sources, into PostgreSQL (`cve`) and files under `storage.dir` (`cpe`, `oval`, `msrc`), and serves it through one REST API. It is a single Go binary that embeds the [vulsio](https://github.com/vulsio) dictionaries as libraries, so the data is fetched and parsed by the same code the vuls scanner relies on, while the API, the storage layout and the contract are its own.

- **CVE**: NVD, VulnCheck, EUVD, Cisco, Palo Alto, MITRE, Fortinet and JVN, through [go-cve-dictionary](https://github.com/vulsio/go-cve-dictionary).
- **CPE**: the NVD, vuls and JVN CPE dictionaries, with vendor/product listing and title search, through [go-cpe-dictionary](https://github.com/vulsio/go-cpe-dictionary).
- **OVAL**: distribution advisories for Debian, Ubuntu, Alpine, RHEL, Oracle Linux, Amazon Linux, Fedora, SUSE Linux Enterprise and openSUSE Leap (18 releases by default), looked up by package, CVE or advisory, through [goval-dictionary](https://github.com/vulsio/goval-dictionary).
- **MSRC**: Microsoft's security updates and KB supersedence, from [windows-vuln-feed](https://github.com/vulsio/windows-vuln-feed).

## How it works

```mermaid
flowchart LR
    up["Upstream feeds<br/>(GHCR, vendor sites, GitHub)"] --> ingest["vulnfeed ingest<br/>one-shot, ingest role"]
    ingest --> pg[("PostgreSQL 18<br/>schemas cve, meta")]
    ingest --> files[("storage.dir<br/>cpe, oval, msrc")]
    pg --> serve["vulnfeed serve<br/>read-only role"]
    files --> serve
    serve --> clients["HTTP clients"]
    spec["vulnfeed spec"] --> oas["api/openapi.yaml<br/>api/openapi-3.0.yaml"]
    oas --> sdks["Generated SDKs<br/>(separate repository)"]
```

The binary has four commands:

- `ingest` downloads and loads one source, or all of them. `cve` lives in its own PostgreSQL schema; `cpe`, `oval` and `msrc` are SQLite files under `storage.dir`, one per feed for `cpe` and one per configured release for `oval`. A feed that fails is logged, marked `unavailable` and skipped, and its previous data is kept. Data changes only when `ingest` runs; nothing refreshes on a timer.
- `serve` answers the API. It connects as a read-only database role, opens `storage.dir` read-only, and never migrates or writes.
- `spec` writes the OpenAPI documents (3.1 and 3.0.3) that the API is generated from. The committed files in [`api/`](api/) are the contract; client SDKs are generated from the 3.0.3 file.
- `version` prints, as one JSON line, the build's version and commit (stamped by Go from git) and the versions of the four embedded dictionaries.

The long lists (CVE IDs, CPEs, advisories, OVAL package matches) are cursor-paginated, the responses are vulnfeed's own versioned types (not the upstream database models), errors are RFC 9457 problem details, and `GET /v1/sources` reports each feed's state (`ok`, `stale`, `unavailable`, `never-loaded` or `disabled`) and the upstream version it was loaded with.

## Quick start

You need Podman or Docker with Compose, and network access for the downloads. The commands run from the repository root; Docker users type `docker compose` where these say `podman compose`.

1. Create `deploy/.env` with the three database passwords (`deploy/.env.example` lists every other setting):

   ```sh
   cat > deploy/.env <<EOF
   POSTGRES_PASSWORD=$(openssl rand -hex 24)
   VULNFEED_INGEST_PASSWORD=$(openssl rand -hex 24)
   VULNFEED_SERVE_PASSWORD=$(openssl rand -hex 24)
   EOF
   ```

2. Build the images and start PostgreSQL and the API on `127.0.0.1:8080`:

   ```sh
   podman compose -f deploy/compose.yaml up --build -d
   curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
   ```

3. Load two small items, one CVE feed (Palo Alto, about 2 MB) and one OVAL release (Alpine 3.24):

   ```sh
   podman compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto
   podman compose -f deploy/compose.yaml run --rm ingest oval --family alpine --release 3.24
   ```

4. Query them:

   ```sh
   curl http://127.0.0.1:8080/v1/sources
   curl http://127.0.0.1:8080/v1/cves/CVE-2024-3400
   curl -H 'Content-Type: application/json' -d '{"cveIds":["CVE-2024-3400"]}' \
        http://127.0.0.1:8080/v1/cves/batch
   curl http://127.0.0.1:8080/v1/oval/alpine/3.24/packages/openssl
   ```

5. Stop it. The data stays in a volume; add `-v` to delete it.

   ```sh
   podman compose -f deploy/compose.yaml down
   ```

With `deploy/.env` in place, `make up` does steps 2 and 3's start (images, PostgreSQL, the API) and `make sync` loads every enabled source from its feeds (`ingest all`); `make down` stops the stack. `ingest all` loads everything. A full CVE ingest downloads about 3 GB and takes about 20 minutes; [`deploy/README.md`](deploy/README.md) covers every source, the settings file, feed switches, exit codes, resource needs and running the binary against your own PostgreSQL.

## API

| Method | Path | Operation |
| --- | --- | --- |
| GET | `/healthz`, `/readyz` | `health`, `ready` |
| GET | `/v1/sources` | `listSources` |
| GET | `/v1/cves/{cveId}` | `getCve` |
| POST | `/v1/cves/batch` | `getCvesBatch` |
| GET | `/v1/cves/ids` | `listCveIds` |
| GET | `/v1/cves/by-cpe` | `listCvesByCpe` |
| GET | `/v1/cves/advisories/{feed}` | `listCveAdvisories` |
| GET | `/v1/cpes/vendor-products` | `listCpeVendorProducts` |
| GET | `/v1/cpes/{vendor}/{product}` | `listCpes` |
| GET | `/v1/cpes/search` | `searchCpes` |
| GET | `/v1/oval/{family}/{release}/packages/{name}` | `listOvalByPackage` |
| GET | `/v1/oval/{family}/{release}/cves/{cveId}` | `listOvalByCve` |
| GET | `/v1/oval/{family}/{release}/advisories` | `listOvalAdvisories` |
| GET | `/v1/msrc/vulnerabilities/{cveId}` | `getMsrcVulnerability` |
| GET | `/v1/msrc/kbs/{kbId}/supersedence` | `getKbSupersedence` |

The full contract, with parameters, page sizes and response types, is [`api/openapi.yaml`](api/openapi.yaml) (OpenAPI 3.1) and [`api/openapi-3.0.yaml`](api/openapi-3.0.yaml) (3.0.3).

[`examples/`](examples/README.md) has five small bash, curl and jq scripts that use the API for a task: whether the data is fit to use, everything about one CVE, the CVEs matching an inventory of CPEs, a package's fixed versions on a distribution release, and whether given Windows KBs include a CVE's fix.

## Security

- **The API has no authentication.** It is meant for one machine or a trusted network. `serve` listens on `127.0.0.1` by default and compose publishes it on `127.0.0.1` only; both are settings, changed only on purpose ([ADR-008](docs/architecture/adr/ADR-008-no-auth-mvp-loopback-default.md)).
- `serve` answers 421 to any `Host` header that is not `localhost`, an IP address or a name listed in `server.allowed_hosts`, so a web page cannot reach it through a DNS name it controls.
- `serve` uses a read-only database role with a connection limit and a statement timeout; only `ingest` holds write credentials.
- Both containers run as a non-root user with every Linux capability dropped and `no-new-privileges`. The API image is distroless, with no shell, and its root filesystem is read-only.
- Upstream data is treated as untrusted input: a download that stalls fails its feed instead of hanging, archive entries must stay inside their target directory, the MSRC files are size-capped and checked record by record, and the `git` that the upstream fetchers run ignores system and global configuration, with hooks and fsmonitor turned off.

## Development

Go 1.27 or later (the toolchain is pinned in `go.mod`). Every tool is pinned in its own module file under [`tools/`](tools/README.md) and run through `go tool`; images are pinned by digest.

```sh
make build              # bin/vulnfeed
make test               # unit tests with the race detector
make test-integration   # adds the PostgreSQL tests (testcontainers; needs Podman or Docker)
make lint               # golangci-lint
make spec               # regenerate api/
make check              # lint, tests, a stale api/, go mod tidy, the history secret scan
make e2e                # bring up the compose deployment and check it end to end
make licences           # the licence of every linked module, into build/licences
```

### Releases

A version tag (`vX.Y.Z`) makes CI publish the `serve` and `ingest` images, for `linux/amd64` and `linux/arm64`, to `ghcr.io/<owner>/vulnfeed` and `ghcr.io/<owner>/vulnfeed-ingest` (tags `X.Y.Z` and `X.Y`), and a GitHub release with the archives below. CI runs lint, the unit tests, the contract diff, the breaking-change check and the secret scan, and never starts a database; see [`CONTRIBUTING.md`](CONTRIBUTING.md). To build the archives locally:

```sh
make release-check      # validate .goreleaser.yml
make release-snapshot   # every archive and checksums.txt into dist/; nothing is published
cd dist && shasum -a 256 -c checksums.txt
```

goreleaser builds `vulnfeed` with CGO off for Linux, Windows and macOS on amd64 and arm64: a `tar.gz` per target (`zip` for Windows) holding the binary, `LICENSE`, `README.md` and the third-party licences, and a SHA-256 `checksums.txt`. Linux is the supported and tested runtime, the one the images and the compose deployment use; the Windows and macOS builds compile but are not tested beyond `version`. A build from a tagged commit reports that tag in `vulnfeed version`.

## Design

The design is written down before the code:

- [`docs/architecture/`](docs/architecture/README.md): problem statement, requirements, quality attributes, domain model, architecture, roadmap, validation plan and open questions.
- [`docs/architecture/adr/`](docs/architecture/adr/): the architecture decisions, from embedding the upstreams as libraries (ADR-001) to the loopback default (ADR-008).
- [`docs/superpowers/`](docs/superpowers/): the design spec (`specs/`) and implementation plan (`plans/`) of each change.
- [`docs/archive/openspec/`](docs/archive/openspec/): the earlier record, kept read-only: the specification of each capability in [`specs/`](docs/archive/openspec/specs/), and every change made under it, archived with its proposal, design and tasks in [`changes/archive/`](docs/archive/openspec/changes/archive/).

## Licence

Copyright 2026 Dylan Bryan. Licensed under the [Apache License, Version 2.0](LICENSE).

vulnfeed embeds go-cve-dictionary, go-cpe-dictionary and goval-dictionary (Apache License 2.0) and windows-vuln-feed (MIT License). `make licences` collects the licence of every module linked into the binary, from the module graph, into `build/licences/`; both container images carry that set under `/usr/share/doc/vulnfeed/third_party/`, with this project's licence at `/usr/share/doc/vulnfeed/LICENSE`.
