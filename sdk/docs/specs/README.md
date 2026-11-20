# How specs are written

Every spec in this folder has the same layout, and every requirement is written in EARS (Easy Approach to Requirements Syntax), created by Alistair Mavin. The reference is the official guide at https://alistairmavin.com/ears/. ADR-0011 records the decision.

## Spec layout

1. **Purpose.** One paragraph.
2. **System names.** The names this spec's requirements use as the EARS system, each with one line saying what it is.
3. **Requirements.** EARS statements in a table with ID and verification (format below).
4. **Design.** Formats, tables, file layouts, commands. Requirements point at design sections; design never adds a requirement of its own.
5. **Open questions.** Items M0 or the owner must settle, if any.

Rules on what goes where:

- Observable behaviour of a tool, a generated artifact or a test suite is a requirement.
- Data formats, folder layouts and settings values are design.
- Process rules for people and agents (what not to edit, how to branch) live in `CLAUDE.md` and the ADRs, not in specs.

## EARS syntax

Generic form, with clauses always in this order:

```
While <precondition(s)>, when <trigger>, the <system name> shall <system response(s)>
```

A requirement has zero or more preconditions, zero or one trigger, exactly one system name, and one or more system responses.

| Pattern | Keyword | Template | Example from this project |
|---|---|---|---|
| Ubiquitous | none | The `<system>` shall `<response>` | The spec pipeline shall produce identical output for identical inputs. |
| State driven | While | While `<precondition>`, the `<system>` shall `<response>` | While `VULNFEED_URL` is unset, the example shall use `http://127.0.0.1:8080` as the base URL. |
| Event driven | When | When `<trigger>`, the `<system>` shall `<response>` | When `make spec` is run, the spec pipeline shall verify the SHA-256 of `spec/upstream/openapi.yaml` against `spec/spec.lock`. |
| Optional feature | Where | Where `<feature is included>`, the `<system>` shall `<response>` | Where a generator supports a user agent option, the generated SDK shall send `vulnfeed-sdk-<target>/<VERSION>` as its user agent. |
| Unwanted behaviour | If, then | If `<trigger>`, then the `<system>` shall `<response>` | If the caller requests a CVE ID that no feed contains, then the SDK under test shall raise a typed Problem with type `not-found`. |
| Complex | combination | While `<precondition>`, when `<trigger>`, the `<system>` shall `<response>` | While the OVAL feed is not loaded, when the caller requests an OVAL endpoint, the SDK under test shall raise a typed Problem with type `feed-not-loaded`. |

Use **If, then** only for unwanted situations: errors, failures, bad input. Normal behaviour uses **When** or **While**. A complex requirement can also combine a precondition with an unwanted trigger: `While <precondition>, if <trigger>, then the <system> shall <response>` (REL-012 is an example).

## House rules

These are this project's additions to EARS, not part of the official guide.

1. **One response per requirement** wherever it reads naturally. Split "shall do A and shall do B" into two IDs when A and B can fail separately.
2. **Only "shall".** No "should", "may", "must", "will" or "can" in a requirement statement.
3. **Testable responses.** Name the file, value, status code, exit code or output. No "fast", "robust", "user friendly", "as needed", "and/or", "etc.".
4. **System names come from the spec's System names section.** One name per requirement, written the same way every time. `make reqs-check` rejects names that are not listed.
5. **Keyword capitalization.** The first keyword starts with a capital letter (`While`, `When`, `Where`, `If`). A second keyword in a complex requirement is lower case (`while`, `when`).
6. **Every requirement has at least one verification entry**: a test, a CI job, a `make` target, or `Inspection` with what to inspect. `Inspection` is a last resort.
7. **No ellipses**, and backticks around file names, commands, values and identifiers.

## Requirement IDs

| Spec | Prefix | Range |
|---|---|---|
| SPEC-001 Spec pipeline | `SP` | `SP-001` onwards |
| SPEC-002 Generation and customization | `GEN` | `GEN-001` onwards |
| SPEC-003 Testing | `TST` | `TST-001` onwards; scenario requirements use the scenario ID |
| SPEC-004 API docs | `DOC` | `DOC-001` onwards |
| SPEC-005 Release tooling and CI | `REL` | `REL-001` onwards |

IDs are never reused. A removed requirement keeps its row with the statement struck through and a note pointing to the ADR or change that removed it.

Scenario requirements (SPEC-003 section 3.4) use the scenario ID from `test/scenarios.yaml` as their requirement ID, so one ID links the requirement, the scenario file and the tests that implement it.

## Requirement table format

```markdown
| ID | Requirement | Verified by |
|---|---|---|
| SP-020 | When `make spec` is run, the spec pipeline shall verify the SHA-256 of `spec/upstream/openapi.yaml` against `spec/spec.lock`. | `make spec`; sdktool test `TestLockVerify` |
```

## Checking

`make reqs-check` (sdktool `reqs-check`, SPEC-005) reads every table under a `Requirements` heading in `docs/specs/*.md` and every `requirement` field in `test/scenarios.yaml`, and fails when:

- an ID is duplicated or does not match its spec's prefix
- a statement does not match one of the six patterns above
- a statement uses a system name missing from that spec's System names section
- a statement contains a forbidden word from house rule 2 or 3
- the Verified by cell is empty

The check validates form, not meaning. A reviewer still reads every new requirement.
