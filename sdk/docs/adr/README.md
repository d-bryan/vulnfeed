# Architecture Decision Records

Each ADR records one decision, the options considered, and the consequences. ADRs are not edited after acceptance. A changed decision gets a new ADR that supersedes the old one, and the old one's status changes to `Superseded by ADR-NNNN`.

| ADR | Decision | Status |
|---|---|---|
| [0001](0001-separate-repo-pinned-to-a-server-release.md) | Separate SDK repo, pinned to one server release | Accepted |
| [0002](0002-generate-from-a-converted-openapi-3-0-document.md) | Generate from an OpenAPI 3.0 document converted down from the 3.1 source | Accepted |
| [0003](0003-converter-choice.md) | Converter: openapi-down-convert pinned, own converter as fallback | Accepted, to be confirmed by M0 |
| [0004](0004-pinned-generator-in-a-container.md) | openapi-generator 7.25.0, run from its container image pinned by digest | Accepted |
| [0005](0005-commit-generated-output-with-drift-checks.md) | Commit generated output, and fail CI on drift | Accepted |
| [0006](0006-language-targets.md) | Five SDK targets | Accepted |
| [0007](0007-customization-order-of-preference.md) | Customization order of preference | Accepted |
| [0008](0008-test-layers.md) | Two test layers: contract tests against Prism, integration tests against a fixture stack | Accepted, amended by ADR-0013 |
| [0009](0009-documentation-outputs.md) | API reference docs in HTML and AsciiDoc only | Accepted |
| [0010](0010-no-publishing-versioning-and-changelog.md) | No package publishing; generated versioning, changelog and compatibility table | Accepted |
| [0011](0011-requirements-in-ears.md) | Write spec requirements in EARS | Superseded by ADR-0013 |
| [0012](0012-openspec-for-requirements-and-changes.md) | OpenSpec holds the requirements of record and drives each change | Superseded by ADR-0013 |
| [0013](0013-openspec-native-requirements.md) | OpenSpec native requirements, with the milestone plan written as changes | Accepted |
| [0014](0014-local-pin-mode-for-development.md) | Local pin mode for development, amending ADR-0001 | Proposed |

New ADRs use the next number and the same headings: Context, Options (when there were real alternatives), Decision, Consequences.
