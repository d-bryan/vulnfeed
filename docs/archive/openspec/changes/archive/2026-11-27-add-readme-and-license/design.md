# Design

## Context

See proposal.md, "Why". Current state:

- The root holds no `README.md` and no `LICENSE`. `deploy/README.md` documents the compose deployment; `deploy/tests/README.md` the full real ingests.
- `third_party/` holds the four upstream `LICENSE` files (three Apache-2.0, one MIT), and the `oval` module's ports of goval code each carry an Apache-2.0 notice (CON-004; `harden-deployment-config` D7). None of the upstreams ships a NOTICE file.
- The `Dockerfile` copies `third_party` into both images at `/usr/share/doc/vulnfeed/third_party` (lines with the CON-004 comment, one per stage). No check reads those files back from an image: `TestThirdPartyLicences` compares the repository copies with the module cache, and `deploy/e2e.sh` never opens the image's `/usr/share/doc`.
- `deploy/e2e.sh` runs its image checks with `$ENGINE` (`podman` or `docker`, from `$COMPOSE`) against the tags `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`. The `serve` image has no shell, so a check cannot `cat` inside it.
- The predecessor project, `../vulnerability-feed`, is licensed Apache-2.0 (its `LICENSE`, checked 2026-11-27). The SDK repository, `../vulnerability-feed-sdk`, has no `LICENSE` (checked 2026-11-27; out of scope here).

## Goals / Non-Goals

**Goals:**
- A visitor can tell what vulnfeed is, run it, and find the design from the README alone.
- The licence is unambiguous in the repository and in both images.
- Every command in the README works as written against the current code.

**Non-Goals:**
- Rewriting `deploy/README.md`; the root README links to it.
- Per-file licence headers (D4).

## Decisions

### D1. The project licence (owner decision)

| Option | For | Against |
| --- | --- | --- |
| **A. Apache-2.0 (recommended)** | Same licence as the predecessor and as three of the four upstreams, including the goval code the `oval` module copies, so the repository has one licence story; explicit patent grant; well known to employers | Longer text; §4 asks redistributors to keep notices |
| B. MIT | Shortest, most permissive, most common on GitHub portfolios; compatible with all four upstreams | No patent grant; a second licence family beside the Apache-2.0 ports |
| C. A copyleft licence (GPL-3.0 or AGPL-3.0) | Keeps derivatives open; AGPL also covers network use of `serve` | Discourages reuse, the opposite of a portfolio's aim; nothing in the design asks for it |

Evidence: `third_party/*/LICENSE`; `../vulnerability-feed/LICENSE`; Apache-2.0 §4(d) needs a NOTICE file only when the work being redistributed has one, and none of the upstreams does.

The text comes unmodified from the licence's canonical source (for Apache-2.0, `https://www.apache.org/licenses/LICENSE-2.0.txt`; for MIT, the SPDX text with the copyright line filled in), fetched at apply time and recorded in the task.

The copyright holder is the owner as recorded in `git config user.name` ("Dylan Bryan"), year 2026. Under Apache-2.0 the copyright line goes in the README's "Licence" section, since the licence text itself is not edited; no NOTICE file is added (none is required, see the evidence above). Under MIT it is the licence's own first line.

### D2. Images carry the project licence

`COPY LICENSE /usr/share/doc/vulnfeed/LICENSE` in the `serve` and `ingest` stages, next to the existing `third_party` copy. Settled by CON-004's reasoning: the images redistribute the binary, so they carry its licence, as they already carry the upstream ones. Spec: `local-deployment`, "Images carry the project licence".

### D3. The image check reads files from a created container

`deploy/e2e.sh` gains one check per image: `$ENGINE create` the image (never started, so no entry point runs and no shell is needed), `$ENGINE cp <container>:/usr/share/doc/vulnfeed/. <tmpdir>`, compare with `cmp` against `LICENSE` and each `third_party/<upstream>/LICENSE`, then `$ENGINE rm` the container. Both `podman cp` and `docker cp` accept a created container as the source (`podman cp --help`: "The CONTAINER can be a running or stopped container"; Docker's `cp` documents the same, UNVERIFIED here because Docker is not installed locally, and CI's e2e job is the first Docker run). The temporary directory and container are removed by the script's existing `cleanup` trap.

