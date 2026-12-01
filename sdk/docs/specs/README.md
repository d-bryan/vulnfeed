# Specs, design and OpenSpec

Requirements in this repo are managed with OpenSpec (`openspec/`, schema `spec-driven`) and written the way OpenSpec's guide "Writing Good Specs" recommends. ADR-0013 records the decision.

## Where things live

| Path | Holds | Changed by |
|---|---|---|
| `openspec/changes/<change>/` | A planned or active change: `proposal.md`, delta `specs/`, then `design.md` and `tasks.md` | The `/opsx` workflows |
| `openspec/specs/<capability>/spec.md` | Requirements of record for behaviour that has shipped | Archiving a change. Only `## Purpose` may be edited directly. |
| `openspec/changes/archive/` | Finished changes | `/opsx:archive` |
| `openspec/config.yaml` | Project context, per artifact rules, apply and archive guidance | People, by review |
| `docs/specs/SPEC-001` to `SPEC-005` | Durable design: formats, layouts, settings, tool choices. No requirements. | People, by review |
| `docs/adr/` | Decisions | New ADRs only; old ones are superseded, never edited |

## Milestone changes

The milestone plan was written as OpenSpec changes and built in this order, each assuming the earlier ones archived. All nine are archived under `openspec/changes/archive/`.

| Order | Change | Milestone | Creates capabilities |
|---|---|---|---|
| 1 | `add-ci-foundation` | M1 | `ci-pipeline`, `repo-tooling` |
| 2 | `add-spec-pinning` | M1 | `spec-pinning`, `spec-subset-rules` |
| 3 | `add-spec-intake` | M1 | `spec-intake` |
| 4 | `add-sdk-generation` | M2 | `sdk-generation`, `sdk-build-gates` |
| 5 | `add-contract-testing` | M3 | `contract-testing`, `scenario-coverage` |
| 6 | `add-integration-testing` | M3b | `integration-testing`, `sdk-scenarios`, `sdk-examples` |
| 7 | `add-sdk-customization` | M4 | `sdk-customization` |
| 8 | `add-api-docs` | M5 | `api-docs` |
| 9 | `add-release-tooling` | M6 | `release-versioning`, `changelog`, `compatibility-table` |

## Follow-up changes

Changes made after M6, in the order they were archived. Each modifies capabilities that a milestone change created; none creates one. Add a row when a change is archived.

| Archived | Change | Follows | Modifies capabilities |
|---|---|---|---|
| 2026-12-01 | `fix-asciidoc-xrefs` | M5 | `api-docs` |
| 2026-12-01 | `add-staging-branch` | M1 | `ci-pipeline` |
| 2026-12-01 | `switch-to-pnpm` | M2 | `sdk-build-gates` |
| 2026-12-01 | `fix-drift-review-high` | M1 | `repo-tooling` |
| 2026-12-01 | `fix-drift-review-medium-docs` | M6 | `repo-tooling` |
| 2026-12-01 | `fix-drift-review-medium-tests` | M3, M3b, M6 | `integration-testing`, `changelog` |
| 2026-12-01 | `fix-multiarch-image-pins` | M1 | `repo-tooling` |

Each capability is created by exactly one change. New behaviour for an existing capability goes in a later change as a MODIFIED or ADDED delta against the archived spec.

## Capability map

| Capability | What it covers | Design reference |
|---|---|---|
| `ci-pipeline` | When CI runs, what it always checks, what it never does | SPEC-005 section 4.5 |
| `repo-tooling` | Output and error conventions of `sdktool` | SPEC-005 section 4.2 |
| `spec-pinning` | Pinning a `d-bryan/vulnfeed` release, or a local server tag for development | SPEC-001 section 4.1 |
| `spec-subset-rules` | Rules a server spec must meet before it is accepted | SPEC-001 section 4.2 |
| `spec-intake` | The OpenAPI 3.0 document taken from the server, and its checks | SPEC-001 sections 4.3 to 4.7 |
| `sdk-generation` | Generating the five SDKs and what they contain | SPEC-002 sections 4.1 to 4.5, 4.7 |
| `sdk-build-gates` | Proving each SDK compiles and packages | SPEC-003 section 4.1 |
| `contract-testing` | SDKs against a mock of the 3.1 contract, and tolerance of added fields | SPEC-003 sections 4.2, 4.3, 4.3a |
| `scenario-coverage` | Every client scenario tested in every SDK | SPEC-003 sections 4.2, 4.5 |
| `integration-testing` | The local fixture snapshot and stack, and how the suite runs | SPEC-003 sections 4.4, 4.4a |
| `sdk-scenarios` | Client behaviour every SDK must show | SPEC-003 sections 4.5, 4.6 |
| `sdk-examples` | The `kb-superseded` example programs | SPEC-003 section 4.7 |
| `sdk-customization` | Shaping SDKs beyond generator defaults | SPEC-002 sections 4.4 to 4.6, 4.8 |
| `api-docs` | HTML and AsciiDoc API reference | SPEC-004 |
| `release-versioning` | Version bump rules | SPEC-005 section 4.1 |
| `changelog` | Generated changelog and release preparation | SPEC-005 section 4.3 |
| `compatibility-table` | The README compatibility table | SPEC-005 section 4.4 |

A new capability gets a row here in the change that creates it.

## How requirements are written

OpenSpec's format, as its `spec-driven` schema and "Writing Good Specs" guide describe it, plus this repo's rules from `openspec/config.yaml`:

```markdown
### Requirement: Upstream spec integrity
`make spec` SHALL use `spec/upstream/openapi.yaml` only when its SHA-256 matches `spec/spec.lock`.

#### Scenario: Edited upstream file stops the pipeline
- **GIVEN** `spec/upstream/openapi.yaml` was edited after `make pin`
- **WHEN** `make spec` is run
- **THEN** it exits non-zero before any check runs
- **AND** prints the expected and the actual hash
```

- **One behaviour per requirement**, one sentence with `SHALL` (or `SHALL NOT`). Edge and error cases go into scenarios, not into more clauses.
- **Keywords mean what RFC 2119 says.** `SHALL` and `MUST` are hard requirements and the default. Under `openspec validate --strict`, every requirement needs one of them, so a genuinely optional behaviour is written as a conditional `SHALL` ("Each SDK whose generator supports a user agent option SHALL send it").
- **Observable.** Name the make target, file, printed output, exit code or HTTP status. A tester who has never seen the code can tell whether it holds.
- **Behaviour, not implementation.** No test names, internal functions or library choices; those belong in `design.md`, `tasks.md` and the SPEC design sections.
- **Scenarios with GIVEN, WHEN and THEN**, as bold list items, covering the normal case and every error case that matters. Titles state the case.
- **Descriptions under 500 characters.** New capabilities start their delta with `## Purpose` of at least 50 characters.
- **Scenario titles in `sdk-scenarios` are unique**, because each SDK's test is matched to its scenario by title (`scenario: <exact scenario title>`).

Requirements have names, not numbers. A renamed requirement uses `## RENAMED Requirements`; a changed one is copied whole under `## MODIFIED Requirements`; a removed one goes under `## REMOVED Requirements` with its Reason and Migration.

## Checks

| Check | Where it runs |
|---|---|
| `openspec validate --all --strict` | CI job `openspec`, `make check` |
| `openspec validate --archived` | CI job `openspec`, `make check` |
| `/opsx:verify` | Before every archive |
| `make scenarios-check` | CI job `scenarios`, `make check` (from change 5) |
