# Proposal

## Why

`add-secret-scan` was archived on 2026-11-27 (commit `a4dba47`). It added:
- gitleaks v8.30.1, pinned in its own `tools/gitleaks/go.mod` and run through `go tool` (owner decision D1; D2);
- `make secret-scan`: every commit of every ref, secret values redacted, the report in `$TMPDIR`; any finding not in `.gitleaksignore` fails it (D3);
- `.gitleaksignore`, with the triage rule in its header and no entries: the first full-history scan found nothing (923 commits with content of 955 reachable; D4);
- a negative test in a throwaway clone, which showed that a new token still fails the scan (task 2.4);
- `make check` runs the scan (owner decision D5), about 0.3 s; and `make help` now lists `check`.

`docs/architecture/` still calls `add-secret-scan` planned, not applied, and says `make check` differs from CI only on a change paused mid-planning, which is no longer true. Apply also found that `TestLazyDriverOpenPanics` fails in any checkout whose path contains "secret".

## What Changes

Doc edits only, after the owner has reviewed this planning:

- **`06-ARCHITECTURE.md`**, "Security": a bullet for the repository-history secret scan.
- **`08-IMPLEMENTATION-ROADMAP.md`**: the phase 4 row and bullet (`add-secret-scan` done; the first push is what remains of the pre-push step), and a dated note for this change.
- **`09-VALIDATION-PLAN.md`**: the run-log paragraph (this change's run, and the `add-readme-and-license` run its follow-up left out) and the "CI/CD" paragraph (`make check` also runs the scan; CI does not yet).
- **`CLAUDE.md`**: no change. `add-secret-scan` task 3.2 already updated the repository map, the command list and the pin rule.

## Design IDs

No FR, NFR, BR or CON covers repository hygiene (as the archived proposal recorded). Roadmap phase 4. The validation plan's "CI/CD" section, not a TEST ID.

## Roadmap

Phase 4, "Hardening and v0.1.0": the pre-push step's `add-secret-scan` is done, and only the first push remains of it. The gate (all CI checks green, tag v0.1.0) does not move.

## Out of scope

- Fixing `TestLazyDriverOpenPanics`: the dated note records the fragility; a code change belongs to a change of its own.
- Running the scan in CI.
- Dated notes already written keep their wording, including the `add-readme-and-license` note's "planned, not applied" (as in `sync-docs-add-readme-and-license` D1).

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`.
