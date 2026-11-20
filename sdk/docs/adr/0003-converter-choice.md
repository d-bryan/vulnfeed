# ADR-0003: Converter: openapi-down-convert pinned, own converter as fallback

- Status: Accepted, to be confirmed by M0
- Date: 2026-11-20

## Context

ADR-0002 needs a 3.1 to 3.0 converter that runs offline in CI and gives the same output every time.

`@apiture/openapi-down-convert` is the common choice. Its README warns that it only supports the OAS 3.1 features that the Apiture APIs use. The latest npm release is 0.14.2, published about three years before this ADR.

## Options

**A. `@apiture/openapi-down-convert`, pinned to 0.14.2.** Quick to adopt. Unmaintained risk, and its feature coverage is narrow.

**B. Own converter in `tools/sdktool` (Go).** Covers exactly the constructs the vulnfeed spec uses (SPEC-001 section 4.3), with golden tests. More work, and good evidence of engineering.

## Decision

Start with A, behind the `make spec` target, so callers never invoke it directly.

Switch to B if M0 finds any of these:

- A construct in the current server spec that the tool converts wrongly or drops without trace.
- Output that differs between two runs on the same input.
- A conversion the residual check in `make spec` flags.

If B is chosen, record it in a new ADR that supersedes this one.

## Consequences

- `make spec` hides which converter runs, so switching changes one Makefile variable and the tool, nothing else.
- The residual check and the loss report run on the output regardless of which converter produced it.
