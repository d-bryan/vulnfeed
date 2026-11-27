# Tasks

Commit messages start with `untrack-spikes-generate-licences:`. Integration and e2e runs use Podman (CLAUDE.md).

## 1. Spikes

- [x] 1.1 `.gitignore` and `.dockerignore` lines (D1); `git rm -r --cached` every tracked spike path except the four `RESULT.md`. Verify: `git ls-files spikes` lists exactly the four `RESULT.md`; `git status` shows no untracked spike file; the files remain on disk.

## 2. Generated licences

- [x] 2.1 Pin go-licenses v2.0.1 in `tools/go-licenses/go.mod`; run `go-licenses save --help` and the D2 command on `./cmd/vulnfeed`. Verify: it exits 0 under Go 1.27 and `build/licences/` holds a licence for each of the four upstreams and for every module in `go version -m` of a built binary except our own. If it fails, stop and report (Risks).
- [x] 2.2 `make licences` and `build/` in `.gitignore`. Verify: the target reproduces task 2.1's output.
- [x] 2.3 Spec "Licence texts in both images" and "Every linked module is covered": change `licences_match` in `deploy/e2e.sh` (D4) and run `make e2e`: the licence checks fail (the images still carry `third_party/`). Then the `Dockerfile` and `.dockerignore` (D2) and `make e2e` again: every check passes.

## 3. Remove third_party

- [x] 3.1 Rewrite `TestCopiedFilesCarryNotice` with its own file list (D3) and see it fail on the old headers; change the headers; the test passes.
- [x] 3.2 Delete `third_party/` and `internal/buildinfo/licences_test.go` (D5); update `README.md`, `deploy/README.md` and `CLAUDE.md`. Verify: `grep -rn third_party` outside archives, dated docs and the image path returns nothing; `go test ./...` passes.

## 4. Final checks

- [ ] 4.1 Lint, `go test ./...`, `make test-integration`, `make check`, `make e2e`, `openspec validate --all --strict`.

## Workflow follow-up

- Archive (syncing the `local-deployment` delta); the hook scaffolds `sync-docs-untrack-spikes-generate-licences` (CON-004, the licence items in `06-ARCHITECTURE.md`, spike references).
