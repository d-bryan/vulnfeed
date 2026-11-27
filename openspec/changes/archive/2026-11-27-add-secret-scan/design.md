# Design

## Context

See proposal.md, "Why". Current state, checked 2026-11-27:

- 928 commits on `master`. Refs: four branches, plus three `refs/agents/*/checkpoints/*` refs written by Claude Code; no tags, no stash. A normal push of `master` publishes only `master`'s history.
- No gitignored local file has ever been committed (`git log --all` over `CLAUDE.local.md`, `.claude/settings.local.json`, `deploy/.env`, `deploy/tests/.env`, `deploy/.e2e-config.yaml`, `.remember/`: no commits).
- Known values that look like secrets and are not: `deploy/.env.example` placeholders, test passwords in the testcontainers harness (`internal/db/dbtest`), passwords that `deploy/e2e.sh` and `deploy/tests/full-ingest.sh` generate or set for throwaway projects. A scanner will likely report some of them.
- Tools are pinned as Go tools in their own module files: golangci-lint in `tools/go.mod`, gopls in `tools/gopls/go.mod`, separated because their dependency graphs conflict (CLAUDE.md, repository map).
- The `make check` target is the local gate (lint, test, hooks-test, spec, tidy, openspec). CI is deferred by the owner.

## Goals / Non-Goals

**Goals:**
- Every commit that could be published is scanned before the first push, and every finding is either fixed or reviewed and recorded.
- The scanner is pinned and runs offline, from this repository, with one command.
- A new credential committed before the push fails a local check.

**Non-Goals:**
- Live verification of candidate secrets against provider APIs (D1 explains why it is unwanted).
- Scanning the working tree's ignored files, which are never pushed.

## Decisions

### D1. The scanner (owner decision)

| Option | For | Against |
| --- | --- | --- |
| **A. gitleaks v8.30.1 (recommended)** | MIT; pure Go with a `main` package at the module root, so it pins with `go tool` like the other tools; offline, regex and entropy rules; `git` command reads `git log -p` with `--log-opts`; fingerprint ignore file; redaction | Rule-based only: it cannot tell a live key from a dead one |
| B. trufflehog v3.100.1 | Many detectors; can say whether a found credential is live | AGPL-3.0; its headline mode sends each candidate secret to the provider's API to check it, which is the opposite of keeping a leak contained; the flag to turn that off is UNVERIFIED here; a much larger dependency graph to pin |
| C. Both | Two rule sets | Two pins and two ignore files for a one-person repository |

Sources: gitleaks module `github.com/zricethezav/gitleaks/v8`, latest `v8.30.1` (`go list -m -json …@latest`, module time 2026-02-21; GitHub release published 2026-03-21), `LICENSE` (MIT), `main.go` (`package main`) and `README.md` at tag `v8.30.1`; trufflehog licence and latest release `v3.100.1` (2026-11-23) from the GitHub API, verification described in its `README.md` ("Found verified result").

### D2. Pin: its own tool module file

`tools/gitleaks/go.mod` (module `github.com/d-bryan/vulnfeed/tools/gitleaks`, `go 1.27`, `toolchain go1.27.4` as in the other two tool modules) with `tool github.com/zricethezav/gitleaks/v8` and `go.sum`. Run as `go tool -modfile=tools/gitleaks/go.mod gitleaks`. Settled by convention: a third tool gets its own module file for the same reason gopls did, so its dependencies never move golangci-lint's. Under option B the same pattern holds with trufflehog's module path.

### D3. The scan command

```
go tool -modfile=tools/gitleaks/go.mod gitleaks git \
  --log-opts=--all --redact --no-banner --verbose \
  --report-format json --report-path "$TMPDIR/gitleaks-report.json" .
```

- `git` scans `git log -p` output; `--log-opts=--all` covers every ref, a superset of what a push publishes. A finding reachable only from a `refs/agents/*` checkpoint is still triaged, and its triage note says it is not on a branch.
- `--redact` (100%) keeps secret values out of the terminal and the report; the fingerprint (commit, path, rule, line) is enough to find and review one.
- The report goes to a temporary directory, never into the repository.
- Exit code 1 on any finding not ignored (gitleaks default).

All flags verified in `README.md` (root flags) and `cmd/git.go` (`--log-opts`, also `--staged` and `--pre-commit`, unused here) at `v8.30.1`. The default rule set is used; no `.gitleaks.toml` is added unless the first scan shows a rule that only produces noise, which would come back to the owner.

### D4. Ignoring reviewed false positives: fingerprints in `.gitleaksignore`

| Option | Scope of one entry |
| --- | --- |
| **A. `.gitleaksignore` fingerprints (recommended)** | One finding: `commit:path:rule:line`. A new secret in the same file still fails |
| B. Path or regex allowlist in `.gitleaks.toml` | Every finding in the matched paths, now and later, so a real secret added to a test file passes silently |
| C. `gitleaks:allow` comments | Only for lines still in the tree; cannot reach findings in old commits |

A is the only option that is both precise and able to cover history. Each entry is preceded by a `#` comment that gives the reason (comments and blank lines are skipped: `detect/detect.go`, `AddGitleaksIgnore`, at `v8.30.1`). The README calls the ignore file experimental; the pin (D2) keeps its format stable until a deliberate bump. Recommended default; the owner can choose B or C at review.

### D5. Whether `make check` runs the scan (owner decision)

| Option | For | Against |
| --- | --- | --- |
| **A. New target `make secret-scan`, also run by `make check` (recommended)** | The check everyone already runs catches a credential committed before the push; the scan takes seconds over this history (to be measured during apply and noted in the Makefile comment) | `make check` gains a first-run build of gitleaks |
| B. Separate target only | `make check` unchanged | Depends on remembering to run it before the push |

When CI later runs `make check`, its checkout needs the full history (`actions/checkout` `fetch-depth: 0`), or the scan sees one commit. Recorded here for the CI change; not done now.

### D6. A real credential stops apply

If triage finds a real credential, apply stops with the finding's fingerprint (never the value) and asks the owner to rotate it first. The history rewrite (for example `git filter-repo`), its scope and its timing are the owner's, because they rewrite every later commit and every open branch. Nothing in this change rewrites history.

### D7. Where the rule is written down

- `Makefile`: the target's `##` help line and a comment with the triage rule.
- `.gitleaksignore`: a header comment with the triage rule and the command.
- `CLAUDE.md`: the repository map row for `tools/gitleaks/go.mod` and the command list line for `make secret-scan` (and its place in `make check` under D5 A).

## Risks / Trade-offs

- [The default rules miss a credential format] → Gitleaks' default set covers the common providers and generic high-entropy keys; the repository's real credentials are database role passwords, which only ever live in gitignored `.env` files (checked above).
- [The ignore file hides a real secret if triage is careless] → One entry per finding, each with a reason, reviewed in the commit that adds it.
- [A gitleaks bump changes fingerprints or rules] → The pin makes that a deliberate change; re-run the scan on the bump.

## Migration Plan

None. Rollback: revert the commits; nothing outside the repository changes.

## Owner decisions

Taken 2026-11-27:

- D1, the scanner: **A, gitleaks v8.30.1**.
- D5, `make check`: **A, `make secret-scan`, also run by `make check`**.
- D4: recommended default (fingerprints in `.gitleaksignore`), open to the owner at review.

Checked against every accepted ADR (001 to 008): none covers repository tooling.

## Open Questions

- No Q- ID is touched.
- None new.
