# Tasks

## 1. Link check on the rendered AsciiDoc reference

- [x] 1.1 Add `TestDocsCheckReportsADanglingAsciiDocLink` to `tools/sdktool/main_test.go` (scenario "Dangling AsciiDoc cross-reference"): a clean HTML page and a rendered page with `href="#string"` and no such id make `docs-check` exit 1, print the link `#string` and name the rendered file; verify it fails with `cd tools/sdktool && go test -run TestDocsCheck .`
- [x] 1.2 Run the anchor check on the rendered page in `docsCheckCmd` (`tools/sdktool/main.go`, design D2) and update its comment; verify with `cd tools/sdktool && go test -run TestDocsCheck .`
- [x] 1.3 Confirm the check catches today's reference: `make docs` exits non-zero and prints `#string` and `#String` for `build/docs/asciidoc.html`

## 2. Template override

- [x] 2.1 Add `TestAsciiDocReferenceDoesNotCrossReferencePrimitives` to `tools/sdktool/repocheck/docs_test.go` (scenario "Primitive types are not cross-referenced"): `docs/api/asciidoc/index.adoc` contains `List of string` and no `<<string>>` or `<<String>>`; verify it fails with `cd tools/sdktool && go test -run TestAsciiDoc ./repocheck`
- [x] 2.2 Copy `model.mustache` from the pinned openapi-generator image (`author template -g asciidoc`) to `templates/docs-asciidoc/model.mustache` and change line 23 only, linking a type only when it is a `$ref` (design D1); verify with `diff` against the stock file showing one changed line
- [x] 2.3 Set `templateDir: templates/docs-asciidoc` in `config/docs-asciidoc.yaml`; verify with `make docs`, which now passes
- [x] 2.4 Confirm the regenerated `docs/api/asciidoc/index.adoc` changes on exactly the 23 lines that carried `<<string>>` or `<<String>>` (`git diff --stat` and `git diff -U0`), and that `docs/api/html/` is unchanged; verify 2.1 passes with `cd tools/sdktool && go test ./repocheck`

## 3. Design documents

- [x] 3.1 Add the first row of the template override register in `docs/specs/SPEC-002` section 4.8 (target, path, upstream version 7.25.0, reason, requirement and tests); verify by reading the section
- [x] 3.2 Update `docs/specs/SPEC-004` section 4.1 (`templateDir` of `asciidoc`) and section 4.3 (`docs-check` checks the rendered AsciiDoc links too); verify by reading the sections
- [x] 3.3 Name `templates/docs-asciidoc/` in `docs/PROJECT_STRUCTURE.md`; verify with `grep -n docs-asciidoc docs/PROJECT_STRUCTURE.md`

## 4. Integration checks

- [x] 4.1 `openspec validate fix-asciidoc-xrefs --strict` and `openspec validate --all --strict` pass
- [x] 4.2 `make check` passes, and `git status --porcelain` shows no change after it (regeneration leaves the tree clean)

## Workflow follow-up

- Run `/opsx:verify fix-asciidoc-xrefs`, then archive the change on this branch.
- The owner approves before the branch is merged into `master`.
