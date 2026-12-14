# Proposal

## Why

The first CI run on GitHub (run 46644712047, 2026-12-01) failed in the jobs `generate` and `docs`: "The requested image's platform (linux/arm64) does not match the detected host platform (linux/amd64/v4)", then `exec format error`. `tools/versions.env` pins two images by the digest of their linux/arm64 manifest instead of their multi-platform index:
- `OPENAPI_GENERATOR_DIGEST`, which is the failure;
- `OASDIFF_DIGEST`, which would fail `make pin` and `make bump-check` the same way.

The digests were read from the local image store of an arm64 developer machine, which records the per-platform digest. Nothing checks this, so the next version bump can repeat it. Follow-up to milestone M1 (`add-ci-foundation`, which created `repo-tooling` and `tools/versions.env`).

## What Changes

- `OPENAPI_GENERATOR_DIGEST` and `OASDIFF_DIGEST` are re-pinned to the digests of the same tags' multi-platform indexes (linux/amd64 and linux/arm64), so the images, the tags and the versions stay the same. `ASCIIDOCTOR_DIGEST` and `POSTGRES_DIGEST` are already index digests.
- New `sdktool image-check`, run by `make images-check` and a new CI job `images`. It asks the registry for each `*_DIGEST` of `tools/versions.env` and fails, naming the key, unless the digest is an image index that includes linux/amd64 and linux/arm64.
- SPEC-005 sections 4.1, 4.2 and 4.5 and the CLAUDE.md pinning rule say to pin the multi-platform index digest.

Out of scope: the server images in `spec/spec.lock`, which `make pin` records from the server release and which only the local integration stack runs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `repo-tooling`: adds "Pinned images run on every platform".

## Impact

Changed: `tools/versions.env`, `Makefile` (`images-check` in `CHECK_TARGETS`), `.github/workflows/ci.yml` (job `images`), `tools/sdktool/main.go`, SPEC-005 sections 4.1, 4.2 and 4.5, `CLAUDE.md`. New: `tools/sdktool/internal/imagecheck/` with tests. Design references: SPEC-005 sections 4.1 and 4.5, ADR-0004.
