# Design

## Context

Built (`git log --oneline --grep '^untrack-spikes-generate-licences:'`): 1.1 untracked 65 spike files (four `RESULT.md` kept); 2.1 pinned go-licenses v2.0.1 and took owner decision O5 for log15; 2.2 `make licences`, `build/` ignored; 2.3 the e2e check (red 39/2, then 41/41) and the image build, with `setup-go` in CI's `e2e` job; 3.1 the notice test and headers; 3.2 deleted `third_party/` and `TestThirdPartyLicences`; 4.1 lint, tests, integration, `make check`, `make e2e` 41/41, strict validation. Corrections at apply (archived `design.md`): O5; go-licenses files windows-vuln-feed's root `LICENSE` under `…/windows-vuln-feed/pkg/`.

Found while planning: every `spikes/<id>/RESULT.md` cites `evidence/…` files, now untracked (present locally, not in the public repository).

## Decisions

### D1. Items

| # | Place | Change | ID |
| --- | --- | --- | --- |
| 1 | `02` CON-004 note | met by generated licences of every linked module (70), images under `/usr/share/doc/vulnfeed/third_party/<module path>/`; the earlier `third_party/` bundle removed; log15 exception | CON-004 |
| 2 | `06` layout row `third_party/` | becomes `make licences` / `build/licences/` | CON-004 |
| 3 | `06` "Local deployment", "Licences" | the build stage runs `make licences` (`.dockerignore` admits the `Makefile` and `tools/go-licenses/`); the e2e check against the module cache and the binary's module list | CON-004 |
| 4 | `06` "Security", "Licences are bundled" | every linked module's licence is shipped | CON-004 |
| 5 | `08` phase 4 row | the licence item: generated (this change) | phase 4 |
| 6 | `08` new dated note | what changed, O2, O3, O5, the `evidence/` links | phase 4 |
| 7 | `09` run log | one sentence | — |
| 8 | spike references, dated run-log text | no change | S1 to S4 |

## Owner decisions

None new (O2, O3, O5 were taken in the change).

## Open Questions

- None.
