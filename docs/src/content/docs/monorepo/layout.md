---
title: One repository, five components
description: The component layout of the vulnfeed monorepo, which component depends on which, and where the propagation matrix says what a change forces.
sidebar:
  order: 1
  label: Component layout
---

vulnfeed is one repository with five top-level directories. Each keeps its own toolchain, Makefile and checks, and each is checked and released on its own; a change that reaches across components lands in one pull request. [ADR-M001](/vulnfeed/decisions/adr-m001-monorepo/) records why the five repositories were merged.

## The components

| Directory | What it is | Check | Release tag |
|---|---|---|---|
| `server/` | The API server and ingester (Go). Owns the OpenAPI contract in `server/api/`. | `mise run //server:check` | `server/vX.Y.Z` |
| `sdk/` | SDKs generated from the contract: Go, Java, Python, TypeScript (fetch and Angular). | `mise run //sdk:check` | `sdk/vX.Y.Z`, and `sdk/go/vX.Y.Z` for the Go module |
| `web/` | The React demo client and its nginx image. | `mise run //web:check` | `web/vX.Y.Z` |
| `deploy/` | Helm charts, kind and Tilt for local clusters, and the full-stack compose files. | `mise run //deploy:check` | `charts/vX.Y.Z` |
| `docs/` | This site (Astro), deployed on every merge to `master`. | `mise run //docs:check` | none |

The server's tags from before the monorepo (`v0.1.0` to `v0.1.3`) are kept; see [ADR-M003](/vulnfeed/decisions/adr-m003-tags-and-releases/) for the tag namespaces and why release-please reads only the commits after its bootstrap commit.

## How they depend on each other

The dependency runs one way. The server depends on no other component. The SDK is generated from the server's spec, the web client consumes the SDK's TypeScript package, and the deploy charts consume the images the server and the web client publish. The docs read from all four and nothing reads the docs. A change on the left of that chain can force a change on its right, so a pull request updates every component it reaches.

The graph, with the artifact that travels along each arrow, is the first diagram in the Context section of [ADR-M005](/vulnfeed/decisions/adr-m005-propagation-matrix/).

## What a change forces

[ADR-M005](/vulnfeed/decisions/adr-m005-propagation-matrix/) holds the two tables that decide which checks run and what else a pull request must change:

- Which workflows a path triggers: the single path table behind CI. A docs-only change runs the docs job, a spec change runs the SDK, web, docs and contract jobs.
- The propagation matrix ("What a change forces"): for each kind of change in `server/`, `sdk/`, `web/` and `deploy/`, what the other components must do in the same pull request.

For this site the rule is short: after a change to a file it reads from another component, run `make sync` in `docs/` (then `make erd` for the database schema) and commit the result separately. `make sync-check` fails in CI until you do.

## Decisions

Decisions that span components are in the [monorepo decision records](/vulnfeed/decisions/). Decisions inside one component stay in that component.
