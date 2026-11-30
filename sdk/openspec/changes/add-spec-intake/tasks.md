# Tasks

## 1. OpenAPI 3.0 validation

- [ ] 1.1 Write `tools/sdktool/internal/intake/validate_test.go` first (fake runner: Spectral `oas3-schema` errors become lines and a failure; a clean answer passes; scenario "Response without a description"), then `spec/rules/oas30.spectral.yaml` and `internal/intake` `Validate30` plus the `validate30` subcommand (design D2); verify with `go test ./internal/intake` and `build/sdktool validate30 --spectral-version 6.17.1` passing on the pinned file

## 2. Residual check

- [ ] 2.1 Write `tools/sdktool/internal/intake/check30_test.go` first with fixtures under `tools/sdktool/testdata/check30/`: the pinned-style clean document passes; `openapi: 3.1.0`, a type list (scenario "Leftover type list"), `const`, a schema-level `examples` array and a numeric `exclusiveMinimum` each give one finding with its JSON Pointer; a property named `const` is not reported; output is reproducible; then `Check30` and the `check30` subcommand (design D3); verify with `go test ./internal/intake`

## 3. Parity check

- [ ] 3.1 Write `tools/sdktool/internal/intake/parity_test.go` first: identical operations pass; an operation present only in the 3.1 file is reported with its JSON Pointer (scenario "Operation in one file only"); a differing parameter, tag, response code or schema name is reported; a type list against `nullable: true` is not (scenario "Converted schema bodies are accepted"); then `Parity` and the `parity` subcommand (design D4); verify with `go test ./internal/intake`

## 4. Derived file

- [ ] 4.1 Write `tools/sdktool/internal/intake/derive_test.go` first: the derived file starts with the two header lines naming `make spec`, `d-bryan/vulnfeed`, the tag and the upstream hash (scenario "Header after intake"), the rest is byte identical to the upstream file (scenario "Body unchanged"), and two runs are byte identical; then `Derive` and the `derive` subcommand (design D5); verify with `go test ./internal/intake`

## 5. Pipeline and documentation

- [ ] 5.1 Extend `make spec` to `lock verify`, `validate30`, `check30`, `parity`, `derive` (design D1), run it to create `spec/derived/openapi-3.0.yaml`, and add a `repocheck` test that the `spec` recipe runs those five subcommands in that order; verify with `make spec` and `go test ./repocheck`
- [ ] 5.2 Update SPEC-005 4.2 (`validate30`, `derive` rows) and `docs/PROJECT_STRUCTURE.md` (`spec/rules/oas30.spectral.yaml`); verify with `openspec validate --all --strict`

## 6. Final checks

- [ ] 6.1 Run `openspec validate add-spec-intake --strict` and `make check`; verify both exit zero and `git status --porcelain` is empty afterwards

## Workflow follow-up

- Run `/opsx:verify add-spec-intake`, then archive with `/opsx:archive add-spec-intake` (capability `spec-intake` moves to `openspec/specs/`).
- The owner approves before the branch is merged into `master`.