The upstream half closes the gap noted in Context: the scenario "Licence texts in both images" had no check on an image. It is one more `cmp` per file in the same loop.

The check adds two lines to the e2e count (one per image), so the counts recorded in the docs (`06-ARCHITECTURE.md`, `09-VALIDATION-PLAN.md`) change; the doc follow-up carries the new count.

### D4. No per-file licence headers

The repository-level `LICENSE` covers every file; Apache-2.0's appendix suggests per-file headers but does not require them, and MIT does not mention them. The goval ports keep their own upstream notices. Adding SPDX lines to every Go file is churn with no reader for a portfolio project. Recommended default; the owner can ask for them.

### D5. README content and how it is checked

Sections, in order: one-paragraph summary; features (four sources, one API, OpenAPI 3.0.3 and 3.1 output, read-only `serve`, skip-and-flag ingest); architecture (a Mermaid diagram, which GitHub renders, of `ingest` → PostgreSQL schemas → `serve` → clients, with the OpenAPI file feeding the SDK repository); quick start; API examples; security posture; development (`make` targets from the Makefile's `help`); design (D6); licence and third-party notices.

The quick start follows `deploy/README.md` and links to it for everything beyond the first run. Each command is run as written during apply, then torn down with `down -v`. That is safe on the default project `vulnfeed-local` only when no `vulnfeed-local` volume exists yet; if one does, it may hold the owner's data, and the same commands run with `-p vulnfeed-e2e` instead (tasks 3.2). Ports 5432 and 8080 are checked free first (CLAUDE.md, "Local environment"). The `curl` examples send `Host: localhost` implicitly by using `127.0.0.1`/`localhost`, which the Host check accepts (`harden-serve-http`).

The API examples use only operation paths from `api/openapi.yaml`, picked at apply time from the generated file, not from memory.

### D6. How much the README says about the way it was built (owner decision)

| Option | What the "Design and process" section says |
| --- | --- |
| A. Design only | Links `docs/architecture/` (requirements, ADRs, validation plan) and `openspec/` |
| **B. Design and spec-driven process (recommended)** | A, plus two or three sentences on the workflow: every change starts as an OpenSpec proposal with specs, design and tasks, is archived after verification, and gets a documentation follow-up; links an archived change as an example |
| C. B plus AI-assisted development | B, plus that the work was done with Claude Code under project rules and hooks, linking `CLAUDE.md` and `.claude/hooks/` |

C only makes sense if `CLAUDE.md` and `.claude/` are published, which the proposal leaves to the owner at push time. B reads well whether or not they are.

## Risks / Trade-offs

- [The README drifts from the code as later changes land] → It links to the detailed documents (`deploy/README.md`, `docs/architecture/`) instead of repeating them, and every later change's doc list includes the README when it touches a command the README shows.
- [The quick start's first ingest is slow or reaches the network] → The README's first ingest uses the smallest feed the e2e script already uses, and says how long a full ingest takes (`deploy/tests/README.md`).
- [A Docker user hits a Podman-only command] → The README writes `docker compose` with a note that `podman compose` works the same; the e2e script already supports both.

## Migration Plan

None. New files and two `COPY` lines; rollback is a revert.

## Owner decisions

Taken 2026-11-27:

- D1, the project licence: **A, Apache-2.0**. `LICENSE` is the unmodified text; the copyright line ("Copyright 2026 Dylan Bryan") goes in the README's "Licence" section; no NOTICE file.
- D6, the README's process section: **A, design only**. The section links `docs/architecture/` and `openspec/`, with no workflow narrative and no mention of `CLAUDE.md` or `.claude/`.

No ADR is touched: ADR-008 (loopback default) is only cited. Checked against every accepted ADR (001 to 008 per their Status lines); none constrains documentation or licensing.

## Open Questions

- No Q- ID is touched.
- None new.
