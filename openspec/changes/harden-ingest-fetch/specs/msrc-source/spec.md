# Spec Delta

## ADDED Requirements

### Requirement: Each MSRC record has a size budget
Each record of an MSRC file, counted with the whitespace before it, SHALL be at most 16 MiB, beside each file's own size limits. A record or a whitespace run past the budget SHALL fail the load with an error that names the file, the record number and "record too large", and the earlier MSRC rows SHALL be unchanged. This is new behaviour. (ADR-006, BR-004, 09-VALIDATION-PLAN.md trust boundaries, `add-msrc-module` D3)

#### Scenario: One huge record
- **GIVEN** MSRC data loaded earlier, and a vulnerability file under every file limit whose second record is a 17 MiB string
- **WHEN** the MSRC load runs
- **THEN** the load fails with an error naming the vulnerability file, record 2 and "record too large"
- **AND** every MSRC row is unchanged and the item is `unavailable` (TEST-011, MSRC case)

#### Scenario: Long whitespace run
- **GIVEN** a supersedence file with 17 MiB of whitespace between two records
- **WHEN** the MSRC load runs
- **THEN** the load fails with "record too large" and the earlier rows are kept

#### Scenario: Records under the budget
- **GIVEN** files whose largest record is under 16 MiB
- **WHEN** the MSRC load runs
- **THEN** the budget fails nothing, and the load's memory stays bounded by one record plus a write batch, not by the file

### Requirement: MSRC redirects stay on GitHub over HTTPS
The MSRC fetch SHALL follow a redirect only to `https` on the host the request was sent to: the GitHub API host for the ref, the raw content host for the files. A redirect to any other scheme or host SHALL fail the load without sending a request to the redirect target, and the earlier MSRC rows SHALL be unchanged. This is new behaviour. (ADR-006, 09-VALIDATION-PLAN.md trust boundaries)

#### Scenario: Redirect to plain HTTP
- **GIVEN** the raw content host answers a file request with a redirect to an `http` URL
- **WHEN** the MSRC load runs
- **THEN** the load fails with an error saying the redirect was refused, no request reaches the `http` URL, and the earlier rows are kept

#### Scenario: Redirect to another host
- **GIVEN** the GitHub API answers the ref request with a redirect to `https://example.com/`
- **WHEN** the MSRC load runs
- **THEN** the load fails with the redirect refused, and no request reaches `example.com`

#### Scenario: Redirect on the same host
- **GIVEN** the GitHub API answers the ref request with a redirect to another `https` path on the API host
- **WHEN** the MSRC load runs
- **THEN** the redirect is followed and the ref resolves
