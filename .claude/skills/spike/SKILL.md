---
name: spike
description: Run one spike (S1, S2, S3 or S4) from docs/architecture/09-VALIDATION-PLAN.md, record the result against its pass criterion, and flag the ADRs, assumptions, risks and open questions it affects. Use when the owner asks to run or retry a spike.
disable-model-invocation: true
argument-hint: <S1|S2|S3|S4>
---

# Run spike $ARGUMENTS

1. Read the spike in `docs/architecture/`: its TEST row in `09-VALIDATION-PLAN.md` (method, expected result) and its EXP row in `03-QUALITY-ATTRIBUTES.md` (hypothesis, pass threshold). Then read every file it links, including the "New risks" lines of each ADR:

   | Spike | TEST / EXP | ADRs | Assumption | Also |
   | --- | --- | --- | --- | --- |
   | S1 | TEST-001 / EXP-001 | ADR-002 | A-001 | CON-002 |
   | S2 | TEST-002 / EXP-002 | ADR-004, ADR-005 | A-002 | NFR-002 |
   | S3 | TEST-003 / EXP-003 | none | A-003 | CON-005, FR-007, Q-006, OOS-005 |
   | S4 | TEST-004 / EXP-004 | ADR-001, ADR-002 | A-004 | NFR-005 |

   Fallbacks: S1 in ADR-002; S3 in the phase 2 rollback of `08-IMPLEMENTATION-ROADMAP.md`; S2 and S4 only in the "Spikes (phase 0)" table of `docs/vulnerability-feed-unified-vulnerability-api-design-package.md`.
   S3 is a phase 2 spike and needs the ported goval glue. If that glue does not exist yet, say so and stop.
2. Verify the upstream versions you'll import against CON-003 and their primary sources before writing code. Pin them in the spike's own `go.mod`.
3. Build throwaway code under `spikes/<id-lowercase>/`, a separate Go module so it never leaks into the main module. Use a Postgres container under Podman (see CLAUDE.md for the socket and Ryuk settings). Do not stop other projects' containers.
4. Run the method exactly as written. Capture the evidence: commands, table listings, generator output, errors.
5. Write `spikes/<id-lowercase>/RESULT.md` with these sections: question, method as run, evidence, verdict (PASS, FAIL or PARTIAL against the stated pass criterion), and the consequences for the linked ADRs, assumption, risks and open questions, including the status its TEST and A rows should move to.
6. Do not edit anything under `docs/`. On FAIL, describe the fallback and the superseding ADR or config change it implies, as a proposal.
7. Commit the spike directory on a branch named `spike/<id-lowercase>`, then stop for the owner's review.
