# Design

## Context

`add-ci-foundation` is archived: the `Makefile` with `CHECK_TARGETS`, `ci.yml` whose jobs only call `make`, `tools/versions.env`, and `sdktool` with its `cli` conventions, `drift` and `workflow-lint`. Motivation and scope: `proposal.md`. Requirements: `specs/spec-pinning/spec.md` and `specs/spec-subset-rules/spec.md`. Durable design: SPEC-001 sections 4.1 (lock shape, local pin) and 4.2 (subset ruleset); ADR-0014, ADR-0015; `docs/m0-findings.md` (Spectral and `vulnfeed` v0.1.0 facts).

Facts this design rests on, checked on 2026-11-30:

- `gh` is logged in with `repo` scope; `d-bryan/vulnfeed` has release `v0.1.0`, whose assets do not include the spec files.
- `ghcr.io/d-bryan/vulnfeed` and `vulnfeed-ingest` are private; `podman login ghcr.io` is in place locally. `skopeo` is not installed, and `podman manifest inspect` prints re-serialised JSON, not the manifest digest.
- Spectral CLI 6.17.1 with only `spectral:oas` reports on `vulnfeed` v0.1.0: `operation-tag-defined` 16 times, `info-description`, `info-contact` (all warnings).
- oasdiff v1.41.0, image `docker.io/tufin/oasdiff@sha256:ea90f31bc5f17979c2774d8ae4205f3a280e7329c081464b23aa76e0769f340e`.

## Goals / Non-Goals

**Goals:**
- `make pin` that either completes every step or changes no committed file.
- Every requirement and scenario testable without the network, by putting `gh`, `git`, the container engine and Spectral behind one command-runner seam.
- A real pin of `vulnfeed` `v0.1.0` at the end, so `add-spec-intake` starts from committed `spec/upstream/` files and a lock.

**Non-Goals:**
- Converting, validating or deriving the 3.0 file (`add-spec-intake`). This change's `make spec` only checks hashes (D6).
- `make fixtures` (`add-integration-testing`); the role files are only copied and hashed here.
- Reading spec files from release assets; the release has none (SPEC-001 4.1). When it does, a later change can prefer them.

## Decisions

### D1. `sdktool pin` orchestrates; the Makefile only wraps it

```make
pin:
	$(SDKTOOL) pin --tag $(TAG) $(if $(SERVER_REPO),--server-repo $(SERVER_REPO)) --engine $(ENGINE)
	$(MAKE) spec
```

`sdktool pin` runs, in order: read the files (D2); check `info.version` against the tag; run the subset rules (D4); read image digests or IDs (D3); compute the breaking change report and changelog entry when a previous `spec/upstream/openapi.yaml` exists (D5); then commit the result (D7). `make pin` runs `make spec` only after `sdktool pin` succeeded, and its exit code is `make spec`'s ("Pin runs the spec pipeline").

Alternative: a shell script per step in the Makefile. Rejected: atomicity, error naming and testing are far easier in one Go program with the `cli` conventions.

### D2. Two sources behind one interface

```go
type Source interface {
    Commit(tag string) (string, error)       // 40 hex
    File(tag, path string) ([]byte, error)    // file content at the tagged commit
}
```

- `release`: `gh release view <tag> -R d-bryan/vulnfeed` must succeed (else "Unknown release tag", or "Tag without a release" when `gh api repos/d-bryan/vulnfeed/git/ref/tags/<tag>` exists); commit from `gh api repos/d-bryan/vulnfeed/commits/<tag> --jq .sha`; files from `gh api -H 'Accept: application/vnd.github.raw' repos/d-bryan/vulnfeed/contents/<path>?ref=<tag>`.
- `local`: `git -C <path> rev-parse --git-dir` must succeed (else "Path is not a git repository"); commit from `git -C <path> rev-parse <tag>^{commit}`; files from `git -C <path> show <tag>:<path>`, which ignores uncommitted edits by construction.

Files read: `api/openapi.yaml`, `api/openapi-3.0.yaml`, `deploy/initdb/10-roles.sh`, `deploy/sql/roles.sql`. A missing one fails and names it ("Role file missing at the tag").

### D3. Image digests by pull, local image IDs by inspect

- Release: `<engine> pull --quiet <image>:<version>` for `ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest` (`<version>` is the tag without `v`), then `<engine> image inspect --format '{{index .RepoDigests 0}}'`, keeping the `sha256:` part. Pull errors are classified by their text: `unauthorized` or `authentication required` gives the login failure ("No registry login for private images", naming `ghcr.io` and `podman login ghcr.io`); `manifest unknown` or `not found` gives "Image missing for the tag". The images are needed locally by `make fixtures` later anyway, so pulling is not wasted.
- Local: `<engine> image inspect --format '{{.Id}}'` for `SERVER_IMAGE` and `SERVER_INGEST_IMAGE`; a missing image is left out of the lock with one printed line ("Local ingest image missing").

Alternative: the registry HTTP API with credentials read from the container auth file. More code, and it duplicates the engine's credential handling.

### D4. Subset rules: Spectral with custom functions, severity error

`spec/rules/.spectral.yaml` extends `spectral:oas`, turns off `openapi-tags`, `operation-tag-defined`, `info-description` and `info-contact` (SPEC-001 4.2), and adds one rule per requirement of `spec-subset-rules`, each `severity: error`, each with `resolved: false` where `$ref` must be seen unresolved (named schemas, problem responses). Logic lives in `spec/rules/functions/*.js`, one function per rule:

