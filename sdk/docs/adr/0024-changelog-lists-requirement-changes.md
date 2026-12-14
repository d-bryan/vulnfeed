# ADR-0024: The changelog lists requirement changes, amending ADR-0010

- Status: Superseded by ADR-0027
- Date: 2026-12-11
- Amends: ADR-0010 (adds a third generated source to `CHANGELOG.md`)

## Context

ADR-0010 makes `CHANGELOG.md` fully generated: `oasdiff changelog` between the old and new pinned spec, plus Tooling lines from changes to `tools/versions.env` and `spec/spec.lock`. "Nobody writes changelog text by hand." Every change the SDK has shipped so far fits one of those sources: a re-pin, a tool upgrade or an image digest.

SDK 0.1.4 (SDK-13) is the first release whose only change is none of those. It fixes the Go SDK's error text with a template override (`templates/go/client.mustache`, SPEC-002 section 4.8): the pinned spec, `tools/versions.env` and `spec/spec.lock` are all unchanged. `make release-prep VERSION=0.1.4` would therefore write `## 0.1.4 - <date>` with the single line "No changes since the previous release.", and the GitHub Release (workflow `release`, which publishes that section) would say the same. The work order asks that the 0.1.4 section name the Go fix, and ADR-0010 has no way to do that without writing changelog text by hand.

Every behaviour change in this repo already starts as a requirement edit in `docs/requirements/` ("Specs come first", ADR-0021), reviewed in the same pull request. SDK-13 adds the requirement "Readable Go error text" to capability `sdk-customization`.

## Options

1. **Keep ADR-0010 as it is.** 0.1.4's section reads "No changes since the previous release."; the fix is named only in the commit, `tests/README.md` and the register. The changelog and the GitHub Release under-report the release.
2. **Changelog fragments.** A pull request adds `changes/<topic>.md` with a hand-written line; `make release-prep` folds the fragments into the release section and deletes them (the towncrier and changesets pattern). Covers every change, but it is hand-written changelog text, the thing ADR-0010 rules out, and nothing checks that a fragment exists.
3. **Lines from the template override register.** `sdktool changelog-tooling` also lists each row of SPEC-002 section 4.8 added, changed or removed since the latest tag. Fully generated, but it covers only template overrides: a fix made through `config/` or a supporting template would still read "No changes".
4. **Lines from requirement changes.** `sdktool changelog-tooling` also lists each `### Requirement:` of the SDK-facing capabilities added, changed or removed since the latest tag, by comparing `docs/requirements/<capability>.md` at the tag with the working tree. Fully generated from reviewed text, and it covers every behaviour change, whatever layer of ADR-0007 made it.

## Decision

Option 4.

- `sdktool changelog-tooling` (`make changelog`, and so `make release-prep` and the `release-files` drift check) writes a `### Requirements` block next to `### Tooling`, one line per requirement of capabilities `sdk-generation`, `sdk-customization`, `sdk-scenarios` and `api-docs` that changed since the latest `v*` tag: `<capability>: "<requirement title>" added`, `changed` (its text differs) or `removed`. Requirements of the repository's own tooling (`ci-pipeline`, `repo-tooling`, `changelog` and the rest) are not listed.
- The block follows the Tooling rules: under the prepared release's heading while it is untagged, else under `## Unreleased`, and rebuilt by `make check`.
- A release with no API, tooling or requirement change still gets the line "No changes since the previous release."
- ADR-0010's rule that nobody writes changelog text by hand still holds: the line is a requirement title, which the pull request that adds it already reviews.

## Consequences

- 0.1.4's section names the fix: `sdk-customization: "Readable Go error text" added`, next to `sdk-customization: "Template overrides are registered and pinned" added`.
- A requirement whose wording is only polished shows as `changed`. That is visible noise, accepted because a wording change to a requirement of record is itself worth a reader's glance.
- Capability `changelog` gains a requirement for the block, with scenarios for added, changed, removed and tooling-only capabilities; SPEC-005 section 4.3 describes it.
- ADR-0010's status reads `Accepted, amended by ADR-0024`.
