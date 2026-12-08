# Spec Delta

## ADDED Requirements

### Requirement: No ignored file is tracked
`make check` SHALL fail and name the file when git tracks a file that `.gitignore` ignores.

#### Scenario: Committed bytecode
- **GIVEN** a tracked `tests/python/__pycache__/test_problem.cpython-313-pytest-9.2.0.pyc` while `.gitignore` ignores `__pycache__/`
- **WHEN** `make check` is run
- **THEN** it fails and names that file

#### Scenario: Clean index
- **GIVEN** no tracked file matches `.gitignore`
- **WHEN** `make check` is run
- **THEN** this check passes
