# Tasks

## 1. Generation

- [x] 1.1 Write `tools/sdktool/internal/genconfig/genconfig_test.go` cases first: `docs-html2` and `docs-asciidoc` merge `config/common.yaml` and their own file only, with no operation filter (design D1); then the code; verify with `go test ./internal/genconfig`
- [ ] 1.2 Add `config/docs-html2.yaml` and `config/docs-asciidoc.yaml` (SPEC-004 section 4.1), the asciidoctor image and digest in `tools/versions.env`, the five handwritten sections under `docs/asciidoc/includes/` (design D5), and `make docs` generating both references (design D2); verify with `make docs` that `docs/api/html/index.html` and `docs/api/asciidoc/index.adoc` exist (scenario "Both formats written")

## 2. Checks

- [ ] 2.1 Write `tools/sdktool/internal/docscheck/docscheck_test.go` first: a link to a missing anchor fails and prints the link (scenario "Dangling anchor"), a rendered document lacking a section title fails naming it, a complete one passes; then `sdktool docs-check` (design D4); verify with `go test ./internal/docscheck`
- [ ] 2.2 Add the render check and `docs-check` to `make docs` (design D3, D4); verify `make docs` passes, and in a scratch copy that deleting `paging.adoc` makes it fail printing the warning (scenario "Missing include file") and that the rendered output holds all five titles (scenario "Rendered sections")
- [ ] 2.3 Write `tools/sdktool/repocheck/docs_test.go` first: both references contain `/healthz`, `/readyz` and the pinned release version (scenarios "Probe endpoints documented", "Both formats written"); verify with `go test ./repocheck`

## 3. Make, CI and documentation

- [ ] 3.1 Add `docs-check` to `CHECK_TARGETS` and CI job `docs` (design D6); verify with `go test ./repocheck`, `sdktool workflow-lint`, and that a hand edit under `docs/api/` makes `make docs-check` fail with the diff (scenario "Stale reference")
- [ ] 3.2 Update `README.md` (where the references are, how to render the AsciiDoc with its includes), SPEC-004 sections 4.1 to 4.3 where design D1 to D4 settled them, and `docs/PROJECT_STRUCTURE.md`; verify with `openspec validate --all --strict`

## 4. Final checks

- [ ] 4.1 Run `openspec validate add-api-docs --strict`, `openspec validate --all --strict` and `make check`, and confirm `git status --porcelain` is empty afterwards

## Workflow follow-up

- Verify the change, archive it, run `make check`, and ask the owner to approve the merge into `master`.
