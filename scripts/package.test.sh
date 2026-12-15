#!/usr/bin/env bash
# Tests for the refusals of scripts/package.sh: they come before anything is
# built or published. The accepted runs are not tested here (they build
# everything, and --release publishes), so no case below may get past its
# refusal. Where the token goes in a release run is tested on its two functions
# (release-token.sh), with env in the place of the commands. bash 3.2
# compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
script="$here/package.sh"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0
printf 'nginx sha256:%064d\n' 0 >"$tmp/digests.txt"

# refused <description> <message fragment> <GITHUB_ACTIONS value, or unset> <args...>
refused() {
	local desc=$1 frag=$2 ci=$3 out rc
	shift 3
	if [ "$ci" = unset ]; then
		out=$(env -u GITHUB_ACTIONS bash "$script" "$@" 2>&1)
	else
		out=$(env GITHUB_ACTIONS="$ci" bash "$script" "$@" 2>&1)
	fi
	rc=$?
	if [ "$rc" -ne 2 ]; then
		echo "FAIL $desc: exit $rc, want 2"
	elif ! grep -qF -- "$frag" <<<"$out"; then
		echo "FAIL $desc: the message lacks '$frag'"
	elif [ "$(wc -l <<<"$out" | tr -d ' ')" -ne 1 ]; then
		echo "FAIL $desc: more than the refusal was printed (did a build start?)"
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

refused "--release without --digests" "--release needs --digests" true --release
refused "--release outside GitHub Actions" "only in GitHub Actions" unset --release --digests "$tmp/digests.txt"
refused "--release with GITHUB_ACTIONS=false" "only in GitHub Actions" false --release --digests "$tmp/digests.txt"
refused "--release with an empty GITHUB_ACTIONS" "only in GitHub Actions" "" --release --digests "$tmp/digests.txt"
# The next check after this one is the build, so this case runs a copy in an
# empty directory, with a PATH that has no make, mise or goreleaser: should the
# refusal ever go missing, nothing can be built or published.
mkdir -p "$tmp/copy/scripts" "$tmp/bin"
cp "$script" "$here/release-token.sh" "$tmp/copy/scripts/"
cp "$here/../VERSION" "$tmp/copy/"
for tool in bash dirname env tr; do ln -s "$(command -v "$tool")" "$tmp/bin/$tool"; done
for t in "-u GITHUB_TOKEN" "GITHUB_TOKEN="; do
	# shellcheck disable=SC2086 # -u NAME is two words
	out=$(env $t GITHUB_ACTIONS=true PATH="$tmp/bin" bash "$tmp/copy/scripts/package.sh" --release --digests "$tmp/digests.txt" 2>&1)
	rc=$?
	if [ "$rc" -eq 2 ] && [[ $out == "package: --release needs GITHUB_TOKEN"* ]]; then
		echo "ok   --release without a token (env $t)"
	else
		echo "FAIL --release without a token (env $t): exit $rc, out: $out"
		fail=1
	fi
done
refused "--digests without --release" "--digests is for --release only" unset --digests "$tmp/digests.txt"
refused "an unknown option" "usage:" unset --publish

# In a release run the token is for GoReleaser alone: the builds before it run
# third-party code.
# seen <command...>: the variables of the environment that hold the token.
seen() { "$@" | sed -n 's/=secret$//p' | sort | tr '\n' ' '; }
if (
	export GITHUB_TOKEN=secret GH_TOKEN=secret GITLAB_TOKEN=secret GITEA_TOKEN=secret MISE_GITHUB_TOKEN=secret release_token=other
	# shellcheck source=release-token.sh
	. "$here/release-token.sh"
	take_release_token || exit 1
	[ -z "$(seen env)" ] && [ "$(seen with_release_token env)" = "GITHUB_TOKEN " ] && [ -z "$(seen env)" ]
); then
	echo "ok   only the command run with the token has it, as GITHUB_TOKEN"
else
	echo "FAIL the token reaches a command it is not for, or not the one it is for"
	fail=1
fi
# package.sh takes it before the first build and gives it to one command.
take=$(grep -n 'take_release_token ||' "$script" | cut -d: -f1)
build=$(grep -nE '^make ' "$script" | head -1 | cut -d: -f1)
with=$(grep -E '^[^#]*with_release_token' "$script")
# shellcheck disable=SC2016 # the script's text
if [ "${take:-999}" -lt "$build" ] && [[ $with =~ ^[[:space:]]*with_release_token\ \"\$\{goreleaser\[@\]\}\"\ release\ --clean\ [^$'\n']*$ ]]; then
	echo "ok   package.sh takes the token before the builds, for the GoReleaser release alone"
else
	echo "FAIL package.sh must take the token (line ${take:-none}) before the first make (line $build) and pass it to GoReleaser alone: $with"
	fail=1
fi

exit $fail
