# Proposal

## Why

`strengthen-test-suite` was archived on 2026-11-27 (commit `860ea49`). It fixed eight findings of the full code review (CR-020, CR-021, CR-029, CR-042 local part, CR-049, CR-050, CR-051, CR-056), in tests, hooks, the Makefile and CI only:
- a new shared test helper, `internal/linkcheck`, and a `TestLinknameSignatures` in each linking module (`cve`, `cpe`, `oval`), because a `//go:linkname` binds by symbol name only, so a changed upstream signature used to link and fail only at run time;
- CLI tests for `ingest all` with a busy source and for an OVAL release the feed does not hold; the per-source `stale_after` wiring and a shorter source threshold;
- one TCP forwarder in `internal/db/dbtest`, and "database back" tests for the `cve` and `cpe` stores and for `/readyz`;
- tighter assertions (`TestServeCannotWrite`, `TestPrepareIdempotent`, `TestCpeListsOnFixtures`, `TestFrameworkRoutesOff`, `TestListsBuildOnce` on `testing/synctest`);
- field walkers that see unexported embedded structs, and an OVAL DTO golden set that covers all nine families;
- table tests for the docs-sync hook, and a bash guard that covers pods and networks and, as an owner-approved addition, checks each command and each named resource;
- `make check` runs `go mod tidy -diff` and OpenSpec validation; CI's lint job runs `go mod tidy -diff` and `go mod verify`.

`docs/architecture/` still describes the earlier state. TEST-021 says "a rename or signature change fails the bump PR", which was not true until this change; ADR-001's "New risks" says a changed signature is "caught at build time"; TEST-008 says the OVAL golden set has "a definition of each family", which held for 8 of 9; and nothing names `internal/linkcheck` among the shared packages. This follow-up brings the documentation in line with what was built, and records the owner's decisions O1 (B) and O2 (B), O1's re-confirmation on 2026-11-27, and the task 7.2 addition, where the docs state what they changed.

## What Changes

Documentation, `CLAUDE.md` and one sentence of `openspec/config.yaml` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-27-strengthen-test-suite/`: its design (D1 to D10, O1, O2, Risks, "Doc updates", "Audit against master" and "Apply notes") and its `tasks.md`;
- its commits (`git log --oneline --grep '^strengthen-test-suite:'`, tasks 1.1 to 9.2 and three guard rounds) and the archive commit `860ea49`;
- the code on `master`, checked by `grep` for every name written, and the bash guard probed with JSON inputs for the two residuals the coordinator added (design D7).

- **`06-ARCHITECTURE.md`:**
  - **Components table:** a new `internal/linkcheck` row (TEST-021, TEST-010).
  - **The shared-package list** under "The boundaries" gains `internal/linkcheck` (TEST-010, ADR-003).
  - **"`serve` drivers":** what TEST-021 pins now includes each linkname's signature (ADR-001, S4 D1).
  - **The store-recovery sentence** after "Serve's connection bounds": the `cve` and `cpe` recovery tests through `dbtest`'s forwarder (FR-013, NFR-005).
- **`07-DESIGN-PATTERNS.md`:** the modular-monolith row's shared-package list gains `internal/linkcheck`.
- **`08-IMPLEMENTATION-ROADMAP.md`:** an "Update 2026-11-27, `strengthen-test-suite`" after `harden-ingest-fetch`'s; the last of the eleven review changes is done.
- **`09-VALIDATION-PLAN.md`:** the header sentence (with the "database back" pointer), TEST-004, TEST-008, TEST-011, TEST-014, TEST-016, TEST-021 and the CI/CD bullet.
- **ADR-001:** a dated sentence under "Validation and reversal trigger", and the "New risks" clause on signatures corrected by an appended clause; no decision or Status line changes.
- **`CLAUDE.md`:** the hooks row (`bash-guard.sh` and the hook tests), and a "Local environment" bullet on the guard's accepted side effect and residual limits, including the two residuals a fourth security review found after the guard was merged. The archived change already updated the shared-package and `internal/db` rows, the linkname invariant, the bump checklists and the `make check` line.
- **`openspec/config.yaml`:** the linkname invariant names the signature test.
- **No change needed:**
  - **`01`, `02`, `03`, `04`, `05`, `10`, `README.md` and the diagrams:** nothing they state changed (design, "Items checked").
  - **TEST-009:** the build goldens already covered `opensuse-leap`; the nine-family completion is TEST-008's (design D5).
  - **No new TEST ID** for FR-013, NFR-007 or NFR-008: the new tests are recorded in the `09` header, as earlier follow-ups recorded tests outside a TEST row (design, "Owner decisions").
  - **ADR-002 to ADR-008:** no decision or Status changes (design, "ADR check").
  - **The OpenAPI contract:** unchanged; `api/` is untouched.
  - **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`, and the archived change had no delta specs.

## Impact

- **Design IDs:** ADR-001, ADR-003, FR-010, FR-011, FR-013, NFR-005, NFR-008, TEST-004, TEST-008, TEST-010, TEST-011, TEST-014, TEST-016, TEST-021; Q-001 and Q-002 are relied on, not changed; the phase 4 roadmap entry. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none.
- **Files:**
  - `docs/architecture/06-ARCHITECTURE.md`, `07-DESIGN-PATTERNS.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md` and `adr/ADR-001-embed-upstream-libraries.md`;
  - `CLAUDE.md` and `openspec/config.yaml`.

  Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:**
  - any code, `deploy/`, `.claude/hooks/` or `api/`; the bash guard does not change again (the two new residuals are recorded, not fixed);
  - the sibling follow-ups of 2026-11-27, all merged;
  - `harden-e2e-checks` and `review-security-pass`, still in flight.
