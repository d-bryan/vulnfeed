# Tasks

No spec delta (`skip_specs: true`). Commit messages start with `add-staging-branch-flow:`.

## 1. Breaking-change check (TEST-006)

- [x] 1.1 Pin oasdiff v1.41.0 in `tools/oasdiff/go.mod` (design D3). Verify: `go list -modfile=tools/oasdiff/go.mod -m github.com/oasdiff/oasdiff` prints `v1.41.0`, and `go tool -modfile=tools/oasdiff/go.mod oasdiff breaking --help` lists `--fail-on`.
- [x] 1.2 Add `make api-breaking BASE=<ref>` (D3). Verify: against `HEAD` it exits 0; against a throwaway copy of the spec with an operation removed and the version unchanged it exits 1 with the "violated" verdict; with that copy's major (minor, below 1.0.0) raised it exits 0.

## 2. CI workflow

- [x] 2.1 Triggers, `concurrency`, the `secret-scan` and `breaking-change` jobs and the OpenSpec 2.2.0 pin in `.github/workflows/ci.yml` (D1 to D4). Verify: the YAML parses, every `uses:` keeps its SHA pin (the `pin-check` hook passes), and each new job's command runs locally as written (`make secret-scan`; `make api-breaking BASE=master`).

## 3. Pre-commit rules

- [x] 3.1 `.githooks/pre-commit` and `make git-hooks` (D5). Verify in a throwaway clone with the hook enabled: a staged made-up token is refused; a staged unformatted Go file is refused with a message naming `golangci-lint fmt`; an untidy staged `go.mod` is refused; a clean commit passes; `--no-verify` skips it.
- [x] 3.2 Enable it in this repository (`make git-hooks`) and confirm a commit from this worktree runs it.

## 4. Documentation

- [ ] 4.1 `CONTRIBUTING.md` (D6). Verify: every required check named matches a job id in `ci.yml`, and every command runs.
- [ ] 4.2 `CLAUDE.md` (branch rule, repo map rows for `.githooks/`, `tools/oasdiff/go.mod`, `CONTRIBUTING.md`, command list) and `openspec/config.yaml` (branch rule) (D7). Verify: every path exists.

## 5. Final checks

- [ ] 5.1 Lint, `go test ./...`, `make check`, `openspec validate --all --strict`.

## Workflow follow-up

- Archive; the archive hook scaffolds `sync-docs-add-staging-branch-flow` (CON-006, TEST-006, the "CI/CD" paragraph, the phase 4 row with TEST-007 and TEST-020 moved to the SDK repository).
