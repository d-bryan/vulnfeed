# Tasks

Applies after `untrack-spikes-generate-licences` (`make licences`). Commit messages start with `add-goreleaser:`.

## 1. Version command

- [x] 1.1 Spec "Version reports the build": a table test of the object builder with a tagged, a dirty and a VCS-less `debug.BuildInfo`, and a CLI test that `vulnfeed version` exits 0 with no config or database and prints one JSON object; see them fail.
- [x] 1.2 `cmd/vulnfeed/version.go` (D3); the tests pass; the "Subcommands are listed" test names `version`. Verify: `go build -o bin/vulnfeed ./cmd/vulnfeed && bin/vulnfeed version` prints a revision and the four upstreams.

## 2. Release build

- [ ] 2.1 Pin goreleaser v2.20.3 in `tools/goreleaser/go.mod` (D1). Verify: `go list -m` prints v2.20.3; `goreleaser --version` runs.
- [ ] 2.2 `.goreleaser.yml` (D2), `make release-check`, `make release-snapshot`, `dist/` in `.gitignore` (D4). Verify: `make release-check` passes; `make release-snapshot` writes six archives (four `tar.gz`, two `zip`) and `checksums.txt`; `cd dist && shasum -a 256 -c checksums.txt` reports OK for each; an archive holds `vulnfeed`, `LICENSE`, `README.md` and `licences/`; the host's binary from `dist/` prints its version.

## 3. Documentation

- [ ] 3.1 `README.md` (building release archives; Linux as the supported runtime) and `CLAUDE.md` (repository map, commands). Verify: each command runs as written.

## 4. Final checks

- [ ] 4.1 Lint, `go test ./...`, `make check`, `openspec validate --all --strict`.

## Workflow follow-up

- Archive (syncing the `service-cli` delta); the hook scaffolds `sync-docs-add-goreleaser`.
