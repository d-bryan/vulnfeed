# Contributing

## Branches

```
feature branch --PR--> staging --PR--> master
                       (every check)    (protected, releases)
```

- Start every branch from `staging`, and open its pull request into `staging`. Every CI check runs on the pull request, and again on `staging` after the merge.
- `master` only receives `staging`, by a pull request merged with a merge commit. That pull request's head is `staging`'s tip, whose push run has already reported every check, so it needs no second run.
- Nothing is pushed to `staging` or `master` directly.

## Before the first commit

```sh
make git-hooks
```

This points git at `.githooks/`, whose `pre-commit` hook checks what you stage, in seconds:

- a secret scan of the staged diff (gitleaks; reviewed false positives go in `.gitleaksignore`, with the rule in its header);
- the format of staged Go files (gofumpt and goimports through the pinned golangci-lint);
- `go mod tidy -diff`, when `go.mod` or `go.sum` is staged.

`git commit --no-verify` skips it; CI runs every check anyway. Run `make check` before opening a pull request: lint, unit tests, hook tests, the generated contract, module tidiness, OpenSpec validation and the full-history secret scan.

## CI checks

`.github/workflows/ci.yml` runs on pull requests into `staging` and on pushes to `staging` and `master`. Its jobs, which are the required checks:

| Check | What it runs |
| --- | --- |
| `lint` | golangci-lint, `go mod tidy -diff`, `go mod verify`, the Claude Code hook tests |
| `test` | `go test -race ./...` |
| `integration` | the PostgreSQL tests, through testcontainers |
| `e2e` | `deploy/e2e.sh`: the compose deployment end to end |
| `spec` | the committed `api/` matches what `vulnfeed spec` generates |
| `breaking-change` | `make api-breaking`: a breaking change to `api/openapi-3.0.yaml` against the target branch needs a major `info.version` increase (below 1.0.0, the minor); skipped on pushes to `master` |
| `secret-scan` | `make secret-scan` over the whole history |
| `openspec` | `openspec validate --all --strict` |

## GitHub settings

The repository owner applies these once, after the first push of `master`:

1. Create `staging` from `master`.
2. Make `staging` the default branch, so new pull requests target it.
3. Add a branch ruleset for `master` and one for `staging`, each with:
   - restrict deletions; block force pushes;
   - require a pull request before merging;
   - require status checks to pass: `lint`, `test`, `integration`, `e2e`, `spec`, `breaking-change`, `secret-scan`, `openspec`. A check can only be picked once it has run, so add them after the first CI run.
   - For `master`, leave "require branches to be up to date before merging" off: each promotion adds a merge commit to `master` that `staging` does not have.
   - For `master`, allow only merge commits, so `staging`'s commits, and the checks recorded on them, reach `master` unchanged.
4. Checks from manual runs (`workflow_dispatch`) do not satisfy a ruleset; a re-run of a push or pull request run does.

## Changes

Behaviour starts as a specification: each change is planned under `openspec/changes/` (proposal, specs, design, tasks) and archived when done; `openspec/specs/` holds the current requirements. The design lives in `docs/architecture/`.
