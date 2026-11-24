---
name: spike
description: Run one phase-0 spike (S1, S2, S3 or S4) from the design package's validation plan, record the result against its pass criterion, and flag the ADRs, risks and open questions it affects. Use when the owner asks to run or retry a spike.
disable-model-invocation: true
argument-hint: <S1|S2|S3|S4>
---

# Run spike $ARGUMENTS

1. Read the spike's row in section 10 ("Spikes (phase 0)") of `vulnerability-feed-unified-vulnerability-api-design-package.md`: question, method, pass criterion and fallback. Also read every ADR and risk row that names this spike (S1 maps to ADR-002, S2 to ADR-004 and ADR-005, S3 to the OVAL config and OOS-005, S4 to ADR-001 and NFR-005).
2. Verify the upstream versions you'll import against CON-003 and their primary sources before writing code. Pin them in the spike's own `go.mod`.
3. Build throwaway code under `spikes/<id-lowercase>/`, a separate Go module so it never leaks into the main module. Use a Postgres container under Podman (see CLAUDE.md for the socket and Ryuk settings). Do not stop other projects' containers.
4. Run the method exactly as written. Capture the evidence: commands, table listings, generator output, errors.
5. Write `spikes/<id-lowercase>/RESULT.md` with these sections: question, method as run, evidence, verdict (PASS, FAIL or PARTIAL against the stated pass criterion), and the consequences for the linked ADRs, risks and open questions.
6. Do not edit the ADRs or the design package. On FAIL, describe the fallback and the superseding ADR or config change it implies, as a proposal.
7. Commit the spike directory on a branch named `spike/<id-lowercase>`, then stop for the owner's review.
