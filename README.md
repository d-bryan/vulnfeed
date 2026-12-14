# vulnfeed

[![server](https://github.com/d-bryan/vulnfeed/actions/workflows/server.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/server.yml?query=branch%3Amaster)
[![sdk](https://github.com/d-bryan/vulnfeed/actions/workflows/sdk.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/sdk.yml?query=branch%3Amaster)
[![web](https://github.com/d-bryan/vulnfeed/actions/workflows/web.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/web.yml?query=branch%3Amaster)
[![deploy](https://github.com/d-bryan/vulnfeed/actions/workflows/deploy.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/deploy.yml?query=branch%3Amaster)
[![docs](https://github.com/d-bryan/vulnfeed/actions/workflows/docs.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/docs.yml?query=branch%3Amaster)
[![contract](https://github.com/d-bryan/vulnfeed/actions/workflows/contract.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/contract.yml?query=branch%3Amaster)
[![docs site](https://img.shields.io/badge/docs-d--bryan.github.io%2Fvulnfeed-blue)](https://d-bryan.github.io/vulnfeed/)
[![license](https://img.shields.io/github/license/d-bryan/vulnfeed)](LICENSE)

vulnfeed serves CVE, CPE, OVAL and MSRC data from one self-hosted binary, through one versioned API. That data is spread across NVD, vendor advisories, distribution OVAL feeds and Microsoft's update guide, each in its own format, and every tool that needs it ends up writing its own fetchers. Here the fetching and parsing happen once, and clients get one contract (OpenAPI 3.1 and 3.0.3) with SDKs generated from it in five languages. This repository holds the server and everything built from its contract: the SDKs, a demo web client, the Helm charts and the documentation site.

## Components

| Directory | What it is | Check | Latest release |
|---|---|---|---|
| [`server/`](server/) | The API server and ingester (Go); owns the OpenAPI contract in `server/api/` | `mise run //server:check` | [![server](https://img.shields.io/github/v/tag/d-bryan/vulnfeed?filter=server%2Fv*&label=server&sort=semver)](https://github.com/d-bryan/vulnfeed/tags) |
| [`sdk/`](sdk/) | SDKs generated from the contract: Go, Java, Python, TypeScript (fetch and Angular) | `mise run //sdk:check` | [![sdk](https://img.shields.io/github/v/tag/d-bryan/vulnfeed?filter=sdk%2Fv*&label=sdk&sort=semver)](https://github.com/d-bryan/vulnfeed/tags) |
| [`web/`](web/) | React demo client and its nginx image | `mise run //web:check` | [![web](https://img.shields.io/github/v/tag/d-bryan/vulnfeed?filter=web%2Fv*&label=web&sort=semver)](https://github.com/d-bryan/vulnfeed/tags) |
| [`deploy/`](deploy/) | Helm charts (`vulnfeed`, `vulnfeed-client`), kind and Tilt for local clusters, full-stack compose files | `mise run //deploy:check` | [![charts](https://img.shields.io/github/v/tag/d-bryan/vulnfeed?filter=charts%2Fv*&label=charts&sort=semver)](https://github.com/d-bryan/vulnfeed/tags) |
| [`docs/`](docs/) | The documentation site (Astro), deployed on every merge to `master` | `mise run //docs:check` | [d-bryan.github.io/vulnfeed](https://d-bryan.github.io/vulnfeed/) |

Each component releases on its own, with its own version and tag namespace (`server/vX.Y.Z`, `sdk/vX.Y.Z`, `web/vX.Y.Z`, `charts/vX.Y.Z`). Tags `v0.1.0` to `v0.1.3` are the server's releases from before the monorepo. Published names are unchanged: images `ghcr.io/d-bryan/vulnfeed`, `vulnfeed-ingest`, `vulnfeed-data`, `vulnfeed-client`, and charts at `oci://ghcr.io/d-bryan/charts/vulnfeed` and `oci://ghcr.io/d-bryan/charts/vulnfeed-client`.

## Quick start

Tools come from [mise](https://mise.jdx.dev/); containers run on rootless Podman (Docker works too).

```sh
git clone https://github.com/d-bryan/vulnfeed.git
cd vulnfeed
mise trust && mise install      # shared pins here, component pins in each component's mise.toml
mise run check                  # every component's check (add --jobs 1 if Podman contends)
mise run //server:check         # one component; or `mise run :check` inside it
mise run git-hooks              # optional: the pre-commit rules in .githooks/
```

Each component's own README covers running it: [`server/README.md`](server/README.md) for a self-hosted server, [`deploy/README.md`](deploy/README.md) for a local kind cluster with Tilt (`mise run stack:up` at the root, `mise run //:stack:up` from inside a component), [`web/README.md`](web/README.md) for the demo client. [`deploy/compose/README.md`](deploy/compose/README.md) runs the client and the server together with Compose, from the published images or built from source. The [documentation site](https://d-bryan.github.io/vulnfeed/) explains how the parts fit together.

## How the parts depend on each other

Read an arrow as "a change on the left can force a change on the right". The server depends on no other component, and nothing depends on the docs.

```mermaid
flowchart LR
  server["server/\n(API, spec, images)"]
  sdk["sdk/\n(5 generated SDKs)"]
  web["web/\n(React client, image)"]
  deploy["deploy/\n(charts, Tilt, stack compose)"]
  docs["docs/\n(Astro site)"]

  server -- "openapi-3.0.yaml, openapi.yaml" --> sdk
  server -- "serve/ingest image digests (integration stack)" --> sdk
  sdk -- "@d-bryan/vulnfeed-sdk-fetch + specVersion" --> web
  server -- "deploy/compose.yaml (stack compose include, compose-drift)" --> deploy
  server -- "images, Dockerfile, examples/check-sources.sh" --> deploy
  web -- "image, Dockerfile, nginx env contract" --> deploy
  sdk -- "examples/go/kb-superseded (smoke)" --> deploy
  server -- "spec, config.yaml, schemas, diagrams" --> docs
  sdk -- "derived spec, SDK metadata, Go module, TS packages" --> docs
  web -- "release tag, HEAD" --> docs
  deploy -- "release tag, HEAD" --> docs
```

A pull request that changes an interface updates every component it reaches; [`CLAUDE.md`](CLAUDE.md) lists the main propagation rules, and cross-component designs live in [`design/`](design/README.md).

## Contributing

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the branch flow, commit format, checks and pin rules, and each component's `CONTRIBUTING.md` for what is specific to it.

## License

[Apache-2.0](LICENSE).
