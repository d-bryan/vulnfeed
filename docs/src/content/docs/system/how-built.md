---
title: How this was built
description: I set the design and the gates, and coding agents wrote the code. Where the record of each change lives, and why the commit history is so long.
sidebar:
  order: 8
  label: How this was built
---

I designed vulnfeed and set the gates it had to pass, and coding agents (Claude Code) wrote the implementation in all five repos, this site included.

## Who did what

Before any code, I wrote the requirements, the architecture decisions, the constraints and the CI gates. The agents built one change at a time, each planned as a design spec and then a plan: OpenSpec first, Superpowers later. The server switched on 2026-12-04 and the SDKs on 2026-12-08, and the client, the charts and this site used Superpowers from the start. I approved each design before it was built.

## The guardrails

- `make check` in every repo runs what CI runs.
- Hooks in `.claude/` refuse edits to generated or frozen files and keep commands inside the repo's own stack in the server and the charts, and they check pins and formatting after each edit ([the server's hooks](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/.claude/README.md)).
- Toolchains are pinned with mise, and images and actions by digest or commit SHA.
- Every change goes on a `feature/<name>` branch into `master`. The agents never push; I do.

## The record

- The server's [map of its docs](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/docs/README.md): the architecture, the nine ADRs, a [spec and plan per change](https://github.com/d-bryan/vulnfeed/tree/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/docs/superpowers) and the earlier OpenSpec archive.
- The server's [code review of 2026-11-26](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/docs/reviews/2026-11-26-full-code-review.md#resolution-as-of-2026-12-10) and where each finding stood on 2026-12-10: of 22, 17 fixed, 4 obsolete after the move to SQLite and 1 open.
- The SDK's [23 ADRs](https://github.com/d-bryan/vulnfeed-sdk/blob/05d26cda9595ead64f7c966124210613040a5770/docs/adr/README.md), its [specs and plans](https://github.com/d-bryan/vulnfeed-sdk/tree/05d26cda9595ead64f7c966124210613040a5770/docs/superpowers) and its [OpenSpec history](https://github.com/d-bryan/vulnfeed-sdk/tree/05d26cda9595ead64f7c966124210613040a5770/docs/history/openspec).
- The [client's](https://github.com/d-bryan/vulnfeed-client/tree/516002f505f2b0c0223d134d905def56b2a65d0e/docs/superpowers) and the [charts'](https://github.com/d-bryan/vulnfeed-charts/tree/a9c50de10821a94ff9493cf4449071abb3b96d8c/docs/superpowers) specs and plans.
- Each repo's own account: [server](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/README.md#how-this-was-built), [SDK](https://github.com/d-bryan/vulnfeed-sdk/blob/05d26cda9595ead64f7c966124210613040a5770/README.md#how-this-was-built), [client](https://github.com/d-bryan/vulnfeed-client/blob/516002f505f2b0c0223d134d905def56b2a65d0e/README.md#how-this-was-built) and [charts](https://github.com/d-bryan/vulnfeed-charts/blob/a9c50de10821a94ff9493cf4449071abb3b96d8c/README.md#how-this-was-built).

## Why the history is long

The commit history is the agents' task-level record: they commit at each step of a plan, so the server alone has about 1,200 commits over 17 days. The specs and plans say why; the commits show how.
