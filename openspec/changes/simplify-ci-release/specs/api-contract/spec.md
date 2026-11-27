# Spec Delta

## MODIFIED Requirements

### Requirement: Committed spec is current
The repository SHALL commit both spec files, and `make check`, the local gate run before opening a pull request, SHALL regenerate them and fail on any difference. CI does not run this check (`simplify-ci-release`). (NFR-001, CON-006)

#### Scenario: Stale committed spec
- **WHEN** a change alters an operation but not the committed spec files, and `make check` runs
- **THEN** it fails and names the differing file (TEST-005)
