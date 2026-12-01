# Design

## Context

See proposal.md (Why). `make sdktool-check` runs `go vet`, `golangci-lint run` and `go test` in `tools/sdktool`. golangci-lint 2.15.0 is pinned as a Go tool in `tools/golangci-lint/go.mod`, and no `.golangci.yml` exists, so only the default linters run. In golangci-lint v2, formatters (`gofmt`, `goimports` and others) are separate from linters and off unless a configuration enables them (`golangci-lint help formatters`). A trial run with `gofmt` enabled reports exactly one issue: `internal/intake/check30.go:83:1: File is not properly formatted (gofmt)`.

SPEC-005 was written before M1 and only partly updated since. Its sections 4.1, 4.2 and 4.5 are each a hand-kept copy of something the repository already states: `tools/versions.env`, the `subcommands` map in `tools/sdktool/main.go`, and `.github/workflows/ci.yml`.

## Goals / Non-Goals

**Goals:**
- An unformatted Go file fails `make sdktool-check` locally and in CI.
- SPEC-005 sections 4.1, 4.2 and 4.5 describe what is there, and cannot silently fall behind again.

**Non-Goals:**
- Enabling more linters or formatters (`goimports`, `gofumpt`): their findings on the current tree are unknown and they are not what the review found.
- Checking SPEC-005's prose for correctness; the check only covers that every key, subcommand and job is named.

## Decisions

### D1: A golangci-lint v2 configuration in `tools/sdktool`

`tools/sdktool/.golangci.yml`:

```yaml
version: "2"
formatters:
  enable:
    - gofmt
```

golangci-lint looks for its configuration from the working directory upward, and `make sdktool-check` runs it in `tools/sdktool`, so the file sits there. `linters` is left out, so the default (`standard`) set stays exactly as before. `check30.go` is formatted with `gofmt -w`.

A repocheck test (`TestGolangciEnablesGofmt`) reads the file and fails if `gofmt` is not enabled, so the configuration cannot be dropped without notice. The behavior itself ("Unformatted file") is checked by hand in tasks.md, because a test that runs golangci-lint on a broken file would need a scratch Go module and the whole linter run. That is slow, and it would only test golangci-lint.

### D2: SPEC-005 section 4.1 describes keys, not values

The block of `KEY=value` lines is replaced by a table: key, what it pins, and what reads it (the Makefile, CI through `$GITHUB_ENV`, `sdktool`, repocheck). The values stay only in `tools/versions.env`, so a version bump never makes the document wrong. The existing rules stay: the toolchain lines equal `mise.toml`, `PNPM_VERSION` equals the root `packageManager`, and `PRISM_VERSION` equals `test/prism/package.json`.

### D3: SPEC-005 section 4.2 and section 4.5 follow the code

- **Section 4.2:**
  - Adds `branch-check` (`ci-pipeline`), `docs-check` (`api-docs`) and `release-prep` (`changelog`, `release-versioning`).
  - Says the repository checks run in the CI job `sdktool`, because `go test ./...` there runs all of `repocheck`.
  - Says the test data under `tools/sdktool/testdata/` holds the workflow-lint fixtures, and that the subset rule fixtures live in `spec/rules/testdata/`.
  - Names the golangci-lint configuration.
- **Section 4.5:** one row per job in workflow order, with the exact `make` target, what that target runs, the tool setup, and the capability. The "Depends on" column goes; a sentence says the jobs have no `needs:` and run in parallel. Corrections from the review:
  - The `generate` job checks SDK drift only, and `api-docs` belongs to the `docs` job.
  - `release-files` always runs `bump-check`, which passes when `VERSION` equals the latest tag.
  - Drift is checked by `sdktool drift`, not `git diff --exit-code`.
- **Related and section 2:** the Related line adds ADR-0018 to ADR-0020. Section 2 points at the archived requirement files only.

### D4: A repository check keeps the three sections complete

`tools/sdktool/repocheck/spec005_test.go` reads SPEC-005 and splits it at its `### 4.` headings:
- every key of `tools/versions.env` appears in section 4.1 as `` `KEY` ``;
- every key of the `subcommands` map in `tools/sdktool/main.go` appears in section 4.2 as `` `name` ``, with two-word names such as `lock verify` matched as written;
- every job of `ci.yml` appears in a section 4.5 table row as `` `job` ``, and that row contains `make <target>` for each target the job calls. The job and target list comes from `ciMakeTargets`-style parsing of the workflow, already used by `ci_parity_test.go`.

The subcommand names are read from `main.go` with a regular expression over the `subcommands` map literal. Importing `package main` from a test in another package is not possible, and moving the map is a refactor this change does not need.

It runs in `go test ./...`, so in `make sdktool-check` and the CI job `sdktool`.

## Risks / Trade-offs

- [The section split depends on the `### 4.1`, `### 4.2` and `### 4.5` headings] → The test fails with a clear message if a heading is missing, rather than passing silently.
- [The check proves presence, not accuracy] → Accepted. The review found sections that were missing items, and those are exactly the gaps a presence check catches. Accuracy of the prose stays a review matter.
- [Adding `gofmt` could flag files formatted with a different Go version] → `GO_VERSION` is pinned and CI uses the same version, and only one file is flagged today.
