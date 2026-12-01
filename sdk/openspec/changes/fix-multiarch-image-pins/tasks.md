# Tasks

## 1. The image index check

- [x] 1.1 Add `tools/sdktool/internal/imagecheck/imagecheck_test.go` against an `httptest` registry with a bearer token challenge (scenarios "Digest of one platform's manifest", "Index without a CI platform", "Multi-platform pins"; plus `Pins` reading `tools/versions.env` keys, and a registry error naming the key); verify it fails with `cd tools/sdktool && go test ./internal/imagecheck`
- [x] 1.2 Implement `tools/sdktool/internal/imagecheck/imagecheck.go` (design D2); verify with `cd tools/sdktool && go test ./internal/imagecheck`
- [x] 1.3 Add `TestImageCheckNamesASinglePlatformPin` to `tools/sdktool/main_test.go` for the `image-check` subcommand against an `httptest` registry, and register `image-check` in `tools/sdktool/main.go`; verify with `cd tools/sdktool && go test -run TestImageCheck .`

## 2. Re-pin and wire it in

- [x] 2.1 Confirm the current pins fail: `build/sdktool image-check` exits non-zero naming `OASDIFF_DIGEST` and `OPENAPI_GENERATOR_DIGEST`
- [x] 2.2 Re-pin `OPENAPI_GENERATOR_DIGEST` and `OASDIFF_DIGEST` in `tools/versions.env` to the index digests (design D1); verify with `build/sdktool image-check` exiting zero
- [x] 2.3 Add `images-check` to the `Makefile` (second in `CHECK_TARGETS`) and the job `images` to `.github/workflows/ci.yml` (design D3); verify with `cd tools/sdktool && go test ./repocheck` (CI parity) and `build/sdktool workflow-lint`
- [x] 2.4 Update SPEC-005 sections 4.1, 4.2 and 4.5 and the CLAUDE.md pinning rule; verify with `cd tools/sdktool && go test -run TestSpec005 ./repocheck`

## 3. Integration checks

- [x] 3.1 `openspec validate fix-multiarch-image-pins --strict` and `openspec validate --all --strict` pass
- [ ] 3.2 `make check` passes with the re-pinned images, `git status --porcelain` shows no change after it (the generated SDKs and docs are unchanged), and `podman image inspect` of the new generator digest shows the index's arm64 image

## Workflow follow-up

- Run `/opsx:verify fix-multiarch-image-pins`, then archive the change on this branch.
- The owner approves before the branch is merged into `staging`; the `generate` and `docs` CI jobs then show the amd64 result.
