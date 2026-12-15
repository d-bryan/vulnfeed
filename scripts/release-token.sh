# shellcheck shell=bash
# Keeps the token of a release run away from the code the run builds: pnpm,
# Maven and pip run third-party code, and the token can write to the
# repository. Sourced by scripts/package.sh, never run. It clears the
# environment of every later command; it is no sandbox against code that reads
# the memory or the first environment of its parent process. bash 3.2
# compatible.

# take_release_token: moves GITHUB_TOKEN into a shell variable that is not
# exported, and drops every other token that GoReleaser, gh or mise would
# read. Fails when there was no GITHUB_TOKEN.
take_release_token() {
	# An exported variable of that name would stay exported.
	unset release_token
	release_token=${GITHUB_TOKEN:-}
	unset GITHUB_TOKEN GH_TOKEN GITLAB_TOKEN GITEA_TOKEN MISE_GITHUB_TOKEN
	[ -n "$release_token" ]
}

# with_release_token <command...>: runs it with GITHUB_TOKEN set in its
# environment, not as an argument, which other processes could read.
with_release_token() {
	GITHUB_TOKEN=$release_token "$@"
}
