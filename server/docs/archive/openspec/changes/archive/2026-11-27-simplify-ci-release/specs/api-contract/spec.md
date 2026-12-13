# Spec Delta

## MODIFIED Requirements

### Requirement: Committed spec is current
The repository SHALL commit both spec files. CI SHALL regenerate them on every pull request into `staging` and every push to `staging` and `master`, and on every version tag, and fail on any difference; `make check` SHALL do the same locally. Neither needs a database. (NFR-001, CON-006)

#### Scenario: Stale committed spec
- **WHEN** a pull request into `staging` changes an operation but not the committed spec files
- **THEN** the CI spec-diff job fails and names the differing file (TEST-005)

#### Scenario: Stale spec caught locally
- **WHEN** a change alters an operation but not the committed spec files, and `make check` runs
- **THEN** it fails and names the differing file
