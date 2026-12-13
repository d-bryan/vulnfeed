# Proposal

## Why

Two kinds of committed files are worth less in a public repository than they cost (owner, 2026-11-27):

- `spikes/` holds the four phase-0/phase-2 spike modules (69 files: their own `go.mod`, tests, evidence). The code was throwaway; what matters is each `RESULT.md`, which `docs/architecture/` cites 15 times as the evidence for ADR-002, ADR-004 and decisions S1 to S4.
- `third_party/` holds copies of the four upstream licences with notes, which must be kept in step with each bump by tests. The same information can be derived from the module graph. The copies also cover only four modules, while the binary links many more (MIT, BSD and others) whose notices are not shipped at all today.

## What Changes

- **`spikes/`**: the spike code (each `go.mod`, `go.sum`, test and `evidence/`) is removed from tracking (`git rm --cached`) and ignored in `.gitignore`; each `spikes/<id>/RESULT.md` stays tracked (owner decision O2). `.dockerignore` names `spikes/` explicitly (its allowlist already excludes it). The local files stay on disk.
- **`third_party/`** is deleted with the tests that hold it to the module cache (`TestThirdPartyLicences`) and to the copied-file list (`TestCopiedFilesCarryNotice`'s README check).
- **Licences are generated** from the module graph by go-licenses, pinned as `tools/go-licenses/go.mod` (owner decision O3): `make licences` writes the licence file of every linked module but our own to a build directory, which the image build and the release archives (`add-goreleaser`) ship. The images keep the path `/usr/share/doc/vulnfeed/third_party/`, now one directory per module path and covering every linked module.
- **The copied goval files keep their Apache-2.0 notices** (§4(b), (c)); the notice no longer names `third_party/`, and the list of copied files moves into `TestCopiedFilesCarryNotice`.
- **`deploy/e2e.sh`** compares the four upstream licences in each image with the module cache instead of `third_party/`, and checks that every linked module has a licence file.

## Design IDs

- CON-004 (licences shipped): met differently and more widely; the doc follow-up rewrites its note.
- `local-deployment`: "Images carry the upstream licences" and "Images carry the project licence" are modified.
- Spikes S1 to S4 and their `RESULT.md` evidence: kept.

## Roadmap

Phase 4 (hardening; the "bundled LICENSE and NOTICE" item).

## Out of scope

- The release archives' contents (in `add-goreleaser`, which uses `make licences`).
- Moving `RESULT.md` files into `docs/architecture/`: the doc follow-up may propose it.
- History rewriting: the spike files stay in past commits.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `local-deployment`: the image licence requirements now describe generated licences for every linked module.

## Impact

`.gitignore`, `.dockerignore`, `spikes/` (untracked), `third_party/` (deleted), `tools/go-licenses/`, `Makefile`, `Dockerfile`, `deploy/e2e.sh`, `deploy/README.md`, `README.md`, `internal/buildinfo/licences_test.go` (deleted), `internal/source/oval/notice_test.go` and the headers of the ported files, `CLAUDE.md`. Doc follow-up: CON-004, the "Licences" items of `06-ARCHITECTURE.md`, the spike references (the `RESULT.md` paths stay valid).
