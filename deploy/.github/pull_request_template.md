## What and why

<!-- One or two lines: what changes, and why. -->

## Checks

- [ ] `make check` passes.
- [ ] A change to the charts, `values/dev/` or the Tiltfile: `make e2e` passes.
- [ ] A change to the workflows or the Makefile: `make ci-pr` passes.
- [ ] README, CONTRIBUTING and the chart READMEs (`make docs`) match the change.
- [ ] A change to a chart's packaged files: every chart's `version:` is bumped, to the same version.
