# ADR-003: Own versioned DTOs

- Status: Accepted
- Date: 2026-11-24
- Requirement IDs: NFR-001, NFR-002, BR-001, BR-002, FR-001, FR-002, FR-007, FR-009
- Supersedes: none

## Context

The upstream models are GORM structs with no `json` field names, so they serialize in PascalCase. They also carry database IDs and foreign keys, and they change between pre-1.0 releases; go-cpe merged a breaking `!` commit on 2026-11-13 [explicit, from code]. Five SDKs are generated from the spec.

## Decision drivers

- The SDKs must not change when upstream changes.
- The contract should be documented and in camelCase.

## Options considered

1. Own DTOs plus one mapper per source.
2. Register the upstream structs directly as Huma schemas.

## Decision and rationale

Option 1, chosen explicitly in review. DTOs are camelCase, documented, and uniquely named across the API (`CveReference`, `OvalReference`), because Huma names schemas after the Go type. `info.version` follows semver and is bumped by hand.

## Consequences

- Positive: upstream churn stops at the mapper; the SDKs stay stable; field docs end up in the SDKs.
- Negative: one mapper per source to maintain.
- New risks: a mapper silently dropping a new upstream field. Golden tests catch changed fields; new fields need a review on each bump. Mitigation, from the CVE module on (`add-cve-module` D9): a field-coverage test walks each upstream record type and fails on any field that is neither mapped nor omitted with a reason, so a bump that adds or removes a field fails until someone classifies it (`internal/source/cve/coverage_test.go`).
- Enforcement (2026-11-26, `lift-shared-module-code` D7): upstream types cannot leave their module through an import. `internal/archtest` (TEST-010) and depguard reject any import of `github.com/vulsio/…` or `gorm.io/…` in a non-test file outside `internal/source/<x>`, under `cmd/` and every shared package alike.

## Validation and reversal trigger

- Mapper golden tests (TEST-008); the CI spec diff (TEST-005).
- No reversal is expected: this is what keeps the SDKs stable.
