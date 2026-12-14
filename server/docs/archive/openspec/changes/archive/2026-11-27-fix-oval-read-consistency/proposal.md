# Proposal

## Why

goval replaces an OVAL root in one transaction, but our reads of a root span several statements under READ COMMITTED:
- the package page runs an ID query, then a GORM `Find` plus seven preloads;
- goval's own CVE and advisory reads are a `Find` plus preloads.

A daily `ingest oval` that commits while a client reads can therefore:
- return the old definitions with empty `affectedPackages` and `cves`, which a client can read as "not affected";
- return a page that drops every item but still carries a `nextCursor`, so a walk silently skips definitions (CR-012).

`02-REQUIREMENTS.md` claims "Readers see a root either old or new". Two smaller OVAL issues sit in the same code ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md)):
- Each Red Hat reload appears to leave orphan `components` rows, because GORM skips the nested delete, so the schema grows with every load (CR-014).
- Package-page cursors assume `definitionId` is unique per root, which nothing checks (CR-044).

## What Changes

- **CR-012:**
  - Run each package page (ID query plus GORM load) in one read-only REPEATABLE READ transaction.
  - For `listOvalByCve` and the advisory builds that go through goval's driver, either compare goval's last-modified stamp before and after and retry once, or move the read to our own snapshot read, held equal to goval by a test as the package pages are.
  - Add a read-during-reload integration test.
- **CR-014:** first confirm with an integration test (load `redhat/9` twice; count components whose resolution is gone). What follows depends on the result, and the owner decides it then: delete the orphans as the ingest role in the same load, or record the growth as a known limit.
- **CR-044:** check at load that each root's `definitionId`s are unique (fail or warn before the write), or add a tie-breaker to the page key. Add a duplicate to the equivalence fixture.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `oval-source`: every read sees a root either wholly before or wholly after a reload; a reload leaves no orphan rows; a page walk returns every definition exactly once.

## Impact

- **Design IDs:**
  - FR-007, FR-008, ADR-001 (bounded couplings: a delete in goval's tables would be a new one), ADR-005, NFR-006;
  - `02-REQUIREMENTS.md`'s read-consistency statement, corrected or made true;
  - `add-oval-module` D16 (definitionId uniqueness measured) and O9;
  - TEST-012 (cursor walk).
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), ahead of the final pre-push step. Its `docs/architecture/` updates (02, ADR-001's coupling list if CR-014 adds a write, `CLAUDE.md`'s OVAL invariants) go through `sync-docs-fix-oval-read-consistency`.
- **OpenAPI output:** none.
- **Code:** `internal/source/oval/{pages.go,store.go,lists.go,load.go}`, `TestPackagePagesMatchUpstream`, new integration tests.
- **Out of scope:** changes to goval (none sought); SUSE service-pack roots that are never deleted (already a spec scenario).
- **Owner decisions (raised here, settled in design):**
  - CR-014, **decided 2026-11-26:** confirm with an integration test first. Still open until the test result is known: whether `ingest` deletes the orphans in goval's tables (a new bounded coupling under ADR-001, with a guard test) or records the growth as a known limit.
  - CR-012: whether the goval-driver reads get a stamp-compare retry (smaller) or our own snapshot read (stronger, one more upstream-equivalence test). Recommended: snapshot read for `listOvalByCve`, retry for the advisory builds.
- **Planning:** specs, design and tasks are written when this change starts.
