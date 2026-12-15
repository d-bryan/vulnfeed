# Requirements

The requirements of record: what the repo does, one file per capability (ADR-0021). Design lives in `docs/specs/SPEC-001` to `SPEC-005`, decisions in `docs/adr/`, and the design doc and plan for each piece of work in `docs/superpowers/`.

## How requirements change

- **Specs come first.** New or changed behaviour starts as an edit here, made in the same pull request as the behaviour, before its tests and code. The design doc (`docs/superpowers/specs/`) names the capabilities and requirements it adds, changes or removes; the plan (`docs/superpowers/plans/`) makes those edits its first tasks.
- **Requirements are not bent to fit code.** If an implementation cannot meet a requirement, stop, revise the design doc and the requirement with the owner, and add a superseding ADR when a decision changes.
- **A new capability** gets its own file and a row in the capability map below, in the pull request that creates it.
- Earlier changes were made as OpenSpec changes; they are in `docs/history/openspec/changes/`.

## Capability map

| Capability | What it covers | Design reference |
|---|---|---|
| [`ci-pipeline`](ci-pipeline.md) | When CI runs, what it always checks, what it never does | SPEC-005 section 4.5 |
| [`repo-tooling`](repo-tooling.md) | Output and error conventions of `sdktool` | SPEC-005 section 4.2 |
| [`spec-pinning`](spec-pinning.md) | Taking the server's spec from `../server/api/` (workspace intake), or pinning an old `d-bryan/vulnfeed` release for a historical rebuild | SPEC-001 section 4.1 |
| [`spec-subset-rules`](spec-subset-rules.md) | Rules a server spec must meet before it is accepted | SPEC-001 section 4.2 |
| [`spec-intake`](spec-intake.md) | The OpenAPI 3.0 document taken from the server, and its checks | SPEC-001 sections 4.3 to 4.7 |
| [`sdk-generation`](sdk-generation.md) | Generating the five SDKs and what they contain | SPEC-002 sections 4.1 to 4.5, 4.7 |
| [`sdk-build-gates`](sdk-build-gates.md) | Proving each SDK compiles and packages | SPEC-003 section 4.1 |
| [`contract-testing`](contract-testing.md) | SDKs against a mock of the 3.1 contract, and tolerance of added fields | SPEC-003 sections 4.2, 4.3, 4.3a |
| [`scenario-coverage`](scenario-coverage.md) | Every client scenario tested in every SDK | SPEC-003 sections 4.2, 4.5 |
| [`integration-testing`](integration-testing.md) | The generated dataset, the local stack, and how the suite runs | SPEC-003 sections 4.4, 4.4a |
| [`sdk-scenarios`](sdk-scenarios.md) | Client behaviour every SDK must show | SPEC-003 sections 4.5, 4.6 |
| [`sdk-examples`](sdk-examples.md) | The `kb-superseded` example programs | SPEC-003 section 4.7 |
| [`sdk-customization`](sdk-customization.md) | Shaping SDKs beyond generator defaults | SPEC-002 sections 4.4 to 4.6, 4.8 |
| [`api-docs`](api-docs.md) | HTML and AsciiDoc API reference | SPEC-004 |
| [`release-versioning`](release-versioning.md) | Version bump rules, the minimum for release-please's version | SPEC-005 section 4.4 |
| [`changelog`](changelog.md) | The release pull request's SDK lines and regeneration; release-please writes `CHANGELOG.md` (ADR-0027) | SPEC-005 section 4.3 |
| [`compatibility-table`](compatibility-table.md) | The README compatibility table | SPEC-005 section 4.4 |

## How requirements are written

Each file has a `# <capability>` title, a `## Purpose` of a sentence or two, and a `## Requirements` section:

```markdown
### Requirement: Upstream spec integrity
`make spec` SHALL use `spec/upstream/openapi.yaml` only when its SHA-256 matches `spec/spec.lock`.

#### Scenario: Edited upstream file stops the pipeline
- **GIVEN** `spec/upstream/openapi.yaml` was edited after `make pin`
- **WHEN** `make spec` is run
- **THEN** it exits non-zero before any check runs
- **AND** prints the expected and the actual hash
```

- **One behaviour per requirement**, one sentence with `SHALL` (or `SHALL NOT`), under 500 characters. Edge and error cases go into scenarios, not into more clauses.
- **Keywords mean what RFC 2119 says.** Write genuinely optional behaviour as a conditional `SHALL` ("Each SDK whose generator supports a user agent option SHALL send it").
- **Observable.** Name the make target, file, printed output, exit code or HTTP status. A tester who has never seen the code can tell whether it holds.
- **Behaviour, not implementation.** No test names, internal functions or library choices; those belong in the design doc, the plan and the SPEC design sections.
- **Scenarios with GIVEN, WHEN and THEN**, as bold list items, covering the normal case and every error case that matters. Titles state the case.
- **Names, not numbers.** Requirements and scenarios are identified by their titles.
- **File names, commands, values and identifiers** go in backticks.

### Client scenarios

[`sdk-scenarios.md`](sdk-scenarios.md) is the scenario list every SDK implements. `make scenarios-check` reads the `#### Scenario:` titles under its `## Requirements` heading and fails unless each title is matched in all five targets by a test carrying the marker `scenario: <exact scenario title>`. It also fails when the file is missing or holds no scenario. So:

- every scenario title in `sdk-scenarios.md` is unique;
- renaming a scenario means renaming its markers in `tests/` in the same pull request;
- a target that cannot behave the same writes the difference in `tests/README.md`; it never skips silently.

No other check parses these files; review keeps them in shape.
