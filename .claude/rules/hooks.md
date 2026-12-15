---
paths:
  - ".claude/hooks/**"
  - ".claude/settings.json"
---

# Claude Code hooks

Loaded when you touch `.claude/hooks/` or `.claude/settings.json`. Tests: `make hooks-test` (`.claude/hooks/test/run.sh`, one section per hook).

## What each hook does

All scripts are in `.claude/hooks/`, bash 3.2, with shared helpers in `lib.sh`. `settings.json` also sets `permissions.deny` for `git push`, `git tag`, `gh pr create`, `gh release`, and the release command in its two forms, the make target and its script.

- **SessionStart** `session-start.sh`: exports the testcontainers variables, prints the branch and locked worktrees.
- **PreToolUse**
  - `protected-paths.sh` (Write/Edit): the generated `api/` spec, the frozen snapshot, `machine-readable/`.
  - `bash-guard.sh` refuses:
    - the earlier project's compose project and volumes;
    - pruning and `system reset`;
    - other projects' containers, pods and networks, checked per simple command and per full resource name, with a flag allowlist, `remove` as well as `rm`;
    - stop, kill and remove behind `xargs`, `parallel` or `find -exec`;
    - a compose `down`, `stop`, `kill` or `rm` not held to this repository's `-p` names or exactly `-f deploy/compose.yaml`;
    - removing `hardening-proposals`;
    - shell writes to protected paths.
  - `port-check.sh`: the publish port before `compose up`; 18080 for `vulnfeed-test`.
- **PostToolUse**
  - `go-fmt.sh`: pinned `golangci-lint fmt`, this project only.
  - `pin-check.sh`: digests (not for `ghcr.io/d-bryan/vulnfeed`, `vulnfeed-ingest` and `vulnfeed-client` at exactly the root `VERSION`), action SHAs, no `latest`; compose files under `deploy/` and its subdirectories. A compose image named by a variable is checked by its default (`${VULNFEED_IMAGE:-localhost/vulnfeed:local}` passes); a variable with no default is refused.

## The bash guard's accepted limits

The guard prevents accidental damage, not a determined bypass (`strengthen-test-suite` task 7.2, three review rounds approved by the owner on 2026-11-27). It matches commands with quotes and backslashes removed, so it also refuses harmless text that quotes a destructive command, such as a `grep` for one. That side effect is accepted.

Residual limits, also accepted:

- A `COMPOSE_PROJECT_NAME` exported by an earlier, separate Bash call, or set in a `.env` file in the compose project directory, is invisible under the `-f deploy/compose.yaml` fallback.
- The fallback refuses `cd` and `pushd` but not `popd`, `env -C`/`--chdir` or another way to change directory. It does not compare the hook's working directory with the repository root (found by a fourth security review after the guard was merged).
- Indirection it cannot read: a variable expanded in `sh -c`/`bash -c` or `eval`, shell functions and aliases, a script written and then run.
- Argument-appending wrappers other than `xargs`, `parallel` and `find -exec`/`-execdir`/`-ok`/`-okdir`. The wrapper check reads only the text before the matched command in its segment, so a command split from its wrapper at a literal `{}` placeholder (for example `xargs -I{} … {}`) evades it (fourth review).
- False positives: quoted destructive text, a compose file spelled other than `-f deploy/compose.yaml` under the fallback, pods named `pod_<project>` (podman-compose's naming), and any `cd` in a fallback command line (use `-p` there).
- Whether the Docker CLI has `container remove` and `network remove` aliases is UNVERIFIED; the guard refuses them either way.