| Rule | Function |
|---|---|
| `vf-one-tag` | exactly one tag, from `cve`, `cpe`, `oval`, `msrc`, `meta` |
| `vf-operation-id` | present, `^[a-z][a-zA-Z0-9]*$`, unique; a duplicate reports every operation that shares the id |
| `vf-named-schemas` | request and response media type schemas are a `$ref` to `#/components/schemas/` |
| `vf-named-enums` | no `enum` outside `components/schemas` |
| `vf-camel-path-params` | path parameter names match `^[a-z][a-z0-9]*([A-Z][a-z0-9]+)*$` (so `cveID` fails); the message suggests the camel form (`cveId`) |
| `vf-problem-responses` | every 4xx, 5xx and `default` response has exactly `application/problem+json` with `$ref: '#/components/schemas/ErrorModel'` |
| `vf-nullable-type-lists` | no `oneOf` or `anyOf` with a `{type: 'null'}` member |
| `vf-supported-keywords` | none of the keywords in SPEC-001 4.2, and no `$ref` sibling other than `description` and `summary` |

`sdktool pin` runs `npx --yes @stoplight/spectral-cli@$(SPECTRAL_VERSION) lint -r spec/rules/.spectral.yaml -f json --fail-severity error <file>`, prints every error as `<rule>: <JSON Pointer>: <message>` and every warning as-is, and rejects the pin only on errors ("Warnings alone do not reject").

Tests: `spec/rules/testdata/base.yaml` is a valid minimal 3.1 document; one fixture per rule breaks it exactly once. A Go test with build tag `spectral` (`tools/sdktool/internal/subset/rules_spectral_test.go`) lints every fixture and asserts exactly one error, with that rule's code, plus no error on the pinned `spec/upstream/openapi.yaml`. It runs from `make rules-check`, which needs Node, so it is not part of `sdktool-check`.

### D5. oasdiff for breaking changes and the changelog

When a previous `spec/upstream/openapi.yaml` exists, `sdktool pin` runs the pinned oasdiff image twice with both files mounted read-only: `breaking <old> <new>` into `build/breaking.txt`, and `changelog <old> <new> --format markdown` into the changelog. `CHANGELOG.md` gets, under `## Unreleased` (created with `# Changelog` if the file is missing), a block `### API changes (server <new tag>, from <old tag>)` followed by oasdiff's Markdown. A first pin writes neither ("First pin").

### D6. `make spec` in this change: hash check only

`make spec` runs `sdktool lock verify`: every file the lock names (`openapi`, `openapi30`, both `roles` entries) exists and matches its SHA-256; a mismatch names the file and prints both hashes. `add-spec-intake` extends `make spec` with its checks and the derived file. This resolves the ordering between "Pin runs the spec pipeline" here and the pipeline itself in the next change.

### D7. Atomic commit of a pin

Everything is written under `build/pin/` first: the four files, the new lock, the new `CHANGELOG.md`. Only when every check passed does `sdktool pin` rename them into `spec/upstream/`, `spec/upstream/roles/`, `spec/spec.lock` and `CHANGELOG.md`, the lock last. A failure before that point leaves every committed file unchanged ("Rejected spec changes nothing", and the "changes no committed file" clauses). `build/breaking.txt` is outside the commit set: it is scratch output.

### D8. The lock: one Go type, deterministic YAML

`internal/lock` defines the lock as a Go struct whose field order is the order of SPEC-001 4.1, written with `yaml.v3` (two-space indent, hashes quoted) and read back the same way. `pinned_at` is the UTC date. `lock write` is internal to `pin`; `lock verify` (D6) and `lock source` (D9) are subcommands.

### D9. Local pins refused in CI

`sdktool lock source` prints the source and tag; with `CI=true` it fails on `source: local` ("Local lock in CI"), and passes otherwise. It is part of `make spec-check` (D10). A missing lock passes, so the check works before the first pin.

### D10. Checks and CI

`CHECK_TARGETS := openspec-check sdktool-check spec-check`, with `spec-check` running `rules-check`, `lock-source`, `spec`, then `sdktool drift spec CHANGELOG.md`. A new CI job `spec` (`needs` nothing; Node and Go set up from `tools/versions.env`) calls `make spec-check`. `tools/versions.env` gains `SPECTRAL_VERSION=6.17.1`, `OASDIFF_IMAGE=docker.io/tufin/oasdiff:v1.41.0` and `OASDIFF_DIGEST=sha256:ea90f31bc5f17979c2774d8ae4205f3a280e7329c081464b23aa76e0769f340e`.

### D11. Command runner seam

`internal/run` defines `type Runner interface { Run(name string, args []string) ([]byte, error) }`; the real one execs, tests use a fake keyed on the command line. `internal/pin` takes a `Runner` and a repo root, so tests drive every scenario against a temporary repository, a temporary local server repository (built with real `git`), and fake `gh`, engine and Spectral answers.

## Risks / Trade-offs

- [Spectral's `--fail-severity` and JSON output change between versions] → pinned by `SPECTRAL_VERSION`; the rules-check fixtures catch a behaviour change on upgrade.
- [Pulling both images on every release pin takes time and disk] → once per pin, and `make fixtures` needs them anyway.
- [Classifying pull errors by message text] → the classifier is a small table with a test per message; an unknown error falls through as the raw engine message naming the image, which still fails safely.
- [`gh api` file reads hit rate limits] → four calls per pin; irrelevant at this scale.
- [The real `v0.1.0` pin needs network and a ghcr login] → the last task, run locally; CI never pins.

## Migration Plan

None. The first `make pin TAG=v0.1.0` creates `spec/spec.lock` and `spec/upstream/`.
