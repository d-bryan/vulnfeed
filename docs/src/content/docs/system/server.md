---
title: One Go binary that owns its contract
description: What the vulnfeed server does, and the five design choices behind it, each with what it cost.
sidebar:
  order: 4
  label: Server
---

`vulnfeed` is one Go binary that loads CVE, CPE, OVAL and MSRC data into PostgreSQL and serves it through one REST API. It wraps the upstream [vulsio](https://github.com/vulsio) dictionaries, but nothing about their models, table layout or versions leaks into the API a client sees ([README](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/README.md)).

```mermaid
flowchart TB
  up["Upstream feeds"] --> ingest["ingest<br/>read‑write role"]
  ingest --> pg[("PostgreSQL 18<br/>cve, cpe, oval, msrc, meta")]
  pg --> serve["serve<br/>read‑only role"]
  serve --> clients["HTTP clients"]
  spec["spec<br/>no database"] --> oas["OpenAPI 3.1 + 3.0.3"]
```

The binary has four commands. `ingest` downloads and loads one source or all of them, and is the only command that touches the network or writes. `serve` answers the API as a read-only database role and never migrates. `spec` writes the OpenAPI files without a database. `version` prints the build's version and the four embedded dictionary versions as one JSON line ([architecture](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/06-ARCHITECTURE.md)).

## Five choices and what they cost

### 1. Embed the upstream libraries in one binary

I considered four shapes: a modular monolith embedding the upstream fetchers, upstream CLIs building the databases for an API that only reads them, a proxy in front of the three upstream servers, and a microservice per source. Only the monolith keeps the writer and the reader on one pinned upstream version, and it still runs with one command ([ADR-001](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-001-embed-upstream-libraries.md)).

The cost is coupling. Some upstream fetch logic lives in unexported command code, so it is ported per distribution, and `serve` reaches upstream's unexported `db.newDB` through `go:linkname` so it can open a database without migrating it. Each linkname has a test that holds its signature to upstream's source, and the ported OVAL code is hashed, so an upstream bump that changes either one fails.

### 2. PostgreSQL, one schema per source

All three dictionaries create a table called `fetch_meta`, so they cannot share a schema. Each source gets its own (`cve`, `cpe`, `oval`, `msrc`) through `search_path`, and the server's own status table lives in `meta`. SQLite, one file per source, was the other option, but writes block reads during a refresh ([ADR-002](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-002-postgres-schema-per-source.md)).

The cost is a container or a local PostgreSQL, and four connection pools. Those pools are bounded: `serve` holds at most 44 connections, under its role's limit of 50 ([deploy README](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/deploy/README.md#serves-connection-limit-and-statement-timeout)).

### 3. Own versioned types, not upstream's models

Upstream's models are GORM structs with no JSON names, so they serialize in PascalCase and carry database IDs. They also change between pre-1.0 releases. The API returns its own camelCase types instead, with one mapper per source ([ADR-003](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-003-own-versioned-dtos.md)).

The cost is a mapper per source, and the risk that one silently drops a new upstream field. A field-coverage test walks each upstream record type and fails on any field that is neither mapped nor skipped with a reason, and a lint rule keeps upstream imports inside their own module.

### 4. The server writes both OpenAPI 3.1 and 3.0.3

The SDKs are generated from OpenAPI 3.0, so someone has to convert. I put that in the server: `spec` writes both files from the same registered operations, and both are committed and diffed in CI ([ADR-004](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-004-server-emits-openapi-3-0.md)). The SDK repo dropped its converter as a result.

The cost is a dependency on how accurately Huma (the Go API framework) downgrades the spec, and one deliberate trade: every object schema sets `additionalProperties: true` so that older SDKs accept fields added later. That weakens compile-time checks on property names in TypeScript.

### 5. Cursor pagination over cached sorted sets

The upstream interfaces return whole sets: every CVE ID, every advisory, every vendor and product pair. The server sorts each set once, caches it, and pages over it with a cursor that is the last sort key, so a page still resumes after a reload removes its key. Offset paging was rejected because pages shift during a re-ingest ([ADR-005](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-005-cursor-pagination.md)).

The cost is memory and a slow first request. Measured after a full ingest: 432,430 CVE IDs built in about 2 s on the first request, then warm pages in about 1 ms. Matching CPEs went through upstream's per-CVE path first, and took 114 s for `cpe:/o:linux:linux_kernel`. SQL over the CPE rows brought that to 0.42 s, held to upstream's answer by an equivalence test.

## Two smaller rules

- **A failed feed is skipped and flagged, never fatal.** It keeps its old rows, is marked `unavailable`, and the run exits 3 for partial success. `GET /v1/sources` shows each feed's state ([ADR-006](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-006-skip-and-flag-unavailable-feeds.md)).
- **No auth, so loopback by default.** `serve` listens on `127.0.0.1:8080`, and answers 421 to any `Host` that is not `localhost`, an IP or an allowed name, a guard against DNS rebinding ([ADR-008](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-008-no-auth-mvp-loopback-default.md)).

## Read more

- [Architecture on GitHub](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/README.md): problem statement, requirements, quality attributes, roadmap and validation plan.
- [Container diagram](/vulnfeed-docs/reference/server/diagrams/container/) and [ingest flow](/vulnfeed-docs/reference/server/diagrams/ingest-flow/).
- [All eight server ADRs](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/docs/architecture/adr/ADR-001-embed-upstream-libraries.md), starting with ADR-001.
- [Full change history](https://github.com/d-bryan/vulnfeed/tree/efc64b598de8c5bff0836d06195494d6bfb46018/openspec/changes/archive): every OpenSpec change, archived with its proposal, design and tasks.
