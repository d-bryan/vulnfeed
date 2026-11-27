# Tasks

Commit messages start with `add-readme-and-license:`. Before any compose run, check that ports 5432 and 8080 are free (`lsof -nP -iTCP:<port> -sTCP:LISTEN`; CLAUDE.md, "Local environment").

## 1. Licence file

- [x] 1.1 Add `LICENSE` at the repository root: the Apache License 2.0 text downloaded unmodified from `https://www.apache.org/licenses/LICENSE-2.0.txt` (design D1). Record the file's SHA-256 in the commit message. Verify: `cmp LICENSE <a fresh download>` reports no difference, and `git diff --stat` shows only the new file.

## 2. Licence in both images (spec `local-deployment`, "Images carry the project licence")

- [x] 2.1 Add the image check to `deploy/e2e.sh` (design D3): for each of `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`, `$ENGINE create` a container, `$ENGINE cp` `/usr/share/doc/vulnfeed/.` into a temporary directory, `cmp` it against `LICENSE` and each `third_party/<upstream>/LICENSE`, and remove the container in the script's `cleanup`. One `check` line per image, citing the three scenarios. Verify it fails first: `make e2e` reports both new checks failing on the missing `LICENSE` (the upstream files already match), and every other check still passes.
- [x] 2.2 Add `COPY LICENSE /usr/share/doc/vulnfeed/LICENSE` to the `serve` and `ingest` stages of the `Dockerfile`, next to the `third_party` copy, with a comment naming the requirement (design D2). Verify: `make e2e` passes, with its total two checks higher than before; the `serve` image still has no shell or git (existing checks).

## 3. README

- [x] 3.1 Write `README.md` at the repository root with the sections of design D5 and the design-only section of D6: summary, features, a Mermaid architecture diagram, quick start, API examples, security posture (loopback default, no authentication: OOS-002, ADR-008; hardened containers), development (`make` targets as `make help` lists them), design (links to `docs/architecture/` and its ADRs, and `openspec/`), and licence (Apache-2.0, "Copyright 2026 Dylan Bryan", the upstream licences in `third_party/`). Take every API path from `api/openapi.yaml`. No CI badge, and no mention of `CLAUDE.md` or `.claude/`. Verify: every relative link and path in the file exists (check each with `ls`), and every `make` target it names appears in `make help`.
- [x] 3.2 Run the quick start exactly as the README writes it. If no `vulnfeed-local` volume exists (`podman volume ls`), run the commands verbatim and finish with `down -v` on `vulnfeed-local`. If one exists, it may hold the owner's data: run the same commands with `-p vulnfeed-e2e` added instead, and `down -v` that project. Verify: compose comes up, `/healthz` answers 200, the first ingest the README shows succeeds, and each `curl` example returns the status the README states. Fix the README where a command differs, in the same commit.

## 4. Final checks

- [x] 4.1 Run `go tool -modfile=tools/go.mod golangci-lint run`, `go test ./...`, `make check` (`spec` leaves `api/` with no diff), `make e2e` and `openspec validate --all --strict`. Verify: all pass, and `git status` is clean.

## Workflow follow-up

- Archive the change after verification; the archive hook scaffolds `sync-docs-add-readme-and-license`, which carries the doc updates in proposal.md, "Impact", and the new e2e check count (design D3).
