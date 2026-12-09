---
title: One Go binary that owns its contract
description: What the vulnfeed server does, and the five design choices behind it, each with what it cost.
sidebar:
  order: 4
  label: Server
---

`vulnfeed` is one Go binary that loads CVE, CPE, OVAL and MSRC data into SQLite files under `storage.dir` and serves it through one REST API. It wraps the upstream [vulsio](https://github.com/vulsio) dictionaries, but nothing about their models, table layout or versions leaks into the API a client sees ([README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/README.md)).

```mermaid
flowchart TB
  up["Upstream feeds"] --> ingest["ingest<br/>the only writer"]
  ingest --> files[("SQLite files<br/>storage.dir")]
  files --> serve["serve<br/>read‑only"]
  serve --> clients["HTTP clients"]
  spec["spec<br/>no data"] --> oas["OpenAPI 3.1 + 3.0.3"]
```

The binary has four commands. `ingest` downloads and loads one source or all of them, and is the only command that touches the network or writes. `serve` answers the API, opens `storage.dir` read-only and needs no database server. `spec` writes the OpenAPI files without opening any data. `version` prints the build's version and the four embedded dictionary versions as one JSON line ([README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/README.md#how-it-works)).

## Five choices and what they cost

### 1. Embed the upstream libraries in one binary

I considered four shapes: a modular monolith embedding the upstream fetchers, upstream CLIs building the databases for an API that only reads them, a proxy in front of the three upstream servers, and a microservice per source. Only the monolith keeps the writer and the reader on one pinned upstream version, and it still runs with one command ([ADR-001](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/adr/ADR-001-embed-upstream-libraries.md)).

The cost is coupling. Some upstream fetch logic lives in unexported command code, so it is ported per distribution, and the ported code is hashed against upstream's source, so an upstream bump that changes it fails a test.

### 2. One SQLite file per item

Each item (a CVE or CPE feed, an OVAL release, or MSRC) is its own SQLite file under `storage.dir`, and a load builds a new generation of that file and swaps it in whole. A reader sees the old load or the new one and never half of either, and an item that fails keeps its previous data. The schema is mine, not upstream's: sqlc generates the Go that reads it, the tables are `STRICT`, and `CHECK` constraints and foreign keys hold the forms the API already requires ([database](/vulnfeed-docs/server/database/)). `serve` opens every file read-only and immutable, so it runs with no database server and no roles to set up. In the spike that settled it, on a Podman machine with 8 vCPUs and the NVD feed (418,765 records), writing NVD took 47 s and `getCve` answered in 0.29 ms at p50 ([storage design](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md)).

The cost is one file per item, 28 in a default ingest, and data that changes only when something replaces those files: an `ingest` run, or on the cluster a new data image ([charts README](https://github.com/d-bryan/vulnfeed-charts/blob/cd14886a51538d5e5ce0b6f299e875c5b80e2af8/README.md#data-the-data-image)). `storage.dir` also has to be on local disk, since the ingest lock and SQLite's own locking are unreliable on a network filesystem ([deploy README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/deploy/README.md)).

### 3. Own versioned types, not upstream's models

Upstream's models are GORM structs with no JSON names, so they serialize in PascalCase and carry database IDs. They also change between pre-1.0 releases. The API returns its own camelCase types instead, with one mapper per source ([ADR-003](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/adr/ADR-003-own-versioned-dtos.md)).

The cost is a mapper per source, and the risk that one silently drops a new upstream field. A field-coverage test walks each upstream record type and fails on any field that is neither mapped nor skipped with a reason, and a lint rule keeps upstream imports inside their own module.

### 4. The server writes both OpenAPI 3.1 and 3.0.3

The SDKs are generated from OpenAPI 3.0, so someone has to convert. I put that in the server: `spec` writes both files from the same registered operations, and both are committed and diffed in CI ([ADR-004](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/adr/ADR-004-server-emits-openapi-3-0.md)). The SDK repo dropped its converter as a result.

The cost is a dependency on how accurately Huma (the Go API framework) downgrades the spec, and one deliberate trade: every object schema sets `additionalProperties: true` so that older SDKs accept fields added later. That weakens compile-time checks on property names in TypeScript.

### 5. Cursor pagination over cached sorted sets

Some lists are whole sets: every CVE ID, every advisory, every vendor and product pair. The server reads each set from its own files once, sorts it, caches it against the generation of the files it read ([storage design](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md)), and pages over it with a cursor that is the last sort key, so a page still resumes after a reload removes its key. Offset paging was rejected because pages shift during a re-ingest ([ADR-005](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/adr/ADR-005-cursor-pagination.md)).

The cost is memory, and a first request that waits while its list is built (none of the measurements times that build). On a Podman machine with 8 vCPUs and 14.9 GiB, after a full ingest on 2026-12-05, a fresh `serve` held 179.7 MB with the CVE ID list, the four advisory lists and seven CPE-matching lists built, and 737 MB after two latency runs and the CPE vendor, product and title lists as well. Walking every CVE ID takes 8,779 pages ([full-ingest measurements](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/deploy/tests/README.md)).

## Two smaller rules

- **A failed feed is skipped and flagged, never fatal.** It keeps its earlier data, is marked `unavailable`, and the run exits 3 for partial success. `GET /v1/sources` shows each feed's state ([ADR-006](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/adr/ADR-006-skip-and-flag-unavailable-feeds.md)).
- **No auth, so loopback by default.** `serve` listens on `127.0.0.1:8080`, and answers 421 to any `Host` that is not `localhost`, an IP or an allowed name, a guard against DNS rebinding ([ADR-008](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/adr/ADR-008-no-auth-mvp-loopback-default.md)).

## Read more

- [Architecture on GitHub](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/README.md): problem statement, requirements, quality attributes, roadmap and validation plan.
- [All eight server ADRs on GitHub](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/architecture/README.md).
- [Full change history](https://github.com/d-bryan/vulnfeed/tree/bb5683e4eb6188c646920223042456a925c2616e/docs/archive/openspec/changes/archive): every OpenSpec change, archived with its proposal, design and tasks.
