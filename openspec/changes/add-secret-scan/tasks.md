# Tasks

No spec delta (`skip_specs: true`), so each task's check is a command or the scan itself rather than a Go test. Commit messages start with `add-secret-scan:`.

## 1. Pin the scanner

- [x] 1.1 Create `tools/gitleaks/go.mod` (module `github.com/d-bryan/vulnfeed/tools/gitleaks`, `go 1.27`, `toolchain go1.27.4`) and add the tool with `go get -modfile=tools/gitleaks/go.mod -tool github.com/zricethezav/gitleaks/v8@v8.30.1` (design D2). Verify: `go list -modfile=tools/gitleaks/go.mod -m github.com/zricethezav/gitleaks/v8` prints `v8.30.1`, `go tool -modfile=tools/gitleaks/go.mod gitleaks --help` lists the `git` command, and `go.sum` is committed beside it. (`gitleaks version` prints "version is set by build process" when built by `go tool`, because releases set it with linker flags: `version/version.go` at `v8.30.1`.)

## 2. Scan target and triage

- [x] 2.1 Add `make secret-scan` to the `Makefile` with the D3 command, a `##` help line and a comment stating the triage rule (D7). The report path uses `$${TMPDIR:-/tmp}`, never the repository. Verify: `make help` lists the target, and `make secret-scan` runs to completion (exit 0 or 1, not a usage error, which is 126).
- [ ] 2.2 Run `make secret-scan` over the full history and triage every finding from the redacted report: false positive (with its reason) or real credential. Record the list, by fingerprint and never by value, in the task's commit message or a note to the owner. A real credential stops apply here (design D6): report its fingerprint, and the owner rotates it and decides on the history rewrite before any later task runs.
- [ ] 2.3 Write `.gitleaksignore`: a header comment with the triage rule and the command, then one `#` reason line and one fingerprint per reviewed false positive (design D4). Verify: `make secret-scan` exits 0.
- [ ] 2.4 Prove the target still fails on a new secret: in a throwaway clone under `$TMPDIR` (`git clone` of this repository), commit a file holding a token shaped like one of gitleaks' default rules (a made-up value, never a real one), and run the D3 command against that clone with `--gitleaks-ignore-path` pointing at this repository's `.gitleaksignore`. Verify: exit 1 with exactly one finding, the new commit. Delete the clone. Nothing is committed to this repository.

## 3. Gate and documentation

- [ ] 3.1 Add `secret-scan` to the `check` target's prerequisites and update the `check` help line and the Makefile header comment (design D5). Measure the scan's time on this history and note it in the Makefile comment. Verify: `make check` passes and its output shows the scan.
- [ ] 3.2 Update `CLAUDE.md`: a repository-map row for `tools/gitleaks/go.mod` beside the other tool module files (with why it is separate), the `make check` description, and a command-list line for `make secret-scan` (design D7). Verify: every path and command named exists (`ls`, `make help`).

## 4. Final checks

- [ ] 4.1 Run `go tool -modfile=tools/go.mod golangci-lint run`, `go test ./...`, `make check` and `openspec validate --all --strict`. Verify: all pass, `git status` is clean, and no report file was written inside the repository.

## Workflow follow-up

- Archive the change after verification; the archive hook scaffolds `sync-docs-add-secret-scan`, which carries the doc updates listed in proposal.md, "Impact" (the pinned-tools list and security section of `06-ARCHITECTURE.md`, the phase 4 row of `08-IMPLEMENTATION-ROADMAP.md`).
- When CI is taken up: the checkout needs `fetch-depth: 0` for the scan to see the history (design D5).
