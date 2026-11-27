# Design

## Context

- `git ls-files spikes` lists 69 files, 4 of them `RESULT.md` (2026-11-27). Each spike is its own module, so `./...` from the root never builds it.
- `.dockerignore` is an allowlist (`*`, then `!LICENSE`, `!go.mod`, `!go.sum`, `!cmd/`, `!internal/`, `!third_party/`).
- `third_party/` is used by: `Dockerfile` (both runtime stages copy it), `.dockerignore`, `deploy/e2e.sh` (`licences_match`), `internal/buildinfo/licences_test.go` (`TestThirdPartyLicences`), `internal/source/oval/notice_test.go` (`TestCopiedFilesCarryNotice` reads `third_party/goval-dictionary/README.md`), the notice header of every ported goval file, `README.md`, `deploy/README.md`, `CLAUDE.md`, and the `local-deployment` spec.
- go-licenses: module `github.com/google/go-licenses/v2`, latest v2.0.1 (2025-09-08), Apache-2.0, `go 1.23.0`; commands `save <pkg> --save_path=<dir>` and `report <pkg>` (`README.md` at v2.0.1). Whether it loads packages under Go 1.27 is UNVERIFIED: it reads packages through `golang.org/x/tools`, and task 2.1 proves it before anything depends on it.

## Goals / Non-Goals

**Goals:** no committed licence copies; every linked module's licence shipped; the spike evidence kept.

**Non-Goals:** licence policy checks (allowed or forbidden licence types); `go-licenses check` could add one later.

## Decisions

### D1. Spikes: ignore the code, keep the results (owner decision O2)

```gitignore
# Spike code is not kept; each spike's RESULT.md is.
/spikes/*/*
!/spikes/*/RESULT.md
```

`spikes/*/*` excludes the contents, not the spike directories, so the negation re-includes `RESULT.md` (gitignore(5): a file cannot be re-included if a parent directory is excluded; here the parent is not). `git rm -r --cached` on every tracked spike path except the four `RESULT.md` files; `git ls-files spikes` then lists exactly those four. A `RESULT.md` link into `evidence/` becomes a link to an untracked file: the follow-up names any such link. `.dockerignore` gains a commented `spikes/` line for clarity, though the allowlist already excludes it.

### D2. Generated licences (owner decision O3)

- `tools/go-licenses/go.mod` (module `…/tools/go-licenses`, `go 1.27`, `toolchain go1.27.4`), v2.0.1, following the per-tool layout.
- `make licences`: `go-licenses save ./cmd/vulnfeed --save_path=build/licences --ignore github.com/d-bryan/vulnfeed --force`; `build/` is git-ignored. `save` copies each module's licence (and, for licences that require it, the source) into `build/licences/<module path>/`. The exact flag set is checked against `go-licenses save --help` in task 2.1; any difference is recorded there.
- Image build: the build stage runs the same command, so `.dockerignore` admits `tools/go-licenses/`; both runtime stages copy `/out/licences` to `/usr/share/doc/vulnfeed/third_party/`. The serve image gains files only, no shell or tool.
- A module whose licence go-licenses cannot identify fails the build (go-licenses exits non-zero); fixing that is a decision for the owner when it happens, never a silent skip.

### D3. Ported goval files

Each header keeps "Copyright the goval-dictionary authors, Apache License 2.0" and its list of changes (Apache-2.0 §4(b), (c)); "(third_party/goval-dictionary)" becomes "(its licence ships with the binary's third-party licences)". `TestCopiedFilesCarryNotice` holds the list of copied files itself (from the README it replaces) and checks each header, and that every file in `internal/source/oval` whose header says "ports" is on the list.

### D4. e2e

`licences_match` keeps the project `LICENSE` comparison. For the four upstreams it compares each image file with the licence file in `$(go env GOMODCACHE)/<module>@<version>/` (versions from `go list -m`); and it checks that every module `go version -m` reports for the image's binary (copied out with the docs) has a directory under `third_party/`.

### D5. Removed

`third_party/`, `internal/buildinfo/licences_test.go`. `CLAUDE.md`'s `third_party/` row becomes a row for `make licences`; its bump checklists drop `TestThirdPartyLicences`.

## Risks / Trade-offs

- [go-licenses cannot load packages under Go 1.27] → Task 2.1 proves it first; if it fails, apply stops and the owner chooses (a newer go-licenses commit, another tool, or keeping `third_party/`).
- [The image build gets slower and needs the module cache] → The build stage already downloads every module; go-licenses reads the same cache.
- [Committed history still holds the spike code and `third_party/`] → Accepted; nothing secret is in it (the history scan is clean).

## Migration Plan

None beyond the commits; a clone keeps its untracked spike files.

## Owner decisions

Taken 2026-11-27:
- O2: untrack the spike code, keep each `RESULT.md`.
- O3: drop `third_party/` and generate every linked module's licence at build time.

Taken at apply (task 2.1, 2026-11-27):
- O5: go-licenses v2.0.1 works under Go 1.27 but cannot classify `github.com/inconshreveable/log15` (v3.0.0-testing.5+incompatible), whose `LICENSE` is the 13-line Apache-2.0 short notice ("Copyright 2014 Alan Shreve. Licensed under the Apache License, Version 2.0 …"); every other linked module passes. Chosen: `--ignore github.com/inconshreveable/log15` for the classifier, and `make licences` copies log15's own `LICENSE` from the module cache into `build/licences/github.com/inconshreveable/log15/`. Any other unknown licence still fails the build. Not chosen: ignoring it without its notice; keeping `third_party/`.

Found at apply: go-licenses files a licence under the path of the package that uses it, so windows-vuln-feed's root `LICENSE` lands in `build/licences/github.com/vulsio/windows-vuln-feed/pkg/LICENSE` (byte-for-byte the root file). The e2e check (D4) finds each upstream's file under its module directory rather than at a fixed name.

CON-004 is met differently; no ADR is touched.

## Open Questions

- None; the go-licenses risk is settled by task 2.1.
